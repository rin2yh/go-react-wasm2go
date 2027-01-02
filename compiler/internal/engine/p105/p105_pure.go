package p105

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p104"
	"unsafe"
)

func Fn3267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var dG, b, dH, dI, a3, c, l, dJ, n, ag, dK, a4, a5, a6, dL, dM int32
	var dN, a7, o, dO, p, ah, dP, a8, a9, ba, dQ, dR, bb, q, dS, r int32
	var ai, dT, bc, bd, be, dU, dV, dW, dX, dY, bf, s, dZ, t, aj, d0 int32
	var bg, bh, bi, d1, d2, d3, bj, u, d4, v, ak, d5, bk, bl, bm, d6 int32
	var bn, d7, w, d8, bo, d9, ea, eb, bp, x, ec, y, al, ed, bq, br int32
	var bs, ee, ef, eg, bt, z, eh, A, am, ei, bu, bv, bw, ej, ek, el int32
	var bx, B, em, C, an, en, by, bz, bA, eo, ep, bB, D, eq, E, ao int32
	var er, bC, bD, bE, es, et, eu, ev, ew, ex, ey, bF, F, ez, G, ap int32
	var eA, bG, bH, bI, eB, eC, bJ, H, eD, I, aq, eE, bK, bL, bM, eF int32
	var eG, eH, bN, J, eI, K, ar, eJ, bO, bP, bQ, eK, eL, bR, L, eM int32
	var N, as, eN, bS, bT, bU, eO, eP, eQ, eR, bV, O, eS, P, at, eT int32
	var bW, bX, bY, eU, eV, eW, eX, au, av, eY, eZ, e0, e1, bZ, aw, e2 int32
	var e3, Q, g, b0, R, e4, S, ax, e5, b1, b2, b3, e6, e7, b4, b5 int32
	var ay, T, e8, e9, fa, fb, j, b6, fc, U, b7, b8, V, fd, b9, fe int32
	var ff, fg, fh, ca, W, fi, X, az, fj, cb, cc, cd, fk, fl, ce, Y int32
	var fm, Z, aA, fn, cf, cg, ch, fo, fp, fq, e, ci, aa, fr, ab, aB int32
	var fs, cj, ck, cl, ft, fu, fv, fw, cm, ac, fx, ad, aC, fy, cn, co int32
	var cp, fz, fA, aD, fB, cq, ae, fC, af, aE, fD, cr, cs, ct, fE, fF int32
	var cu, fG, fH, fI, cv, fJ, fK, fL, fM, fN, fO, fP, cw, fQ, fR, fS int32
	var fT, fU int32
	var d, fV, fW, fX, fY, fZ, f0, aF, aG, f1, f2, f3, f4, cx, f5, f6 int64
	var f7, f8, f9, ga, gb, gc, aH, aI, gd, ge, gf, gg, gh, gi, gj, gk int64
	var cy, cz, cA, cB, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, cC, gw int64
	var gx, gy, gz, gA, gB, aJ, aK, gC, gD, gE, gF, cD, gG, gH, gI, gJ int64
	var gK, gL, gM, gN, cE, cF, cG, gO, gP, gQ, gR, cH, gS, gT, gU, gV int64
	var gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, aL, aM, cI int64
	var cJ, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, aN, aO, hl int64
	var hm, hn, ho, hp, hq, hr, hs, cK, ht, hu, hv, hw, hx, hy, hz, hA int64
	var cL, cM, hB, hC, hD, hE, hF, hG, hH, hI, aP, aQ, hJ, hK, hL, hM int64
	var cN, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, f, hX, hY, hZ, h0 int64
	var h1, h2, aR, aS, cO, cP, h3, h4, h5, h6, h7, h8, cQ, cR, aT, h9 int64
	var ia, ib, ic, id, ie, ig, ih, ii, aU, aV, ij, ik, il, im, in, io int64
	var ip, iq, ir, is, it, iu, aW, aX, iv, iw, ix, iy, iz, iA, iB, iC int64
	var iD, iE, iF, iG, iH, iI, cS, cT, iJ, iK, iL, iM, iN, iO, iP, iQ int64
	var iR, iS, cU, cV, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, cW, cX int64
	var i3, i4, cY, i5, i6, i7, i8, i9, cZ, ja, jb, jc, jd, je, c0, jf int64
	var jg, jh, ji, jj, jk, c1, c2, aY, jl, jm, jn, jo, jp, c3, c4, aZ int64
	var jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, a0, a1, jB, jC, jD int64
	var jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT int64
	var jU, c5, c6, jV, jW, c7, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6 int64
	var j7, j8, j9, c8, c9, i, ka, da, kb, kc, kd, ke, kf, kg, db, dc int64
	var dd, kh, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, ku, kv int64
	var kw, kx, ky, kz, kA, kB, de, df, dg, kC, kD, kE, dh, di, kF, kG int64
	var kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ int64
	var kR, kS, dj, dk, kT, kU, kV, kW, kX, kY, dl, kZ, k0, dm, dn, k1 float64
	var k2, k3, k4, k5, k6, k7, k8, k9, do, dp, la, lb, lc, ld, dq, dr float64
	var le, lf, h, lg, lh, li, lj, ds, dt, lk, ll, lm, ln, lo, lp, a2 float64
	var du, lq, lr, ls, dv, dw, lt, lu, dx, lv, lw, dy, dz, lx, ly, lz float64
	var lA, dA, dB, dC, dD, lB, lC, k, dE, dF, lD, lE float64
	_, _ = ey, fG
	dG = m.G0
	b = dG - 4544
	m.G0 = b
	if 33030144 <= uint32(b+2496) {
		goto i
	}
	dH = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dH-(b+2496)) < 131073 {
		goto i
	}
	Fn8678(m, b+2496)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
i:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = d
	fV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = fW
	a3 = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	kR = *(*float64)(unsafe.Add(a, uint32(l2)))
	fX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fX == 7 {
		goto W
	}
	l = a3
X:
	if l == 0 {
		n = a3
		goto Y
	}
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = dJ
Y:
	if n == 0 {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[2])))
	if int32(uint32(ag)>>16) != n {
		goto j
	}
	dK = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	a4 = c + dK
	a5 = ag & 65535
	a6 = a5 << 3
	fY = int64(*(*uint8)(unsafe.Add(a, uint32(a4+a5+a6&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = fY
	kS = *(*float64)(unsafe.Add(a, uint32(a4+a6+ag&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = kS
Z:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aG
	f1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = f4
	Fn9870(m, b+2160, b+1952, b+1936, b+1920)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	if 1 < uint64(cx+-1) {
		goto aa
	}
	dj = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	dk = float64(0)
	if base.F64_gt(dj, dk)|base.F64_lt(dj, dk) == 1 {
		goto k
	}
c:
	hf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = hg
	bt = 0
	k8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	hh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hh == 7 {
		goto ab
	}
	z = bt
ac:
	if z == 0 {
		A = bt
		goto ad
	}
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = eh
ad:
	if A == 0 {
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+3288840+A<<2&28)))
	if int32(uint32(am)>>16) != A {
		goto l
	}
	ei = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	bu = c + ei
	bv = am & 65535
	bw = bv << 3
	hi = int64(*(*uint8)(unsafe.Add(a, uint32(bu+bv+bw&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = hi
	k9 = *(*float64)(unsafe.Add(a, uint32(bu+bw+am&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = k9
ae:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aO
	hl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = hs
	Fn9933(m, b+2256, b+1408, b+1392, b+1376, b+1360, b+1344)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	if 1 < uint64(cK+-1) {
		goto af
	}
	do = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	dp = float64(0)
	if base.F64_gt(do, dp)|base.F64_lt(do, dp) == 1 {
		goto m
	}
n:
	bx = 0
	la = *(*float64)(unsafe.Add(a, uint32(l2)))
	hx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hx == 7 {
		goto ag
	}
	B = bx
ah:
	if B == 0 {
		C = bx
		goto ai
	}
	em = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = em
ai:
	if C == 0 {
		goto o
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+3288912+C<<2&28)))
	if int32(uint32(an)>>16) != C {
		goto o
	}
	en = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	by = c + en
	bz = an & 65535
	bA = bz << 3
	hy = int64(*(*uint8)(unsafe.Add(a, uint32(by+bz+bA&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = hy
	lb = *(*float64)(unsafe.Add(a, uint32(by+bA+an&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = lb
aj:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cL
	Fn10157(m, b+2464, b+1296, 97528, 3288984)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = hE
	bB = 0
	lc = *(*float64)(unsafe.Add(a, uint32(l2)))
	hF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hF == 7 {
		goto ak
	}
	D = bB
al:
	if D == 0 {
		E = bB
		goto am
	}
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(c+D)+6)))
	E = eq
am:
	if E == 0 {
		goto p
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+3289056+E<<2&28)))
	if int32(uint32(ao)>>16) != E {
		goto p
	}
	er = *(*int32)(unsafe.Add(a, uint32(c+D)+12))
	bC = c + er
	bD = ao & 65535
	bE = bD << 3
	hG = int64(*(*uint8)(unsafe.Add(a, uint32(bC+bD+bE&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = hG
	ld = *(*float64)(unsafe.Add(a, uint32(bC+bE+ao&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = ld
an:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aP
	hJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = hM
	Fn9870(m, b+2080, b+1264, b+1248, b+1232)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	if 1 < uint64(cN+-1) {
		goto ao
	}
	dq = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	dr = float64(0)
	if base.F64_gt(dq, dr)|base.F64_lt(dq, dr) == 1 {
		goto q
	}
e:
	kP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kQ
	m.G0 = b + 4544
	return
a:
	return
W:
	l = base.I32_trunc_sat_f64_u(kR)
	goto X
j:
	fZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = f0
	Fn9162(m, b+2176, b+1968, 106784, 3288192)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto Z
k:
	f7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = f8
	a7 = 0
	kT = *(*float64)(unsafe.Add(a, uint32(l2)))
	f9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if f9 == 7 {
		goto ap
	}
	o = a7
aq:
	if o == 0 {
		p = a7
		goto ar
	}
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = dO
ar:
	if p == 0 {
		goto r
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[3])))
	if int32(uint32(ah)>>16) != p {
		goto r
	}
	dP = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	a8 = c + dP
	a9 = ah & 65535
	ba = a9 << 3
	ga = int64(*(*uint8)(unsafe.Add(a, uint32(a8+a9+ba&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ga
	kU = *(*float64)(unsafe.Add(a, uint32(a8+ba+ah&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = kU
as:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = aI
	gd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = gg
	Fn9870(m, b+2432, b+1872, b+1856, b+1840)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	bb = 0
	kV = *(*float64)(unsafe.Add(a, uint32(l2)))
	gh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gh == 7 {
		goto at
	}
	q = bb
au:
	if q == 0 {
		r = bb
		goto av
	}
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = dS
av:
	if r == 0 {
		goto s
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[4])))
	if int32(uint32(ai)>>16) != r {
		goto s
	}
	dT = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	bc = c + dT
	bd = ai & 65535
	be = bd << 3
	gi = int64(*(*uint8)(unsafe.Add(a, uint32(bc+bd+be&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = gi
	kW = *(*float64)(unsafe.Add(a, uint32(bc+be+ai&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = kW
aw:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = cy
	Fn10157(m, b+2400, b+1808, 97528, 3288408)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	cA = 4633359591634108416
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = cA
	cB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = cB
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	gp = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = gn
	Fn3265(m, b+2144, l1, b+1792)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	gq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if gq != 1 {
		goto t
	}
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	if gr != 1 {
		goto t
	}
	kX = *(*float64)(unsafe.Add(a, uint32(l5)))
	kY = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_ge(kX, kY) == 0 {
		goto u
	}
d:
	gI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = gJ
	bj = 0
	k1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	gK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gK == 7 {
		goto ax
	}
	u = bj
ay:
	if u == 0 {
		v = bj
		goto az
	}
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = d4
az:
	if v == 0 {
		goto v
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[5])))
	if int32(uint32(ak)>>16) != v {
		goto v
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	bk = c + d5
	bl = ak & 65535
	bm = bl << 3
	gL = int64(*(*uint8)(unsafe.Add(a, uint32(bk+bl+bm&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = gL
	k2 = *(*float64)(unsafe.Add(a, uint32(bk+bm+ak&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = k2
aA:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = base.F64_convert_i32_u(l1)
	bn = c + l1
	cG = int64(*(*uint8)(unsafe.Add(a, uint32(bn)+144)))
	k3 = *(*float64)(unsafe.Add(a, uint32(bn)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = k3
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = cG
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gO
	Fn10157(m, b+2304, b+1648, 236832, 3288624)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = gQ
	k4 = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	Fn9120(m, b+2272, 2)
	a = m.M
	k5 = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	w = c + base.I32_trunc_sat_f64_u(k5)
	*(*uint8)(unsafe.Add(a, uint32(w)+16)) = uint8(gR)
	*(*float64)(unsafe.Add(a, uint32(w)+24)) = k4
	d8 = 1
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(d8)
	bo = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[6])))
	if bo != 0 {
		goto aB
	}
	d9 = Fn10115(m, 290152)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_convert_i32_u(d9)
	cH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cH
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gU
	Fn9394(m, b+2176, b+1632, 2218992, b+1616)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
aC:
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gY = *(*int64)(unsafe.Add(a, uint32(l2)))
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = g0
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = gY
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = gX
	g1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = g4
	Fn9933(m, b+2176, b+1600, b+1584, b+1568, b+1552, b+1536)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
w:
	bp = 0
	k6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	g5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if g5 == 7 {
		goto aD
	}
	x = bp
aE:
	if x == 0 {
		y = bp
		goto aF
	}
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = ec
aF:
	if y == 0 {
		goto x
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[7])))
	if int32(uint32(al)>>16) != y {
		goto x
	}
	ed = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	bq = c + ed
	br = al & 65535
	bs = br << 3
	g6 = int64(*(*uint8)(unsafe.Add(a, uint32(bq+br+bs&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = g6
	k7 = *(*float64)(unsafe.Add(a, uint32(bq+bs+al&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = k7
aG:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aL
	Fn10157(m, b+2384, b+1504, 245384, 3288768)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = cJ
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ha
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cI
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = he
	Fn9876(m, b+2176, b+1488, b+1472, b+1456, b+1440)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	goto c
aa:
	if cx == 0 {
		goto c
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = f6
	dN = Fn10003(m, b+1904)
	a = m.M
	if dN == 0 {
		goto c
	}
	goto k
ap:
	o = base.I32_trunc_sat_f64_u(kT)
	goto aq
r:
	gb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = gc
	Fn9162(m, b+2176, b+1888, 244872, 3288264)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto as
at:
	q = base.I32_trunc_sat_f64_u(kV)
	goto au
s:
	gj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = gk
	Fn9162(m, b+2176, b+1824, 245536, 3288336)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	goto aw
u:
	dl = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	if cC != 1 {
		goto aH
	}
	if base.F64_eq(dl, float64(58)) != 0 {
		goto y
	}
	goto d
t:
	gs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gv
	dX = Fn10149(m, b+1776, b+1760)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	if uint32(dX) < 2 {
		goto d
	}
	goto u
y:
	gw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = gx
	bf = 0
	kZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	gy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gy == 7 {
		goto aI
	}
	s = bf
aJ:
	if s == 0 {
		t = bf
		goto aK
	}
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = dZ
aK:
	if t == 0 {
		goto z
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[8])))
	if int32(uint32(aj)>>16) != t {
		goto z
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	bg = c + d0
	bh = aj & 65535
	bi = bh << 3
	gz = int64(*(*uint8)(unsafe.Add(a, uint32(bg+bh+bi&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = gz
	k0 = *(*float64)(unsafe.Add(a, uint32(bg+bi+aj&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = k0
aL:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aJ
	gC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gF
	Fn9870(m, b+2112, b+1728, b+1712, b+1696)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	if 1 < uint64(cD+-1) {
		goto aM
	}
	dm = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	dn = float64(0)
	if base.F64_gt(dm, dn)|base.F64_lt(dm, dn) != 1 {
		goto d
	}
	goto w
aH:
	if base.I32_wrap_i64(cC) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(dl) != 58 {
		goto d
	}
	goto y
aI:
	s = base.I32_trunc_sat_f64_u(kZ)
	goto aJ
z:
	gA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = gB
	Fn9162(m, b+2176, b+1744, 290128, 3288480)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	goto aL
aM:
	if cD == 0 {
		goto d
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gH
	d3 = Fn10003(m, b+1680)
	a = m.M
	if d3 != 0 {
		goto w
	}
	goto d
ax:
	u = base.I32_trunc_sat_f64_u(k1)
	goto ay
v:
	gM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = gN
	Fn9162(m, b+2176, b+1664, 245448, 3288552)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto aA
aB:
	*(*uint16)(unsafe.Add(a, uint32(w)+6)) = uint16(bo)
	goto aC
aD:
	x = base.I32_trunc_sat_f64_u(k6)
	goto aE
x:
	g7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = g8
	Fn9162(m, b+2176, b+1520, 245368, 3288696)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	goto aG
A:
	ky = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = kB
	Fn10155(m, b+2176, b+528, 245448, 3290136, 1)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = df
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = 37
	cw = c + l1
	lE = *(*float64)(unsafe.Add(a, uint32(cw)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = lE
	dg = int64(*(*uint8)(unsafe.Add(a, uint32(cw)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = dg
	kC = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = kC
	Fn10157(m, b+2336, b+512, 237480, 3290208)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	kD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = kE
	Fn10155(m, b+2176, b+496, 245536, 3290280, 1)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	dh = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dh
	Fn10157(m, b+2288, b+480, 262944, 3290352)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	kF = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	kI = *(*int64)(unsafe.Add(a, uint32(l2)))
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = kM
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = kI
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = kH
	Fn9876(m, b+2000, b+464, b+448, b+432, b+416)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	kN = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = kO
	Fn10015(m, b+400)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	Fn10017(m, 42, 96824)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	kd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = kg
	Fn10155(m, b+2176, b+128, 245448, 3290784, 1)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = dc
	cv = c + l1
	dd = int64(*(*uint8)(unsafe.Add(a, uint32(cv)+144)))
	lD = *(*float64)(unsafe.Add(a, uint32(cv)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = lD
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dd
	kh = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kh
	Fn10157(m, b+2176, b+112, 236288, 3290856)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	ki = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = kl
	Fn10155(m, b+2336, b+96, 245536, 3290928, 1)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	km = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kn
	Fn10157(m, b+2320, b+80, 262944, 3291000)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	ko = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	kr = *(*int64)(unsafe.Add(a, uint32(l2)))
	ks = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = kv
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = kr
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = kq
	Fn9876(m, b+1984, b+64, b+48, b+32, b+16)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	kw = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b))) = kx
	Fn10015(m, b)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	z = base.I32_trunc_sat_f64_u(k8)
	goto ac
l:
	hj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = hk
	Fn9162(m, b+2176, b+1424, 290176, 3288840)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	goto ae
m:
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(l3))) = hw
	goto c
af:
	if cK == 0 {
		goto n
	}
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = hu
	el = Fn10003(m, b+1328)
	a = m.M
	if el == 0 {
		goto n
	}
	goto m
ag:
	B = base.I32_trunc_sat_f64_u(la)
	goto ah
o:
	hz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = hA
	Fn9162(m, b+2176, b+1312, 245536, 3288912)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	goto aj
ak:
	D = base.I32_trunc_sat_f64_u(lc)
	goto al
p:
	hH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = hI
	Fn9162(m, b+2176, b+1280, 290128, 3289056)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	goto an
q:
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = hQ
	Fn3265(m, b+2224, l1, b+1200)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	if hR != 1 {
		goto B
	}
	hS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if hS != 1 {
		goto B
	}
	le = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	lf = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.F64_gt(le, lf) == 0 {
		goto e
	}
aP:
	h = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	f = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	ey = base.B2i32(f != 1)
	if f != 1 {
		goto aQ
	}
	if base.F64_eq(h, float64(39)) != 0 {
		goto C
	}
h:
	ip = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = iq
	bR = 0
	lm = *(*float64)(unsafe.Add(a, uint32(l2)))
	ir = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ir == 7 {
		goto aR
	}
	L = bR
aS:
	if L == 0 {
		N = bR
		goto aT
	}
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(c+L)+6)))
	N = eM
aT:
	if N == 0 {
		goto D
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+3289416+N<<2&28)))
	if int32(uint32(as)>>16) != N {
		goto D
	}
	eN = *(*int32)(unsafe.Add(a, uint32(c+L)+12))
	bS = c + eN
	bT = as & 65535
	bU = bT << 3
	is = int64(*(*uint8)(unsafe.Add(a, uint32(bS+bT+bU&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = is
	ln = *(*float64)(unsafe.Add(a, uint32(bS+bU+as&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = ln
aU:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aX
	iv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = iy
	Fn9870(m, b+2208, b+944, b+928, b+912)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+2216))
	if eQ == 0 {
		goto aV
	}
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = iC
	Fn9166(m, b+2480, b+896, 127160, b+880, 3289488, 1)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = iE
	bV = 0
	lo = *(*float64)(unsafe.Add(a, uint32(l2)))
	iF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iF == 7 {
		goto aW
	}
	O = bV
aX:
	if O == 0 {
		P = bV
		goto aY
	}
	eS = int32(*(*uint16)(unsafe.Add(a, uint32(c+O)+6)))
	P = eS
aY:
	if P == 0 {
		goto E
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+3289560+P<<2&28)))
	if int32(uint32(at)>>16) != P {
		goto E
	}
	eT = *(*int32)(unsafe.Add(a, uint32(c+O)+12))
	bW = c + eT
	bX = at & 65535
	bY = bX << 3
	iG = int64(*(*uint8)(unsafe.Add(a, uint32(bW+bX+bY&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = iG
	lp = *(*float64)(unsafe.Add(a, uint32(bW+bY+at&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = lp
aZ:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cS
	Fn10157(m, b+2448, b+848, 3152, 3289632)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	eW = *(*int32)(unsafe.Add(a, uint32(b)+2488))
	if eW == 0 {
		goto a0
	}
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = iM
	Fn9166(m, b+2416, b+832, 131160, b+816, 3289704, 1)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	if f != 1 {
		goto a1
	}
	au = base.F64_eq(h, float64(41))
F:
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 2
	a2 = base.F64_convert_i32_u(au)
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = a2
	du = float64(0)
	if base.F64_gt(a2, du)|base.F64_lt(a2, du) != 0 {
		goto a2
	}
	if f != 1 {
		goto a3
	}
	av = base.F64_eq(h, float64(42))
G:
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = base.F64_convert_i32_u(av)
a2:
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = iO
	if f != 1 {
		goto a4
	}
	if base.F64_eq(h, float64(40)) != 0 {
		goto H
	}
	iP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = iQ
	Fn9907(m, b+2176, b+784)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	aw = 1
a5:
	if base.F64_ne(h, float64(39)) != 0 {
		e = aw
		goto b
	}
	g = aw
a6:
	iX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = iY
	b0 = 0
	lq = *(*float64)(unsafe.Add(a, uint32(l2)))
	iZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iZ == 7 {
		goto a7
	}
	R = b0
a8:
	if R == 0 {
		S = b0
		goto a9
	}
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+R)+6)))
	S = e4
a9:
	if S == 0 {
		goto I
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+3289776+S<<2&28)))
	if int32(uint32(ax)>>16) != S {
		goto I
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(c+R)+12))
	b1 = c + e5
	b2 = ax & 65535
	b3 = b2 << 3
	i0 = int64(*(*uint8)(unsafe.Add(a, uint32(b1+b2+b3&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = i0
	lr = *(*float64)(unsafe.Add(a, uint32(b1+b3+ax&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = lr
ba:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = cW
	e7 = 2
	b4 = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(b4<<1)+uint32(_consts[10]))))
	ay = b4 * 12
	T = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[11])))
	e8 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[12])))
	if uint32(e8) <= uint32(T) {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[11]))) = T + b5
	e9 = *(*int32)(unsafe.Add(a, _consts[13]))
	fa = 72
	*(*uint8)(unsafe.Add(a, uint32(e9+int32(uint32(T)>>4)))) = uint8(fa)
	j = T
bc:
	b6 = 0
	fc = *(*int32)(unsafe.Add(a, _consts[1]))
	U = fc + j
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = b6
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = e7
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = j + 16
	*(*int32)(unsafe.Add(a, uint32(U))) = b6
	b7 = c + j
	b8 = 1
	*(*int32)(unsafe.Add(a, uint32(b7))) = b8
	*(*int64)(unsafe.Add(a, uint32(b7)+16)) = -536561674111000
	Fn9120(m, b+2176, 2)
	a = m.M
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = i4
	ls = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	V = c + base.I32_trunc_sat_f64_u(ls)
	fd = 195
	*(*uint8)(unsafe.Add(a, uint32(V)+16)) = uint8(fd)
	*(*int64)(unsafe.Add(a, uint32(V)+24)) = 4688729760258326528
	*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(b8)
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	if b9 != 0 {
		goto bd
	}
	fe = Fn10115(m, 290248)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_convert_i32_u(fe)
	cY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cY
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = i7
	Fn9394(m, b+2176, b+720, 2219064, b+704)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
be:
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = i9
	Fn10112(m, j, 1, b+688)
	a = m.M
	cZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = cZ
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = base.F64_convert_i32_u(j)
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	jd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cZ
	je = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = je
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = jd
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = jc
	Fn9870(m, b+2016, b+672, b+656, b+640)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	if 1 < uint64(c0+-1) {
		goto bf
	}
	dv = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	dw = float64(0)
	if base.F64_gt(dv, dw)|base.F64_lt(dv, dw) == 1 {
		goto J
	}
	e = g
b:
	jt = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = jw
	ci = 0
	lx = *(*float64)(unsafe.Add(a, uint32(l2)))
	jx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jx == 7 {
		goto bg
	}
	aa = ci
bh:
	if aa == 0 {
		ab = ci
		goto bi
	}
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(c+aa)+6)))
	ab = fr
bi:
	if ab == 0 {
		goto K
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+3290424+ab<<2&28)))
	if int32(uint32(aB)>>16) != ab {
		goto K
	}
	fs = *(*int32)(unsafe.Add(a, uint32(c+aa)+12))
	cj = c + fs
	ck = aB & 65535
	cl = ck << 3
	jy = int64(*(*uint8)(unsafe.Add(a, uint32(cj+ck+cl&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = jy
	ly = *(*float64)(unsafe.Add(a, uint32(cj+cl+aB&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = ly
bj:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a0
	jB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = jG
	Fn9876(m, b+2176, b+368, b+352, b+336, b+320)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	jH = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = jI
	fv = *(*int32)(unsafe.Add(a, uint32(b)+2488))
	if fv == 0 {
		goto aN
	}
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = jM
	Fn9166(m, b+2176, b+304, 131176, b+288, 3290496, 1)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	jN = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = jQ
	cm = 0
	lz = *(*float64)(unsafe.Add(a, uint32(l2)))
	jR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jR == 7 {
		goto bk
	}
	ac = cm
bl:
	if ac == 0 {
		ad = cm
		goto bm
	}
	fx = int32(*(*uint16)(unsafe.Add(a, uint32(c+ac)+6)))
	ad = fx
bm:
	if ad == 0 {
		goto L
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+3290568+ad<<2&28)))
	if int32(uint32(aC)>>16) != ad {
		goto L
	}
	fy = *(*int32)(unsafe.Add(a, uint32(c+ac)+12))
	cn = c + fy
	co = aC & 65535
	cp = co << 3
	jS = int64(*(*uint8)(unsafe.Add(a, uint32(cn+co+cp&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = jS
	lA = *(*float64)(unsafe.Add(a, uint32(cn+cp+aC&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = lA
bn:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = c5
	jV = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = jW
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	if 1 < uint64(c7+-1) {
		goto bo
	}
	dA = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	dB = float64(0)
	aD = base.F64_gt(dA, dB) | base.F64_lt(dA, dB) ^ 1
M:
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 195
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j0
	if aD != 0 {
		goto bp
	}
	dC = float64(98120)
bq:
	if e != 0 {
		goto br
	}
	dD = float64(98120)
bs:
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = dD
	j1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	j2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = j5
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = j2
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j1
	Fn9876(m, l3, b+240, b+224, b+208, b+192)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	cq = 0
	lB = *(*float64)(unsafe.Add(a, uint32(l2)))
	j6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if j6 == 7 {
		goto bt
	}
	ae = cq
bu:
	if ae == 0 {
		af = cq
		goto bv
	}
	fC = int32(*(*uint16)(unsafe.Add(a, uint32(c+ae)+6)))
	af = fC
bv:
	if af == 0 {
		goto N
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+3290640+af<<2&28)))
	if int32(uint32(aE)>>16) != af {
		goto N
	}
	fD = *(*int32)(unsafe.Add(a, uint32(c+ae)+12))
	cr = c + fD
	cs = aE & 65535
	ct = cs << 3
	j7 = int64(*(*uint8)(unsafe.Add(a, uint32(cr+cs+ct&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = j7
	lC = *(*float64)(unsafe.Add(a, uint32(cr+ct+aE&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = lC
bw:
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c8
	Fn10157(m, b+2176, b+160, 97528, 3290712)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = i
	ka = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = ka
	k = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	if e != 0 {
		goto g
	}
	if i != 1 {
		goto bx
	}
	if base.F64_eq(k, float64(41)) != 0 {
		goto f
	}
	if base.F64_ne(k, float64(42)) != 0 {
		goto g
	}
f:
	goto aO
ao:
	if cN == 0 {
		goto e
	}
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = hO
	eu = Fn10003(m, b+1216)
	a = m.M
	if eu == 0 {
		goto e
	}
	goto q
B:
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = hW
	ew = Fn10149(m, b+1184, b+1168)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	if ew != 1 {
		goto e
	}
	goto aP
C:
	hX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = hY
	bF = 0
	lg = *(*float64)(unsafe.Add(a, uint32(l2)))
	hZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hZ == 7 {
		goto by
	}
	F = bF
bz:
	if F == 0 {
		G = bF
		goto bA
	}
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(c+F)+6)))
	G = ez
bA:
	if G == 0 {
		goto O
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+3289128+G<<2&28)))
	if int32(uint32(ap)>>16) != G {
		goto O
	}
	eA = *(*int32)(unsafe.Add(a, uint32(c+F)+12))
	bG = c + eA
	bH = ap & 65535
	bI = bH << 3
	h0 = int64(*(*uint8)(unsafe.Add(a, uint32(bG+bH+bI&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = h0
	lh = *(*float64)(unsafe.Add(a, uint32(bG+bI+ap&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = lh
bB:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = aR
	cO = 4687613068761366528
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = cO
	cP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aS
	h3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = h4
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cO
	Fn9870(m, b+2176, b+1136, b+1120, b+1104)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	bJ = 0
	li = *(*float64)(unsafe.Add(a, uint32(l2)))
	h5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if h5 == 7 {
		goto bC
	}
	H = bJ
bD:
	if H == 0 {
		I = bJ
		goto bE
	}
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(c+H)+6)))
	I = eD
bE:
	if I == 0 {
		goto P
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+3289200+I<<2&28)))
	if int32(uint32(aq)>>16) != I {
		goto P
	}
	eE = *(*int32)(unsafe.Add(a, uint32(c+H)+12))
	bK = c + eE
	bL = aq & 65535
	bM = bL << 3
	h6 = int64(*(*uint8)(unsafe.Add(a, uint32(bK+bL+bM&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = h6
	lj = *(*float64)(unsafe.Add(a, uint32(bK+bM+aq&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = lj
bF:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cQ
	Fn10157(m, b+2176, b+1072, 267688, 3289272)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = aT
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = h9
	if 1 < uint64(aT+-1) {
		goto bG
	}
	ds = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	dt = float64(0)
	if base.F64_gt(ds, dt)|base.F64_lt(ds, dt) == 1 {
		goto e
	}
Q:
	ic = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = id
	bN = 0
	lk = *(*float64)(unsafe.Add(a, uint32(l2)))
	ie = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ie == 7 {
		goto bH
	}
	J = bN
bI:
	if J == 0 {
		K = bN
		goto bJ
	}
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(c+J)+6)))
	K = eI
bJ:
	if K == 0 {
		goto R
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+3289344+K<<2&28)))
	if int32(uint32(ar)>>16) != K {
		goto R
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(c+J)+12))
	bO = c + eJ
	bP = ar & 65535
	bQ = bP << 3
	ig = int64(*(*uint8)(unsafe.Add(a, uint32(bO+bP+bQ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ig
	ll = *(*float64)(unsafe.Add(a, uint32(bO+bQ+ar&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = ll
bK:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aV
	ij = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = il
	im = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = im
	in = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = in
	io = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = io
	Fn9876(m, b+2176, b+1024, b+1008, b+992, b+976)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	goto h
aQ:
	if base.I32_wrap_i64(f) != 1 {
		goto h
	}
	if base.I32_trunc_sat_f64_u(h) != 39 {
		goto h
	}
	goto C
by:
	F = base.I32_trunc_sat_f64_u(lg)
	goto bz
O:
	h1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = h2
	Fn9162(m, b+2176, b+1152, 265360, 3289128)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	goto bB
bC:
	H = base.I32_trunc_sat_f64_u(li)
	goto bD
P:
	h7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = h8
	Fn9162(m, b+2176, b+1088, 268136, 3289200)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	goto bF
bG:
	if aT == 0 {
		goto Q
	}
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ib
	eH = Fn10003(m, b+1056)
	a = m.M
	if eH != 0 {
		goto e
	}
	goto Q
bH:
	J = base.I32_trunc_sat_f64_u(lk)
	goto bI
R:
	ih = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ii
	Fn9162(m, b+2176, b+1040, 290200, 3289344)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	goto bK
aR:
	L = base.I32_trunc_sat_f64_u(lm)
	goto aS
D:
	it = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = iu
	Fn9162(m, b+2176, b+960, 269176, 3289416)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	goto aU
S:
	if base.I32_wrap_i64(f) != 1 {
		e = Q
		goto b
	}
	if base.I32_trunc_sat_f64_u(h) != 39 {
		e = Q
		goto b
	}
	g = Q
	goto a6
a0:
	Fn10017(m, 42, 96824)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	Fn10017(m, 42, 96824)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	O = base.I32_trunc_sat_f64_u(lo)
	goto aX
E:
	iH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = iI
	Fn9162(m, b+2176, b+864, 245536, 3289560)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	goto aZ
a1:
	if base.I32_wrap_i64(f) != 1 {
		au = 0
		goto F
	}
	au = base.B2i32(base.I32_trunc_sat_f64_u(h) == 41)
	goto F
a3:
	if base.I32_wrap_i64(f) != 1 {
		av = 0
		goto G
	}
	av = base.B2i32(base.I32_trunc_sat_f64_u(h) == 42)
	goto G
H:
	cU = 4631107791820423168
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = cU
	cV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cV
	Fn3265(m, b+2176, l1, b+768)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = iW
	Fn9907(m, b+2176, b+752)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	bZ = 0
	if f != 1 {
		Q = bZ
		goto S
	}
	aw = bZ
	goto a5
a4:
	if base.I32_wrap_i64(f) != 1 {
		goto bL
	}
	if base.I32_trunc_sat_f64_u(h) == 40 {
		goto H
	}
bL:
	iR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = iS
	Fn9907(m, b+2176, b+800)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	Q = 1
	goto S
a7:
	R = base.I32_trunc_sat_f64_u(lq)
	goto a8
I:
	i1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = i2
	Fn9162(m, b+2176, b+736, 245184, 3289776)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	goto ba
bb:
	fb = Fn10019(m, b5, 72)
	a = m.M
	j = fb
	goto bc
bd:
	*(*uint16)(unsafe.Add(a, uint32(V)+6)) = uint16(b9)
	goto be
J:
	ca = 0
	lt = *(*float64)(unsafe.Add(a, uint32(l2)))
	jh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jh == 7 {
		goto bM
	}
	W = ca
bN:
	if W == 0 {
		X = ca
		goto bO
	}
	fi = int32(*(*uint16)(unsafe.Add(a, uint32(c+W)+6)))
	X = fi
bO:
	if X == 0 {
		goto T
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+3289848+X<<2&28)))
	if int32(uint32(az)>>16) != X {
		goto T
	}
	fj = *(*int32)(unsafe.Add(a, uint32(c+W)+12))
	cb = c + fj
	cc = az & 65535
	cd = cc << 3
	ji = int64(*(*uint8)(unsafe.Add(a, uint32(cb+cc+cd&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ji
	lu = *(*float64)(unsafe.Add(a, uint32(cb+cd+az&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = lu
bP:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c1
	Fn10157(m, b+2176, b+592, 97528, 3289920)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = aY
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = jl
	dx = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	if aY != 1 {
		goto bQ
	}
	if base.F64_eq(dx, float64(97)) != 0 {
		goto U
	}
	e = g
	goto b
bf:
	if c0 == 0 {
		e = g
		goto b
	}
	jf = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = jg
	fh = Fn10003(m, b+624)
	a = m.M
	if fh == 0 {
		e = g
		goto b
	}
	goto J
bM:
	W = base.I32_trunc_sat_f64_u(lt)
	goto bN
T:
	jj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = jk
	Fn9162(m, b+2176, b+608, 245536, 3289848)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	goto bP
U:
	ce = 0
	lv = *(*float64)(unsafe.Add(a, uint32(l2)))
	jm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jm == 7 {
		goto bR
	}
	Y = ce
bS:
	if Y == 0 {
		Z = ce
		goto bT
	}
	fm = int32(*(*uint16)(unsafe.Add(a, uint32(c+Y)+6)))
	Z = fm
bT:
	if Z == 0 {
		goto V
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+3289992+Z<<2&28)))
	if int32(uint32(aA)>>16) != Z {
		goto V
	}
	fn = *(*int32)(unsafe.Add(a, uint32(c+Y)+12))
	cf = c + fn
	cg = aA & 65535
	ch = cg << 3
	jn = int64(*(*uint8)(unsafe.Add(a, uint32(cf+cg+ch&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = jn
	lw = *(*float64)(unsafe.Add(a, uint32(cf+ch+aA&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = lw
bU:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = c3
	Fn10157(m, b+2176, b+560, 267624, 3290064)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = aZ
	jq = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = jq
	if 1 < uint64(aZ+-1) {
		goto bV
	}
	dy = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	dz = float64(0)
	if base.F64_gt(dy, dz)|base.F64_lt(dy, dz) != 1 {
		e = g
		goto b
	}
	goto A
bQ:
	if base.I32_wrap_i64(aY) != 1 {
		e = g
		goto b
	}
	if base.I32_trunc_sat_f64_u(dx) != 97 {
		e = g
		goto b
	}
	goto U
bR:
	Y = base.I32_trunc_sat_f64_u(lv)
	goto bS
V:
	jo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = jp
	Fn9162(m, b+2176, b+576, 268136, 3289992)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	goto bU
bV:
	if aZ == 0 {
		e = g
		goto b
	}
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = js
	fq = Fn10003(m, b+544)
	a = m.M
	if fq != 0 {
		goto A
	}
	e = g
	goto b
bg:
	aa = base.I32_trunc_sat_f64_u(lx)
	goto bh
K:
	jz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = jA
	Fn9162(m, b+2176, b+384, 290272, 3290424)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	goto bj
bk:
	ac = base.I32_trunc_sat_f64_u(lz)
	goto bl
L:
	jT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = jU
	Fn9162(m, b+2176, b+272, 245008, 3290568)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	goto bn
bo:
	if base.B2i32(c7 == 0) != 0 {
		aD = 1
		goto M
	}
	jX = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = jY
	fA = Fn10003(m, b+256)
	a = m.M
	aD = base.B2i32(fA == 0)
	goto M
bp:
	dC = float64(98096)
	goto bq
br:
	dD = dC
	goto bs
bt:
	ae = base.I32_trunc_sat_f64_u(lB)
	goto bu
N:
	j8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j9
	Fn9162(m, b+2176, b+176, 245536, 3290640)
	a = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	goto bw
g:
	da = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	if 1 < uint64(da+-1) {
		goto bW
	}
	dE = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	dF = float64(0)
	if base.F64_gt(dE, dF)|base.F64_lt(dE, dF) != 1 {
		goto c
	}
bX:
	if i != 1 {
		goto bY
	}
	if base.F64_ne(k, float64(40)) != 0 {
		goto c
	}
	goto f
bx:
	cu = base.I32_trunc_sat_f64_u(k)
	fG = base.B2i32(base.I32_wrap_i64(i) != 1)
	if base.I32_wrap_i64(i) != 1 {
		goto bZ
	}
	if cu == 41 {
		goto f
	}
bZ:
	if base.I32_wrap_i64(i) != 1 {
		goto g
	}
	if cu == 42 {
		goto f
	}
	goto g
bW:
	if da == 0 {
		goto c
	}
	kb = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = kc
	fH = Fn10003(m, b+144)
	a = m.M
	if fH == 0 {
		goto c
	}
	goto bX
bY:
	if base.I32_wrap_i64(i) != 1 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(k) != 40 {
		goto c
	}
	goto f
	goto f
}
func Fn3901(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bW, b, bX, bY, bZ, f, e, d, b0, b1, b2, F, b3, b4, b5, b6 int32
	var G, b7, b8, b9, ca, H, cb, cc, cd, ce, I, cf, cg, ch, ci, J int32
	var cj, ck, cl, cm, cn, co, K, L, cp, cq, cr, cs, N, ct, cu, cv int32
	var cw, cx, O, cy, cz, cA, P, cB, cC, cD, cE, cF, cG, cH, Q, R int32
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var cY, cZ, c0, S, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc int32
	var T, U, dd, de, df, V, W, dg, dh, di, dj, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ int32
	var c, dR, dS, X, dT, dU, Y, dV, dW, dX, dY, dZ, Z, d0, d1, aa int64
	var ab, d2, d3, ac, ad, d4, d5, ae, d6, d7, af, ag, d8, d9, ah, ea int64
	var eb, r, ec, ai, ed, ee, aj, ef, eg, ak, al, eh, ei, ej, ek, el int64
	var am, em, en, an, eo, ep, ao, eq, er, es, ap, et, eu, aq, ev, ew int64
	var ar, ex, as, ey, ez, at, eA, eB, au, eC, eD, eE, eF, eG, eH, eI int64
	var eJ, eK, eL, i, eM, eN, eO, eP, eQ, eR, eS, eT, eU, av, aw, s int64
	var eV, eW, eX, eY, eZ, e0, ax, ay, e1, e2, e3, az, aA, e4, e5, j int64
	var e6, e7, e8, e9, fa, fb, fc, fd, fe, aB, aC, aD, ff, fg, fh, fi int64
	var fj, fk, aE, aF, aG, fl, fm, aH, aI, fn, fo, fp, fq, fr, fs, ft int64
	var aJ, aK, aL, fu, fv, aM, aN, fw, fx, fy, fz, fA, fB, fC, aO, aP int64
	var aQ, fD, fE, aR, aS, fF, fG, fH, fI, fJ, fK, fL, aT, aU, aV, fM int64
	var fN, fO, fP, fQ, fR, fS, t, fT, fU, fV, fW, fX, fY, fZ, f0, f1 int64
	var aW, aX, f2, f3, aY, aZ, a0, f4, f5, a1, f6, f7, f8, f9, ga, gb int64
	var gc, a2, a3, a4, gd, ge, a5, gf, gg, a6, gh, gi, gj, gk, gl, a7 int64
	var a8, u, gm, a9, gn, gp, gq, k, ba, bb, gr, gs, gt, gu, gv, gw int64
	var gx, gy, gz, bc, bd, gA, gB, be, bf, gC, gD, gE, l, bg, bh, gF int64
	var gG, gH, gI, gJ, gK, gL, gM, gN, bi, bj, bk, bl, gO, gP, gQ, bm int64
	var bn, bo, gR, gS, gT, gU, bp, gV, gW, gX, gY, gZ, g0, g1, g2, g3 int64
	var g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj int64
	var hk, hl, hm, hn, ho, hp, hq, bq, br, v, hr, hs, ht, hu, bs, bt int64
	var hv, hw, hx, hy, bu, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ int64
	var hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, bv, bw, w, hW int64
	var hX, hY, hZ, bx, h0, h1, h2, by, bz, bA, h3, h4, h5, h6, g, h7 int64
	var n, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in int64
	var io, ip, iq, ir, o, p, is, it, iu, iv, iw, ix, iy, iz, iA, iB int64
	var iC, bB, bC, x, iD, iE, iF, iG, bD, bE, iH, iI, iJ, iK, h, iL int64
	var q, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0 int64
	var i1, i2, i3, i4, i5, i6, i7, bF, bG, y, i8, i9, ja, jb int64
	var jc, bH, bI, bJ, bK, jd, je, jf, bL, bM, bN, jg, jh, bO, ji, bP float64
	var jj, jk, bQ, bR, bS, bT, bU, bV, z, A, B, C, D, E float64
	bW = m.G0
	b = bW - 5632
	m.G0 = b
	if 33030144 <= uint32(b+3568) {
		goto g
	}
	bX = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bX-(b+3568)) < 131073 {
		goto g
	}
	Fn8678(m, b+3568)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = c
	dR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = dS
	Fn10157(m, b+3552, b+1872, 125304, 5705736)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+3560))
	if f|128 != 195 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	jc = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	d = e + base.I32_trunc_sat_f64_u(jc)
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	switch b0 + -7 {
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
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695046248401469440
c:
	m.G0 = b + 5632
	return
a:
	return
h:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = bT
	bx = 67
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = bx
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = h2
	Fn10157(m, b+5616, b+704, 747848, 5706240)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = by
	Fn3900(m, b+3376, l1, b+688)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	if 1 < uint64(bA+-1) {
		goto L
	}
	bU = *(*float64)(unsafe.Add(a, uint32(b)+3376))
	bV = float64(0)
	if base.F64_gt(bU, bV)|base.F64_lt(bU, bV) == 1 {
		goto i
	}
j:
	iJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = iK
	Fn10157(m, b+5616, b+528, 747848, 5706528)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = h
	iL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = iL
	if h == 0 {
		goto M
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	if h != 7 {
		q = h
		E = D
		goto k
	}
	if base.I32_trunc_sat_f64_u(D) != 0 {
		q = h
		E = D
		goto k
	}
M:
	q = 67
	E = float64(791104)
k:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = q
	if q&4294967167 != 67 {
		goto N
	}
	iM = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = iN
O:
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = iT
	Fn10157(m, b+3488, b+496, 724936, 5706600)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	iU = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = iV
	Fn9896(m, b+3472, b+480)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if iW&4294967167 != 67 {
		goto P
	}
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = iY
Q:
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	if i3&4294967167 != 67 {
		goto R
	}
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i5
l:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = bG
	y = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = 4695042537549725696
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = i9
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = 4695042812427632640
	ja = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = jb
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = 4695042881147109376
	Fn10143(m, l0, 7, b+2656)
	a = m.M
	goto c
m:
	bT = float64(791048)
	goto h
n:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = bQ
	bl = 67
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = bl
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gQ
	Fn10157(m, b+5616, b+1040, 747848, 5706744)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bm
	Fn3900(m, b+3328, l1, b+1024)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	if 1 < uint64(bo+-1) {
		goto S
	}
	bR = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	bS = float64(0)
	if base.F64_gt(bR, bS)|base.F64_lt(bR, bS) == 1 {
		goto o
	}
p:
	hx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hy
	Fn10157(m, b+5616, b+864, 747848, 5707032)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bu
	hz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = hz
	if bu&4294967167 != 67 {
		goto T
	}
	hA = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = hB
U:
	hE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hH
	Fn10157(m, b+3504, b+832, 725136, 5707104)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hJ
	Fn9896(m, b+3488, b+816)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	hK = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	if hK&4294967167 != 67 {
		goto V
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = hM
W:
	hP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	if hR&4294967167 != 67 {
		goto X
	}
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = hT
Y:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = bw
	w = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = 4695043362183446528
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = hX
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4695042812427632640
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = hZ
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = 4695042881147109376
	Fn10143(m, l0, 7, b+2400)
	a = m.M
	goto c
q:
	bQ = float64(791144)
	goto n
d:
	bf = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = bf
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(l1)
	V = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(V)
	W = e + V
	gC = int64(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[17]))))
	jk = *(*float64)(unsafe.Add(a, uint32(W)+uint32(_consts[18])))
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = jk
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gE
	Fn10157(m, b+3488, b+368, 473728, 5706096)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = l
	bg = 4695041850354958336
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = bg
	bh = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bg
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gI
	Fn9876(m, b+3472, b+352, b+336, b+320, b+304)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if gJ&4294967167 != 67 {
		goto Z
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = gL
aa:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = bj
	bk = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = 4695041644196528128
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = 4695041919074435072
	Fn10143(m, l0, 3, b+2912)
	a = m.M
	goto c
r:
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = u
	gm = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = gm
	a9 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = a9
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_convert_i32_u(l1)
	T = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = base.F64_convert_i32_u(T)
	U = e + T
	gn = int64(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[17]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = gn
	jj = *(*float64)(unsafe.Add(a, uint32(U)+uint32(_consts[18])))
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = jj
	gp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gq
	Fn10157(m, b+3424, b+1696, 212688, 5708040)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = k
	ba = 4695041850354958336
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ba
	bb = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ba
	gr = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gu
	Fn9876(m, b+3408, b+1680, b+1664, b+1648, b+1632)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	gv = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	if gv&4294967167 != 67 {
		goto ab
	}
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = gx
ac:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = 4695045767365132288
	gA = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gB
	be = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = 4691705451039948800
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = be
	Fn10143(m, l0, 5, b+1984)
	a = m.M
	goto c
s:
	u = 67
	bP = float64(791480)
	goto r
ad:
	gf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = gg
	Fn10157(m, b+5616, b+1568, 747848, 5708184)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = a6
	gh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = gh
	if a6&4294967167 != 67 {
		goto ae
	}
	gi = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = gj
af:
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = 4695046385840422912
	Fn10143(m, l0, 3, b+1888)
	a = m.M
	goto c
ag:
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = a4
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ge
	a5 = 4694458215839039488
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = a4
	da = Fn10130(m, b+1600, b+1584)
	a = m.M
	if da != 0 {
		goto ad
	}
	goto b
t:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = 4695046042243039232
	Fn10143(m, l0, 3, b+1936)
	a = m.M
	goto c
ah:
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = gc
	Fn9072(m, b+5616, b+1808)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto t
u:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 4607182418800017408
	a1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a1
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if f6 != a1 {
		goto ai
	}
	ji = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	if base.F64_gt(ji, float64(1)) == 0 {
		goto v
	}
	goto s
aj:
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = f5
	Fn9872(m, b+3520, b+1744)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto u
w:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = aZ
	a0 = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4695045286328795136
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = 4695045492487225344
	Fn10143(m, l0, 3, b+2112)
	a = m.M
	goto c
ak:
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = f3
	Fn9072(m, b+5616, b+1488)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto w
al:
	fl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fm
	Fn10157(m, b+5616, b+1376, 444352, 5707320)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aH
	cQ = Fn10129(m, b+1360, 722592, 9)
	a = m.M
	if cQ == 0 {
		goto am
	}
	fn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fo
	Fn10157(m, b+3520, b+1344, 722640, 5707392)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	fp = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if fp&4294967167 != 67 {
		goto an
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = fr
ao:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aK
	aL = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = 4695043568341876736
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = 4695044049378213888
	Fn10143(m, l0, 3, b+2304)
	a = m.M
	goto c
x:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aF
	aG = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = 4695043568341876736
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = 4695043774500306944
	Fn10143(m, l0, 3, b+2352)
	a = m.M
	goto c
ap:
	fj = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fk
	Fn9072(m, b+5616, b+1392)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto x
e:
	bQ = float64(791160)
	goto n
aq:
	if r == 0 {
		goto e
	}
	fh = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fi
	cN = Fn10003(m, b+1056)
	a = m.M
	if cN != 0 {
		goto q
	}
	goto e
f:
	bT = float64(791064)
	goto h
ar:
	if af == 0 {
		goto f
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fg
	cM = Fn10003(m, b+720)
	a = m.M
	if cM != 0 {
		goto m
	}
	goto f
as:
	eX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eY
	Fn10157(m, b+3536, b+400, 473728, 5705952)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+3544))
	if cF != 72 {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 1
	jf = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	cG = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(jf))))
	bL = base.F64_convert_i32_u(cG)
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = bL
	bN = bL
au:
	if base.F64_eq(bN, float64(1)) != 0 {
		goto y
	}
	goto d
z:
	eH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = base.F64_convert_i32_u(l1)
	P = e + l1
	eJ = int64(*(*uint8)(unsafe.Add(a, uint32(P)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = eJ
	je = *(*float64)(unsafe.Add(a, uint32(P)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = je
	eK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eL
	Fn10157(m, b+3472, b+64, 45304, 5705880)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	eM = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eP
	Fn9870(m, b+3456, b+48, b+32, b+16)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if eQ&4294967167 != 67 {
		goto av
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = eS
aw:
	av = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = aw
	s = 67
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = 4695040819562807296
	eV = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = 4695041025721237504
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = 4695041231879667712
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = s
	Fn10143(m, l0, 5, b+3072)
	a = m.M
	goto c
ax:
	eF = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eG
	Fn9072(m, b+5616, b+80)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	goto z
F:
	if f != 195 {
		goto ay
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	O = cw
az:
	if O != 105 {
		goto b
	}
	as = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = as
	ey = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = ez
	at = 4694457872241655808
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = as
	cy = Fn10130(m, b+1856, b+1840)
	a = m.M
	if cy == 0 {
		goto b
	}
	eA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = eB
	Fn10157(m, b+5616, b+1824, 747848, 5708112)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = au
	eC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = eC
	if au&4294967167 != 67 {
		goto ah
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = eE
	goto t
K:
	if f != 195 {
		goto aA
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	N = cr
aB:
	if N != 117 {
		goto b
	}
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = ap
	et = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = eu
	aq = 4694725259725635584
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ap
	ct = Fn10130(m, b+1792, b+1776)
	a = m.M
	if ct == 0 {
		goto b
	}
	ev = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ew
	Fn10157(m, b+5616, b+1760, 212688, 5707968)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ar
	ex = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ex
	if base.I32_wrap_i64(ar) != 72 {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 1
	jd = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	cv = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(jd))))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(cv)
	goto u
J:
	if f != 195 {
		goto aC
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	K = cn
aD:
	L = K & 65535
	if L == 105 {
		goto ag
	}
	if L != 110 {
		goto b
	}
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = am
	em = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = en
	an = 4694674613471281152
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = am
	cp = Fn10130(m, b+1536, b+1520)
	a = m.M
	if cp == 0 {
		goto b
	}
	eo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ep
	Fn10157(m, b+5616, b+1504, 748272, 5707896)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ao
	eq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = eq
	if ao&4294967167 != 67 {
		goto ak
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = es
	goto w
I:
	if f != 195 {
		goto aE
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	J = ch
aF:
	if J != 105 {
		goto b
	}
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = ai
	ed = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ee
	aj = 4694691106145697792
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ai
	cj = Fn10130(m, b+1472, b+1456)
	a = m.M
	if cj == 0 {
		goto b
	}
	ef = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = eg
	Fn10157(m, b+5616, b+1440, 444352, 5707176)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ak
	cl = Fn10129(m, b+1424, 726216, 11)
	a = m.M
	if cl == 0 {
		goto al
	}
	eh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ei
	Fn10157(m, b+3520, b+1408, 142880, 5707248)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if ej&4294967167 != 67 {
		goto ap
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = el
	goto x
E:
	if f != 195 {
		goto aG
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	I = cd
aH:
	if I != 116 {
		goto b
	}
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = ag
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d9
	ah = 4694672758045409280
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ag
	cf = Fn10130(m, b+1104, b+1088)
	a = m.M
	if cf == 0 {
		goto b
	}
	ea = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = eb
	Fn10157(m, b+5616, b+1072, 723208, 5706672)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = r
	ec = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ec
	if 1 < uint64(r+-1) {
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
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	H = b9
aJ:
	if H != 116 {
		goto b
	}
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = ad
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d5
	ae = 4694671040058490880
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ad
	cb = Fn10130(m, b+768, b+752)
	a = m.M
	if cb == 0 {
		goto b
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d7
	Fn10157(m, b+3536, b+736, 723208, 5706168)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	if 1 < uint64(af+-1) {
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
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	G = b5
aL:
	if G != 105 {
		goto b
	}
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = Z
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d1
	aa = 4694544596221296640
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = Z
	b7 = Fn10130(m, b+432, b+416)
	a = m.M
	if b7 != 0 {
		goto as
	}
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = ab
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d3
	ac = 4694350532418994176
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	b8 = Fn10130(m, b+160, b+144)
	a = m.M
	if b8 == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695046248401469440
	goto c
G:
	if f != 195 {
		goto aM
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	F = b1
aN:
	if F != 105 {
		goto b
	}
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = X
	dT = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dU
	Y = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = X
	b3 = Fn10130(m, b+128, b+112)
	a = m.M
	if b3 == 0 {
		goto b
	}
	dV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dW
	Fn10157(m, b+3536, b+96, 232304, 5705808)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	if dX&4294967167 != 67 {
		goto ax
	}
	dY = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = dZ
	goto z
aM:
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	F = b2
	goto aN
aK:
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	G = b6
	goto aL
aI:
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	H = ca
	goto aJ
aG:
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	I = ce
	goto aH
aE:
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	J = ci
	goto aF
aC:
	co = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	K = co
	goto aD
aA:
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	N = cs
	goto aB
ay:
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	O = cx
	goto az
av:
	eT = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b))) = eU
	Fn9072(m, b+5616, b)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	goto aw
y:
	ay = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = ay
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = base.F64_convert_i32_u(l1)
	Q = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = base.F64_convert_i32_u(Q)
	R = e + Q
	e1 = int64(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[19]))))
	jg = *(*float64)(unsafe.Add(a, uint32(R)+uint32(_consts[20])))
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = jg
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e3
	Fn10157(m, b+3456, b+272, 473728, 5706024)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = az
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = az
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e5
	Fn9878(m, b+3440, b+256, b+240)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e9
	Fn9870(m, b+3424, b+224, b+208, b+192)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	fa = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if fa&4294967167 != 67 {
		goto aO
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = fc
aP:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = aC
	aD = 67
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = 4695040819562807296
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = 4695041438038097920
	Fn10143(m, l0, 3, b+2992)
	a = m.M
	goto c
aQ:
	if base.I32_wrap_i64(ax) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(bM) != 1 {
		goto d
	}
	goto y
at:
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e0
	Fn9872(m, b+3520, b+384)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	ax = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if ax != 1 {
		goto aQ
	}
	bN = bM
	goto au
aO:
	fd = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fe
	Fn9072(m, b+5616, b+176)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto aP
am:
	fu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fv
	Fn10157(m, b+5616, b+1312, 444352, 5707464)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aM
	cU = Fn10129(m, b+1296, 206696, 8)
	a = m.M
	if cU == 0 {
		goto aR
	}
	fw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fx
	Fn10157(m, b+3520, b+1280, 206696, 5707536)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	fy = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if fy&4294967167 != 67 {
		goto aS
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = fA
aT:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aP
	aQ = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = 4695043568341876736
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = 4695044324256120832
	Fn10143(m, l0, 3, b+2256)
	a = m.M
	goto c
an:
	fs = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ft
	Fn9072(m, b+5616, b+1328)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto ao
aR:
	fD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fE
	Fn10157(m, b+5616, b+1248, 444352, 5707608)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aR
	cY = Fn10129(m, b+1232, 244120, 5)
	a = m.M
	if cY == 0 {
		goto aU
	}
	fF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fG
	Fn10157(m, b+3520, b+1216, 137896, 5707680)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if fH&4294967167 != 67 {
		goto aV
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = fJ
aW:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aU
	aV = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = 4695044599134027776
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = 4695044874011934720
	Fn10143(m, l0, 3, b+2208)
	a = m.M
	goto c
aS:
	fB = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fC
	Fn9072(m, b+5616, b+1264)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto aT
aU:
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(l1)
	S = e + l1
	fM = int64(*(*uint8)(unsafe.Add(a, uint32(S)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = fM
	jh = *(*float64)(unsafe.Add(a, uint32(S)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = jh
	fN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fO
	Fn10157(m, b+3504, b+1184, 444352, 5707752)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fS
	Fn9878(m, b+5616, b+1168, b+1152)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if t == 0 {
		goto A
	}
	bO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if t != 7 {
		goto aX
	}
	if base.I32_trunc_sat_f64_u(bO) == 0 {
		goto A
	}
aX:
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = bO
aY:
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	if fX&4294967167 != 67 {
		goto aZ
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = fZ
a0:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = 4695045148889841664
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = 0
	Fn10143(m, l0, 3, b+2160)
	a = m.M
	goto c
aV:
	fK = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fL
	Fn9072(m, b+5616, b+1200)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto aW
A:
	fT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fU
	Fn10157(m, b+3472, b+1136, 444352, 5707824)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = fW
	goto aY
aZ:
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = f1
	Fn9072(m, b+5616, b+1120)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto a0
v:
	u = 195
	bP = float64(0)
	goto r
ai:
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ga
	c7 = Fn10149(m, b+1728, b+1712)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	if c7 == 1 {
		goto s
	}
	goto v
ae:
	gk = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gl
	Fn9072(m, b+5616, b+1552)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto af
ab:
	gy = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gz
	Fn9072(m, b+5616, b+1616)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto ac
Z:
	gM = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gN
	Fn9072(m, b+5616, b+288)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto aa
o:
	gT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gU
	Fn10157(m, b+5616, b+992, 747848, 5706816)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bp
	gV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = gV
	if bp&4294967167 != 67 {
		goto a1
	}
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = gX
a2:
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = g3
	Fn10157(m, b+3504, b+960, 725136, 5706888)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = g5
	Fn9896(m, b+3488, b+944)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	if g6&4294967167 != 67 {
		goto a3
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = g8
a4:
	hb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = he
	Fn10157(m, b+3456, b+912, 760424, 5706960)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	hf = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if hf&4294967167 != 67 {
		goto a5
	}
	hg = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = hh
a6:
	hk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	if hm&4294967167 != 67 {
		goto a7
	}
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ho
a8:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = br
	v = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = 4695043362183446528
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = hs
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = 4695042812427632640
	ht = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = hu
	bs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = bs
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = bt
	hv = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = hw
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = 4695042881147109376
	Fn10143(m, l0, 9, b+2512)
	a = m.M
	goto c
S:
	if bo == 0 {
		goto p
	}
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gS
	dl = Fn10003(m, b+1008)
	a = m.M
	if dl == 0 {
		goto p
	}
	goto o
a1:
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gZ
	Fn9072(m, b+5616, b+976)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto a2
a3:
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ha
	Fn9072(m, b+5616, b+928)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto a4
a5:
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hj
	Fn9072(m, b+5616, b+896)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto a6
a7:
	hp = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hq
	Fn9072(m, b+5616, b+880)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto a8
T:
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hD
	Fn9072(m, b+5616, b+848)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto U
V:
	hN = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hO
	Fn9072(m, b+5616, b+800)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto W
X:
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hV
	Fn9072(m, b+5616, b+784)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto Y
i:
	h5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = h6
	Fn10157(m, b+5616, b+656, 747848, 5706312)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = g
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = h7
	if g == 0 {
		goto a9
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	if g != 7 {
		n = g
		A = z
		goto B
	}
	if base.I32_trunc_sat_f64_u(z) != 0 {
		n = g
		A = z
		goto B
	}
a9:
	n = 67
	A = float64(791104)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = n
	if n&4294967167 != 67 {
		goto ba
	}
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = h9
bb:
	ic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ig
	Fn10157(m, b+3488, b+624, 724936, 5706384)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	ih = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ii
	Fn9896(m, b+3472, b+608)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if ij&4294967167 != 67 {
		goto bc
	}
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = il
bd:
	io = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ir
	Fn10157(m, b+3440, b+576, 760424, 5706456)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	if o == 0 {
		goto be
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+3440))
	if o != 7 {
		p = o
		C = B
		goto C
	}
	if base.I32_trunc_sat_f64_u(B) != 0 {
		p = o
		C = B
		goto C
	}
be:
	p = 67
	C = float64(790184)
C:
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = p
	if p&4294967167 != 67 {
		goto bf
	}
	is = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = it
bg:
	iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	if iy&4294967167 != 67 {
		goto bh
	}
	iz = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = iA
bi:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = bC
	x = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = 4695042537549725696
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = iE
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = 4695042812427632640
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = iG
	bD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bD
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bE
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = iI
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = 4695042881147109376
	Fn10143(m, l0, 9, b+2768)
	a = m.M
	goto c
L:
	if bA == 0 {
		goto j
	}
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = h4
	dC = Fn10003(m, b+672)
	a = m.M
	if dC == 0 {
		goto j
	}
	goto i
ba:
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ib
	Fn9072(m, b+5616, b+640)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto bb
bc:
	im = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = in
	Fn9072(m, b+5616, b+592)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto bd
bf:
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = iv
	Fn9072(m, b+5616, b+560)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto bg
bh:
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = iC
	Fn9072(m, b+5616, b+544)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto bi
N:
	iO = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = iP
	Fn9072(m, b+5616, b+512)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto O
P:
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = i0
	Fn9072(m, b+5616, b+464)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto Q
R:
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = i7
	Fn9072(m, b+5616, b+448)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn4136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var bx, b, by, bz, bA, c, U, bB, bC, V, bD, W, f, X, y, bE int32
	var bF, bG, Y, bH, bI, bJ, bK, bL, bM, z, bN, bO, bP, bQ, Z, j int32
	var bR, k, A, bS, aa, ab, ac, bT, l, bU, ad, B, bV, bW, bX, bY int32
	var bZ, b0, b1, b2, b3, b4, ae, n, b5, o, C, b6, af, ag, ah, b7 int32
	var p, b8, ai, D, b9, ca, cb, aj, q, cc, r, E, cd, ak, al, am int32
	var ce, an, ao, g, ap, F, cf, cg, ch, aq, ci, cj, ck, cl, cm, ar int32
	var s, cn, t, G, co, as, at, au, cp, cq, av, u, cr, v, H, cs int32
	var aw, ax, ay, ct, cu, cv, cw, az, w, cx, x, I, cy, aA, aB, aC int32
	var cz, cA, cB, cC int32
	var e, cD, cE, aD, cF, cG, cH, aE, cI, cJ, aF, h, cK, cL, cM, cN int64
	var aG, cO, cP, aH, cQ, cR, J, cS, aI, aJ, cT, cU, cV, cW, cX, cY int64
	var cZ, c0, c1, c2, aK, aL, c3, c4, aM, c5, c6, c7, c8, c9, da, db int64
	var dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, aN, aO int64
	var K, aP, aQ, dq, dr, ds, dt, du, dv, aR, aS, dw, dx, aT, aU, aV int64
	var aW, dy, dz, dA, dB, dC, dD, aX, aY, aZ, dE, a0, dF, dG, dH, dI int64
	var dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, a1, a2, dW int64
	var dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec int64
	var ed, ee, a3, a4, L, a5, a6, ef, eg, eh, ei, ej, ek, a7, el, em int64
	var a8, a9, ba, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, bb int64
	var bc, i, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM int64
	var eN, eO, eP, eQ, bd, be, eR, bf, eS, eT, eU, eV, eW, eX, eY, eZ int64
	var e0, e1, e2, e3, e4, e5, e6, N, e7, e8, e9, fa, fb, fc, fd, O int64
	var P, Q, R, bg, bh, fe, ff, bi, fg, fh, fi, bj, fj, fk, fl, fm int64
	var fn, fo, fp, fq, bk, bl, fr, fs, bm, bn, bo, bp, ft, fu, fv, fw int64
	var d, fx, bq, fy, br, bs, fz, fA, fB, fC, fD, fE, S, fF, fG, T float64
	var fH, fI, fJ, fK, fL, bt, bu, fM, fN, bv, bw, fO, fP float64
	bx = m.G0
	b = bx - 3632
	m.G0 = b
	if 33030144 <= uint32(b+1584) {
		goto l
	}
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(by-(b+1584)) < 131073 {
		goto l
	}
	Fn8678(m, b+1584)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
l:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = e
	cD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cE
	Fn10157(m, b+1552, b+1184, 151544, 3796872)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = 4681425292198150144
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aD
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cF
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	U = base.I32_wrap_i64(aD)
	d = float64(0)
B:
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = d
	if U == 72 {
		goto C
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cH
	Fn9872(m, b+1520, b+1168)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	if base.I32_wrap_i64(aE) == 4 {
		goto D
	}
	if aE == 1 {
		V = b + 1520
		goto E
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cJ
	Fn9067(m, b+1360, b+1152)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	V = b + 1360
E:
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = 1
	fx = *(*float64)(unsafe.Add(a, uint32(V)))
	bq = base.F64_add(fx, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = bq
	if base.F64_lt(d, bq) == 0 {
		goto m
	}
F:
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = d
	if U&-129 != 67 {
		goto G
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dL
	Fn9060(m, b+1360, b+1008, b+992)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dN
d:
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dV
	Fn10157(m, b+1360, b+656, 3152, 3796944)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a1
	Fn10157(m, b+1440, b+640, 151256, 3797016)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	if dW&4294967167 != 67 {
		goto H
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d0
	Fn10122(m, b+1424, b+592, b+576)
	a = m.M
I:
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = ea
	ae = 0
	fF = *(*float64)(unsafe.Add(a, uint32(l2)))
	eb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eb == 7 {
		goto J
	}
	n = ae
K:
	if n == 0 {
		o = ae
		goto L
	}
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = b5
L:
	if o == 0 {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+3797088+o<<2&28)))
	if int32(uint32(C)>>16) != o {
		goto n
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	af = c + b6
	ag = C & 65535
	ah = ag << 3
	ec = int64(*(*uint8)(unsafe.Add(a, uint32(af+ag+ah&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ec
	fG = *(*float64)(unsafe.Add(a, uint32(af+ah+C&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = fG
M:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = a3
	T = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	L = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	if L&-129 != 67 {
		goto N
	}
	p = -32
O:
	b8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[21])))
	if b8 != base.I32_trunc_sat_f64_u(T) {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[22]))) = 0
P:
	ai = p + 4
	if ai != 0 {
		p = ai
		goto O
	}
N:
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = L
	D = base.I32_wrap_i64(L)
	if D < 6 {
		goto e
	}
	if base.B2i32(base.I32_trunc_sat_f64_u(T) == 0)&base.B2i32(D == 7) != 0 {
		goto e
	}
	if D|128 == 195 {
		goto e
	}
	a5 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = a5
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = a6
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a6
	Fn9293(m, b+1360, b+544, b+528)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ei
Q:
	a7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = a7
	el = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = em
	a8 = 4687719721389260800
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a7
	Fn9233(m, b+1408, b+512, b+496)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	a9 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = a9
	ba = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ba
	en = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eq = *(*int64)(unsafe.Add(a, uint32(l2)))
	er = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ep
	Fn9876(m, b+1360, b+480, b+464, b+448, b+432)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = eu
	aj = 0
	fH = *(*float64)(unsafe.Add(a, uint32(l2)))
	ev = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ev == 7 {
		goto R
	}
	q = aj
S:
	if q == 0 {
		r = aj
		goto T
	}
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = cc
T:
	if r == 0 {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+3797160+r<<2&28)))
	if int32(uint32(E)>>16) != r {
		goto o
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	ak = c + cd
	al = E & 65535
	am = al << 3
	ew = int64(*(*uint8)(unsafe.Add(a, uint32(ak+al+am&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ew
	fI = *(*float64)(unsafe.Add(a, uint32(ak+am+E&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = fI
U:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = d
	an = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if an != 72 {
		goto V
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto p
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto p
	}
	g = base.I32_trunc_sat_f64_u(d)
W:
	if 2147483646 < uint32(g) {
		goto q
	}
	if base.F64_ne(d, base.F64_convert_i32_u(g)) != 0 {
		goto q
	}
	fJ = *(*float64)(unsafe.Add(a, uint32(l4)))
	ap = base.I32_trunc_sat_f64_u(fJ)
	F = c + ap
	cf = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(cf) <= uint32(g) {
		goto f
	}
	cg = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(cg) <= uint32(g) {
		goto f
	}
	ch = *(*int32)(unsafe.Add(a, uint32(F)+4))
	i = *(*int64)(unsafe.Add(a, uint32(c+ch+g<<3)))
	if i == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(i) {
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = i
g:
	be = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = be
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = eR
	if base.I32_wrap_i64(be) != 0 {
		goto Y
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(ap)
	bf = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bf
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eS
	Fn9424(m, b+1360, b+304, g)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = eU
Y:
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = eW
h:
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eZ
	Fn9870(m, b+1360, b+288, b+272, b+256)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = 4683344489744433152
	ar = 0
	fK = *(*float64)(unsafe.Add(a, uint32(l2)))
	e3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if e3 == 7 {
		goto Z
	}
	s = ar
aa:
	if s == 0 {
		t = ar
		goto ab
	}
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = cn
ab:
	if t == 0 {
		goto r
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+3797232+t<<2&28)))
	if int32(uint32(G)>>16) != t {
		goto r
	}
	co = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	as = c + co
	at = G & 65535
	au = at << 3
	e4 = int64(*(*uint8)(unsafe.Add(a, uint32(as+at+au&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = e4
	fL = *(*float64)(unsafe.Add(a, uint32(as+au+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = fL
ac:
	N = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = N
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = e7
	if 1 < uint64(N+-1) {
		goto ad
	}
	bt = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	bu = float64(0)
	if base.F64_gt(bt, bu)|base.F64_lt(bt, bu) == 1 {
		goto s
	}
b:
	d = base.F64_add(d, float64(1))
	goto B
a:
	return
c:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aZ
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dE
	if base.I32_wrap_i64(aZ) != 0 {
		goto ae
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(X)
	a0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a0
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dF
	Fn9424(m, b+1456, b+672, f)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
ae:
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dH
	goto d
i:
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aY
	goto c
t:
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c2
	Fn9878(m, b+1360, b+976, b+960)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aK
	Fn10157(m, b+1488, b+944, 3152, 3797664)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = c4
	Fn10157(m, b+1360, b+928, 151256, 3797736)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aM
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = c5
	if aM&4294967167 != 67 {
		goto af
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c9
	Fn10122(m, b+1360, b+880, b+864)
	a = m.M
	da = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = db
ag:
	di = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dl
	Z = 0
	fD = *(*float64)(unsafe.Add(a, uint32(l2)))
	dm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dm == 7 {
		goto ah
	}
	j = Z
ai:
	if j == 0 {
		k = Z
		goto aj
	}
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = bR
aj:
	if k == 0 {
		goto u
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[23])))
	if int32(uint32(A)>>16) != k {
		goto u
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	aa = c + bS
	ab = A & 65535
	ac = ab << 3
	dn = int64(*(*uint8)(unsafe.Add(a, uint32(aa+ab+ac&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dn
	fE = *(*float64)(unsafe.Add(a, uint32(aa+ac+A&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = fE
ak:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aN
	S = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	K = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	if K&-129 != 67 {
		goto al
	}
	l = -32
am:
	bU = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[21])))
	if bU != base.I32_trunc_sat_f64_u(S) {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[22]))) = 0
an:
	ad = l + 4
	if ad != 0 {
		l = ad
		goto am
	}
al:
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = K
	B = base.I32_wrap_i64(K)
	if B < 6 {
		goto j
	}
	if base.B2i32(base.I32_trunc_sat_f64_u(S) == 0)&base.B2i32(B == 7) != 0 {
		goto j
	}
	if B|128 == 195 {
		goto j
	}
	aP = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aP
	aQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aQ
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aQ
	Fn9293(m, b+1360, b+832, b+816)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dt
ao:
	aR = 4681425292198150144
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aR
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aS
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aS
	Fn9233(m, b+1360, b+800, b+784)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = aU
	aV = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aV
	aW = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aW
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dA
	Fn9876(m, b+1360, b+768, b+752, b+736, b+720)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bY == 0 {
		goto ap
	}
	dC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dD
aq:
	m.G0 = b + 3632
	return
k:
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 1
	fC = *(*float64)(unsafe.Add(a, uint32(z)))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_add(fC, float64(-1))
	goto t
m:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cR
	Fn9872(m, b+1360, b+1104)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = J
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cS
	if base.I32_wrap_i64(J) != 4 {
		goto ar
	}
	aI = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aI
	aJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aJ
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aJ
	Fn9070(m, b+1360, 1, b+1072, b+1056)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = cW
	goto t
D:
	aG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aG
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cP
	aH = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aG
	Fn9070(m, b+1504, 1, b+1136, b+1120)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	fB = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	if base.F64_lt(d, fB) != 0 {
		goto F
	}
	goto m
C:
	aF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aF
	fy = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	bD = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(fy))))
	br = base.F64_convert_i32_u(bD)
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = br
	bs = base.F64_add(br, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = bs
	if base.F64_lt(d, bs) == 0 {
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = d
	if base.F64_gt(d, float64(-1)) == 0 {
		goto v
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto v
	}
	f = base.I32_trunc_sat_f64_u(d)
at:
	if 2147483646 < uint32(f) {
		goto w
	}
	if base.F64_ne(d, base.F64_convert_i32_u(f)) != 0 {
		goto w
	}
	fz = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	X = base.I32_trunc_sat_f64_u(fz)
	y = c + X
	bE = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(bE) <= uint32(f) {
		goto i
	}
	bF = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(bF) <= uint32(f) {
		goto i
	}
	bG = *(*int32)(unsafe.Add(a, uint32(y)+4))
	h = *(*int64)(unsafe.Add(a, uint32(c+bG+f<<3)))
	if h == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(h) {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = h
	goto c
as:
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 1
	fA = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	bI = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(fA))))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(bI)
	z = b + 1552
	goto k
v:
	if base.F64_gt(d, float64(0)) != 0 {
		goto av
	}
	W = 0
aw:
	f = W
	goto at
av:
	W = -1
	goto aw
w:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cN
	Fn9878(m, b+1472, b+704, b+688)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto d
au:
	if h&4398046511104 != 0 {
		Y = b + 1360
		*(*int64)(unsafe.Add(a, uint32(Y)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto c
ar:
	if J == 1 {
		z = b + 1552
		goto k
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cY
	Fn9067(m, b+1360, b+1088)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	z = b + 1360
	goto k
af:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = df
	Fn9559(m, b+1360, b+912, b+896)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dh
	goto ag
ah:
	j = base.I32_trunc_sat_f64_u(fD)
	goto ai
u:
	do = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dp
	Fn9162(m, b+1360, b+848, 241168, 3797808)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	goto ak
j:
	du = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dv
	goto ao
ap:
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aX
	*(*int64)(unsafe.Add(a, uint32(l0))) = aX
	goto aq
G:
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dR
	Fn9878(m, b+1360, b+1040, b+1024)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dT
	goto d
H:
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d4
	Fn9559(m, b+1360, b+624, b+608)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = d6
	goto I
J:
	n = base.I32_trunc_sat_f64_u(fF)
	goto K
n:
	ed = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ee
	Fn9162(m, b+1360, b+560, 241168, 3797088)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto M
e:
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ek
	goto Q
R:
	q = base.I32_trunc_sat_f64_u(fH)
	goto S
o:
	ex = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ey
	Fn9162(m, b+1360, b+416, 443768, 3797160)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	goto U
f:
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bd
	goto g
V:
	if an&-129 != 67 {
		goto ax
	}
	eF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eI
	Fn9060(m, b+1360, b+368, b+352)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = eK
	goto h
p:
	if base.F64_gt(d, float64(0)) != 0 {
		goto ay
	}
	ao = 0
az:
	g = ao
	goto W
ay:
	ao = -1
	goto az
q:
	ez = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eC
	Fn9878(m, b+1360, b+336, b+320)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = eE
	goto h
X:
	if i&4398046511104 != 0 {
		aq = b + 1360
		*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aq))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto g
ax:
	eL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eO
	Fn9878(m, b+1360, b+400, b+384)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = eQ
	goto h
Z:
	s = base.I32_trunc_sat_f64_u(fK)
	goto aa
r:
	e5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e6
	Fn9162(m, b+1360, b+240, 443848, 3797232)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	goto ac
s:
	av = 0
	fM = *(*float64)(unsafe.Add(a, uint32(l2)))
	fa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fa == 7 {
		goto aA
	}
	u = av
aB:
	if u == 0 {
		v = av
		goto aC
	}
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = cr
aC:
	if v == 0 {
		goto x
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+3797304+v<<2&28)))
	if int32(uint32(H)>>16) != v {
		goto x
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	aw = c + cs
	ax = H & 65535
	ay = ax << 3
	fb = int64(*(*uint8)(unsafe.Add(a, uint32(aw+ax+ay&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fb
	fN = *(*float64)(unsafe.Add(a, uint32(aw+ay+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = fN
aD:
	O = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = O
	Fn10157(m, b+1360, b+192, 443864, 3797376)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = R
	bg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bg
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = d
	bh = 4683344489744433152
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bh
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Q
	bi = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bi
	fg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bi
	Fn9933(m, b+1392, b+176, b+160, b+144, b+128, b+112)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	if 1 < uint64(bj+-1) {
		goto aE
	}
	bv = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	bw = float64(0)
	if base.F64_gt(bv, bw)|base.F64_lt(bv, bw) == 1 {
		goto y
	}
	goto b
ad:
	if N == 0 {
		goto b
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e9
	cq = Fn10003(m, b+224)
	a = m.M
	if cq == 0 {
		goto b
	}
	goto s
aA:
	u = base.I32_trunc_sat_f64_u(fM)
	goto aB
x:
	fc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fd
	Fn9162(m, b+1360, b+208, 443848, 3797304)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto aD
y:
	fl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fm
	az = 0
	fO = *(*float64)(unsafe.Add(a, uint32(l2)))
	fn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fn == 7 {
		goto aF
	}
	w = az
aG:
	if w == 0 {
		x = az
		goto aH
	}
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = cx
aH:
	if x == 0 {
		goto z
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+3797448+x<<2&28)))
	if int32(uint32(I)>>16) != x {
		goto z
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	aA = c + cy
	aB = I & 65535
	aC = aB << 3
	fo = int64(*(*uint8)(unsafe.Add(a, uint32(aA+aB+aC&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fo
	fP = *(*float64)(unsafe.Add(a, uint32(aA+aC+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = fP
A:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bk
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fs
	Fn10157(m, b+1360, b+64, 128032, 3797520)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bm
	Fn10157(m, b+1360, b+48, 128016, 3797592)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bp
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fv
	Fn9870(m, b+1360, b+32, b+16, b)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto b
aE:
	if bj == 0 {
		goto b
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fk
	cw = Fn10003(m, b+96)
	a = m.M
	if cw == 0 {
		goto b
	}
	goto y
aF:
	w = base.I32_trunc_sat_f64_u(fO)
	goto aG
z:
	fp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fq
	Fn9162(m, b+1360, b+80, 443880, 3797448)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto A
	goto A
}
func Fn4760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var cV, b, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9 int32
	var da, db, dc, i, W, I, dd, de, df, dg, dh, g, x, di, dj, dk int32
	var dl, dm, X, j, Y, J, dn, do, dp, dq, dr, ds, dt, du, dv, dw int32
	var dx, dy, dz, y, dA, dB, Z, dC, dD, K, dE, aa, z, dF, dG, dH int32
	var ab, A, ac, ad, L, dI, dJ, r, ae, af, dK, dL, dM, ag, ah, ai int32
	var aj, ak, dN, al, am, dO, dP, dQ, dR, dS, dT, dU, dV, B, dW, dX int32
	var an, dY, dZ, N, d0, ao, C, d1, d2, d3, ap, D, aq, ar, O, d4 int32
	var d5, s, as, at, d6, d7, d8, au, av, aw, ax, ay, d9, az, aA, ea int32
	var eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq int32
	var er, es, et, eu, aB, aC, h, ev, aD, ew, ex, ey, ez, eA, eB, eC int32
	var eD, eE, eF, eG, eH, eI, aE, eJ, eK, e, aF, eL, eM, eN, P, eO int32
	var eP, eQ, aG, aH, eR, eS, t, f, eT, eU, eV, eW, eX, eY, eZ, aI int32
	var aJ, e0, E, F, aK, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, aL int32
	var fb, fc, fd, fe, ff, fg, fh, fi, fj int32
	var c, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy int64
	var fz, fA, fB, fC, fD, aM, aN, aO, aP, aQ, aR, Q, aS, aT, aU, fE int64
	var fF, aV, aW, fG, fH, fI, fJ, fK, fL, fM, fN, aX, fO, fP, fQ, fR int64
	var fS, fT, fU, fV, fW, fX, fY, k, fZ, f0, f1, f2, f3, f4, f5, f6 int64
	var f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, aY, aZ, gh, a0, gi, gj int64
	var gk, a1, a2, a3, a4, gl, gm, gn, gp, a5, a6, gq, gr, gs, gt, gu int64
	var gv, gw, gx, a7, gy, gz, gA, gB, a8, gC, gD, gE, gF, gG, gH, gI int64
	var gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY int64
	var gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, a9, ba, ha, hb, hc int64
	var hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, bb, hq, hr int64
	var hs, ht, hu, hv, bc, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG int64
	var hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW int64
	var hX, hY, hZ, h0, h1, h2, h3, bd, be, bf, bg, h4, h5, bh, bi, bj int64
	var bk, bl, bm, h6, h7, h8, h9, bn, bo, ia, ib, bp, bq, br, bs, bt int64
	var bu, bv, bw, ic, id, ie, ig, bx, ih, ii, ij, ik, il, im, by, bz int64
	var bA, bB, in, io, bC, bD, bE, bF, ip, iq, bG, bH, bI, bJ, ir, is int64
	var it, iu, iv, bK, iw, ix, iy, iz, iA, iB, iC, iD, iE, bL, bM, bN int64
	var bO, iF, iG, bP, bQ, bR, bS, bT, bU, bV, iH, iI, iJ, iK, iL, bW int64
	var bX, bY, bZ, b0, b1, b2, q, b3, iM, iN, u, l, iO, iP, iQ, iR int64
	var n, b4, b5, iS, iT, b6, b7, iU, b8, iV, iW, iX, R, S, b9, ca int64
	var iY, iZ, i0, i1, cb, cc, i2, i3, cd, ce, cf, cg, i4, i5, i6, i7 int64
	var ch, i8, i9, ja, jb, T, jc, jd, je, jf, jg, jh, ji, jj, jk, jl int64
	var jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw, ci, cj, jx, jy, ck int64
	var cl, cm, cn, jz, jA, jB, jC, co, jD, jE, jF, jG, jH, jI, jJ, cp int64
	var cq, cr, cs, ct, jK, jL, jM, jN, jO, cu, jP, cv, cw, cx, cy, jQ int64
	var jR, cz, jS, jT, jU, jV, jW, cA int64
	var jX, cB, d, G, jY, jZ, j0, j1, cC, cD, cE, j2, j3, o, j4, j5 float64
	var cF, U, cG, cH, cI, cJ, j6, j7, p, j8, j9, cK, V, cL, v, cM float64
	var cN, ka, kb, kc, kd, w, ke, cO, cP, cQ, cR, cS, H, cT, cU, kf float64
	var kg float64
	_ = di
	cV = m.G0
	b = cV - 5152
	m.G0 = b
	if 33030144 <= uint32(b+3040) {
		goto r
	}
	cW = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cW-(b+3040)) < 131073 {
		goto r
	}
	Fn8678(m, b+3040)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
r:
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
	fk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = fl
	Fn10157(m, b+3024, b+2352, 3152, 4927488)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = fn
	Fn10157(m, b+3008, b+2336, 139696, 4927560)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	fo = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = fp
	c0 = Fn10129(m, b+2320, 602312, 11)
	a = m.M
	if c0 == 0 {
		goto H
	}
	fq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = fr
	Fn10157(m, b+2992, b+2304, 3152, 4927632)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = ft
	Fn10157(m, b+2976, b+2288, 594632, 4927704)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = fv
	Fn10157(m, b+2960, b+2272, 137896, 4927776)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = fx
	Fn10157(m, b+2944, b+2256, 139696, 4927848)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = fz
	c5 = Fn10129(m, b+2240, 97744, 12)
	a = m.M
	if c5 != 0 {
		goto I
	}
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fB
	c6 = Fn10129(m, b+1296, 104040, 13)
	a = m.M
	if c6 == 0 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = 0
	fC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fD
	Fn10157(m, b+5136, b+1280, 3152, 4928784)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aM
	Fn10157(m, b+5136, b+1264, 594632, 4928856)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aO
	Fn10157(m, b+5136, b+1248, 137896, 4928928)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aQ
	Fn10157(m, b+5136, b+1232, 130624, 4929000)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = Q
	aS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = aS
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = aS
	aU = Q & 4294967295
	if aU == 72 {
		goto K
	}
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fF
	Fn9115(m, b+5136, b+1216)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aV
	Fn10116(m, b+1200)
	a = m.M
K:
	dc = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	jX = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	W = base.I32_trunc_sat_f64_u(jX)
	I = i + W
	dd = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	w = float64(0)
	u = 7
	e = dc
c:
	if aU != 72 {
		goto L
	}
	aF = *(*int32)(unsafe.Add(a, uint32(I)))
	if aF <= e {
		goto f
	}
	if uint32(aF) <= uint32(e) {
		goto g
	}
	eL = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if uint32(eL) <= uint32(e) {
		goto g
	}
	eM = *(*int32)(unsafe.Add(a, uint32(I)+4))
	l = *(*int64)(unsafe.Add(a, uint32(i+eM+e<<3)))
	if l == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(l) {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = l
h:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = b7
	iU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = iU
	if base.I32_wrap_i64(b7) != 0 {
		goto N
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = base.F64_convert_i32_u(W)
	b8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = b8
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = iV
	Fn9424(m, b+5136, b+1152, e)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	iW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = iX
N:
	t = b + 2768
	f = e + 1
i:
	R = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = R
	S = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = R
	Fn10157(m, b+5136, b+1136, 139696, 4929072)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = b9
	eU = Fn10129(m, b+1120, 106168, 14)
	a = m.M
	iY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = iZ
	if eU == 0 {
		goto O
	}
	i0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = i1
	Fn10157(m, b+5136, b+1104, 660208, 4929144)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = cb
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = i3
	Fn10157(m, b+5136, b+1088, 594416, 4929216)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cd
	Fn10157(m, b+5136, b+1072, 183536, 4929288)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = cg
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	i7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = i7
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = i6
	Fn9870(m, b+2480, b+1056, b+1040, b+1024)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	if 1 < uint64(ch+-1) {
		goto P
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	cR = float64(0)
	if base.F64_gt(cQ, cR)|base.F64_lt(cQ, cR) != 1 {
		e = f
		goto c
	}
Q:
	if u != 7 {
		goto s
	}
	if base.I32_trunc_sat_f64_u(w) != 0 {
		goto s
	}
	aI = 0
	aJ = Fn10106(m, aI, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+aJ))) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 72
	cS = base.F64_convert_i32_u(aJ)
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = cS
	H = cS
R:
	e0 = *(*int32)(unsafe.Add(a, uint32(i+base.I32_trunc_sat_f64_u(H))+12))
	if e0 != 0 {
		goto S
	}
	E = Fn10049(m, dd, 72)
	a = m.M
	F = i + E
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = E + 16
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = aK
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = jb
	Fn10109(m, E, aK, b+864)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = base.F64_convert_i32_u(E)
	T = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = T
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = je
	Fn9301(m, b+5136, b+848, b+832)
	a = m.M
	e1 = m.ExcPending
	if e1 == 0 {
		w = H
		u = T
		e = f
		goto c
	}
a:
	return
T:
	Fn10017(m, 42, 96824)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cA = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cA
	*(*int64)(unsafe.Add(a, uint32(l0))) = cA
	m.G0 = b + 5152
	return
t:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = cu
	jP = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = jP
	if base.I32_wrap_i64(cu) != 72 {
		goto U
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = base.F64_add(G, float64(1))
	kg = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(kg))
	cv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = cv
	cw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = cw
	cx = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = cx
	cy = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = cy
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = jR
	Fn9083(m, b+5136, b+2080, b+2064, b+2048)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	goto b
J:
	iD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = iE
	Fn10157(m, b+5136, b+608, 3152, 4929936)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bL
	Fn10157(m, b+5136, b+592, 594632, 4930008)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bN
	Fn10157(m, b+5136, b+576, 137896, 4930080)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	iF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = iG
	Fn10157(m, b+5136, b+560, 3152, 4930152)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bP
	Fn10157(m, b+5136, b+544, 594632, 4930224)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bR
	Fn10157(m, b+5136, b+528, 137896, 4930296)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bT
	Fn10157(m, b+5136, b+512, 139696, 4930368)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = bV
	iH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = iH
	if bV&4294967167 != 67 {
		goto V
	}
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = iJ
W:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = bX
	bY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = 4693919386421952512
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4687006138342834176
	aE = b + 5136
	Fn10143(m, aE, 3, b+2400)
	a = m.M
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = b0
	b1 = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b1
	b2 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = b2
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	b3 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = q
	Fn9118(m, aE, b+480, b+464, b+448, b+432)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	iM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = iN
	Fn10015(m, b+416)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	h2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = h3
	Fn10157(m, b+5136, b+400, 3152, 4930440)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bd
	Fn10157(m, b+5136, b+384, 139696, 4930512)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bf
	ed = Fn10129(m, b+368, 595240, 10)
	a = m.M
	if ed == 0 {
		goto b
	}
	h4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h5
	Fn10157(m, b+5136, b+352, 3152, 4930584)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bh
	Fn10157(m, b+5136, b+336, 594632, 4930656)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bj
	Fn10157(m, b+5136, b+320, 139696, 4930728)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bl
	eh = Fn10129(m, b+304, 593944, 8)
	a = m.M
	if eh != 0 {
		goto b
	}
	h6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h9
	Fn10157(m, b+5136, b+288, 660232, 4930800)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bn
	ia = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ib
	Fn10157(m, b+5136, b+272, 3152, 4930872)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bp
	Fn10157(m, b+5136, b+256, 594632, 4930944)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = br
	Fn10157(m, b+5136, b+240, 594416, 4931016)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bt
	Fn10157(m, b+5136, b+224, 183536, 4931088)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = bw
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ig = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ig
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ie
	Fn9870(m, b+2384, b+208, b+192, b+176)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	if 1 < uint64(bx+-1) {
		goto X
	}
	cM = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	cN = float64(0)
	if base.F64_gt(cM, cN)|base.F64_lt(cM, cN) != 1 {
		goto j
	}
	goto b
I:
	fG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = fH
	Fn10157(m, b+2912, b+2224, 3152, 4927920)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = fJ
	Fn10157(m, b+2896, b+2208, 594632, 4927992)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = fL
	Fn10157(m, b+2880, b+2192, 137896, 4928064)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = fN
	Fn10157(m, b+2864, b+2176, 611128, 4928136)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = aX
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = fO
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	x = base.I32_wrap_i64(aX)
	di = base.B2i32(x != 72)
	cB = float64(0)
	d = cB
	G = cB
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = d
	if x != 72 {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = 1
	jY = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	dj = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(jY))))
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = base.F64_convert_i32_u(dj)
aa:
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	if fT != 1 {
		goto u
	}
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	if fU != 1 {
		goto u
	}
	jZ = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	j0 = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	if base.F64_lt(jZ, j0) != 0 {
		goto v
	}
	goto t
Z:
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = fQ
	Fn9872(m, b+5136, b+2160)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	fR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = fS
	goto aa
v:
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = d
	if x != 72 {
		goto ab
	}
	if base.F64_gt(d, float64(-1)) == 0 {
		goto w
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto w
	}
	j = base.I32_trunc_sat_f64_u(d)
ac:
	if 2147483646 < uint32(j) {
		goto x
	}
	if base.F64_ne(d, base.F64_convert_i32_u(j)) != 0 {
		goto x
	}
	j1 = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	Y = base.I32_trunc_sat_f64_u(j1)
	J = g + Y
	dn = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(dn) <= uint32(j) {
		goto k
	}
	do = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if uint32(do) <= uint32(j) {
		goto k
	}
	dp = *(*int32)(unsafe.Add(a, uint32(J)+4))
	k = *(*int64)(unsafe.Add(a, uint32(g+dp+j<<3)))
	if k == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(k) {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = k
l:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = aZ
	gh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = gh
	if base.I32_wrap_i64(aZ) != 0 {
		goto ae
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = base.F64_convert_i32_u(Y)
	a0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = a0
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = gi
	Fn9424(m, b+2832, b+1936, j)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
ae:
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = gk
m:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = a1
	Fn10157(m, b+5136, b+1920, 139696, 4928208)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = a3
	dv = Fn10129(m, b+1904, 102208, 10)
	a = m.M
	if dv == 0 {
		goto af
	}
	gl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = gp
	Fn10157(m, b+5136, b+1888, 660208, 4928280)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = a5
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = gr
	Fn10157(m, b+2800, b+1872, 183536, 4928352)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	gv = *(*int64)(unsafe.Add(a, uint32(l3)))
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = gv
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = gu
	Fn9870(m, b+2608, b+1856, b+1840, b+1824)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	if 1 < uint64(a7+-1) {
		goto ag
	}
	cC = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	cD = float64(0)
	if base.F64_gt(cC, cD)|base.F64_lt(cC, cD) != 1 {
		goto n
	}
	v = d
e:
	d = base.F64_add(d, float64(1))
	G = v
	goto Y
u:
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = fY
	dl = Fn10149(m, b+2144, b+2128)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if dl != -1 {
		goto t
	}
	goto v
k:
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aY
	goto l
ab:
	if x&-129 != 67 {
		goto ah
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = f8
	Fn9060(m, b+5136, b+2000, b+1984)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = ga
	goto m
w:
	if base.F64_gt(d, float64(0)) != 0 {
		goto ai
	}
	X = 0
aj:
	j = X
	goto ac
ai:
	X = -1
	goto aj
x:
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = f2
	Fn9878(m, b+5136, b+1968, b+1952)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = f4
	goto m
ad:
	if k&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto l
ah:
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ge
	Fn9878(m, b+5136, b+2032, b+2016)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = gg
	goto m
d:
	v = G
	goto e
af:
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = g9
	Fn10157(m, b+5136, b+1616, 139696, 4928424)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = a9
	dQ = Fn10129(m, b+1600, 596568, 6)
	a = m.M
	if dQ == 0 {
		goto d
	}
	ha = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = hd
	Fn10157(m, b+2816, b+1584, 660208, 4928496)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	he = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = hh
	Fn10157(m, b+2784, b+1568, 594416, 4928568)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = hj
	Fn10157(m, b+2768, b+1552, 183536, 4928640)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	hn = *(*int64)(unsafe.Add(a, uint32(l3)))
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = hp
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = hn
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = hm
	Fn9870(m, b+2576, b+1536, b+1520, b+1504)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	if 1 < uint64(bb+-1) {
		goto ak
	}
	cH = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	cI = float64(0)
	if base.F64_gt(cH, cI)|base.F64_lt(cH, cI) != 1 {
		goto o
	}
	v = d
	goto e
n:
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = d
	Fn9120(m, b+2752, 2)
	a = m.M
	cE = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	y = g + base.I32_trunc_sat_f64_u(cE)
	dA = 195
	*(*uint8)(unsafe.Add(a, uint32(y)+16)) = uint8(dA)
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = 4693377808225796096
	dB = 1
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(dB)
	Z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[32])))
	if Z != 0 {
		goto al
	}
	dC = Fn10115(m, 660280)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = base.F64_convert_i32_u(dC)
	a8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = a8
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = gE
	Fn9394(m, b+5136, b+1792, 2415696, b+1776)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
am:
	K = *(*int32)(unsafe.Add(a, uint32(b)+2792))
	if K == 72 {
		goto an
	}
	if K == 81 {
		goto ao
	}
	if K != 0 {
		goto ap
	}
	Fn10017(m, 42, 96824)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	if a7 == 0 {
		goto n
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = gz
	dz = Fn10003(m, b+1808)
	a = m.M
	if dz != 0 {
		v = d
		goto e
	}
	goto n
al:
	*(*uint16)(unsafe.Add(a, uint32(y)+6)) = uint16(Z)
	goto am
ap:
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = g7
	Fn9292(m, b+2736, b+1664, b+1648, b+1632)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto d
ao:
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	if gR == 1 {
		o = cE
		goto aq
	}
	dG = *(*int32)(unsafe.Add(a, uint32(b)+2760))
	if dG != 1 {
		goto ar
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = gT
as:
	j3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	o = j3
aq:
	if base.F64_gt(d, float64(-1)) == 0 {
		goto y
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto y
	}
	A = base.I32_trunc_sat_f64_u(d)
at:
	if base.F64_ne(d, base.F64_convert_i32_u(A)) != 0 {
		goto z
	}
	j4 = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	ac = g + base.I32_trunc_sat_f64_u(j4)
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad != -1 {
		ak = ad
		goto au
	}
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = gX
	L = b + 1744
	dI = 0
	dJ = m.G0
	r = dJ - 16
	m.G0 = r
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	j5 = *(*float64)(unsafe.Add(a, uint32(L)))
	af = ae + base.I32_trunc_sat_f64_u(j5)
	dK = *(*int32)(unsafe.Add(a, uint32(af)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(af)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(dK-dL+ae)))
	if dM&2147483647 == 2147483646 {
		aj = dI
		goto av
	}
	gY = *(*int64)(unsafe.Add(a, uint32(L)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(r))) = gZ
	ag = Fn9061(m, r)
	a = m.M
	ah = 0
	if ah < ag {
		goto aw
	}
	ai = ah
ax:
	aj = ai
av:
	m.G0 = r + 16
	ak = aj
au:
	if uint32(ak) <= uint32(A) {
		goto z
	}
	dN = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto ay
	}
	am = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
az:
	*(*uint8)(unsafe.Add(a, uint32(g+dN+A)+4)) = uint8(am)
z:
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = g1
	goto d
an:
	j2 = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	if base.F64_gt(d, float64(-1)) == 0 {
		goto A
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto A
	}
	z = base.I32_trunc_sat_f64_u(d)
aA:
	if 2147483646 < uint32(z) {
		goto B
	}
	if base.F64_ne(d, base.F64_convert_i32_u(z)) != 0 {
		goto B
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gG
	Fn10112(m, base.I32_trunc_sat_f64_u(j2), z, b+1680)
	a = m.M
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = gI
aB:
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = gQ
	goto d
A:
	if base.F64_gt(d, float64(0)) != 0 {
		goto aC
	}
	aa = 0
aD:
	z = aa
	goto aA
aC:
	aa = -1
	goto aD
B:
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gO
	Fn9292(m, b+2720, b+1728, b+1712, b+1696)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto aB
ar:
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gV
	Fn9062(m, b+5136, b+1760)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto as
y:
	if base.F64_gt(d, float64(0)) != 0 {
		goto aE
	}
	ab = 0
aF:
	A = ab
	goto at
aE:
	ab = -1
	goto aF
aw:
	ai = ag
	goto ax
ay:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		al = 0
		goto aG
	}
	cF = float64(4.294967296e+09)
	U = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), cF)), o)
	if base.F64_lt(U, float64(0)) != 0 {
		goto aH
	}
	cG = U
aI:
	al = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cG))
aG:
	am = al
	goto az
aH:
	cG = base.F64_add(U, cF)
	goto aI
o:
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = ht
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = d
	Fn9120(m, b+5136, 2)
	a = m.M
	hu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = hv
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	B = g + base.I32_trunc_sat_f64_u(cJ)
	dW = 195
	*(*uint8)(unsafe.Add(a, uint32(B)+16)) = uint8(dW)
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = 4693377808225796096
	dX = 1
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(dX)
	an = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[33])))
	if an != 0 {
		goto aJ
	}
	dY = Fn10115(m, 660304)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = base.F64_convert_i32_u(dY)
	bc = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bc
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = hy
	Fn9394(m, b+5136, b+1472, 2415768, b+1456)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
aK:
	N = *(*int32)(unsafe.Add(a, uint32(b)+2760))
	if N == 72 {
		goto aL
	}
	if N == 81 {
		goto aM
	}
	if N != 0 {
		goto aN
	}
	Fn10017(m, 42, 96824)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	if bb == 0 {
		goto o
	}
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = hr
	dV = Fn10003(m, b+1488)
	a = m.M
	if dV != 0 {
		v = d
		goto e
	}
	goto o
aJ:
	*(*uint16)(unsafe.Add(a, uint32(B)+6)) = uint16(an)
	goto aK
aN:
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = h1
	Fn9292(m, b+2704, b+1344, b+1328, b+1312)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	goto d
aM:
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	if hL == 1 {
		p = cJ
		goto aO
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+2728))
	if d2 != 1 {
		goto aP
	}
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = hN
aQ:
	j7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	p = j7
aO:
	if base.F64_gt(d, float64(-1)) == 0 {
		goto C
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto C
	}
	D = base.I32_trunc_sat_f64_u(d)
aR:
	if base.F64_ne(d, base.F64_convert_i32_u(D)) != 0 {
		goto D
	}
	j8 = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	aq = g + base.I32_trunc_sat_f64_u(j8)
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ar != -1 {
		ay = ar
		goto aS
	}
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = hR
	O = b + 1424
	d4 = 0
	d5 = m.G0
	s = d5 - 16
	m.G0 = s
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	j9 = *(*float64)(unsafe.Add(a, uint32(O)))
	at = as + base.I32_trunc_sat_f64_u(j9)
	d6 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(d6-d7+as)))
	if d8&2147483647 == 2147483646 {
		ax = d4
		goto aT
	}
	hS = *(*int64)(unsafe.Add(a, uint32(O)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(s))) = hT
	au = Fn9061(m, s)
	a = m.M
	av = 0
	if av < au {
		goto aU
	}
	aw = av
aV:
	ax = aw
aT:
	m.G0 = s + 16
	ay = ax
aS:
	if uint32(ay) <= uint32(D) {
		goto D
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) == 0 {
		goto aW
	}
	aA = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
aX:
	*(*uint8)(unsafe.Add(a, uint32(g+d9+D)+4)) = uint8(aA)
D:
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = hV
	goto d
aL:
	j6 = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	if base.F64_gt(d, float64(-1)) == 0 {
		goto E
	}
	if base.F64_lt(d, float64(4.294967296e+09)) == 0 {
		goto E
	}
	C = base.I32_trunc_sat_f64_u(d)
aY:
	if 2147483646 < uint32(C) {
		goto F
	}
	if base.F64_ne(d, base.F64_convert_i32_u(C)) != 0 {
		goto F
	}
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = hA
	Fn10112(m, base.I32_trunc_sat_f64_u(j6), C, b+1360)
	a = m.M
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = hC
aZ:
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = hK
	goto d
E:
	if base.F64_gt(d, float64(0)) != 0 {
		goto a0
	}
	ao = 0
a1:
	C = ao
	goto aY
a0:
	ao = -1
	goto a1
F:
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = hI
	Fn9292(m, b+2688, b+1408, b+1392, b+1376)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	goto aZ
aP:
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = hP
	Fn9062(m, b+5136, b+1440)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	goto aQ
C:
	if base.F64_gt(d, float64(0)) != 0 {
		goto a2
	}
	ap = 0
a3:
	D = ap
	goto aR
a2:
	ap = -1
	goto a3
aU:
	aw = au
	goto aV
aW:
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		az = 0
		goto a4
	}
	cK = float64(4.294967296e+09)
	V = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), cK)), p)
	if base.F64_lt(V, float64(0)) != 0 {
		goto a5
	}
	cL = V
a6:
	az = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cL))
a4:
	aA = az
	goto aX
a5:
	cL = base.F64_add(V, cK)
	goto a6
j:
	ij = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = il
	im = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = im
	Fn10157(m, b+5136, b+144, 3152, 4931160)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = by
	Fn10157(m, b+5136, b+128, 594632, 4931232)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bA
	in = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = in
	io = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = io
	Fn10157(m, b+5136, b+112, 3152, 4931304)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bC
	Fn10157(m, b+5136, b+96, 97528, 4931376)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = bE
	ip = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iq
	Fn10157(m, b+5136, b+80, 3152, 4931448)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bG
	Fn10157(m, b+5136, b+64, 128032, 4931520)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = bI
	aB = 4
	Fn9120(m, b+5136, aB)
	a = m.M
	ir = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = is
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	ka = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	h = aC + base.I32_trunc_sat_f64_u(ka)
	ev = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(ev)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4693547751491764224
	kb = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = kb
	it = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(it)
	kc = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = kc
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(iu)
	kd = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	*(*float64)(unsafe.Add(a, uint32(h)+48)) = kd
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(iv)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(aB)
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[34])))
	if aD != 0 {
		goto a7
	}
	ew = Fn10115(m, 660360)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_convert_i32_u(ew)
	bK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bK
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iy
	Fn9394(m, b+5136, b+48, 2415840, b+32)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
a8:
	ey = *(*int32)(unsafe.Add(a, uint32(b)+2904))
	if ey == 0 {
		goto a9
	}
	iz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b))) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iC
	Fn9166(m, b+5136, b+16, 3152, b, 4931592, 1)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	goto b
X:
	if bx == 0 {
		goto j
	}
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ii
	eo = Fn10003(m, b+160)
	a = m.M
	if eo != 0 {
		goto b
	}
	goto j
a7:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(aD)
	goto a8
a9:
	Fn10017(m, 42, 96824)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = iL
	Fn9072(m, b+5136, b+496)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	goto W
G:
	jF = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	if jF != 0 {
		goto ba
	}
	kf = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	if base.I32_trunc_sat_f64_u(kf) == 0 {
		goto bb
	}
ba:
	Fn10117(m)
	a = m.M
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = jH
	Fn9116(m, b+5136, b+704)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
bb:
	if aL == 0 {
		goto b
	}
	jI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = jJ
	Fn10157(m, b+5136, b+688, 3152, 4929648)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cp
	Fn10157(m, b+5136, b+672, 594632, 4929720)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cr
	Fn10157(m, b+5136, b+656, 137896, 4929792)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = ct
	jK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = jK
	if base.I32_wrap_i64(ct) == 0 {
		goto bc
	}
	jL = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = jO
	Fn9166(m, b+5136, b+640, 130624, b+624, 4929864, 1)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	goto b
bd:
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = 0
	aL = 0
	goto G
g:
	b6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = b6
	goto h
f:
	aL = base.B2i32(u != 7) | base.B2i32(base.I32_trunc_sat_f64_u(w) != 0)
	goto G
L:
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = iP
	Fn9207(m, b+5136, b+1184)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = iR
	ke = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	P = i + base.I32_trunc_sat_f64_u(ke)
	eO = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(eO) < 3 {
		goto p
	}
	eP = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if uint32(eP) <= 2 {
		goto p
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	n = *(*int64)(unsafe.Add(a, uint32(i+eQ)+16))
	if n == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(n) {
		goto be
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = n
q:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	if 1 < uint64(b5+-1) {
		goto bf
	}
	cO = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	cP = float64(0)
	if base.F64_gt(cO, cP)|base.F64_lt(cO, cP) != 1 {
		t = b + 2688
		f = e
		goto i
	}
	goto f
M:
	if l&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto h
p:
	b4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = b4
	goto q
be:
	if n&4398046511104 != 0 {
		aG = b + 2496
		*(*int64)(unsafe.Add(a, uint32(aG)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aG))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto q
bf:
	aH = b + 2688
	if b5 == 0 {
		t = aH
		f = e
		goto i
	}
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = iT
	eR = Fn10003(m, b+1168)
	a = m.M
	if eR == 0 {
		t = aH
		f = e
		goto i
	}
	goto f
O:
	jv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = jw
	Fn10157(m, b+5136, b+816, 660208, 4929432)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = ci
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = jy
	Fn10157(m, b+5136, b+800, 594416, 4929504)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ck
	Fn10157(m, b+5136, b+784, 183536, 4929576)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = cn
	jz = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	jC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = jC
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = jB
	Fn9870(m, b+2448, b+768, b+752, b+736)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	if 1 < uint64(co+-1) {
		goto bg
	}
	cT = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	cU = float64(0)
	if base.F64_gt(cT, cU)|base.F64_lt(cT, cU) != 1 {
		e = f
		goto c
	}
bh:
	goto bd
P:
	if ch == 0 {
		e = f
		goto c
	}
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = i9
	eZ = Fn10003(m, b+1008)
	a = m.M
	if eZ == 0 {
		e = f
		goto c
	}
	goto Q
bi:
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = jo
	Fn10157(m, b+2640, b+992, 111680, 6276192)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ju
	Fn9870(m, b+5136, b+976, b+960, b+944)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	e = f
	goto c
s:
	if u != 72 {
		goto bi
	}
	H = w
	goto R
S:
	jf = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = jg
	Fn10157(m, b+2656, b+928, 111680, 4929360)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = jm
	Fn9870(m, b+5136, b+912, b+896, b+880)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	w = H
	u = 72
	e = f
	goto c
bg:
	if co == 0 {
		e = f
		goto c
	}
	jD = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = jE
	fa = Fn10003(m, b+720)
	a = m.M
	if fa == 0 {
		e = f
		goto c
	}
	goto bh
bc:
	Fn10017(m, 42, 96824)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = cz
	jS = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = jS
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = base.F64_add(G, float64(1))
	if base.I32_wrap_i64(cz) == 0 {
		goto T
	}
	jT = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = jW
	Fn9166(m, b+5136, b+2112, 352, b+2096, 4928712, 1)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn5057(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bX, b, bY, bZ, b0, f, e, d, b1, b2, b3, I, b4, b5, b6, b7 int32
	var J, b8, b9, ca, cb, K, cc, cd, ce, cf, L, cg, ch, ci, cj, N int32
	var ck, cl, cm, cn, co, cp, O, P, cq, cr, cs, ct, Q, cu, cv, cw int32
	var cx, cy, R, cz, cA, cB, S, cC, cD, cE, cF, cG, cH, cI, cJ, T int32
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ int32
	var c0, c1, c2, U, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de int32
	var V, W, df, dg, dh, X, Y, di, dj, dk, dl, dm, dn, do, dp, dq int32
	var dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG int32
	var dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS int32
	var c, dT, dU, Z, dV, dW, aa, dX, dY, dZ, d0, d1, ab, d2, d3, ac int64
	var ad, d4, d5, ae, af, d6, d7, ag, d8, d9, ah, ai, ea, eb, aj, ec int64
	var ed, v, ee, ak, ef, eg, al, eh, ei, am, an, ej, ek, el, em, en int64
	var ao, eo, ep, ap, eq, er, aq, es, et, eu, ar, ev, ew, as, ex, ey int64
	var at, ez, au, eA, eB, av, eC, eD, aw, eE, eF, eG, eH, eI, eJ, eK int64
	var eL, eM, eN, k, eO, eP, eQ, eR, eS, eT, eU, eV, eW, ax, ay, eX int64
	var eY, az, eZ, e0, e1, e2, aA, e3, e4, e5, aB, aC, e6, e7, l, e8 int64
	var e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, aD int64
	var aE, fo, fp, aF, aG, fq, fr, fs, ft, fu, fv, fw, aH, aI, fx, fy int64
	var aJ, aK, fz, fA, fB, fC, fD, fE, fF, aL, aM, fG, fH, aN, aO, fI int64
	var fJ, aP, fK, fL, fM, fN, fO, aQ, aR, fP, fQ, fR, fS, fT, fU, fV int64
	var w, fW, fX, fY, fZ, f0, f1, f2, f3, f4, aS, aT, f5, f6, aU, aV int64
	var f7, f8, f9, ga, aW, gb, gc, gd, ge, gf, gg, gh, aX, aY, aZ, gi int64
	var gj, a0, gk, gl, a1, gm, gn, gp, gq, gr, a2, a3, a4, gs, a5, gt int64
	var gu, gv, n, a6, a7, gw, gx, gy, gz, a8, gA, gB, gC, gD, a9, ba int64
	var x, gE, gF, bb, gG, gH, gI, o, bc, bd, gJ, gK, gL, gM, gN, gO int64
	var gP, gQ, gR, be, bf, bg, gS, gT, gU, bh, bi, bj, gV, gW, gX, gY int64
	var g, gZ, p, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc int64
	var hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, q, hq, hr int64
	var hs, ht, bk, bl, bm, hu, hv, hw, hx, y, bn, hy, hz, hA, hB, h int64
	var hC, r, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ int64
	var hR, hS, hT, hU, hV, hW, hX, hY, bo, bp, bq, hZ, h0, h1, h2, br int64
	var bs, bt, h3, h4, h5, bu, bv, bw, h6, h7, h8, h9, i, ia, s, ib int64
	var ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is int64
	var it, iu, iv, iw, ix, iy, iz, iA, iB, t, iC, iD, iE, iF, bx, by int64
	var bz, iG, iH, iI, iJ, z, bA, iK, iL, iM, iN, j, iO, u, iP, iQ int64
	var iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6 int64
	var i7, i8, i9, ja, bB, bC, bD, jb, jc, jd, je, bE, bF int64
	var jf, bG, bH, bI, bJ, jg, jh, ji, bK, bL, bM, jj, jk, jl, bN, jm float64
	var bO, jn, jo, jp, bP, bQ, bR, A, B, bS, C, D, bT, bU, bV, E float64
	var F, bW, G, H float64
	bX = m.G0
	b = bX - 5632
	m.G0 = b
	if 33030144 <= uint32(b+3568) {
		goto g
	}
	bY = *(*int32)(unsafe.Add(a, _consts[0]))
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
	dT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = dU
	Fn10157(m, b+3552, b+1872, 125304, 5736984)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+3560))
	if f|128 != 195 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	jf = *(*float64)(unsafe.Add(a, uint32(b)+3552))
	d = e + base.I32_trunc_sat_f64_u(jf)
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	switch b1 + -7 {
	case 0:
		goto G
	default:
	case 2:
		goto H
	case 4:
		goto I
	case 5:
		goto J
	case 6:
		goto K
	case 7:
		goto L
	case 8:
		goto M
	case 10:
		goto N
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695221757945053184
c:
	m.G0 = b + 5632
	return
a:
	return
h:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = bT
	bt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = bt
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = h5
	Fn10157(m, b+5616, b+704, 747848, 5737488)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bu
	Fn5056(m, b+3392, l1, b+688)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	if 1 < uint64(bw+-1) {
		goto O
	}
	bU = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	bV = float64(0)
	if base.F64_gt(bU, bV)|base.F64_lt(bU, bV) == 1 {
		goto i
	}
j:
	iM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = iN
	Fn10157(m, b+5616, b+528, 747848, 5737776)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = j
	iO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = iO
	if j == 0 {
		goto P
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	if j != 7 {
		u = j
		H = G
		goto k
	}
	if base.I32_trunc_sat_f64_u(G) != 0 {
		u = j
		H = G
		goto k
	}
P:
	u = 67
	H = float64(811000)
k:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = u
	if u&4294967167 != 67 {
		goto Q
	}
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = iQ
R:
	iT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	if iV&4294967167 != 67 {
		goto S
	}
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = iX
T:
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = i3
	Fn10157(m, b+3472, b+480, 724936, 5737848)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = i5
	Fn9896(m, b+3456, b+464)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if i6&4294967167 != 67 {
		goto U
	}
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = i8
l:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = bC
	bD = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = 4695214130083135488
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = jc
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = 4695214748558426112
	jd = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = je
	bE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = bE
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = bF
	Fn10143(m, l0, 7, b+2656)
	a = m.M
	goto c
m:
	bT = float64(127456)
	goto h
n:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = bP
	bg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = bg
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gU
	Fn10157(m, b+5616, b+1040, 747848, 5737992)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bh
	Fn5056(m, b+3344, l1, b+1024)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	if 1 < uint64(bj+-1) {
		goto V
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	bR = float64(0)
	if base.F64_gt(bQ, bR)|base.F64_lt(bQ, bR) == 1 {
		goto o
	}
p:
	hA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hB
	Fn10157(m, b+5616, b+864, 747848, 5738280)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = h
	hC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = hC
	if h == 0 {
		goto W
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	if h != 7 {
		r = h
		D = C
		goto q
	}
	if base.I32_trunc_sat_f64_u(C) != 0 {
		r = h
		D = C
		goto q
	}
W:
	r = 67
	D = float64(811000)
q:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = r
	if r&4294967167 != 67 {
		goto X
	}
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = hE
Y:
	hH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if hJ&4294967167 != 67 {
		goto Z
	}
	hK = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = hL
aa:
	hO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hR
	Fn10157(m, b+3472, b+816, 725136, 5738352)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hT
	Fn9896(m, b+3456, b+800)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if hU&4294967167 != 67 {
		goto ab
	}
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = hW
ac:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = bp
	bq = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = 4695215710631100416
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = h0
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4695214748558426112
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = h2
	br = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = br
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = bs
	Fn10143(m, l0, 7, b+2400)
	a = m.M
	goto c
r:
	bP = float64(127448)
	goto n
d:
	bb = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = bb
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(l1)
	X = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(X)
	Y = e + X
	gG = int64(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[17]))))
	jp = *(*float64)(unsafe.Add(a, uint32(Y)+uint32(_consts[18])))
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = jp
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gI
	Fn10157(m, b+3488, b+368, 473728, 5737344)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = o
	bc = 4683507217465344000
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = bc
	bd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bc
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gM
	Fn9876(m, b+3472, b+352, b+336, b+320, b+304)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	if gN&4294967167 != 67 {
		goto ad
	}
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = gP
ae:
	be = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = 4695212137218310144
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = 0
	Fn10143(m, l0, 3, b+2928)
	a = m.M
	goto c
s:
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = bO
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = a4
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = gs
	a5 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = a5
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_convert_i32_u(l1)
	V = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = base.F64_convert_i32_u(V)
	W = e + V
	gt = int64(*(*uint8)(unsafe.Add(a, uint32(W)+uint32(_consts[17]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = gt
	jn = *(*float64)(unsafe.Add(a, uint32(W)+uint32(_consts[18])))
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = jn
	gu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gv
	Fn10157(m, b+3424, b+1696, 212688, 5739288)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = n
	a6 = 4687098222441660416
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = a6
	a7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = a6
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gz
	Fn9876(m, b+5616, b+1680, b+1664, b+1648, b+1632)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	jo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = a8
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = jo
	if a8&4294967167 != 67 {
		goto af
	}
	gA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = gB
ag:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = ba
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = 4695221139469762560
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gF
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = 4691705451039948800
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = 0
	Fn10143(m, l0, 5, b+1984)
	a = m.M
	goto c
t:
	bO = float64(474904)
	goto s
ah:
	gk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = gl
	Fn10157(m, b+5616, b+1568, 747848, 5739432)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = a1
	gm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = gm
	if a1&4294967167 != 67 {
		goto ai
	}
	gn = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = gp
aj:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = 4695222307700867072
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = 0
	Fn10143(m, l0, 3, b+1888)
	a = m.M
	goto c
ak:
	aZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = aZ
	gi = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gj
	a0 = 4694458215839039488
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aZ
	dc = Fn10130(m, b+1600, b+1584)
	a = m.M
	if dc != 0 {
		goto ah
	}
	goto b
u:
	aX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = 4695221345628192768
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = 0
	Fn10143(m, l0, 3, b+1936)
	a = m.M
	goto c
al:
	gg = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = gh
	Fn9072(m, b+5616, b+1808)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto u
v:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 4607182418800017408
	aW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aW
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if gb != aW {
		goto am
	}
	jm = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	if base.F64_gt(jm, float64(1)) == 0 {
		goto w
	}
	goto t
an:
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = f8
	Fn9872(m, b+5616, b+1744)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = ga
	goto v
x:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 4695220246116564992
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = 0
	Fn10143(m, l0, 3, b+2112)
	a = m.M
	goto c
ao:
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = f6
	Fn9072(m, b+5616, b+1488)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto x
ap:
	fo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fp
	Fn10157(m, b+5616, b+1376, 444352, 5738568)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aF
	cS = Fn10129(m, b+1360, 722592, 9)
	a = m.M
	if cS == 0 {
		goto aq
	}
	fq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fr
	Fn10157(m, b+3520, b+1344, 722640, 5738640)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if fs&4294967167 != 67 {
		goto ar
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = fu
as:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = 4695217222459588608
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = 4683926956029247488
	Fn10143(m, l0, 3, b+2304)
	a = m.M
	goto c
y:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = 4695216329106391040
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = 4683926956029247488
	Fn10143(m, l0, 3, b+2352)
	a = m.M
	goto c
at:
	fm = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fn
	Fn9072(m, b+5616, b+1392)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto y
e:
	bP = float64(127432)
	goto n
au:
	if v == 0 {
		goto e
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fl
	cP = Fn10003(m, b+1056)
	a = m.M
	if cP != 0 {
		goto r
	}
	goto e
f:
	bT = float64(127440)
	goto h
av:
	if ah == 0 {
		goto f
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fj
	cO = Fn10003(m, b+720)
	a = m.M
	if cO != 0 {
		goto m
	}
	goto f
aw:
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e0
	Fn10157(m, b+3536, b+400, 473728, 5737200)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)+3544))
	if cG != 72 {
		goto ax
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 1
	ji = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	cH = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(ji))))
	bK = base.F64_convert_i32_u(cH)
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = bK
	bM = bK
ay:
	if base.F64_eq(bM, float64(1)) != 0 {
		goto z
	}
	goto d
A:
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = eK
	S = e + l1
	eL = int64(*(*uint8)(unsafe.Add(a, uint32(S)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = eL
	jh = *(*float64)(unsafe.Add(a, uint32(S)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = jh
	eM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eN
	Fn10157(m, b+3472, b+64, 45304, 5737128)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eR
	Fn9870(m, b+3456, b+48, b+32, b+16)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if eS&4294967167 != 67 {
		goto az
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = eU
aA:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = 4695211243865112576
	eX = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = eY
	az = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = 4695211999779356672
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = az
	Fn10143(m, l0, 5, b+3088)
	a = m.M
	goto c
aB:
	eH = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eI
	Fn9072(m, b+5616, b+80)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto A
I:
	if f != 195 {
		goto aC
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	R = cx
aD:
	if R != 105 {
		goto b
	}
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = au
	eA = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = eB
	av = 4694457872241655808
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = au
	cz = Fn10130(m, b+1856, b+1840)
	a = m.M
	if cz == 0 {
		goto b
	}
	eC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = eD
	Fn10157(m, b+5616, b+1824, 747848, 5739360)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aw
	eE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = eE
	if aw&4294967167 != 67 {
		goto al
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = eG
	goto u
N:
	if f != 195 {
		goto aE
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	Q = cs
aF:
	if Q != 117 {
		goto b
	}
	ar = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = ar
	ev = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ew
	as = 4694725259725635584
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ar
	cu = Fn10130(m, b+1792, b+1776)
	a = m.M
	if cu == 0 {
		goto b
	}
	ex = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ey
	Fn10157(m, b+5616, b+1760, 212688, 5739216)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = at
	ez = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ez
	if base.I32_wrap_i64(at) != 72 {
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 1
	jg = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	cw = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(jg))))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(cw)
	goto v
M:
	if f != 195 {
		goto aG
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	O = co
aH:
	P = O & 65535
	if P == 105 {
		goto ak
	}
	if P != 110 {
		goto b
	}
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = ao
	eo = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ep
	ap = 4694674613471281152
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ao
	cq = Fn10130(m, b+1536, b+1520)
	a = m.M
	if cq == 0 {
		goto b
	}
	eq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = er
	Fn10157(m, b+5616, b+1504, 748272, 5739144)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aq
	es = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = es
	if aq&4294967167 != 67 {
		goto ao
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = eu
	goto x
L:
	if f != 195 {
		goto aI
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	N = ci
aJ:
	if N != 105 {
		goto b
	}
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = ak
	ef = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = eg
	al = 4694691106145697792
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ak
	ck = Fn10130(m, b+1472, b+1456)
	a = m.M
	if ck == 0 {
		goto b
	}
	eh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ei
	Fn10157(m, b+5616, b+1440, 444352, 5738424)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = am
	cm = Fn10129(m, b+1424, 726216, 11)
	a = m.M
	if cm == 0 {
		goto ap
	}
	ej = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ek
	Fn10157(m, b+3520, b+1408, 142880, 5738496)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if el&4294967167 != 67 {
		goto at
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = en
	goto y
H:
	if f != 195 {
		goto aK
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	L = ce
aL:
	if L != 116 {
		goto b
	}
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = ai
	ea = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = eb
	aj = 4694672758045409280
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ai
	cg = Fn10130(m, b+1104, b+1088)
	a = m.M
	if cg == 0 {
		goto b
	}
	ec = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ed
	Fn10157(m, b+5616, b+1072, 723208, 5737920)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = v
	ee = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ee
	if 1 < uint64(v+-1) {
		goto au
	}
	bI = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	bJ = float64(0)
	if base.F64_gt(bI, bJ)|base.F64_lt(bI, bJ) != 1 {
		goto e
	}
	goto r
G:
	if f != 195 {
		goto aM
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	K = ca
aN:
	if K != 116 {
		goto b
	}
	af = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = af
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d7
	ag = 4694671040058490880
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = af
	cc = Fn10130(m, b+768, b+752)
	a = m.M
	if cc == 0 {
		goto b
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d9
	Fn10157(m, b+3536, b+736, 723208, 5737416)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	if 1 < uint64(ah+-1) {
		goto av
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	bH = float64(0)
	if base.F64_gt(bG, bH)|base.F64_lt(bG, bH) != 1 {
		goto f
	}
	goto m
K:
	if f != 195 {
		goto aO
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	J = b6
aP:
	if J != 105 {
		goto b
	}
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = ab
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d3
	ac = 4694544596221296640
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ab
	b8 = Fn10130(m, b+432, b+416)
	a = m.M
	if b8 != 0 {
		goto aw
	}
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = ad
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d5
	ae = 4694350532418994176
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ad
	b9 = Fn10130(m, b+160, b+144)
	a = m.M
	if b9 == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695221757945053184
	goto c
J:
	if f != 195 {
		goto aQ
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	I = b2
aR:
	if I != 105 {
		goto b
	}
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = Z
	dV = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dW
	aa = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Z
	b4 = Fn10130(m, b+128, b+112)
	a = m.M
	if b4 == 0 {
		goto b
	}
	dX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dY
	Fn10157(m, b+3536, b+96, 232304, 5737056)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	if dZ&4294967167 != 67 {
		goto aB
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = d1
	goto A
aQ:
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	I = b3
	goto aR
aO:
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	J = b7
	goto aP
aM:
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	K = cb
	goto aN
aK:
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	L = cf
	goto aL
aI:
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	N = cj
	goto aJ
aG:
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	O = cp
	goto aH
aE:
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	Q = ct
	goto aF
aC:
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	R = cy
	goto aD
az:
	eV = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b))) = eW
	Fn9072(m, b+5616, b)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	goto aA
z:
	cJ = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	T = e + cJ
	e3 = int64(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[19]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = e3
	jj = *(*float64)(unsafe.Add(a, uint32(T)+uint32(_consts[20])))
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = jj
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e5
	Fn10157(m, b+3456, b+272, 473728, 5737272)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	aB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = aB
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aB
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e7
	Fn9878(m, b+3440, b+256, b+240)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fb
	Fn9870(m, b+3424, b+224, b+208, b+192)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if fc&4294967167 != 67 {
		goto aS
	}
	fd = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = fe
aT:
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = 0
	fh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = fh
	jk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = jk
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = 4695211243865112576
	Fn10143(m, l0, 3, b+3008)
	a = m.M
	goto c
aU:
	if base.I32_wrap_i64(aA) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(bL) != 1 {
		goto d
	}
	goto z
ax:
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e2
	Fn9872(m, b+3520, b+384)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	bL = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	aA = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if aA != 1 {
		goto aU
	}
	bM = bL
	goto ay
aS:
	ff = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fg
	Fn9072(m, b+5616, b+176)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto aT
aq:
	fx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fy
	Fn10157(m, b+5616, b+1312, 444352, 5738712)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aJ
	cW = Fn10129(m, b+1296, 206696, 8)
	a = m.M
	if cW == 0 {
		goto aV
	}
	fz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fA
	Fn10157(m, b+3520, b+1280, 206696, 5738784)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	if fB&4294967167 != 67 {
		goto aW
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = fD
aX:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = 4695218115812786176
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = 4683926956029247488
	Fn10143(m, l0, 3, b+2256)
	a = m.M
	goto c
ar:
	fv = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fw
	Fn9072(m, b+5616, b+1328)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto as
aV:
	fG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fH
	Fn10157(m, b+5616, b+1248, 444352, 5738856)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aN
	c0 = Fn10129(m, b+1232, 244120, 5)
	a = m.M
	if c0 == 0 {
		goto aY
	}
	fI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fJ
	Fn10157(m, b+5616, b+1216, 137896, 5738928)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = aP
	fK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = fK
	if aP&4294967167 != 67 {
		goto aZ
	}
	fL = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = fM
a0:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = 4695218871727030272
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = 0
	Fn10143(m, l0, 3, b+2208)
	a = m.M
	goto c
aW:
	fE = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fF
	Fn9072(m, b+5616, b+1264)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto aX
aY:
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(l1)
	U = e + l1
	fP = int64(*(*uint8)(unsafe.Add(a, uint32(U)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = fP
	jl = *(*float64)(unsafe.Add(a, uint32(U)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = jl
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fR
	Fn10157(m, b+3504, b+1184, 444352, 5739000)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fV
	Fn9878(m, b+5616, b+1168, b+1152)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if w == 0 {
		goto B
	}
	bN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if w != 7 {
		goto a1
	}
	if base.I32_trunc_sat_f64_u(bN) == 0 {
		goto B
	}
a1:
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = bN
a2:
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	if f0&4294967167 != 67 {
		goto a3
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = f2
a4:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = 4695219833799704576
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = 0
	Fn10143(m, l0, 3, b+2160)
	a = m.M
	goto c
aZ:
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fO
	Fn9072(m, b+5616, b+1200)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto a0
B:
	fW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fX
	Fn10157(m, b+3472, b+1136, 444352, 5739072)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = fZ
	goto a2
a3:
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = f4
	Fn9072(m, b+5616, b+1120)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto a4
w:
	bO = float64(0)
	goto s
am:
	gc = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gf
	c9 = Fn10149(m, b+1728, b+1712)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	if c9 == 1 {
		goto t
	}
	goto w
ai:
	gq = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gr
	Fn9072(m, b+5616, b+1552)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto aj
af:
	gC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gD
	Fn9072(m, b+2912, b+1616)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto ag
ad:
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gR
	Fn9072(m, b+5616, b+288)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto ae
o:
	gX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gY
	Fn10157(m, b+5616, b+992, 747848, 5738064)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = g
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = gZ
	if g == 0 {
		goto a5
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	if g != 7 {
		p = g
		B = A
		goto C
	}
	if base.I32_trunc_sat_f64_u(A) != 0 {
		p = g
		B = A
		goto C
	}
a5:
	p = 67
	B = float64(811000)
C:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = p
	if p&4294967167 != 67 {
		goto a6
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = g1
a7:
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if g6&4294967167 != 67 {
		goto a8
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = g8
a9:
	hb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = he
	Fn10157(m, b+3472, b+944, 725136, 5738136)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	hf = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = hg
	Fn9896(m, b+3456, b+928)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if hh&4294967167 != 67 {
		goto ba
	}
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = hj
bb:
	hm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hp
	Fn10157(m, b+3424, b+896, 760424, 5738208)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if q == 0 {
		goto bc
	}
	bS = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	if q != 7 {
		goto D
	}
	if base.I32_trunc_sat_f64_u(bS) != 0 {
		goto D
	}
bc:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 4695203409844764672
bd:
	hq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = hr
be:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = bl
	bm = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = 4695215092155809792
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = hv
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = 4695213855205228544
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = hx
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = y
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = bn
	hy = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = hz
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = bn
	Fn10143(m, l0, 9, b+2512)
	a = m.M
	goto c
V:
	if bj == 0 {
		goto p
	}
	gV = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gW
	dn = Fn10003(m, b+1008)
	a = m.M
	if dn == 0 {
		goto p
	}
	goto o
a6:
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = g3
	Fn9072(m, b+5616, b+976)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto a7
a8:
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ha
	Fn9072(m, b+5616, b+960)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto a9
ba:
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hl
	Fn9072(m, b+5616, b+912)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto bb
bf:
	hs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ht
	Fn9072(m, b+2912, b+880)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto be
D:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = q
	if q&4294967167 != 67 {
		goto bf
	}
	goto bd
X:
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hG
	Fn9072(m, b+5616, b+848)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto Y
Z:
	hM = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hN
	Fn9072(m, b+5616, b+832)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto aa
ab:
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hY
	Fn9072(m, b+5616, b+784)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto ac
i:
	h8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = h9
	Fn10157(m, b+5616, b+656, 747848, 5737560)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = i
	ia = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = ia
	if i == 0 {
		goto bg
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+3536))
	if i != 7 {
		s = i
		F = E
		goto E
	}
	if base.I32_trunc_sat_f64_u(E) != 0 {
		s = i
		F = E
		goto E
	}
bg:
	s = 67
	F = float64(811000)
E:
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = s
	if s&4294967167 != 67 {
		goto bh
	}
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ic
bi:
	ig = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	if ii&4294967167 != 67 {
		goto bj
	}
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = ik
bk:
	in = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = iq
	Fn10157(m, b+3472, b+608, 724936, 5737632)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = is
	Fn9896(m, b+3456, b+592)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	it = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	if it&4294967167 != 67 {
		goto bl
	}
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = iv
bm:
	iy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = iB
	Fn10157(m, b+3424, b+560, 760424, 5737704)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if t == 0 {
		goto bn
	}
	bW = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	if t != 7 {
		goto F
	}
	if base.I32_trunc_sat_f64_u(bW) != 0 {
		goto F
	}
bn:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = 4695203409844764672
bo:
	iC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = iD
bp:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = by
	bz = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = 4695213030571507712
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = iH
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = 4695213855205228544
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = iJ
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = z
	bA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bA
	iK = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = iL
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = bA
	Fn10143(m, l0, 9, b+2768)
	a = m.M
	goto c
O:
	if bw == 0 {
		goto j
	}
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = h7
	dE = Fn10003(m, b+672)
	a = m.M
	if dE == 0 {
		goto j
	}
	goto i
bh:
	id = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ie
	Fn9072(m, b+5616, b+640)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto bi
bj:
	il = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = im
	Fn9072(m, b+5616, b+624)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	goto bk
bl:
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ix
	Fn9072(m, b+5616, b+576)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto bm
bq:
	iE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = iF
	Fn9072(m, b+2912, b+544)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto bp
F:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = t
	if t&4294967167 != 67 {
		goto bq
	}
	goto bo
Q:
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = iS
	Fn9072(m, b+5616, b+512)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto R
S:
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = iZ
	Fn9072(m, b+5616, b+496)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto T
U:
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ja
	Fn9072(m, b+5616, b+448)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn7653(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var dO, a, dP, dQ, dR, aW, D, c, W, aX, dS, dT, dU, dV, dW, dX int32
	var dY, dZ, d0, d1, d2, d3, d4, aY, E, d5, F, X, d6, aZ, a0, a1 int32
	var d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, a2, Y, e, a3 int32
	var ej, ek, el, Z, em, en, eo, a4, ep, eq, er, es, a5, aa, f, a6 int32
	var et, eu, ev, ab, ew, ex, ey, a7, ez, eA, eB, eC, a8, ac, g, a9 int32
	var eD, eE, eF, ad, eG, eH, eI, ba, eJ, eK, eL, h, i, eM, bb, bc int32
	var ae, eN, eO, eP, eQ, eR, eS, bd, af, eT, eU, eV, eW, eX, eY, eZ int32
	var e0, ag, e1, e2, e3, e4, G, H, be, e5, e6, e7, e8, j, k, e9 int32
	var bf, bg, ah, fa, fb, fc, fd, fe, ff, bh, ai, fg, fh, fi, fj, fk int32
	var fl, fm, fn, aj, fo, fp, fq, fr, I, J, bi, fs, ft, fu, fv, l int32
	var n, fw, bj, bk, ak, fx, fy, fz, fA, fB, fC, bl, al, fD, fE, fF int32
	var fG, fH, fI, fJ, fK, am, fL, fM, fN, fO, fP, fQ, K, L, bm, bn int32
	var fR, bo, fS int32
	var d, bp, bq, br, fT, fU, bs, fV, fW, bt, fX, fY, fZ, f0, f1, f2 int64
	var f3, f4, f5, f6, f7, f8, bu, f9, ga, bv, bw, bx, by, gb, gc, gd int64
	var ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, bz, gq, gr, gs, gt int64
	var bA, gu, gv, bB, bC, bD, bE, bF, bG, gw, gx, gy, gz, gA, gB, gC int64
	var gD, gE, gF, gG, gH, gI, gJ, gK, gL, bH, bI, gM, gN, bJ, gO, gP int64
	var an, gQ, gR, gS, ao, gT, gU, gV, bK, bL, bM, bN, gW, gX, gY, gZ int64
	var g0, g1, g2, g3, g4, g5, g6, g7, ap, bO, bP, bQ, g8, g9, bR, bS int64
	var o, ha, hb, hc, hd, p, bT, bU, he, hf, hg, hh, hi, hj, hk, aq int64
	var bV, bW, bX, hl, hm, bY, bZ, q, hn, ho, hp, hq, r, b0, b1, hr int64
	var hs, ht, hu, hv, hw, hx, ar, b2, b3, b4, hy, hz, b5, b6, s, hA int64
	var hB, hC, hD, t, b7, b8, hE, hF, hG, hH, hI, b9, ca, hJ, cb, hK int64
	var hL, hM, cc, as, at, cd, hN, hO, ce, cf, au, cg, A, u, hP, av int64
	var ch, hQ, aw, ci, cj, hR, hS, ck, cl, hT, hU, ax, hV, ay, N, v int64
	var cm, cn, hW, hX, co, cp, hY, hZ, h0, h1, h2, h3, h4, h5, h6, cq int64
	var az, h7, cr, h8, cs, h9, ct, O, aA, ia, ib, ic, id, ie, ig, ih int64
	var ii, ij, cu, ik, il, im, cv, cw, cx, cy, cz, cA, in, io, ip, iq int64
	var cB, cC, ir, cD, is, it, iu, cE, aB, aC, cF, iv, iw, cG, cH, aD int64
	var cI, B, w, ix, aE, cJ, iy, aF, cK, cL, iz, iA, cM, cN, iB, iC int64
	var aG, iD, aH, P, x, cO, cP, iE, iF, cQ, cR, iG, iH, iI, iJ, iK int64
	var iL, iM, iN, iO, cS, aI, iP, cT, iQ, cU, iR, cV, Q, aJ, iS, iT int64
	var iU, iV, iW, iX, iY, iZ, i0, cW, i1, i2, i3, cX, cY, cZ, c0, c1 int64
	var c2, i4, i5, i6, i7, c3, c4, i8, c5, i9, c6, aK, aL, c7, ja, jb int64
	var c8, c9, aM, da, C, y, jc, aN, db, jd, aO, dc, dd, je, jf, de int64
	var df, jg, jh, aP, ji, aQ, R, z, dg, dh, jj, jk, di, dj, jl, jm int64
	var jn, jo, jp, jq, jr, js, jt, dk, aR, ju, dl, jv, jw, dm, S, aS int64
	var jx, jy, jz, jA, jB, jC, jD, dn, do, dp, dq, jE, jF, jG, jH, jI int64
	var jJ, jK, jL, dr, jM, jN, jO, ds int64
	var dt, du, dv, dw, dx, dy, dz, dA, jP, jQ, jR, jS, jT, jU, jV, dB float64
	var dC, jW, jX, jY, dD, dE, jZ, j0, j1, dF, dG, j2, dH, j3, j4, dI float64
	var j5, aT, j6, j7, j8, j9, T, ka, kb, dJ, kc, kd, dK, ke, aU, kf float64
	var kg, kh, ki, U, kj, kk, dL, kl, km, dM, kn, aV, ko, kp, kq, kr float64
	var V, ks, dN float64
	dO = m.G0
	a = dO - 5088
	m.G0 = a
	if 33030144 <= uint32(a+3024) {
		goto K
	}
	dP = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(dP-(a+3024)) < 131073 {
		goto K
	}
	Fn8678(m, a+3024)
	b = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
K:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = d
	bp = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = bp
	bq = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = bq
	br = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = d
	Fn8869(m, a+3008, a+2160, a+2144, a+2128)
	b = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	aW = 0
	D = Fn10106(m, aW, 2)
	b = m.M
	fT = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = fU
	Fn10109(m, D, aW, a+2112)
	b = m.M
	c = *(*int32)(unsafe.Add(b, _consts[1]))
	*(*int32)(unsafe.Add(b, uint32(D+c))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = 72
	dt = base.F64_convert_i32_u(D)
	*(*float64)(unsafe.Add(b, uint32(a)+2992)) = dt
	W = int32(*(*uint8)(unsafe.Add(b, _consts[9])))
	aX = D
	du = dt
ai:
	dS = *(*int32)(unsafe.Add(b, uint32(c+aX)+12))
	if dS == 0 {
		goto aj
	}
	bs = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = bs
	fV = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = fV
	fW = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = fW
	bt = 4686542969069633536
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = bs
	Fn9303(m, a+2944, a+2096, a+2080, 394662465)
	b = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	fX = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = fX
	fY = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = fZ
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = f0
	Fn9881(m, a+2960, a+2064, a+2048)
	b = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
ak:
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = f5
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = f7
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = f8
	Fn8778(m, a+2704, a+2016)
	b = m.M
	bu = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	if 1 < uint64(bu+-1) {
		goto al
	}
	dv = *(*float64)(unsafe.Add(b, uint32(a)+2704))
	dw = float64(0)
	if base.F64_gt(dv, dw)|base.F64_lt(dv, dw) == 1 {
		goto L
	}
M:
	gj = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = gj
	gk = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = gk
	gl = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = gm
	Fn8803(m, a+5072, a+1904, a+1888)
	b = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	gn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = gp
am:
	bz = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	if 1 < uint64(bz+-1) {
		goto an
	}
	dx = *(*float64)(unsafe.Add(b, uint32(a)+2960))
	dy = float64(0)
	if base.F64_gt(dx, dy)|base.F64_lt(dx, dy) != 1 {
		goto i
	}
b:
	dN = *(*float64)(unsafe.Add(b, uint32(a)+2992))
	bo = base.I32_trunc_sat_f64_u(dN)
	fS = *(*int32)(unsafe.Add(b, uint32(c+bo)))
	if fS != 0 {
		aX = bo
		du = dN
		goto ai
	}
	ds = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ds
	*(*int64)(unsafe.Add(b, uint32(l0))) = ds
	m.G0 = a + 5088
	return
a:
	return
aj:
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = f1
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = f2
	Fn8734(m, a+5072, a+2032)
	b = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = f3
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = f4
	goto ak
L:
	bv = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = bw
	bx = 4686342583075471360
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = bx
	by = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = by
	Fn9303(m, a+2928, a+1984, a+1968, -1535856657)
	b = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	gb = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = gb
	gc = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = gg
	Fn9870(m, a+5072, a+1952, a+1936, a+1920)
	b = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	gh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = gh
	gi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = gi
	goto am
al:
	if bu == 0 {
		goto M
	}
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = f9
	ga = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = ga
	dW = Fn10003(m, a+2000)
	b = m.M
	if dW == 0 {
		goto M
	}
	goto L
i:
	gs = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = gs
	gt = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = gt
	Fn8778(m, a+2672, a+1856)
	b = m.M
	bA = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	if 1 < uint64(bA+-1) {
		goto ao
	}
	dz = *(*float64)(unsafe.Add(b, uint32(a)+2672))
	dA = float64(0)
	if base.F64_gt(dz, dA)|base.F64_lt(dz, dA) == 1 {
		goto N
	}
O:
	gC = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = gC
	gD = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = gD
	gE = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = gE
	gF = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = gF
	Fn8871(m, a+5072, a+1744, a+1728)
	b = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	gG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = gG
	gH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = gH
ap:
	aY = 0
	jP = *(*float64)(unsafe.Add(b, uint32(l2)))
	gI = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if gI == 7 {
		goto aq
	}
	E = aY
ar:
	if E == 0 {
		F = aY
		goto as
	}
	d5 = int32(*(*uint16)(unsafe.Add(b, uint32(c+E)+6)))
	F = d5
as:
	if F == 0 {
		goto P
	}
	X = *(*int32)(unsafe.Add(b, uint32(c+6110232+F<<2&28)))
	if int32(uint32(X)>>16) != F {
		goto P
	}
	d6 = *(*int32)(unsafe.Add(b, uint32(c+E)+12))
	aZ = c + d6
	a0 = X & 65535
	a1 = a0 << 3
	gJ = int64(*(*uint8)(unsafe.Add(b, uint32(aZ+a0+a1&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = gJ
	jQ = *(*float64)(unsafe.Add(b, uint32(aZ+a1+X&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = jQ
at:
	bH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = bH
	gM = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = gM
	gN = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = gN
	Fn9900(m, a+2912, a+1696, a+1680)
	b = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	if bJ == 0 {
		goto b
	}
	if bJ != 7 {
		goto au
	}
	jR = *(*float64)(unsafe.Add(b, uint32(a)+2912))
	if base.I32_trunc_sat_f64_u(jR) == 0 {
		goto b
	}
au:
	gO = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = gO
	gP = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = gP
	Fn10157(m, a+5072, a+1664, 660608, 6110304)
	b = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = an
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = gQ
	if an == 0 {
		goto av
	}
	if an != 7 {
		goto b
	}
	jS = *(*float64)(unsafe.Add(b, uint32(a)+2960))
	if base.I32_trunc_sat_f64_u(jS) != 0 {
		goto b
	}
av:
	gR = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = gR
	gS = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = gS
	Fn10157(m, a+5072, a+1648, 147544, 6110376)
	b = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = ao
	gT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = gT
	if ao == 0 {
		goto aw
	}
	if ao != 7 {
		goto b
	}
	jT = *(*float64)(unsafe.Add(b, uint32(a)+2960))
	if base.I32_trunc_sat_f64_u(jT) != 0 {
		goto b
	}
aw:
	gU = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = gU
	gV = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = gV
	Fn10157(m, a+5072, a+1632, 3152, 6110448)
	b = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = bK
	Fn10157(m, a+5072, a+1616, 139696, 6110520)
	b = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = bM
	ed = Fn10129(m, a+1600, 135696, 8)
	b = m.M
	if ed == 0 {
		goto ax
	}
	gW = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = gW
	gX = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = gX
	gY = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = gY
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = gZ
	Fn10157(m, a+2896, a+1584, 3152, 6110880)
	b = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = g0
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = g1
	Fn10157(m, a+2880, a+1568, 96600, 6110952)
	b = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	g2 = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = g2
	g3 = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = g3
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = g4
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = g5
	Fn7652(m, a+5072, a+1552, a+1536)
	b = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
ax:
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = g6
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = g7
	Fn10157(m, a+5072, a+1520, 894120, 6111024)
	b = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = ap
	bO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = bO
	bP = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = bO
	bQ = ap & 4294967295
	if bQ == 72 {
		goto ay
	}
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = g8
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = g9
	Fn9115(m, a+5072, a+1504)
	b = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = bR
	Fn10116(m, a+1488)
	b = m.M
ay:
	jU = *(*float64)(unsafe.Add(b, uint32(a)+2944))
	a2 = base.I32_trunc_sat_f64_u(jU)
	Y = c + a2
	e = 0
c:
	if bQ != 72 {
		goto az
	}
	a3 = *(*int32)(unsafe.Add(b, uint32(Y)))
	if a3 <= e {
		goto j
	}
	if uint32(a3) <= uint32(e) {
		goto k
	}
	ej = *(*int32)(unsafe.Add(b, uint32(Y)+8))
	if uint32(ej) <= uint32(e) {
		goto k
	}
	ek = *(*int32)(unsafe.Add(b, uint32(Y)+4))
	o = *(*int64)(unsafe.Add(b, uint32(c+ek+e<<3)))
	if o == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(o) {
		goto aA
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = o
l:
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = c4
	i8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = i8
	if base.I32_wrap_i64(c4) != 0 {
		goto aB
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2640)) = base.F64_convert_i32_u(a2)
	c5 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = c5
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = c5
	i9 = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = i9
	Fn9424(m, a+2864, a+400, e)
	b = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
aB:
	l = e + 1
m:
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = c6
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = c6
	aK = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = aL
	dL = *(*float64)(unsafe.Add(b, uint32(a)+2880))
	n = base.I32_wrap_i64(aL)
	if uint32(n+-80) < 12 {
		aO = aK
		goto Q
	}
	c7 = 0
	if n == 72 {
		C = c7
		goto R
	}
	if n == 195 {
		C = c7
		goto R
	}
	ja = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ja
	jb = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = jb
	Fn9115(m, a+5072, a+384)
	b = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = c9
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = c9
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = c8
	Fn10116(m, a+368)
	b = m.M
	kl = *(*float64)(unsafe.Add(b, uint32(a)+2864))
	bj = base.I32_trunc_sat_f64_u(kl)
	aM = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	da = aM & 4294967295
	if da != 0 {
		goto S
	}
	if bj != 0 {
		goto S
	}
	C = aM
R:
	if n != 72 {
		aO = C
		goto Q
	}
	bk = base.I32_trunc_sat_f64_u(dL)
	ak = c + bk
	fx = *(*int32)(unsafe.Add(b, uint32(ak)))
	if fx == 0 {
		goto d
	}
	fy = *(*int32)(unsafe.Add(b, uint32(ak)+8))
	if fy == 0 {
		goto d
	}
	fz = *(*int32)(unsafe.Add(b, uint32(ak)+4))
	y = *(*int64)(unsafe.Add(b, uint32(c+fz)))
	if y == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(y) {
		goto aC
	}
	aV = base.F64_reinterpret_i64(y)
	aQ = 1
	R = C
T:
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = aQ
	*(*float64)(unsafe.Add(b, uint32(a)+2848)) = aV
	if n != 72 {
		goto aD
	}
	bl = base.I32_trunc_sat_f64_u(dL)
	al = c + bl
	fD = *(*int32)(unsafe.Add(b, uint32(al)))
	if uint32(fD) < 2 {
		goto n
	}
	fE = *(*int32)(unsafe.Add(b, uint32(al)+8))
	if uint32(fE) <= 1 {
		goto n
	}
	fF = *(*int32)(unsafe.Add(b, uint32(al)+4))
	z = *(*int64)(unsafe.Add(b, uint32(c+fF)+8))
	if z == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(z) {
		goto aE
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = z
o:
	aR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = aR
	ju = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = ju
	if base.I32_wrap_i64(aR) != 0 {
		dm = aR
		goto aF
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2560)) = base.F64_convert_i32_u(bl)
	dl = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = dl
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = dl
	jv = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = jv
	Fn9424(m, a+2832, a+176, 1)
	b = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	jw = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	dm = jw
aF:
	kr = *(*float64)(unsafe.Add(b, uint32(a)+2832))
	am = 0
	V = kr
	S = dm
	aS = R
U:
	if aS != 0 {
		goto aG
	}
	if am == 0 {
		goto aH
	}
aG:
	Fn10117(m)
	b = m.M
	jx = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = jx
	jy = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = jy
	Fn9116(m, a+5072, a+160)
	b = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
aH:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = V
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = S
	if S != 1 {
		goto V
	}
	jz = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if jz != 1 {
		goto V
	}
	ks = *(*float64)(unsafe.Add(b, uint32(l3)))
	if base.F64_ge(V, ks) != 0 {
		e = l
		goto c
	}
aI:
	fO = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(du))+12))
	if fO == 0 {
		goto aJ
	}
	dn = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = do
	dp = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = dp
	dq = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = dq
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = do
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = dn
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = dp
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = dq
	Fn9303(m, a+2816, a+112, a+96, -378767545)
	b = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	jE = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = jE
	jF = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = jF
	jG = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = jG
	jH = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = jH
	jI = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = jI
	jJ = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = jJ
	Fn9870(m, a+5072, a+80, a+64, a+48)
	b = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	e = l
	goto c
an:
	if bz == 0 {
		goto i
	}
	gq = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = gq
	gr = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = gr
	d0 = Fn10003(m, a+1872)
	b = m.M
	if d0 != 0 {
		goto b
	}
	goto i
N:
	bB = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = bC
	bD = 4676515423024316416
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = bD
	bE = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = bE
	Fn9303(m, a+5072, a+1824, a+1808, -130334799)
	b = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = bF
	gw = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = gx
	gy = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = gy
	gz = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = gz
	Fn9870(m, a+5072, a+1792, a+1776, a+1760)
	b = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	gA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = gA
	gB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = gB
	goto ap
ao:
	if bA == 0 {
		goto O
	}
	gu = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = gu
	gv = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = gv
	d1 = Fn10003(m, a+1840)
	b = m.M
	if d1 == 0 {
		goto O
	}
	goto N
aq:
	E = base.I32_trunc_sat_f64_u(jP)
	goto ar
P:
	gK = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = gK
	gL = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = gL
	Fn9162(m, a+5072, a+1712, 427392, 6110232)
	b = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	goto at
k:
	c3 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = c3
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = c3
	goto l
j:
	hg = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	if hg != 0 {
		goto aK
	}
	jW = *(*float64)(unsafe.Add(b, uint32(a)+2928))
	if base.I32_trunc_sat_f64_u(jW) == 0 {
		goto aL
	}
aK:
	Fn10117(m)
	b = m.M
	hh = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = hh
	hi = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = hi
	Fn9116(m, a+5072, a+1440)
	b = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
aL:
	hj = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = hj
	hk = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = hk
	Fn10157(m, a+5072, a+1424, 129680, 6111096)
	b = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = aq
	bV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = bV
	bW = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = bV
	bX = aq & 4294967295
	if bX == 72 {
		goto aM
	}
	hl = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = hl
	hm = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = hm
	Fn9115(m, a+5072, a+1408)
	b = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = bY
	Fn10116(m, a+1392)
	b = m.M
aM:
	jX = *(*float64)(unsafe.Add(b, uint32(a)+2944))
	a5 = base.I32_trunc_sat_f64_u(jX)
	aa = c + a5
	f = 0
e:
	if bX != 72 {
		goto aN
	}
	a6 = *(*int32)(unsafe.Add(b, uint32(aa)))
	if a6 <= f {
		goto p
	}
	if uint32(a6) <= uint32(f) {
		goto q
	}
	et = *(*int32)(unsafe.Add(b, uint32(aa)+8))
	if uint32(et) <= uint32(f) {
		goto q
	}
	eu = *(*int32)(unsafe.Add(b, uint32(aa)+4))
	q = *(*int64)(unsafe.Add(b, uint32(c+eu+f<<3)))
	if q == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(q) {
		goto aO
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = q
r:
	cC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = cC
	ir = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = ir
	if base.I32_wrap_i64(cC) != 0 {
		goto aP
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2480)) = base.F64_convert_i32_u(a5)
	cD = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = cD
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = cD
	is = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = is
	Fn9424(m, a+5072, a+816, f)
	b = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	it = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = it
	iu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = iu
aP:
	j = f + 1
s:
	cE = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = cE
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = cE
	aB = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = aC
	dJ = *(*float64)(unsafe.Add(b, uint32(a)+2880))
	k = base.I32_wrap_i64(aC)
	if uint32(k+-80) < 12 {
		aF = aB
		goto W
	}
	cF = 0
	if k == 72 {
		B = cF
		goto X
	}
	if k == 195 {
		B = cF
		goto X
	}
	iv = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = iv
	iw = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = iw
	Fn9115(m, a+5072, a+800)
	b = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = cH
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = cH
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = cG
	Fn10116(m, a+784)
	b = m.M
	kc = *(*float64)(unsafe.Add(b, uint32(a)+2864))
	bf = base.I32_trunc_sat_f64_u(kc)
	aD = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	cI = aD & 4294967295
	if cI != 0 {
		goto Y
	}
	if bf != 0 {
		goto Y
	}
	B = aD
X:
	if k != 72 {
		aF = B
		goto W
	}
	bg = base.I32_trunc_sat_f64_u(dJ)
	ah = c + bg
	fa = *(*int32)(unsafe.Add(b, uint32(ah)))
	if fa == 0 {
		goto f
	}
	fb = *(*int32)(unsafe.Add(b, uint32(ah)+8))
	if fb == 0 {
		goto f
	}
	fc = *(*int32)(unsafe.Add(b, uint32(ah)+4))
	w = *(*int64)(unsafe.Add(b, uint32(c+fc)))
	if w == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(w) {
		goto aQ
	}
	aU = base.F64_reinterpret_i64(w)
	aH = 1
	P = B
Z:
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = aH
	*(*float64)(unsafe.Add(b, uint32(a)+2800)) = aU
	if k != 72 {
		goto aR
	}
	bh = base.I32_trunc_sat_f64_u(dJ)
	ai = c + bh
	fg = *(*int32)(unsafe.Add(b, uint32(ai)))
	if uint32(fg) < 2 {
		goto t
	}
	fh = *(*int32)(unsafe.Add(b, uint32(ai)+8))
	if uint32(fh) <= 1 {
		goto t
	}
	fi = *(*int32)(unsafe.Add(b, uint32(ai)+4))
	x = *(*int64)(unsafe.Add(b, uint32(c+fi)+8))
	if x == 0 {
		goto t
	}
	if 18444492273895866367 < uint64(x) {
		goto aS
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = x
u:
	aI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = aI
	iP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = iP
	if base.I32_wrap_i64(aI) != 0 {
		cV = aI
		goto aT
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2400)) = base.F64_convert_i32_u(bh)
	cT = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = cT
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = cT
	iQ = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = iQ
	Fn9424(m, a+5072, a+592, 1)
	b = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	cU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = cU
	iR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = iR
	cV = cU
aT:
	ki = *(*float64)(unsafe.Add(b, uint32(a)+2832))
	aj = 0
	U = ki
	Q = cV
	aJ = P
aa:
	if aJ != 0 {
		goto aU
	}
	if aj == 0 {
		goto aV
	}
aU:
	Fn10117(m)
	b = m.M
	iS = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = iS
	iT = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = iT
	Fn9116(m, a+5072, a+576)
	b = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
aV:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = U
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = Q
	if Q != 1 {
		goto ab
	}
	iU = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if iU != 1 {
		goto ab
	}
	kj = *(*float64)(unsafe.Add(b, uint32(l3)))
	if base.F64_ge(U, kj) != 0 {
		f = j
		goto e
	}
aW:
	kk = *(*float64)(unsafe.Add(b, uint32(a)+2992))
	fr = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(kk))+12))
	if fr != 0 {
		goto aX
	}
	I = Fn10049(m, W, 72)
	b = m.M
	J = c + I
	*(*int64)(unsafe.Add(b, uint32(J)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(J)+4)) = I + 16
	bi = 0
	*(*int32)(unsafe.Add(b, uint32(J))) = bi
	iZ = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = iZ
	i0 = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = i0
	Fn10109(m, I, bi, a+448)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(J))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2336)) = base.F64_convert_i32_u(I)
	cW = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = cW
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = cW
	i1 = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = i1
	i2 = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = i2
	i3 = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = i3
	Fn9301(m, a+5072, a+432, a+416)
	b = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	f = j
	goto e
az:
	ha = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = ha
	hb = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = hb
	Fn9207(m, a+5072, a+1472)
	b = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	hc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = hc
	hd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = hd
	jV = *(*float64)(unsafe.Add(b, uint32(a)+2928))
	Z = c + base.I32_trunc_sat_f64_u(jV)
	em = *(*int32)(unsafe.Add(b, uint32(Z)))
	if uint32(em) < 3 {
		goto v
	}
	en = *(*int32)(unsafe.Add(b, uint32(Z)+8))
	if uint32(en) <= 2 {
		goto v
	}
	eo = *(*int32)(unsafe.Add(b, uint32(Z)+4))
	p = *(*int64)(unsafe.Add(b, uint32(c+eo)+16))
	if p == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(p) {
		goto aY
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = p
w:
	bU = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	if 1 < uint64(bU+-1) {
		goto aZ
	}
	dB = *(*float64)(unsafe.Add(b, uint32(a)+2624))
	dC = float64(0)
	if base.F64_gt(dB, dC)|base.F64_lt(dB, dC) != 1 {
		l = e
		goto m
	}
	goto j
aA:
	if o&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto l
v:
	bT = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = bT
	goto w
aY:
	if p&4398046511104 != 0 {
		a4 = a + 2624
		*(*int64)(unsafe.Add(b, uint32(a4)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(a4))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2624)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto w
aZ:
	if bU == 0 {
		l = e
		goto m
	}
	he = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = he
	hf = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = hf
	ep = Fn10003(m, a+1456)
	b = m.M
	if ep == 0 {
		l = e
		goto m
	}
	goto j
q:
	cB = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = cB
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = cB
	goto r
p:
	ht = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	if ht != 0 {
		goto a0
	}
	jZ = *(*float64)(unsafe.Add(b, uint32(a)+2928))
	if base.I32_trunc_sat_f64_u(jZ) == 0 {
		goto a1
	}
a0:
	Fn10117(m)
	b = m.M
	hu = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = hu
	hv = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = hv
	Fn9116(m, a+5072, a+1344)
	b = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
a1:
	hw = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = hw
	hx = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = hx
	Fn10157(m, a+5072, a+1328, 624480, 6111168)
	b = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = ar
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = b2
	b3 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = b2
	b4 = ar & 4294967295
	if b4 == 72 {
		goto a2
	}
	hy = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = hy
	hz = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = hz
	Fn9115(m, a+5072, a+1312)
	b = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = b5
	Fn10116(m, a+1296)
	b = m.M
a2:
	j0 = *(*float64)(unsafe.Add(b, uint32(a)+2944))
	a8 = base.I32_trunc_sat_f64_u(j0)
	ac = c + a8
	g = 0
g:
	if b4 != 72 {
		goto a3
	}
	a9 = *(*int32)(unsafe.Add(b, uint32(ac)))
	if a9 <= g {
		goto x
	}
	if uint32(a9) <= uint32(g) {
		goto y
	}
	eD = *(*int32)(unsafe.Add(b, uint32(ac)+8))
	if uint32(eD) <= uint32(g) {
		goto y
	}
	eE = *(*int32)(unsafe.Add(b, uint32(ac)+4))
	s = *(*int64)(unsafe.Add(b, uint32(c+eE+g<<3)))
	if s == 0 {
		goto y
	}
	if 18444492273895866367 < uint64(s) {
		goto a4
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = s
z:
	ca = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = ca
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = hJ
	if base.I32_wrap_i64(ca) != 0 {
		goto a5
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2320)) = base.F64_convert_i32_u(a8)
	cb = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = cb
	hK = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = hK
	Fn9424(m, a+5072, a+1232, g)
	b = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	hL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = hL
	hM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = hM
a5:
	h = g + 1
A:
	cc = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = cc
	as = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = at
	dH = *(*float64)(unsafe.Add(b, uint32(a)+2880))
	i = base.I32_wrap_i64(at)
	if uint32(i+-80) < 12 {
		aw = as
		goto ac
	}
	cd = 0
	if i == 72 {
		A = cd
		goto ad
	}
	if i == 195 {
		A = cd
		goto ad
	}
	hN = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = hN
	hO = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = hO
	Fn9115(m, a+5072, a+1216)
	b = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = ce
	Fn10116(m, a+1200)
	b = m.M
	j3 = *(*float64)(unsafe.Add(b, uint32(a)+2864))
	bb = base.I32_trunc_sat_f64_u(j3)
	au = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	cg = au & 4294967295
	if cg != 0 {
		goto ae
	}
	if bb != 0 {
		goto ae
	}
	A = au
ad:
	if i != 72 {
		aw = A
		goto ac
	}
	bc = base.I32_trunc_sat_f64_u(dH)
	ae = c + bc
	eN = *(*int32)(unsafe.Add(b, uint32(ae)))
	if eN == 0 {
		goto h
	}
	eO = *(*int32)(unsafe.Add(b, uint32(ae)+8))
	if eO == 0 {
		goto h
	}
	eP = *(*int32)(unsafe.Add(b, uint32(ae)+4))
	u = *(*int64)(unsafe.Add(b, uint32(c+eP)))
	if u == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(u) {
		goto a6
	}
	aT = base.F64_reinterpret_i64(u)
	ay = 1
	N = A
af:
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = ay
	*(*float64)(unsafe.Add(b, uint32(a)+2784)) = aT
	if i != 72 {
		goto a7
	}
	bd = base.I32_trunc_sat_f64_u(dH)
	af = c + bd
	eT = *(*int32)(unsafe.Add(b, uint32(af)))
	if uint32(eT) < 2 {
		goto B
	}
	eU = *(*int32)(unsafe.Add(b, uint32(af)+8))
	if uint32(eU) <= 1 {
		goto B
	}
	eV = *(*int32)(unsafe.Add(b, uint32(af)+4))
	v = *(*int64)(unsafe.Add(b, uint32(c+eV)+8))
	if v == 0 {
		goto B
	}
	if 18444492273895866367 < uint64(v) {
		goto a8
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = v
C:
	az = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = az
	h7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = h7
	if base.I32_wrap_i64(az) != 0 {
		ct = az
		goto a9
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2240)) = base.F64_convert_i32_u(bd)
	cr = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = cr
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = cr
	h8 = *(*int64)(unsafe.Add(b, uint32(a)+2240))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = h8
	Fn9424(m, a+5072, a+1008, 1)
	b = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = cs
	h9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = h9
	ct = cs
a9:
	j9 = *(*float64)(unsafe.Add(b, uint32(a)+2832))
	ag = 0
	T = j9
	O = ct
	aA = N
ag:
	if aA != 0 {
		goto ba
	}
	if ag == 0 {
		goto bb
	}
ba:
	Fn10117(m)
	b = m.M
	ia = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = ia
	ib = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = ib
	Fn9116(m, a+5072, a+992)
	b = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
bb:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = T
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = O
	if O != 1 {
		goto ah
	}
	ic = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if ic != 1 {
		goto ah
	}
	ka = *(*float64)(unsafe.Add(b, uint32(l3)))
	if base.F64_ge(T, ka) != 0 {
		g = h
		goto g
	}
bc:
	kb = *(*float64)(unsafe.Add(b, uint32(a)+2992))
	e4 = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(kb))+12))
	if e4 != 0 {
		goto bd
	}
	G = Fn10049(m, W, 72)
	b = m.M
	H = c + G
	*(*int64)(unsafe.Add(b, uint32(H)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(H)+4)) = G + 16
	be = 0
	*(*int32)(unsafe.Add(b, uint32(H))) = be
	ii = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = ii
	ij = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = ij
	Fn10109(m, G, be, a+864)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(H))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2176)) = base.F64_convert_i32_u(G)
	cu = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = cu
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = cu
	ik = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = ik
	il = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = il
	im = *(*int64)(unsafe.Add(b, uint32(a)+2176))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = im
	Fn9301(m, a+5072, a+848, a+832)
	b = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	g = h
	goto g
aN:
	hn = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = hn
	ho = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = ho
	Fn9207(m, a+5072, a+1376)
	b = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	hp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = hp
	hq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = hq
	jY = *(*float64)(unsafe.Add(b, uint32(a)+2928))
	ab = c + base.I32_trunc_sat_f64_u(jY)
	ew = *(*int32)(unsafe.Add(b, uint32(ab)))
	if uint32(ew) < 3 {
		goto D
	}
	ex = *(*int32)(unsafe.Add(b, uint32(ab)+8))
	if uint32(ex) <= 2 {
		goto D
	}
	ey = *(*int32)(unsafe.Add(b, uint32(ab)+4))
	r = *(*int64)(unsafe.Add(b, uint32(c+ey)+16))
	if r == 0 {
		goto D
	}
	if 18444492273895866367 < uint64(r) {
		goto be
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = r
E:
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	if 1 < uint64(b1+-1) {
		goto bf
	}
	dD = *(*float64)(unsafe.Add(b, uint32(a)+2464))
	dE = float64(0)
	if base.F64_gt(dD, dE)|base.F64_lt(dD, dE) != 1 {
		j = f
		goto s
	}
	goto p
aO:
	if q&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto r
D:
	b0 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = b0
	goto E
be:
	if r&4398046511104 != 0 {
		a7 = a + 2464
		*(*int64)(unsafe.Add(b, uint32(a7)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(a7))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto E
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2464)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto E
bf:
	if b1 == 0 {
		j = f
		goto s
	}
	hr = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = hr
	hs = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = hs
	ez = Fn10003(m, a+1360)
	b = m.M
	if ez == 0 {
		j = f
		goto s
	}
	goto p
y:
	b9 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = b9
	goto z
x:
	hG = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	if hG != 0 {
		goto bg
	}
	j2 = *(*float64)(unsafe.Add(b, uint32(a)+2928))
	if base.I32_trunc_sat_f64_u(j2) == 0 {
		goto b
	}
bg:
	Fn10117(m)
	b = m.M
	hH = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = hH
	hI = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = hI
	Fn9116(m, a+5072, a+1248)
	b = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	goto b
a3:
	hA = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = hA
	hB = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = hB
	Fn9207(m, a+5072, a+1280)
	b = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	hC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = hC
	hD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = hD
	j1 = *(*float64)(unsafe.Add(b, uint32(a)+2928))
	ad = c + base.I32_trunc_sat_f64_u(j1)
	eG = *(*int32)(unsafe.Add(b, uint32(ad)))
	if uint32(eG) < 3 {
		goto F
	}
	eH = *(*int32)(unsafe.Add(b, uint32(ad)+8))
	if uint32(eH) <= 2 {
		goto F
	}
	eI = *(*int32)(unsafe.Add(b, uint32(ad)+4))
	t = *(*int64)(unsafe.Add(b, uint32(c+eI)+16))
	if t == 0 {
		goto F
	}
	if 18444492273895866367 < uint64(t) {
		goto bh
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = t
G:
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	if 1 < uint64(b8+-1) {
		goto bi
	}
	dF = *(*float64)(unsafe.Add(b, uint32(a)+2304))
	dG = float64(0)
	if base.F64_gt(dF, dG)|base.F64_lt(dF, dG) != 1 {
		h = g
		goto A
	}
	goto x
a4:
	if s&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto z
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto z
F:
	b7 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = b7
	goto G
bh:
	if t&4398046511104 != 0 {
		ba = a + 2304
		*(*int64)(unsafe.Add(b, uint32(ba)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ba))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto G
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2304)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto G
bi:
	if b8 == 0 {
		h = g
		goto A
	}
	hE = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = hE
	hF = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = hF
	eJ = Fn10003(m, a+1264)
	b = m.M
	if eJ == 0 {
		h = g
		goto A
	}
	goto x
B:
	cq = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = cq
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = cq
	goto C
ae:
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = h1
	h2 = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = h2
	Fn9207(m, a+5072, a+1168)
	b = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	h3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = h3
	j7 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(b, uint32(a)+2784)) = j7
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = h4
	h5 = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = h5
	Fn9207(m, a+5072, a+1152)
	b = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	h6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	j8 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	ag = base.B2i32(cg == 0) | base.B2i32(bb != 0)
	T = j8
	O = h6
	aA = au
	goto ag
H:
	hV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	j5 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	aT = j5
	ay = hV
	N = ax
	goto af
ac:
	if i&-129 != 67 {
		goto bj
	}
	ci = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = ci
	cj = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = cj
	hR = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = hR
	hS = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = hS
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = ci
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = cj
	Fn9060(m, a+5072, a+1104, a+1088)
	b = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	ax = aw
	goto H
h:
	*(*float64)(unsafe.Add(b, uint32(a)+2288)) = base.F64_convert_i32_u(bc)
	ch = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = ch
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = hQ
	Fn9424(m, a+5072, a+1184, 0)
	b = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	ax = A
	goto H
a6:
	if u&4398046511104 == 0 {
		goto bk
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = 4
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
	hP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	j4 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	dI = j4
	av = hP
bl:
	if base.I32_wrap_i64(av) != 0 {
		aT = dI
		ay = av
		N = A
		goto af
	}
	goto h
bk:
	dI = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	av = int64(uint64(u)>>43) & 255
	goto bl
bj:
	ck = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = ck
	cl = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = cl
	hT = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = hT
	hU = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = hU
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = ck
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = cl
	Fn9878(m, a+5072, a+1136, a+1120)
	b = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	ax = aw
	goto H
a7:
	if i&-129 != 67 {
		goto bm
	}
	cm = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = cm
	cn = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = cn
	hW = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = hW
	hX = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = hX
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = cm
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = cn
	Fn9060(m, a+5072, a+1040, a+1024)
	b = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
bn:
	h0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	j6 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	ag = 0
	T = j6
	O = h0
	aA = N
	goto ag
a8:
	if v&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto C
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto C
bm:
	co = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = co
	cp = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = cp
	hY = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = hY
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = hZ
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = co
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = cp
	Fn9878(m, a+5072, a+1072, a+1056)
	b = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	goto bn
ah:
	id = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = id
	ie = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = ie
	ig = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = ig
	ih = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = ih
	e2 = Fn10149(m, a+976, a+960)
	b = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	if uint32(e2) < 2 {
		g = h
		goto g
	}
	goto bc
bd:
	cv = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = cw
	cx = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = cx
	cy = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = cy
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = cw
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = cv
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = cx
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = cy
	Fn9303(m, a+5072, a+944, a+928, -378767545)
	b = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = cA
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = cA
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = cz
	in = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = in
	io = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = io
	ip = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = ip
	iq = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = iq
	Fn9870(m, a+5072, a+912, a+896, a+880)
	b = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	g = h
	goto g
t:
	cS = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = cS
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = cS
	goto u
Y:
	iJ = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = iJ
	iK = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = iK
	Fn9207(m, a+5072, a+752)
	b = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	iL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = iL
	kg = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(b, uint32(a)+2800)) = kg
	iM = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = iM
	iN = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = iN
	Fn9207(m, a+5072, a+736)
	b = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	iO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	kh = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	aj = base.B2i32(cI == 0) | base.B2i32(bf != 0)
	U = kh
	Q = iO
	aJ = aD
	goto aa
I:
	iD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	ke = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	aU = ke
	aH = iD
	P = aG
	goto Z
W:
	if k&-129 != 67 {
		goto bo
	}
	cK = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = cK
	cL = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = cL
	iz = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = iz
	iA = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = iA
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = cK
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = cL
	Fn9060(m, a+5072, a+688, a+672)
	b = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	aG = aF
	goto I
f:
	*(*float64)(unsafe.Add(b, uint32(a)+2448)) = base.F64_convert_i32_u(bg)
	cJ = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = cJ
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = cJ
	iy = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = iy
	Fn9424(m, a+5072, a+768, 0)
	b = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	aG = B
	goto I
aQ:
	if w&4398046511104 == 0 {
		goto bp
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = 4
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
	ix = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	kd = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	dK = kd
	aE = ix
bq:
	if base.I32_wrap_i64(aE) != 0 {
		aU = dK
		aH = aE
		P = B
		goto Z
	}
	goto f
bp:
	dK = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	aE = int64(uint64(w)>>43) & 255
	goto bq
bo:
	cM = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = cM
	cN = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = cN
	iB = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = iB
	iC = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = iC
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = cM
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = cN
	Fn9878(m, a+5072, a+720, a+704)
	b = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	aG = aF
	goto I
aR:
	if k&-129 != 67 {
		goto br
	}
	cO = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = cO
	cP = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = cP
	iE = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = iE
	iF = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = iF
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = cO
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = cP
	Fn9060(m, a+5072, a+624, a+608)
	b = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
bs:
	iI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	kf = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	aj = 0
	U = kf
	Q = iI
	aJ = P
	goto aa
aS:
	if x&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		goto u
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto u
br:
	cQ = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = cQ
	cR = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = cR
	iG = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = iG
	iH = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = iH
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = cQ
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = cR
	Fn9878(m, a+5072, a+656, a+640)
	b = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	goto bs
ab:
	iV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = iV
	iW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = iW
	iX = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = iX
	iY = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = iY
	fp = Fn10149(m, a+560, a+544)
	b = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	if uint32(fp) < 2 {
		f = j
		goto e
	}
	goto aW
aX:
	cX = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = cY
	cZ = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = cZ
	c0 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = c0
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = cY
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = cX
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = cZ
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = c0
	Fn9303(m, a+5072, a+528, a+512, -378767545)
	b = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = c2
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = c2
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = c1
	i4 = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = i4
	i5 = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = i5
	i6 = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = i6
	i7 = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = i7
	Fn9870(m, a+5072, a+496, a+480, a+464)
	b = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	f = j
	goto e
n:
	dk = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = dk
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = dk
	goto o
S:
	jo = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = jo
	jp = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = jp
	Fn9207(m, a+5072, a+336)
	b = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	jq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = jq
	kp = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(b, uint32(a)+2848)) = kp
	jr = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = jr
	js = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = js
	Fn9207(m, a+5072, a+320)
	b = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	jt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	kq = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	am = base.B2i32(da == 0) | base.B2i32(bj != 0)
	V = kq
	S = jt
	aS = aM
	goto U
J:
	ji = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	kn = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	aV = kn
	aQ = ji
	R = aP
	goto T
Q:
	if n&-129 != 67 {
		goto bt
	}
	dc = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = dc
	dd = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = dd
	je = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = je
	jf = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = jf
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = dc
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = dd
	Fn9060(m, a+5072, a+272, a+256)
	b = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	aP = aO
	goto J
d:
	*(*float64)(unsafe.Add(b, uint32(a)+2608)) = base.F64_convert_i32_u(bk)
	db = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = db
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = db
	jd = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = jd
	Fn9424(m, a+5072, a+352, 0)
	b = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	aP = C
	goto J
aC:
	if y&4398046511104 == 0 {
		goto bu
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = 4
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
	jc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	km = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	dM = km
	aN = jc
bv:
	if base.I32_wrap_i64(aN) != 0 {
		aV = dM
		aQ = aN
		R = C
		goto T
	}
	goto d
bu:
	dM = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	aN = int64(uint64(y)>>43) & 255
	goto bv
bt:
	de = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = de
	df = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = df
	jg = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = jg
	jh = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = jh
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = de
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = df
	Fn9878(m, a+5072, a+304, a+288)
	b = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	aP = aO
	goto J
aD:
	if n&-129 != 67 {
		goto bw
	}
	dg = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = dg
	dh = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = dh
	jj = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = jj
	jk = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = jk
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = dg
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = dh
	Fn9060(m, a+5072, a+208, a+192)
	b = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
bx:
	jn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	ko = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	am = 0
	V = ko
	S = jn
	aS = R
	goto U
aE:
	if z&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35]))) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[36]))) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto o
bw:
	di = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = di
	dj = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = dj
	jl = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = jl
	jm = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = jm
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = di
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = dj
	Fn9878(m, a+5072, a+240, a+224)
	b = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	goto bx
V:
	jA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = jA
	jB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = jB
	jC = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = jC
	jD = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = jD
	fM = Fn10149(m, a+144, a+128)
	b = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	if uint32(fM) < 2 {
		e = l
		goto c
	}
	goto aI
aJ:
	K = Fn10049(m, W, 72)
	b = m.M
	L = c + K
	*(*int64)(unsafe.Add(b, uint32(L)+8)) = 2
	bm = 16
	*(*int32)(unsafe.Add(b, uint32(L)+4)) = K + bm
	bn = 0
	*(*int32)(unsafe.Add(b, uint32(L))) = bn
	jK = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = jK
	jL = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = jL
	Fn10109(m, K, bn, a+32)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(L))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2496)) = base.F64_convert_i32_u(K)
	dr = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = dr
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = dr
	jM = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = jM
	jN = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = jN
	jO = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a))) = jO
	Fn9301(m, a+5072, a+bm, a)
	b = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	e = l
	goto c
}
func Fn10170(m *base.Module, l0 int32) {
	a := m.M
	var f, g, h, b, i, c, j, d, e, k, l int32
	var n, o, p, q, r, s int64
	f = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, _consts[37])) = g
	n = *(*int64)(unsafe.Add(a, _consts[38]))
	o = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	*(*int64)(unsafe.Add(a, _consts[38])) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = n
	p = *(*int64)(unsafe.Add(a, _consts[39]))
	q = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	*(*int64)(unsafe.Add(a, _consts[39])) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = p
	h = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	*(*int32)(unsafe.Add(a, _consts[40])) = h
	b = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if b == f {
		goto a
	}
	i = 0
	c = *(*int32)(unsafe.Add(a, _consts[41]))
	if c == i {
		goto a
	}
	if uint32(b) < uint32(c) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[43]))
	d = int32(uint32(b) >> 5)
	e = j + d&134217472 + d&224
	r = *(*int64)(unsafe.Add(a, uint32(e)))
	s = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if r&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&(s^-1) == 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[42]))
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(k+int32(uint32(b)>>9)))) = uint8(l)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = 3
	return
}

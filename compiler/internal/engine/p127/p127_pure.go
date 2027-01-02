package p127

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p126"
	"unsafe"
)

func Fn1153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var dt, b, du, dv, dw, aw, dx, dy, ax, dz, e, ay, r, dA, s, Q int32
	var dB, az, aA, aB, dC, dD, aC, t, dE, u, R, dF, aD, aE, aF, dG int32
	var dH, c, f, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, aG, aH, v, dR int32
	var w, S, dS, aI, aJ, aK, dT, dU, dV, dW, aL, x, dX, y, T, dY int32
	var aM, aN, aO, dZ, d0, d1, d2, d3, aP, z, d4, A, U, d5, aQ, aR int32
	var aS, d6, d7, d8, d9, aT, B, ea, C, V, eb, aU, aV, aW, ec, ed int32
	var ee, ef, eg, eh, ei, ej, ek, el, aX, D, em, E, W, en, aY, aZ int32
	var a0, eo, ep, a1, F, eq, G, X, er, a2, a3, a4, es, et, a5, H int32
	var eu, I, Y, ev, a6, a7, a8, ew, ex, a9, J, ey, K, Z, ez, ba int32
	var bb, bc, eA, eB, eC, eD, eE, eF, eG, eH, bd, be, bf, eI, bg, bh int32
	var bi, bj, j, eJ, L, aa, eK, bk, bl, bm, bn, eL, bo, N, eM, O int32
	var ab, eN, bp, bq, br, eO, eP, eQ, eR, eS int32
	var d, eT, eU, bs, eV, eW, eX, eY, eZ, e0, e1, e2, ac, ad, bt, bu int64
	var bv, bw, e3, e4, e5, e6, e7, e8, bx, by, e9, fa, bz, fb, fc, bA int64
	var fd, fe, bB, bC, bD, bE, ff, fg, fh, fi, fj, fk, bF, bG, bH, bI int64
	var fl, fm, fn, fo, fp, fq, bJ, bK, fr, fs, ft, fu, fv, fw, fx, fy int64
	var bL, fz, fA, bM, fB, fC, bN, fD, fE, bO, bP, fF, fG, fH, fI, ae int64
	var fJ, fK, fL, bQ, bR, bS, fM, fN, fO, fP, bT, bU, fQ, fR, fS, fT int64
	var fU, fV, fW, fX, fY, bV, bW, bX, af, fZ, f0, f1, k, bY, bZ, b0 int64
	var b1, b2, f2, ag, b3, b4, b5, b6, f3, ah, b7, b8, b9, f4, ai, f5 int64
	var f6, f7, f8, f9, ga, gb, gc, ca, cb, cc, cd, ce, gd, aj, cf, cg int64
	var ch, ci, ge, ak, cj, ck, cl, cm, gf, al, gg, gh, gi, gj, gk, gl int64
	var gm, gn, gp, gq, gr, gs, gt, gu, cn, co, am, gv, gw, gx, gy, cp int64
	var gz, gA, P, cq, cr, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL int64
	var gM, gN, gO, gP, gQ, cs, ct, gR, gS, cu, cv, cw, cx, cy, cz, cA int64
	var cB, gT, gU, gV, gW, cC, gX, gY, cD, gZ, g0, cE, cF, an, ao, cG int64
	var cH, g1, g2, g3, g4, g5, g6, g7, g8, cI, cJ, cK, cL, cM, g9, ha int64
	var hb, hc, hd, he, hf, hg, hh, cN, cO, cP, cQ, hi, hj, hk, hl, hm int64
	var hn, ho, hp, hq, hr, hs, ht, cR, cS, hu, hv, hw, hx, hy, hz, cT int64
	var cU, hA, hB, hC, hD, hE, hF, hG, hH, ap, aq, cV, cW, hI, hJ, hK int64
	var hL, hM, hN, cX, cY, hO, hP, cZ, c0, hQ, hR, c1, hS, hT, hU, c2 int64
	var c3, hV, hW, hX, hY, hZ, h0, h1, h2, h3, c4, h4, h5, h6, h7, h8 int64
	var h9, ia, ib, ic, id, c5, c6, ie, ig, c7, c8, ih, ii, ij, ik, il int64
	var im, c9 int64
	var da, db, in, io, ip, iq, ar, ir, dc, dd, de, df, is, dg, dh, l float64
	var it, di, dj, iu, iv, iw, as, dk, dl, ix, g, n, o, p, q, iy float64
	var iz, at, dm, iA, iB, iC, dn, do, iD, iE, iF, iG, iH, iI, iJ, iK float64
	var iL, iM, h, dp, au, dq, i, dr, av, ds, iN, iO, iP, iQ float64
	dt = m.G0
	b = dt - 4400
	m.G0 = b
	if 33030144 <= uint32(b+2336) {
		goto k
	}
	du = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(du-(b+2336)) < 131073 {
		goto k
	}
	Fn8678(m, b+2336)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
k:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = d
	eT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = eU
	Fn10157(m, b+2320, b+1664, 135208, 3833880)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	if 1 < uint64(bs+-1) {
		goto T
	}
	aw = *(*int32)(unsafe.Add(a, _consts[0]))
	da = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	db = float64(0)
	if base.F64_gt(da, db)|base.F64_lt(da, db) == 1 {
		e = aw
		goto l
	}
	c = aw
b:
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 37
	ar = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = ar
	f = c + l1
	bz = int64(*(*uint8)(unsafe.Add(a, uint32(f)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bz
	ir = *(*float64)(unsafe.Add(a, uint32(f)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = ir
	if bz != 6 {
		goto U
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fc
	Fn8778(m, b+1984, b+1424)
	a = m.M
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	if 1 < uint64(bA+-1) {
		goto V
	}
	dc = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	dd = float64(0)
	if base.F64_gt(dc, dd)|base.F64_lt(dc, dd) == 1 {
		goto m
	}
n:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bJ
	fr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fu
	Fn9870(m, b+4384, b+1312, b+1296, b+1280)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	fv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = fw
W:
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = fy
X:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	if 1 < uint64(bL+-1) {
		goto Y
	}
	de = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	df = float64(0)
	if base.F64_gt(de, df)|base.F64_lt(de, df) == 1 {
		goto o
	}
p:
	gL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = gM
	aT = 0
	iA = *(*float64)(unsafe.Add(a, uint32(l3)))
	gN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gN == 7 {
		goto Z
	}
	B = aT
aa:
	if B == 0 {
		C = aT
		goto ab
	}
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = ea
ab:
	if C == 0 {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[4])))
	if int32(uint32(V)>>16) != C {
		goto q
	}
	eb = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	aU = c + eb
	aV = V & 65535
	aW = aV << 3
	gO = int64(*(*uint8)(unsafe.Add(a, uint32(aU+aV+aW&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gO
	iB = *(*float64)(unsafe.Add(a, uint32(aU+aW+V&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iB
ac:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = cs
	gR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gS
	Fn10157(m, b+4384, b+832, 135176, 3839928)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = cv
	cw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = cw
	cx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cu
	Fn9878(m, b+4384, b+816, b+800)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = cz
	cA = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = cA
	cB = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = cB
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	gW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gW
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gV
	Fn9876(m, b+4384, b+784, b+768, b+752, b+736)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
r:
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = ar
	cC = int64(*(*uint8)(unsafe.Add(a, uint32(f)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = cC
	iC = *(*float64)(unsafe.Add(a, uint32(f)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = iC
	if cC != 6 {
		goto ad
	}
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = gY
	Fn8778(m, b+1776, b+624)
	a = m.M
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	if 1 < uint64(cD+-1) {
		goto ae
	}
	dn = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	do = float64(0)
	if base.F64_gt(dn, do)|base.F64_lt(dn, do) == 1 {
		goto s
	}
t:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cO
	cP = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = cP
	cQ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = cQ
	hi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	hl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hl
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = hk
	Fn9876(m, b+4384, b+496, b+480, b+464, b+448)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	hm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = hn
af:
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = hp
ag:
	aX = 0
	iE = *(*float64)(unsafe.Add(a, uint32(l3)))
	hq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if hq == 7 {
		goto ah
	}
	D = aX
ai:
	if D == 0 {
		E = aX
		goto aj
	}
	em = int32(*(*uint16)(unsafe.Add(a, uint32(c+D)+6)))
	E = em
aj:
	if E == 0 {
		goto u
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[5])))
	if int32(uint32(W)>>16) != E {
		goto u
	}
	en = *(*int32)(unsafe.Add(a, uint32(c+D)+12))
	aY = c + en
	aZ = W & 65535
	a0 = aZ << 3
	hr = int64(*(*uint8)(unsafe.Add(a, uint32(aY+aZ+a0&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hr
	iF = *(*float64)(unsafe.Add(a, uint32(aY+a0+W&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iF
ak:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cR
	hu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = hv
	Fn9881(m, b+4384, b+416, b+400)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	a1 = 0
	iG = *(*float64)(unsafe.Add(a, uint32(l3)))
	hw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if hw == 7 {
		goto al
	}
	F = a1
am:
	if F == 0 {
		G = a1
		goto an
	}
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(c+F)+6)))
	G = eq
an:
	if G == 0 {
		goto v
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+G<<2&28)+uint32(_consts[6])))
	if int32(uint32(X)>>16) != G {
		goto v
	}
	er = *(*int32)(unsafe.Add(a, uint32(c+F)+12))
	a2 = c + er
	a3 = X & 65535
	a4 = a3 << 3
	hx = int64(*(*uint8)(unsafe.Add(a, uint32(a2+a3+a4&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hx
	iH = *(*float64)(unsafe.Add(a, uint32(a2+a4+X&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iH
ao:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cT
	hA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = hB
	Fn9881(m, b+4384, b+368, b+352)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	hC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = hD
	a5 = 0
	iI = *(*float64)(unsafe.Add(a, uint32(l3)))
	hE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if hE == 7 {
		goto ap
	}
	H = a5
aq:
	if H == 0 {
		I = a5
		goto ar
	}
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(c+H)+6)))
	I = eu
ar:
	if I == 0 {
		goto w
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+I<<2&28)+uint32(_consts[7])))
	if int32(uint32(Y)>>16) != I {
		goto w
	}
	ev = *(*int32)(unsafe.Add(a, uint32(c+H)+12))
	a6 = c + ev
	a7 = Y & 65535
	a8 = a7 << 3
	hF = int64(*(*uint8)(unsafe.Add(a, uint32(a6+a7+a8&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hF
	iJ = *(*float64)(unsafe.Add(a, uint32(a6+a8+Y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iJ
as:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = ap
	cV = 4687716697732284416
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = cV
	cW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aq
	hI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hJ
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cV
	Fn9870(m, b+4384, b+320, b+304, b+288)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	a9 = 0
	iK = *(*float64)(unsafe.Add(a, uint32(l3)))
	hK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if hK == 7 {
		goto at
	}
	J = a9
au:
	if J == 0 {
		K = a9
		goto av
	}
	ey = int32(*(*uint16)(unsafe.Add(a, uint32(c+J)+6)))
	K = ey
av:
	if K == 0 {
		goto x
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+K<<2&28)+uint32(_consts[8])))
	if int32(uint32(Z)>>16) != K {
		goto x
	}
	ez = *(*int32)(unsafe.Add(a, uint32(c+J)+12))
	ba = c + ez
	bb = Z & 65535
	bc = bb << 3
	hL = int64(*(*uint8)(unsafe.Add(a, uint32(ba+bb+bc&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hL
	iL = *(*float64)(unsafe.Add(a, uint32(ba+bc+Z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iL
aw:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cX
	hO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hP
	Fn9881(m, b+4384, b+256, b+240)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	eC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if eC == 0 {
		goto ax
	}
	cZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cZ
	c0 = 4691375460112662528
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = c0
	hQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hR
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cZ
	Fn9303(m, b+2112, b+224, b+208, 1230706525)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	c1 = int64(*(*uint8)(unsafe.Add(a, uint32(f)+128)))
	iM = *(*float64)(unsafe.Add(a, uint32(f)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = iM
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c1
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hS
	Fn10157(m, b+2080, b+192, 442360, 6219456)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hU
	Fn10157(m, b+2064, b+176, 442376, 6219528)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	if base.I32_wrap_i64(c2) == 4 {
		goto ay
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	if c3&4294967295 != 4 {
		goto az
	}
ay:
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hY
	Fn9070(m, b+2048, 7, b+128, b+112)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
aA:
	bj = 0
	iN = *(*float64)(unsafe.Add(a, uint32(l3)))
	h3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if h3 == 7 {
		goto aB
	}
	j = bj
aC:
	if j == 0 {
		L = bj
		goto aD
	}
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	L = eJ
aD:
	if L == 0 {
		goto y
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+L<<2&28)+uint32(_consts[9])))
	if int32(uint32(aa)>>16) != L {
		goto y
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	eK = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	bk = c + eK
	bl = aa & 65535
	bm = 3
	bn = bl << (uint(bm) % 32)
	iO = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	*(*float64)(unsafe.Add(a, uint32(bk+bn+aa&65528)+8)) = iO
	*(*uint8)(unsafe.Add(a, uint32(bk+bl+bn&524224))) = uint8(c4)
	if uint32(base.I32_wrap_i64(c4)) < uint32(bm) {
		goto z
	}
	Fn10056(m, j)
	a = m.M
z:
	h8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = h9
	bo = 0
	iP = *(*float64)(unsafe.Add(a, uint32(l3)))
	ia = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ia == 7 {
		goto aE
	}
	N = bo
aF:
	if N == 0 {
		O = bo
		goto aG
	}
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(c+N)+6)))
	O = eM
aG:
	if O == 0 {
		goto A
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+O<<2&28)+uint32(_consts[10])))
	if int32(uint32(ab)>>16) != O {
		goto A
	}
	eN = *(*int32)(unsafe.Add(a, uint32(c+N)+12))
	bp = c + eN
	bq = ab & 65535
	br = bq << 3
	ib = int64(*(*uint8)(unsafe.Add(a, uint32(bp+bq+br&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ib
	iQ = *(*float64)(unsafe.Add(a, uint32(bp+br+ab&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iQ
aH:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = c5
	ie = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ig
	Fn10157(m, b+4384, b+48, 127048, 3840936)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = c8
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ik = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ik
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ij
	Fn9870(m, b+4384, b+32, b+16, b)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	eR = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if eR == 0 {
		goto aI
	}
	il = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = il
	im = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = im
aJ:
	m.G0 = b + 4400
	return
a:
	return
l:
	eX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = eY
	ay = 0
	in = *(*float64)(unsafe.Add(a, uint32(l3)))
	eZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if eZ == 7 {
		goto aK
	}
	r = ay
aL:
	if r == 0 {
		s = ay
		goto aM
	}
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(e+r)+6)))
	s = dA
aM:
	if s == 0 {
		goto B
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e+s<<2&28)+uint32(_consts[11])))
	if int32(uint32(Q)>>16) != s {
		goto B
	}
	dB = *(*int32)(unsafe.Add(a, uint32(e+r)+12))
	az = e + dB
	aA = Q & 65535
	aB = aA << 3
	e0 = int64(*(*uint8)(unsafe.Add(a, uint32(az+aA+aB&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e0
	io = *(*float64)(unsafe.Add(a, uint32(az+aB+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = io
aN:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = ac
	bt = 4683885724343205888
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bt
	bu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bu
	bv = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = bv
	bw = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ad
	e3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bv
	Fn9876(m, b+4384, b+1616, b+1600, b+1584, b+1568)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	aC = 0
	ip = *(*float64)(unsafe.Add(a, uint32(l3)))
	e5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if e5 == 7 {
		goto aO
	}
	t = aC
aP:
	if t == 0 {
		u = aC
		goto aQ
	}
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(e+t)+6)))
	u = dE
aQ:
	if u == 0 {
		goto C
	}
	R = *(*int32)(unsafe.Add(a, uint32(e+u<<2&28)+uint32(_consts[12])))
	if int32(uint32(R)>>16) != u {
		goto C
	}
	dF = *(*int32)(unsafe.Add(a, uint32(e+t)+12))
	aD = e + dF
	aE = R & 65535
	aF = aE << 3
	e6 = int64(*(*uint8)(unsafe.Add(a, uint32(aD+aE+aF&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = e6
	iq = *(*float64)(unsafe.Add(a, uint32(aD+aF+R&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iq
aR:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bx
	e9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = fa
	Fn9881(m, b+4384, b+1536, b+1520)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	c = e
	goto b
T:
	if bs == 0 {
		dx = *(*int32)(unsafe.Add(a, _consts[0]))
		c = dx
		goto b
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = eW
	dy = 0
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	dz = Fn10003(m, b+1648)
	a = m.M
	if dz == dy {
		c = ax
		goto b
	}
	e = ax
	goto l
aK:
	r = base.I32_trunc_sat_f64_u(in)
	goto aL
B:
	e1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = e2
	Fn9162(m, b+4384, b+1632, 444072, 3833952)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto aN
aO:
	t = base.I32_trunc_sat_f64_u(ip)
	goto aP
C:
	e7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = e8
	Fn9162(m, b+4384, b+1552, 444040, 3834024)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto aR
U:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bF
	Fn10157(m, b+2208, b+1504, 96720, 6218808)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bH
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fq
	Fn9876(m, b+2288, b+1488, b+1472, b+1456, b+1440)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto X
m:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bB
	Fn10157(m, b+2240, b+1392, 96720, 3835824)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bD
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fk
	Fn9876(m, b+2272, b+1376, b+1360, b+1344, b+1328)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto W
V:
	if bA == 0 {
		goto n
	}
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fe
	dI = Fn10003(m, b+1408)
	a = m.M
	if dI == 0 {
		goto n
	}
	goto m
o:
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = ar
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(f)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bM
	is = *(*float64)(unsafe.Add(a, uint32(f)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = is
	if bM != 6 {
		goto aS
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fC
	Fn8778(m, b+1968, b+1136)
	a = m.M
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	if 1 < uint64(bN+-1) {
		goto aT
	}
	dg = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	dh = float64(0)
	if base.F64_gt(dg, dh)|base.F64_lt(dg, dh) == 1 {
		goto D
	}
E:
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = gq
	aP = 0
	iy = *(*float64)(unsafe.Add(a, uint32(l3)))
	gr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gr == 7 {
		goto aU
	}
	z = aP
aV:
	if z == 0 {
		A = aP
		goto aW
	}
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = d4
aW:
	if A == 0 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[13])))
	if int32(uint32(U)>>16) != A {
		goto F
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	aQ = c + d5
	aR = U & 65535
	aS = aR << 3
	gs = int64(*(*uint8)(unsafe.Add(a, uint32(aQ+aR+aS&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = gs
	iz = *(*float64)(unsafe.Add(a, uint32(aQ+aS+U&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iz
aX:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cn
	Fn10157(m, b+4384, b+976, 440760, 3839784)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	am = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = am
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = at
	if 1 < uint64(am+-1) {
		goto aY
	}
	dm = float64(0)
	if base.F64_gt(at, dm)|base.F64_lt(at, dm) == 1 {
		goto G
	}
H:
	cp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = cp
aZ:
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gA
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = P
	cq = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = cq
	cr = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cr
	gB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	gE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gE
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gD
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = P
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gG
	Fn9924(m, b+4384, b+944, b+928, b+912, b+896, b+880, b+864)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = gI
a0:
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = gK
	goto r
Y:
	if bL == 0 {
		goto p
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fA
	dO = Fn10003(m, b+1264)
	a = m.M
	if dO == 0 {
		goto p
	}
	goto o
I:
	cb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cb
	cc = ae + -1
	if 3 < uint64(cc) {
		goto c
	}
	switch base.I32_wrap_i64(cc) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto a1
	}
	cd = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(cd) {
		goto a2
	}
	ce = cd
a3:
	aj = ce
J:
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aj
	p = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	cg = cf + -1
	if 3 < uint64(cg) {
		goto d
	}
	switch base.I32_wrap_i64(cg) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto a4
	}
	ch = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(ch) {
		goto a5
	}
	ci = ch
a6:
	ak = ci
K:
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = -2234207627640831
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ak
	q = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	cj = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	ck = cj + -1
	if 3 < uint64(ck) {
		goto e
	}
	switch base.I32_wrap_i64(ck) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto a7
	}
	cl = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(cl) {
		goto a8
	}
	cm = cl
a9:
	al = cm
L:
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = al
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gl
	Fn9895(m, b+2224, b+1040, b+1024, b+1008, 5, b+1912)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	goto a0
f:
	ca = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = ca
	goto I
aS:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bT
	Fn10157(m, b+4384, b+1248, 96720, 6219168)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = fQ
	iu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = iu
	fR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = fU
	aL = 0
	iv = *(*float64)(unsafe.Add(a, uint32(l3)))
	fV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fV == 7 {
		goto ba
	}
	x = aL
bb:
	if x == 0 {
		y = aL
		goto bc
	}
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = dX
bc:
	if y == 0 {
		goto M
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[14])))
	if int32(uint32(T)>>16) != y {
		goto M
	}
	dY = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	aM = c + dY
	aN = T & 65535
	aO = aN << 3
	fW = int64(*(*uint8)(unsafe.Add(a, uint32(aM+aN+aO&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fW
	iw = *(*float64)(unsafe.Add(a, uint32(aM+aO+T&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = iw
bd:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bV
	Fn10157(m, b+2032, b+1216, 440760, 6219312)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	if 1 < uint64(bX+-1) {
		goto be
	}
	as = float64(0)
	dk = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	if base.F64_gt(dk, as)|base.F64_lt(dk, as) == 1 {
		goto N
	}
	k = 0
	g = as
g:
	bY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = bY
	n = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	b0 = bZ + -1
	if 3 < uint64(b0) {
		goto h
	}
	switch base.I32_wrap_i64(b0) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto bf
	}
	b1 = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(b1) {
		goto bg
	}
	b2 = b1
bh:
	ag = b2
O:
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ag
	o = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	b4 = b3 + -1
	if 3 < uint64(b4) {
		goto i
	}
	switch base.I32_wrap_i64(b4) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto bi
	}
	b5 = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(b5) {
		goto bj
	}
	b6 = b5
bk:
	ah = b6
P:
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = -2234207627640831
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ah
	b7 = k + -1
	if 3 < uint64(b7) {
		goto j
	}
	switch base.I32_wrap_i64(b7) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto bl
	}
	b8 = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(b8) {
		goto bm
	}
	b9 = b8
bn:
	ai = b9
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ai
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ga
	Fn9895(m, b+4384, b+1184, b+1168, b+1152, 5, b+1824)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	gb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = gc
	goto r
D:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bO
	Fn10157(m, b+2192, b+1104, 96720, 3839496)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = fI
	aG = 0
	l = *(*float64)(unsafe.Add(a, uint32(l3)))
	aH = base.I32_trunc_sat_f64_u(l)
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ae == 7 {
		goto bo
	}
	v = aG
bp:
	if v == 0 {
		w = aG
		goto bq
	}
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = dR
bq:
	if w == 0 {
		goto R
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[15])))
	if int32(uint32(S)>>16) != w {
		goto R
	}
	dS = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aI = c + dS
	aJ = S & 65535
	aK = aJ << 3
	fJ = int64(*(*uint8)(unsafe.Add(a, uint32(aI+aJ+aK&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fJ
	it = *(*float64)(unsafe.Add(a, uint32(aI+aK+S&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = it
br:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bQ
	Fn10157(m, b+2128, b+1072, 440760, 3839640)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	if 1 < uint64(bS+-1) {
		goto bs
	}
	di = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	dj = float64(0)
	if base.F64_gt(di, dj)|base.F64_lt(di, dj) == 1 {
		goto S
	}
	goto f
aT:
	if bN == 0 {
		goto E
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fE
	dP = Fn10003(m, b+1120)
	a = m.M
	if dP == 0 {
		goto E
	}
	goto D
bo:
	v = aH
	goto bp
R:
	fK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = fL
	Fn9162(m, b+4384, b+1088, 441472, 3839568)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto br
S:
	fO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = fP
	goto I
bs:
	if bS == 0 {
		goto f
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fN
	dV = Fn10003(m, b+1056)
	a = m.M
	if dV == 0 {
		goto f
	}
	goto S
ba:
	x = base.I32_trunc_sat_f64_u(iv)
	goto bb
M:
	fX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fY
	Fn9162(m, b+4384, b+1232, 441472, 6219240)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	goto bd
N:
	f1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ix = *(*float64)(unsafe.Add(a, uint32(l5)))
	k = f1
	g = ix
	goto g
be:
	dl = float64(0)
	af = 0
	if bX == af {
		k = af
		g = dl
		goto g
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = f0
	d1 = Fn10003(m, b+1200)
	a = m.M
	if d1 == 0 {
		k = af
		g = dl
		goto g
	}
	goto N
h:
	ag = bZ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto O
bf:
	if base.F64_ge(n, float64(0)) == 0 {
		goto bt
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto h
	}
bt:
	f2 = Fn9997(m, n)
	a = m.M
	ag = f2
	goto O
bg:
	b2 = 9221120237041090560
	goto bh
i:
	ah = b3<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto P
bi:
	if base.F64_ge(o, float64(0)) == 0 {
		goto bu
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto i
	}
bu:
	f3 = Fn9997(m, o)
	a = m.M
	ah = f3
	goto P
bj:
	b6 = 9221120237041090560
	goto bk
j:
	ai = k<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto Q
bl:
	if base.F64_ge(g, float64(0)) == 0 {
		goto bv
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto j
	}
bv:
	f4 = Fn9997(m, g)
	a = m.M
	ai = f4
	goto Q
bm:
	b9 = 9221120237041090560
	goto bn
c:
	aj = ae<<43 | base.I64_extend_i32_u(aH) | -2251799813685248
	goto J
a1:
	if base.F64_ge(l, float64(0)) == 0 {
		goto bw
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto c
	}
bw:
	gd = Fn9997(m, l)
	a = m.M
	aj = gd
	goto J
a2:
	ce = 9221120237041090560
	goto a3
d:
	ak = cf<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto K
a4:
	if base.F64_ge(p, float64(0)) == 0 {
		goto bx
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto d
	}
bx:
	ge = Fn9997(m, p)
	a = m.M
	ak = ge
	goto K
a5:
	ci = 9221120237041090560
	goto a6
e:
	al = cj<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto L
a7:
	if base.F64_ge(q, float64(0)) == 0 {
		goto by
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto e
	}
by:
	gf = Fn9997(m, q)
	a = m.M
	al = gf
	goto L
a8:
	cm = 9221120237041090560
	goto a9
aU:
	z = base.I32_trunc_sat_f64_u(iy)
	goto aV
F:
	gt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gu
	Fn9162(m, b+4384, b+992, 441472, 3839712)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto aX
G:
	gx = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = gy
	goto aZ
aY:
	if am == 0 {
		goto H
	}
	gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gw
	d8 = Fn10003(m, b+960)
	a = m.M
	if d8 == 0 {
		goto H
	}
	goto G
Z:
	B = base.I32_trunc_sat_f64_u(iA)
	goto aa
q:
	gP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gQ
	Fn9162(m, b+4384, b+848, 443768, 3839856)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	goto ac
ad:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cI
	Fn10157(m, b+4384, b+720, 96720, 6219384)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	iD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = iD
	cK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = cK
	cL = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = cL
	cM = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = cM
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ha
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cK
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = hf
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cL
	Fn9933(m, b+4384, b+704, b+688, b+672, b+656, b+640)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	hg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = hh
	goto ag
s:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cE
	Fn10157(m, b+4384, b+592, 96720, 3840432)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = an
	cG = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = cG
	cH = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = cH
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = g2
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = an
	g3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = g6
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cH
	Fn9933(m, b+4384, b+576, b+560, b+544, b+528, b+512)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = g8
	goto af
ae:
	if cD == 0 {
		goto t
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = g0
	eg = Fn10003(m, b+608)
	a = m.M
	if eg == 0 {
		goto t
	}
	goto s
ah:
	D = base.I32_trunc_sat_f64_u(iE)
	goto ai
u:
	hs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ht
	Fn9162(m, b+4384, b+432, 444040, 3840504)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	goto ak
al:
	F = base.I32_trunc_sat_f64_u(iG)
	goto am
v:
	hy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = hz
	Fn9162(m, b+4384, b+384, 445000, 3840576)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	goto ao
ap:
	H = base.I32_trunc_sat_f64_u(iI)
	goto aq
w:
	hG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hH
	Fn9162(m, b+4384, b+336, 241168, 3840648)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	goto as
at:
	J = base.I32_trunc_sat_f64_u(iK)
	goto au
x:
	hM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hN
	Fn9162(m, b+4384, b+272, 444040, 3840720)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	goto aw
ax:
	Fn10017(m, 42, 96824)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
az:
	if c2 == 1 {
		bd = b + 2112
		goto bz
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h0
	Fn9067(m, b+4384, b+160)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	bd = b + 4384
bz:
	h = *(*float64)(unsafe.Add(a, uint32(bd)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto bA
	}
	bf = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
bB:
	if c3 == 1 {
		bg = b + 2064
		goto bC
	}
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h2
	Fn9067(m, b+1680, b+144)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	bg = b + 1680
bC:
	i = *(*float64)(unsafe.Add(a, uint32(bg)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto bD
	}
	bi = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
bE:
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = base.F64_convert_i32_s(bi | bf)
	goto aA
bA:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		be = 0
		goto bF
	}
	dp = float64(4.294967296e+09)
	au = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), dp)), h)
	if base.F64_lt(au, float64(0)) != 0 {
		goto bG
	}
	dq = au
bH:
	be = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dq))
bF:
	bf = be
	goto bB
bG:
	dq = base.F64_add(au, dp)
	goto bH
bD:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		bh = 0
		goto bI
	}
	dr = float64(4.294967296e+09)
	av = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), dr)), i)
	if base.F64_lt(av, float64(0)) != 0 {
		goto bJ
	}
	ds = av
bK:
	bh = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ds))
bI:
	bi = bh
	goto bE
bJ:
	ds = base.F64_add(av, dr)
	goto bK
aB:
	j = base.I32_trunc_sat_f64_u(iN)
	goto aC
y:
	h4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h7
	Fn9166(m, b+4384, b+96, 444232, b+80, 3840792, 1)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	goto z
aE:
	N = base.I32_trunc_sat_f64_u(iP)
	goto aF
A:
	ic = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = id
	Fn9162(m, b+4384, b+64, 443768, 3840864)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	goto aH
aI:
	c9 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c9
	*(*int64)(unsafe.Add(a, uint32(l0))) = c9
	goto aJ
}
func Fn1989(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cx, b, cy, cz, D, d, X, p, cA, cB, cC, cD, cE, cF, cG, cH int32
	var q, r, Y, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, s, t int32
	var Z, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var c8, c9, u, v, aa, da, db, dc, dd, de, E, w, df, ab, ac, F int32
	var dg, dh, ad, G, H, ae, af, ag, ah, e, ai, di, dj, aj, dk, I int32
	var dl, dm, dn, ak, al, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy int32
	var dz, dA, x, y, am, dB, dC, dD, dE, J, z, dF, dG, dH, dI, dJ int32
	var dK, n, o, h, dL, an, ao, K, dM, dN, dO, ap, dP, dQ, dR, dS int32
	var dT, aq, L, dU, dV, dW, ar, dX, dY, dZ, as, d0, d1, d2, d3, d4 int32
	var d5, d6, d7, d8, d9, A, B, at, au, ea int32
	var c, eb, av, aw, ax, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em int64
	var en, eo, ep, eq, er, es, et, ay, eu, ev, ew, ex, ey, ez, eA, az int64
	var aA, aB, aC, eB, eC, aD, aE, eD, eE, eF, eG, eH, eI, eJ, eK, eL int64
	var eM, eN, eO, aF, aG, aH, aI, eP, eQ, aJ, eR, eS, eT, eU, eV, eW int64
	var eX, aK, aL, aM, aN, eY, eZ, aO, aP, aQ, aR, e0, e1, aS, f, e2 int64
	var e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, aT, aU, aV, aW int64
	var ff, fg, aX, g, fh, fi, fj, fk, fl, fm, fn, aY, fo, fp, fq, fr int64
	var fs, aZ, a0, a1, a2, a3, a4, a5, a6, ft, fu, a7, fv, fw, fx, fy int64
	var fz, fA, fB, fC, fD, a8, a9, fE, ba, fF, fG, bb, bc, i, fH, fI int64
	var fJ, fK, j, bd, be, fL, fM, fN, fO, fP, fQ, fR, bf, bg, bh, bi int64
	var bj, bk, bl, bm, bn, bo, bp, bq, fS, fT, fU, fV, br, bs, fW, fX int64
	var fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, bt, bu, bv, bw, bx, by int64
	var bz, bA, f8, f9, ga, gb, bB, bC, gc, gd, ge, gf, gg, gh, bD, gi int64
	var gj, gk, gl, gm, bE, bF, bG, bH, bI, bJ, bK, bL, gn, gp, gq, gr int64
	var bM, gs, gt, gu, gv, gw, bN, bO, bP, bQ, bR, bS, bT, bU, gx, gy int64
	var gz, gA, bV, bW, gB, gC, gD, gE, bX, bY, gF, bZ, gG, gH, gI, b0 int64
	var N, O, b1, gJ, gK, b2, b3, P, b4, C, k, Q, b5, b6, gL, gM int64
	var gN, gO, b7, b8, gP, gQ, gR, gS, gT, gU, b9, ca, gV, gW, gX, gY int64
	var cb, cc, gZ, cd, g0, g1, g2, g3, g4, R, ce, cf, l, g5, S, cg int64
	var g6, g7, T, ch, ci, g8, g9, ha, hb, cj, ck, hc, hd, he, hf, hg int64
	var hh, cl, hi, hj, hk, hl, cm, cn, hm, hn, ho, hp, hq, hr, hs, ht int64
	var hu, hv, hw, hx, hy, hz, hA, hB, co, cp, hC, hD, U, hE, hF, hG int64
	var hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW int64
	var hX, cq, cr, hY, hZ, V, h0, h1, cs, h2, h3, h4 int64
	var h5, h6, h7, h8, h9, ct, cu, ia, ib, cv, ic, id, cw, ie, W, ig float64
	cx = m.G0
	b = cx - 4992
	m.G0 = b
	if 33030144 <= uint32(b+2944) {
		goto k
	}
	cy = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(cy-(b+2944)) < 131073 {
		goto k
	}
	Fn8678(m, b+2944)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
k:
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
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = c
	D = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	X = Fn10106(m, D, 2)
	a = m.M
	p = d + X
	*(*int32)(unsafe.Add(a, uint32(p))) = D
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = base.F64_convert_i32_u(X)
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eb
	av = 72
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = av
	h5 = *(*float64)(unsafe.Add(a, uint32(l0)))
	cA = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(h5))+12))
	if cA == D {
		goto t
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aw
	Fn10157(m, b+2880, b+1936, 111680, 4667280)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ef
	Fn10157(m, b+2848, b+1920, 594416, 4667352)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = eh
	Fn1984(m, b+2832, l1, b+1904)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = en
	Fn9870(m, b+2912, b+1888, b+1872, b+1856)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
u:
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eA
	h6 = *(*float64)(unsafe.Add(a, uint32(l0)))
	cJ = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(h6))+12))
	if cJ == 0 {
		goto v
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = az
	Fn10157(m, b+2624, b+1760, 111680, 4667496)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = aB
	eB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = eC
	Fn10157(m, b+2624, b+1744, 594416, 4667568)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aD
	Fn10157(m, b+2832, b+1728, 183536, 4667640)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = eE
	Fn2158(m, b+2816, l1, b+1712)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = eK
	Fn9870(m, b+2624, b+1696, b+1680, b+1664)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = eM
w:
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eX
	h7 = *(*float64)(unsafe.Add(a, uint32(l0)))
	cU = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(h7))+12))
	if cU == 0 {
		goto x
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aK
	Fn10157(m, b+2624, b+1552, 111680, 4667856)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = aM
	eY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = eZ
	Fn10157(m, b+2624, b+1536, 594416, 4667928)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = aO
	Fn10157(m, b+2624, b+1520, 183536, 4668000)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aQ
	Fn10157(m, b+2624, b+1504, 97528, 4668072)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = e1
	cZ = *(*int32)(unsafe.Add(a, _consts[16]))
	c0 = Fn10113(m, cZ+7339, l1)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = base.F64_convert_i32_u(c0)
	aS = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = aS
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = f
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = e4
	Fn6141(m, b+2784, b+1488, l1, b+1472, b+1456, b+1440)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fa
	Fn9870(m, b+2624, b+1424, b+1408, b+1392)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = fc
y:
	db = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if db == 0 {
		goto z
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = a0
	a1 = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = a1
	a2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = a2
	Fn9303(m, b+2624, b+1216, b+1200, -378767545)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = a4
	a5 = 4693604376340594688
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = a5
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = a3
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fu
	Fn9870(m, l0, b+1184, b+1168, b+1152)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
A:
	ab = 0
	ac = Fn10106(m, ab, 2)
	a = m.M
	F = d + ac
	*(*int32)(unsafe.Add(a, uint32(F))) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_convert_i32_u(ac)
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 72
	fA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = fB
	Fn10157(m, b+2624, b+1104, 623672, 4668360)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fD
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = a9
	fE = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = fE
	ba = a9 & 4294967295
	if ba == 72 {
		goto B
	}
	fF = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = fG
	Fn9115(m, b+2624, b+1088)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bb
	Fn10116(m, b+1072)
	a = m.M
B:
	h8 = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	ad = base.I32_trunc_sat_f64_u(h8)
	G = d + ad
	H = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	ae = b + 2224
	af = b + 2192
	ag = b + 2304
	ah = b + 2272
	e = 0
l:
	if ba != 72 {
		goto C
	}
	ai = *(*int32)(unsafe.Add(a, uint32(G)))
	if ai <= e {
		goto c
	}
	if uint32(ai) <= uint32(e) {
		goto d
	}
	di = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if uint32(di) <= uint32(e) {
		goto d
	}
	dj = *(*int32)(unsafe.Add(a, uint32(G)+4))
	i = *(*int64)(unsafe.Add(a, uint32(d+dj+e<<3)))
	if i == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(i) {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = i
e:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = bY
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = gF
	if base.I32_wrap_i64(bY) != 0 {
		goto E
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = base.F64_convert_i32_u(ad)
	bZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bZ
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gG
	Fn9424(m, b+2624, b+448, e)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = gI
E:
	n = b + 2848
	o = e + 1
f:
	b0 = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = b0
	N = *(*int64)(unsafe.Add(a, uint32(n)+8))
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = N
	cv = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	h = base.I32_wrap_i64(N)
	if uint32(h+-80) < 12 {
		Q = O
		goto m
	}
	b1 = 0
	if h == 72 {
		C = b1
		goto n
	}
	if h == 195 {
		C = b1
		goto n
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gK
	Fn9115(m, b+2624, b+432)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b2
	Fn10116(m, b+416)
	a = m.M
	ic = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	an = base.I32_trunc_sat_f64_u(ic)
	P = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	b4 = P & 4294967295
	if b4 != 0 {
		goto o
	}
	if an != 0 {
		goto o
	}
	C = P
n:
	if h != 72 {
		Q = C
		goto m
	}
	ao = base.I32_trunc_sat_f64_u(cv)
	K = d + ao
	dM = *(*int32)(unsafe.Add(a, uint32(K)))
	if dM == 0 {
		goto g
	}
	dN = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if dN == 0 {
		goto g
	}
	dO = *(*int32)(unsafe.Add(a, uint32(K)+4))
	k = *(*int64)(unsafe.Add(a, uint32(d+dO)))
	if k == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(k) {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = k
h:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = cc
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = gZ
	if base.I32_wrap_i64(cc) != 0 {
		goto G
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = base.F64_convert_i32_u(ao)
	cd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cd
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = g0
	Fn9424(m, b+2624, b+400, 0)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = g2
G:
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = g4
	R = C
p:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = ce
	if h != 72 {
		goto H
	}
	aq = base.I32_trunc_sat_f64_u(cv)
	L = d + aq
	dU = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(dU) < 2 {
		goto b
	}
	dV = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if uint32(dV) < 2 {
		goto b
	}
	dW = *(*int32)(unsafe.Add(a, uint32(L)+4))
	l = *(*int64)(unsafe.Add(a, uint32(d+dW)+8))
	if l == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(l) {
		goto I
	}
	T = 1
	W = base.F64_reinterpret_i64(l)
q:
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = W
r:
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = hh
	as = 0
	cl = R
J:
	if cl != 0 {
		goto K
	}
	if as == 0 {
		goto L
	}
K:
	Fn10117(m)
	a = m.M
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hj
	Fn9116(m, b+2624, b+208)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
L:
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = hl
	ig = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	d1 = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(ig))+12))
	if d1 == 0 {
		goto M
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cm
	Fn10157(m, b+2720, b+192, 111680, 4668432)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	if ho&4294967167 != 67 {
		goto N
	}
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = hq
O:
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hw
	Fn1984(m, b+2672, l1, b+160)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	if hx&4294967167 != 67 {
		goto P
	}
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = hz
Q:
	co = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = cp
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(ah))) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = hD
	*(*int64)(unsafe.Add(a, uint32(ag))) = cp
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = co
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = 4693603757865304064
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = 4691705451039948800
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = U
	Fn10143(m, b+2640, 5, b+2256)
	a = m.M
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hJ
	Fn9870(m, b+2624, b+128, b+112, b+96)
	a = m.M
	d6 = m.ExcPending
	if d6 == 0 {
		e = o
		goto l
	}
a:
	return
t:
	eo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ep
	Fn10157(m, b+2896, b+1840, 594416, 4667424)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = er
	Fn1984(m, b+2880, l1, b+1824)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	cH = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	q = Fn10049(m, cH, 72)
	a = m.M
	r = d + q
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = q + 16
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = Y
	es = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = et
	Fn10109(m, q, Y, b+1808)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = base.F64_convert_i32_u(q)
	ay = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ay
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ew
	Fn9301(m, b+2624, b+1792, b+1776)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = ey
	goto u
v:
	eN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = eO
	Fn10157(m, b+2624, b+1648, 594416, 4667712)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aF
	Fn10157(m, b+2624, b+1632, 183536, 4667784)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aH
	Fn2158(m, b+2864, l1, b+1616)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	cS = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	s = Fn10049(m, cS, 72)
	a = m.M
	t = d + s
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = s + 16
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = Z
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = eQ
	Fn10109(m, s, Z, b+1600)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = base.F64_convert_i32_u(s)
	aJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aJ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = eT
	Fn9301(m, b+2624, b+1584, b+1568)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = eV
	goto w
x:
	fd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fe
	Fn10157(m, b+2624, b+1376, 594416, 4668144)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aT
	Fn10157(m, b+2624, b+1360, 183536, 4668216)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aV
	Fn10157(m, b+2624, b+1344, 97528, 4668288)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = fg
	c6 = *(*int32)(unsafe.Add(a, _consts[16]))
	c7 = Fn10113(m, c6+7339, l1)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = base.F64_convert_i32_u(c7)
	aX = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = aX
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = g
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fj
	Fn6141(m, b+2624, b+1328, l1, b+1312, b+1296, b+1280)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = fl
	c9 = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	u = Fn10049(m, c9, 72)
	a = m.M
	v = d + u
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = u + 16
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = aa
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fn
	Fn10109(m, u, aa, b+1264)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = base.F64_convert_i32_u(u)
	aY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aY
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fq
	Fn9301(m, b+2624, b+1248, b+1232)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = fs
	goto y
z:
	de = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	E = Fn10049(m, de, 72)
	a = m.M
	w = d + E
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = -536561673731032
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = E + 16
	*(*int32)(unsafe.Add(a, uint32(w))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = base.F64_convert_i32_u(E)
	a7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = a7
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fx
	Fn9301(m, b+2624, b+1136, b+1120)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fz
	goto A
d:
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = bX
	goto e
c:
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	if fN != 0 {
		goto R
	}
	ia = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	if base.I32_trunc_sat_f64_u(ia) == 0 {
		goto S
	}
R:
	Fn10117(m)
	a = m.M
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fP
	Fn9116(m, b+2624, b+1024)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
S:
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fR
	ib = *(*float64)(unsafe.Add(a, uint32(l0)))
	dq = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(ib))+12))
	if dq == 0 {
		goto T
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bf
	Fn10157(m, b+2624, b+1008, 111680, 4668504)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = bi
	ds = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if ds == 0 {
		goto U
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bk
	bl = 4681420344395825152
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bl
	bm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bm
	Fn9303(m, b+2624, b+992, b+976, -2121884290)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = bo
	bp = 4687098222441660416
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bp
	bq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bn
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fT
	Fn9870(m, b+2624, b+960, b+944, b+928)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = fV
V:
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = f5
	Fn9870(m, b+2624, b+880, b+864, b+848)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = f7
W:
	dC = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if dC == 0 {
		goto X
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = bF
	bG = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = bG
	bH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bH
	Fn9303(m, b+2624, b+672, b+656, -378767545)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = bJ
	bK = 4662254757212061696
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bK
	bL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bI
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = gp
	Fn9870(m, b+2624, b+640, b+624, b+608)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gr
Y:
	dG = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if dG == 0 {
		goto Z
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = bO
	bP = 4681420344395825152
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = bP
	bQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bQ
	Fn9303(m, b+2624, b+560, b+544, -2121884290)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = bS
	bT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = bT
	bU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bR
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gy
	Fn9870(m, b+2624, b+528, b+512, b+496)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gA
aa:
	m.G0 = b + 4992
	return
C:
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fI
	Fn9207(m, b+2624, b+1056)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = fK
	h9 = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	I = d + base.I32_trunc_sat_f64_u(h9)
	dl = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(dl) < 3 {
		goto i
	}
	dm = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if uint32(dm) <= 2 {
		goto i
	}
	dn = *(*int32)(unsafe.Add(a, uint32(I)+4))
	j = *(*int64)(unsafe.Add(a, uint32(d+dn)+16))
	if j == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(j) {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = j
j:
	be = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	if 1 < uint64(be+-1) {
		goto ac
	}
	ct = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	cu = float64(0)
	if base.F64_gt(ct, cu)|base.F64_lt(ct, cu) != 1 {
		n = b + 2784
		o = e
		goto f
	}
	goto c
D:
	if i&4398046511104 != 0 {
		aj = b + 2624
		*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aj))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto e
i:
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = bd
	goto j
ab:
	if j&4398046511104 != 0 {
		ak = b + 2432
		*(*int64)(unsafe.Add(a, uint32(ak)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ak))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto j
ac:
	al = b + 2784
	if be == 0 {
		n = al
		o = e
		goto f
	}
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fM
	do = Fn10003(m, b+1040)
	a = m.M
	if do == 0 {
		n = al
		o = e
		goto f
	}
	goto c
T:
	dx = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if dx == 0 {
		goto ad
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = bu
	bv = 4681420344395825152
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = bv
	bw = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bw
	Fn9303(m, b+2624, b+832, b+816, -2121884290)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = by
	bz = 4687098222441660416
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bz
	bA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bx
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = f9
	Fn9870(m, b+2624, b+800, b+784, b+768)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = gb
ae:
	x = Fn10049(m, H, 72)
	a = m.M
	y = d + x
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = x + 16
	am = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = am
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gh
	Fn10109(m, x, am, b+720)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = base.F64_convert_i32_u(x)
	bD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bD
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gk
	Fn9301(m, b+2624, b+704, b+688)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = gm
	goto W
U:
	br = 4687098222441660416
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = br
	bs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bs
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bs
	Fn9192(m, b+2624, b+912, b+896)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = fZ
	goto V
ad:
	bB = 4687098222441660416
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = bB
	bC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bC
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bC
	Fn9192(m, b+2624, b+752, b+736)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = gf
	goto ae
X:
	J = Fn10049(m, H, 72)
	a = m.M
	z = d + J
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = -536561674349656
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = J + 16
	*(*int32)(unsafe.Add(a, uint32(z))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(J)
	bM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bM
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gu
	Fn9301(m, b+2624, b+592, b+576)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gw
	goto Y
Z:
	bV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = bV
	bW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bW
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bW
	Fn9192(m, b+2624, b+480, b+464)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gE
	goto aa
g:
	cb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = cb
	goto h
o:
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gU
	Fn9207(m, b+2624, b+384)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = b9
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gW
	Fn9207(m, b+2624, b+368)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = gY
	as = base.B2i32(b4 == 0) | base.B2i32(an != 0)
	cl = P
	goto J
m:
	if h&-129 != 67 {
		goto af
	}
	b5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = b5
	b6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = b6
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gM
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b6
	Fn9060(m, b+2624, b+320, b+304)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = gO
	R = Q
	goto p
F:
	if k&4398046511104 != 0 {
		ap = b + 2624
		*(*int64)(unsafe.Add(a, uint32(ap)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ap))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto h
af:
	b7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = b7
	b8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = b8
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gQ
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b8
	Fn9878(m, b+2624, b+352, b+336)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = gS
	R = Q
	goto p
H:
	if h&-129 != 67 {
		goto ag
	}
	ch = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = ch
	ci = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ci
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g9
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ci
	Fn9060(m, b+2624, b+256, b+240)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = hb
	goto r
b:
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_convert_i32_u(aq)
	cg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cg
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g6
	Fn9424(m, b+2624, b+224, 1)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	ie = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	T = g7
	W = ie
	goto q
I:
	if l&4398046511104 == 0 {
		goto ah
	}
	ar = b + 2624
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ar))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	id = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	S = g5
	cw = id
ai:
	if base.I32_wrap_i64(S) != 0 {
		T = S
		W = cw
		goto q
	}
	goto b
ah:
	S = int64(uint64(l)>>43) & 255
	cw = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto ai
ag:
	cj = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = cj
	ck = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = ck
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hd
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ck
	Fn9878(m, b+2624, b+288, b+272)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	he = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = hf
	goto r
M:
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	if hK&4294967167 != 67 {
		goto aj
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = hM
ak:
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hS
	Fn1984(m, b+2720, l1, b+64)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	if hT&4294967167 != 67 {
		goto al
	}
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = hV
s:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = cr
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(af))) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = hZ
	*(*int64)(unsafe.Add(a, uint32(ae))) = cr
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = cq
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = 4693603757865304064
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = 4691705451039948800
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = V
	Fn10143(m, b+2688, 5, b+2176)
	a = m.M
	A = Fn10049(m, H, 72)
	a = m.M
	B = d + A
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 2
	at = 16
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = A + at
	au = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = au
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h1
	Fn10109(m, A, au, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_u(A)
	cs = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cs
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b))) = h4
	Fn9301(m, b+2624, b+at, b)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	e = o
	goto l
N:
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hs
	Fn9072(m, b+2624, b+176)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	goto O
P:
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hB
	Fn9072(m, b+2624, b+144)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	goto Q
aj:
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hO
	Fn9072(m, b+2624, b+80)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	goto ak
al:
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hX
	Fn9072(m, b+2624, b+48)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	goto s
	goto s
}
func Fn3013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var bW, a, bX, bY, w, e, z, A, bZ, b0, b1, b2, B, j, k, C int32
	var b3, h, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, f int32
	var d, ch, ci, cj, D, ck, cl, cm, cn, E, co, cp, cq, F, cr, cs int32
	var ct, G, x, cu, cv, cw, cx, cy, cz, cA, cB, H, cC, cD, cE, cF int32
	var I, cG, cH, cI, J, cJ, cK, cL, cM, cN, cO, cP, K, cQ, cR, cS int32
	var L, cT, cU, cV, N, cW, cX, cY, O, cZ, c0, c1, P, c2, c3, c4 int32
	var Q, c5, c6, c7, R, S, c8, c9, da, db, l, n, T, dc, dd, de int32
	var df, U, V, dg, dh, di, dj, dk, dl, dm, dn, do, o, p, W, dp int32
	var dq, dr, ds, dt, q, r, X, du, dv, dw, dx, dy, dz, dA, dB, dC int32
	var dD, dE, dF, s, t, Y, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP int32
	var u, v, Z, dQ, dR, dS, dT, dU, dV int32
	var c, aa, ab, ac, ad, dW, dX, dY, dZ, d0, d1, ae, d2, d3, d4, d5 int64
	var d6, d7, d8, i, af, g, d9, ea, ag, eb, ec, ed, ee, ah, ai, ef int64
	var eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, y int64
	var ev, ew, ex, ey, ez, aj, eA, ak, eB, eC, al, am, eD, eE, an, ao int64
	var eF, eG, ap, aq, eH, eI, ar, as, eJ, eK, at, au, av, eL, eM, eN int64
	var eO, eP, eQ, eR, eS, eT, eU, eV, eW, aw, eX, eY, ax, ay, eZ, e0 int64
	var az, aA, e1, e2, aB, aC, aD, aE, aF, e3, e4, aG, aH, e5, e6, e7 int64
	var e8, e9, fa, aI, fb, fc, aJ, aK, fd, fe, aL, aM, ff, fg, aN, aO int64
	var fh, fi, aP, aQ, fj, fk, aR, aS, fl, fm, aT, fn, fo, aU, fp, fq int64
	var fr, fs, ft, fu, fv, fw, fx, fy, fz, aV, aW, aX, fA, aY, fB, fC int64
	var fD, fE, fF, fG, fH, fI, fJ, aZ, fK, fL, fM, fN, fO, fP, fQ, a0 int64
	var a1, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, a2 int64
	var a3, a4, f5, a5, f6, f7, f8, a6, f9, ga, a7, a8, a9, ba, bb, gb int64
	var gc, bc, bd, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, be int64
	var gq, gr, gs, gt, gu, gv, gw, bf, bg, bh, bi, gx, gy, bj, bk, gz int64
	var gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, bl, gL, gM, gN, gO int64
	var gP, gQ, gR, bm, bn, bo, bp, gS, gT, bq, br, gU, gV, gW, gX, gY int64
	var gZ, bs, g0, g1, bt, g2, g3, bu, bv, bw, bx, g4, g5, g6, g7, g8 int64
	var g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, by, hm, hn int64
	var ho, hp, hq, hr, hs, bz, bA, ht, hu, hv, hw, hx, hy, hz, hA, hB int64
	var hC, hD, hE, bB, hF, hG, bC, bD, bE, bF, bG, hH, hI, bH, bI, hJ int64
	var hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, bJ, hV, hW, hX, hY int64
	var hZ, h0, h1, bK, bL, bM, bN, h2, h3, bO, bP, h4, h5, h6, h7, h8 int64
	var h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io int64
	var ip, bQ, bR, iq, bS, bT, ir, is, it, iu, iv, bU, bV, iw, ix, iy float64
	_ = b5
	bW = m.G0
	a = bW - 5104
	m.G0 = a
	if 33030144 <= uint32(a+3056) {
		goto e
	}
	bX = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(bX-(a+3056)) < 131073 {
		goto e
	}
	Fn8678(m, a+3056)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = c
	w = 0
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	z = Fn10106(m, w, 2)
	b = m.M
	A = e + z
	*(*int32)(unsafe.Add(b, uint32(A))) = w
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+3024)) = base.F64_convert_i32_u(z)
	bZ = *(*int32)(unsafe.Add(b, uint32(A)+12))
	if bZ == w {
		goto m
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = aa
	Fn10157(m, a+2976, a+2304, 178256, 2929344)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = ad
	dW = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = dZ
	Fn9870(m, a+3008, a+2288, a+2272, a+2256)
	b = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	b2 = int32(*(*uint8)(unsafe.Add(b, _consts[17])))
	h = b2
n:
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = d8
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = i
	af = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = i
	Fn9311(m, a+2944, a+2192, a+2176)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	b5 = base.B2i32(g&4294967295 != 72)
b:
	if g&4294967295 != 72 {
		goto o
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = 1
	ip = *(*float64)(unsafe.Add(b, uint32(a)+3040))
	b6 = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(ip))))
	*(*float64)(unsafe.Add(b, uint32(a)+3024)) = base.F64_convert_i32_u(b6)
p:
	ag = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	if 1 < uint64(ag+-1) {
		goto q
	}
	bQ = *(*float64)(unsafe.Add(b, uint32(a)+3024))
	bR = float64(0)
	if base.F64_gt(bQ, bR)|base.F64_lt(bQ, bR) == 1 {
		goto f
	}
g:
	dV = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if dV == 0 {
		goto r
	}
	ij = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ij
	ik = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ik
	il = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = il
	im = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = im
	Fn10004(m, l0, a+16, a)
	b = m.M
s:
	m.G0 = a + 5104
	return
a:
	return
m:
	B = int32(*(*uint8)(unsafe.Add(b, _consts[17])))
	j = Fn10049(m, B, 72)
	b = m.M
	k = e + j
	*(*int64)(unsafe.Add(b, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(k)+4)) = j + 16
	C = 0
	*(*int32)(unsafe.Add(b, uint32(k))) = C
	d0 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = d1
	Fn10109(m, j, C, a+2240)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(k))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2768)) = base.F64_convert_i32_u(j)
	ae = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = ae
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = d4
	Fn9289(m, a+2784, a+2224, a+2208)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = d6
	h = B
	goto n
o:
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = ea
	Fn9872(m, a+3024, a+2160)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto p
f:
	if g&4294967295 != 72 {
		goto t
	}
	iq = *(*float64)(unsafe.Add(b, uint32(a)+3040))
	b9 = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(iq))+12))
	if b9 == 0 {
		goto u
	}
	ed = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = ee
	Fn10157(m, a+2784, a+2080, 212544, 2929416)
	b = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = ah
	ef = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = eg
	Fn9881(m, a+2992, a+2064, a+2048)
	b = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
v:
	el = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = em
w:
	y = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = y
	ev = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = ev
	if 1 < uint64(y+-1) {
		goto x
	}
	bS = *(*float64)(unsafe.Add(b, uint32(a)+3008))
	bT = float64(0)
	if base.F64_gt(bS, bT)|base.F64_lt(bS, bT) != 1 {
		goto b
	}
y:
	ey = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = ez
	Fn10157(m, a+2784, a+2000, 97528, 2929488)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = aj
	eA = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = eA
	f = base.I32_wrap_i64(aj)
	if f|128 != 195 {
		goto b
	}
	ir = *(*float64)(unsafe.Add(b, uint32(a)+3008))
	d = e + base.I32_trunc_sat_f64_u(ir)
	ch = *(*int32)(unsafe.Add(b, uint32(d)))
	switch ch + -10 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto B
	case 3:
		goto C
	case 4:
		goto D
	case 5:
		goto E
	case 6:
		goto F
	case 7:
		goto G
	case 8:
		goto H
	case 9:
		goto I
	case 10:
		goto J
	case 11:
		goto K
	default:
		goto b
	case 13:
		goto L
	}
q:
	if ag == 0 {
		goto g
	}
	eb = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = ec
	b8 = Fn10003(m, a+2144)
	b = m.M
	if b8 == 0 {
		goto g
	}
	goto f
t:
	en = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = eo
	Fn10157(m, a+2960, a+2128, 212544, 6193176)
	b = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = es
	Fn9881(m, a+2784, a+2112, a+2096)
	b = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = eu
	goto w
u:
	eh = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = ei
	Fn8734(m, a+2784, a+2032)
	b = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = ek
	goto v
x:
	if y == 0 {
		goto b
	}
	ew = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = ex
	cf = Fn10003(m, a+2016)
	b = m.M
	if cf == 0 {
		goto b
	}
	goto y
M:
	ia = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = ia
	ib = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = ib
	ic = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = ic
	id = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = id
	ie = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = ie
	ig = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = ig
	Fn9292(m, a+2784, a+1936, a+1920, a+1904)
	b = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	ih = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = ih
	ii = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = ii
	goto b
c:
	if g&4294967295 != 72 {
		goto N
	}
	iy = *(*float64)(unsafe.Add(b, uint32(a)+3040))
	dL = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(iy))+12))
	if dL == 0 {
		goto O
	}
	bD = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = bD
	bE = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = bD
	Fn10157(m, a+2784, a+880, 111680, 2930640)
	b = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = bF
	hH = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = hH
	hI = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = hI
	Fn10157(m, a+2784, a+864, 133880, 2930712)
	b = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = bI
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = hJ
	hK = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = hK
	hL = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = hL
	hM = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = hM
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = bH
	Fn9870(m, a+2784, a+848, a+832, a+816)
	b = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	hN = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = hN
	hO = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = hO
P:
	h0 = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = h0
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = h1
	goto b
Q:
	bB = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = bB
	hF = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = hF
	hG = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = hG
	bC = 4681752946663227392
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = bB
	dK = Fn10130(m, a+992, a+976)
	b = m.M
	if dK == 0 {
		goto b
	}
	goto c
R:
	bs = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = bs
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = g0
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = g1
	bt = 4681728207651602432
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = bs
	dy = Fn10130(m, a+1680, a+1664)
	b = m.M
	if dy == 0 {
		goto b
	}
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = g2
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = g3
	Fn10157(m, a+2784, a+1648, 131160, 2930352)
	b = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = bu
	dA = Fn10129(m, a+1632, 123944, 6)
	b = m.M
	if dA == 0 {
		goto b
	}
	if g&4294967295 != 72 {
		goto S
	}
	ix = *(*float64)(unsafe.Add(b, uint32(a)+3040))
	dB = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(ix))+12))
	if dB == 0 {
		goto T
	}
	bw = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = bw
	Fn10157(m, a+2896, a+1536, 111680, 2930424)
	b = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = g4
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = g5
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = g6
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = g7
	Fn10157(m, a+2864, a+1520, 141216, 2930496)
	b = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = g8
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = g9
	ha = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = ha
	hb = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = hb
	hc = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = hc
	hd = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = hd
	Fn9870(m, a+2784, a+1504, a+1488, a+1472)
	b = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	he = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = he
	hf = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = hf
U:
	hr = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = hr
	hs = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = hs
	goto b
V:
	bm = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = bm
	Fn10157(m, a+2784, a+1328, 111680, 6193536)
	b = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = bo
	gS = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = gS
	gT = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = gT
	Fn10157(m, a+2784, a+1312, 141216, 6193608)
	b = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = br
	gU = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = gU
	gV = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = gV
	gW = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = gW
	gX = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = gX
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = bq
	Fn9870(m, a+2784, a+1296, a+1280, a+1264)
	b = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	gY = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = gY
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = gZ
	goto b
h:
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = gQ
	gR = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = gR
	goto b
W:
	gF = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = gF
	gG = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = gG
	Fn10157(m, a+2784, a+1168, 141216, 2930280)
	b = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	gH = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = gH
	gI = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = gI
	q = Fn10049(m, h, 72)
	b = m.M
	r = e + q
	*(*int64)(unsafe.Add(b, uint32(r)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(r)+4)) = q + 16
	X = 0
	*(*int32)(unsafe.Add(b, uint32(r))) = X
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = gJ
	gK = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = gK
	Fn10109(m, q, X, a+1152)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(r))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2352)) = base.F64_convert_i32_u(q)
	bl = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = bl
	gL = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = gL
	gM = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = gM
	gN = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = gN
	Fn9301(m, a+2784, a+1136, a+1120)
	b = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	gO = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = gO
	gP = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = gP
	goto h
X:
	a6 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = a6
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = f9
	ga = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = ga
	a7 = 4682032222616682496
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = a6
	dj = Fn10130(m, a+736, a+720)
	b = m.M
	if dj == 0 {
		goto b
	}
	if g&4294967295 != 72 {
		goto Y
	}
	iw = *(*float64)(unsafe.Add(b, uint32(a)+3040))
	dk = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(iw))+12))
	if dk == 0 {
		goto Z
	}
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = a8
	Fn10157(m, a+2784, a+624, 111680, 2929920)
	b = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = ba
	gb = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = gb
	gc = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = gc
	Fn10157(m, a+2784, a+608, 3152, 2929992)
	b = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = bd
	gd = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = gg
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bc
	Fn9870(m, a+2784, a+592, a+576, a+560)
	b = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	gh = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = gh
	gi = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = gi
aa:
	gv = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = gv
	gw = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = gw
	goto b
i:
	U = 0
	V = Fn10106(m, U, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(e+V))) = U
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = f3
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = f4
	Fn10157(m, a+2784, a+1072, 130624, 2929848)
	b = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	bV = base.F64_convert_i32_u(V)
	*(*float64)(unsafe.Add(b, uint32(a)+2400)) = bV
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = a3
	a4 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = a2
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = f5
	Fn9212(m, a+2784, a+1056, a+1040)
	b = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2384)) = bV
	a5 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = a5
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = f7
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = f8
	Fn9899(m, a+2784, a+1024, a+1008)
	b = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto b
ab:
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = a0
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = a0
	Fn10157(m, a+2848, a+352, 111680, 6193248)
	b = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	fR = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = fR
	fS = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = fU
	Fn10157(m, a+2816, a+336, 127160, 6193320)
	b = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	fV = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = fV
	fW = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = fX
	fY = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = fZ
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = f0
	Fn9870(m, a+2784, a+320, a+304, a+288)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = f1
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = f2
	goto b
j:
	fP = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = fP
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = fQ
	goto b
ac:
	fE = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = fF
	Fn10157(m, a+2784, a+192, 127160, 2929776)
	b = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	fG = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = fH
	l = Fn10049(m, h, 72)
	b = m.M
	n = e + l
	*(*int64)(unsafe.Add(b, uint32(n)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(n)+4)) = l + 16
	T = 0
	*(*int32)(unsafe.Add(b, uint32(n))) = T
	fI = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = fJ
	Fn10109(m, l, T, a+176)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(n))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2416)) = base.F64_convert_i32_u(l)
	aZ = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aZ
	fK = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = fM
	Fn9301(m, a+2784, a+160, a+144)
	b = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	fN = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = fO
	goto j
k:
	R = 0
	S = Fn10106(m, R, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(e+S))) = R
	fy = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = fz
	Fn10157(m, a+2784, a+96, 130952, 2929560)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	bU = base.F64_convert_i32_u(S)
	*(*float64)(unsafe.Add(b, uint32(a)+2448)) = bU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = aW
	aX = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aV
	fA = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = fA
	Fn9212(m, a+2784, a+80, a+64)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2432)) = bU
	aY = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aY
	fB = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = fB
	fC = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = fD
	Fn9899(m, a+2784, a+48, a+32)
	b = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto b
z:
	if f != 195 {
		goto ad
	}
	c3 = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	Q = c3
ae:
	if Q != 73 {
		goto b
	}
	aS = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = aS
	fl = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = fm
	aT = 4681760093488807936
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = aS
	c5 = Fn10130(m, a+1984, a+1968)
	b = m.M
	if c5 == 0 {
		goto b
	}
	fn = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = fn
	fo = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = fo
	Fn10157(m, a+2784, a+1952, 368, 2930856)
	b = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = aU
	fp = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = fp
	if base.I32_wrap_i64(aU) != 1 {
		goto M
	}
	fq = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = fs
	ft = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = fv
	Fn9292(m, a+2784, a+1888, a+1872, a+1856)
	b = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	fw = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = fw
	fx = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = fx
	goto b
H:
	if f != 195 {
		goto af
	}
	c0 = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	P = c0
ag:
	if P != 84 {
		goto b
	}
	aQ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = aQ
	fj = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = fk
	aR = 4681758444221366272
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = aQ
	c2 = Fn10130(m, a+1840, a+1824)
	b = m.M
	if c2 == 0 {
		goto b
	}
	goto c
I:
	if f != 195 {
		goto ah
	}
	cX = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	O = cX
ai:
	if O != 84 {
		goto b
	}
	aO = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = aO
	fh = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = fh
	fi = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = fi
	aP = 4681788680791130112
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = aO
	cZ = Fn10130(m, a+1808, a+1792)
	b = m.M
	if cZ == 0 {
		goto b
	}
	goto c
K:
	if f != 195 {
		goto aj
	}
	cU = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	N = cU
ak:
	if N != 84 {
		goto b
	}
	aM = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = aM
	ff = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = fg
	aN = 4681754595930669056
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = aM
	cW = Fn10130(m, a+1776, a+1760)
	b = m.M
	if cW == 0 {
		goto b
	}
	goto c
L:
	if f != 195 {
		goto al
	}
	cR = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	L = cR
am:
	if L != 80 {
		goto b
	}
	aK = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = aK
	fd = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = fe
	aL = 4681769439337644032
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = aK
	cT = Fn10130(m, a+1744, a+1728)
	b = m.M
	if cT == 0 {
		goto b
	}
	goto c
E:
	if f != 195 {
		goto an
	}
	cO = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	K = cO
ao:
	switch K&65535 + -84 {
	case 0:
		goto ap
	case 1:
		goto R
	default:
		goto b
	}
l:
	if g&4294967295 != 72 {
		goto V
	}
	iv = *(*float64)(unsafe.Add(b, uint32(a)+3040))
	cK = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(iv))+12))
	if cK == 0 {
		goto W
	}
	aC = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = aC
	Fn10157(m, a+2784, a+1248, 111680, 2930136)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = aE
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = e4
	Fn10157(m, a+2784, a+1232, 141216, 2930208)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = aH
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = e8
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = aG
	Fn9870(m, a+2784, a+1216, a+1200, a+1184)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = fa
	goto h
F:
	if f != 195 {
		goto aq
	}
	cH = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	J = cH
ar:
	if J != 85 {
		goto b
	}
	aA = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = aA
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = e1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = e2
	aB = 4681741401791135744
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = aA
	cJ = Fn10130(m, a+1392, a+1376)
	b = m.M
	if cJ == 0 {
		goto b
	}
	goto l
A:
	if f != 195 {
		goto as
	}
	cE = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	I = cE
at:
	if I != 82 {
		goto b
	}
	ay = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = ay
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = e0
	az = 4681883788546932736
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = ay
	cG = Fn10130(m, a+1360, a+1344)
	b = m.M
	if cG == 0 {
		goto b
	}
	goto l
C:
	if f != 195 {
		goto au
	}
	cA = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	H = cA
av:
	if H != 79 {
		goto b
	}
	aw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = aw
	eX = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = eY
	ax = 4681885987570188288
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = aw
	cC = Fn10130(m, a+1104, a+1088)
	b = m.M
	if cC == 0 {
		goto b
	}
	if g == 0 {
		goto aw
	}
	if g != 7 {
		goto i
	}
	iu = *(*float64)(unsafe.Add(b, uint32(a)+3040))
	if base.I32_trunc_sat_f64_u(iu) != 0 {
		goto i
	}
aw:
	Fn10017(m, 42, 97192)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if g&4294967295 != 72 {
		goto ab
	}
	it = *(*float64)(unsafe.Add(b, uint32(a)+3040))
	cw = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(it))+12))
	if cw == 0 {
		goto ac
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = au
	Fn10157(m, a+2912, a+272, 111680, 2929632)
	b = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	eL = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = eO
	Fn10157(m, a+2880, a+256, 127160, 2929704)
	b = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = eU
	Fn9870(m, a+2784, a+240, a+224, a+208)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	eV = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = eW
	goto j
D:
	if f != 195 {
		goto ax
	}
	cs = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	G = cs
ay:
	x = G & 65535
	if x == 84 {
		goto Q
	}
	if x == 79 {
		goto X
	}
	if x != 70 {
		goto b
	}
	aq = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = aq
	eH = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = eI
	ar = 4681495111186513920
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aq
	cu = Fn10130(m, a+480, a+464)
	b = m.M
	if cu != 0 {
		goto d
	}
	as = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = as
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = eK
	at = 4681498409721397248
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = as
	cv = Fn10130(m, a+448, a+432)
	b = m.M
	if cv == 0 {
		goto b
	}
	goto d
G:
	if f != 195 {
		goto az
	}
	cp = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	F = cp
aA:
	if F != 65 {
		goto b
	}
	ao = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = ao
	eF = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = eG
	ap = 4681468173151633408
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = ao
	cr = Fn10130(m, a+416, a+400)
	b = m.M
	if cr == 0 {
		goto b
	}
	goto d
J:
	if f != 195 {
		goto aB
	}
	cm = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	E = cm
aC:
	if E != 65 {
		goto b
	}
	am = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = am
	eD = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = eE
	an = 4681464874616750080
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = am
	co = Fn10130(m, a+384, a+368)
	b = m.M
	if co == 0 {
		goto b
	}
	goto d
B:
	if f != 195 {
		goto aD
	}
	ci = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	D = ci
aE:
	if D != 65 {
		goto b
	}
	ak = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = ak
	eB = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = eC
	al = 4681453329744658432
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ak
	ck = Fn10130(m, a+128, a+112)
	b = m.M
	if ck == 0 {
		goto b
	}
	if g == 0 {
		goto aF
	}
	if g != 7 {
		goto k
	}
	is = *(*float64)(unsafe.Add(b, uint32(a)+3040))
	if base.I32_trunc_sat_f64_u(is) != 0 {
		goto k
	}
aF:
	Fn10017(m, 42, 97192)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	cj = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	D = cj
	goto aE
aB:
	cn = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	E = cn
	goto aC
az:
	cq = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	F = cq
	goto aA
ax:
	ct = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	G = ct
	goto ay
au:
	cB = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	H = cB
	goto av
as:
	cF = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	I = cF
	goto at
aq:
	cI = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	J = cI
	goto ar
an:
	cP = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	K = cP
	goto ao
ap:
	aI = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = aI
	fb = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = fb
	fc = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = fc
	aJ = 4681734804721369088
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = aI
	cQ = Fn10130(m, a+1712, a+1696)
	b = m.M
	if cQ == 0 {
		goto b
	}
	goto c
al:
	cS = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	L = cS
	goto am
aj:
	cV = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	N = cV
	goto ak
ah:
	cY = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	O = cY
	goto ai
af:
	c1 = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	P = c1
	goto ag
ad:
	c4 = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	Q = c4
	goto ae
Y:
	bf = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = bf
	Fn10157(m, a+2784, a+704, 111680, 6193392)
	b = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = bh
	gx = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = gx
	gy = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = gy
	Fn10157(m, a+2784, a+688, 3152, 6193464)
	b = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = bk
	gz = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = gz
	gA = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = gA
	gB = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = gB
	gC = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = gC
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bj
	Fn9870(m, a+2784, a+672, a+656, a+640)
	b = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	gD = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = gD
	gE = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = gE
	goto b
Z:
	gj = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = gj
	gk = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = gk
	Fn10157(m, a+2784, a+544, 3152, 2930064)
	b = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	gl = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = gm
	o = Fn10049(m, h, 72)
	b = m.M
	p = e + o
	*(*int64)(unsafe.Add(b, uint32(p)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(p)+4)) = o + 16
	W = 0
	*(*int32)(unsafe.Add(b, uint32(p))) = W
	gn = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = gp
	Fn10109(m, o, W, a+528)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(p))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2368)) = base.F64_convert_i32_u(o)
	be = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = be
	gq = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = gq
	gr = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = gr
	gs = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = gs
	Fn9301(m, a+2784, a+512, a+496)
	b = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	gt = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = gt
	gu = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = gu
	goto aa
S:
	bz = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = bz
	Fn10157(m, a+2832, a+1616, 111680, 6193680)
	b = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	ht = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = ht
	hu = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = hu
	hv = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = hv
	hw = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = hw
	Fn10157(m, a+2800, a+1600, 141216, 6193752)
	b = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	hx = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = hx
	hy = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = hy
	hz = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = hz
	hA = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = hA
	hB = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = hB
	hC = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = hC
	Fn9870(m, a+2784, a+1584, a+1568, a+1552)
	b = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	hD = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = hD
	hE = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = hE
	goto b
T:
	hg = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = hg
	hh = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = hh
	Fn10157(m, a+2784, a+1456, 141216, 2930568)
	b = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	hi = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = hi
	hj = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = hj
	s = Fn10049(m, h, 72)
	b = m.M
	t = e + s
	*(*int64)(unsafe.Add(b, uint32(t)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(t)+4)) = s + 16
	Y = 0
	*(*int32)(unsafe.Add(b, uint32(t))) = Y
	hk = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = hk
	hl = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = hl
	Fn10109(m, s, Y, a+1440)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(t))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2336)) = base.F64_convert_i32_u(s)
	by = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = by
	hm = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = hm
	hn = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = hn
	ho = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = ho
	Fn9301(m, a+2784, a+1424, a+1408)
	b = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	hp = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = hp
	hq = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = hq
	goto U
N:
	bK = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = bK
	Fn10157(m, a+2784, a+960, 111680, 6193824)
	b = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = bM
	h2 = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = h2
	h3 = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = h3
	Fn10157(m, a+2784, a+944, 133880, 6193896)
	b = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = bP
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = h4
	h5 = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = h5
	h6 = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = h6
	h7 = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = h7
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = bO
	Fn9870(m, a+2784, a+928, a+912, a+896)
	b = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	h8 = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = h8
	h9 = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = h9
	goto b
O:
	hP = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = hP
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = hQ
	Fn10157(m, a+2784, a+800, 133880, 2930784)
	b = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	hR = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = hR
	hS = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = hS
	u = Fn10049(m, h, 72)
	b = m.M
	v = e + u
	*(*int64)(unsafe.Add(b, uint32(v)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(v)+4)) = u + 16
	Z = 0
	*(*int32)(unsafe.Add(b, uint32(v))) = Z
	hT = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = hT
	hU = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = hU
	Fn10109(m, u, Z, a+784)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(v))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2320)) = base.F64_convert_i32_u(u)
	bJ = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = bJ
	hV = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = hV
	hW = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = hW
	hX = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = hX
	Fn9301(m, a+2784, a+768, a+752)
	b = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	hY = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = hY
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = hZ
	goto P
r:
	in = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = in
	io = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(l0))) = io
	goto s
}
func Fn3092(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, r, cL, cM, cN, cO, cP, cQ, cR, s, t, cS, cT, cU, cV, ar int64
	var cW, A, as, at, cX, cY, cZ, c0, au, c1, c2, c3, c4, c5, T, c6 int64
	var c7, c8, c9, da, av, B, db, dc, dd, aw, ax, de, df, dg, dh, di int64
	var dj, dk, dl, ay, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx int64
	var dy, dz, dA, U, dB, dC, dD, dE, dF, dG, dH, az, aA, aB, dI, dJ int64
	var dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, aC, dV, dW, dX, aD int64
	var aE, dY, aF, aG, dZ, aH, C, d0, d1, d2, d3, d4, d5, d6, aI, d7 int64
	var d8, d9, ea, eb, ec, ed, ee, ef, aJ, j, aK, aL, eg, eh, ei, ej int64
	var aM, aN, ek, el, aO, aP, em, en, aQ, aR, eo, ep, eq, er, es, et int64
	var eu, ev, ew, ex, aS, aT, ey, ez, aU, aV, eA, eB, eC, eD, eE, eF int64
	var eG, eH, eI, eJ, eK, eL, aW, aX, eM, eN, aY, aZ, eO, eP, eQ, eR int64
	var eS, eT, eU, eV, eW, eX, a0, eY, D, a1, a2, a3, a4, V, W, a5 int64
	var a6, eZ, e0, E, a7, e1, e2, a8, a9, e3, e4, e5, e6, F, ba, e7 int64
	var e8, bb, bc, e9, fa, bd, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk int64
	var fl, fm, fn, fo, fp, be, fq, fr, fs, ft, fu, fv, fw, X, fx, fy int64
	var fz, bf, bg, bh, fA, bi, bj, fB, fC, fD, fE, bk, bl, bm, G, fF int64
	var fG, fH, bn, fI, Y, Z, fJ, fK, fL, fM, bo, fN, fO, fP, fQ, fR int64
	var fS, bp, bq, fT, fU, br, bs, bt, bu, fV, aa, bv, bw, bx, fW, ab int64
	var by, bz, bA, fX, ac, bB, bC, bD, bE, fY, ad, bF, bG, fZ, f0, f1 int64
	var f2, ae, f3, f4, u, f5, af, H, bH, f6, f7, f8, f9, ga, gb, gc int64
	var gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, bI, bJ, bK, bL, gp int64
	var gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, bM int64
	var gB, b, bN, gC, ag, gD, bO, gE, gF, I, gG, gH, gI, gJ, d, n int32
	var o, bP, bQ, gK, gL, bR, J, K, bS, gM, gN, gO, bT, bU, gP, gQ int32
	var gR, gS, L, N, bV, gT, gU, gV, gW, gX, gY, gZ, g0, bW, e, g1 int32
	var bX, g2, g3, bY, bZ, g4, b0, b1, g5, g6, g7, g8, g9, ha, ah, b2 int32
	var hb, b3, b4, b5, hc, ai, hd, he, hf, hg, aj, hh, f, ak, hi, hj int32
	var hk, b6, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy int32
	var hz, hA, v, b7, b8, b9, hB, hC, hD, hE, hF, ca, cb, al, O, hG int32
	var hH, hI, hJ, p, cc, hK, P, hL, hM, hN, hO, hP, hQ, hR, hS, hT int32
	var hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, cd, ce, h6, h7 int32
	var cf, cg, am, Q, h8, h9, ia, ib, q, ch, ic, R, id, ie, h, k int32
	var ci, cj, ig, w, S, ih, g, ck, ii, ij, ik, il, cl, im, in, io int32
	var ip, an, iq, cm, ao, ir, is, it, iu, iv, iw, ix, cn, co, x, iy int32
	var cp, iz, cq, cr, iA, iB int32
	var ap, i, l, iC, cs, ct, iD, cu, cv, cw, iE, iF, iG, iH, iI, iJ float64
	var iK, cx, cy, iL, cz, cA, cB, cC, iM, iN, iO, cD, cE, cF, iP, iQ float64
	var iR, cG, cH, y, z, iS, aq, iT, iU, iV, cI, cJ, cK float64
	_ = gH
	c = 0
	gB = m.G0
	b = gB - 2288
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = c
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
	bN = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if bN != 0 {
		goto J
	}
	gC = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if 1 <= ag {
		goto K
	}
	ae = -2251799813685248
L:
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = int64(uint64(ae)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = base.F64_convert_i32_u(base.I32_wrap_i64(ae))
	an = ag
o:
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = f4
	if an < 2 {
		af = -2251799813685248
		goto p
	}
	iq = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	u = *(*int64)(unsafe.Add(a, uint32(l1+iq)+176))
	if 18444492273895866367 < uint64(u) {
		goto M
	}
	H = 1
	aq = base.F64_reinterpret_i64(u)
q:
	ao = Fn10114(m, gC, 2)
	a = m.M
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	if bH == 0 {
		goto N
	}
	if bH != 7 {
		goto r
	}
	iT = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	if base.I32_trunc_sat_f64_u(iT) != 0 {
		goto r
	}
N:
	Fn10017(m, 42, 96968)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = b + 2288
	return
s:
	*(*int64)(unsafe.Add(a, uint32(l1)+176)) = bK
	*(*float64)(unsafe.Add(a, uint32(l1)+168)) = cI
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = co
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(l1)+184)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(l1)+192)) = gq
	*(*int64)(unsafe.Add(a, uint32(l1)+208)) = bJ
	*(*float64)(unsafe.Add(a, uint32(l1)+200)) = cJ
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(l1)+216)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(l1)+224)) = gs
	*(*int64)(unsafe.Add(a, uint32(l1)+240)) = bL
	*(*float64)(unsafe.Add(a, uint32(l1)+232)) = cK
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(l1)+248)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(l1)+256)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(l1)+272)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(l1)+264)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(l1)+280)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(l1)+288)) = gy
	x = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if x == 0 {
		goto e
	}
	iy = 0
	cp = *(*int32)(unsafe.Add(a, _consts[19]))
	if cp == iy {
		goto e
	}
	if uint32(x) < uint32(cp) {
		goto O
	}
	iz = *(*int32)(unsafe.Add(a, _consts[20]))
	cq = int32(uint32(x) >> 5)
	cr = iz + cq&134217472 + cq&224
	gz = *(*int64)(unsafe.Add(a, uint32(cr)))
	gA = *(*int64)(unsafe.Add(a, uint32(cr)+16))
	if gz&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(x)>>4)))%64))&(gA^-1) == 0 {
		goto e
	}
O:
	iA = *(*int32)(unsafe.Add(a, _consts[21]))
	iB = 1
	*(*uint8)(unsafe.Add(a, uint32(iA+int32(uint32(x)>>9)))) = uint8(iB)
e:
	bM = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bM
	*(*int64)(unsafe.Add(a, uint32(l0))) = bM
	goto d
J:
	cL = *(*int64)(unsafe.Add(a, uint32(l1)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l1)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l1)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l1)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l1)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l1)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	ap = *(*float64)(unsafe.Add(a, uint32(l1)+168))
	i = *(*float64)(unsafe.Add(a, uint32(l1)+200))
	s = *(*int64)(unsafe.Add(a, uint32(l1)+208))
	l = *(*float64)(unsafe.Add(a, uint32(l1)+232))
	t = *(*int64)(unsafe.Add(a, uint32(l1)+240))
	cS = *(*int64)(unsafe.Add(a, uint32(l1)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l1)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l1)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l1)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = cV
	switch bN + -1 {
	case 0:
		goto P
	case 1:
		goto t
	default:
	}
	gF = m.G0
	I = gF - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(I))) = 33554836
	gG = *(*int32)(unsafe.Add(a, _consts[22]))
	gH = Fn9991(m, gG, 33554854, I)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	gD = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	r = *(*int64)(unsafe.Add(a, uint32(l1+gD)+168))
	if !(18444492273895866367 < uint64(r)) {
		*(*int64)(unsafe.Add(a, uint32(b)+2280)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+2272)) = r
		an = ag
		goto o
	}
	if r&4398046511104 == 0 {
		ae = r
		goto L
	}
	bO = b + 2272
	*(*int64)(unsafe.Add(a, uint32(bO)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(bO))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
	gE = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	an = gE
	goto o
f:
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = f2
	co = 2
	bJ = s
	bK = cR
	cI = ap
	cJ = i
	cK = l
	bL = t
	goto s
b:
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 37
	ci = *(*int32)(unsafe.Add(a, uint32(h+k)))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = base.F64_convert_i32_u(ci)
	cj = h + ci
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(cj)+208)))
	iQ = *(*float64)(unsafe.Add(a, uint32(cj)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = iQ
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bn
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fI
	Fn10157(m, b+2272, b+208, 6328, 4438176)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Y
	w = b + 1616
	S = b + 192
	ih = m.G0
	g = ih - 48
	m.G0 = g
	ck = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if ck == 6 {
		goto Q
	}
	if ck != 33 {
		goto R
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(S)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = fK
	Fn8721(m, g+32, g+16)
	a = m.M
	fL = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g))) = fM
	Fn8779(m, w, g)
	a = m.M
u:
	m.G0 = g + 48
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	if 1 < uint64(bo+-1) {
		goto S
	}
	cG = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	cH = float64(0)
	if base.F64_gt(cG, cH)|base.F64_lt(cG, cH) == 1 {
		goto v
	}
w:
	Fn10017(m, 42, 243456)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ef
	Fn9150(m, b+1952, b+1008, b+992, aj)
	a = m.M
	hh = m.ExcPending
	if hh != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	iK = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	ak = f + base.I32_trunc_sat_f64_u(iK)
	hi = *(*int32)(unsafe.Add(a, uint32(ak)))
	if uint32(hi) < 3 {
		goto T
	}
	hj = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if 2 < uint32(hj) {
		goto U
	}
T:
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = aJ
c:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	if 1 < uint64(aL+-1) {
		goto V
	}
	cx = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	cy = float64(0)
	if base.F64_gt(cx, cy)|base.F64_lt(cx, cy) == 1 {
		goto y
	}
	goto f
W:
	Fn10017(m, 42, 96824)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	ea = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = eb
	Fn10015(m, b+1568)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ah = l1 + 64
Y:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = b2
	hb = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if hb == b2 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	d7 = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if d7 == 38 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, _consts[18])) = 1
ab:
	ai = ah
ac:
	d8 = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = d9
	hd = *(*int32)(unsafe.Add(a, _consts[18]))
	he = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if he == 2 {
		goto Y
	}
	aj = hd
	goto x
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = 0
	gI = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if gI != 0 {
		goto X
	}
	gJ = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 37
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	n = base.I32_trunc_sat_f64_u(ap)
	o = d + n
	bP = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = base.F64_convert_i32_u(bP)
	bQ = d + bP
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(bQ)+192)))
	iC = *(*float64)(unsafe.Add(a, uint32(bQ)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = iC
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ar
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cW
	Fn10157(m, b+2096, b+1552, 515552, 4436016)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = A
	as = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = as
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = cY
	Fn9870(m, b+2144, b+1536, b+1520, b+1504)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	Fn9120(m, b+2128, 2)
	a = m.M
	bR = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	J = Fn10049(m, bR, 72)
	a = m.M
	K = d + J
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = J + 16
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = bS
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = c0
	Fn10109(m, J, bS, b+1488)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = base.F64_convert_i32_u(J)
	au = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = au
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = c3
	Fn9309(m, b+2064, b+1472, b+1456)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = c5
	Fn10157(m, b+2272, b+1440, 129664, 4436088)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = T
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = c6
	if 1 < uint64(T+-1) {
		goto ad
	}
	cs = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	ct = float64(0)
	if base.F64_gt(cs, ct)|base.F64_lt(cs, ct) == 1 {
		goto z
	}
g:
	dz = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dA
	Fn10157(m, b+2272, b+1200, 129480, 4436448)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = U
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = dB
	if 1 < uint64(U+-1) {
		goto ae
	}
	cu = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	cv = float64(0)
	if base.F64_gt(cu, cv)|base.F64_lt(cu, cv) == 1 {
		goto A
	}
	h = d
	k = n
	goto b
a:
	return
z:
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = 37
	bT = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_convert_i32_u(bT)
	bU = d + bT
	av = int64(*(*uint8)(unsafe.Add(a, uint32(bU)+32)))
	iD = *(*float64)(unsafe.Add(a, uint32(bU)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = iD
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = av
	db = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = db
	Fn9881(m, b+2048, b+1408, b+1392)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dd
	Fn10157(m, b+2032, b+1376, 6328, 4436160)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aw
	Fn10157(m, b+2000, b+1360, 429912, 4436232)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = df
	Fn9120(m, b+1968, 2)
	a = m.M
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dj
	Fn10157(m, b+1936, b+1344, 129664, 4436304)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	L = Fn10049(m, bR, 72)
	a = m.M
	N = d + L
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = L + 16
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = bV
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dl
	Fn10109(m, L, bV, b+1328)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = base.F64_convert_i32_u(L)
	ay = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ay
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = do
	Fn9309(m, b+1920, b+1312, b+1296)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = du
	Fn9870(m, b+1904, b+1280, b+1264, b+1248)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	gV = *(*int32)(unsafe.Add(a, uint32(b)+2120))
	if gV == 0 {
		goto W
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dy
	Fn9166(m, b+1888, b+1232, 129664, b+1216, 4436376, 1)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	goto g
ad:
	if T == 0 {
		goto g
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = c8
	gO = Fn10003(m, b+1424)
	a = m.M
	if gO == 0 {
		goto g
	}
	goto z
A:
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = t
	if t&4294967167 != 67 {
		goto af
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = dF
ag:
	az = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = aA
	aB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = 4692668073470066688
	Fn10143(m, b+2272, 3, b+1728)
	a = m.M
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dL
	Fn10157(m, b+2080, b+1152, 129480, 4436520)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = i
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = dP
	bW = 5
	Fn9120(m, b+2272, bW)
	a = m.M
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = dR
	cw = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	e = d + base.I32_trunc_sat_f64_u(cw)
	g1 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(g1)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 0
	iE = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = iE
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(dS)
	iF = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = iF
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = i
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(dT)
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(s)
	iG = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = iG
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(dU)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(bW)
	bX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[23])))
	if bX != 0 {
		goto ah
	}
	g2 = Fn10115(m, 519488)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(g2)
	aC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aC
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dX
	Fn9394(m, b+2272, b+1136, 2315832, b+1120)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
ai:
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*uint8)(unsafe.Add(a, uint32(o)+32)) = uint8(aD)
	*(*float64)(unsafe.Add(a, uint32(o)+24)) = cw
	if uint32(base.I32_wrap_i64(aD)) < 3 {
		goto aj
	}
	Fn10056(m, n)
	a = m.M
aj:
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = 37
	bY = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = base.F64_convert_i32_u(bY)
	bZ = d + bY
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(bZ)+160)))
	iH = *(*float64)(unsafe.Add(a, uint32(bZ)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = iH
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aE
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dY
	Fn10157(m, b+2272, b+1104, 484208, 4436592)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 37
	b0 = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_convert_i32_u(b0)
	b1 = d + b0
	dZ = int64(*(*uint8)(unsafe.Add(a, uint32(b1)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = dZ
	iI = *(*float64)(unsafe.Add(a, uint32(b1)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = iI
	g5 = 0
	g6 = *(*int32)(unsafe.Add(a, _consts[16]))
	g7 = Fn10113(m, g6+4596, n)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(g7)
	aH = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aH
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aH
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d4
	Fn9876(m, b+1696, b+1088, b+1072, b+1056, b+1040)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d6
	Fn9115(m, b+1984, b+1024)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = aI
	ha = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if ha != 2 {
		aj = g5
		goto x
	}
	goto t
ae:
	if U == 0 {
		h = d
		k = n
		goto b
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dD
	gY = Fn10003(m, b+1184)
	a = m.M
	if gY == 0 {
		h = d
		k = n
		goto b
	}
	goto A
af:
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dH
	Fn9072(m, b+1776, b+1168)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	goto ag
ah:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(bX)
	goto ai
Z:
	hc = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = hc
	goto ab
aa:
	iJ = *(*float64)(unsafe.Add(a, uint32(ah)))
	b3 = base.I32_trunc_sat_f64_u(iJ)
	if b3 != 0 {
		goto ak
	}
	b4 = 2
al:
	*(*int32)(unsafe.Add(a, _consts[18])) = b4
	if b3 != 0 {
		goto am
	}
	b5 = l1 + 48
an:
	ai = b5
	goto ac
ak:
	b4 = 1
	goto al
am:
	b5 = ah
	goto an
U:
	hk = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	j = *(*int64)(unsafe.Add(a, uint32(f+hk)+16))
	if j == 0 {
		aK = 0
		*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aK
		*(*int64)(unsafe.Add(a, uint32(b)+1664)) = aK
		goto c
	}
	if !(18444492273895866367 < uint64(j)) {
		*(*int64)(unsafe.Add(a, uint32(b)+1672)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+1664)) = j
		goto c
	}
	if j&4398046511104 != 0 {
		b6 = b + 1664
		*(*int64)(unsafe.Add(a, uint32(b6)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(b6))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1664)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto c
y:
	if aj != 2 {
		goto ao
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ej
	goto d
V:
	if aL == 0 {
		goto f
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = eh
	hl = Fn10003(m, b+976)
	a = m.M
	if hl == 0 {
		goto f
	}
	goto y
ao:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = aN
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aM
	Fn10157(m, b+2272, b+960, 468256, 4436808)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = aO
	em = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = en
	Fn10157(m, b+2272, b+944, 468256, 4436880)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = aR
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = aQ
	Fn3093(m, b+2032, b+928, b+912)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	hp = *(*int32)(unsafe.Add(a, uint32(b)+2120))
	if hp == 0 {
		goto ap
	}
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = et
	Fn9166(m, b+2016, b+896, 468256, b+880, 4436952, 1)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ex
	Fn10157(m, b+2272, b+864, 484944, 4437024)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = aS
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ez
	Fn10157(m, b+2272, b+848, 484944, 4437096)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = aV
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aU
	Fn3093(m, b+2032, b+832, b+816)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	hu = *(*int32)(unsafe.Add(a, uint32(b)+2120))
	if hu == 0 {
		goto aq
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = eF
	Fn9166(m, b+2272, b+800, 484944, b+784, 4437168, 1)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = eL
	Fn10157(m, b+2272, b+768, 484920, 4437240)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = aW
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = eN
	Fn10157(m, b+2272, b+752, 484920, 4437312)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = aZ
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aY
	Fn3093(m, b+2032, b+736, b+720)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	hz = *(*int32)(unsafe.Add(a, uint32(b)+2120))
	if hz == 0 {
		goto ar
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = eT
	Fn9166(m, b+2272, b+704, 484920, b+688, 4437384, 1)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = 37
	v = base.I32_trunc_sat_f64_u(ap)
	b7 = f + v
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_convert_i32_u(b8)
	b9 = f + b8
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(b9)+32)))
	iL = *(*float64)(unsafe.Add(a, uint32(b9)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = iL
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a0
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = eY
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = D
	Fn9881(m, b+2272, b+672, b+656)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a1
	Fn10157(m, b+2272, b+640, 6328, 4437456)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a3
	Fn10157(m, b+2272, b+624, 434672, 4437528)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = V
	Fn10157(m, b+2272, b+608, 221328, 4437600)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = a5
	hF = 2
	ca = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(ca<<1)+uint32(_consts[24]))))
	al = ca * 12
	O = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[25])))
	hG = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[26])))
	if uint32(hG) <= uint32(O) {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[25]))) = O + cb
	hH = *(*int32)(unsafe.Add(a, _consts[27]))
	hI = 72
	*(*uint8)(unsafe.Add(a, uint32(hH+int32(uint32(O)>>4)))) = uint8(hI)
	p = O
at:
	cc = 0
	hK = *(*int32)(unsafe.Add(a, _consts[0]))
	P = hK + p
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = cc
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = hF
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = p + 16
	*(*int32)(unsafe.Add(a, uint32(P))) = cc
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = e0
	Fn10157(m, b+2272, b+592, 129664, 4437672)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = E
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = E
	if 1 < uint64(E+-1) {
		goto au
	}
	cz = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	cA = float64(0)
	if base.F64_gt(cz, cA)|base.F64_lt(cz, cA) != 1 {
		goto h
	}
B:
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e4
	Fn10112(m, p, 0, b+560)
	a = m.M
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = e6
	Fn10157(m, b+2272, b+544, 129664, 4437744)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = F
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = F
	if 1 < uint64(F+-1) {
		goto av
	}
	cB = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	cC = float64(0)
	if base.F64_gt(cB, cC)|base.F64_lt(cB, cC) != 1 {
		goto i
	}
C:
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fa
	Fn10112(m, p, 1, b+512)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_u(p)
	bd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bd
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ff
	Fn9870(m, b+1856, b+496, b+480, b+464)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+2120))
	if hQ == 0 {
		goto aw
	}
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fj
	Fn9166(m, b+2272, b+448, 129664, b+432, 4437816, 1)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fl
	Fn10157(m, b+2112, b+416, 485000, 4437888)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	hT = *(*int32)(unsafe.Add(a, uint32(b)+2120))
	if hT != 72 {
		goto ax
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = 1
	iM = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	hU = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(iM))))
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_convert_i32_u(hU)
ay:
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = 0
	be = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = be
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	if fq != be {
		goto az
	}
	iN = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	if base.F64_gt(iN, float64(0)) != 0 {
		goto D
	}
	h = f
	k = v
	goto b
j:
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = 37
	cd = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = base.F64_convert_i32_u(cd)
	ce = f + cd
	bh = int64(*(*uint8)(unsafe.Add(a, uint32(ce)+128)))
	iP = *(*float64)(unsafe.Add(a, uint32(ce)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = iP
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bh
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fA
	Fn10157(m, b+2272, b+336, 484776, 4438032)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bi
	h7 = 2
	cf = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(cf<<1)+uint32(_consts[24]))))
	am = cf * 12
	Q = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[25])))
	h8 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[26])))
	if uint32(h8) <= uint32(Q) {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[25]))) = Q + cg
	h9 = *(*int32)(unsafe.Add(a, _consts[27]))
	ia = 72
	*(*uint8)(unsafe.Add(a, uint32(h9+int32(uint32(Q)>>4)))) = uint8(ia)
	q = Q
aB:
	ch = 0
	ic = *(*int32)(unsafe.Add(a, _consts[0]))
	R = ic + q
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ch
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = h7
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = q + 16
	*(*int32)(unsafe.Add(a, uint32(R))) = ch
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fC
	Fn10109(m, q, 0, b+320)
	a = m.M
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fE
	Fn10157(m, b+2272, b+304, 485000, 4438104)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bk
	Fn10112(m, q, 1, b+288)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_u(q)
	bm = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bm
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bm
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fH
	Fn9870(m, b+2176, b+272, b+256, b+240)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	h = f
	k = v
	goto b
aw:
	Fn10017(m, 42, 96824)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn10017(m, 42, 96824)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	Fn10017(m, 42, 96824)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Fn10017(m, 42, 96824)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
as:
	hJ = Fn10019(m, cb, 72)
	a = m.M
	p = hJ
	goto at
h:
	Fn9120(m, b+2272, 2)
	a = m.M
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = a8
	goto B
au:
	if E == 0 {
		goto h
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e2
	hM = Fn10003(m, b+576)
	a = m.M
	if hM != 0 {
		goto B
	}
	goto h
i:
	Fn9120(m, b+2272, 2)
	a = m.M
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bb
	goto C
av:
	if F == 0 {
		goto i
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e8
	hO = Fn10003(m, b+528)
	a = m.M
	if hO != 0 {
		goto C
	}
	goto i
ax:
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fn
	Fn9872(m, b+2272, b+400)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = fp
	goto ay
D:
	hY = *(*int32)(unsafe.Add(a, uint32(b)+2184))
	if hY != 72 {
		goto aC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 1
	iO = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	hZ = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(iO))))
	cD = base.F64_convert_i32_u(hZ)
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = cD
	cF = cD
aD:
	if base.F64_eq(cF, float64(0)) != 0 {
		goto E
	}
	goto j
az:
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fu
	hW = Fn10149(m, b+384, b+368)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	if hW != 1 {
		h = f
		k = v
		goto b
	}
	goto D
E:
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fz
	Fn10157(m, b+2272, b+224, 485000, 4437960)
	a = m.M
	h1 = m.ExcPending
	if h1 != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bf
	h = f
	k = v
	goto b
aE:
	if base.I32_wrap_i64(X) != 1 {
		goto j
	}
	if base.I32_trunc_sat_f64_u(cE) != 0 {
		goto j
	}
	goto E
aC:
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fw
	Fn9872(m, b+2272, b+352)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = X
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = fx
	cE = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	if X != 1 {
		goto aE
	}
	cF = cE
	goto aD
aA:
	ib = Fn10019(m, cg, 72)
	a = m.M
	q = ib
	goto aB
Q:
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 2
	ii = *(*int32)(unsafe.Add(a, _consts[0]))
	iR = *(*float64)(unsafe.Add(a, uint32(S)))
	ij = *(*int32)(unsafe.Add(a, uint32(ii+base.I32_trunc_sat_f64_u(iR))))
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(ij)+uint32(_consts[28]))))
	*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_convert_i32_u(int32(uint32(ik)>>4) & 1)
	goto u
R:
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(w))) = 0
	goto u
v:
	cl = b + 2272
	Fn9120(m, cl, 4)
	a = m.M
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fS
	Fn10157(m, cl, b+160, 376, 4438248)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = bq
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fU
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bp
	Fn9306(m, b+2272, b+144, b+128)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	br = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	bs = br + -1
	if 3 < uint64(bs) {
		goto k
	}
	switch base.I32_wrap_i64(bs) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto aF
	}
	bt = base.I64_reinterpret_f64(y)
	if 18444492273895866367 < uint64(bt) {
		goto aG
	}
	bu = bt
aH:
	aa = bu
F:
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aa
	bv = s + -1
	if 3 < uint64(bv) {
		goto l
	}
	switch base.I32_wrap_i64(bv) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto aI
	}
	bw = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(bw) {
		goto aJ
	}
	bx = bw
aK:
	ab = bx
G:
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ab
	by = t + -1
	if 3 < uint64(by) {
		goto m
	}
	switch base.I32_wrap_i64(by) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto aL
	}
	bz = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(bz) {
		goto aM
	}
	bA = bz
aN:
	ac = bA
H:
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ac
	z = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	bC = bB + -1
	if 3 < uint64(bC) {
		goto n
	}
	switch base.I32_wrap_i64(bC) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto aO
	}
	bD = base.I64_reinterpret_f64(z)
	if 18444492273895866367 < uint64(bD) {
		goto aP
	}
	bE = bD
aQ:
	ad = bE
I:
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ad
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bG
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bG
	Fn9895(m, l0, b+112, b+96, b+80, 4, b+1584)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	goto d
S:
	if bo == 0 {
		goto w
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fO
	il = Fn10003(m, b+176)
	a = m.M
	if il == 0 {
		goto w
	}
	goto v
k:
	aa = br<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(y)) | -2251799813685248
	goto F
aF:
	if base.F64_ge(y, float64(0)) == 0 {
		goto aR
	}
	if base.F64_lt(y, float64(4.294967296e+09)) != 0 {
		goto k
	}
aR:
	fV = Fn9997(m, y)
	a = m.M
	aa = fV
	goto F
aG:
	bu = 9221120237041090560
	goto aH
l:
	ab = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto G
aI:
	if base.F64_ge(i, float64(0)) == 0 {
		goto aS
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto l
	}
aS:
	fW = Fn9997(m, i)
	a = m.M
	ab = fW
	goto G
aJ:
	bx = 9221120237041090560
	goto aK
m:
	ac = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto H
aL:
	if base.F64_ge(l, float64(0)) == 0 {
		goto aT
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto m
	}
aT:
	fX = Fn9997(m, l)
	a = m.M
	ac = fX
	goto H
aM:
	bA = 9221120237041090560
	goto aN
n:
	ad = bB<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(z)) | -2251799813685248
	goto I
aO:
	if base.F64_ge(z, float64(0)) == 0 {
		goto aU
	}
	if base.F64_lt(z, float64(4.294967296e+09)) != 0 {
		goto n
	}
aU:
	fY = Fn9997(m, z)
	a = m.M
	ad = fY
	goto I
aP:
	bE = 9221120237041090560
	goto aQ
p:
	H = int64(uint64(af)>>43) & 255
	aq = base.F64_convert_i32_u(base.I32_wrap_i64(af))
	goto q
M:
	if u&4398046511104 == 0 {
		af = u
		goto p
	}
	cm = b + 2272
	*(*int64)(unsafe.Add(a, uint32(cm)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(cm))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	iS = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	H = f5
	aq = iS
	goto q
r:
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f7
	Fn10157(m, b+2224, b+64, 3152, 4435656)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gb
	Fn10157(m, b+2272, b+48, 149184, 4435728)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	iU = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	Fn10157(m, b+2192, b+32, 504008, 4435800)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gi
	Fn10157(m, b+2272, b+16, 503584, 4435872)
	a = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b))) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	iV = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	Fn10157(m, b+2160, b, 485000, 4435944)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = gn
	ix = *(*int32)(unsafe.Add(a, _consts[0]))
	cn = ix + ao
	*(*uint8)(unsafe.Add(a, uint32(cn)+16)) = uint8(H)
	*(*float64)(unsafe.Add(a, uint32(cn)+8)) = aq
	if uint32(base.I32_wrap_i64(H)) < 3 {
		goto aV
	}
	Fn10056(m, ao)
	a = m.M
aV:
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = bI
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = bI
	co = 1
	bJ = ge
	bK = 37
	cI = base.F64_convert_i32_u(ao)
	cJ = iU
	cK = iV
	bL = gl
	goto s
}
func Fn4600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var bk, b, bl, bm, l, i, c, L, N, n, s, bn, e, O, bo, bp int32
	var bq, br, bs, bt, bu, P, Q, o, t, bv, f, R, bw, bx, by, bz int32
	var S, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, T, U, p, u int32
	var bL, g, V, bM, bN, bO, bP, W, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, X, Y, j, Z, v int32
	var b9, ca, cb, aa, cc, cd, ce, cf, cg, ch, ci, w, cj, ck, cl, cm int32
	var cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var d, ab, cw, cx, cy, cz, cA, ac, cB, cC, cD, cE, cF, cG, cH, cI int64
	var ad, ae, af, ag, cJ, x, ah, ai, aj, ak, cK, y, al, am, cL, cM int64
	var an, cN, cO, cP, cQ, cR, ao, cS, cT, cU, cV, cW, cX, ap, aq, cY int64
	var cZ, ar, as, c0, c1, at, z, c2, c3, au, c4, c5, c6, c7, c8, c9 int64
	var A, B, av, da, db, dc, dd, de, df, dg, aw, ax, ay, dh, di, dj int64
	var az, dk, dl, dm, dn, do, dp, dq, aA, dr, ds, dt, du, dv, dw, dx int64
	var dy, dz, aB, dA, dB, dC, dD, dE, aC, dF, dG, dH, dI, dJ, dK, aD int64
	var aE, dL, dM, aF, aG, dN, dO, aH, dP, dQ, aI, dR, dS, dT, dU, dV int64
	var dW, C, D, aJ, dX, dY, dZ, d0, d1, d2, d3, d4, d5, E, F, aK int64
	var d6, d7, d8, d9, ea, aL, eb, ec, ed, ee, ef, eg, eh, aM, ei, ej int64
	var ek, el, em, en, eo, ep, eq, er, es, aN, et, eu, ev, ew, ex, ey int64
	var ez, eA, eB, eC, eD, eE, eF, aO, eG, k, eH, eI, eJ, eK, eL, eM int64
	var eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, aP, aQ, eZ, aR int64
	var e0, e1, e2, aS, aT, e3, e4, e5, e6, e7, e8, e9, aU, fa, fb, fc int64
	var fd, fe, ff, G, H, aV, fg, fh, fi, fj, fk, fl, fm, fn, fo, I int64
	var J, aW, fp, fq, fr, fs, ft, aX, fu, fv, fw, fx, fy, fz, fA, aY int64
	var fB, fC, fD, fE, fF, fG, fH, fI, fJ, aZ, a0, fK, fL int64
	var fM, fN, a1, a2, q, r, fO, fP, a3, a4, fQ, a5, a6, fR, fS, fT float64
	var a7, a8, fU, fV, fW, a9, ba, fX, bb, bc, fY, fZ, f0, bd, be, f1 float64
	var h, f2, f3, f4, f5, f6, K, bf, bg, bh, f7, f8, f9, bi, bj, ga float64
	bk = m.G0
	b = bk - 3728
	m.G0 = b
	if 33030144 <= uint32(b+1664) {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(bl-(b+1664)) < 131073 {
		goto i
	}
	Fn8678(m, b+1664)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
i:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = d
	l = Fn10114(m, l1, 1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 37
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + i
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(L)
	N = i + L
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(N)+368)))
	fM = *(*float64)(unsafe.Add(a, uint32(N)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = fM
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ab
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cw
	n = b + 1520
	s = b + 1360
	bn = m.G0
	e = bn - 48
	m.G0 = e
	O = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if O == 6 {
		goto K
	}
	if O != 33 {
		goto L
	}
	cx = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cy
	Fn8721(m, e+32, e+16)
	a = m.M
	cz = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = cA
	Fn8779(m, n, e)
	a = m.M
j:
	m.G0 = e + 48
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	if 1 < uint64(ac+-1) {
		goto M
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	a2 = float64(0)
	if base.F64_gt(a1, a2)|base.F64_lt(a1, a2) == 1 {
		goto k
	}
l:
	Fn10017(m, 42, 243456)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
K:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	bo = *(*int32)(unsafe.Add(a, _consts[0]))
	fN = *(*float64)(unsafe.Add(a, uint32(s)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo+base.I32_trunc_sat_f64_u(fN))))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+uint32(_consts[28]))))
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(int32(uint32(bq)>>4) & 1)
	goto j
L:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	goto j
k:
	Fn9120(m, b+1616, 8)
	a = m.M
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cE
	Fn10157(m, b+1600, b+1328, 376, 4236072)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cI
	Fn9306(m, b+3712, b+1312, b+1296)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	q = *(*float64)(unsafe.Add(a, uint32(l4)))
	ad = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ae = ad + -1
	if 3 < uint64(ae) {
		goto d
	}
	switch base.I32_wrap_i64(ae) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto N
	}
	af = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(af) {
		goto O
	}
	ag = af
P:
	x = ag
m:
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = x
	r = *(*float64)(unsafe.Add(a, uint32(l5)))
	ah = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ai = ah + -1
	if 3 < uint64(ai) {
		goto e
	}
	switch base.I32_wrap_i64(ai) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto Q
	}
	aj = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(aj) {
		goto R
	}
	ak = aj
S:
	y = ak
n:
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = y
	al = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = am
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = am
	Fn9895(m, l4, b+1280, b+1264, b+1248, 2, b+1504)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 37
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(P)
	Q = i + P
	an = int64(*(*uint8)(unsafe.Add(a, uint32(Q)+64)))
	fO = *(*float64)(unsafe.Add(a, uint32(Q)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = fO
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = an
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cN
	o = b + 1488
	t = b + 1232
	bv = m.G0
	f = bv - 48
	m.G0 = f
	R = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if R == 6 {
		goto T
	}
	if R != 33 {
		goto U
	}
	cO = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cP
	Fn8721(m, f+32, f+16)
	a = m.M
	cQ = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f))) = cR
	Fn8779(m, o, f)
	a = m.M
o:
	m.G0 = f + 48
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	if 1 < uint64(ao+-1) {
		goto V
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	a4 = float64(0)
	if base.F64_gt(a3, a4)|base.F64_lt(a3, a4) == 1 {
		goto p
	}
q:
	Fn10017(m, 42, 243456)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	if ac == 0 {
		goto l
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cC
	br = Fn10003(m, b+1344)
	a = m.M
	if br == 0 {
		goto l
	}
	goto k
d:
	x = ad<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto m
N:
	if base.F64_ge(q, float64(0)) == 0 {
		goto W
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto d
	}
W:
	cJ = Fn9997(m, q)
	a = m.M
	x = cJ
	goto m
O:
	ag = 9221120237041090560
	goto P
e:
	y = ah<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
	goto n
Q:
	if base.F64_ge(r, float64(0)) == 0 {
		goto X
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto e
	}
X:
	cK = Fn9997(m, r)
	a = m.M
	y = cK
	goto n
R:
	ak = 9221120237041090560
	goto S
T:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	bw = *(*int32)(unsafe.Add(a, _consts[0]))
	fP = *(*float64)(unsafe.Add(a, uint32(t)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw+base.I32_trunc_sat_f64_u(fP))))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+uint32(_consts[28]))))
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_convert_i32_u(int32(uint32(by)>>4) & 1)
	goto o
U:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
	goto o
p:
	S = b + 3712
	Fn9120(m, S, 8)
	a = m.M
	cU = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cX
	Fn10157(m, S, b+1200, 376, 4236144)
	a = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aq
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ap
	Fn9306(m, b+3712, b+1184, b+1168)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = -536561673885312
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = as
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = as
	Fn9895(m, b+3712, b+1152, b+1136, b+1120, 1, b+1480)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	fQ = *(*float64)(unsafe.Add(a, uint32(b)+3712))
	at = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(at)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = fQ
	if uint32(base.I32_wrap_i64(at)) < 3 {
		goto Y
	}
	Fn10056(m, l)
	a = m.M
Y:
	z = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	if z != 9 {
		goto Z
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c3
	Fn8778(m, b+1464, b+1040)
	a = m.M
	au = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	if 1 < uint64(au+-1) {
		goto aa
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+1464))
	a6 = float64(0)
	if base.F64_gt(a5, a6)|base.F64_lt(a5, a6) == 1 {
		goto r
	}
s:
	az = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = az
	fT = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = fT
	dk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = az
	Fn8800(m, b+3712, b+944, b+928)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = do
ab:
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = dq
ac:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if 1 < uint64(aA+-1) {
		goto ad
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	a8 = float64(0)
	if base.F64_gt(a7, a8)|base.F64_lt(a7, a8) == 1 {
		goto t
	}
u:
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 37
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(T)
	U = i + T
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(U)+64)))
	fV = *(*float64)(unsafe.Add(a, uint32(U)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aB
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dA
	p = b + 1448
	u = b + 864
	bL = m.G0
	g = bL - 48
	m.G0 = g
	V = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if V == 6 {
		goto ae
	}
	if V != 33 {
		goto af
	}
	dB = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = dC
	Fn8721(m, g+32, g+16)
	a = m.M
	dD = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g))) = dE
	Fn8779(m, p, g)
	a = m.M
v:
	m.G0 = g + 48
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	if 1 < uint64(aC+-1) {
		goto ag
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+1448))
	ba = float64(0)
	if base.F64_gt(a9, ba)|base.F64_lt(a9, ba) == 1 {
		goto w
	}
x:
	Fn10017(m, 42, 243456)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	if ao == 0 {
		goto q
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cT
	bz = Fn10003(m, b+1216)
	a = m.M
	if bz == 0 {
		goto q
	}
	goto p
Z:
	dd = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dg
	Fn10157(m, b+1568, b+1104, 97168, 6241056)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ax
	fS = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ay = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ay
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = fS
	dh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ay
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dj
	Fn9870(m, b+1648, b+1088, b+1072, b+1056)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	goto ac
r:
	c6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c9
	Fn10157(m, b+3712, b+1008, 97168, 4236216)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = B
	av = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	fR = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = fR
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = av
	da = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = av
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dc
	Fn9870(m, b+1632, b+992, b+976, b+960)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	goto ab
aa:
	if au == 0 {
		goto s
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c5
	bD = Fn10003(m, b+1024)
	a = m.M
	if bD == 0 {
		goto s
	}
	goto r
b:
	m.G0 = b + 3728
	return
t:
	dt = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dt
	fU = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = fU
	bK = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bK == 0 {
		goto ah
	}
	du = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dx
	Fn10004(m, l0, b+896, b+880)
	a = m.M
	goto b
ad:
	if aA == 0 {
		goto u
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ds
	bJ = Fn10003(m, b+912)
	a = m.M
	if bJ == 0 {
		goto u
	}
	goto t
ah:
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dz
	goto b
ae:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	bM = *(*int32)(unsafe.Add(a, _consts[0]))
	fW = *(*float64)(unsafe.Add(a, uint32(u)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM+base.I32_trunc_sat_f64_u(fW))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+uint32(_consts[28]))))
	*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_convert_i32_u(int32(uint32(bO)>>4) & 1)
	goto v
af:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	goto v
w:
	W = b + 3712
	Fn9120(m, W, 8)
	a = m.M
	dH = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dK
	Fn10157(m, W, b+832, 376, 4236288)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aE
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aD
	Fn9306(m, b+3712, b+816, b+800)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = -536561673885296
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aG
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aG
	Fn9895(m, b+1584, b+784, b+768, b+752, 1, b+1440)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	fX = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = fX
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aH)
	if uint32(base.I32_wrap_i64(aH)) < 3 {
		goto ai
	}
	Fn10056(m, l)
	a = m.M
ai:
	if z != 9 {
		goto aj
	}
	dP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dQ
	Fn8778(m, b+1424, b+672)
	a = m.M
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	if 1 < uint64(aI+-1) {
		goto ak
	}
	bb = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	bc = float64(0)
	if base.F64_gt(bb, bc)|base.F64_lt(bb, bc) == 1 {
		goto y
	}
z:
	aL = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aL
	f0 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = f0
	eb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aL
	Fn8800(m, b+3712, b+576, b+560)
	a = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ef
al:
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = eh
am:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if 1 < uint64(aM+-1) {
		goto an
	}
	bd = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	be = float64(0)
	if base.F64_gt(bd, be)|base.F64_lt(bd, be) == 1 {
		goto A
	}
B:
	b1 = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(b1)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	Fn10056(m, l)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, _consts[16]))
	h = float64(0)
ao:
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = h
	er = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = es
	Fn10157(m, b+3712, b+496, 3128, 4236432)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = aN
	et = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = et
	if base.I32_wrap_i64(aN) != 72 {
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 1
	f2 = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	b4 = *(*int32)(unsafe.Add(a, uint32(i+base.I32_trunc_sat_f64_u(f2))))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(b4)
aq:
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if ey != 1 {
		goto C
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	if ez != 1 {
		goto C
	}
	f3 = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	f4 = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	if base.F64_lt(f3, f4) != 0 {
		goto D
	}
ar:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	K = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3712)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = base.I64_extend_i32_u(w) & 255
	if 1 < uint32((w+-1)&255) {
		goto as
	}
	bf = float64(0)
	if base.F64_gt(K, bf)|base.F64_lt(K, bf) == 1 {
		goto E
	}
c:
	cs = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cs == 0 {
		goto at
	}
	aZ = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aZ
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aZ
	fK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fL
	Fn10004(m, l0, b+176, b+160)
	a = m.M
	goto b
ag:
	if aC == 0 {
		goto x
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dG
	bP = Fn10003(m, b+848)
	a = m.M
	if bP == 0 {
		goto x
	}
	goto w
aj:
	d2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d5
	Fn10157(m, b+3712, b+736, 97168, 6241128)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = E
	fZ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = fZ
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = E
	d6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aK
	Fn9870(m, b+3712, b+720, b+704, b+688)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ea
	goto am
y:
	dT = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dW
	Fn10157(m, b+3712, b+640, 97168, 4236360)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = C
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	fY = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = C
	dX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aJ
	Fn9870(m, b+3712, b+624, b+608, b+592)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = d1
	goto al
ak:
	if aI == 0 {
		goto z
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dS
	bT = Fn10003(m, b+656)
	a = m.M
	if bT == 0 {
		goto z
	}
	goto y
A:
	ek = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ek
	f1 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = f1
	b0 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if b0 == 0 {
		goto au
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eo
	Fn10004(m, l0, b+528, b+512)
	a = m.M
	goto b
an:
	if aM == 0 {
		goto B
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ej
	bZ = Fn10003(m, b+544)
	a = m.M
	if bZ == 0 {
		goto B
	}
	goto A
au:
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eq
	goto b
av:
	Fn10017(m, 42, 97192)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ev
	Fn9872(m, b+3712, b+480)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ex
	goto aq
D:
	eE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eF
	Fn10157(m, b+3712, b+144, 3128, 4236504)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aO
	eG = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = h
	X = base.I32_wrap_i64(aO)
	if X != 72 {
		goto aw
	}
	if base.F64_gt(h, float64(-1)) == 0 {
		goto F
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto F
	}
	j = base.I32_trunc_sat_f64_u(h)
ax:
	if 2147483646 < uint32(j) {
		goto G
	}
	if base.F64_ne(h, base.F64_convert_i32_u(j)) != 0 {
		goto G
	}
	f5 = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	Z = base.I32_trunc_sat_f64_u(f5)
	v = i + Z
	b9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(b9) <= uint32(j) {
		goto f
	}
	ca = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(ca) <= uint32(j) {
		goto f
	}
	cb = *(*int32)(unsafe.Add(a, uint32(v)+4))
	k = *(*int64)(unsafe.Add(a, uint32(i+cb+j<<3)))
	if k == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(k) {
		goto ay
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = k
g:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aQ
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = eZ
	if base.I32_wrap_i64(aQ) != 0 {
		goto az
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(Z)
	aR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aR
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e0
	Fn9424(m, b+1552, b+32, j)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
az:
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = e2
h:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	if aS == 0 {
		goto H
	}
	if aS != 7 {
		goto aA
	}
	f6 = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	if base.I32_trunc_sat_f64_u(f6) == 0 {
		goto H
	}
aA:
	cg = Fn10113(m, b2+3851, l)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(cg)
	aT = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aT
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b))) = e5
	Fn9892(m, b+3712, b+16, b)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	h = base.F64_add(h, float64(1))
	goto ao
C:
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eD
	b6 = Fn10149(m, b+464, b+448)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	if b6 != -1 {
		goto ar
	}
	goto D
f:
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = aP
	goto g
aw:
	if X&-129 != 67 {
		goto aB
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eQ
	Fn9060(m, b+3712, b+96, b+80)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = eS
	goto h
F:
	if base.F64_gt(h, float64(0)) != 0 {
		goto aC
	}
	Y = 0
aD:
	j = Y
	goto ax
aC:
	Y = -1
	goto aD
G:
	eH = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eK
	Fn9878(m, b+3712, b+64, b+48)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = eM
	goto h
ay:
	if k&4398046511104 != 0 {
		aa = b + 3712
		*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aa))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3712)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto g
aB:
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eW
	Fn9878(m, b+3712, b+128, b+112)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = eY
	goto h
H:
	goto av
E:
	if z != 9 {
		goto aE
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e9
	Fn8778(m, b+1392, b+352)
	a = m.M
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	if 1 < uint64(aU+-1) {
		goto aF
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	bh = float64(0)
	if base.F64_gt(bg, bh)|base.F64_lt(bg, bh) == 1 {
		goto I
	}
J:
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aX
	f9 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = f9
	fu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aX
	Fn8800(m, b+3712, b+256, b+240)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fy
aG:
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = fA
aH:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if 1 < uint64(aY+-1) {
		goto aI
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	bj = float64(0)
	if base.F64_gt(bi, bj)|base.F64_lt(bi, bj) != 1 {
		goto c
	}
aJ:
	fD = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = fD
	ga = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = ga
	cr = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cr == 0 {
		goto aK
	}
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fH
	Fn10004(m, l0, b+208, b+192)
	a = m.M
	goto b
as:
	if w&255 == 0 {
		goto c
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e7
	cj = Fn10003(m, b+432)
	a = m.M
	if cj == 0 {
		goto c
	}
	goto E
aE:
	fl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fo
	Fn10157(m, b+3712, b+416, 97168, 6241272)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = I
	f8 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = f8
	aW = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = I
	fp = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aW
	Fn9870(m, b+3712, b+400, b+384, b+368)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ft
	goto aH
I:
	fc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ff
	Fn10157(m, b+3712, b+320, 97168, 4237440)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = G
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	f7 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = G
	fg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aV
	Fn9870(m, b+3712, b+304, b+288, b+272)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fk
	goto aG
aF:
	if aU == 0 {
		goto J
	}
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = fb
	ck = Fn10003(m, b+336)
	a = m.M
	if ck == 0 {
		goto J
	}
	goto I
aI:
	if aY == 0 {
		goto c
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fC
	cq = Fn10003(m, b+224)
	a = m.M
	if cq == 0 {
		goto c
	}
	goto aJ
aK:
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fJ
	goto b
at:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
}
func Fn5883(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cQ, b, cR, cS, d, J, f, cT, cU, cV, cW, cX, cY, cZ, c0, c1 int32
	var c2, c3, c4, ah, ai, c5, c6, c7, c8, c9, da, db, aj, ak, K, h int32
	var al, dc, dd, de, L, df, dg, dh, am, di, dj, dk, A, k, dl, an int32
	var ao, N, dm, dn, do, dp, dq, dr, ds, dt, ap, O, du, dv, dw, dx int32
	var dy, dz, aq, dA, dB, dC, dD, dE, dF, ar, as, dG, P, at, au, av int32
	var aw, j, dH, dI, ax, dJ, dK, ay, l, dL, dM, az, dN, dO, dP, aA int32
	var aB, aC, aD, aE, dQ, dR, aF, dS, dT, dU, dV, dW, w, B, dX, g int32
	var aG, dY, dZ, d0, d1, d2, d3, d4, aH, d5, Q, R, aI, S, i, aJ int32
	var d6, d7, d8, d9, ea, eb, aK, aL, ec, ed, ee, ef, eg, aM, T, e int32
	var aN, eh, ei, ej, U, ek, el, em, aO, aP, en, eo, ep, x, v, aQ int32
	var eq, V, aR, er, es, et, eu, ev, ew, y, C, ex, aS, aT, ey, ez int32
	var eA, eB int32
	var c, eC, eD, eE, eF, eG, eH, eI, eJ, aU, eK, eL, eM, eN, eO, eP int64
	var eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5 int64
	var e6, e7, e8, e9, aV, fa, fb, fc, aW, fd, fe, ff, aX, aY, aZ, a0 int64
	var a1, fg, fh, fi, fj, fk, fl, fm, fn, fo, a2, a3, fp, a4, fq, fr int64
	var a5, a6, a7, n, fs, ft, fu, fv, o, a8, a9, fw, fx, fy, fz, fA int64
	var ba, bb, bc, fB, bd, fC, be, W, X, bf, fD, fE, bg, bh, Y, bi int64
	var D, p, Z, bj, fF, fG, bk, bl, bm, fH, fI, fJ, fK, fL, fM, fN int64
	var fO, fP, fQ, fR, fS, bn, bo, fT, bp, fU, fV, fW, aa, bq, br, q int64
	var bs, bt, fX, fY, fZ, f0, bu, bv, f1, f2, f3, f4, bw, bx, f5, by int64
	var f6, f7, f8, f9, ga, bz, gb, gc, gd, ge, gf, gg, ab, gh, gi, gj int64
	var bA, bB, gk, gl, bC, gm, gn, gp, bD, bE, gq, gr, gs, gt, gu, bF int64
	var gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, bG, bH int64
	var bI, gJ, bJ, bK, ac, ad, gK, gL, gM, gN, E, gO, gP, gQ, gR, gS int64
	var gT, gU, gV, gW, gX, gY, gZ, bL, g0, g1, g2, g3, bM, bN, g4, g5 int64
	var bO, bP, bQ, bR, g6, ae, bS, bT, g7, g8, bU, bV, g9, bW, ha, hb int64
	var bX, bY, hc, bZ, r, hd, he, s, b0, b1, hf, hg, hh, hi, hj, hk int64
	var hl, b2, b3, hm, hn, b4, b5, ho, b6, hp, hq, b7, b8, hr, F, t int64
	var hs, ht, hu, hv, u, b9, ca, hw, hx, hy, hz, hA, cb, cc, hB, cd int64
	var hC, hD, hE, ce, G, hF, hG, cf, cg, ch, hH, hI, hJ, ci, hK, hL int64
	var hM, hN, cj, ck, hO, hP, cl, cm, hQ, cn, hR, co, cp, cq, cr, cs int64
	var ct, hS, cu, cv, H, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3 int64
	var h4, af, h5, h6, cw, cx, h7, cy, h8, h9, cz, cA, cB, ia, ib, cC float64
	var cD, ic, cE, id, ie, cF, ig, cG, cH, z, ih, ii, ij, cI, cJ, cK float64
	var ik, il, I, im, cL, cM, in, cN, ag, cO, cP, io float64
	cQ = m.G0
	b = cQ - 4608
	m.G0 = b
	if 33030144 <= uint32(b+2544) {
		goto C
	}
	cR = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(cR-(b+2544)) < 131073 {
		goto C
	}
	Fn8678(m, b+2544)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
C:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = c
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	J = Fn10114(m, l1, 1)
	a = m.M
	f = d + J
	cT = *(*int32)(unsafe.Add(a, uint32(f)))
	eC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = eD
	Fn5729(m, b+2528, cT, b+1688)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(f)))
	eE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = eH
	Fn5884(m, b+2512, cV, b+1672, b+1656)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(f)))
	eI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = eJ
	Fn5881(m, b+2496, cX, b+1640)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	if aU == 0 {
		goto D
	}
	if aU != 7 {
		goto N
	}
	h4 = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	if base.I32_trunc_sat_f64_u(h4) == 0 {
		goto D
	}
N:
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = eL
	Fn10157(m, b+2464, b+1624, 680472, 5188992)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = eP
	Fn10157(m, b+2432, b+1608, 680440, 5189064)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = eT
	Fn10157(m, b+2416, b+1592, 680504, 5189136)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = eV
	c2 = *(*int32)(unsafe.Add(a, uint32(f)))
	eW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = eX
	Fn5876(m, b+2432, c2, b+1576, b+1560, b+1544)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = e5
	Fn5880(m, b+2400, b+1528, b+1512)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = e9
	ah = 0
	ai = Fn10106(m, ah, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+ai))) = ah
	af = base.F64_convert_i32_u(ai)
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = af
	aV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = aV
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fc
	Fn9212(m, b+4592, b+1496, b+1480)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = af
	aW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = aW
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ff
	Fn9212(m, b+4592, b+1464, b+1448)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = af
	aX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = aX
	aY = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = aY
	aZ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = aZ
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = a0
	a1 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = aX
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fg
	Fn9121(m, b+2368, b+1432, b+1416, b+1400)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(f)))
	fh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fo
	Fn5641(m, b+2384, c8, b+1384, b+1368, b+1352, b+1336)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = a3
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = fp
	a4 = a3 & 4294967295
	if a4 == 72 {
		goto O
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fr
	Fn9115(m, b+4592, b+1320)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = a5
	Fn10116(m, b+1304)
	a = m.M
O:
	db = 0
	aj = *(*int32)(unsafe.Add(a, _consts[16]))
	h5 = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	ak = base.I32_trunc_sat_f64_u(h5)
	K = d + ak
	a7 = a4
	h = db
P:
	if base.I32_wrap_i64(a7) != 72 {
		goto Q
	}
	al = *(*int32)(unsafe.Add(a, uint32(K)))
	if al <= h {
		goto b
	}
	if uint32(al) <= uint32(h) {
		goto c
	}
	dc = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32(dc) <= uint32(h) {
		goto c
	}
	dd = *(*int32)(unsafe.Add(a, uint32(K)+4))
	n = *(*int64)(unsafe.Add(a, uint32(d+dd+h<<3)))
	if n == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(n) {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = n
d:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bc
	fB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = fB
	if base.I32_wrap_i64(bc) != 0 {
		goto S
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(ak)
	bd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = bd
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = fC
	Fn9424(m, b+2352, b+1240, h)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
S:
	A = h + 1
e:
	be = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = be
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = X
	cy = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	k = base.I32_wrap_i64(X)
	if uint32(k+-80) < 12 {
		Z = W
		goto E
	}
	bf = 0
	if k == 72 {
		D = bf
		goto F
	}
	if k == 195 {
		D = bf
		goto F
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fE
	Fn9115(m, b+4592, b+1224)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bg
	Fn10116(m, b+1208)
	a = m.M
	h8 = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	an = base.I32_trunc_sat_f64_u(h8)
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	bi = Y & 4294967295
	if bi != 0 {
		goto G
	}
	if an != 0 {
		goto G
	}
	D = Y
F:
	if k != 72 {
		Z = D
		goto E
	}
	ao = base.I32_trunc_sat_f64_u(cy)
	N = d + ao
	dm = *(*int32)(unsafe.Add(a, uint32(N)))
	if dm == 0 {
		goto f
	}
	dn = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if dn == 0 {
		goto f
	}
	do = *(*int32)(unsafe.Add(a, uint32(N)+4))
	p = *(*int64)(unsafe.Add(a, uint32(d+do)))
	if p == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(p) {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = p
g:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bo
	fT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = fT
	if base.I32_wrap_i64(bo) != 0 {
		goto U
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(ao)
	bp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bp
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fU
	Fn9424(m, b+2288, b+1192, 0)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
U:
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = fW
	aa = D
H:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bq
	if k != 72 {
		goto V
	}
	ap = base.I32_trunc_sat_f64_u(cy)
	O = d + ap
	du = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(du) < 2 {
		goto h
	}
	dv = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if uint32(dv) <= 1 {
		goto h
	}
	dw = *(*int32)(unsafe.Add(a, uint32(O)+4))
	q = *(*int64)(unsafe.Add(a, uint32(d+dw)+8))
	if q == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(q) {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = q
i:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bx
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = f5
	if base.I32_wrap_i64(bx) != 0 {
		goto X
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(ap)
	by = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = by
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = f6
	Fn9424(m, b+2256, b+1016, 1)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
X:
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = f8
I:
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = ga
	aq = 0
	bz = aa
Y:
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = gc
	if bz != 0 {
		goto Z
	}
	if aq == 0 {
		goto aa
	}
Z:
	Fn10117(m)
	a = m.M
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ge
	Fn9116(m, b+4592, b+1000)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
aa:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+2280))
	if dB != 72 {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 1
	h9 = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	dC = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(h9))))
	cz = base.F64_convert_i32_u(dC)
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = cz
	cB = cz
ac:
	if base.F64_ne(cB, float64(0)) != 0 {
		goto j
	}
k:
	h3 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2472)))
	a7 = h3
	h = A
	goto P
a:
	return
D:
	Fn10017(m, 42, 96968)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bb
	goto d
b:
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	if fy != 0 {
		goto ad
	}
	h7 = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	if base.I32_trunc_sat_f64_u(h7) == 0 {
		goto ae
	}
ad:
	Fn10117(m)
	a = m.M
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fA
	Fn9116(m, b+4592, b+1256)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
ae:
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ba
	*(*int64)(unsafe.Add(a, uint32(l0))) = ba
	m.G0 = b + 4608
	return
Q:
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ft
	Fn9207(m, b+4592, b+1288)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = fv
	h6 = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	L = d + base.I32_trunc_sat_f64_u(h6)
	df = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(df) < 3 {
		goto l
	}
	dg = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if uint32(dg) <= 2 {
		goto l
	}
	dh = *(*int32)(unsafe.Add(a, uint32(L)+4))
	o = *(*int64)(unsafe.Add(a, uint32(d+dh)+16))
	if o == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(o) {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = o
m:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	if 1 < uint64(a9+-1) {
		goto ag
	}
	cw = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	cx = float64(0)
	if base.F64_gt(cw, cx)|base.F64_lt(cw, cx) != 1 {
		A = h
		goto e
	}
	goto b
R:
	if n&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto d
l:
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = a8
	goto m
af:
	if o&4398046511104 != 0 {
		am = b + 1968
		*(*int64)(unsafe.Add(a, uint32(am)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(am))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto m
ag:
	if a9 == 0 {
		A = h
		goto e
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fx
	di = Fn10003(m, b+1272)
	a = m.M
	if di == 0 {
		A = h
		goto e
	}
	goto b
f:
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bn
	goto g
G:
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fM
	Fn9207(m, b+2320, b+1176)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fQ
	Fn9207(m, b+4592, b+1160)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	fR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = fS
	aq = base.B2i32(bi == 0) | base.B2i32(an != 0)
	bz = Y
	goto Y
E:
	if k&-129 != 67 {
		goto ah
	}
	bj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bj
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fG
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bj
	Fn9060(m, b+2304, b+1112, b+1096)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	aa = Z
	goto H
T:
	if p&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto g
ah:
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = bl
	bm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bm
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bm
	Fn9878(m, b+4592, b+1144, b+1128)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = fK
	aa = Z
	goto H
h:
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bw
	goto i
V:
	if k&-129 != 67 {
		goto ai
	}
	bs = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bs
	bt = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bt
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bt
	Fn9060(m, b+4592, b+1048, b+1032)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = f0
	goto I
W:
	if q&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto i
ai:
	bu = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = bu
	bv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bv
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bv
	Fn9878(m, b+4592, b+1080, b+1064)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = f4
	goto I
j:
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gj
	Fn10157(m, b+4592, b+968, 111736, 5214768)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bB
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gl
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bA
	Fn9900(m, b+2240, b+952, b+936)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 37
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = base.F64_convert_i32_u(ar)
	as = d + ar
	bC = int64(*(*uint8)(unsafe.Add(a, uint32(as)+1120)))
	ia = *(*float64)(unsafe.Add(a, uint32(as)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = ia
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bC
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gm
	Fn10157(m, b+2224, b+920, 487464, 5214840)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = gp
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	if base.B2i32(bD == 0) == 0 {
		goto aj
	}
	cC = float64(0)
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = cC
	P = Fn10106(m, 0, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 37
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = base.F64_convert_i32_u(at)
	au = d + at
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[31]))))
	cD = *(*float64)(unsafe.Add(a, uint32(au)+uint32(_consts[32])))
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = base.I64_extend_i32_u(av) & 255
	aw = 3
	Fn9120(m, b+2144, aw)
	a = m.M
	ic = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	j = d + base.I32_trunc_sat_f64_u(ic)
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(av)
	dH = 195
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(dH)
	dI = 7
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(dI)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = cD
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aw)
	ax = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33])))
	if ax != 0 {
		goto al
	}
	dJ = Fn10115(m, 683936)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(dJ)
	bE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bE
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gs
	Fn9394(m, b+4592, b+904, 2441400, b+888)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
am:
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gu
	Fn10112(m, P, 0, b+872)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+P))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 72
	cE = base.F64_convert_i32_u(P)
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = cE
	ay = 3
	Fn9120(m, b+2112, ay)
	a = m.M
	id = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	l = d + base.I32_trunc_sat_f64_u(id)
	dL = 195
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(dL)
	dM = 18439
	*(*uint16)(unsafe.Add(a, uint32(l)+17)) = uint16(dM)
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4694121559122509824
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(l)+40)) = cE
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(ay)
	az = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[34])))
	if az != 0 {
		goto an
	}
	dN = Fn10115(m, 683976)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = base.F64_convert_i32_u(dN)
	bF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bF
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gx
	Fn9394(m, b+4592, b+856, 2441472, b+840)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
ao:
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gF
	Fn9876(m, b+4592, b+824, b+808, b+792, b+776)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 37
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = base.F64_convert_i32_u(aA)
	aB = d + aA
	gG = int64(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[35]))))
	ie = *(*float64)(unsafe.Add(a, uint32(aB)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = ie
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = gG
	aC = 0
	aD = Fn10106(m, aC, 2)
	a = m.M
	aE = d + aD
	*(*int32)(unsafe.Add(a, uint32(aE))) = aC
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gI
	Fn10157(m, b+4592, b+760, 682592, 5214912)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	cF = base.F64_convert_i32_u(aD)
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = cF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = bH
	bI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bG
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = gJ
	Fn9212(m, b+4592, b+744, b+728)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = cF
	aF = 0
	dS = Fn10113(m, aj+8208, aF)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = base.F64_convert_i32_u(dS)
	dT = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if dT == aF {
		goto ap
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bJ
	Fn10157(m, b+4592, b+712, 97256, 5215056)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ac
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = gN
	Fn9870(m, b+2176, b+696, b+680, b+664)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
aq:
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = gV
	w = b + 1792
	B = b + 600
	dX = m.G0
	g = dX - 48
	m.G0 = g
	aG = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if aG == 6 {
		goto ar
	}
	if aG != 33 {
		goto as
	}
	gW = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = gX
	Fn8721(m, g+32, g+16)
	a = m.M
	gY = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g))) = gZ
	Fn8779(m, w, g)
	a = m.M
J:
	m.G0 = g + 48
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	if 1 < uint64(bL+-1) {
		goto at
	}
	cG = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	cH = float64(0)
	if base.F64_gt(cG, cH)|base.F64_lt(cG, cH) == 1 {
		goto K
	}
L:
	Fn10017(m, 42, 243456)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
au:
	if base.I32_wrap_i64(ab) != 1 {
		goto j
	}
	if base.I32_trunc_sat_f64_u(cA) == 0 {
		goto k
	}
	goto j
ab:
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gg
	Fn9872(m, b+4592, b+984)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = ab
	gh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = gh
	cA = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	if ab != 1 {
		goto au
	}
	cB = cA
	goto ac
aj:
	ib = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	cC = base.F64_convert_i32_u(base.B2i32(bD != 7) | base.B2i32(base.I32_trunc_sat_f64_u(ib) != 0))
	goto ak
al:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(ax)
	goto am
an:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(az)
	goto ao
ap:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = E
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gR
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = E
	Fn8733(m, b+4592, b+648, b+632, b+616)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = gT
	goto aq
ar:
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 2
	dY = *(*int32)(unsafe.Add(a, _consts[0]))
	ig = *(*float64)(unsafe.Add(a, uint32(B)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY+base.I32_trunc_sat_f64_u(ig))))
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(dZ)+uint32(_consts[28]))))
	*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_convert_i32_u(int32(uint32(d0)>>4) & 1)
	goto J
as:
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(w))) = 0
	goto J
K:
	Fn9120(m, b+2160, 4)
	a = m.M
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = g3
	Fn10157(m, b+4592, b+568, 376, 5215128)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bN
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = g5
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bM
	Fn9306(m, b+4592, b+552, b+536)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	bP = bO + -1
	if 3 < uint64(bP) {
		goto n
	}
	switch base.I32_wrap_i64(bP) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto av
	}
	bQ = base.I64_reinterpret_f64(z)
	if 18444492273895866367 < uint64(bQ) {
		goto aw
	}
	bR = bQ
ax:
	ae = bR
M:
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ae
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bT
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = g8
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bT
	Fn9895(m, b+2096, b+520, b+504, b+488, 1, b+1784)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	bU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bV
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = g9
	aH = 0
	bW = bV & 4294967295
	if bW == 72 {
		Q = aH
		goto ay
	}
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hb
	Fn9115(m, b+4592, b+472)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bX
	Fn10116(m, b+456)
	a = m.M
	ih = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	Q = base.I32_trunc_sat_f64_u(ih)
ay:
	R = d + Q
	ii = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	aI = base.I32_trunc_sat_f64_u(ii)
	S = d + aI
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	ij = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	i = aH
	bZ = hc
	cI = ij
az:
	if bW != 72 {
		goto aA
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if aJ <= i {
		goto o
	}
	if uint32(aJ) <= uint32(i) {
		goto p
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if uint32(d6) <= uint32(i) {
		goto p
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	r = *(*int64)(unsafe.Add(a, uint32(d+d7+i<<3)))
	if r == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(r) {
		goto aB
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r
q:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = cm
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = hQ
	if base.I32_wrap_i64(cm) != 0 {
		goto aC
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1768)) = base.F64_convert_i32_u(aI)
	cn = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cn
	hR = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hR
	Fn9424(m, b+2192, b+136, i)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
aC:
	y = b + 2192
	C = i + 1
r:
	co = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = co
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cr
	Fn10157(m, b+4592, b+120, 684016, 5215200)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = cs
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	aT = d + aS
	hS = int64(*(*uint8)(unsafe.Add(a, uint32(aT)+1616)))
	io = *(*float64)(unsafe.Add(a, uint32(aT)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = io
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = hS
	Fn9120(m, b+4592, 2)
	a = m.M
	cu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = cv
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hU
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cu
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hW
	Fn9876(m, b+2080, b+104, b+88, b+72, b+56)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h2
	Fn9870(m, b+4592, b+40, b+24, b+8)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	i = C
	bZ = 37
	cI = base.F64_convert_i32_u(aS)
	goto az
at:
	if bL == 0 {
		goto L
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = g1
	d1 = Fn10003(m, b+584)
	a = m.M
	if d1 == 0 {
		goto L
	}
	goto K
n:
	ae = bO<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(z)) | -2251799813685248
	goto M
av:
	if base.F64_ge(z, float64(0)) == 0 {
		goto aD
	}
	if base.F64_lt(z, float64(4.294967296e+09)) != 0 {
		goto n
	}
aD:
	g6 = Fn9997(m, z)
	a = m.M
	ae = g6
	goto M
aw:
	bR = 9221120237041090560
	goto ax
p:
	cl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = cl
	goto q
o:
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bZ
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	if hh != 0 {
		goto aE
	}
	if Q == 0 {
		goto aF
	}
aE:
	Fn10117(m)
	a = m.M
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = hj
	Fn9116(m, b+4592, b+408)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
aF:
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hl
	Fn10157(m, b+4592, b+392, 684040, 5215272)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = b2
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = hn
	Fn9881(m, b+2064, b+376, b+360)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	b4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = b5
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = ho
	b6 = b5 & 4294967295
	if b6 == 72 {
		goto aG
	}
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hq
	Fn9115(m, b+4592, b+344)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b7
	Fn10116(m, b+328)
	a = m.M
aG:
	ik = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	aM = base.I32_trunc_sat_f64_u(ik)
	T = d + aM
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	il = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	e = 0
	F = hr
	I = il
s:
	if b6 != 72 {
		goto aH
	}
	aN = *(*int32)(unsafe.Add(a, uint32(T)))
	if aN <= e {
		goto t
	}
	if uint32(aN) <= uint32(e) {
		goto u
	}
	eh = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if uint32(eh) <= uint32(e) {
		goto u
	}
	ei = *(*int32)(unsafe.Add(a, uint32(T)+4))
	t = *(*int64)(unsafe.Add(a, uint32(d+ei+e<<3)))
	if t == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(t) {
		goto aI
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = t
v:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = cc
	hB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = hB
	if base.I32_wrap_i64(cc) != 0 {
		goto aJ
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1720)) = base.F64_convert_i32_u(aM)
	cd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cd
	hC = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hC
	Fn9424(m, b+4592, b+264, e)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	hD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = hE
aJ:
	x = b + 2192
	v = e + 1
w:
	ce = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = ce
	G = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = G
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(G)
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = ce
	cN = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = G
	aQ = base.I32_wrap_i64(G)
	if uint32(aQ) < 3 {
		goto aK
	}
	Fn10056(m, J)
	a = m.M
aK:
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hG
	Fn10157(m, b+4592, b+248, 319032, 5215344)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = cf
	V = Fn10114(m, J, 1)
	a = m.M
	aR = d + V
	*(*uint8)(unsafe.Add(a, uint32(aR)+16)) = uint8(aQ)
	*(*float64)(unsafe.Add(a, uint32(aR)+8)) = cN
	er = Fn10113(m, aj+8209, V)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_u(er)
	ch = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ch
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hJ
	Fn5872(m, b+4592, b+232, b+216)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	ag = base.F64_convert_i32_u(V)
	ci = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	if 1 < uint64(ci+-1) {
		goto aL
	}
	cO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	cP = float64(0)
	if base.F64_gt(cO, cP)|base.F64_lt(cO, cP) == 1 {
		e = v
		F = 37
		I = ag
		goto s
	}
x:
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hN
	Fn10157(m, b+4592, b+184, 319032, 5216280)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cj
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hP
	Fn9887(m, b+4592, b+168, b+152)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	e = v
	F = 37
	I = ag
	goto s
aA:
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = he
	Fn9207(m, b+2128, b+440)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(d9) < 3 {
		goto y
	}
	ea = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if uint32(ea) <= 2 {
		goto y
	}
	eb = *(*int32)(unsafe.Add(a, uint32(R)+4))
	s = *(*int64)(unsafe.Add(a, uint32(d+eb)+16))
	if s == 0 {
		goto y
	}
	if 18444492273895866367 < uint64(s) {
		goto aM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = s
z:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	if 1 < uint64(b1+-1) {
		goto aN
	}
	cJ = *(*float64)(unsafe.Add(a, uint32(b)+1752))
	cK = float64(0)
	if base.F64_gt(cJ, cK)|base.F64_lt(cJ, cK) != 1 {
		y = b + 2128
		C = i
		goto r
	}
	goto o
aB:
	if r&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto q
y:
	b0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = b0
	goto z
aM:
	if s&4398046511104 != 0 {
		aK = b + 1752
		*(*int64)(unsafe.Add(a, uint32(aK)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aK))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1752)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto z
aN:
	aL = b + 2128
	if b1 == 0 {
		y = aL
		C = i
		goto r
	}
	hf = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hg
	ec = Fn10003(m, b+424)
	a = m.M
	if ec == 0 {
		y = aL
		C = i
		goto r
	}
	goto o
u:
	cb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = cb
	goto v
t:
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = I
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	if hy != 0 {
		goto aO
	}
	in = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	if base.I32_trunc_sat_f64_u(in) == 0 {
		goto k
	}
aO:
	Fn10117(m)
	a = m.M
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hA
	Fn9116(m, b+4592, b+280)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	goto k
aH:
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ht
	Fn9207(m, b+4592, b+312)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	hu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = hv
	im = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	U = d + base.I32_trunc_sat_f64_u(im)
	ek = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(ek) < 3 {
		goto A
	}
	el = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if uint32(el) <= 2 {
		goto A
	}
	em = *(*int32)(unsafe.Add(a, uint32(U)+4))
	u = *(*int64)(unsafe.Add(a, uint32(d+em)+16))
	if u == 0 {
		goto A
	}
	if 18444492273895866367 < uint64(u) {
		goto aP
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = u
B:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	if 1 < uint64(ca+-1) {
		goto aQ
	}
	cL = *(*float64)(unsafe.Add(a, uint32(b)+1704))
	cM = float64(0)
	if base.F64_gt(cL, cM)|base.F64_lt(cL, cM) != 1 {
		x = b + 2128
		v = e
		goto w
	}
	goto t
aI:
	if t&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto v
A:
	b9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = b9
	goto B
aP:
	if u&4398046511104 != 0 {
		aO = b + 1704
		*(*int64)(unsafe.Add(a, uint32(aO)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aO))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1704)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto B
aQ:
	aP = b + 2128
	if ca == 0 {
		x = aP
		v = e
		goto w
	}
	hw = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hx
	en = Fn10003(m, b+296)
	a = m.M
	if en == 0 {
		x = aP
		v = e
		goto w
	}
	goto t
aL:
	if ci == 0 {
		goto x
	}
	hK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hL
	et = Fn10003(m, b+200)
	a = m.M
	if et != 0 {
		e = v
		F = 37
		I = ag
		goto s
	}
	goto x
	goto x
}
func Fn9736(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var bu, a, bv, bw, bx, e, f, by, bz, bA, bB, bC, U, g, V, B int32
	var bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, W, h, X, C int32
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, Y, i, Z, D, bY, bZ, b0 int32
	var b1, b2, b3, b4, E, b5, b6, F, v, aa, b7, b8, b9, ca, ab, j int32
	var ac, G, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, ad, k, ae, H int32
	var cl, cm, cn, co, cp, cq, cr, cs, ct, cu, I, cv, cw, J, cx, cy int32
	var af, K, cz, cA, cB, ag, l, ah, L, cC, cD, cE, cF, cG, cH, cI int32
	var cJ, cK, cL, N, cM, cN, O, cO, cP, P, w, ai, cQ, cR, cS, aj int32
	var ak, n, al, Q, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var d, c1, c2, c3, c4, c5, am, c6, c7, c8, R, c9, da, db, dc, dd int64
	var de, df, dg, o, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds int64
	var dt, du, dv, dw, an, ao, dx, ap, dy, dz, dA, dB, x, dC, dD, dE int64
	var dF, dG, aq, dH, dI, ar, dJ, dK, S, dL, dM, dN, p, dO, dP, dQ int64
	var dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, as, at, d4 int64
	var au, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, av, aw, q, ef, eg int64
	var eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ax, ay int64
	var ev, az, ew, ex, ey, aA, aB, ez, eA, eB, eC, eD, eE, aC, aD, eF int64
	var eG, eH, aE, eI, eJ, eK, y, aF, aG, eL, eM, eN, eO, eP, eQ, eR int64
	var eS, aH, eT, aI, r, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4 int64
	var e5, e6, e7, e8, e9, fa, fb, aJ, aK, fc, aL, fd, fe, ff, fg, fh int64
	var fi, fj, aM, aN, aO, aP, s, fk, fl, fm, fn, fo, fp, fq, fr, fs int64
	var ft, fu, fv, fw, fx, fy, fz, fA, fB, aQ, aR, fC, aS, fD, fE, fF int64
	var fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, aT, aU, fQ, fR, fS, fT int64
	var fU, fV, aV, aW, fW, fX, aX, fY, fZ, aY, f0, f1, aZ, f2, f3, a0 int64
	var a1, a2, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, a3, a4 int64
	var t, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv int64
	var gw, gx, gy, a5, a6, gz, a7, gA, gB, gC, gD, gE, gF, gG, gH, gI int64
	var gJ, gK, gL, gM, a8, a9, gN, gO, gP, gQ, gR, gS, ba, bb, gT, gU int64
	var bc, gV, bd, be, gW, gX, gY, gZ, g0, g1, bf, bg, g2, g3, g4, bh int64
	var g5, g6, g7, z, bi, bj, g8, g9, ha, hb, hc, hd, he, hf, hg, hh int64
	var bk, u, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv int64
	var hw, hx, hy, hz, bl, bm, hA, bn, hB, hC, hD, hE, hF, A, hG, hH int64
	var hI, hJ, hK, hL, hM, hN, bo int64
	var c, hO, hP, T, hQ, bp, bq, hR, hS, hT, hU, hV, br, hW, hX, hY float64
	var hZ, bs, bt, h0, h1, h2, h3, h4, h5 float64
	_ = by
	bu = m.G0
	a = bu - 4592
	m.G0 = a
	if 33030144 <= uint32(a+2528) {
		goto E
	}
	bv = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(bv-(a+2528)) < 131073 {
		goto E
	}
	Fn8678(m, a+2528)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
E:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = d
	c1 = *(*int64)(unsafe.Add(b, _consts[37]))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = c1
	c2 = *(*int64)(unsafe.Add(b, _consts[38]))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = c2
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = d
	c3 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = c4
	Fn9870(m, a+2512, a+1824, a+1808, a+1792)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	am = c5
	c = float64(0)
V:
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2496)) = c
	f = base.I32_wrap_i64(am)
	by = base.B2i32(f != 72)
	if f != 72 {
		goto W
	}
	hO = *(*float64)(unsafe.Add(b, uint32(a)+2512))
	bz = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(hO))))
	R = 1
	T = base.F64_convert_i32_u(bz)
X:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = T
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = R
	if R != 1 {
		goto Y
	}
	if base.F64_lt(c, T) != 0 {
		goto F
	}
Z:
	bo = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bo
	*(*int64)(unsafe.Add(b, uint32(l0))) = bo
	m.G0 = a + 4592
	return
a:
	return
W:
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = c7
	Fn9872(m, a+4576, a+1776)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	hP = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	R = c8
	T = hP
	goto X
F:
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2432)) = c
	dd = *(*int64)(unsafe.Add(b, _consts[41]))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = dd
	de = *(*int64)(unsafe.Add(b, _consts[42]))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = de
	df = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = dg
	if f != 72 {
		goto aa
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto G
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto G
	}
	g = base.I32_trunc_sat_f64_u(c)
ab:
	if 2147483646 < uint32(g) {
		goto H
	}
	if base.F64_ne(c, base.F64_convert_i32_u(g)) != 0 {
		goto H
	}
	hQ = *(*float64)(unsafe.Add(b, uint32(a)+2512))
	V = base.I32_trunc_sat_f64_u(hQ)
	B = e + V
	bD = *(*int32)(unsafe.Add(b, uint32(B)))
	if uint32(bD) <= uint32(g) {
		goto g
	}
	bE = *(*int32)(unsafe.Add(b, uint32(B)+8))
	if uint32(bE) <= uint32(g) {
		goto g
	}
	bF = *(*int32)(unsafe.Add(b, uint32(B)+4))
	o = *(*int64)(unsafe.Add(b, uint32(e+bF+g<<3)))
	if o == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(o) {
		goto ac
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = o
h:
	ao = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = ao
	dx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = dx
	if base.I32_wrap_i64(ao) != 0 {
		goto ad
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2256)) = base.F64_convert_i32_u(V)
	ap = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = ap
	dy = *(*int64)(unsafe.Add(b, uint32(a)+2256))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = dy
	Fn9424(m, a+2400, a+1632, g)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
ad:
	dz = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = dA
i:
	dB = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = dB
	x = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = x
	dC = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = dC
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = x
	dD = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	dE = *(*int64)(unsafe.Add(b, uint32(l2)))
	dF = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = dG
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = dE
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = dD
	Fn9876(m, a+2480, a+1616, a+1600, a+1584, a+1568)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	bL = *(*int32)(unsafe.Add(b, uint32(a)+2488))
	if bL == 0 {
		goto ae
	}
	aq = 2
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = aq
	dH = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = dI
	ar = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = aq
	Fn9166(m, a+2464, a+1552, 3104, a+1536, 6339480, 1)
	b = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = dK
	Fn10157(m, a+4576, a+1520, 3120, 6339552)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = S
	dL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = dL
	if 1 < uint64(S+-1) {
		goto af
	}
	bp = *(*float64)(unsafe.Add(b, uint32(a)+2464))
	bq = float64(0)
	if base.F64_gt(bp, bq)|base.F64_lt(bp, bq) == 1 {
		goto I
	}
d:
	eR = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = eS
	Fn10157(m, a+4576, a+1072, 3152, 6339696)
	b = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = aH
	eT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = eT
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = 2
	aI = aH & 4294967295
	if aI == 6 {
		goto ag
	}
	br = float64(0)
ah:
	*(*float64)(unsafe.Add(b, uint32(a)+2448)) = br
	if aI != 6 {
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2432)) = c
	if f != 72 {
		goto ai
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto J
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto J
	}
	j = base.I32_trunc_sat_f64_u(c)
aj:
	if 2147483646 < uint32(j) {
		goto K
	}
	if base.F64_ne(c, base.F64_convert_i32_u(j)) != 0 {
		goto K
	}
	hW = *(*float64)(unsafe.Add(b, uint32(a)+2512))
	ac = base.I32_trunc_sat_f64_u(hW)
	G = e + ac
	cb = *(*int32)(unsafe.Add(b, uint32(G)))
	if uint32(cb) <= uint32(j) {
		goto j
	}
	cc = *(*int32)(unsafe.Add(b, uint32(G)+8))
	if uint32(cc) <= uint32(j) {
		goto j
	}
	cd = *(*int32)(unsafe.Add(b, uint32(G)+4))
	r = *(*int64)(unsafe.Add(b, uint32(e+cd+j<<3)))
	if r == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(r) {
		goto ak
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = r
k:
	aK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = aK
	fc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = fc
	if base.I32_wrap_i64(aK) != 0 {
		goto al
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2096)) = base.F64_convert_i32_u(ac)
	aL = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = aL
	fd = *(*int64)(unsafe.Add(b, uint32(a)+2096))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = fd
	Fn9424(m, a+4576, a+960, j)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	fe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = ff
al:
	fg = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = fh
l:
	ci = *(*int32)(unsafe.Add(b, uint32(a)+2424))
	if ci != 5 {
		goto b
	}
	fi = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = fj
	Fn10157(m, a+4576, a+944, 3152, 6339768)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = aM
	Fn10157(m, a+4576, a+928, 368, 6339840)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = aO
	if f != 72 {
		goto am
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto L
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto L
	}
	k = base.I32_trunc_sat_f64_u(c)
an:
	if 2147483646 < uint32(k) {
		goto M
	}
	if base.F64_ne(c, base.F64_convert_i32_u(k)) != 0 {
		goto M
	}
	hX = *(*float64)(unsafe.Add(b, uint32(a)+2512))
	ae = base.I32_trunc_sat_f64_u(hX)
	H = e + ae
	cl = *(*int32)(unsafe.Add(b, uint32(H)))
	if uint32(cl) <= uint32(k) {
		goto m
	}
	cm = *(*int32)(unsafe.Add(b, uint32(H)+8))
	if uint32(cm) <= uint32(k) {
		goto m
	}
	cn = *(*int32)(unsafe.Add(b, uint32(H)+4))
	s = *(*int64)(unsafe.Add(b, uint32(e+cn+k<<3)))
	if s == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(s) {
		goto ao
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = s
n:
	aR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = aR
	fC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = fC
	if base.I32_wrap_i64(aR) != 0 {
		goto ap
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2080)) = base.F64_convert_i32_u(ae)
	aS = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = aS
	fD = *(*int64)(unsafe.Add(b, uint32(a)+2080))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = fD
	Fn9424(m, a+4576, a+816, k)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	fE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = fF
ap:
	fG = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = fH
o:
	cs = *(*int32)(unsafe.Add(b, uint32(a)+2376))
	if cs != 5 {
		goto aq
	}
	fI = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = fJ
	Fn9238(m, a+4576, a+784)
	b = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	fK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = fL
ar:
	I = *(*int32)(unsafe.Add(b, uint32(a)+2360))
	if I < 6 {
		goto p
	}
	hY = *(*float64)(unsafe.Add(b, uint32(a)+2352))
	if base.B2i32(I == 7)&base.B2i32(base.I32_trunc_sat_f64_u(hY) == 0) != 0 {
		goto p
	}
	if I|128 == 195 {
		goto p
	}
	aT = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = aT
	aU = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = aU
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = fR
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = aU
	Fn9293(m, a+4576, a+768, a+752)
	b = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	fS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = fT
as:
	aV = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = aV
	aW = 4697650372972380160
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = aV
	fW = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = fX
	Fn9233(m, a+2320, a+736, a+720)
	b = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(b, uint32(a)+2328))
	if J < 6 {
		goto q
	}
	hZ = *(*float64)(unsafe.Add(b, uint32(a)+2320))
	if base.B2i32(J == 7)&base.B2i32(base.I32_trunc_sat_f64_u(hZ) == 0) != 0 {
		goto q
	}
	if J|128 == 195 {
		goto q
	}
	aX = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = aX
	fY = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = fZ
	aY = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = aX
	Fn9293(m, a+2304, a+704, a+688)
	b = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
at:
	aZ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = aZ
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = f3
	a0 = 4697650476051595264
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = aZ
	Fn9233(m, a+2016, a+672, a+656)
	b = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	bs = *(*float64)(unsafe.Add(b, uint32(a)+2416))
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	bt = *(*float64)(unsafe.Add(b, uint32(a)+2016))
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	if a2 != 1 {
		goto au
	}
	if a1 != 1 {
		goto c
	}
	if base.F64_ne(bs, bt) != 0 {
		goto c
	}
b:
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2432)) = c
	he = *(*int64)(unsafe.Add(b, _consts[43]))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = he
	hf = *(*int64)(unsafe.Add(b, _consts[44]))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = hf
	hg = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = hg
	hh = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = hh
	bk = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	aj = base.I32_wrap_i64(bk)
	if aj != 72 {
		goto av
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto N
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto N
	}
	n = base.I32_trunc_sat_f64_u(c)
aw:
	if 2147483646 < uint32(n) {
		goto O
	}
	if base.F64_ne(c, base.F64_convert_i32_u(n)) != 0 {
		goto O
	}
	h5 = *(*float64)(unsafe.Add(b, uint32(a)+2512))
	al = base.I32_trunc_sat_f64_u(h5)
	Q = e + al
	cT = *(*int32)(unsafe.Add(b, uint32(Q)))
	if uint32(cT) <= uint32(n) {
		goto r
	}
	cU = *(*int32)(unsafe.Add(b, uint32(Q)+8))
	if uint32(cU) <= uint32(n) {
		goto r
	}
	cV = *(*int32)(unsafe.Add(b, uint32(Q)+4))
	u = *(*int64)(unsafe.Add(b, uint32(e+cV+n<<3)))
	if u == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(u) {
		goto ax
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = u
s:
	bm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = bm
	hA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = hA
	if base.I32_wrap_i64(bm) != 0 {
		goto ay
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1856)) = base.F64_convert_i32_u(al)
	bn = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bn
	hB = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = hB
	Fn9424(m, a+4576, a+80, n)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	hC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = hC
	hD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = hD
ay:
	hE = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = hE
	hF = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = hF
t:
	A = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = A
	hG = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = hG
	hH = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = hH
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = A
	hI = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = hI
	hJ = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = hJ
	hK = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = hK
	hL = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = hL
	hM = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a))) = hM
	hN = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = hN
	Fn9933(m, a+4576, a+64, a+48, a+32, a+16, a)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	am = bk
	c = base.F64_add(c, float64(1))
	goto V
Y:
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = c9
	da = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = db
	dc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = dc
	bB = Fn10149(m, a+1760, a+1744)
	b = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	if bB != -1 {
		goto Z
	}
	goto F
g:
	an = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = an
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = an
	goto h
aa:
	if f&-129 != 67 {
		goto az
	}
	dl = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = dn
	do = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = do
	Fn9060(m, a+4576, a+1696, a+1680)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = dq
	goto i
G:
	if base.F64_gt(c, float64(0)) != 0 {
		goto aA
	}
	U = 0
aB:
	g = U
	goto ab
aA:
	U = -1
	goto aB
H:
	dh = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = dk
	Fn9878(m, a+2416, a+1664, a+1648)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	goto i
ac:
	if o&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto h
az:
	dr = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = du
	Fn9878(m, a+4576, a+1728, a+1712)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = dw
	goto i
e:
	ea = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	if ea&4294967167 != 67 {
		goto d
	}
	eb = *(*int64)(unsafe.Add(b, _consts[43]))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = eb
	ec = *(*int64)(unsafe.Add(b, _consts[44]))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = ee
	Fn10157(m, a+4576, a+1376, 3120, 6339624)
	b = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2400)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = av
	if f != 72 {
		goto aC
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto P
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto P
	}
	i = base.I32_trunc_sat_f64_u(c)
aD:
	if 2147483646 < uint32(i) {
		goto Q
	}
	if base.F64_ne(c, base.F64_convert_i32_u(i)) != 0 {
		goto Q
	}
	hS = *(*float64)(unsafe.Add(b, uint32(a)+2512))
	Z = base.I32_trunc_sat_f64_u(hS)
	D = e + Z
	bY = *(*int32)(unsafe.Add(b, uint32(D)))
	if uint32(bY) <= uint32(i) {
		goto u
	}
	bZ = *(*int32)(unsafe.Add(b, uint32(D)+8))
	if uint32(bZ) <= uint32(i) {
		goto u
	}
	b0 = *(*int32)(unsafe.Add(b, uint32(D)+4))
	q = *(*int64)(unsafe.Add(b, uint32(e+b0+i<<3)))
	if q == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(q) {
		goto aE
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = q
v:
	ay = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = ay
	ev = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = ev
	if base.I32_wrap_i64(ay) != 0 {
		goto aF
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2192)) = base.F64_convert_i32_u(Z)
	az = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = az
	ew = *(*int64)(unsafe.Add(b, uint32(a)+2192))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = ew
	Fn9424(m, a+2368, a+1264, i)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
aF:
	ex = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = ey
w:
	E = *(*int32)(unsafe.Add(b, uint32(a)+2392))
	if E < 6 {
		goto x
	}
	hT = *(*float64)(unsafe.Add(b, uint32(a)+2384))
	if base.B2i32(E == 7)&base.B2i32(base.I32_trunc_sat_f64_u(hT) == 0) != 0 {
		goto x
	}
	if E|128 == 195 {
		goto x
	}
	aA = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = aA
	aB = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = aB
	ez = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = eA
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = aB
	Fn9293(m, a+4576, a+1248, a+1232)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	eB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = eC
aG:
	aC = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = aC
	aD = 4697650201173688320
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = aC
	eF = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = eG
	Fn9233(m, a+2352, a+1216, a+1200)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	F = 2
	Fn9120(m, a+2336, F)
	b = m.M
	hU = *(*float64)(unsafe.Add(b, uint32(a)+2336))
	v = e + base.I32_trunc_sat_f64_u(hU)
	hV = *(*float64)(unsafe.Add(b, uint32(a)+2352))
	*(*float64)(unsafe.Add(b, uint32(v)+24)) = hV
	eH = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*uint8)(unsafe.Add(b, uint32(v)+16)) = uint8(eH)
	*(*uint8)(unsafe.Add(b, uint32(v)+17)) = uint8(F)
	*(*int64)(unsafe.Add(b, uint32(v)+32)) = 4607182418800017408
	*(*uint16)(unsafe.Add(b, uint32(v))) = uint16(F)
	aa = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[45])))
	if aa != 0 {
		goto aH
	}
	b7 = Fn10115(m, 1140736)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2144)) = base.F64_convert_i32_u(b7)
	aE = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = aE
	eI = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+2144))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = eK
	Fn9394(m, a+4576, a+1184, 6329760, a+1168)
	b = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
aI:
	y = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = y
	aF = 4645181540655955968
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = aF
	aG = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = aG
	eL = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = eM
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = y
	eN = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = eO
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = aG
	eP = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = eQ
	Fn9933(m, a+4576, a+1152, a+1136, a+1120, a+1104, a+1088)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	goto d
f:
	at = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = at
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = d4
	if base.I32_wrap_i64(at) != 0 {
		goto aJ
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2208)) = base.F64_convert_i32_u(X)
	au = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = au
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = d5
	Fn9424(m, a+4576, a+1392, h)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = d7
aJ:
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = d9
	goto e
y:
	as = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = as
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = as
	goto f
ae:
	Fn10017(m, 42, 1103040)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2448)) = c
	if f != 72 {
		goto aK
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto R
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto R
	}
	h = base.I32_trunc_sat_f64_u(c)
aL:
	if 2147483646 < uint32(h) {
		goto S
	}
	if base.F64_ne(c, base.F64_convert_i32_u(h)) != 0 {
		goto S
	}
	hR = *(*float64)(unsafe.Add(b, uint32(a)+2512))
	X = base.I32_trunc_sat_f64_u(hR)
	C = e + X
	bP = *(*int32)(unsafe.Add(b, uint32(C)))
	if uint32(bP) <= uint32(h) {
		goto y
	}
	bQ = *(*int32)(unsafe.Add(b, uint32(C)+8))
	if uint32(bQ) <= uint32(h) {
		goto y
	}
	bR = *(*int32)(unsafe.Add(b, uint32(C)+4))
	p = *(*int64)(unsafe.Add(b, uint32(e+bR+h<<3)))
	if p == 0 {
		goto y
	}
	if 18444492273895866367 < uint64(p) {
		goto aM
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = p
	goto f
af:
	if S == 0 {
		goto d
	}
	dM = *(*int64)(unsafe.Add(b, uint32(a)+2472))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = dN
	bO = Fn10003(m, a+1504)
	b = m.M
	if bO == 0 {
		goto d
	}
	goto I
aK:
	if f&-129 != 67 {
		goto aN
	}
	dS = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = dV
	Fn9060(m, a+4576, a+1456, a+1440)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = dX
	goto e
R:
	if base.F64_gt(c, float64(0)) != 0 {
		goto aO
	}
	W = 0
aP:
	h = W
	goto aL
aO:
	W = -1
	goto aP
S:
	dO = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = dR
	Fn9878(m, a+2432, a+1424, a+1408)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	goto e
aM:
	if p&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto f
aN:
	dY = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = d1
	Fn9878(m, a+4576, a+1488, a+1472)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = d3
	goto e
u:
	ax = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = ax
	goto v
aC:
	if f&-129 != 67 {
		goto aQ
	}
	ej = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = em
	Fn9060(m, a+4576, a+1328, a+1312)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	en = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = eo
	goto w
P:
	if base.F64_gt(c, float64(0)) != 0 {
		goto aR
	}
	Y = 0
aS:
	i = Y
	goto aD
aR:
	Y = -1
	goto aS
Q:
	ef = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = ei
	Fn9878(m, a+2384, a+1296, a+1280)
	b = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	goto w
aE:
	if q&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto v
aQ:
	ep = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = es
	Fn9878(m, a+4576, a+1360, a+1344)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = eu
	goto w
x:
	eD = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = eE
	goto aG
aH:
	*(*uint16)(unsafe.Add(b, uint32(v)+6)) = uint16(aa)
	goto aI
ag:
	br = float64(1)
	goto ah
j:
	aJ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = aJ
	goto k
ai:
	if f&-129 != 67 {
		goto aT
	}
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = e1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = e3
	Fn9060(m, a+4576, a+1024, a+1008)
	b = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = e5
	goto l
J:
	if base.F64_gt(c, float64(0)) != 0 {
		goto aU
	}
	ab = 0
aV:
	j = ab
	goto aj
aU:
	ab = -1
	goto aV
K:
	eU = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = eU
	eV = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = eX
	Fn9878(m, a+4576, a+992, a+976)
	b = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	eY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = eZ
	goto l
ak:
	if r&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto k
aT:
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = e9
	Fn9878(m, a+4576, a+1056, a+1040)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	fa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = fb
	goto l
m:
	aQ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = aQ
	goto n
am:
	if f&-129 != 67 {
		goto aW
	}
	fq = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = fs
	ft = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = ft
	Fn9060(m, a+4576, a+880, a+864)
	b = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	fu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = fv
	goto o
L:
	if base.F64_gt(c, float64(0)) != 0 {
		goto aX
	}
	ad = 0
aY:
	k = ad
	goto an
aX:
	ad = -1
	goto aY
M:
	fk = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = fn
	Fn9878(m, a+4576, a+848, a+832)
	b = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	fo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = fo
	fp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = fp
	goto o
ao:
	if s&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto n
aW:
	fw = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = fw
	fx = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = fx
	fy = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = fz
	Fn9878(m, a+4576, a+912, a+896)
	b = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	fA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = fA
	fB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = fB
	goto o
aq:
	fM = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = fM
	fN = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = fN
	Fn10157(m, a+4576, a+800, 1140776, 6339912)
	b = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	fO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = fP
	goto ar
p:
	fU = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = fV
	goto as
q:
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = f0
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = f1
	goto at
c:
	gc = *(*int64)(unsafe.Add(b, _consts[43]))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = gc
	gd = *(*int64)(unsafe.Add(b, _consts[44]))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = gf
	Fn10157(m, a+4576, a+576, 3152, 6339984)
	b = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = a3
	if f != 72 {
		goto aZ
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto T
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto T
	}
	l = base.I32_trunc_sat_f64_u(c)
a0:
	if 2147483646 < uint32(l) {
		goto U
	}
	if base.F64_ne(c, base.F64_convert_i32_u(l)) != 0 {
		goto U
	}
	h0 = *(*float64)(unsafe.Add(b, uint32(a)+2512))
	ah = base.I32_trunc_sat_f64_u(h0)
	L = e + ah
	cC = *(*int32)(unsafe.Add(b, uint32(L)))
	if uint32(cC) <= uint32(l) {
		goto z
	}
	cD = *(*int32)(unsafe.Add(b, uint32(L)+8))
	if uint32(cD) <= uint32(l) {
		goto z
	}
	cE = *(*int32)(unsafe.Add(b, uint32(L)+4))
	t = *(*int64)(unsafe.Add(b, uint32(e+cE+l<<3)))
	if t == 0 {
		goto z
	}
	if 18444492273895866367 < uint64(t) {
		goto a1
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = t
A:
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = a6
	gz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = gz
	if base.I32_wrap_i64(a6) != 0 {
		goto a2
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1984)) = base.F64_convert_i32_u(ah)
	a7 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = a7
	gA = *(*int64)(unsafe.Add(b, uint32(a)+1984))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = gA
	Fn9424(m, a+4576, a+464, l)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	gB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = gB
	gC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = gC
a2:
	gD = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = gD
	gE = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = gE
B:
	cJ = *(*int32)(unsafe.Add(b, uint32(a)+2376))
	if cJ != 5 {
		goto a3
	}
	gF = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = gF
	gG = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = gG
	Fn9238(m, a+4576, a+432)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	gH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = gH
	gI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = gI
a4:
	N = *(*int32)(unsafe.Add(b, uint32(a)+2360))
	if N < 6 {
		goto C
	}
	h1 = *(*float64)(unsafe.Add(b, uint32(a)+2352))
	if base.B2i32(N == 7)&base.B2i32(base.I32_trunc_sat_f64_u(h1) == 0) != 0 {
		goto C
	}
	if N|128 == 195 {
		goto C
	}
	a8 = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = a8
	a9 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = a9
	gN = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = gN
	gO = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = gO
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = a9
	Fn9293(m, a+4576, a+416, a+400)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	gP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = gP
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = gQ
a5:
	ba = 4697650372972380160
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = ba
	bb = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = bb
	gT = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = gT
	gU = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = gU
	Fn9233(m, a+4576, a+384, a+368)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = bc
	gV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = gV
	O = base.I32_wrap_i64(bc)
	if O < 6 {
		goto D
	}
	h2 = *(*float64)(unsafe.Add(b, uint32(a)+2320))
	if base.B2i32(O == 7)&base.B2i32(base.I32_trunc_sat_f64_u(h2) == 0) != 0 {
		goto D
	}
	if O|128 == 195 {
		goto D
	}
	bd = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = bd
	be = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = be
	gW = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = gW
	gX = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = gX
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = be
	Fn9293(m, a+4576, a+352, a+336)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	gY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = gY
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = gZ
a6:
	bf = 4697650476051595264
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = bf
	bg = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = bg
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = g2
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = g3
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = bg
	Fn9233(m, a+4576, a+320, a+304)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	h3 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	P = 2
	Fn9120(m, a+2288, P)
	b = m.M
	h4 = *(*float64)(unsafe.Add(b, uint32(a)+2288))
	w = e + base.I32_trunc_sat_f64_u(h4)
	*(*uint8)(unsafe.Add(b, uint32(w)+16)) = uint8(g4)
	*(*uint8)(unsafe.Add(b, uint32(w)+17)) = uint8(P)
	*(*int64)(unsafe.Add(b, uint32(w)+32)) = 4607182418800017408
	*(*float64)(unsafe.Add(b, uint32(w)+24)) = h3
	*(*uint16)(unsafe.Add(b, uint32(w))) = uint16(P)
	ai = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[46])))
	if ai != 0 {
		goto a7
	}
	cQ = Fn10115(m, 1140800)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+1904)) = base.F64_convert_i32_u(cQ)
	bh = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = bh
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = g5
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = g6
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+1904))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = g7
	Fn9394(m, a+4576, a+288, 6329832, a+272)
	b = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
a8:
	z = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = z
	bi = 4645181540655955968
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = bi
	bj = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = bj
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = g8
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = g9
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = z
	ha = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = ha
	hb = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = hb
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = bj
	hc = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = hc
	hd = *(*int64)(unsafe.Add(b, uint32(a)+2288))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = hd
	Fn9933(m, a+4576, a+256, a+240, a+224, a+208, a+192)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto b
au:
	af = base.I32_wrap_i64(a1)
	K = base.I32_wrap_i64(a2)
	if K&-129 != 67 {
		goto a9
	}
	if af&-129 == 67 {
		goto ba
	}
a9:
	if K != af {
		goto c
	}
	if K != 4 {
		goto bb
	}
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = f5
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = f7
	cz = Fn10146(m, a+640, a+624)
	b = m.M
	if cz != 0 {
		goto c
	}
	goto b
ba:
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = f9
	ga = *(*int64)(unsafe.Add(b, uint32(a)+2016))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = ga
	gb = *(*int64)(unsafe.Add(b, uint32(a)+2024))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = gb
	cA = Fn10130(m, a+608, a+592)
	b = m.M
	if cA != 0 {
		goto b
	}
	goto c
bb:
	if base.I32_trunc_sat_f64_u(bs) != base.I32_trunc_sat_f64_u(bt) {
		goto c
	}
	goto b
z:
	a5 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = a5
	goto A
aZ:
	if f&-129 != 67 {
		goto bc
	}
	gm = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = gm
	gn = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = gq
	Fn9060(m, a+4576, a+528, a+512)
	b = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	gr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = gr
	gs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = gs
	goto B
T:
	if base.F64_gt(c, float64(0)) != 0 {
		goto bd
	}
	ag = 0
be:
	l = ag
	goto a0
bd:
	ag = -1
	goto be
U:
	gg = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = gg
	gh = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = gh
	gi = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = gj
	Fn9878(m, a+4576, a+496, a+480)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	gk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = gk
	gl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = gl
	goto B
a1:
	if t&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto A
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto A
bc:
	gt = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = gt
	gu = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = gu
	gv = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = gv
	gw = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = gw
	Fn9878(m, a+4576, a+560, a+544)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	gx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = gx
	gy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = gy
	goto B
a3:
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = gJ
	gK = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = gK
	Fn10157(m, a+4576, a+448, 1140776, 6340056)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	gL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = gL
	gM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = gM
	goto a4
C:
	gR = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = gR
	gS = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = gS
	goto a5
D:
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+2328))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = g0
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = g1
	goto a6
a7:
	*(*uint16)(unsafe.Add(b, uint32(w)+6)) = uint16(ai)
	goto a8
r:
	bl = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = bl
	goto s
av:
	if aj&-129 != 67 {
		goto bf
	}
	ho = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ho
	hp = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = hp
	hq = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = hq
	hr = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = hr
	Fn9060(m, a+4576, a+144, a+128)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	hs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = hs
	ht = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = ht
	goto t
N:
	if base.F64_gt(c, float64(0)) != 0 {
		goto bg
	}
	ak = 0
bh:
	n = ak
	goto aw
bg:
	ak = -1
	goto bh
O:
	hi = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = hi
	hj = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = hj
	hk = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = hk
	hl = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = hl
	Fn9878(m, a+4576, a+112, a+96)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	hm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = hm
	hn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = hn
	goto t
ax:
	if u&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto s
bf:
	hu = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = hu
	hv = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = hv
	hw = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = hw
	hx = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = hx
	Fn9878(m, a+4576, a+176, a+160)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	hy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = hy
	hz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = hz
	goto t
}
func Fn9864(m *base.Module) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[47]))
	c = Fn10085(m, b)
	a = m.M
	return c
}

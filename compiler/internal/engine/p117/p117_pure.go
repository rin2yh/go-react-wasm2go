package p117

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p116"
	"unsafe"
)

func Fn4511(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var cD, a, cE, cF, j, cG, d, h, cH, cI, N, cJ, cK, cL, cM, k int32
	var am, O, e, an, cN, cO, ao, cP, P, cQ, cR, cS, ap, cT, cU, aq int32
	var ar, as, cV, cW, cX, cY, cZ, at, c0, c1, c2, c3, c4, au, c5, av int32
	var c6, c7, c8, c9, da, db, dc, dd, de, df, dg, aw, ax, ay, dh, di int32
	var dj, dk, dl, az, dm, dn, do, dp, dq, aA, dr, aB, ds, dt, du, dv int32
	var dw, dx, dy, dz, dA, dB, dC, aC, i, aD, dD, dE, dF, w, x, dG int32
	var aE, dH, dI, aF, Q, dJ, dK, dL, aG, dM, dN, dO, aH, dP, dQ, dR int32
	var aI, R, f, aJ, dS, dT, aK, dU, S, dV, dW, dX, aL, dY, dZ, d0 int32
	var d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, y, aM int32
	var ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu int32
	var ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF int32
	var c, aN, aO, aP, aQ, aR, r, aS, aT, aU, aV, aW, s, aX, aY, eG int64
	var eH, eI, eJ, aZ, a0, eK, a1, eL, eM, eN, eO, l, eP, eQ, eR, eS int64
	var n, a2, a3, eT, eU, eV, eW, eX, eY, eZ, a4, e0, e1, a5, a6, e2 int64
	var e3, a7, a8, e4, e5, e6, e7, e8, e9, fa, fb, a9, fc, fd, fe, ff int64
	var fg, ba, bb, fh, fi, fj, fk, fl, fm, A, fn, fo, fp, fq, fr, fs int64
	var T, bc, bd, U, V, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, be int64
	var fD, fE, bf, bg, W, X, fF, fG, fH, fI, bh, bi, Y, Z, fJ, fK int64
	var fL, fM, bj, fN, fO, fP, fQ, fR, bk, bl, fS, fT, bm, fU, fV, bn int64
	var bo, fW, fX, bp, bq, fY, fZ, f0, f1, f2, f3, f4, f5, br, f6, f7 int64
	var f8, bs, bt, aa, ab, f9, ga, gb, gc, B, gd, ge, gf, gg, C, bu int64
	var bv, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, bw int64
	var gw, gx, bx, by, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ int64
	var gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, bz int64
	var gZ, g0, g1, bA, bB, g2, bC, g3, g4, ac, bD, bE, g5, g6, bF, bG int64
	var ad, bH, g7, g8, g9, ha, hb, D, o, ae, bI, hc, hd, bJ, bK, bL int64
	var he, hf, hg, hh, bM, bN, hi, bO, hj, hk, hl, af, hm, bP, bQ, hn int64
	var ho, hp, hq, ag, bR, bS, bT, hr, hs, ht, hu, p, hv, hw, hx, hy int64
	var q, bU, bV, hz, hA, hB, hC, hD, hE, hF, ah, hG, t, bW, bX, bY int64
	var hH, ai, hI, hJ, hK, hL, hM, hN, bZ, b0, b1, b2, E, hO, hP, hQ int64
	var hR, hS, hT, hU, hV, hW, hX, b3, hY, F, hZ, h0, h1, h2, h3, b4 int64
	var b5, h4, b6, h5, h6, G, u, H, b7, b8, h7, aj, h8, h9, ia, ib int64
	var ic, id, b9, ca, ie, ig, I, ih, ii, ij, ik, il, im, in, io, ip int64
	var iq, cb, cc, J, ir, is, it, iu, iv, v, cd, ce, iw, ak, ix, iy int64
	var iz, iA, iB, iC, cf, cg, ch, ci, K, iD, iE, iF, iG, iH, iI, iJ int64
	var iK, iL, iM, iN, iO, cj, ck, L, iP, iQ, iR, iS, iT int64
	var iU, iV, al, iW, iX, cl, cm, iY, cn, co, cp, iZ, cq, cr, i0, cs float64
	var ct, cu, cv, cw, cx, cy, cz, i1, i2, i3, i4, i5, i6, cA, i7, i8 float64
	var cB, cC, i9, z, ja, jb, g, jc, jd float64
	_ = eg
	cD = m.G0
	a = cD - 5376
	m.G0 = a
	if 33030144 <= uint32(a+3328) {
		goto x
	}
	cE = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(cE-(a+3328)) < 131073 {
		goto x
	}
	Fn8678(m, a+3328)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
x:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = c
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = c
	j = Fn10114(m, l1, 3)
	b = m.M
	aN = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = c
	aO = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = c
	aP = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = c
	Fn9121(m, a+3312, a+2344, a+2328, a+2312)
	b = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	h = j + d
	iU = *(*float64)(unsafe.Add(b, uint32(a)+3312))
	*(*float64)(unsafe.Add(b, uint32(h)+24)) = iU
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*uint8)(unsafe.Add(b, uint32(h)+32)) = uint8(aQ)
	if uint32(base.I32_wrap_i64(aQ)) < 3 {
		goto O
	}
	Fn10056(m, j)
	b = m.M
O:
	aR = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = aR
	r = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = r
	aS = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = r
	aT = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = r
	Fn9121(m, a+3296, a+2296, a+2280, a+2264)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	iV = *(*float64)(unsafe.Add(b, uint32(a)+3296))
	*(*float64)(unsafe.Add(b, uint32(h)+40)) = iV
	aU = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	*(*uint8)(unsafe.Add(b, uint32(h)+48)) = uint8(aU)
	if uint32(base.I32_wrap_i64(aU)) < 3 {
		goto P
	}
	Fn10056(m, j)
	b = m.M
P:
	aV = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = aV
	aW = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = aW
	s = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = s
	aX = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = s
	Fn9121(m, a+2912, a+2248, a+2232, a+2216)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	al = *(*float64)(unsafe.Add(b, uint32(a)+2912))
	aY = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	N = base.I32_wrap_i64(aY)
	*(*uint8)(unsafe.Add(b, uint32(h)+16)) = uint8(N)
	*(*float64)(unsafe.Add(b, uint32(h)+8)) = al
	if uint32(N) < 3 {
		goto Q
	}
	Fn10056(m, j)
	b = m.M
Q:
	eG = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = eH
	Fn10157(m, a+3280, a+2200, 127048, 5146440)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = eJ
	Fn10157(m, a+3264, a+2184, 622128, 5146512)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	aZ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = a0
	eK = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = eK
	a1 = a0 & 4294967295
	if a1 == 72 {
		goto R
	}
	eL = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = eM
	Fn9115(m, a+3232, a+2168)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = eO
	Fn10116(m, a+2152)
	b = m.M
R:
	cM = 0
	k = *(*int32)(unsafe.Add(b, _consts[2]))
	iW = *(*float64)(unsafe.Add(b, uint32(a)+3248))
	am = base.I32_trunc_sat_f64_u(iW)
	O = d + am
	e = cM
y:
	if a1 != 72 {
		goto S
	}
	an = *(*int32)(unsafe.Add(b, uint32(O)))
	if an <= e {
		goto c
	}
	if uint32(an) <= uint32(e) {
		goto d
	}
	cN = *(*int32)(unsafe.Add(b, uint32(O)+8))
	if uint32(cN) <= uint32(e) {
		goto d
	}
	cO = *(*int32)(unsafe.Add(b, uint32(O)+4))
	l = *(*int64)(unsafe.Add(b, uint32(d+cO+e<<3)))
	if l == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(l) {
		goto T
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = l
e:
	bB = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = bB
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = g2
	if base.I32_wrap_i64(bB) != 0 {
		goto U
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2848)) = base.F64_convert_i32_u(am)
	bC = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = bC
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = g3
	Fn9424(m, a+3200, a+968, e)
	b = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
U:
	w = e + 1
f:
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = g4
	ac = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = ac
	bD = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = bD
	x = base.I32_wrap_i64(bD)
	if uint32(x+-80) < 12 {
		ae = ac
		goto z
	}
	i3 = *(*float64)(unsafe.Add(b, uint32(a)+3216))
	bE = 0
	if x == 72 {
		D = bE
		goto g
	}
	if x == 195 {
		D = bE
		goto g
	}
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = g5
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = g6
	Fn9115(m, a+2912, a+952)
	b = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = bF
	Fn10116(m, a+936)
	b = m.M
	i4 = *(*float64)(unsafe.Add(b, uint32(a)+3200))
	aE = base.I32_trunc_sat_f64_u(i4)
	ad = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	bH = ad & 4294967295
	if bH != 0 {
		goto V
	}
	if aE == 0 {
		D = ad
		goto g
	}
V:
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = g7
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = g8
	Fn8912(m, a+2912, a+904)
	b = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = g9
	ha = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = ha
	Fn9207(m, a+2912, a+888)
	b = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	hb = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	i5 = *(*float64)(unsafe.Add(b, uint32(a)+2912))
	aH = base.B2i32(bH == 0) | base.B2i32(aE != 0)
	bP = hb
	cA = i5
	bQ = ad
W:
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = bP
	*(*float64)(unsafe.Add(b, uint32(a)+3184)) = cA
	if bQ != 0 {
		goto X
	}
	if aH == 0 {
		goto Y
	}
X:
	Fn10117(m)
	b = m.M
	hn = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = hn
	ho = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = ho
	Fn9116(m, a+2912, a+808)
	b = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
Y:
	hp = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = hp
	hq = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = hq
	Fn10157(m, a+2912, a+792, 622176, 5146584)
	b = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = ag
	bR = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = bR
	bS = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = bR
	bT = ag & 4294967295
	if bT == 72 {
		goto Z
	}
	hr = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = hr
	hs = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = hs
	Fn9115(m, a+3136, a+776)
	b = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	ht = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = ht
	hu = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = hu
	Fn10116(m, a+760)
	b = m.M
Z:
	i7 = *(*float64)(unsafe.Add(b, uint32(a)+3152))
	aI = base.I32_trunc_sat_f64_u(i7)
	R = d + aI
	f = 0
A:
	if bT != 72 {
		goto aa
	}
	aJ = *(*int32)(unsafe.Add(b, uint32(R)))
	if aJ <= f {
		goto h
	}
	if uint32(aJ) <= uint32(f) {
		goto i
	}
	dS = *(*int32)(unsafe.Add(b, uint32(R)+8))
	if uint32(dS) <= uint32(f) {
		goto i
	}
	dT = *(*int32)(unsafe.Add(b, uint32(R)+4))
	p = *(*int64)(unsafe.Add(b, uint32(d+dT+f<<3)))
	if p == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(p) {
		goto ab
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = p
j:
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = b5
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = h4
	if base.I32_wrap_i64(b5) != 0 {
		goto ac
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2768)) = base.F64_convert_i32_u(aI)
	b6 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = b6
	h5 = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = h5
	Fn9424(m, a+3104, a+456, f)
	b = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
ac:
	y = f + 1
k:
	h6 = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = h6
	G = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = G
	u = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = u
	H = G + -1
	aM = base.I32_wrap_i64(H)
	g = *(*float64)(unsafe.Add(b, uint32(a)+3120))
	ef = *(*int32)(unsafe.Add(b, uint32(h)))
	eg = base.B2i32(3 < uint64(H))
	if 3 < uint64(H) {
		goto l
	}
	switch aM {
	default:
	case 1, 2:
		goto l
	case 3:
		goto ad
	}
	b7 = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(b7) {
		goto ae
	}
	b8 = b7
af:
	aj = b8
B:
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = aj
	h8 = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = h8
	h9 = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = h9
	ia = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = ia
	ib = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = ib
	ic = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = ic
	id = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = id
	Fn9927(m, a+2912, 2, k+7349, a+440, ef, a+424, a+408, 1, a+2696)
	b = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = ca
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ca
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = b9
	Fn9115(m, a+3088, a+392)
	b = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	ie = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ie
	ig = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = ig
	Fn10116(m, a+376)
	b = m.M
	I = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = I
	ih = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ih
	ii = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ii
	ej = Fn9956(m, a+360, a+344, 0)
	b = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	if ej != 0 {
		goto ag
	}
ah:
	ij = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ij
	ik = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ik
	Fn9957(m, a+3056, a+328)
	b = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	il = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = il
	im = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = im
	em = Fn9958(m, a+312)
	b = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	if em == 0 {
		goto ai
	}
	in = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = in
	io = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = io
	Fn9477(m, a+2912, a+296)
	b = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	ip = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = ip
	iq = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = iq
ai:
	cb = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = cb
	Fn4512(m, a+2912, j, a+280)
	b = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	J = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = J
	ir = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ir
	is = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = is
	eq = Fn9956(m, a+264, a+248, 0)
	b = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	if eq == 0 {
		goto ah
	}
ag:
	it = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	if it != 0 {
		goto aj
	}
	jc = *(*float64)(unsafe.Add(b, uint32(a)+3088))
	if base.I32_trunc_sat_f64_u(jc) == 0 {
		goto ak
	}
aj:
	Fn10117(m)
	b = m.M
	iu = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = iu
	iv = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = iv
	Fn9116(m, a+2912, a+232)
	b = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
ak:
	v = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = v
	et = *(*int32)(unsafe.Add(b, uint32(h)))
	if 3 < uint64(H) {
		goto m
	}
	switch aM {
	default:
	case 1, 2:
		goto m
	case 3:
		goto al
	}
	cd = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(cd) {
		goto am
	}
	ce = cd
an:
	ak = ce
C:
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = ak
	ix = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ix
	iy = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = iy
	iz = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = iz
	iA = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = iA
	iB = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = iB
	iC = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = iC
	Fn9927(m, a+2912, 2, k+7351, a+216, et, a+200, a+184, 1, a+2624)
	b = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = cg
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = cg
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = cf
	Fn9115(m, a+2912, a+168)
	b = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = ci
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ci
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ch
	Fn10116(m, a+152)
	b = m.M
	K = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = K
	iD = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = iD
	iE = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = iE
	ew = Fn9956(m, a+136, a+120, 0)
	b = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	if ew != 0 {
		goto ao
	}
ap:
	iF = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = iF
	iG = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = iG
	Fn9957(m, a+2912, a+104)
	b = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	iH = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = iH
	iI = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = iI
	iJ = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = iJ
	iK = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = iK
	ez = Fn9958(m, a+88)
	b = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	if ez == 0 {
		goto aq
	}
	iL = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = iL
	iM = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = iM
	Fn9477(m, a+2912, a+72)
	b = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	iN = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = iN
	iO = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = iO
aq:
	cj = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = ck
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ck
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = cj
	Fn4512(m, a+2912, j, a+56)
	b = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	L = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = L
	iP = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = iP
	iQ = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = iQ
	eD = Fn9956(m, a+40, a+24, 0)
	b = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	if eD == 0 {
		goto ap
	}
ao:
	iR = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	if iR != 0 {
		goto ar
	}
	jd = *(*float64)(unsafe.Add(b, uint32(a)+3088))
	if base.I32_trunc_sat_f64_u(jd) == 0 {
		f = y
		goto A
	}
ar:
	Fn10117(m)
	b = m.M
	iS = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = iS
	iT = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = iT
	Fn9116(m, a+2912, a+8)
	b = m.M
	eF = m.ExcPending
	if eF == 0 {
		f = y
		goto A
	}
a:
	return
d:
	bA = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = bA
	goto e
c:
	eV = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	if eV != 0 {
		goto as
	}
	iY = *(*float64)(unsafe.Add(b, uint32(a)+3232))
	if base.I32_trunc_sat_f64_u(iY) == 0 {
		goto at
	}
as:
	Fn10117(m)
	b = m.M
	eW = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = eX
	Fn9116(m, a+2912, a+2104)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
at:
	aq = 0
	ar = Fn10106(m, aq, 2)
	b = m.M
	as = d + ar
	*(*int32)(unsafe.Add(b, uint32(as))) = aq
	eY = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = eZ
	Fn8778(m, a+2520, a+2088)
	b = m.M
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	if 1 < uint64(a4+-1) {
		goto au
	}
	cn = *(*float64)(unsafe.Add(b, uint32(a)+2520))
	co = float64(0)
	if base.F64_gt(cn, co)|base.F64_lt(cn, co) == 1 {
		goto D
	}
E:
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = e9
	Fn9537(m, a+2912, a+1992)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	fa = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = fb
av:
	cp = base.F64_convert_i32_u(ar)
	*(*float64)(unsafe.Add(b, uint32(a)+2488)) = cp
	a9 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = a9
	fc = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = fe
	Fn9212(m, a+2912, a+1976, a+1960)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+3264)) = cp
	at = 0
	c0 = Fn10113(m, k+7682, at)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+3248)) = base.F64_convert_i32_u(c0)
	c1 = *(*int32)(unsafe.Add(b, uint32(as)+12))
	if c1 == at {
		goto aw
	}
	ff = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = fg
	Fn10157(m, a+3216, a+1944, 97256, 5147448)
	b = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = ba
	fh = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = fh
	fi = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = fk
	Fn9870(m, a+2912, a+1928, a+1912, a+1896)
	b = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	fl = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = fm
ax:
	T = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	if T == 0 {
		goto F
	}
	iZ = *(*float64)(unsafe.Add(b, uint32(a)+3232))
	au = base.I32_trunc_sat_f64_u(iZ)
	if T != 7 {
		goto ay
	}
	if au == 0 {
		goto F
	}
ay:
	c5 = Fn10113(m, k+7683, 0)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+3216)) = base.F64_convert_i32_u(c5)
	av = base.I32_wrap_i64(T)
	if av == 81 {
		goto az
	}
	if av != 72 {
		goto aA
	}
	c6 = *(*int32)(unsafe.Add(b, uint32(d+au)+12))
	if c6 == 0 {
		goto aB
	}
	bc = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = bc
	Fn10157(m, a+2912, a+1704, 435952, 5147664)
	b = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = U
	ft = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = fw
	Fn9870(m, a+2912, a+1688, a+1672, a+1656)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
n:
	cs = *(*float64)(unsafe.Add(b, uint32(a)+2912))
	bk = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = bk
	*(*float64)(unsafe.Add(b, uint32(a)+3200)) = cs
	ct = cs
	bl = bk
aC:
	aw = 0
	ax = Fn10106(m, aw, 2)
	b = m.M
	ay = d + ax
	*(*int32)(unsafe.Add(b, uint32(ay))) = aw
	fS = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+3296))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = fT
	Fn8778(m, a+2440, a+1544)
	b = m.M
	bm = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	if 1 < uint64(bm+-1) {
		goto aD
	}
	cu = *(*float64)(unsafe.Add(b, uint32(a)+2440))
	cv = float64(0)
	if base.F64_gt(cu, cv)|base.F64_lt(cu, cv) == 1 {
		goto G
	}
H:
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+3296))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = f3
	Fn9537(m, a+2912, a+1448)
	b = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = f5
aE:
	cw = base.F64_convert_i32_u(ax)
	*(*float64)(unsafe.Add(b, uint32(a)+2408)) = cw
	br = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = br
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = f7
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+2408))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = f8
	Fn9212(m, a+2912, a+1432, a+1416)
	b = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+3152)) = cw
	az = 0
	dm = Fn10113(m, k+7684, az)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+3136)) = base.F64_convert_i32_u(dm)
	dn = *(*int32)(unsafe.Add(b, uint32(ay)+12))
	if dn == az {
		goto aF
	}
	bs = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = bs
	Fn10157(m, a+2912, a+1400, 97256, 5147808)
	b = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = aa
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = f9
	ga = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = ga
	gb = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = gb
	gc = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = gc
	Fn9870(m, a+2912, a+1384, a+1368, a+1352)
	b = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
aG:
	C = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	cx = *(*float64)(unsafe.Add(b, uint32(a)+2912))
	*(*float64)(unsafe.Add(b, uint32(a)+3120)) = cx
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = C
	if C == 0 {
		goto I
	}
	aA = base.I32_trunc_sat_f64_u(cx)
	if C != 7 {
		goto aH
	}
	if aA == 0 {
		goto I
	}
aH:
	dr = Fn10113(m, k+7685, 0)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+3104)) = base.F64_convert_i32_u(dr)
	aB = base.I32_wrap_i64(C)
	if aB == 81 {
		goto aI
	}
	if aB != 72 {
		goto aJ
	}
	ds = *(*int32)(unsafe.Add(b, uint32(d+aA)+12))
	if ds == 0 {
		goto aK
	}
	bu = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = bu
	Fn10157(m, l0, a+1160, 435952, 5148024)
	b = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	gh = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = gh
	gi = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = gj
	gk = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = gk
	gl = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = gm
	Fn9870(m, a+3072, a+1144, a+1128, a+1112)
	b = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
aL:
	gs = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = gs
	gt = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = gt
J:
	gU = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = gU
	gV = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = gV
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = aY
	*(*float64)(unsafe.Add(b, uint32(a)+3056)) = al
	aC = 3
	Fn9120(m, a+2912, aC)
	b = m.M
	gW = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = gW
	gX = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(l0))) = gX
	i1 = *(*float64)(unsafe.Add(b, uint32(l0)))
	i = d + base.I32_trunc_sat_f64_u(i1)
	*(*uint8)(unsafe.Add(b, uint32(i)+16)) = uint8(bl)
	*(*float64)(unsafe.Add(b, uint32(i)+24)) = ct
	i2 = *(*float64)(unsafe.Add(b, uint32(a)+3072))
	*(*float64)(unsafe.Add(b, uint32(i)+32)) = i2
	gY = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*uint8)(unsafe.Add(b, uint32(i)+17)) = uint8(gY)
	*(*uint8)(unsafe.Add(b, uint32(i)+18)) = uint8(N)
	*(*float64)(unsafe.Add(b, uint32(i)+40)) = al
	*(*uint16)(unsafe.Add(b, uint32(i))) = uint16(aC)
	aD = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[3])))
	if aD != 0 {
		goto aM
	}
	dD = Fn10115(m, 677720)
	b = m.M
	bz = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = bz
	*(*float64)(unsafe.Add(b, uint32(a)+2360)) = base.F64_convert_i32_u(dD)
	gZ = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = gZ
	g0 = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = g0
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = g1
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = bz
	Fn9394(m, a+2912, a+1000, 2434056, a+984)
	b = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
aN:
	m.G0 = a + 5376
	return
S:
	eP = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = eQ
	Fn9207(m, a+2912, a+2136)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = eS
	iX = *(*float64)(unsafe.Add(b, uint32(a)+3232))
	P = d + base.I32_trunc_sat_f64_u(iX)
	cQ = *(*int32)(unsafe.Add(b, uint32(P)))
	if uint32(cQ) < 3 {
		goto o
	}
	cR = *(*int32)(unsafe.Add(b, uint32(P)+8))
	if uint32(cR) <= 2 {
		goto o
	}
	cS = *(*int32)(unsafe.Add(b, uint32(P)+4))
	n = *(*int64)(unsafe.Add(b, uint32(d+cS)+16))
	if n == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(n) {
		goto aO
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = n
p:
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	if 1 < uint64(a3+-1) {
		goto aP
	}
	cl = *(*float64)(unsafe.Add(b, uint32(a)+2832))
	cm = float64(0)
	if base.F64_gt(cl, cm)|base.F64_lt(cl, cm) != 1 {
		w = e
		goto f
	}
	goto c
T:
	if l&4398046511104 != 0 {
		ao = a + 2912
		*(*int64)(unsafe.Add(b, uint32(ao)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ao))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2912)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto e
o:
	a2 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = a2
	goto p
aO:
	if n&4398046511104 != 0 {
		ap = a + 2832
		*(*int64)(unsafe.Add(b, uint32(ap)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ap))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2832)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto p
aP:
	if a3 == 0 {
		w = e
		goto f
	}
	eT = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = eU
	cT = Fn10003(m, a+2120)
	b = m.M
	if cT == 0 {
		w = e
		goto f
	}
	goto c
D:
	a5 = 4694067683052748800
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = a5
	a6 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = a6
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = e3
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = a6
	Fn9303(m, a+2912, a+2056, a+2040, -841887748)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = a7
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = e5
	Fn9881(m, a+2912, a+2024, a+2008)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = e7
	goto av
au:
	if a4 == 0 {
		goto E
	}
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = e1
	cV = Fn10003(m, a+2072)
	b = m.M
	if cV == 0 {
		goto E
	}
	goto D
aw:
	A = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = A
	fn = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = fn
	fo = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = fo
	fp = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = fq
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = A
	Fn8733(m, a+2912, a+1880, a+1864, a+1848)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	fr = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = fs
	goto ax
q:
	fO = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = fP
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = fR
	Fn9055(m, a+2912, a+1736, a+1720)
	b = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto n
F:
	Fn10017(m, 42, 97192)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	bh = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = bh
	Fn10157(m, a+2912, a+1608, 435952, 6279288)
	b = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = Y
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = fJ
	fK = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = fM
	Fn9870(m, a+2912, a+1592, a+1576, a+1560)
	b = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = bj
	fN = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = fN
	i0 = *(*float64)(unsafe.Add(b, uint32(a)+3200))
	ct = i0
	bl = bj
	goto aC
az:
	fB = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = fB
	fC = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = fC
	Fn8778(m, a+2456, a+1832)
	b = m.M
	be = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	if 1 < uint64(be+-1) {
		goto aQ
	}
	cq = *(*float64)(unsafe.Add(b, uint32(a)+2456))
	cr = float64(0)
	if base.F64_gt(cq, cr)|base.F64_lt(cq, cr) == 1 {
		goto K
	}
	goto q
aB:
	fx = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = fx
	fy = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = fA
	Fn8739(m, a+2912, a+1640, a+1624)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto n
K:
	bf = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = bf
	Fn10157(m, a+2912, a+1800, 435952, 5147736)
	b = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = W
	fF = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = fF
	fG = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = fH
	fI = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = fI
	Fn9870(m, a+2912, a+1784, a+1768, a+1752)
	b = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto n
aQ:
	if be == 0 {
		goto q
	}
	fD = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(a)+2456))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = fE
	da = Fn10003(m, a+1816)
	b = m.M
	if da == 0 {
		goto q
	}
	goto K
G:
	bn = 4694067683052748800
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = bn
	bo = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = bo
	fW = *(*int64)(unsafe.Add(b, uint32(a)+3296))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = fX
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = bo
	Fn9303(m, a+2912, a+1512, a+1496, -841887748)
	b = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = bp
	fY = *(*int64)(unsafe.Add(b, uint32(a)+3296))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = fZ
	Fn9881(m, a+2912, a+1480, a+1464)
	b = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = f0
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = f1
	goto aE
aD:
	if bm == 0 {
		goto H
	}
	fU = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = fV
	dh = Fn10003(m, a+1528)
	b = m.M
	if dh == 0 {
		goto H
	}
	goto G
aF:
	B = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = B
	gd = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = gg
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = B
	Fn8733(m, a+2912, a+1336, a+1320, a+1304)
	b = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto aG
L:
	gS = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = gS
	gT = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = gT
	goto J
r:
	gO = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = gO
	gP = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = gP
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = gQ
	gR = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = gR
	Fn9055(m, a+3072, a+1192, a+1176)
	b = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto L
I:
	Fn10017(m, 42, 97192)
	b = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	gE = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = gE
	gF = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = gF
	Fn10157(m, a+3024, a+1064, 435952, 6279360)
	b = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	gG = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = gG
	gH = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = gH
	gI = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = gI
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = gJ
	gK = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = gK
	gL = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = gL
	Fn9870(m, a+2912, a+1048, a+1032, a+1016)
	b = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	gM = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = gM
	gN = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = gN
	goto J
aI:
	gu = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = gu
	gv = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = gv
	Fn8778(m, a+2376, a+1288)
	b = m.M
	bw = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	if 1 < uint64(bw+-1) {
		goto aR
	}
	cy = *(*float64)(unsafe.Add(b, uint32(a)+2376))
	cz = float64(0)
	if base.F64_gt(cy, cz)|base.F64_lt(cy, cz) == 1 {
		goto M
	}
	goto r
aK:
	gn = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = gq
	gr = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = gr
	Fn8739(m, a+3072, a+1096, a+1080)
	b = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto aL
M:
	bx = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = bx
	Fn10157(m, l0, a+1256, 435952, 5148096)
	b = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	gy = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = gy
	gz = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = gz
	gA = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = gA
	gB = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = gB
	gC = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = gC
	gD = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = gD
	Fn9870(m, a+3072, a+1240, a+1224, a+1208)
	b = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto L
aR:
	if bw == 0 {
		goto r
	}
	gw = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(a)+2376))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = gx
	dw = Fn10003(m, a+1272)
	b = m.M
	if dw == 0 {
		goto r
	}
	goto M
aM:
	*(*uint16)(unsafe.Add(b, uint32(i)+6)) = uint16(aD)
	goto aN
s:
	hm = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	i6 = *(*float64)(unsafe.Add(b, uint32(a)+3168))
	aH = 0
	bP = hm
	cA = i6
	bQ = af
	goto W
b:
	bN = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = bN
	hi = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = hi
	if base.I32_wrap_i64(bN) != 0 {
		goto aS
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2816)) = base.F64_convert_i32_u(aF)
	bO = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = bO
	hj = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = hj
	Fn9424(m, a+3152, a+920, 1)
	b = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
aS:
	hk = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = hk
	hl = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = hl
	af = D
	goto s
t:
	bM = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = bM
	goto b
z:
	if x&-129 != 67 {
		goto aT
	}
	bI = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = bI
	hc = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = hc
	hd = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = hd
	bJ = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = bI
	Fn9060(m, a+3168, a+840, a+824)
	b = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	af = ae
	goto s
g:
	if x != 72 {
		ae = D
		goto z
	}
	aF = base.I32_trunc_sat_f64_u(i3)
	Q = d + aF
	dJ = *(*int32)(unsafe.Add(b, uint32(Q)))
	if uint32(dJ) < 2 {
		goto t
	}
	dK = *(*int32)(unsafe.Add(b, uint32(Q)+8))
	if uint32(dK) <= 1 {
		goto t
	}
	dL = *(*int32)(unsafe.Add(b, uint32(Q)+4))
	o = *(*int64)(unsafe.Add(b, uint32(d+dL)+8))
	if o == 0 {
		goto t
	}
	if !(18444492273895866367 < uint64(o)) {
		*(*int64)(unsafe.Add(b, uint32(a)+2920)) = 1
		*(*int64)(unsafe.Add(b, uint32(a)+2912)) = o
		goto b
	}
	if o&4398046511104 != 0 {
		aG = a + 2912
		*(*int64)(unsafe.Add(b, uint32(aG)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aG))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2912)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto b
aT:
	bK = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = bK
	bL = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = bL
	he = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = he
	hf = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = hf
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bL
	Fn9878(m, a+2912, a+872, a+856)
	b = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	hg = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = hg
	hh = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = hh
	af = ae
	goto s
i:
	b4 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = b4
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = b4
	goto j
h:
	hB = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	if hB != 0 {
		goto aU
	}
	i9 = *(*float64)(unsafe.Add(b, uint32(a)+3136))
	if base.I32_trunc_sat_f64_u(i9) == 0 {
		goto aV
	}
aU:
	Fn10117(m)
	b = m.M
	hC = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = hC
	hD = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = hD
	Fn9116(m, a+2912, a+712)
	b = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
aV:
	hE = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = hE
	hF = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = hF
	Fn10157(m, a+2912, a+696, 622144, 5147376)
	b = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = ah
	hG = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = hG
	t = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = t
	d1 = *(*int32)(unsafe.Add(b, uint32(h)))
	z = *(*float64)(unsafe.Add(b, uint32(a)+3168))
	bW = ah + -1
	if 3 < uint64(bW) {
		goto u
	}
	switch base.I32_wrap_i64(bW) {
	default:
	case 1, 2:
		goto u
	case 3:
		goto aW
	}
	bX = base.I64_reinterpret_f64(z)
	if 18444492273895866367 < uint64(bX) {
		goto aX
	}
	bY = bX
aY:
	ai = bY
N:
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = ai
	hI = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = hI
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+2600))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = hJ
	hK = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = hK
	hL = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = hL
	hM = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = hM
	hN = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = hN
	Fn9927(m, a+2912, 2, k+7374, a+680, d1, a+664, a+648, 1, a+2552)
	b = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bZ
	Fn9115(m, a+2912, a+632)
	b = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = b1
	Fn10116(m, a+616)
	b = m.M
	E = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = E
	hO = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = hO
	hP = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = hP
	d4 = Fn9956(m, a+600, a+584, 0)
	b = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	if d4 != 0 {
		goto aZ
	}
a0:
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = hQ
	hR = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = hR
	Fn9957(m, a+3120, a+568)
	b = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	hS = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = hS
	hT = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = hT
	d7 = Fn9958(m, a+552)
	b = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	if d7 == 0 {
		goto a1
	}
	hU = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = hU
	hV = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = hV
	Fn9477(m, a+2912, a+536)
	b = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	hW = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = hW
	hX = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = hX
a1:
	ja = *(*float64)(unsafe.Add(b, uint32(a)+3120))
	*(*float64)(unsafe.Add(b, uint32(a)+3040)) = ja
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = b3
	hY = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = hY
	Fn4512(m, a+2912, j, a+520)
	b = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	F = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = F
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = hZ
	h0 = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = h0
	eb = Fn9956(m, a+504, a+488, 0)
	b = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	if eb == 0 {
		goto a0
	}
aZ:
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	if h1 != 0 {
		goto a2
	}
	jb = *(*float64)(unsafe.Add(b, uint32(a)+3136))
	if base.I32_trunc_sat_f64_u(jb) == 0 {
		e = w
		goto y
	}
a2:
	Fn10117(m)
	b = m.M
	h2 = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = h2
	h3 = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = h3
	Fn9116(m, a+2912, a+472)
	b = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	e = w
	goto y
aa:
	hv = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = hv
	hw = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = hw
	Fn9207(m, a+2912, a+744)
	b = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	hx = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = hx
	hy = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = hy
	i8 = *(*float64)(unsafe.Add(b, uint32(a)+3136))
	S = d + base.I32_trunc_sat_f64_u(i8)
	dV = *(*int32)(unsafe.Add(b, uint32(S)))
	if uint32(dV) < 3 {
		goto v
	}
	dW = *(*int32)(unsafe.Add(b, uint32(S)+8))
	if uint32(dW) <= 2 {
		goto v
	}
	dX = *(*int32)(unsafe.Add(b, uint32(S)+4))
	q = *(*int64)(unsafe.Add(b, uint32(d+dX)+16))
	if q == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(q) {
		goto a3
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = q
w:
	bV = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	if 1 < uint64(bV+-1) {
		goto a4
	}
	cB = *(*float64)(unsafe.Add(b, uint32(a)+2752))
	cC = float64(0)
	if base.F64_gt(cB, cC)|base.F64_lt(cB, cC) != 1 {
		y = f
		goto k
	}
	goto h
ab:
	if p&4398046511104 != 0 {
		aK = a + 2912
		*(*int64)(unsafe.Add(b, uint32(aK)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aK))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2912)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto j
v:
	bU = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = bU
	goto w
a3:
	if q&4398046511104 != 0 {
		aL = a + 2752
		*(*int64)(unsafe.Add(b, uint32(aL)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aL))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2752)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto w
a4:
	if bV == 0 {
		y = f
		goto k
	}
	hz = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = hz
	hA = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = hA
	dY = Fn10003(m, a+728)
	b = m.M
	if dY == 0 {
		y = f
		goto k
	}
	goto h
u:
	ai = ah<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(z)) | -2251799813685248
	goto N
aW:
	if base.F64_ge(z, float64(0)) == 0 {
		goto a5
	}
	if base.F64_lt(z, float64(4.294967296e+09)) != 0 {
		goto u
	}
a5:
	hH = Fn9997(m, z)
	b = m.M
	ai = hH
	goto N
aX:
	bY = 9221120237041090560
	goto aY
l:
	aj = G<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto B
ad:
	if base.F64_ge(g, float64(0)) == 0 {
		goto a6
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto l
	}
a6:
	h7 = Fn9997(m, g)
	b = m.M
	aj = h7
	goto B
ae:
	b8 = 9221120237041090560
	goto af
m:
	ak = G<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto C
al:
	if base.F64_ge(g, float64(0)) == 0 {
		goto a7
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto m
	}
a7:
	iw = Fn9997(m, g)
	b = m.M
	ak = iw
	goto C
am:
	ce = 9221120237041090560
	goto an
}
func Fn5122(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var du, b, dv, dw, aE, c, g, dx, h, Z, dy, aF, aG, aH, dz, dA int32
	var dB, dC, dD, dE, dF, aI, i, dG, j, aa, dH, aJ, aK, aL, dI, aM int32
	var aN, k, dJ, l, ab, dK, aO, aP, aQ, dL, dM, dN, aR, n, dO, o int32
	var ac, dP, aS, aT, aU, dQ, dR, dS, dT, aV, dU, dV, dW, aW, p, dX int32
	var q, ad, dY, aX, aY, aZ, dZ, a0, r, d0, s, ae, d1, a1, a2, a3 int32
	var d2, d3, d4, a4, t, d5, u, af, d6, a5, a6, a7, d7, d8, d9, ea int32
	var a8, eb, ec, a9, v, ed, w, ag, ee, ba, bb, bc, ef, eg, eh, bd int32
	var x, ei, y, ah, ej, be, bf, bg, ek, bh, z, el, A, ai, em, bi int32
	var bj, bk, en, eo, ep, bl, B, eq, C, aj, er, bm, bn, bo, es, et int32
	var eu, ev, bp, ew, ex, ey, ez, D, E, bq, eA, eB, eC, eD, eE, br int32
	var F, eF, G, ak, eG, bs, bt, bu, eH, eI, eJ, eK, eL, eM, eN, bv int32
	var H, eO, I, al, eP, bw, bx, by, eQ, bz, J, eR, K, am, eS, bA int32
	var bB, bC, eT, eU, eV, bD, eW, bE, L, eX, N, an, eY, bF, bG, bH int32
	var eZ, e0, e1, e2, bI, e3, e4, e5, bJ, O, e6, P, ao, e7, bK, bL int32
	var bM, e8, bN, Q, e9, R, ap, fa, bO, bP, bQ, fb, fc, fd, bR, bS int32
	var fe, bT, S, ff, T, aq, fg, bU, bV, bW, fh, fi, fj, fk, bX, fl int32
	var fm, fn, fo, fp, fq, bY, U, fr, V, ar, fs, bZ, b0, b1, ft, fu int32
	var fv int32
	var d, fw, fx, fy, fz, b2, b3, fA, fB, fC, fD, as, b4, b5, b6, fE int64
	var fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU int64
	var b7, fV, fW, fX, fY, b8, b9, fZ, f0, f1, f2, f3, f4, ca, f5, f6 int64
	var f7, f8, cb, cc, cd, ce, at, cf, f9, ga, cg, ch, gb, gc, gd, ge int64
	var gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, ci, cj, gs, gt int64
	var gu, gv, ck, cl, gw, gx, gy, gz, gA, gB, cm, gC, gD, gE, gF, cn int64
	var co, cp, cq, au, gG, gH, cr, cs, gI, gJ, gK, gL, gM, gN, gO, gP int64
	var gQ, gR, gS, gT, gU, gV, gW, av, aw, ct, e, cu, cv, cw, gX, gY int64
	var gZ, g0, g1, g2, g3, g4, g5, cx, cy, g6, g7, g8, g9, cz, cA, cB int64
	var cC, ha, hb, hc, hd, cD, he, hf, hg, hh, cE, cF, cG, cH, ax, cI int64
	var hi, hj, cJ, cK, cL, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu int64
	var hv, hw, hx, hy, hz, cM, hA, hB, hC, hD, hE, cN, cO, cP, cQ, hF int64
	var hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, cR, cS, hT int64
	var hU, hV, hW, cT, cU, cV, cW, hX, hY, hZ, h0, cX, h1, h2, h3, h4 int64
	var cY, cZ, c0, c1, ay, c2, h5, h6, c3, c4, c5, h7, h8, h9, ia, ib int64
	var ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is int64
	var it, iu, iv, iw, ix, c6, c7, c8, c9, iy, iz, iA, iB, da, db, iC int64
	var iD, iE, iF, iG, iH, iI, dc, dd, de, df, az, dg, iJ, iK, dh, di int64
	var dj, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, dk int64
	var iZ, i0, i1, i2, i3, i4, i5, i6, dl, i7, i8, i9, ja, jb int64
	var jc, jd, dm, je, jf, jg, jh, dn, ji, jj, jk, jl, jm, jn, jo, jp float64
	var do, dp, jq, jr, js, jt, W, ju, jv, jw, jx, jy, jz, jA, dq, jB float64
	var jC, jD, jE, aA, aB, jF, jG, jH, jI, jJ, jK, jL, jM, jN, X, aC float64
	var aD, Y, jO, jP, jQ, jR, f, dr, jS, jT, jU, jV, jW, jX, jY, jZ float64
	var j0, ds, dt, j1, j2 float64
	_ = eW
	du = m.G0
	b = du - 4160
	m.G0 = b
	if 33030144 <= uint32(b+2112) {
		goto f
	}
	dv = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dv-(b+2112)) < 131073 {
		goto f
	}
	Fn8678(m, b+2112)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
f:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = d
	aE = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	jc = *(*float64)(unsafe.Add(a, uint32(l2)))
	fw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fw == 7 {
		goto N
	}
	g = aE
O:
	if g == 0 {
		h = aE
		goto P
	}
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = dx
P:
	if h == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[4])))
	if int32(uint32(Z)>>16) != h {
		goto g
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	aF = c + dy
	aG = Z & 65535
	aH = aG << 3
	fx = int64(*(*uint8)(unsafe.Add(a, uint32(aF+aG+aH&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = fx
	jd = *(*float64)(unsafe.Add(a, uint32(aF+aH+Z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = jd
Q:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = b2
	Fn10157(m, b+2064, b+1536, 125312, 3253992)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = fB
	Fn9067(m, b+1808, b+1520)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = fD
	as = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = as
	dm = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = dm
	if base.I32_wrap_i64(as) != 4 {
		goto R
	}
	b4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = b4
	b5 = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = b4
	Fn9085(m, b+2016, b+1504)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
S:
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fH
	Fn9558(m, b+2000, b+1488, b+1472)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
T:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+2056))
	if dE == 0 {
		goto U
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fL
	Fn9166(m, b+1984, b+1456, 125312, b+1440, 3254064, 1)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = fP
	aI = 0
	je = *(*float64)(unsafe.Add(a, uint32(l2)))
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fQ == 7 {
		goto V
	}
	i = aI
W:
	if i == 0 {
		j = aI
		goto X
	}
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = dG
X:
	if j == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[5])))
	if int32(uint32(aa)>>16) != j {
		goto h
	}
	dH = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	aJ = c + dH
	aK = aa & 65535
	aL = aK << 3
	fR = int64(*(*uint8)(unsafe.Add(a, uint32(aJ+aK+aL&524224))))
	aM = aJ + aL + aa&65528 + 8
	b7 = fR
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = b7
	jf = *(*float64)(unsafe.Add(a, uint32(aM)))
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = jf
	aN = 0
	jg = *(*float64)(unsafe.Add(a, uint32(l2)))
	fV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fV == 7 {
		goto Z
	}
	k = aN
aa:
	if k == 0 {
		l = aN
		goto ab
	}
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = dJ
ab:
	if l == 0 {
		goto i
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[6])))
	if int32(uint32(ab)>>16) != l {
		goto i
	}
	dK = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	aO = c + dK
	aP = ab & 65535
	aQ = aP << 3
	fW = int64(*(*uint8)(unsafe.Add(a, uint32(aO+aP+aQ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = fW
	jh = *(*float64)(unsafe.Add(a, uint32(aO+aQ+ab&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = jh
ac:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = b8
	Fn10157(m, b+2032, b+1392, 125312, 3254280)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	f2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = f4
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = f1
	Fn9870(m, b+1776, b+1376, b+1360, b+1344)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	dn = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	if ca != 1 {
		goto ad
	}
	if base.F64_eq(dn, float64(35)) != 0 {
		goto j
	}
k:
	aA = float64(1)
	aB = float64(0)
ae:
	br = 0
	jF = *(*float64)(unsafe.Add(a, uint32(l2)))
	hB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hB == 7 {
		goto af
	}
	F = br
ag:
	if F == 0 {
		G = br
		goto ah
	}
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(c+F)+6)))
	G = eF
ah:
	if G == 0 {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+3255504+G<<2&28)))
	if int32(uint32(ak)>>16) != G {
		goto l
	}
	eG = *(*int32)(unsafe.Add(a, uint32(c+F)+12))
	bs = c + eG
	bt = ak & 65535
	bu = bt << 3
	hC = int64(*(*uint8)(unsafe.Add(a, uint32(bs+bt+bu&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = hC
	jG = *(*float64)(unsafe.Add(a, uint32(bs+bu+ak&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = jG
ai:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cN
	Fn10157(m, b+1808, b+1312, 125312, 3255576)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = cP
	eJ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if eJ != 72 {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = 1
	jH = *(*float64)(unsafe.Add(a, uint32(l2)))
	eK = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(jH))))
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_u(eK)
ak:
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	if hH != 1 {
		goto m
	}
	hI = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	if hI != 1 {
		goto m
	}
	jI = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	jJ = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	if base.F64_lt(jI, jJ) != 0 {
		goto n
	}
	f = aB
c:
	dr = float64(0)
	if base.F64_gt(f, dr)|base.F64_lt(f, dr) != 1 {
		goto b
	}
	bJ = 0
	jS = *(*float64)(unsafe.Add(a, uint32(l2)))
	im = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if im == 7 {
		goto al
	}
	O = bJ
am:
	if O == 0 {
		P = bJ
		goto an
	}
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+O)+6)))
	P = e6
an:
	if P == 0 {
		goto o
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+P<<2&28)+uint32(_consts[7])))
	if int32(uint32(ao)>>16) != P {
		goto o
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(c+O)+12))
	bK = c + e7
	bL = ao & 65535
	bM = bL << 3
	in = int64(*(*uint8)(unsafe.Add(a, uint32(bK+bL+bM&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = in
	jT = *(*float64)(unsafe.Add(a, uint32(bK+bM+ao&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = jT
ao:
	iq = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = it
	bN = 0
	jU = *(*float64)(unsafe.Add(a, uint32(l2)))
	iu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iu == 7 {
		goto ap
	}
	Q = bN
aq:
	if Q == 0 {
		R = bN
		goto ar
	}
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+Q)+6)))
	R = e9
ar:
	if R == 0 {
		goto p
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+R<<2&28)+uint32(_consts[8])))
	if int32(uint32(ap)>>16) != R {
		goto p
	}
	fa = *(*int32)(unsafe.Add(a, uint32(c+Q)+12))
	bO = c + fa
	bP = ap & 65535
	bQ = bP << 3
	iv = int64(*(*uint8)(unsafe.Add(a, uint32(bO+bP+bQ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = iv
	jV = *(*float64)(unsafe.Add(a, uint32(bO+bQ+ap&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = jV
as:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c6
	Fn10157(m, b+1808, b+992, 125312, 3256224)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = c9
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = iB
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = c8
	Fn9874(m, b+1840, b+976, b+960, b+944)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	da = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = da
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = da
	bR = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(bR)
	bS = c + bR
	db = int64(*(*uint8)(unsafe.Add(a, uint32(bS)+1024)))
	jW = *(*float64)(unsafe.Add(a, uint32(bS)+1016))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = jW
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = db
	iC = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = iE
	Fn9878(m, b+1824, b+928, b+912)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	bT = 0
	jX = *(*float64)(unsafe.Add(a, uint32(l2)))
	iF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iF == 7 {
		goto at
	}
	S = bT
au:
	if S == 0 {
		T = bT
		goto av
	}
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(c+S)+6)))
	T = ff
av:
	if T == 0 {
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+T<<2&28)+uint32(_consts[9])))
	if int32(uint32(aq)>>16) != T {
		goto q
	}
	fg = *(*int32)(unsafe.Add(a, uint32(c+S)+12))
	bU = c + fg
	bV = aq & 65535
	bW = bV << 3
	iG = int64(*(*uint8)(unsafe.Add(a, uint32(bU+bV+bW&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = iG
	jY = *(*float64)(unsafe.Add(a, uint32(bU+bW+aq&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = jY
aw:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dc
	Fn10157(m, b+1808, b+880, 125312, 3256368)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = de
	Fn9067(m, b+1808, b+864)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = az
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = dg
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = iK
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = az
	if base.I32_wrap_i64(az) != 4 {
		goto ax
	}
	dh = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = dh
	di = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = di
	Fn9085(m, b+1808, b+848)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = dj
	iL = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = iL
	bX = base.B2i32(dj == 1)
ay:
	iM = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	if iM != 1 {
		goto r
	}
	if bX == 0 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 1
	jZ = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	j0 = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_add(jZ, j0)
az:
	fm = *(*int32)(unsafe.Add(a, uint32(b)+1976))
	if fm == 0 {
		goto aA
	}
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = iW
	Fn9166(m, b+1808, b+800, 125312, b+784, 3256440, 1)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	iX = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = iY
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	if 1 < uint64(dk+-1) {
		goto aB
	}
	ds = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	dt = float64(0)
	if base.F64_gt(ds, dt)|base.F64_lt(ds, dt) == 1 {
		goto s
	}
b:
	bY = 0
	j1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	i3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if i3 == 7 {
		goto aC
	}
	U = bY
aD:
	if U == 0 {
		V = bY
		goto aE
	}
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(c+U)+6)))
	V = fr
aE:
	if V == 0 {
		goto t
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+V<<2&28)+uint32(_consts[10])))
	if int32(uint32(ar)>>16) != V {
		goto t
	}
	fs = *(*int32)(unsafe.Add(a, uint32(c+U)+12))
	bZ = c + fs
	b0 = ar & 65535
	b1 = b0 << 3
	i4 = int64(*(*uint8)(unsafe.Add(a, uint32(bZ+b0+b1&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = i4
	j2 = *(*float64)(unsafe.Add(a, uint32(bZ+b1+ar&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = j2
u:
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = dl
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = i7
	if base.I32_wrap_i64(dl) == 0 {
		goto aF
	}
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b))) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = jb
	Fn9166(m, b+1808, b+16, 125312, b, 3256584, 1)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4683506667709530112
v:
	m.G0 = b + 4160
	return
a:
	return
N:
	g = base.I32_trunc_sat_f64_u(jc)
	goto O
g:
	fy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fz
	Fn9162(m, b+1808, b+1552, 245536, 3253920)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto Q
R:
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = 4607182418800017408
	b6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = b6
	if as != b6 {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_add(dm, float64(1))
	goto T
aF:
	Fn10017(m, 42, 96824)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	Fn10017(m, 42, 96824)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	Fn10017(m, 42, 96824)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	Fn10017(m, 42, 96824)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn10017(m, 42, 96824)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	i = base.I32_trunc_sat_f64_u(je)
	goto W
h:
	fS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fT
	Fn9162(m, b+1808, b+1424, 264936, 3254136)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	aM = b + 1808
	b7 = fU
	goto Y
Z:
	k = base.I32_trunc_sat_f64_u(jg)
	goto aa
i:
	fX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fY
	Fn9162(m, b+1808, b+1408, 245536, 3254208)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto ac
j:
	aR = 0
	ji = *(*float64)(unsafe.Add(a, uint32(l2)))
	f5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if f5 == 7 {
		goto aJ
	}
	n = aR
aK:
	if n == 0 {
		o = aR
		goto aL
	}
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = dO
aL:
	if o == 0 {
		goto w
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[11])))
	if int32(uint32(ac)>>16) != o {
		goto w
	}
	dP = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	aS = c + dP
	aT = ac & 65535
	aU = aT << 3
	f6 = int64(*(*uint8)(unsafe.Add(a, uint32(aS+aT+aU&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = f6
	jj = *(*float64)(unsafe.Add(a, uint32(aS+aU+ac&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = jj
aM:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cb
	Fn10157(m, b+1808, b+736, 125312, 3254424)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cd
	Fn9067(m, b+1808, b+720)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = at
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = cf
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = at
	if base.I32_wrap_i64(at) != 4 {
		goto aN
	}
	cg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = cg
	ch = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cg
	Fn9085(m, b+1936, b+704)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	aV = base.B2i32(gb == 1)
aO:
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	if gc != 1 {
		goto x
	}
	if aV == 0 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 1
	jk = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	jl = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_add(jk, jl)
aP:
	dV = *(*int32)(unsafe.Add(a, uint32(b)+1976))
	if dV == 0 {
		goto aI
	}
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = gk
	Fn9166(m, b+1904, b+656, 125312, b+640, 3254496, 1)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	gl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = gm
	aW = 0
	jm = *(*float64)(unsafe.Add(a, uint32(l2)))
	gn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gn == 7 {
		goto aQ
	}
	p = aW
aR:
	if p == 0 {
		q = aW
		goto aS
	}
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = dX
aS:
	if q == 0 {
		goto y
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[12])))
	if int32(uint32(ad)>>16) != q {
		goto y
	}
	dY = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	aX = c + dY
	aY = ad & 65535
	aZ = aY << 3
	gp = int64(*(*uint8)(unsafe.Add(a, uint32(aX+aY+aZ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = gp
	jn = *(*float64)(unsafe.Add(a, uint32(aX+aZ+ad&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = jn
aT:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ci
	a0 = 0
	jo = *(*float64)(unsafe.Add(a, uint32(l2)))
	gs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gs == 7 {
		goto aU
	}
	r = a0
aV:
	if r == 0 {
		s = a0
		goto aW
	}
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = d0
aW:
	if s == 0 {
		goto z
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[13])))
	if int32(uint32(ae)>>16) != s {
		goto z
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	a1 = c + d1
	a2 = ae & 65535
	a3 = a2 << 3
	gt = int64(*(*uint8)(unsafe.Add(a, uint32(a1+a2+a3&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = gt
	jp = *(*float64)(unsafe.Add(a, uint32(a1+a3+ae&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = jp
aX:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ck
	Fn10157(m, b+1952, b+592, 125312, 3254712)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gz = *(*int64)(unsafe.Add(a, uint32(l2)))
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = gy
	Fn9870(m, b+1744, b+576, b+560, b+544)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	do = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	if cm != 1 {
		goto aY
	}
	if base.F64_eq(do, float64(120)) != 0 {
		goto A
	}
	W = float64(10)
d:
	gR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = gS
	a9 = 0
	ju = *(*float64)(unsafe.Add(a, uint32(l2)))
	gT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gT == 7 {
		goto aZ
	}
	v = a9
a0:
	if v == 0 {
		w = a9
		goto a1
	}
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = ed
a1:
	if w == 0 {
		goto B
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[14])))
	if int32(uint32(ag)>>16) != w {
		goto B
	}
	ee = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	ba = c + ee
	bb = ag & 65535
	bc = bb << 3
	gU = int64(*(*uint8)(unsafe.Add(a, uint32(ba+bb+bc&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = gU
	jv = *(*float64)(unsafe.Add(a, uint32(ba+bc+ag&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = jv
a2:
	av = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = av
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = W
	ct = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ct
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = e
	cu = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = e
	cv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cv
	cw = 4683353835593269248
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aw
	gX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gY
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ct
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gZ
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cw
	Fn9924(m, b+1856, b+384, b+368, b+352, b+336, b+320, b+304)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, uint32(b)+1864))
	if eh != 7 {
		goto a3
	}
	jw = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	if base.I32_trunc_sat_f64_u(jw) == 0 {
		goto b
	}
a3:
	g0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = g1
	bd = 0
	jx = *(*float64)(unsafe.Add(a, uint32(l2)))
	g2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if g2 == 7 {
		goto a4
	}
	x = bd
a5:
	if x == 0 {
		y = bd
		goto a6
	}
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = ei
a6:
	if y == 0 {
		goto C
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[15])))
	if int32(uint32(ah)>>16) != y {
		goto C
	}
	ej = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	be = c + ej
	bf = ah & 65535
	bg = bf << 3
	g3 = int64(*(*uint8)(unsafe.Add(a, uint32(be+bf+bg&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = g3
	jy = *(*float64)(unsafe.Add(a, uint32(be+bg+ah&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = jy
a7:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = cx
	bh = 0
	jz = *(*float64)(unsafe.Add(a, uint32(l2)))
	g6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if g6 == 7 {
		goto a8
	}
	z = bh
a9:
	if z == 0 {
		A = bh
		goto ba
	}
	el = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = el
ba:
	if A == 0 {
		goto D
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[16])))
	if int32(uint32(ai)>>16) != A {
		goto D
	}
	em = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	bi = c + em
	bj = ai & 65535
	bk = bj << 3
	g7 = int64(*(*uint8)(unsafe.Add(a, uint32(bi+bj+bk&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = g7
	jA = *(*float64)(unsafe.Add(a, uint32(bi+bk+ai&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = jA
bb:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cz
	Fn10157(m, b+1808, b+256, 125312, 3255216)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cC
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hd
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hc
	Fn9870(m, b+1648, b+240, b+224, b+208)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	dq = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if cD != 1 {
		goto bc
	}
	if base.F64_eq(dq, float64(59)) != 0 {
		goto E
	}
	goto b
ad:
	if base.I32_wrap_i64(ca) != 1 {
		goto k
	}
	if base.I32_trunc_sat_f64_u(dn) != 35 {
		goto k
	}
	goto j
aJ:
	n = base.I32_trunc_sat_f64_u(ji)
	goto aK
w:
	f7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = f8
	Fn9162(m, b+1808, b+752, 245536, 3254352)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto aM
aN:
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = 4607182418800017408
	aV = 1
	goto aO
x:
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = gg
	Fn9558(m, b+1920, b+688, b+672)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	goto aP
aQ:
	p = base.I32_trunc_sat_f64_u(jm)
	goto aR
y:
	gq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = gr
	Fn9162(m, b+1808, b+624, 264936, 3254568)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	goto aT
aU:
	r = base.I32_trunc_sat_f64_u(jo)
	goto aV
z:
	gu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = gv
	Fn9162(m, b+1808, b+608, 245536, 3254640)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	goto aX
A:
	a4 = 0
	jq = *(*float64)(unsafe.Add(a, uint32(l2)))
	gC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gC == 7 {
		goto bd
	}
	t = a4
be:
	if t == 0 {
		u = a4
		goto bf
	}
	d5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = d5
bf:
	if u == 0 {
		goto F
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[17])))
	if int32(uint32(af)>>16) != u {
		goto F
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	a5 = c + d6
	a6 = af & 65535
	a7 = a6 << 3
	gD = int64(*(*uint8)(unsafe.Add(a, uint32(a5+a6+a7&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = gD
	jr = *(*float64)(unsafe.Add(a, uint32(a5+a7+af&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = jr
bg:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cn
	Fn10157(m, b+1808, b+512, 125312, 3254856)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cp
	Fn9067(m, b+1808, b+496)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = au
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = gG
	gH = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1944)))
	js = *(*float64)(unsafe.Add(a, uint32(b)+1920))
	if base.I32_wrap_i64(au) != 4 {
		goto bh
	}
	cr = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = cr
	cs = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cr
	Fn9085(m, b+1888, b+480)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	a8 = base.B2i32(gI == 1)
bi:
	if au != 1 {
		goto G
	}
	if a8 == 0 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 1
	jt = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	*(*float64)(unsafe.Add(a, uint32(b)+1872)) = base.F64_add(js, jt)
bj:
	if gH == 0 {
		goto aH
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gQ
	Fn9166(m, b+1808, b+432, 125312, b+416, 3254928, 1)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	W = float64(16)
	goto d
aY:
	dp = float64(10)
	if base.I32_wrap_i64(cm) != 1 {
		W = dp
		goto d
	}
	if base.I32_trunc_sat_f64_u(do) != 120 {
		W = dp
		goto d
	}
	goto A
bd:
	t = base.I32_trunc_sat_f64_u(jq)
	goto be
F:
	gE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gF
	Fn9162(m, b+1808, b+528, 245536, 3254784)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	goto bg
bh:
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = 4607182418800017408
	a8 = 1
	goto bi
G:
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gM
	Fn9558(m, b+1872, b+464, b+448)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	goto bj
aZ:
	v = base.I32_trunc_sat_f64_u(ju)
	goto a0
B:
	gV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gW
	Fn9162(m, b+1808, b+400, 125784, 3255000)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	goto a2
a4:
	x = base.I32_trunc_sat_f64_u(jx)
	goto a5
C:
	g4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g5
	Fn9162(m, b+1808, b+288, 264936, 3255072)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	goto a7
a8:
	z = base.I32_trunc_sat_f64_u(jz)
	goto a9
D:
	g8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g9
	Fn9162(m, b+1808, b+272, 245536, 3255144)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	goto bb
E:
	bl = 0
	jB = *(*float64)(unsafe.Add(a, uint32(l2)))
	he = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if he == 7 {
		goto bk
	}
	B = bl
bl:
	if B == 0 {
		C = bl
		goto bm
	}
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = eq
bm:
	if C == 0 {
		goto H
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[18])))
	if int32(uint32(aj)>>16) != C {
		goto H
	}
	er = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	bm = c + er
	bn = aj & 65535
	bo = bn << 3
	hf = int64(*(*uint8)(unsafe.Add(a, uint32(bm+bn+bo&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = hf
	jC = *(*float64)(unsafe.Add(a, uint32(bm+bo+aj&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = jC
bn:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cE
	Fn10157(m, b+1808, b+176, 125312, 3255360)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cG
	Fn9067(m, b+1808, b+160)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ax
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = cI
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = hj
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ax
	if base.I32_wrap_i64(ax) != 4 {
		goto bo
	}
	cJ = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = cJ
	cK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cK
	Fn9085(m, b+1808, b+144)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = cL
	hk = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = hk
	bp = base.B2i32(cL == 1)
bp:
	hl = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	if hl != 1 {
		goto I
	}
	if bp == 0 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 1
	jD = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	jE = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_add(jD, jE)
bq:
	ex = *(*int32)(unsafe.Add(a, uint32(b)+1976))
	if ex == 0 {
		goto aG
	}
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hv
	Fn9166(m, b+1808, b+96, 125312, b+80, 3255432, 1)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	hw = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = hx
	ez = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	D = Fn10049(m, ez, 72)
	a = m.M
	E = c + D
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = D + 16
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = bq
	hy = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hz
	Fn10109(m, D, bq, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = base.F64_convert_i32_u(D)
	cM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cM
	hA = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hA
	Fn9100(m, l0, b+48)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	goto v
bc:
	if base.I32_wrap_i64(cD) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(dq) != 59 {
		goto b
	}
	goto E
bk:
	B = base.I32_trunc_sat_f64_u(jB)
	goto bl
H:
	hg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hh
	Fn9162(m, b+1808, b+192, 245536, 3255288)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	goto bn
bo:
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = 4607182418800017408
	bp = 1
	goto bp
I:
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hp
	Fn9558(m, b+1808, b+128, b+112)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	hq = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = hr
	goto bq
aA:
	Fn10017(m, 42, 96824)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
br:
	Fn10017(m, 42, 96824)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	F = base.I32_trunc_sat_f64_u(jF)
	goto ag
l:
	hD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = hE
	Fn9162(m, b+1808, b+1328, 245536, 3255504)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	goto ai
aj:
	hF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = hG
	Fn9872(m, b+1968, b+1296)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	goto ak
n:
	hN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = hO
	bv = 0
	jK = *(*float64)(unsafe.Add(a, uint32(l2)))
	hP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hP == 7 {
		goto bs
	}
	H = bv
bt:
	if H == 0 {
		I = bv
		goto bu
	}
	eO = int32(*(*uint16)(unsafe.Add(a, uint32(c+H)+6)))
	I = eO
bu:
	if I == 0 {
		goto J
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+3255648+I<<2&28)))
	if int32(uint32(al)>>16) != I {
		goto J
	}
	eP = *(*int32)(unsafe.Add(a, uint32(c+H)+12))
	bw = c + eP
	bx = al & 65535
	by = bx << 3
	hQ = int64(*(*uint8)(unsafe.Add(a, uint32(bw+bx+by&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = hQ
	jL = *(*float64)(unsafe.Add(a, uint32(bw+by+al&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = jL
bv:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = cR
	bz = 0
	jM = *(*float64)(unsafe.Add(a, uint32(l2)))
	hT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hT == 7 {
		goto bw
	}
	J = bz
bx:
	if J == 0 {
		K = bz
		goto by
	}
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(c+J)+6)))
	K = eR
by:
	if K == 0 {
		goto K
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+3255720+K<<2&28)))
	if int32(uint32(am)>>16) != K {
		goto K
	}
	eS = *(*int32)(unsafe.Add(a, uint32(c+J)+12))
	bA = c + eS
	bB = am & 65535
	bC = bB << 3
	hU = int64(*(*uint8)(unsafe.Add(a, uint32(bA+bB+bC&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = hU
	jN = *(*float64)(unsafe.Add(a, uint32(bA+bC+am&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = jN
bz:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cT
	Fn10157(m, b+1808, b+1216, 125312, 3255792)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	h0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = h0
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = hZ
	Fn9870(m, b+1600, b+1200, b+1184, b+1168)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	if cX != 1 {
		goto bA
	}
	bD = base.F64_eq(X, float64(59))
	if bD != 0 {
		goto bB
	}
	aC = float64(0)
bC:
	if bD == 0 {
		Y = aC
		goto e
	}
	f = aC
	goto c
m:
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = hM
	eM = Fn10149(m, b+1280, b+1264)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	if eM != -1 {
		f = aB
		goto c
	}
	goto n
bs:
	H = base.I32_trunc_sat_f64_u(jK)
	goto bt
J:
	hR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = hS
	Fn9162(m, b+1808, b+1248, 264936, 3255648)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	goto bv
bw:
	J = base.I32_trunc_sat_f64_u(jM)
	goto bx
K:
	hV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = hW
	Fn9162(m, b+1808, b+1232, 245536, 3255720)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	goto bz
e:
	bE = 0
	jO = *(*float64)(unsafe.Add(a, uint32(l2)))
	h1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if h1 == 7 {
		goto bD
	}
	L = bE
bE:
	if L == 0 {
		N = bE
		goto bF
	}
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(c+L)+6)))
	N = eX
bF:
	if N == 0 {
		goto L
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+3255864+N<<2&28)))
	if int32(uint32(an)>>16) != N {
		goto L
	}
	eY = *(*int32)(unsafe.Add(a, uint32(c+L)+12))
	bF = c + eY
	bG = an & 65535
	bH = bG << 3
	h2 = int64(*(*uint8)(unsafe.Add(a, uint32(bF+bG+bH&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = h2
	jP = *(*float64)(unsafe.Add(a, uint32(bF+bH+an&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = jP
bG:
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cY
	Fn10157(m, b+1808, b+1136, 125312, 3255936)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c0
	Fn9067(m, b+1808, b+1120)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ay
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = c2
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = h6
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ay
	if base.I32_wrap_i64(ay) != 4 {
		goto bH
	}
	c3 = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = c3
	c4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c4
	Fn9085(m, b+1808, b+1104)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = c5
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = h7
	bI = base.B2i32(c5 == 1)
bI:
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	if h8 != 1 {
		goto M
	}
	if bI == 0 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 1
	jQ = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	jR = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_add(jQ, jR)
bJ:
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+1976))
	if e4 == 0 {
		goto br
	}
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ij
	Fn9166(m, b+1808, b+1056, 125312, b+1040, 3256008, 1)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	ik = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = il
	if base.F64_lt(aA, float64(10)) != 0 {
		aA = base.F64_add(aA, float64(1))
		aB = Y
		goto ae
	}
	f = Y
	goto c
bA:
	if base.I32_wrap_i64(cX) != 1 {
		Y = float64(0)
		goto e
	}
	eW = base.B2i32(base.I32_trunc_sat_f64_u(X) == 59)
	if base.I32_trunc_sat_f64_u(X) == 59 {
		goto bK
	}
	aD = float64(0)
bL:
	if base.I32_trunc_sat_f64_u(X) == 59 {
		f = aD
		goto c
	}
	Y = aD
	goto e
bB:
	aC = float64(1)
	goto bC
bK:
	aD = float64(1)
	goto bL
bD:
	L = base.I32_trunc_sat_f64_u(jO)
	goto bE
L:
	h3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = h4
	Fn9162(m, b+1808, b+1152, 245536, 3255864)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	goto bG
bH:
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = 4607182418800017408
	bI = 1
	goto bI
M:
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ic
	Fn9558(m, b+1808, b+1088, b+1072)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	id = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ie
	goto bJ
al:
	O = base.I32_trunc_sat_f64_u(jS)
	goto am
o:
	io = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ip
	Fn9162(m, b+1808, b+1024, 45304, 3256080)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	goto ao
ap:
	Q = base.I32_trunc_sat_f64_u(jU)
	goto aq
p:
	iw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ix
	Fn9162(m, b+1808, b+1008, 245536, 3256152)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	goto as
at:
	S = base.I32_trunc_sat_f64_u(jX)
	goto au
q:
	iH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = iI
	Fn9162(m, b+1808, b+896, 245536, 3256296)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	goto aw
ax:
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = 4607182418800017408
	bX = 1
	goto ay
r:
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = iQ
	Fn9558(m, b+1808, b+832, b+816)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	iR = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = iS
	goto az
s:
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i2
	goto v
aB:
	if dk == 0 {
		goto b
	}
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = i0
	fo = Fn10003(m, b+768)
	a = m.M
	if fo == 0 {
		goto b
	}
	goto s
aC:
	U = base.I32_trunc_sat_f64_u(j1)
	goto aD
t:
	i5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i6
	Fn9162(m, b+1808, b+32, 245536, 3256512)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	goto u
	goto u
}
func Fn5559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bF, b, bG, bH, bI, bJ, bK, bL, bM, bN, F, d, e, G, bO, bP int32
	var bQ, bR, H, f, bS, I, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci int32
	var cj, J, g, K, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, cy, cz, L, h, N, cA, cB, cC, cD, cE, cF, cG, cH, cI int32
	var cJ, o, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var cY, cZ, c0, O, i, P, c1, c2, c3, c4, c5, c6, c7, c8, c9, da int32
	var db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, Q, j, R, dn int32
	var do, dp, p, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC int32
	var dD, q, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR int32
	var dS int32
	var c, S, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6 int64
	var d7, d8, T, U, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek int64
	var V, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez int64
	var W, X, eA, eB, eC, Y, eD, eE, eF, eG, eH, eI, eJ, eK, eL, Z int64
	var eM, eN, eO, eP, aa, ab, eQ, eR, eS, eT, ac, ad, eU, eV, ae, af int64
	var eW, eX, ag, ah, ai, aj, eY, eZ, e0, e1, e2, e3, e4, e5, ak, al int64
	var e6, e7, e8, e9, am, an, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj int64
	var ao, ap, aq, ar, fk, fl, fm, fn, as, at, fo, fp, fq, fr, au, av int64
	var fs, ft, fu, fv, fw, fx, fy, fz, aw, ax, fA, fB, ay, az, aA, aB int64
	var aC, aD, fC, fD, fE, fF, fG, fH, fI, fJ, aE, fK, fL, fM, fN, fO int64
	var fP, fQ, fR, fS, fT, fU, fV, fW, aF, aG, fX, fY, aH, aI, fZ, f0 int64
	var aJ, aK, aL, aM, f1, f2, f3, f4, aN, aO, f5, f6, aP, aQ, f7, f8 int64
	var f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, aR, gj, gk, gl, gm, gn int64
	var gp, gq, gr, gs, gt, gu, gv, gw, aS, aT, gx, gy, gz, gA, gB, gC int64
	var gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, aU, aV, aW, aX, k, aY int64
	var aZ, a0, a1, gN, A, gO, gP, gQ, gR, gS, gT, a2, a3, a4, a5, r int64
	var gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9 int64
	var ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp int64
	var a6, a7, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, a8, hA, hB, hC int64
	var hD, hE, hF, hG, hH, hI, hJ, hK, s, hL, hM, hN, hO, hP, hQ, hR int64
	var a9, ba, hS, hT, hU, hV, bb, bc, hW, hX, bd, be, hY, hZ, h0, h1 int64
	var h2, h3, h4, h5, bf, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih int64
	var ii, bg, bh, ij, ik, il, im, in, io, ip, iq, ir, is, it, iu, bi int64
	var iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, l, iG, iH, bj, bk int64
	var bl, bm, iI, B, iJ, iK, iL, iM, iN, iO, iP, iQ, bn, bo, t, iR int64
	var iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7 int64
	var i8, C, D, i9, ja, jb, jc, u, jd, je, jf, jg, jh, n, ji, jj int64
	var bp, bq, br, bs, jk, E, jl, jm, jn, jo, jp, jq, jr, js, bt, bu int64
	var v, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH int64
	var jI, jJ, jK, bv, bw, jL, jM, jN, jO, w, jP, jQ, jR, jS, jT, bx int64
	var jU, jV, jW, jX, jY, jZ, by, bz, j0, j1, j2, j3, j4, j5, j6, x float64
	var j7, bA, j8, j9, ka, kb, bB, bC, kc, kd, ke, y, kf, bD, kg, z float64
	var kh, bE, ki float64
	bF = m.G0
	b = bF - 5568
	m.G0 = b
	if 33030144 <= uint32(b+3520) {
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bG-(b+3520)) < 131073 {
		goto e
	}
	Fn8678(m, b+3520)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
e:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = c
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if S == c {
		goto f
	}
	if S != 7 {
		goto q
	}
	jU = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(jU) == 0 {
		goto f
	}
q:
	dT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = dU
	Fn10157(m, b+3488, b+2760, 111736, 5210232)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = dY
	Fn10157(m, b+3456, b+2744, 3152, 5210304)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = d2
	Fn10157(m, b+3424, b+2728, 594632, 5210376)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = d8
	Fn10157(m, b+3152, b+2712, 135424, 5210448)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = T
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = ea
	Fn10157(m, b+3408, b+2696, 183536, 5210520)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = eg
	Fn10157(m, b+3360, b+2680, 261408, 5210592)
	a = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = ei
	F = 2
	Fn9120(m, b+3328, F)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	jV = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	e = d + base.I32_trunc_sat_f64_u(jV)
	jW = *(*float64)(unsafe.Add(a, uint32(b)+3376))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = jW
	ej = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ej)
	jX = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = jX
	ek = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(ek)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(F)
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20])))
	if G != 0 {
		goto r
	}
	bO = Fn10115(m, 683504)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(bO)
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = V
	el = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = en
	Fn9394(m, b+3152, b+2664, 2440896, b+2648)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
s:
	eo = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = ev
	Fn9876(m, b+3152, b+2632, b+2616, b+2600, b+2584)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	ew = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = ez
	Fn10157(m, b+3152, b+2568, 683536, 5210664)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = W
	eA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = eB
	H = 2
	Fn9120(m, b+3392, H)
	a = m.M
	jY = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	f = d + base.I32_trunc_sat_f64_u(jY)
	bS = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(bS)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	jZ = *(*float64)(unsafe.Add(a, uint32(b)+3408))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = jZ
	eC = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(eC)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(H)
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[21])))
	if I != 0 {
		goto t
	}
	bT = Fn10115(m, 683560)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = base.F64_convert_i32_u(bT)
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = Y
	eD = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = eF
	Fn9394(m, b+3152, b+2552, 2440968, b+2536)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
u:
	eG = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	eJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = eI
	Fn9870(m, b+3104, b+2520, b+2504, b+2488)
	a = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	if 1 < uint64(Z+-1) {
		goto v
	}
	by = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	bz = float64(0)
	if base.F64_gt(by, bz)|base.F64_lt(by, bz) != 1 {
		goto c
	}
b:
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bx
	*(*int64)(unsafe.Add(a, uint32(l0))) = bx
	m.G0 = b + 5568
	return
a:
	return
f:
	Fn10017(m, 42, 96968)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(G)
	goto s
t:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(I)
	goto u
c:
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = eP
	Fn10157(m, b+3152, b+2456, 139696, 5210736)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = aa
	bY = Fn10129(m, b+2440, 598792, 12)
	a = m.M
	if bY == 0 {
		goto w
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = eT
	Fn10157(m, b+3152, b+2424, 683592, 5210808)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = ac
	eU = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = eV
	Fn10157(m, b+3152, b+2408, 111656, 5210880)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = ae
	eW = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = eX
	Fn10157(m, b+3152, b+2392, 111688, 5210952)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = ah
	ai = 2
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = ai
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = aj
	eY = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	e1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = aj
	Fn9933(m, b+3152, b+2376, b+2360, b+2344, b+2328, b+2312)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	goto b
v:
	if Z == 0 {
		goto c
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = eN
	bW = Fn10003(m, b+2472)
	a = m.M
	if bW != 0 {
		goto b
	}
	goto c
w:
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = e5
	Fn10157(m, b+3152, b+2296, 139696, 5211024)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = ak
	b4 = Fn10129(m, b+2280, 595240, 10)
	a = m.M
	if b4 == 0 {
		goto x
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = e9
	Fn10157(m, b+3152, b+2264, 683616, 5211096)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = am
	fa = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = fb
	Fn10157(m, b+3376, b+2248, 3152, 5211168)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ff = *(*int64)(unsafe.Add(a, uint32(l3)))
	fg = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = fe
	Fn9870(m, b+3152, b+2232, b+2216, b+2200)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = fj
	Fn10157(m, b+3152, b+2184, 594632, 5211240)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = ao
	Fn10157(m, b+3152, b+2168, 139696, 5211312)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = aq
	ca = Fn10129(m, b+2152, 593944, 8)
	a = m.M
	if ca == 0 {
		goto y
	}
	fk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = fn
	Fn10157(m, b+3152, b+2136, 683632, 5211384)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = as
	fo = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = fp
	Fn10157(m, b+3344, b+2120, 594632, 5211456)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = fr
	Fn10157(m, b+3152, b+2104, 594416, 5211528)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = av
	fs = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	fv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = fu
	Fn9870(m, b+3152, b+2088, b+2072, b+2056)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
y:
	fw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = fz
	Fn10157(m, b+3152, b+2040, 135424, 5211600)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = aw
	fA = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = fB
	Fn10157(m, b+3152, b+2024, 594632, 5211672)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ay
	Fn10157(m, b+3152, b+2008, 594416, 5211744)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = aA
	Fn10157(m, b+3152, b+1992, 183536, 5211816)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = aC
	fC = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = fF
	Fn10157(m, b+3296, b+1976, 261408, 5211888)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = fH
	J = 2
	Fn9120(m, b+3264, J)
	a = m.M
	j0 = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	g = d + base.I32_trunc_sat_f64_u(j0)
	j1 = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = j1
	fI = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(fI)
	j2 = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = j2
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(fJ)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(J)
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[22])))
	if K != 0 {
		goto z
	}
	ck = Fn10115(m, 683656)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = base.F64_convert_i32_u(ck)
	aE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aE
	fK = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = fM
	Fn9394(m, b+3152, b+1960, 2441040, b+1944)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
A:
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	fQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	fR = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fU
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = fQ
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fP
	Fn9876(m, b+3152, b+1928, b+1912, b+1896, b+1880)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto b
x:
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = fW
	Fn10157(m, b+3152, b+1864, 139696, 5211960)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = aF
	co = Fn10129(m, b+1848, 617064, 12)
	a = m.M
	if co != 0 {
		goto B
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fY
	Fn10157(m, b+3152, b+1832, 139696, 5212032)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = aH
	cq = Fn10129(m, b+1816, 614936, 14)
	a = m.M
	if cq == 0 {
		goto C
	}
B:
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f0
	Fn10157(m, b+3152, b+1800, 594632, 5212104)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = aJ
	Fn10157(m, b+3152, b+1784, 139696, 5212176)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = aL
	Fn5550(m, b+3056, b, b+1768)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)+3064))
	if cu != 7 {
		goto b
	}
	j3 = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	if base.I32_trunc_sat_f64_u(j3) != 0 {
		goto b
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = f4
	Fn10157(m, b+3152, b+1752, 135424, 5212248)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = aN
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = f6
	Fn10157(m, b+3152, b+1736, 594632, 5212320)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = aP
	Fn10157(m, b+3312, b+1720, 594416, 5212392)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = f8
	Fn10157(m, b+3296, b+1704, 183536, 5212464)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ge
	Fn10157(m, b+3248, b+1688, 261408, 5212536)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = gg
	L = 2
	Fn9120(m, b+3216, L)
	a = m.M
	j4 = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	h = d + base.I32_trunc_sat_f64_u(j4)
	j5 = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = j5
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(gh)
	j6 = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = j6
	gi = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(gi)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(L)
	N = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[23])))
	if N != 0 {
		goto D
	}
	cA = Fn10115(m, 683720)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = base.F64_convert_i32_u(cA)
	aR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = aR
	gj = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gl
	Fn9394(m, b+3152, b+1672, 2441112, b+1656)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
E:
	gm = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	gq = *(*int64)(unsafe.Add(a, uint32(l3)))
	gr = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gq
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = gp
	Fn9876(m, b+3152, b+1640, b+1624, b+1608, b+1592)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto b
z:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(K)
	goto A
C:
	gv = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = gw
	Fn10157(m, b+3152, b+1576, 139696, 5212608)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = aS
	cE = Fn10129(m, b+1560, 602312, 11)
	a = m.M
	if cE == 0 {
		goto F
	}
	gx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gA
	Fn10157(m, b+3376, b+1544, 683616, 5212680)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = gE
	Fn10157(m, b+3344, b+1528, 3152, 5212752)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	gI = *(*int64)(unsafe.Add(a, uint32(l3)))
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = gK
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = gI
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = gH
	Fn9870(m, b+3152, b+1512, b+1496, b+1480)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = gM
	Fn10157(m, b+3152, b+1464, 594632, 5212824)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = aU
	Fn10157(m, b+3152, b+1448, 137896, 5212896)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = aX
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = aW
	o = b + 1432
	aY = *(*int64)(unsafe.Add(a, uint32(o)+8))
	aZ = aY + -1
	if 3 < uint64(aZ) {
		goto g
	}
	switch base.I32_wrap_i64(aZ) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto G
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(o)))
	if 18444492273895866367 < uint64(a0) {
		goto H
	}
	a1 = a0
I:
	A = a1
h:
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = A
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = gT
	cK = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn9927(m, b+3152, 2, cK+7355, b+1416, l1, b+1400, b+1384, 1, b+2984)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = a2
	Fn9115(m, b+3152, b+1368)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = a4
	Fn10116(m, b+1352)
	a = m.M
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = r
	gU = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = gV
	cN = Fn9956(m, b+1336, b+1320, 0)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	if cN != 0 {
		goto J
	}
K:
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = gX
	Fn9957(m, b+3312, b+1304)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = gZ
	cQ = Fn9958(m, b+1288)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if cQ == 0 {
		goto L
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = g1
	Fn9477(m, b+3152, b+1272)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = g3
L:
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = g7
	Fn10157(m, b+3296, b+1256, 594632, 5212968)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = g9
	Fn10157(m, b+3280, b+1240, 139696, 5213040)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = hb
	cV = Fn10129(m, b+1224, 593944, 8)
	a = m.M
	if cV == 0 {
		goto M
	}
	hc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = hf
	Fn10157(m, b+3248, b+1208, 683632, 5213112)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	hg = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	hj = *(*int64)(unsafe.Add(a, uint32(l3)))
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = hl
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = hj
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = hi
	Fn9870(m, b+3152, b+1192, b+1176, b+1160)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
M:
	hm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = hp
	Fn10157(m, b+3152, b+1144, 135424, 5213184)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = a6
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = hr
	Fn10157(m, b+3152, b+1128, 183536, 5213256)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = hx
	Fn10157(m, b+3200, b+1112, 261408, 5213328)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	j8 = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	hy = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	O = 2
	Fn9120(m, b+3184, O)
	a = m.M
	j9 = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	i = d + base.I32_trunc_sat_f64_u(j9)
	ka = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = ka
	hz = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(hz)
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(hy)
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = j8
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(O)
	P = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[24])))
	if P != 0 {
		goto N
	}
	c1 = Fn10115(m, 683752)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2952)) = base.F64_convert_i32_u(c1)
	a8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = a8
	hA = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = hC
	Fn9394(m, b+3152, b+1096, 2441184, b+1080)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
O:
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	hG = *(*int64)(unsafe.Add(a, uint32(l3)))
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = hK
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = hG
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = hF
	Fn9876(m, b+3152, b+1064, b+1048, b+1032, b+1016)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = s
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = hM
	c4 = Fn9956(m, b+1000, b+984, 0)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	if c4 == 0 {
		goto K
	}
J:
	hN = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	if hN != 0 {
		goto P
	}
	kb = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	if base.I32_trunc_sat_f64_u(kb) == 0 {
		goto b
	}
P:
	Fn10117(m)
	a = m.M
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = hP
	Fn9116(m, b+3152, b+968)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto b
D:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(N)
	goto E
F:
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = hR
	Fn10157(m, b+3152, b+952, 139696, 5213400)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = a9
	c8 = Fn10129(m, b+936, 595144, 12)
	a = m.M
	if c8 == 0 {
		goto Q
	}
	hS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = hV
	Fn10157(m, b+3152, b+920, 683784, 5213472)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = bb
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hX
	Fn10157(m, b+3152, b+904, 594632, 5213544)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bd
	Fn10157(m, b+3312, b+888, 594416, 5213616)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hZ
	Fn10157(m, b+3296, b+872, 183536, 5213688)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	h3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = h5
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = h3
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = h2
	Fn9870(m, b+2936, b+856, b+840, b+824)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	if 1 < uint64(bf+-1) {
		goto R
	}
	bB = *(*float64)(unsafe.Add(a, uint32(b)+2936))
	bC = float64(0)
	if base.F64_gt(bB, bC)|base.F64_lt(bB, bC) == 1 {
		goto i
	}
d:
	ie = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ii
	Fn10157(m, b+3152, b+744, 135424, 5213904)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = bg
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ik
	Fn10157(m, b+3232, b+728, 594632, 5213976)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	il = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = im
	Fn10157(m, b+3216, b+712, 594416, 5214048)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	in = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = io
	Fn10157(m, b+3200, b+696, 183536, 5214120)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = is
	Fn10157(m, b+3152, b+680, 261408, 5214192)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	kc = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	it = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	Q = 2
	Fn9120(m, b+3168, Q)
	a = m.M
	kd = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	j = d + base.I32_trunc_sat_f64_u(kd)
	ke = *(*float64)(unsafe.Add(a, uint32(b)+3184))
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = ke
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(iu)
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(it)
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = kc
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(Q)
	R = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[25])))
	if R != 0 {
		goto S
	}
	dn = Fn10115(m, 683800)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2920)) = base.F64_convert_i32_u(dn)
	bi = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bi
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ix
	Fn9394(m, b+3152, b+664, 2441256, b+648)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
T:
	iy = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	iB = *(*int64)(unsafe.Add(a, uint32(l3)))
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = iF
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = iB
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = iA
	Fn9876(m, b+3152, b+632, b+616, b+600, b+584)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
U:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = l
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = iH
	p = b + 568
	bj = *(*int64)(unsafe.Add(a, uint32(p)+8))
	bk = bj + -1
	if 3 < uint64(bk) {
		goto j
	}
	switch base.I32_wrap_i64(bk) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto V
	}
	bl = *(*int64)(unsafe.Add(a, uint32(p)))
	if 18444492273895866367 < uint64(bl) {
		goto W
	}
	bm = bl
X:
	B = bm
k:
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = B
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = iO
	dq = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn9927(m, b+3376, 2, dq+7352, b+552, l1, b+536, b+520, 1, b+2864)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = iQ
	Fn9115(m, b+3152, b+504)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bn
	Fn10116(m, b+488)
	a = m.M
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = t
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = iS
	dt = Fn9956(m, b+472, b+456, 0)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	if dt != 0 {
		goto Y
	}
Z:
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = iU
	Fn9957(m, b+3152, b+440)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = iY
	dw = Fn9958(m, b+424)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	if dw == 0 {
		goto aa
	}
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = i0
	Fn9477(m, b+3152, b+408)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = i2
aa:
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i8
	Fn10157(m, b+3152, b+392, 683616, 5214264)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = C
	i9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = jc
	Fn9870(m, b+3152, b+376, b+360, b+344)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = u
	jd = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = je
	dB = Fn9956(m, b+328, b+312, 0)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	if dB == 0 {
		goto Z
	}
Y:
	jf = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if jf != 0 {
		goto ab
	}
	kg = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	if base.I32_trunc_sat_f64_u(kg) == 0 {
		goto b
	}
ab:
	Fn10117(m)
	a = m.M
	jg = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = jh
	Fn9116(m, b+3152, b+296)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	goto b
l:
	A = aY<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(bA)) | -2251799813685248
	goto h
g:
	j7 = *(*float64)(unsafe.Add(a, uint32(o)))
	bA = j7
	goto l
G:
	x = *(*float64)(unsafe.Add(a, uint32(o)))
	if base.F64_ge(x, float64(0)) == 0 {
		goto ac
	}
	if base.F64_lt(x, float64(4.294967296e+09)) != 0 {
		bA = x
		goto l
	}
ac:
	gN = Fn9997(m, x)
	a = m.M
	A = gN
	goto h
H:
	a1 = 9221120237041090560
	goto I
N:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(P)
	goto O
Q:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = n
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = jj
	q = b + 280
	bp = *(*int64)(unsafe.Add(a, uint32(q)+8))
	bq = bp + -1
	if 3 < uint64(bq) {
		goto m
	}
	switch base.I32_wrap_i64(bq) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto ad
	}
	br = *(*int64)(unsafe.Add(a, uint32(q)))
	if 18444492273895866367 < uint64(br) {
		goto ae
	}
	bs = br
af:
	E = bs
n:
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = E
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = jq
	dE = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn9927(m, b+3376, 2, dE+7352, b+264, l1, b+248, b+232, 1, b+2792)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	jr = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = js
	Fn9115(m, b+3152, b+216)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bt
	Fn10116(m, b+200)
	a = m.M
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = v
	jt = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ju
	dH = Fn9956(m, b+184, b+168, 0)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	if dH != 0 {
		goto ag
	}
ah:
	jv = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = jw
	Fn9957(m, b+3152, b+152)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	jx = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = jA
	dK = Fn9958(m, b+136)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	if dK == 0 {
		goto ai
	}
	jB = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jC
	Fn9477(m, b+3152, b+120)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	jD = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = jE
ai:
	jF = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jK
	Fn10157(m, b+3296, b+104, 683616, 5214336)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bv
	jL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	jM = *(*int64)(unsafe.Add(a, uint32(l3)))
	jN = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jO
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jM
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jL
	Fn9870(m, b+3152, b+88, b+72, b+56)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	jP = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jQ
	dP = Fn9956(m, b+40, b+24, 0)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	if dP == 0 {
		goto ah
	}
ag:
	jR = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if jR != 0 {
		goto aj
	}
	ki = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	if base.I32_trunc_sat_f64_u(ki) == 0 {
		goto b
	}
aj:
	Fn10117(m)
	a = m.M
	jS = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = jT
	Fn9116(m, b+3152, b+8)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto b
i:
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = h9
	Fn10157(m, b+3280, b+792, 594632, 5213760)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ib
	Fn10157(m, b+3264, b+776, 139696, 5213832)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = id
	dh = Fn10129(m, b+760, 593944, 8)
	a = m.M
	if dh != 0 {
		goto U
	}
	goto d
R:
	if bf == 0 {
		goto d
	}
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = h7
	de = Fn10003(m, b+808)
	a = m.M
	if de == 0 {
		goto d
	}
	goto i
S:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(R)
	goto T
o:
	B = bj<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(bD)) | -2251799813685248
	goto k
j:
	kf = *(*float64)(unsafe.Add(a, uint32(p)))
	bD = kf
	goto o
V:
	y = *(*float64)(unsafe.Add(a, uint32(p)))
	if base.F64_ge(y, float64(0)) == 0 {
		goto ak
	}
	if base.F64_lt(y, float64(4.294967296e+09)) != 0 {
		bD = y
		goto o
	}
ak:
	iI = Fn9997(m, y)
	a = m.M
	B = iI
	goto k
W:
	bm = 9221120237041090560
	goto X
p:
	E = bp<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(bE)) | -2251799813685248
	goto n
m:
	kh = *(*float64)(unsafe.Add(a, uint32(q)))
	bE = kh
	goto p
ad:
	z = *(*float64)(unsafe.Add(a, uint32(q)))
	if base.F64_ge(z, float64(0)) == 0 {
		goto al
	}
	if base.F64_lt(z, float64(4.294967296e+09)) != 0 {
		bE = z
		goto p
	}
al:
	jk = Fn9997(m, z)
	a = m.M
	E = jk
	goto n
ae:
	bs = 9221120237041090560
	goto af
}
func Fn8044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var cT, a, cU, cV, f, aa, c, g, cW, h, y, cX, ab, ac, ad, cY int32
	var cZ, c0, ae, i, c1, c2, af, j, c3, c4, e, ag, ah, c5, ai, aj int32
	var c6, c7, c8, ak, al, c9, am, k, da, db, an, ao, dc, ap, l, dd int32
	var de, aq, ar, df, dg, dh, as, di, dj, dk, dl, dm, dn, do, dp, dq int32
	var dr, ds, at, n, dt, du, au, o, dv, dw, dx, av, z, dy, aw, dz int32
	var dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, ax, dK, dL, dM, dN, dO int32
	var dP, dQ, dR, dS, dT, dU, dV, ay, p, dW, q, A, dX, az, aA, aB int32
	var dY, dZ, d0, aC, d1, aD, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb int32
	var ec, aE, ed, aF, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep int32
	var d, eq, er, es, et, aG, aH, B, eu, ev, ew, aI, ex, aJ, ey, ez int64
	var eA, eB, eC, aK, eD, aL, eE, aM, aN, eF, eG, eH, eI, aO, aP, aQ int64
	var eJ, eK, eL, eM, eN, aR, aS, r, aT, eO, eP, eQ, eR, eS, eT, eU int64
	var aU, aV, s, aW, eV, eW, eX, aX, eY, aY, eZ, e0, e1, e2, e3, aZ int64
	var a0, a1, e4, e5, e6, e7, e8, a2, e9, a3, fa, a4, a5, fb, fc, a6 int64
	var a7, a8, fd, fe, ff, fg, fh, a9, ba, t, bb, bc, fi, fj, bd, fk int64
	var be, bf, C, D, bg, bh, fl, fm, bi, bj, fn, fo, fp, fq, fr, fs int64
	var ft, fu, bk, fv, fw, bl, bm, E, F, bn, bo, fx, fy, fz, fA, bp int64
	var bq, br, bs, bt, bu, fB, fC, bv, bw, fD, fE, fF, fG, fH, fI, fJ int64
	var fK, bx, fL, fM, by, fN, bz, fO, bA, bB, fP, fQ, fR, fS, bC, fT int64
	var bD, fU, bE, bF, fV, fW, fX, fY, bG, bH, bI, fZ, f0, u, f1, bJ int64
	var bK, G, H, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge int64
	var gf, gg, gh, gi, gj, gk, gl, bL, gm, gn, bM, bN, I, J, gp, gq int64
	var gr, gs, gt, gu, gv, gw, bO, bP, K, L, gx, gy, gz, gA, gB, gC int64
	var gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, bQ, bR, bS, bT int64
	var bU, bV, gP, gQ, gR, gS, bW, bX, gT, gU, gV, gW, gX, gY, gZ, g0 int64
	var bY, g1, g2, bZ, b0, N, O, b1, b2, g3, g4, g5, g6, b3, b4, b5 int64
	var b6, g7, g8, g9, ha, hb, hc, b7, b8, hd, he, hf, hg, hh, hi, b9 int64
	var v, ca, cb, cc, hj, hk, hl, hm, hn, ho, cd, ce, P, hp, hq, hr int64
	var Q, cf, cg, R, S, hs, ht, hu, hv, hw, hx, w, hy, hz, hA, hB int64
	var hC, hD, hE, hF, hG, hH, ch, hI, hJ, ci, cj, T, U, hK, hL, hM int64
	var hN, hO, hP, ck, cl, cm, cn, hQ, hR, hS, hT, hU, hV, x, hW, hX int64
	var hY, hZ, h0, h1, h2, h3, h4, h5, V, co, cp, W, X, h6, h7, h8 int64
	var h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip int64
	var iq, cq, ir, is, cr, cs, Y, Z, it, iu, iv, iw, ix, iy, iz, iA int64
	var ct, cu, cv, cw, iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM int64
	var iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0 int64
	var i1, i2, cx, cy, cz, i3, i4, cA, i5, i6, i7, i8, i9, cB, ja, jb float64
	var jc, cC, jd, je, jf, jg, cD, cE, cF, cG, cH, jh, ji, cI, jj, jk float64
	var jl, jm, cJ, cK, jn, cL, cM, jo, jp, cN, cO, jq, cP, cQ, jr, cR float64
	var cS float64
	cT = m.G0
	a = cT - 5184
	m.G0 = a
	if 33030144 <= uint32(a+3136) {
		goto h
	}
	cU = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(cU-(a+3136)) < 131073 {
		goto h
	}
	Fn8678(m, a+3136)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
h:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = d
	f = Fn10114(m, l1, 1)
	b = m.M
	aa = 0
	c = *(*int32)(unsafe.Add(b, _consts[1]))
	i1 = *(*float64)(unsafe.Add(b, uint32(l3)))
	eq = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if eq == 7 {
		goto H
	}
	g = aa
I:
	if g == 0 {
		h = aa
		goto J
	}
	cW = int32(*(*uint16)(unsafe.Add(b, uint32(c+g)+6)))
	h = cW
J:
	if h == 0 {
		goto i
	}
	y = *(*int32)(unsafe.Add(b, uint32(c+h<<2&28)+uint32(_consts[26])))
	if int32(uint32(y)>>16) != h {
		goto i
	}
	cX = *(*int32)(unsafe.Add(b, uint32(c+g)+12))
	ab = c + cX
	ac = y & 65535
	ad = ac << 3
	er = int64(*(*uint8)(unsafe.Add(b, uint32(ab+ac+ad&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = er
	i2 = *(*float64)(unsafe.Add(b, uint32(ab+ad+y&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+2928)) = i2
K:
	aG = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = aG
	Fn10157(m, a+3088, a+2480, 466240, 4227576)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = B
	eu = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = eu
	if 1 < uint64(B+-1) {
		goto L
	}
	cx = *(*float64)(unsafe.Add(b, uint32(a)+3088))
	cy = float64(0)
	if base.F64_gt(cx, cy)|base.F64_lt(cx, cy) == 1 {
		goto j
	}
k:
	aK = 37
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = aK
	af = *(*int32)(unsafe.Add(b, uint32(c+f)))
	cA = base.F64_convert_i32_u(af)
	*(*float64)(unsafe.Add(b, uint32(a)+3088)) = cA
	j = c + af
	eD = int64(*(*uint8)(unsafe.Add(b, uint32(j)+96)))
	i5 = *(*float64)(unsafe.Add(b, uint32(j)+88))
	*(*float64)(unsafe.Add(b, uint32(a)+3056)) = i5
	*(*float64)(unsafe.Add(b, uint32(a)+3040)) = cA
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = eD
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = aK
	aL = int64(*(*uint8)(unsafe.Add(b, uint32(j)+16)))
	i6 = *(*float64)(unsafe.Add(b, uint32(j)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+3024)) = i6
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = aL
	eE = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = eE
	Fn10157(m, a+2928, a+2400, 467888, 4227720)
	b = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = aN
	eF = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = eG
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = aM
	Fn9878(m, a+2928, a+2384, a+2368)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = eI
M:
	aO = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = 37
	aP = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	e = c + f
	ag = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*float64)(unsafe.Add(b, uint32(a)+3104)) = base.F64_convert_i32_u(ag)
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = aP
	ah = c + ag
	aQ = int64(*(*uint8)(unsafe.Add(b, uint32(ah)+416)))
	i7 = *(*float64)(unsafe.Add(b, uint32(ah)+408))
	*(*float64)(unsafe.Add(b, uint32(a)+3088)) = i7
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = aQ
	eJ = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = eK
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = aO
	eL = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = eL
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = aQ
	Fn9898(m, a+2928, a+2352, a+2336, a+2320)
	b = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(l4)+8)) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(l4))) = eN
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = 37
	ai = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*float64)(unsafe.Add(b, uint32(a)+3104)) = base.F64_convert_i32_u(ai)
	aj = c + ai
	aR = int64(*(*uint8)(unsafe.Add(b, uint32(aj)+128)))
	i8 = *(*float64)(unsafe.Add(b, uint32(aj)+120))
	*(*float64)(unsafe.Add(b, uint32(a)+3088)) = i8
	aS = 4691797672577728512
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = aS
	r = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = r
	aT = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = aR
	eO = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = eO
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = r
	eP = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = eQ
	Fn9876(m, a+2928, a+2304, a+2288, a+2272, a+2256)
	b = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	c7 = *(*int32)(unsafe.Add(b, uint32(e)))
	eR = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = eS
	Fn8043(m, a+2928, c7, a+2240)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(l4)+8)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(l4))) = eU
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = 37
	ak = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*float64)(unsafe.Add(b, uint32(a)+3104)) = base.F64_convert_i32_u(ak)
	al = c + ak
	aU = int64(*(*uint8)(unsafe.Add(b, uint32(al)+128)))
	i9 = *(*float64)(unsafe.Add(b, uint32(al)+120))
	*(*float64)(unsafe.Add(b, uint32(a)+3088)) = i9
	aV = 4691800421356797952
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = aV
	s = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = s
	aW = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = aU
	eV = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = eV
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = s
	eW = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = eX
	Fn9876(m, a+2928, a+2224, a+2208, a+2192, a+2176)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	aX = 37
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = aX
	am = *(*int32)(unsafe.Add(b, uint32(e)))
	cB = base.F64_convert_i32_u(am)
	*(*float64)(unsafe.Add(b, uint32(a)+3104)) = cB
	k = c + am
	eY = int64(*(*uint8)(unsafe.Add(b, uint32(k)+96)))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = eY
	ja = *(*float64)(unsafe.Add(b, uint32(k)+88))
	*(*float64)(unsafe.Add(b, uint32(a)+3088)) = ja
	*(*float64)(unsafe.Add(b, uint32(a)+3056)) = cB
	aY = int64(*(*uint8)(unsafe.Add(b, uint32(k)+16)))
	jb = *(*float64)(unsafe.Add(b, uint32(k)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+3040)) = jb
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = aY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = eZ
	Fn10157(m, a+3024, a+2160, 467632, 4228656)
	b = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = e1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = e3
	Fn9878(m, a+2928, a+2144, a+2128)
	b = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = 37
	an = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*float64)(unsafe.Add(b, uint32(a)+2992)) = base.F64_convert_i32_u(an)
	ao = c + an
	a1 = int64(*(*uint8)(unsafe.Add(b, uint32(ao)+432)))
	jc = *(*float64)(unsafe.Add(b, uint32(ao)+424))
	*(*float64)(unsafe.Add(b, uint32(a)+2976)) = jc
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = a1
	e4 = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = e5
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = aZ
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = e6
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = a1
	Fn9898(m, a+2928, a+2112, a+2096, a+2080)
	b = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(l4)+8)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(l4))) = e8
	a2 = 37
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = a2
	ap = *(*int32)(unsafe.Add(b, uint32(e)))
	cC = base.F64_convert_i32_u(ap)
	*(*float64)(unsafe.Add(b, uint32(a)+3104)) = cC
	l = c + ap
	e9 = int64(*(*uint8)(unsafe.Add(b, uint32(l)+96)))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = e9
	jd = *(*float64)(unsafe.Add(b, uint32(l)+88))
	*(*float64)(unsafe.Add(b, uint32(a)+3088)) = jd
	*(*float64)(unsafe.Add(b, uint32(a)+3056)) = cC
	a3 = int64(*(*uint8)(unsafe.Add(b, uint32(l)+16)))
	je = *(*float64)(unsafe.Add(b, uint32(l)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+3040)) = je
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = a3
	fa = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = fa
	Fn10157(m, a+2928, a+2064, 467744, 4228728)
	b = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = a5
	fb = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = fb
	fc = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = fc
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = a4
	Fn9878(m, a+2928, a+2048, a+2032)
	b = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = 37
	aq = *(*int32)(unsafe.Add(b, uint32(e)))
	*(*float64)(unsafe.Add(b, uint32(a)+2992)) = base.F64_convert_i32_u(aq)
	ar = c + aq
	a8 = int64(*(*uint8)(unsafe.Add(b, uint32(ar)+448)))
	jf = *(*float64)(unsafe.Add(b, uint32(ar)+440))
	*(*float64)(unsafe.Add(b, uint32(a)+2976)) = jf
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = a8
	fd = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = fe
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = a6
	ff = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = ff
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = a8
	Fn9898(m, a+2928, a+2016, a+2000, a+1984)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	fg = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(l4)+8)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(l4))) = fh
	a9 = 4691778018807382016
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = a9
	ba = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = ba
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = ba
	Fn9329(m, a+2928, a+1968, a+1952)
	b = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = bc
	fi = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = fj
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = bb
	Fn9888(m, a+2928, a+1936, a+1920)
	b = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = bd
	fk = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = fk
	as = base.I32_wrap_i64(bd)
	if as == 81 {
		goto N
	}
	if as != 72 {
		goto O
	}
	jg = *(*float64)(unsafe.Add(b, uint32(a)+3088))
	di = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(jg))+12))
	if di == 0 {
		goto P
	}
	be = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = be
	Fn10157(m, a+2928, a+1776, 97264, 4228800)
	b = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = D
	bg = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = bg
	bh = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = C
	fl = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = fm
	Fn9870(m, a+3040, a+1760, a+1744, a+1728)
	b = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
Q:
	fr = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = fs
l:
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(l4)+8)) = fJ
	fK = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(l4))) = fK
	bx = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	if 1 < uint64(bx+-1) {
		goto R
	}
	cF = *(*float64)(unsafe.Add(b, uint32(a)+3120))
	cG = float64(0)
	if base.F64_gt(cF, cG)|base.F64_lt(cF, cG) == 1 {
		goto m
	}
n:
	bC = 37
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = bC
	au = *(*int32)(unsafe.Add(b, uint32(e)))
	cI = base.F64_convert_i32_u(au)
	*(*float64)(unsafe.Add(b, uint32(a)+3088)) = cI
	o = c + au
	fT = int64(*(*uint8)(unsafe.Add(b, uint32(o)+96)))
	jj = *(*float64)(unsafe.Add(b, uint32(o)+88))
	*(*float64)(unsafe.Add(b, uint32(a)+3056)) = jj
	*(*float64)(unsafe.Add(b, uint32(a)+3040)) = cI
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = fT
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = bC
	bD = int64(*(*uint8)(unsafe.Add(b, uint32(o)+16)))
	jk = *(*float64)(unsafe.Add(b, uint32(o)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+3024)) = jk
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = bD
	fU = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = fU
	Fn10157(m, a+2928, a+1552, 467848, 4229016)
	b = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = bF
	fV = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = fV
	fW = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = fW
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = bE
	Fn9878(m, a+2928, a+1536, a+1520)
	b = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	fX = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = fX
	fY = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = fY
S:
	jl = *(*float64)(unsafe.Add(b, uint32(a)+3104))
	bG = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*uint8)(unsafe.Add(b, uint32(e)+16)) = uint8(bG)
	*(*float64)(unsafe.Add(b, uint32(e)+8)) = jl
	if uint32(base.I32_wrap_i64(bG)) < 3 {
		goto T
	}
	Fn10056(m, f)
	b = m.M
T:
	bH = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = bH
	bI = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = bI
	fZ = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = fZ
	f0 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = f0
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = bI
	Fn9888(m, a+2928, a+1504, a+1488)
	b = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = u
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = f1
	if u == 0 {
		goto o
	}
	jm = *(*float64)(unsafe.Add(b, uint32(a)+3104))
	av = base.I32_trunc_sat_f64_u(jm)
	if u != 7 {
		goto U
	}
	if av == 0 {
		goto o
	}
U:
	z = *(*int32)(unsafe.Add(b, _consts[2]))
	dy = Fn10113(m, z+3814, f)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+3088)) = base.F64_convert_i32_u(dy)
	aw = base.I32_wrap_i64(u)
	if aw == 81 {
		goto V
	}
	if aw != 72 {
		goto W
	}
	dz = *(*int32)(unsafe.Add(b, uint32(c+av)+12))
	if dz == 0 {
		goto X
	}
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = bJ
	Fn10157(m, a+2928, a+1312, 97256, 4230816)
	b = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = G
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = f3
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = f5
	f6 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = f7
	Fn9876(m, a+2928, a+1296, a+1280, a+1264, a+1248)
	b = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = f9
Y:
	gi = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = gj
p:
	ax = *(*int32)(unsafe.Add(b, uint32(a)+3064))
	if ax == 81 {
		goto Z
	}
	if ax != 72 {
		goto aa
	}
	jn = *(*float64)(unsafe.Add(b, uint32(a)+3056))
	dK = *(*int32)(unsafe.Add(b, uint32(c+base.I32_trunc_sat_f64_u(jn))+12))
	if dK == 0 {
		goto ab
	}
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = bQ
	Fn10157(m, a+2992, a+976, 97264, 4230960)
	b = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = bT
	bU = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = bU
	bV = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = bS
	gP = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = gP
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = gQ
	Fn9870(m, a+2928, a+960, a+944, a+928)
	b = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	gR = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = gR
	gS = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = gS
ac:
	gX = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = gX
	gY = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = gY
q:
	b9 = 4691778018807382016
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = b9
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = v
	ca = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = ca
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = ca
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = v
	Fn9329(m, a+2928, a+816, a+800)
	b = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = cc
	hj = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = hj
	hk = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = hk
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = cb
	Fn9888(m, a+2960, a+784, a+768)
	b = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	ay = 0
	jo = *(*float64)(unsafe.Add(b, uint32(l3)))
	hl = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if hl == 7 {
		goto ad
	}
	p = ay
ae:
	if p == 0 {
		q = ay
		goto af
	}
	dW = int32(*(*uint16)(unsafe.Add(b, uint32(c+p)+6)))
	q = dW
af:
	if q == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(b, uint32(c+q<<2&28)+uint32(_consts[27])))
	if int32(uint32(A)>>16) != q {
		goto r
	}
	dX = *(*int32)(unsafe.Add(b, uint32(c+p)+12))
	az = c + dX
	aA = A & 65535
	aB = aA << 3
	hm = int64(*(*uint8)(unsafe.Add(b, uint32(az+aA+aB&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = hm
	jp = *(*float64)(unsafe.Add(b, uint32(az+aB+A&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+2928)) = jp
ag:
	cd = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = ce
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = ce
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = cd
	Fn10157(m, a+2928, a+736, 466240, 4231176)
	b = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = P
	hp = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = hp
	if 1 < uint64(P+-1) {
		goto ah
	}
	cN = *(*float64)(unsafe.Add(b, uint32(a)+3088))
	cO = float64(0)
	if base.F64_gt(cN, cO)|base.F64_lt(cN, cO) == 1 {
		goto s
	}
b:
	V = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	if V == 0 {
		goto t
	}
	jr = *(*float64)(unsafe.Add(b, uint32(a)+2960))
	aE = base.I32_trunc_sat_f64_u(jr)
	if V != 7 {
		goto ai
	}
	if aE == 0 {
		goto t
	}
ai:
	ed = Fn10113(m, z+3816, f)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+3104)) = base.F64_convert_i32_u(ed)
	aF = base.I32_wrap_i64(V)
	if aF == 81 {
		goto aj
	}
	if aF != 72 {
		goto ak
	}
	ee = *(*int32)(unsafe.Add(b, uint32(c+aE)+12))
	if ee == 0 {
		goto al
	}
	co = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = cp
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = cp
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = co
	Fn10157(m, a+2928, a+224, 97256, 4231536)
	b = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = W
	h6 = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = h6
	h7 = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = h7
	h8 = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = h8
	h9 = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = h9
	ia = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ia
	ib = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ib
	Fn9876(m, a+2928, a+208, a+192, a+176, a+160)
	b = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	ic = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = ic
	id = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = id
am:
	in = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = in
	io = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = io
u:
	iT = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = iT
	iU = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = iU
	ep = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if ep == 0 {
		goto an
	}
	iV = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = iV
	iW = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = iW
	iX = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = iX
	iY = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = iY
	Fn10004(m, l0, a+16, a)
	b = m.M
ao:
	m.G0 = a + 5184
	return
a:
	return
H:
	g = base.I32_trunc_sat_f64_u(i1)
	goto I
i:
	es = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = es
	et = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = et
	Fn9162(m, a+2928, a+2496, 149184, 4227504)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto K
j:
	aI = 37
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = aI
	ae = *(*int32)(unsafe.Add(b, uint32(c+f)))
	cz = base.F64_convert_i32_u(ae)
	*(*float64)(unsafe.Add(b, uint32(a)+3088)) = cz
	i = c + ae
	ex = int64(*(*uint8)(unsafe.Add(b, uint32(i)+96)))
	i3 = *(*float64)(unsafe.Add(b, uint32(i)+88))
	*(*float64)(unsafe.Add(b, uint32(a)+3056)) = i3
	*(*float64)(unsafe.Add(b, uint32(a)+3040)) = cz
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = ex
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = aI
	aJ = int64(*(*uint8)(unsafe.Add(b, uint32(i)+16)))
	i4 = *(*float64)(unsafe.Add(b, uint32(i)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+3024)) = i4
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = aJ
	ey = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = ey
	Fn10157(m, a+3008, a+2448, 467952, 4227648)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	ez = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = eC
	Fn9878(m, a+3104, a+2432, a+2416)
	b = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto M
L:
	if B == 0 {
		goto k
	}
	ev = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = ew
	c0 = Fn10003(m, a+2464)
	b = m.M
	if c0 == 0 {
		goto k
	}
	goto j
v:
	fH = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = fH
	fI = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = fI
	goto l
c:
	bv = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = bv
	bw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = bw
	fD = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = fE
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = bw
	Fn9179(m, a+2928, a+1808, a+1792)
	b = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	fF = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = fF
	fG = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = fG
	goto v
O:
	bp = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = bp
	Fn10157(m, a+2976, a+1680, 97264, 6239328)
	b = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	br = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = br
	bs = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = bt
	fB = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = fB
	fC = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = fC
	Fn9870(m, a+3056, a+1664, a+1648, a+1632)
	b = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto l
N:
	ft = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = fu
	Fn8778(m, a+2784, a+1904)
	b = m.M
	bk = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	if 1 < uint64(bk+-1) {
		goto ap
	}
	cD = *(*float64)(unsafe.Add(b, uint32(a)+2784))
	cE = float64(0)
	if base.F64_gt(cD, cE)|base.F64_lt(cD, cE) == 1 {
		goto w
	}
	goto c
P:
	bi = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = bi
	bj = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = bj
	fn = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = fn
	fo = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = fo
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = bj
	Fn9192(m, a+2928, a+1712, a+1696)
	b = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	fp = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = fq
	goto Q
w:
	bl = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = bl
	Fn10157(m, a+2928, a+1872, 97264, 4228872)
	b = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = E
	bn = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = bn
	bo = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = E
	fx = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = fx
	fy = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = fy
	Fn9870(m, a+2928, a+1856, a+1840, a+1824)
	b = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	fz = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = fA
	goto v
ap:
	if bk == 0 {
		goto c
	}
	fv = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = fw
	dm = Fn10003(m, a+1888)
	b = m.M
	if dm == 0 {
		goto c
	}
	goto w
m:
	by = 37
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = by
	at = *(*int32)(unsafe.Add(b, uint32(e)))
	cH = base.F64_convert_i32_u(at)
	*(*float64)(unsafe.Add(b, uint32(a)+3088)) = cH
	n = c + at
	fN = int64(*(*uint8)(unsafe.Add(b, uint32(n)+96)))
	jh = *(*float64)(unsafe.Add(b, uint32(n)+88))
	*(*float64)(unsafe.Add(b, uint32(a)+3056)) = jh
	*(*float64)(unsafe.Add(b, uint32(a)+3040)) = cH
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = fN
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = by
	bz = int64(*(*uint8)(unsafe.Add(b, uint32(n)+16)))
	ji = *(*float64)(unsafe.Add(b, uint32(n)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+3024)) = ji
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = bz
	fO = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = fO
	Fn10157(m, a+2928, a+1600, 467800, 4228944)
	b = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = bB
	fP = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = fP
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = fQ
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = bA
	Fn9878(m, a+2928, a+1584, a+1568)
	b = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	fR = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = fR
	fS = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = fS
	goto S
R:
	if bx == 0 {
		goto n
	}
	fL = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = fM
	ds = Fn10003(m, a+1616)
	b = m.M
	if ds == 0 {
		goto n
	}
	goto m
x:
	gN = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = gN
	gO = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = gO
	goto p
d:
	gF = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = gF
	gG = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = gG
	gH = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = gH
	gI = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = gI
	gJ = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = gJ
	gK = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = gK
	Fn9106(m, a+2928, a+1360, a+1344, a+1328)
	b = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	gL = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = gL
	gM = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = gM
	goto x
o:
	Fn10017(m, 42, 97192)
	b = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bO = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = bO
	Fn10157(m, a+2928, a+1184, 97256, 6239832)
	b = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = K
	gx = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = gx
	gy = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = gy
	gz = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = gz
	gA = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = gA
	gB = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = gB
	gC = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = gC
	Fn9876(m, a+2928, a+1168, a+1152, a+1136, a+1120)
	b = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	gD = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = gD
	gE = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = gE
	goto p
V:
	gk = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = gk
	gl = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = gl
	Fn8778(m, a+2704, a+1472)
	b = m.M
	bL = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	if 1 < uint64(bL+-1) {
		goto aq
	}
	cJ = *(*float64)(unsafe.Add(b, uint32(a)+2704))
	cK = float64(0)
	if base.F64_gt(cJ, cK)|base.F64_lt(cJ, cK) == 1 {
		goto y
	}
	goto d
X:
	ga = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = ga
	gb = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = gb
	gc = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = gf
	Fn8733(m, a+2928, a+1232, a+1216, a+1200)
	b = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	gg = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = gg
	gh = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = gh
	goto Y
y:
	bM = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = bM
	Fn10157(m, a+2928, a+1440, 97256, 4230888)
	b = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = I
	gp = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = gq
	gr = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = gr
	gs = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = gs
	gt = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = gt
	gu = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = gu
	Fn9876(m, a+2928, a+1424, a+1408, a+1392, a+1376)
	b = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	gv = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = gv
	gw = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = gw
	goto x
aq:
	if bL == 0 {
		goto d
	}
	gm = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = gm
	gn = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = gn
	dD = Fn10003(m, a+1456)
	b = m.M
	if dD == 0 {
		goto d
	}
	goto y
z:
	hh = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = hh
	hi = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = hi
	goto q
e:
	b7 = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = b7
	b8 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = b8
	hd = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = hd
	he = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = he
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = b8
	Fn9179(m, a+2928, a+1008, a+992)
	b = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	hf = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = hf
	hg = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = hg
	goto z
aa:
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = b4
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = b4
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = b3
	Fn10157(m, a+2944, a+880, 97264, 6239904)
	b = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	b5 = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = b5
	b6 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = b6
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = g7
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = g8
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = g9
	ha = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = ha
	Fn9870(m, a+2928, a+864, a+848, a+832)
	b = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	hb = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = hb
	hc = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = hc
	goto q
Z:
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = gZ
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = g0
	Fn8778(m, a+2656, a+1104)
	b = m.M
	bY = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	if 1 < uint64(bY+-1) {
		goto ar
	}
	cL = *(*float64)(unsafe.Add(b, uint32(a)+2656))
	cM = float64(0)
	if base.F64_gt(cL, cM)|base.F64_lt(cL, cM) == 1 {
		goto A
	}
	goto e
ab:
	bW = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = bW
	bX = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = bX
	gT = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = gT
	gU = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = gU
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = bX
	Fn9192(m, a+2928, a+912, a+896)
	b = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	gV = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = gV
	gW = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = gW
	goto ac
A:
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = bZ
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = bZ
	Fn10157(m, a+2928, a+1072, 97264, 4231032)
	b = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = N
	b1 = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = b1
	b2 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = b1
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = N
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = g3
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = g4
	Fn9870(m, a+2928, a+1056, a+1040, a+1024)
	b = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = g5
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = g6
	goto z
ar:
	if bY == 0 {
		goto e
	}
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = g1
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = g2
	dO = Fn10003(m, a+1088)
	b = m.M
	if dO == 0 {
		goto e
	}
	goto A
ad:
	p = base.I32_trunc_sat_f64_u(jo)
	goto ae
r:
	hn = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = hn
	ho = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = ho
	Fn9162(m, a+2928, a+752, 149184, 4231104)
	b = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	goto ag
s:
	Q = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	if Q == 0 {
		goto B
	}
	jq = *(*float64)(unsafe.Add(b, uint32(a)+2960))
	aC = base.I32_trunc_sat_f64_u(jq)
	if Q != 7 {
		goto as
	}
	if aC == 0 {
		goto B
	}
as:
	d1 = Fn10113(m, z+3815, f)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+3056)) = base.F64_convert_i32_u(d1)
	aD = base.I32_wrap_i64(Q)
	if aD == 81 {
		goto at
	}
	if aD != 72 {
		goto au
	}
	d2 = *(*int32)(unsafe.Add(b, uint32(c+aC)+12))
	if d2 == 0 {
		goto av
	}
	cf = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = cg
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = cg
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = cf
	Fn10157(m, a+2928, a+560, 129848, 4231248)
	b = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = R
	hs = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = hs
	ht = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = ht
	hu = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = hu
	hv = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = hv
	Fn9870(m, a+2928, a+544, a+528, a+512)
	b = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	hw = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = hw
	hx = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = hx
aw:
	hE = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = hE
	hF = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = hF
C:
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = h4
	h5 = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = h5
	goto b
ah:
	if P == 0 {
		goto b
	}
	hq = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = hq
	hr = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = hr
	d0 = Fn10003(m, a+720)
	b = m.M
	if d0 == 0 {
		goto b
	}
	goto s
D:
	h2 = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = h2
	h3 = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = h3
	goto C
f:
	x = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = x
	hW = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = hW
	hX = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = hX
	hY = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = hY
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = hZ
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = x
	Fn9052(m, a+2928, a+608, a+592, a+576)
	b = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	h0 = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = h0
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = h1
	goto D
B:
	Fn10017(m, 42, 97192)
	b = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
au:
	ck = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = ck
	Fn10157(m, a+2928, a+448, 129848, 6239976)
	b = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = cn
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = cn
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = cm
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = hQ
	hR = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = hR
	hS = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = hS
	hT = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = hT
	Fn9870(m, a+2928, a+432, a+416, a+400)
	b = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	hU = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = hU
	hV = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = hV
	goto C
at:
	hG = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = hG
	hH = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = hH
	Fn8778(m, a+2544, a+704)
	b = m.M
	ch = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	if 1 < uint64(ch+-1) {
		goto ax
	}
	cP = *(*float64)(unsafe.Add(b, uint32(a)+2544))
	cQ = float64(0)
	if base.F64_gt(cP, cQ)|base.F64_lt(cP, cQ) == 1 {
		goto E
	}
	goto f
av:
	w = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = w
	hy = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = hy
	hz = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = hz
	hA = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = hA
	hB = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = hB
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = w
	Fn8724(m, a+2928, a+496, a+480, a+464)
	b = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	hC = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = hC
	hD = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = hD
	goto aw
E:
	ci = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = cj
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = cj
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = ci
	Fn10157(m, a+2928, a+672, 129848, 4231320)
	b = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = T
	hK = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = hK
	hL = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = hL
	hM = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = hM
	hN = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = hN
	Fn9870(m, a+2928, a+656, a+640, a+624)
	b = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	hO = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = hO
	hP = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = hP
	goto D
ax:
	if ch == 0 {
		goto f
	}
	hI = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = hI
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = hJ
	d6 = Fn10003(m, a+688)
	b = m.M
	if d6 == 0 {
		goto f
	}
	goto E
F:
	iR = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = iR
	iS = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = iS
	goto u
g:
	iJ = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = iJ
	iK = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = iK
	iL = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = iL
	iM = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = iM
	iN = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = iN
	iO = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = iO
	Fn9106(m, a+2928, a+272, a+256, a+240)
	b = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	iP = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = iP
	iQ = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = iQ
	goto F
t:
	Fn10017(m, 42, 97192)
	b = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	ct = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = cu
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = cu
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ct
	Fn10157(m, a+2928, a+96, 97256, 6240048)
	b = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = cw
	iB = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = iB
	iC = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = iC
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = cw
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = cv
	iD = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = iD
	iE = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = iE
	iF = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = iF
	iG = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = iG
	Fn9876(m, a+2928, a+80, a+64, a+48, a+32)
	b = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	iH = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = iH
	iI = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = iI
	goto u
aj:
	ip = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ip
	iq = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = iq
	Fn8778(m, a+2512, a+384)
	b = m.M
	cq = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	if 1 < uint64(cq+-1) {
		goto ay
	}
	cR = *(*float64)(unsafe.Add(b, uint32(a)+2512))
	cS = float64(0)
	if base.F64_gt(cR, cS)|base.F64_lt(cR, cS) == 1 {
		goto G
	}
	goto g
al:
	ie = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ie
	ig = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ig
	ih = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ih
	ii = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ii
	ij = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ij
	ik = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ik
	Fn8733(m, a+2928, a+144, a+128, a+112)
	b = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	il = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = il
	im = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = im
	goto am
G:
	cr = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = cs
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = cs
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = cr
	Fn10157(m, a+2928, a+352, 97256, 4231608)
	b = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = Y
	it = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = it
	iu = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = iu
	iv = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = iv
	iw = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = iw
	ix = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ix
	iy = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = iy
	Fn9876(m, a+2928, a+336, a+320, a+304, a+288)
	b = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	iz = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = iz
	iA = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = iA
	goto F
ay:
	if cq == 0 {
		goto g
	}
	ir = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = ir
	is = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = is
	ei = Fn10003(m, a+368)
	b = m.M
	if ei == 0 {
		goto g
	}
	goto G
an:
	iZ = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = iZ
	i0 = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(l0))) = i0
	goto ao
}
func Fn9208(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, c8, b, b1, bl, aS, aT, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, b2, R, ad, aU int32
	var c9, da, b3, db, aV, b4, dc, dd, b5, bm, de, b6, bn, c, i, j int32
	var k, l, n, o, e, p, f, q, r, s, t, u, g, v, w, x int32
	var d, h, y, aW, S, F, bo, A, bp, aX, aF, bq, df, dg, dh, di int32
	var dj, dk, aG, br, dl, dm, b7, dn, b8, b9, do, dp, ca, bs, bt, aH int32
	var cb, dq, dr, cc, ds, cd, dt, ce, cf, bu, cg, ch, du, ci, aY, dv int32
	var aZ, a0, cj, aI, ck, cl, aJ, bv, dw, bw, bx, dx, by, cm, ae, dy int32
	var dz, dA, dB, dC, dD, cn, dE, co, cp, dF, cq, cr, cs, dG, ct, a1 int32
	var dH, a2, a3, cu, aK, cv, cw, aL, bz, dI, bA, bB, dJ, bC, cx, cy int32
	var dK, dL, dM, J, K, dN, T, U, dO, dP, dQ, dR, cz, bD, af, dS int32
	var dT, dU, dV, cA, cB, dW, dX, cC, bE, bF, aM, cD, dY, dZ, cE, d0 int32
	var cF, d1, cG, cH, d2, cI, d3, d4, cJ, d5, d6, d7, d8, d9, cK, ea int32
	var eb, ec, ed, ee, ef, eg, cL, cM, bG, cN, cO, eh, bH, ei, ej, ek int32
	var el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA int32
	var eB, eC, eD, eE, eF, eG int32
	var a4, bI, bJ, a5, a6, bK, cP, eH, cQ, a7, eI, ag, bL, bM, ah, bN float64
	var H, aN, z, bO, C, aO, eJ, a8, bP, a9, eK, ba, eL, bb, L, eM float64
	var eN, bc, eO, bd, N, bQ, eP, O, cR, cS, be, V, eQ, bR, bS, cT float64
	var aP, I, eR, eS float64
	var bT, bf, bg, bU, G, W, bV, X, eT, ai, bW, B, bX, D, aQ, aj int64
	var bY, P, cU, eU, eV, eW, eX, eY, bZ, aR, cV, bh, eZ, e0, e1, e2 int64
	var e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, Y, cW, fe, ff, fg int64
	var fh, fi, fj, b0, cX, fk, fl, fm, fn, Q, fo, fp, bi, Z, fq, fr int64
	var fs, ft, aa, fu, fv, fw, bj, fx, fy, fz, fA, cY, cZ, c0, ab, c1 int64
	var c2, c3, bk, fB, fC, fD, fE, c4, fF, fG, fH, fI, fJ, ac, c5, fK int64
	var fL, c6, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, c7, fX, fY int64
	var fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8 int64
	_, _, _, _, _, _, _, _, _, _ = dj, dn, dp, dq, dz, dV, dX, dY, d5, ec
	E = 0
	a4 = float64(0)
	bT = 0
	c8 = m.G0
	b = c8 - 1136
	m.G0 = b
	b1 = -1
	bI = a4
	bl = E
	bJ = a4
	aS = E
	aT = E
	bf = bT
	a5 = a4
	ak = E
	al = E
	am = E
	an = E
	ao = E
	ap = E
	aq = E
	ar = E
	as = E
	at = E
	au = E
	av = E
	aw = E
	ax = E
	ay = E
	az = E
	aA = E
	aB = E
	aC = E
	aD = E
	aE = E
	a6 = a4
	bg = bT
	bU = bT
	b2 = E
N:
	switch b1 + -1 {
	case 0:
		goto O
	case 1:
		goto P
	default:
	}
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = G
	bK = float64(0)
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	cP = *(*float64)(unsafe.Add(a, uint32(l1)))
	ad = R + base.I32_trunc_sat_f64_u(cP)
	aU = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(aU) < 3 {
		goto h
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if uint32(c9) < 3 {
		goto h
	}
	da = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	W = *(*int64)(unsafe.Add(a, uint32(R+da)+16))
	if W == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(W) {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = W
	aV = aU
	a7 = base.F64_reinterpret_i64(W)
i:
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = 72
	b4 = base.I32_trunc_sat_f64_u(a7)
	*(*float64)(unsafe.Add(a, uint32(b)+936)) = base.F64_convert_i32_u(b4)
	bV = 0
	if uint32(aV) < 4 {
		ag = bK
		ai = bV
		goto d
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if uint32(dc) < 4 {
		ag = bK
		ai = bV
		goto d
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	X = *(*int64)(unsafe.Add(a, uint32(R+dd)+24))
	if X == 0 {
		ag = bK
		ai = bV
		goto d
	}
	if 18444492273895866367 < uint64(X) {
		goto R
	}
	ag = base.F64_reinterpret_i64(X)
	ai = 1
d:
	bm = R + b4
	de = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	b6 = b + 928
	bn = 0
	bL = ag
	c = R
	bM = cP
	i = b6
	j = bm + 4
	k = bm + 8
	l = bm
	n = b + 496
	o = b + 464
	e = b + 528
	p = b + 560
	f = b + 592
	q = b + 992
	r = b + 624
	s = b + 976
	t = b + 688
	u = b + 672
	g = b + 720
	v = de
	w = b + 704
	x = b + 960
	d = b + 880
	h = b6
	y = b + 768
	bW = ai
s:
	S = bn
	bN = bL
	aN = bM
	bo = aS
	bp = aT
	bX = bf
	bO = a5
	aO = a6
	aQ = bg
	bY = bW
	aF = b2
	aW = S
	ah = bN
	H = aN
	F = bo
	A = bp
	B = bX
	z = bO
	C = aO
	D = aQ
	aj = bY
	aX = aF
j:
	switch aW {
	case 0:
		goto S
	case 1:
		goto T
	default:
	}
	if aX != 0 {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = D
	*(*float64)(unsafe.Add(a, uint32(b)+872)) = C
	fx = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fy
	aP = *(*float64)(unsafe.Add(a, uint32(l1)))
	bD = base.I32_trunc_sat_f64_u(aP)
	af = c + bD
	dS = *(*int32)(unsafe.Add(a, uint32(af)))
	if uint32(dS) < 5 {
		goto t
	}
	dT = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if 4 < uint32(dT) {
		goto V
	}
t:
	c1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c1
k:
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c3
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+1000)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1004)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+1016)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1028)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1032)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1036)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1040)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1044)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1048)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1056)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1088)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1092)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1096)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+1112)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = c
	fB = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bk
	fD = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c2
	Fn9876(m, b+824, b+176, b+160, b+144, b+128)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		I = aP
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(p))) = 2
	c4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+1000)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1004)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1028)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1032)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1036)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1040)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1044)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1048)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1056)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+1016)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1088)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1092)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1096)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+1112)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = c
	fF = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c4
	fH = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fH
	Fn9147(m, b+808, b+112, b+96)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		I = aP
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1004)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1000)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+1016)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1028)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1032)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1036)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1040)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1044)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1048)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1056)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1092)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1088)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1096)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+1112)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = c
	fI = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fJ
	cJ = 5
	Fn10112(m, bD, cJ, b+80)
	a = m.M
	d5 = 0
	d6 = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = d6 + -1
	d7 = *(*int32)(unsafe.Add(a, uint32(af)))
	if uint32(d7) < uint32(cJ) {
		goto u
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if uint32(d8) <= 4 {
		goto u
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ac = *(*int64)(unsafe.Add(a, uint32(c+d9)+32))
	if ac != 0 {
		goto W
	}
u:
	c5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c5
l:
	fK = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fL
	ea = *(*int32)(unsafe.Add(a, uint32(d)))
	if ea != 4 {
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(n))) = 1
	c6 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+1000)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1004)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1028)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1032)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1036)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1040)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1044)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1048)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1056)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+1016)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1088)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1092)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1096)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+1112)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = c
	fM = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c6
	fO = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fO
	Fn9070(m, b+504, 0, b+32, b+16)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		I = aP
		goto a
	}
	fP = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fQ
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+1004)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1000)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+1016)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1028)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1032)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1036)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1040)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1044)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1048)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1056)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1092)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1088)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1096)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+1112)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = c
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b))) = f3
	Fn10112(m, bD, 4, b)
	a = m.M
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = f5
	S = 0
	bN = C
	aN = aP
	bY = D
	aW = S
	ah = bN
	H = aN
	aj = bY
	goto j
v:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	m.G0 = b + 1136
	return
w:
	goto Z
a:
	eg = int32(m.ExcTag)
	f6 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if eg == 0 {
		goto aa
	}
	m.ExcPending = 1
ab:
	return
h:
	aV = aU
	a7 = float64(0)
	goto i
P:
	bn = 2
	bL = bI
	c = bl
	bM = bJ
	i = ak
	j = al
	k = am
	l = an
	n = ao
	o = ap
	e = aq
	p = ar
	f = as
	q = at
	r = au
	s = av
	t = aw
	u = ax
	g = ay
	v = az
	w = aA
	x = aB
	d = aC
	h = aD
	y = aE
	bW = bU
	goto s
O:
	bn = 1
	bL = bI
	c = bl
	bM = bJ
	i = ak
	j = al
	k = am
	l = an
	n = ao
	o = ap
	e = aq
	p = ar
	f = as
	q = at
	r = au
	s = av
	t = aw
	u = ax
	g = ay
	v = az
	w = aA
	x = aB
	d = aC
	h = aD
	y = aE
	bW = bU
	goto s
Q:
	if W&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1004)) = aS
		*(*int32)(unsafe.Add(a, uint32(b)+1000)) = aT
		*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bf
		*(*float64)(unsafe.Add(a, uint32(b)+1016)) = a5
		*(*int32)(unsafe.Add(a, uint32(b)+1028)) = ak
		*(*int32)(unsafe.Add(a, uint32(b)+1032)) = al
		*(*int32)(unsafe.Add(a, uint32(b)+1036)) = am
		*(*int32)(unsafe.Add(a, uint32(b)+1040)) = an
		*(*int32)(unsafe.Add(a, uint32(b)+1044)) = ao
		*(*int32)(unsafe.Add(a, uint32(b)+1048)) = ap
		*(*int32)(unsafe.Add(a, uint32(b)+1052)) = aq
		*(*int32)(unsafe.Add(a, uint32(b)+1056)) = ar
		*(*int32)(unsafe.Add(a, uint32(b)+1060)) = as
		*(*int32)(unsafe.Add(a, uint32(b)+1064)) = at
		*(*int32)(unsafe.Add(a, uint32(b)+1068)) = au
		*(*int32)(unsafe.Add(a, uint32(b)+1072)) = av
		*(*int32)(unsafe.Add(a, uint32(b)+1076)) = aw
		*(*int32)(unsafe.Add(a, uint32(b)+1080)) = ax
		*(*int32)(unsafe.Add(a, uint32(b)+1084)) = ay
		*(*int32)(unsafe.Add(a, uint32(b)+1092)) = az
		*(*int32)(unsafe.Add(a, uint32(b)+1088)) = aA
		*(*int32)(unsafe.Add(a, uint32(b)+1096)) = aB
		*(*int32)(unsafe.Add(a, uint32(b)+1100)) = aC
		*(*int32)(unsafe.Add(a, uint32(b)+1104)) = aD
		*(*int32)(unsafe.Add(a, uint32(b)+1108)) = aE
		*(*float64)(unsafe.Add(a, uint32(b)+1112)) = a6
		*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bg
		*(*int32)(unsafe.Add(a, uint32(b)+1132)) = R
		b3 = b + 792
		*(*int64)(unsafe.Add(a, uint32(b3)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(b3))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(W)), float64(2.251799813685248e+15))
		db = *(*int32)(unsafe.Add(a, uint32(ad)))
		eH = *(*float64)(unsafe.Add(a, uint32(b)+792))
		aV = db
		a7 = eH
		goto i
	}
	cQ = base.F64_convert_i32_u(base.I32_wrap_i64(W))
	*(*float64)(unsafe.Add(a, uint32(b)+792)) = cQ
	aV = aU
	a7 = cQ
	goto i
R:
	if X&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1004)) = aS
		*(*int32)(unsafe.Add(a, uint32(b)+1000)) = aT
		*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bf
		*(*float64)(unsafe.Add(a, uint32(b)+1016)) = a5
		*(*int32)(unsafe.Add(a, uint32(b)+1028)) = ak
		*(*int32)(unsafe.Add(a, uint32(b)+1032)) = al
		*(*int32)(unsafe.Add(a, uint32(b)+1036)) = am
		*(*int32)(unsafe.Add(a, uint32(b)+1040)) = an
		*(*int32)(unsafe.Add(a, uint32(b)+1044)) = ao
		*(*int32)(unsafe.Add(a, uint32(b)+1048)) = ap
		*(*int32)(unsafe.Add(a, uint32(b)+1052)) = aq
		*(*int32)(unsafe.Add(a, uint32(b)+1056)) = ar
		*(*int32)(unsafe.Add(a, uint32(b)+1060)) = as
		*(*int32)(unsafe.Add(a, uint32(b)+1064)) = at
		*(*int32)(unsafe.Add(a, uint32(b)+1068)) = au
		*(*int32)(unsafe.Add(a, uint32(b)+1072)) = av
		*(*int32)(unsafe.Add(a, uint32(b)+1076)) = aw
		*(*int32)(unsafe.Add(a, uint32(b)+1080)) = ax
		*(*int32)(unsafe.Add(a, uint32(b)+1084)) = ay
		*(*int32)(unsafe.Add(a, uint32(b)+1092)) = az
		*(*int32)(unsafe.Add(a, uint32(b)+1088)) = aA
		*(*int32)(unsafe.Add(a, uint32(b)+1096)) = aB
		*(*int32)(unsafe.Add(a, uint32(b)+1100)) = aC
		*(*int32)(unsafe.Add(a, uint32(b)+1104)) = aD
		*(*int32)(unsafe.Add(a, uint32(b)+1108)) = aE
		*(*float64)(unsafe.Add(a, uint32(b)+1112)) = a6
		*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bg
		*(*int32)(unsafe.Add(a, uint32(b)+1132)) = R
		b5 = b + 776
		*(*int64)(unsafe.Add(a, uint32(b5)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(b5))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(X)), float64(2.251799813685248e+15))
		eT = *(*int64)(unsafe.Add(a, uint32(b)+784))
		eI = *(*float64)(unsafe.Add(a, uint32(b)+776))
		ag = eI
		ai = eT
		goto d
	}
	ag = base.F64_convert_i32_u(base.I32_wrap_i64(X))
	ai = int64(uint64(X)>>43) & 255
	goto d
X:
	*(*int64)(unsafe.Add(a, uint32(o))) = 1
	c7 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+1000)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1004)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1028)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1032)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1036)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1040)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1044)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1048)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1056)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+1016)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1088)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1092)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1096)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+1112)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = c
	fX = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c7
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fZ
	Fn10147(m, b+472, b+64, b+48)
	a = m.M
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = f1
	goto Y
U:
	ec = 0
	ed = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = ed + -1
	fR = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fR
	fS = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fS
	*(*int32)(unsafe.Add(a, uint32(b)+1000)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1004)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+1016)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1028)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1032)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1036)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1040)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1044)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1048)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1056)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1088)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1092)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1096)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+1112)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = c
	fT = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fU
	Fn8983(m, b+536, b+208)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		I = H
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1000)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1004)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+1016)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1028)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1032)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1036)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1040)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1044)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1048)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1056)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1088)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1092)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1096)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+1112)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = c
	fV = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fW
	Fn10015(m, b+192)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		I = H
		goto a
	}
	goto v
ac:
	if 18444492273895866367 < uint64(ab) {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ab
	goto k
V:
	d2 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ab = *(*int64)(unsafe.Add(a, uint32(c+d2)+32))
	if ab != 0 {
		goto ac
	}
	goto t
x:
	cY = 1
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cY
	cZ = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cZ
	*(*int32)(unsafe.Add(a, uint32(b)+1000)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+1004)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+1016)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1028)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1032)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1036)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1040)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1044)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1048)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1056)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1088)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1092)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1096)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+1112)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cZ
	Fn10112(m, base.I32_trunc_sat_f64_u(be), 0, b+224)
	a = m.M
	c0 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c0
	*(*int64)(unsafe.Add(a, uint32(l0))) = c0
	goto w
b:
	dV = 0
	cA = *(*int32)(unsafe.Add(a, _consts[29]))
	cB = cA + 1
	*(*int32)(unsafe.Add(a, _consts[29])) = cB
	dW = *(*int32)(unsafe.Add(a, _consts[32]))
	if cA < dW {
		cF = cB
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1004)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+1000)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+1016)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1028)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1032)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1036)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1040)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1044)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1048)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1056)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1092)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1088)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1096)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+1112)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = c
	dX = 0
	cC = *(*int32)(unsafe.Add(a, _consts[29]))
	bE = *(*int32)(unsafe.Add(a, _consts[32]))
	if cC <= bE {
		cD = bE
		goto ae
	}
	bF = bE
af:
	if bF != 0 {
		goto ag
	}
	aM = 8
ah:
	if aM < cC {
		bF = aM
		goto af
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = aM
	cD = aM
ae:
	dY = 0
	dZ = *(*int32)(unsafe.Add(a, _consts[33]))
	cE = Fn8674(m, dZ, cD*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[33])) = cE
	if cE != 0 {
		goto ai
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	if bj == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1004)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+1000)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+1016)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1028)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1032)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1036)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1040)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1044)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1048)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1056)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1092)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1088)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1096)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+1112)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = c
	fz = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fA
	dU = Fn10003(m, b+240)
	a = m.M
	if dU != 0 {
		goto x
	}
	goto b
z:
	cT = float64(0)
	if base.F64_gt(bS, cT)|base.F64_lt(bS, cT) == 1 {
		goto x
	}
	goto b
ak:
	if aa&4398046511104 == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1004)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+1000)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+1016)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1028)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1032)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1036)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1040)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1044)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1048)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1056)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1092)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1088)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1096)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+1112)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = c
	cz = b + 616
	*(*int64)(unsafe.Add(a, uint32(cz)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(cz))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aa)), float64(2.251799813685248e+15))
	fw = *(*int64)(unsafe.Add(a, uint32(r)))
	eQ = *(*float64)(unsafe.Add(a, uint32(b)+616))
	bR = eQ
	bj = fw
am:
	*(*float64)(unsafe.Add(a, uint32(b)+984)) = bR
	*(*int64)(unsafe.Add(a, uint32(q))) = bj
	if 1 < uint64(bj+-1) {
		goto aj
	}
	bS = bR
	goto z
m:
	fu = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fv
	goto w
A:
	*(*int32)(unsafe.Add(a, uint32(b)+1000)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+1004)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+1016)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1028)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1032)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1036)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1040)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1044)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1048)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1056)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1088)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1092)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1096)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+1112)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = c
	fq = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fr
	Fn9207(m, b+632, b+256)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		I = be
		goto a
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ft
	dP = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(dP) < 3 {
		goto b
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(dQ) < 3 {
		goto b
	}
	dR = *(*int32)(unsafe.Add(a, uint32(j)))
	aa = *(*int64)(unsafe.Add(a, uint32(c+dR)+16))
	if aa == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(aa) {
		goto ak
	}
	bS = base.F64_reinterpret_i64(aa)
	goto z
c:
	*(*float64)(unsafe.Add(a, uint32(b)+968)) = O
	*(*int64)(unsafe.Add(a, uint32(s))) = Q
	if 1 < uint64(Q+-1) {
		goto an
	}
	cR = float64(0)
	if base.F64_gt(O, cR)|base.F64_lt(O, cR) != 1 {
		goto m
	}
ao:
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+1000)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+1004)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+1016)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1028)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1032)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1036)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1040)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1044)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1048)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1056)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = r
	cS = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1088)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1092)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1096)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+1112)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bi
	Fn10112(m, base.I32_trunc_sat_f64_u(cS), 5, b+272)
	a = m.M
	be = cS
	T = J
	U = K
	V = C
	Z = D
	goto A
B:
	*(*int64)(unsafe.Add(a, uint32(u))) = 1
	cX = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+1000)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1004)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1028)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1032)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1036)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1040)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1044)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1048)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1056)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+1016)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1088)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1092)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1096)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+1112)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = c
	fk = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cX
	fm = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = fm
	Fn9290(m, b+680, b+320, b+304)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		I = H
		goto a
	}
	fn = *(*int64)(unsafe.Add(a, uint32(t)))
	eP = *(*float64)(unsafe.Add(a, uint32(b)+680))
	Q = fn
	O = eP
	J = F
	K = A
	goto c
ap:
	cq = c + base.I32_trunc_sat_f64_u(z)
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	if cr != -1 {
		cx = cr
		cy = A
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1004)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1000)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+1016)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1028)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1032)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1036)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1040)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1044)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1048)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1056)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1092)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1088)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1096)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+1112)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = c
	fh = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fi
	cs = b + 384
	bc = float64(0)
	dG = 0
	ct = *(*int32)(unsafe.Add(a, _consts[1]))
	eO = *(*float64)(unsafe.Add(a, uint32(cs)))
	a1 = ct + base.I32_trunc_sat_f64_u(eO)
	dH = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(ct+(dH-a2)+-4)))
	if a3 < dG {
		N = bc
		goto e
	}
	cu = *(*int32)(unsafe.Add(a, uint32(a1)))
	if -1 < cu {
		bB = cu
		goto C
	}
	fj = *(*int64)(unsafe.Add(a, uint32(cs)+8))
	aK = base.I32_wrap_i64(fj)
	if 83 <= aK {
		goto ar
	}
	aL = 1
n:
	bz = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	if -1 < bz {
		goto as
	}
	if a3 < a2 {
		N = bc
		goto e
	}
	bd = base.F64_floor(base.F64_div(base.F64_convert_i32_s(a3-a2), base.F64_convert_i32_u(aL)))
	if base.F64_gt(bd, float64(-2.147483649e+09)) == 0 {
		goto D
	}
	if base.F64_lt(bd, float64(2.147483648e+09)) == 0 {
		goto D
	}
	bA = base.I32_trunc_sat_f64_s(bd)
at:
	if bA < 0 {
		N = bc
		goto e
	}
	bB = bA
C:
	N = base.F64_convert_i32_u(bB)
e:
	if base.F64_gt(N, float64(-2.147483649e+09)) == 0 {
		goto E
	}
	if base.F64_lt(N, float64(2.147483648e+09)) == 0 {
		goto E
	}
	bC = base.I32_trunc_sat_f64_s(N)
au:
	cx = bC
	cy = bC
aq:
	if uint32(cx) < 3 {
		b0 = 0
		bQ = float64(0)
		goto av
	}
	dK = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(c+dK)+6)))
	b0 = 1
	bQ = base.F64_convert_i32_u(dL)
av:
	*(*int64)(unsafe.Add(a, uint32(d))) = b0
	*(*float64)(unsafe.Add(a, uint32(b)+872)) = bQ
	Q = b0
	O = bQ
	J = F
	K = cy
	goto c
aw:
	if eZ != 195 {
		goto ax
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(bu+6))))
	Q = 195
	O = base.F64_convert_i32_u(dE<<3 + 704)
	J = ae
	K = A
	goto c
f:
	fe = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(d)))
	eN = *(*float64)(unsafe.Add(a, uint32(b)+872))
	Q = fg
	O = eN
	J = F
	K = A
	goto c
ay:
	if 18444492273895866367 < uint64(Y) {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = Y
	goto f
o:
	cW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cW
	goto f
aA:
	dD = *(*int32)(unsafe.Add(a, uint32(br)+4))
	Y = *(*int64)(unsafe.Add(a, uint32(c+dD)+16))
	if Y != 0 {
		goto ay
	}
	goto o
aB:
	dz = 0
	dA = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = dA + -1
	e8 = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = e8
	e9 = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = e9
	*(*int32)(unsafe.Add(a, uint32(b)+1000)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1004)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+1016)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1028)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1032)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1036)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1040)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1044)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1048)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1056)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1088)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1092)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1096)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+1112)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = c
	fa = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fb
	Fn8983(m, b+728, b+432)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		I = H
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1000)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1004)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+1016)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1028)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1032)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1036)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1040)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1044)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1048)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1056)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1088)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1092)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1096)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+1112)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = c
	fc = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fd
	Fn10015(m, b+416)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		I = H
		goto a
	}
	goto v
F:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(x))) = 1
	eZ = int64(*(*uint32)(unsafe.Add(a, uint32(i))))
	eK = *(*float64)(unsafe.Add(a, uint32(b)+920))
	bu = c + base.I32_trunc_sat_f64_u(eK)
	cg = *(*int32)(unsafe.Add(a, uint32(bu)))
	if cg != -1 {
		cm = cg
		ae = F
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1004)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1000)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+1016)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1028)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1032)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1036)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1040)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1044)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1048)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1056)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1092)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1088)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1096)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+1112)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = c
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e1
	ch = b + 368
	ba = float64(0)
	du = 0
	ci = *(*int32)(unsafe.Add(a, _consts[1]))
	eL = *(*float64)(unsafe.Add(a, uint32(ch)))
	aY = ci + base.I32_trunc_sat_f64_u(eL)
	dv = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(ci+(dv-aZ)+-4)))
	if a0 < du {
		L = ba
		goto g
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aY)))
	if -1 < cj {
		bx = cj
		goto G
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(ch)+8))
	aI = base.I32_wrap_i64(e2)
	if 83 <= aI {
		goto aD
	}
	aJ = 1
p:
	bv = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	if -1 < bv {
		goto aE
	}
	if a0 < aZ {
		L = ba
		goto g
	}
	bb = base.F64_floor(base.F64_div(base.F64_convert_i32_s(a0-aZ), base.F64_convert_i32_u(aJ)))
	if base.F64_gt(bb, float64(-2.147483649e+09)) == 0 {
		goto H
	}
	if base.F64_lt(bb, float64(2.147483648e+09)) == 0 {
		goto H
	}
	bw = base.I32_trunc_sat_f64_s(bb)
aF:
	if bw < 0 {
		L = ba
		goto g
	}
	bx = bw
G:
	L = base.F64_convert_i32_u(bx)
g:
	if base.F64_gt(L, float64(-2.147483649e+09)) == 0 {
		goto I
	}
	if base.F64_lt(L, float64(2.147483648e+09)) == 0 {
		goto I
	}
	by = base.I32_trunc_sat_f64_s(L)
aG:
	cm = by
	ae = by
aC:
	if 2 < cm {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1004)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+1000)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+1016)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1028)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1032)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1036)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1040)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1044)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1048)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1056)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1092)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1088)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1096)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+1112)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = c
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e6
	Fn9290(m, b+696, b+352, b+336)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		I = H
		goto a
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(w)))
	eM = *(*float64)(unsafe.Add(a, uint32(b)+696))
	Q = e7
	O = eM
	J = ae
	K = A
	goto c
aH:
	if aG == 81 {
		goto ap
	}
	if aG != 195 {
		goto B
	}
	goto F
aI:
	be = H
	T = F
	U = A
	V = ah
	Z = aj
	goto A
q:
	dn = 0
	b8 = *(*int32)(unsafe.Add(a, _consts[29]))
	b9 = b8 + 1
	*(*int32)(unsafe.Add(a, _consts[29])) = b9
	do = *(*int32)(unsafe.Add(a, _consts[32]))
	if b8 < do {
		cd = b9
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1004)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1000)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bh
	*(*float64)(unsafe.Add(a, uint32(b)+1016)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+1028)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1032)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1036)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1040)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1044)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1048)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1056)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1092)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1088)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1096)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+1112)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = c
	dp = 0
	ca = *(*int32)(unsafe.Add(a, _consts[29]))
	bs = *(*int32)(unsafe.Add(a, _consts[32]))
	if ca <= bs {
		cb = bs
		goto aJ
	}
	bt = bs
aK:
	if bt != 0 {
		goto aL
	}
	aH = 8
aM:
	if aH < ca {
		bt = aH
		goto aK
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = aH
	cb = aH
aJ:
	dq = 0
	dr = *(*int32)(unsafe.Add(a, _consts[33]))
	cc = Fn8674(m, dr, cb*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[33])) = cc
	if cc != 0 {
		goto aN
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	if base.I32_trunc_sat_f64_u(bP) == 0 {
		goto aI
	}
	a9 = bP
	bh = cV
	goto q
L:
	*(*int64)(unsafe.Add(a, uint32(h))) = aR
	*(*float64)(unsafe.Add(a, uint32(b)+920)) = a8
	if base.I32_wrap_i64(aR) != 0 {
		a9 = a8
		bh = aR
		goto q
	}
	bP = a8
	cV = aR
	goto K
aO:
	a8 = base.F64_convert_i32_u(base.I32_wrap_i64(P))
	aR = int64(uint64(P)>>43) & 255
	goto L
r:
	bZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bZ
	bP = float64(0)
	cV = bZ
	goto K
aP:
	if P&4398046511104 == 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1004)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1000)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+1016)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1028)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1032)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1036)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1040)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1044)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1048)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1056)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1092)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1088)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1096)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+1112)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = c
	b7 = b + 760
	*(*int64)(unsafe.Add(a, uint32(b7)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(b7))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(P)), float64(2.251799813685248e+15))
	eY = *(*int64)(unsafe.Add(a, uint32(y)))
	eJ = *(*float64)(unsafe.Add(a, uint32(b)+760))
	a8 = eJ
	aR = eY
	goto L
T:
	if aX != 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1000)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1004)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+1016)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1028)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1032)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1036)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1040)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1044)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1048)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1056)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1088)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1092)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1096)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+1112)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = c
	eU = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eV
	Fn9207(m, b+744, b+400)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		I = H
		goto a
	}
	dj = 0
	dk = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = dk + -1
	eW = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = eX
	aG = base.I32_wrap_i64(B)
	if 80 < aG {
		goto aH
	}
	if aG == 67 {
		goto F
	}
	if aG != 72 {
		goto B
	}
	br = c + base.I32_trunc_sat_f64_u(z)
	dl = *(*int32)(unsafe.Add(a, uint32(br)))
	if uint32(dl) < 3 {
		goto o
	}
	dm = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if 2 < uint32(dm) {
		goto aA
	}
	goto o
S:
	bq = c + base.I32_trunc_sat_f64_u(H)
	df = *(*int32)(unsafe.Add(a, uint32(bq)))
	if uint32(df) < 6 {
		goto r
	}
	dg = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	if uint32(dg) < 6 {
		goto r
	}
	dh = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	P = *(*int64)(unsafe.Add(a, uint32(c+dh)+40))
	if P == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(P) {
		goto aP
	}
	cU = 1
	*(*int64)(unsafe.Add(a, uint32(h))) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = P
	a9 = base.F64_reinterpret_i64(P)
	bh = cU
	goto q
J:
	dt = *(*int32)(unsafe.Add(a, _consts[33]))
	ce = dt + cd*164 + -164
	cf = b + 452
	if cf == 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(ce))) = cf
	S = 1
	bX = bh
	bO = a9
	aO = ah
	aQ = aj
	aF = 0
	aW = S
	B = bX
	z = bO
	C = aO
	D = aQ
	aX = aF
	goto j
aN:
	ds = *(*int32)(unsafe.Add(a, _consts[29]))
	cd = ds
	goto J
aL:
	aH = bt << 1
	goto aM
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	if !(85 <= uint32(aI)) {
		aJ = 2
		goto p
	}
	if !(87 <= uint32(aI)) {
		aJ = 4
		goto p
	}
	if aI == 90 {
		goto aR
	}
	ck = 8
aS:
	if aI == 89 {
		goto aT
	}
	cl = ck
aU:
	aJ = cl
	goto p
aR:
	ck = 4
	goto aS
aT:
	cl = 2
	goto aU
H:
	dw = Fn10005(m, bb)
	a = m.M
	bw = dw
	goto aF
aE:
	if bv*aJ+aZ <= a0 {
		bx = bv
		goto G
	}
	L = ba
	goto g
I:
	dx = Fn10005(m, L)
	a = m.M
	by = dx
	goto aG
az:
	if Y&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1004)) = F
		*(*int32)(unsafe.Add(a, uint32(b)+1000)) = A
		*(*int64)(unsafe.Add(a, uint32(b)+1008)) = B
		*(*float64)(unsafe.Add(a, uint32(b)+1016)) = z
		*(*int32)(unsafe.Add(a, uint32(b)+1028)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+1032)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+1036)) = k
		*(*int32)(unsafe.Add(a, uint32(b)+1040)) = l
		*(*int32)(unsafe.Add(a, uint32(b)+1044)) = n
		*(*int32)(unsafe.Add(a, uint32(b)+1048)) = o
		*(*int32)(unsafe.Add(a, uint32(b)+1052)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+1056)) = p
		*(*int32)(unsafe.Add(a, uint32(b)+1060)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+1064)) = q
		*(*int32)(unsafe.Add(a, uint32(b)+1068)) = r
		*(*int32)(unsafe.Add(a, uint32(b)+1072)) = s
		*(*int32)(unsafe.Add(a, uint32(b)+1076)) = t
		*(*int32)(unsafe.Add(a, uint32(b)+1080)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+1084)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+1092)) = v
		*(*int32)(unsafe.Add(a, uint32(b)+1088)) = w
		*(*int32)(unsafe.Add(a, uint32(b)+1096)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+1100)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+1104)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+1108)) = y
		*(*float64)(unsafe.Add(a, uint32(b)+1112)) = C
		*(*int64)(unsafe.Add(a, uint32(b)+1120)) = D
		*(*int32)(unsafe.Add(a, uint32(b)+1132)) = c
		cn = b + 712
		*(*int64)(unsafe.Add(a, uint32(cn)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cn))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(Y)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = int64(uint64(Y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+712)) = base.F64_convert_i32_u(base.I32_wrap_i64(Y))
	goto f
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+1004)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+1000)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+1016)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1028)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1032)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1036)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1040)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1044)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1048)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1056)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1092)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1088)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1096)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+1112)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = c
	co = Fn10049(m, v, 67)
	a = m.M
	cp = c + co
	*(*int32)(unsafe.Add(a, uint32(cp))) = 1
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(bu+8))))
	*(*uint16)(unsafe.Add(a, uint32(cp)+4)) = uint16(dF)
	Q = 67
	O = base.F64_convert_i32_u(co)
	J = ae
	K = A
	goto c
ar:
	if !(85 <= uint32(aK)) {
		aL = 2
		goto n
	}
	if !(87 <= uint32(aK)) {
		aL = 4
		goto n
	}
	if aK == 90 {
		goto aV
	}
	cv = 8
aW:
	if aK == 89 {
		goto aX
	}
	cw = cv
aY:
	aL = cw
	goto n
aV:
	cv = 4
	goto aW
aX:
	cw = 2
	goto aY
D:
	dI = Fn10005(m, bd)
	a = m.M
	bA = dI
	goto at
as:
	if bz*aL+a2 <= a3 {
		bB = bz
		goto C
	}
	N = bc
	goto e
E:
	dJ = Fn10005(m, N)
	a = m.M
	bC = dJ
	goto au
an:
	if Q == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1004)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+1000)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+1016)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+1028)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1032)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1036)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1040)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1044)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1048)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1052)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+1056)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1060)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1064)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1092)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1088)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1096)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+1100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1104)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+1108)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+1112)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = c
	fo = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fp
	dN = Fn10003(m, b+288)
	a = m.M
	if dN == 0 {
		goto m
	}
	goto ao
al:
	bR = base.F64_convert_i32_u(base.I32_wrap_i64(aa))
	bj = int64(uint64(aa)>>43) & 255
	goto am
y:
	d1 = *(*int32)(unsafe.Add(a, _consts[33]))
	cG = d1 + cF*164 + -164
	cH = b + 452
	if cH == 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(cG))) = cH
	S = 2
	aN = be
	bo = T
	bp = U
	aO = V
	aQ = Z
	aF = 0
	aW = S
	H = aN
	F = bo
	A = bp
	C = aO
	D = aQ
	aX = aF
	goto j
ai:
	d0 = *(*int32)(unsafe.Add(a, _consts[29]))
	cF = d0
	goto y
ag:
	aM = bF << 1
	goto ah
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	if ab&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1004)) = F
		*(*int32)(unsafe.Add(a, uint32(b)+1000)) = A
		*(*int64)(unsafe.Add(a, uint32(b)+1008)) = B
		*(*float64)(unsafe.Add(a, uint32(b)+1016)) = z
		*(*int32)(unsafe.Add(a, uint32(b)+1028)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+1032)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+1036)) = k
		*(*int32)(unsafe.Add(a, uint32(b)+1040)) = l
		*(*int32)(unsafe.Add(a, uint32(b)+1044)) = n
		*(*int32)(unsafe.Add(a, uint32(b)+1048)) = o
		*(*int32)(unsafe.Add(a, uint32(b)+1052)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+1056)) = p
		*(*int32)(unsafe.Add(a, uint32(b)+1060)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+1064)) = q
		*(*int32)(unsafe.Add(a, uint32(b)+1068)) = r
		*(*int32)(unsafe.Add(a, uint32(b)+1072)) = s
		*(*int32)(unsafe.Add(a, uint32(b)+1076)) = t
		*(*int32)(unsafe.Add(a, uint32(b)+1080)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+1084)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+1092)) = v
		*(*int32)(unsafe.Add(a, uint32(b)+1088)) = w
		*(*int32)(unsafe.Add(a, uint32(b)+1096)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+1100)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+1104)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+1108)) = y
		*(*float64)(unsafe.Add(a, uint32(b)+1112)) = C
		*(*int64)(unsafe.Add(a, uint32(b)+1120)) = D
		*(*int32)(unsafe.Add(a, uint32(b)+1132)) = c
		cI = b + 584
		*(*int64)(unsafe.Add(a, uint32(cI)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cI))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ab)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = int64(uint64(ab)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+584)) = base.F64_convert_i32_u(base.I32_wrap_i64(ab))
	goto k
W:
	if !(18444492273895866367 < uint64(ac)) {
		*(*int64)(unsafe.Add(a, uint32(e))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+520)) = ac
		goto l
	}
	if ac&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1004)) = F
		*(*int32)(unsafe.Add(a, uint32(b)+1000)) = A
		*(*int64)(unsafe.Add(a, uint32(b)+1008)) = B
		*(*float64)(unsafe.Add(a, uint32(b)+1016)) = z
		*(*int32)(unsafe.Add(a, uint32(b)+1028)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+1032)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+1036)) = k
		*(*int32)(unsafe.Add(a, uint32(b)+1040)) = l
		*(*int32)(unsafe.Add(a, uint32(b)+1044)) = n
		*(*int32)(unsafe.Add(a, uint32(b)+1048)) = o
		*(*int32)(unsafe.Add(a, uint32(b)+1052)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+1056)) = p
		*(*int32)(unsafe.Add(a, uint32(b)+1060)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+1064)) = q
		*(*int32)(unsafe.Add(a, uint32(b)+1068)) = r
		*(*int32)(unsafe.Add(a, uint32(b)+1072)) = s
		*(*int32)(unsafe.Add(a, uint32(b)+1076)) = t
		*(*int32)(unsafe.Add(a, uint32(b)+1080)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+1084)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+1092)) = v
		*(*int32)(unsafe.Add(a, uint32(b)+1088)) = w
		*(*int32)(unsafe.Add(a, uint32(b)+1096)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+1100)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+1104)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+1108)) = y
		*(*float64)(unsafe.Add(a, uint32(b)+1112)) = C
		*(*int64)(unsafe.Add(a, uint32(b)+1120)) = D
		*(*int32)(unsafe.Add(a, uint32(b)+1132)) = c
		cK = b + 520
		*(*int64)(unsafe.Add(a, uint32(cK)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cK))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ac)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(e))) = int64(uint64(ac)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+520)) = base.F64_convert_i32_u(base.I32_wrap_i64(ac))
	goto l
aa:
	cL = int32(f6)
	m.G0 = b
	cM = *(*int32)(unsafe.Add(a, uint32(cL+4)))
	bG = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = b + 452
	cO = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	if cO == 0 {
		goto M
	}
	if cN == 0 {
		goto M
	}
	eh = *(*int32)(unsafe.Add(a, uint32(bG)))
	if eh == cN {
		goto a0
	}
	bH = 0
a1:
	if bH != 0 {
		ei = *(*int32)(unsafe.Add(a, uint32(b)+1132))
		f7 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
		eR = *(*float64)(unsafe.Add(a, uint32(b)+1112))
		ej = *(*int32)(unsafe.Add(a, uint32(b)+1108))
		ek = *(*int32)(unsafe.Add(a, uint32(b)+1104))
		el = *(*int32)(unsafe.Add(a, uint32(b)+1100))
		em = *(*int32)(unsafe.Add(a, uint32(b)+1096))
		en = *(*int32)(unsafe.Add(a, uint32(b)+1092))
		eo = *(*int32)(unsafe.Add(a, uint32(b)+1088))
		ep = *(*int32)(unsafe.Add(a, uint32(b)+1084))
		eq = *(*int32)(unsafe.Add(a, uint32(b)+1080))
		er = *(*int32)(unsafe.Add(a, uint32(b)+1076))
		es = *(*int32)(unsafe.Add(a, uint32(b)+1072))
		et = *(*int32)(unsafe.Add(a, uint32(b)+1068))
		eu = *(*int32)(unsafe.Add(a, uint32(b)+1064))
		ev = *(*int32)(unsafe.Add(a, uint32(b)+1060))
		ew = *(*int32)(unsafe.Add(a, uint32(b)+1056))
		ex = *(*int32)(unsafe.Add(a, uint32(b)+1052))
		ey = *(*int32)(unsafe.Add(a, uint32(b)+1048))
		ez = *(*int32)(unsafe.Add(a, uint32(b)+1044))
		eA = *(*int32)(unsafe.Add(a, uint32(b)+1040))
		eB = *(*int32)(unsafe.Add(a, uint32(b)+1036))
		eC = *(*int32)(unsafe.Add(a, uint32(b)+1032))
		eD = *(*int32)(unsafe.Add(a, uint32(b)+1028))
		eS = *(*float64)(unsafe.Add(a, uint32(b)+1016))
		f8 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
		eE = *(*int32)(unsafe.Add(a, uint32(b)+1004))
		eF = *(*int32)(unsafe.Add(a, uint32(b)+1000))
		b1 = bH
		bI = ah
		bl = ei
		bJ = I
		aS = eE
		aT = eF
		bf = f8
		a5 = eS
		ak = eD
		al = eC
		am = eB
		an = eA
		ao = ez
		ap = ey
		aq = ex
		ar = ew
		as = ev
		at = eu
		au = et
		av = es
		aw = er
		ax = eq
		ay = ep
		az = en
		aA = eo
		aB = em
		aC = el
		aD = ek
		aE = ej
		a6 = eR
		bg = f7
		bU = aj
		b2 = cM
		goto N
	}
	Fn66(m, bG, cM)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	bH = cO
	goto a1
}
func Fn9304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, a1, co, cp, ht, hu, hv, P, hw, hx, hy, hz, hA, hB, hC, hD int64
	var hE, hF, hG, hH, hI, cq, hJ, hK, cr, hL, hM, hN, hO, hP, hQ, hR int64
	var cs, ct, hS, hT, cu, cv, hU, hV, hW, hX, hY, hZ, cw, h0, cx, cy int64
	var h1, h2, cz, cA, h3, h4, cB, h5, h6, cC, h7, cD, cE, h8, h9, cF int64
	var cG, ia, ib, a2, ic, id, ie, cH, ig, cI, cJ, ih, ii, a3, cK, cL int64
	var ij, ik, cM, cN, cO, il, im, cP, cQ, in, io, a4, cR, cS, ip, iq int64
	var a5, ir, is, it, cT, iu, cU, cV, iv, iw, am, cW, cX, ix, iy, an int64
	var a6, cY, cZ, iz, iA, ao, c0, c1, iB, iC, ap, a7, iD, iE, iF, iG int64
	var c2, c3, iH, iI, iJ, iK, iL, iM, c4, c5, iN, iO, iP, w, c6, iQ int64
	var iR, c7, iS, iT, c8, c9, iU, iV, da, db, dc, dd, iW, iX, de, df int64
	var iY, iZ, dg, dh, di, dj, i0, i1, dk, dl, dm, dn, i2, i3, do, dp int64
	var dq, dr, i4, i5, ds, dt, j, du, i6, i7, dv, i8, i9, dw, ja, jb int64
	var jc, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, p int64
	var jr, dx, js, jt, ju, jv, dy, dz, jw, jx, dA, jy, jz, jA, jB, jC int64
	var jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, q, jP, dB, jQ int64
	var jR, jS, jT, dC, dD, jU, jV, dE, jW, jX, jY, jZ, j0, j1, j2, j3 int64
	var j4, j5, j6, j7, j8, dF, j9, ka, kb, kc, kd, ke, kf int64
	var kg, b, y, Q, a8, kh, dG, ki, kj, kk, kl, km, kn, ko, kp, kq int32
	var kr, aq, ks, dH, dI, kt, ku, kv, kw, kx, d, ky, kz, kA, a9, kB int32
	var kC, kD, ba, kE, kF, kG, kH, kI, bb, kJ, kK, dJ, kL, kM, dK, dL int32
	var dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1 int32
	var d2, d3, d4, kN, d5, kO, kP, bc, kQ, bd, kR, kS, kT, kU, kV, kW int32
	var kX, kY, R, kZ, n, k0, o, k1, x, k2, be, k3, d6, bf, d7, z int32
	var ar, bg, d8, d9, ea, eb, bh, ec, S, bi, ed, ee, ef, eg, as, bj int32
	var T, eh, ei, ej, bk, bl, ek, el, em, en, eo, k4, k5, k6, e, bm int32
	var k7, k8, k9, la, lb, ep, bn, eq, A, bo, er, es, et, eu, bp, ev int32
	var U, bq, ew, ex, ey, ez, at, br, V, eA, eB, eC, bs, bt, eD, eE int32
	var eF, eG, eH, bu, au, eI, eJ, lc, eK, av, bv, ld, eL, bw, eM, eN int32
	var W, eO, eP, r, eQ, B, aw, le, bx, C, eR, eS, eT, eU, ax, eV int32
	var lf, lg, eW, eX, X, by, lh, eY, li, eZ, e0, lj, e1, ay, lk, bz int32
	var bA, az, e2, e3, ll, aA, bB, aB, lm, e4, Y, e5, e6, ln, e7, e8 int32
	var lo, e9, bC, lp, lq, bD, fa, fb, fc, Z, lr, fd, fe, ls, lt, bE int32
	var ff, fg, bF, bG, lu, fh, lv, aa, lw, fi, fj, lx, ly, bH, D, lz int32
	var fk, lA, lB, aC, fl, lC, lD, fm, fn, fo, fp, fq, E, lE, bI, bJ int32
	var lF, fr, F, bK, fs, ft, aD, aE, bL, lG, fu, aF, bM, G, lH, lI int32
	var lJ, lK, lL, ab, fv, aG, bN, lM, fw, fx, fy, fz, lN, bO, fA, fB int32
	var fC, fD, fE, fF, fG, lO, fH, fI, fJ, bP, lP, fK, fL, lQ, fM, fN int32
	var lR, fO, fP, fQ, lS, lT, ac, lU, ad, aH, bQ, bR, bS, fR, fS, lV int32
	var lW, bT, fT, bU, lX, lY, lZ, l4, bV, aI, fU, fV, l5, fW, aJ, bW int32
	var l6, fX, bX, fY, fZ, ae, f0, f1, s, f2, f, H, aK, l7, bY, af int32
	var f3, f4, f5, f6, aL, f7, l8, l9, f8, f9, ag, bZ, ma, ga, mb, gb int32
	var gc, mc, gd, aM, md, b0, b1, aN, ge, gf, me, aO, b2, aP, mf, gg int32
	var ah, gh, gi, mg, gj, gk, mh, gl, b3, mi, mj, gm, b4, gn, gp, ai int32
	var gq, mk, ml, b5, b6, b7, mm, gr, mn, I, mo, gs, mp, mq, mr, aQ int32
	var b8, ms, mt, gt, gu, gv, gw, gx, J, mu, b9, ca, mv, gy, K, cb int32
	var gz, gA, aR, aS, cc, mw, gB, aT, cd, L, mx, my, mz, mA, mB, aj int32
	var gC, aU, ce, mC, gD, gE, gF, gG, mD, cf, gH, gI, gJ, gK, gL, gM int32
	var gN, mE, gO, gP, gQ, cg, mF, aV, gR, mG, gS, gT, mH, gU, gV, ch int32
	var aW, mI, gW, ci, gX, mJ, gY, mK, mL, mM, gZ, cj, ck, mN, mO, mP int32
	var mQ, mR, aX, g0, aY, mS int32
	var mT, mU, cl, mV, aZ, mW, mX, g1, g2, cm, g3, g4, g5, g6, g7, g8 float64
	var g9, ha, k, hb, l, hc, hd, he, h, mY, i, mZ, a0, hf, hg, hh float64
	var hi, m0, t, hj, g, hk, hl, hm, hn, ho, hp, hq, m1, m2, m3, hr float64
	var u, m4, ak, N, m5, hs, v, m6, al, O, m7, m8, m9, na, cn float64
	c = 0
	kg = m.G0
	b = kg - 2160
	m.G0 = b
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
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if y&-129 == 67 {
		goto n
	}
	if y < 6 {
		goto n
	}
	mT = *(*float64)(unsafe.Add(a, uint32(l1)))
	Q = base.I32_trunc_sat_f64_u(mT)
	if base.B2i32(y == 7)&base.B2i32(Q == 0) != 0 {
		goto n
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a8&-129 == 67 {
		goto o
	}
	if a8 < 6 {
		goto o
	}
	mU = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(a8 == 7)&base.B2i32(base.I32_trunc_sat_f64_u(mU) == 0) != 0 {
		goto o
	}
	cl = *(*float64)(unsafe.Add(a, uint32(l2)))
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(a1) != 7 {
		aZ = cl
		P = a1
		goto v
	}
	if base.I32_trunc_sat_f64_u(cl) == 0 {
		aZ = cl
		P = a1
		goto v
	}
	co = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = co
	cp = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = cp
	ht = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = hu
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = co
	Fn9293(m, b+2128, b+1568, b+1552)
	a = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	mV = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	aZ = mV
	P = hv
v:
	dG = base.I32_wrap_i64(P)
	if dG != 5 {
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = aZ
w:
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = hB
	if y != 33 {
		goto al
	}
	hC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hH
	Fn8787(m, b+2144, b+32, b+16, b)
	a = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	mW = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_ne(mW, float64(0)) != 0 {
		goto d
	}
	Fn10017(m, 42, 70560)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ke = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kf
	m.G0 = b + 2160
	return
i:
	cx = 4659044183258955776
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = cx
	cy = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = cy
	h1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = h2
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cy
	Fn8774(m, b+2144, b+1408, b+1392)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	cm = float64(0)
	g3 = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_eq(g3, cm) != 0 {
		g6 = cm
		goto am
	}
	cz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cz
	cA = 4659044183258955776
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = cA
	h3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = h4
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cz
	Fn9303(m, b+2048, b+1376, b+1360, -2091850227)
	a = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	if 1 < uint64(cB+-1) {
		goto an
	}
	g4 = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	g5 = float64(0)
	a9 = base.F64_gt(g4, g5) | base.F64_lt(g4, g5)
x:
	g6 = base.F64_convert_i32_s(a9)
am:
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = g6
	cC = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = cC
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = h7
	cD = 4658921037956644864
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = cD
	cE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = cE
	h8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = h9
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cE
	Fn8774(m, b+2144, b+1328, b+1312)
	a = m.M
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	g7 = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_eq(g7, float64(0)) != 0 {
		ha = cm
		goto ao
	}
	cF = 4658921037956644864
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = cF
	cG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = cG
	ia = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ib
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cG
	Fn9303(m, b+2144, b+1296, b+1280, 378559351)
	a = m.M
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = a2
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = ic
	if 1 < uint64(a2+-1) {
		goto ap
	}
	g8 = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	g9 = float64(0)
	ba = base.F64_gt(g8, g9) | base.F64_lt(g8, g9)
y:
	ha = base.F64_convert_i32_s(ba)
ao:
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = ha
	cH = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cH
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ig
	cI = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = cI
	cJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cJ
	ih = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ii
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cJ
	Fn8774(m, b+2144, b+1248, b+1232)
	a = m.M
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	k = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_eq(k, float64(0)) != 0 {
		goto aq
	}
	cK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cK
	cL = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = cL
	ij = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ik = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ik
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ij
	Fn9303(m, b+2144, b+1216, b+1200, 344506837)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cM
ar:
	il = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = im
	cP = 4659114552003133440
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = cP
	cQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = cQ
	in = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = in
	io = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = io
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cQ
	Fn8774(m, b+2144, b+1184, b+1168)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	hb = float64(0)
	l = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_eq(l, hb) != 0 {
		he = hb
		goto as
	}
	cR = 4659114552003133440
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = cR
	cS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = cS
	ip = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = iq
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = cS
	Fn9303(m, b+2144, b+1152, b+1136, 1217607948)
	a = m.M
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = a5
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = ir
	if 1 < uint64(a5+-1) {
		goto at
	}
	hc = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	hd = float64(0)
	bb = base.F64_gt(hc, hd) | base.F64_lt(hc, hd)
z:
	he = base.F64_convert_i32_s(bb)
as:
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = he
	cT = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = cT
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = iu
	cU = 4659079367631044608
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = cU
	cV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cV
	iv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = iw
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cV
	Fn8774(m, b+2144, b+1104, b+1088)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_ne(h, float64(0)) != 0 {
		goto au
	}
	am = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = am
A:
	cY = 4659096959817089024
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = cY
	cZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = cZ
	iz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = iA
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cZ
	Fn8774(m, b+2144, b+1040, b+1024)
	a = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_ne(i, float64(0)) != 0 {
		goto av
	}
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ao
B:
	dL = base.F64_gt(h, float64(-2.147483649e+09)) & base.F64_lt(h, float64(2.147483648e+09))
	if dL != 1 {
		goto aw
	}
	dO = base.I32_trunc_sat_f64_s(h)
ax:
	dP = base.F64_gt(i, float64(-2.147483649e+09)) & base.F64_lt(i, float64(2.147483648e+09))
	if dP != 1 {
		goto ay
	}
	dS = base.I32_trunc_sat_f64_s(i)
az:
	if dS|dO == 0 {
		goto aA
	}
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto C
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto C
	}
	dV = base.I32_trunc_sat_f64_s(k)
aB:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto D
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto D
	}
	dY = base.I32_trunc_sat_f64_s(l)
aC:
	if dY|dV != 0 {
		goto aD
	}
aA:
	if dL == 0 {
		goto aE
	}
	d1 = base.I32_trunc_sat_f64_s(h)
aF:
	if dP == 0 {
		goto aG
	}
	d4 = base.I32_trunc_sat_f64_s(i)
aH:
	iD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = iG
	Fn9305(m, b+1936, b+976, b+960)
	a = m.M
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	d5 = d4 | d1
	a0 = base.F64_convert_i32_s(d5)
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	if 1 < uint64(c2+-1) {
		goto aI
	}
	hf = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	hg = float64(0)
	if base.F64_gt(hf, hg)|base.F64_lt(hf, hg) == 1 {
		goto E
	}
	j = 2
	g = a0
e:
	R = base.F64_ne(g, float64(0))
	du = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	if 1 < uint64(du+-1) {
		goto aJ
	}
	hk = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	hl = float64(0)
	if base.F64_gt(hk, hl)|base.F64_lt(hk, hl) != 1 {
		n = R
		goto j
	}
	n = R | 2
j:
	dv = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	if 1 < uint64(dv+-1) {
		goto aK
	}
	hm = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	hn = float64(0)
	if base.F64_gt(hm, hn)|base.F64_lt(hm, hn) != 1 {
		o = n
		goto k
	}
	o = n | 4
k:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	if 1 < uint64(dw+-1) {
		goto aL
	}
	ho = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	hp = float64(0)
	if base.F64_gt(ho, hp)|base.F64_lt(ho, hp) != 1 {
		x = o
		goto l
	}
	x = o | 8
l:
	if d == -1 {
		goto f
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = j
	if 1 < uint64(j+-1) {
		goto aM
	}
	hq = float64(0)
	be = base.F64_gt(g, hq) | base.F64_lt(g, hq) ^ 1
F:
	if x != 14 {
		goto G
	}
	if be == 0 {
		goto G
	}
	je = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = jf
	Fn9295(m, b+1920, b+432)
	a = m.M
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	jg = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = jj
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+2104))
	if d6 == 5 {
		s = 0
		goto H
	}
	m1 = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	bf = base.I32_trunc_sat_f64_u(m1)
	d7 = 2147483647
	if uint32(bf) < uint32(d7) {
		goto aN
	}
	z = d7
aO:
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
	bg = *(*int32)(unsafe.Add(a, uint32(ar+bf)))
	if d6 != 67 {
		goto aP
	}
	d8 = 1
	d9 = bg << (uint(d8) % 32)
	if d8 <= d9 {
		goto aQ
	}
	ae = 374761393
p:
	f0 = (int32(uint32(ae)>>15) ^ ae) * -2048144777
	f1 = (int32(uint32(f0)>>13) ^ f0) * -1028477379
	s = int32(uint32(f1)>>16) ^ f1
H:
	hs = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	f2 = base.I32_trunc_sat_f64_u(hs)
	if f2 == 0 {
		goto c
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	v = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	H = f + f2
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(H)+6)))
	if aK != 0 {
		goto aR
	}
	jP = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = jP
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = hs
	l7 = *(*int32)(unsafe.Add(a, uint32(H)))
	bY = l7 * 20
	af = *(*int32)(unsafe.Add(a, uint32(H)+12))
	f3 = bY + af
	if base.I32_wrap_i64(q) != 5 {
		goto aS
	}
	if bY < 1 {
		goto c
	}
	f4 = base.I32_trunc_sat_f64_u(v)
	f5 = 2147483647
	if uint32(f4) < uint32(f5) {
		goto aT
	}
	f6 = f5
aU:
	aL = af
aV:
	f7 = f + aL
	l8 = *(*int32)(unsafe.Add(a, uint32(f7+4)))
	if l8 != f6 {
		goto aW
	}
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(f7+18))))
	if l9&255 == 5 {
		I = aL
		goto g
	}
aW:
	f8 = aL + 20
	if f8 < f3 {
		aL = f8
		goto aV
	}
c:
	gZ = *(*int32)(unsafe.Add(a, _consts[1]))
	m9 = *(*float64)(unsafe.Add(a, uint32(l1)))
	cj = base.I32_trunc_sat_f64_u(m9)
	ck = gZ + cj
	mN = *(*int32)(unsafe.Add(a, uint32(ck)))
	if uint32(mN) <= uint32(d) {
		goto I
	}
	mO = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	if uint32(mO) <= uint32(d) {
		goto I
	}
	mP = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	j4 = *(*int64)(unsafe.Add(a, uint32(gZ+mP+d<<3)))
	if j4 != 0 {
		aX = cj
		goto q
	}
I:
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j6
	Fn9344(m, b+2144, b+272)
	a = m.M
	mQ = m.ExcPending
	if mQ != 0 {
		goto a
	}
	na = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_eq(na, float64(0)) != 0 {
		aX = cj
		goto q
	}
	Fn10017(m, 42, 4504)
	a = m.M
	mR = m.ExcPending
	if mR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	d = -1
	goto i
K:
	d = aq
	goto i
aX:
	Fn10017(m, 42, 4024)
	a = m.M
	kx = m.ExcPending
	if kx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn10017(m, 42, 48)
	a = m.M
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn10017(m, 42, 16)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = aZ
	if dG&-129 == 67 {
		hw = *(*int64)(unsafe.Add(a, uint32(b)+2152))
		*(*int64)(unsafe.Add(a, uint32(b)+2136)) = hw
		hx = *(*int64)(unsafe.Add(a, uint32(b)+2144))
		*(*int64)(unsafe.Add(a, uint32(b)+2128)) = hx
		goto w
	}
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = hz
	Fn9072(m, b+2128, b+1536)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	goto w
al:
	if 11 < uint32(y+-80) {
		goto aY
	}
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	if hI&4294967167 == 67 {
		goto aZ
	}
	cq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = cq
a0:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = cr
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = hL
	if base.I32_wrap_i64(cr) != 1 {
		goto J
	}
	hM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hR
	Fn9583(m, b+2144, b+80, b+64, b+48)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	mX = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_ne(mX, float64(0)) != 0 {
		goto d
	}
	Fn10017(m, 42, 3896)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	if y != 72 {
		goto J
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	if base.I32_wrap_i64(cs) != 195 {
		goto r
	}
	g1 = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = cs
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = g1
	ko = *(*int32)(unsafe.Add(a, _consts[1]))
	kp = *(*int32)(unsafe.Add(a, uint32(ko+base.I32_trunc_sat_f64_u(g1))))
	if kp != 6 {
		goto r
	}
	ct = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ct
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = hT
	cu = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ct
	kq = Fn10130(m, b+1520, b+1504)
	a = m.M
	if kq == 0 {
		goto r
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(Q)
	cv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cv
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = hW
	Fn9005(m, b+2144, b+1488, b+1472)
	a = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	goto d
aZ:
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = hK
	Fn8938(m, b+2144, b+1424)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	goto a0
r:
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = hY
	aq = Fn9209(m, b+1456)
	a = m.M
	ks = m.ExcPending
	if ks != 0 {
		goto a
	}
	if aq == -1 {
		d = -1
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 72
	g2 = base.F64_convert_i32_u(Q)
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = g2
	dH = *(*int32)(unsafe.Add(a, _consts[1]))
	hZ = int64(*(*uint32)(unsafe.Add(a, uint32(dH+Q))))
	if base.I64_extend_i32_s(aq) < hZ {
		goto K
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = g2
	cw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cw
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = h0
	dI = Fn9235(m, b+1440)
	a = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	if dI == 0 {
		goto K
	}
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(dH+dI)+16)))
	if ku&8 == 0 {
		goto aX
	}
	d = aq
	goto i
an:
	if base.B2i32(cB == 0) != 0 {
		a9 = 0
		goto x
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = h6
	kA = Fn10003(m, b+1344)
	a = m.M
	a9 = kA
	goto x
ap:
	if base.B2i32(a2 == 0) != 0 {
		ba = 0
		goto y
	}
	id = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ie
	kD = Fn10003(m, b+1264)
	a = m.M
	ba = kD
	goto y
aq:
	cO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = cO
	goto ar
at:
	if base.B2i32(a5 == 0) != 0 {
		bb = 0
		goto z
	}
	is = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = it
	kI = Fn10003(m, b+1120)
	a = m.M
	bb = kI
	goto z
aP:
	bV = z + bg
	if bg < 4 {
		aJ = z
		bW = 374761393
		goto a1
	}
	aI = z
	fU = 374761393
a2:
	fV = aI + 4
	l5 = *(*int32)(unsafe.Add(a, uint32(ar+4+aI)))
	fW = base.I32_rotl(l5*-1028477379+fU, int32(17)) * 668265263
	if aI+8 <= bV {
		aI = fV
		fU = fW
		goto a2
	}
	aJ = fV
	bW = fW
a1:
	if bV == aJ {
		bX = bW
		goto a3
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(ar+aJ)+4))
	fX = -1
	bX = base.I32_rotl(l6&int32(int64(fX<<(uint((bV-aJ)<<3)%32))^int64(fX))*-1028477379+bW, int32(17)) * 668265263
a3:
	fY = (int32(uint32(bX)>>15) ^ bX) * -2048144777
	fZ = (int32(uint32(fY)>>13) ^ fY) * -1028477379
	s = int32(uint32(fZ)>>16) ^ fZ
	goto H
b:
	Fn10017(m, 42, 4504)
	a = m.M
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if base.F64_eq(g, float64(0)) != 0 {
		goto a4
	}
	jA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jH
	Fn9341(m, b+2144, b+144, b+128, b+112, b+96, x)
	a = m.M
	lS = m.ExcPending
	if lS != 0 {
		goto a
	}
a5:
	if d == -1 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 72
	m5 = *(*float64)(unsafe.Add(a, uint32(l1)))
	ac = base.I32_trunc_sat_f64_u(m5)
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(ac)
	lU = *(*int32)(unsafe.Add(a, _consts[1]))
	jO = int64(*(*uint32)(unsafe.Add(a, uint32(lU+ac))))
	if base.I64_extend_i32_s(d) < jO {
		goto a6
	}
	ad = d + 1
	aH = *(*int32)(unsafe.Add(a, _consts[1]))
	bQ = aH + ac
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if uint32(bR) <= uint32(ad) {
		bT = aH
		goto L
	}
	bS = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	if uint32(bS) <= uint32(ad) {
		bT = aH
		goto L
	}
	if uint32(bR) < uint32(bS) {
		goto a7
	}
	fR = bS
a8:
	fS = (fR - ad) << 3
	if fS == 0 {
		goto a9
	}
	lV = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	base.MemoryFill(m, aH+lV+ad<<3, int32(0), fS)
a9:
	lW = *(*int32)(unsafe.Add(a, _consts[1]))
	bT = lW
L:
	*(*int32)(unsafe.Add(a, uint32(bT+ac))) = ad
a6:
	fT = *(*int32)(unsafe.Add(a, _consts[1]))
	bU = fT + ac
	lX = *(*int32)(unsafe.Add(a, uint32(bU)))
	if uint32(lX) <= uint32(d) {
		goto M
	}
	lY = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	if uint32(lY) <= uint32(d) {
		goto M
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	*(*int64)(unsafe.Add(a, uint32(fT+lZ+d<<3))) = 0
M:
	goto d
G:
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	bm = e + Q
	k7 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if uint32(k7) <= uint32(d) {
		goto N
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	if uint32(k8) <= uint32(d) {
		goto N
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	jk = *(*int64)(unsafe.Add(a, uint32(e+k9+d<<3)))
	if jk != 0 {
		goto f
	}
N:
	jl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = jm
	Fn9344(m, b+2144, b+576)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	m2 = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_eq(m2, float64(0)) != 0 {
		goto f
	}
	jn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = jo
	Fn9295(m, b+2064, b+560)
	a = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = jq
	ep = *(*int32)(unsafe.Add(a, uint32(b)+2104))
	if ep == 5 {
		r = 0
		goto O
	}
	m3 = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	bn = base.I32_trunc_sat_f64_u(m3)
	eq = 2147483647
	if uint32(bn) < uint32(eq) {
		goto ba
	}
	A = eq
bb:
	bo = *(*int32)(unsafe.Add(a, uint32(e+bn)))
	if ep != 67 {
		goto bc
	}
	er = 1
	es = bo << (uint(er) % 32)
	if er <= es {
		goto bd
	}
	W = 374761393
s:
	eO = (int32(uint32(W)>>15) ^ W) * -2048144777
	eP = (int32(uint32(eO)>>13) ^ eO) * -1028477379
	r = int32(uint32(eP)>>16) ^ eP
O:
	hr = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	eQ = base.I32_trunc_sat_f64_u(hr)
	if eQ == 0 {
		goto b
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	u = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	B = e + eQ
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(B)+6)))
	if aw != 0 {
		goto be
	}
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = jr
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = hr
	le = *(*int32)(unsafe.Add(a, uint32(B)))
	bx = le * 20
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	eR = bx + C
	if base.I32_wrap_i64(p) != 5 {
		goto bf
	}
	if bx < 1 {
		goto b
	}
	eS = base.I32_trunc_sat_f64_u(u)
	eT = 2147483647
	if uint32(eS) < uint32(eT) {
		goto bg
	}
	eU = eT
bh:
	ax = C
bi:
	eV = e + ax
	lf = *(*int32)(unsafe.Add(a, uint32(eV+4)))
	if lf != eU {
		goto bj
	}
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(eV+18))))
	if lg&255 == 5 {
		D = ax
		goto h
	}
bj:
	eW = ax + 20
	if eW < eR {
		ax = eW
		goto bi
	}
	goto b
P:
	Fn10017(m, 42, 4080)
	a = m.M
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
au:
	cW = 4659079367631044608
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = cW
	cX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = cX
	ix = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = iy
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cX
	Fn9303(m, b+2144, b+1072, b+1056, -1892672149)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = an
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = a6
	dJ = base.I32_wrap_i64(an)
	if dJ == 6 {
		goto A
	}
	if dJ != 0 {
		goto P
	}
	mY = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	if base.I32_trunc_sat_f64_u(mY) != 0 {
		goto P
	}
	goto A
Q:
	Fn10017(m, 42, 4112)
	a = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
av:
	c0 = 4659096959817089024
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = c0
	c1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = c1
	iB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = iC
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c1
	Fn9303(m, b+2144, b+1008, b+992, 1512546099)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ap
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = a7
	dK = base.I32_wrap_i64(ap)
	if dK == 6 {
		goto B
	}
	if dK != 0 {
		goto Q
	}
	mZ = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	if base.I32_trunc_sat_f64_u(mZ) != 0 {
		goto Q
	}
	goto B
aw:
	if base.F64_lt(h, float64(0)) != 0 {
		goto bk
	}
	dM = 2147483647
bl:
	if base.F64_ne(h, h) != 0 {
		goto bm
	}
	dN = dM
bn:
	dO = dN
	goto ax
bk:
	dM = -2147483648
	goto bl
bm:
	dN = 0
	goto bn
ay:
	if base.F64_lt(i, float64(0)) != 0 {
		goto bo
	}
	dQ = 2147483647
bp:
	if base.F64_ne(i, i) != 0 {
		goto bq
	}
	dR = dQ
br:
	dS = dR
	goto az
bo:
	dQ = -2147483648
	goto bp
bq:
	dR = 0
	goto br
aD:
	Fn10017(m, 42, 4144)
	a = m.M
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	if base.F64_lt(k, float64(0)) != 0 {
		goto bs
	}
	dT = 2147483647
bt:
	if base.F64_ne(k, k) != 0 {
		goto bu
	}
	dU = dT
bv:
	dV = dU
	goto aB
bs:
	dT = -2147483648
	goto bt
bu:
	dU = 0
	goto bv
D:
	if base.F64_lt(l, float64(0)) != 0 {
		goto bw
	}
	dW = 2147483647
bx:
	if base.F64_ne(l, l) != 0 {
		goto by
	}
	dX = dW
bz:
	dY = dX
	goto aC
bw:
	dW = -2147483648
	goto bx
by:
	dX = 0
	goto bz
aE:
	if base.F64_lt(h, float64(0)) != 0 {
		goto bA
	}
	dZ = 2147483647
bB:
	if base.F64_ne(h, h) != 0 {
		goto bC
	}
	d0 = dZ
bD:
	d1 = d0
	goto aF
bA:
	dZ = -2147483648
	goto bB
bC:
	d0 = 0
	goto bD
aG:
	if base.F64_lt(i, float64(0)) != 0 {
		goto bE
	}
	d2 = 2147483647
bF:
	if base.F64_ne(i, i) != 0 {
		goto bG
	}
	d3 = d2
bH:
	d4 = d3
	goto aH
bE:
	d2 = -2147483648
	goto bF
bG:
	d3 = 0
	goto bH
E:
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = a3
	if 1 < uint64(a3+-1) {
		goto bI
	}
	hh = float64(0)
	bc = base.F64_gt(k, hh) | base.F64_lt(k, hh) ^ 1
R:
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = a4
	if 1 < uint64(a4+-1) {
		goto bJ
	}
	hi = float64(0)
	bd = base.F64_gt(l, hi) | base.F64_lt(l, hi) ^ 1
S:
	if base.B2i32(d5 == 0)&bc&bd != 1 {
		w = 2
		t = a0
		goto bK
	}
	c4 = 4659079367631044608
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = c4
	c5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = c5
	iN = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = iO
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c5
	Fn8774(m, b+2144, b+896, b+880)
	a = m.M
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	m0 = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	w = iP
	t = m0
bK:
	if base.F64_ne(g7, float64(0)) != 0 {
		goto bL
	}
	c6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = c6
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = iR
	c7 = 4658921037956644864
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c6
	Fn9303(m, b+2064, b+864, b+848, 378559351)
	a = m.M
	kS = m.ExcPending
	if kS != 0 {
		goto a
	}
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = iT
bL:
	if base.F64_ne(g3, float64(0)) != 0 {
		goto bM
	}
	c8 = 4659044183258955776
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = c8
	c9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = c9
	iU = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = iV
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c9
	Fn9303(m, b+2144, b+832, b+816, -2091850227)
	a = m.M
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = da
bM:
	dc = 4659079367631044608
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = dc
	dd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = dd
	iW = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = iX
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dd
	Fn8774(m, b+2144, b+800, b+784)
	a = m.M
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	hj = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.F64_eq(t, float64(0)) != 0 {
		goto bN
	}
	if base.F64_eq(hj, float64(0)) != 0 {
		j = w
		g = t
		goto e
	}
	if base.F64_ne(h, float64(0)) != 0 {
		goto bO
	}
	de = 4659079367631044608
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = de
	df = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = df
	iY = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = iZ
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = df
	Fn9303(m, b+2144, b+704, b+688, -1892672149)
	a = m.M
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = dg
bO:
	if base.F64_ne(i, float64(0)) != 0 {
		j = w
		g = t
		goto e
	}
	di = 4659096959817089024
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = di
	dj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dj
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = i1
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dj
	Fn9303(m, b+2144, b+672, b+656, 1512546099)
	a = m.M
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = dk
	j = w
	g = t
	goto e
aI:
	c3 = 2
	if c2 == 0 {
		j = c3
		g = a0
		goto e
	}
	iH = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = iI
	kO = Fn10003(m, b+944)
	a = m.M
	if kO == 0 {
		j = c3
		g = a0
		goto e
	}
	goto E
bI:
	if base.B2i32(a3 == 0) != 0 {
		bc = 1
		goto R
	}
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = iK
	kP = Fn10003(m, b+928)
	a = m.M
	bc = base.B2i32(kP == 0)
	goto R
bJ:
	if base.B2i32(a4 == 0) != 0 {
		bd = 1
		goto S
	}
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = iM
	kQ = Fn10003(m, b+912)
	a = m.M
	bd = base.B2i32(kQ == 0)
	goto S
bN:
	if base.F64_ne(hj, float64(0)) != 0 {
		j = w
		g = t
		goto e
	}
	if base.F64_ne(k, float64(0)) != 0 {
		goto bP
	}
	dm = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = dm
	dn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dn
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = i3
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dn
	Fn9303(m, b+2144, b+768, b+752, 344506837)
	a = m.M
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = do
bP:
	if base.F64_ne(l, float64(0)) != 0 {
		j = w
		g = t
		goto e
	}
	dq = 4659114552003133440
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = dq
	dr = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dr
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = i5
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dr
	Fn9303(m, b+2144, b+736, b+720, 1217607948)
	a = m.M
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ds
	j = w
	g = t
	goto e
aJ:
	if du == 0 {
		n = R
		goto j
	}
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = i7
	kZ = Fn10003(m, b+640)
	a = m.M
	if kZ == 0 {
		n = R
		goto j
	}
	n = R | 2
	goto j
aK:
	if dv == 0 {
		o = n
		goto k
	}
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = i9
	k0 = Fn10003(m, b+624)
	a = m.M
	if k0 == 0 {
		o = n
		goto k
	}
	o = n | 4
	goto k
aL:
	if dw == 0 {
		x = o
		goto l
	}
	ja = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = jb
	k1 = Fn10003(m, b+608)
	a = m.M
	if k1 == 0 {
		x = o
		goto l
	}
	x = o | 8
	goto l
aM:
	if base.B2i32(j == 0) != 0 {
		be = 1
		goto F
	}
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = jd
	k2 = Fn10003(m, b+592)
	a = m.M
	be = base.B2i32(k2 == 0)
	goto F
aN:
	z = bf
	goto aO
aQ:
	ea = d9 + z
	eb = 0
	bh = eb
	ec = eb
	S = z + 2
	bi = 374761393
bQ:
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(ar+S+2))))
	ee = int32(int64(ed&255<<(uint(bh)%32)) | int64(ec))
	ef = bh + 8
	if ef != 32 {
		as = ef
		bj = ee
		T = bi
		goto bR
	}
	eg = 0
	as = eg
	bj = eg
	T = base.I32_rotl(ee*-1028477379+bi, int32(17)) * 668265263
bR:
	eh = int32(uint32(ed) >> 8)
	if eh == 0 {
		bk = as
		bl = bj
		goto bS
	}
	ei = int32(int64(eh<<(uint(as)%32)) | int64(bj))
	ej = as + 8
	if ej == 32 {
		goto bT
	}
	bk = ej
	bl = ei
bS:
	if ea <= S {
		goto bU
	}
	em = bk
	en = bl
	eo = T
bV:
	bh = em
	ec = en
	S = S + 2
	bi = eo
	goto bQ
bU:
	if bk == 0 {
		ae = T
		goto p
	}
	ae = base.I32_rotl(bl*-1028477379+T, int32(17)) * 668265263
	goto p
bT:
	ek = base.I32_rotl(ei*-1028477379+T, int32(17)) * 668265263
	el = 0
	if S < ea {
		em = el
		en = el
		eo = ek
		goto bV
	}
	ae = ek
	goto p
ba:
	A = bn
	goto bb
bc:
	bu = A + bo
	if bo < 4 {
		av = A
		bv = 374761393
		goto bW
	}
	au = A
	eI = 374761393
bX:
	eJ = au + 4
	lc = *(*int32)(unsafe.Add(a, uint32(e+4+au)))
	eK = base.I32_rotl(lc*-1028477379+eI, int32(17)) * 668265263
	if au+8 <= bu {
		au = eJ
		eI = eK
		goto bX
	}
	av = eJ
	bv = eK
bW:
	if bu == av {
		bw = bv
		goto bY
	}
	ld = *(*int32)(unsafe.Add(a, uint32(e+av)+4))
	eL = -1
	bw = base.I32_rotl(ld&int32(int64(eL<<(uint((bu-av)<<3)%32))^int64(eL))*-1028477379+bv, int32(17)) * 668265263
bY:
	eM = (int32(uint32(bw)>>15) ^ bw) * -2048144777
	eN = (int32(uint32(eM)>>13) ^ eM) * -1028477379
	r = int32(uint32(eN)>>16) ^ eN
	goto O
bd:
	et = A + es
	eu = 0
	bp = eu
	ev = eu
	U = A + 2
	bq = 374761393
bZ:
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(e+U+2))))
	ex = int32(int64(ew&255<<(uint(bp)%32)) | int64(ev))
	ey = bp + 8
	if ey != 32 {
		at = ey
		br = ex
		V = bq
		goto b0
	}
	ez = 0
	at = ez
	br = ez
	V = base.I32_rotl(ex*-1028477379+bq, int32(17)) * 668265263
b0:
	eA = int32(uint32(ew) >> 8)
	if eA == 0 {
		bs = at
		bt = br
		goto b1
	}
	eB = int32(int64(eA<<(uint(at)%32)) | int64(br))
	eC = at + 8
	if eC == 32 {
		goto b2
	}
	bs = eC
	bt = eB
b1:
	if et <= U {
		goto b3
	}
	eF = bs
	eG = bt
	eH = V
b4:
	bp = eF
	ev = eG
	U = U + 2
	bq = eH
	goto bZ
b3:
	if bs == 0 {
		W = V
		goto s
	}
	W = base.I32_rotl(bt*-1028477379+V, int32(17)) * 668265263
	goto s
b2:
	eD = base.I32_rotl(eB*-1028477379+V, int32(17)) * 668265263
	eE = 0
	if U < et {
		eF = eE
		eG = eE
		eH = eD
		goto b4
	}
	W = eD
	goto s
T:
	if fQ == 0 {
		goto b
	}
	goto f
U:
	if base.F64_lt(N, float64(0)) != 0 {
		goto b5
	}
	fO = 2147483647
b6:
	if base.F64_ne(N, N) != 0 {
		goto b7
	}
	fP = fO
b8:
	fQ = fP
	goto T
be:
	if base.I32_wrap_i64(p) != 5 {
		goto b9
	}
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if fk == 0 {
		goto b
	}
	lA = *(*int32)(unsafe.Add(a, _consts[34]))
	lB = *(*int32)(unsafe.Add(a, uint32(e+lA+aw*24)+8))
	aC = lB + e + 17
	fl = fk
ca:
	lC = *(*int32)(unsafe.Add(a, uint32(aC+-5)))
	if lC != base.I32_trunc_sat_f64_u(u) {
		goto cb
	}
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if lD&255 == 5 {
		goto f
	}
cb:
	fm = fl + -1
	if fm == 0 {
		goto b
	}
	aC = aC + 12
	fl = fm
	goto ca
h:
	if D == 0 {
		goto b
	}
	lz = *(*int32)(unsafe.Add(a, uint32(B)+12))
	N = base.F64_add(base.F64_div(base.F64_convert_i32_s(D-lz), float64(20)), float64(1))
	if base.F64_gt(N, float64(-2.147483649e+09)) == 0 {
		goto U
	}
	if base.F64_lt(N, float64(2.147483648e+09)) == 0 {
		goto U
	}
	fQ = base.I32_trunc_sat_f64_s(N)
	goto T
bf:
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if eX&8 != 0 {
		goto cc
	}
	if bx < 1 {
		goto b
	}
	X = C
cd:
	by = e + X
	lh = *(*int32)(unsafe.Add(a, uint32(by)))
	if lh != r {
		goto ce
	}
	eY = *(*int32)(unsafe.Add(a, uint32(by+4)))
	if eY == base.I32_trunc_sat_f64_u(u) {
		D = X
		goto h
	}
	dx = int64(*(*uint8)(unsafe.Add(a, uint32(by+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_s(eY)
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = dx
	js = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = jt
	li = Fn10130(m, b+464, b+448)
	a = m.M
	if li != 0 {
		D = X
		goto h
	}
ce:
	eZ = X + 20
	if eZ < eR {
		X = eZ
		goto cd
	}
	goto b
bg:
	eU = eS
	goto bh
cc:
	if eX&32 == 0 {
		goto cf
	}
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = jv
	e0 = b + 2144
	lj = 0
	e1 = *(*int32)(unsafe.Add(a, _consts[1]))
	m4 = *(*float64)(unsafe.Add(a, uint32(b+512)))
	ay = e1 + base.I32_trunc_sat_f64_u(m4)
	lk = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	bz = e1 + lk
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+19)))
	az = bA & 31
	e2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	e3 = int32(1) << (uint(bA) % 32)
	if e3 < 16 {
		aA = lj
		goto V
	}
	if 15 < uint32(az) {
		goto cg
	}
	ak = base.F64_convert_i32_u(int32(5) << (uint(az) % 32))
ch:
	if base.F64_gt(ak, float64(-2.147483649e+09)) == 0 {
		goto W
	}
	if base.F64_lt(ak, float64(2.147483648e+09)) == 0 {
		goto W
	}
	aA = base.I32_trunc_sat_f64_s(ak)
V:
	bB = int32(int64(bz) + int64(int32(20)<<(uint(bA)%32)))
	if aA == 0 {
		goto ci
	}
	base.MemoryFill(m, bB, int32(0), aA)
ci:
	if e2 < 1 {
		goto cj
	}
	aB = 0
ck:
	lm = *(*int32)(unsafe.Add(a, uint32(bz+aB*20)))
	e4 = lm
cl:
	Y = e4 & int32(int64(int32(2)<<(uint(az)%32))+int64(int32(-1)))
	if e3 < 32769 {
		goto cm
	}
	e5 = 2
	e6 = bB + int32(uint32(Y)>>(uint(e5)%32))*20 + Y<<(uint(e5)%32)&12
	ln = *(*int32)(unsafe.Add(a, uint32(e6)))
	if ln != 0 {
		goto X
	}
	e7 = aB + 1
	*(*int32)(unsafe.Add(a, uint32(e6))) = e7
	bC = e7
cn:
	if bC != e2 {
		aB = bC
		goto ck
	}
cj:
	dy = 0
	*(*int64)(unsafe.Add(a, uint32(e0))) = dy
	*(*int64)(unsafe.Add(a, uint32(e0)+8)) = dy
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+4)))
	lq = lp & 223
	*(*uint8)(unsafe.Add(a, uint32(ay)+4)) = uint8(lq)
cf:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(e+C)+19)))
	fa = int32(int64(int32(20)<<(uint(bD)%32)) + int64(C))
	fb = int32(1) << (uint(bD) % 32)
	fc = int32(int64(int32(2)<<(uint(bD)%32)) + int64(int32(-1)))
	Z = r & fc
	lr = *(*int32)(unsafe.Add(a, _consts[1]))
	fd = lr + fa
	if fb < 32769 {
		goto co
	}
	fe = 2
	ls = *(*int32)(unsafe.Add(a, uint32(fd+int32(uint32(Z)>>(uint(fe)%32))*20+Z<<(uint(fe)%32)&12)))
	bE = ls
cp:
	if bE == 0 {
		goto b
	}
	ff = bE
	fg = Z
cq:
	bF = C + -20 + ff*20
	bG = e + bF
	lu = *(*int32)(unsafe.Add(a, uint32(bG)))
	if lu != r {
		goto cr
	}
	fh = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	if fh == base.I32_trunc_sat_f64_u(u) {
		D = bF
		goto h
	}
	dz = int64(*(*uint8)(unsafe.Add(a, uint32(bG)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_s(fh)
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = dz
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = jx
	lv = Fn10130(m, b+496, b+480)
	a = m.M
	if lv != 0 {
		D = bF
		goto h
	}
cr:
	aa = (fg + 1) & fc
	lw = *(*int32)(unsafe.Add(a, _consts[1]))
	fi = lw + fa
	if fb < 32769 {
		goto cs
	}
	fj = 2
	lx = *(*int32)(unsafe.Add(a, uint32(fi+int32(uint32(aa)>>(uint(fj)%32))*20+aa<<(uint(fj)%32)&12)))
	bH = lx
ct:
	if bH != 0 {
		ff = bH
		fg = aa
		goto cq
	}
	goto b
W:
	ll = Fn10005(m, ak)
	a = m.M
	aA = ll
	goto V
cg:
	ak = base.F64_convert_i32_s(int32(10) << (uint(az) % 32))
	goto ch
cu:
	e9 = aB + 1
	*(*uint16)(unsafe.Add(a, uint32(e8))) = uint16(e9)
	bC = e9
	goto cn
X:
	e4 = Y + 1
	goto cl
cm:
	e8 = bB + Y>>3*20 + Y<<1&14
	lo = int32(*(*uint16)(unsafe.Add(a, uint32(e8))))
	if lo == 0 {
		goto cu
	}
	goto X
co:
	lt = int32(*(*uint16)(unsafe.Add(a, uint32(fd+Z>>3*20+Z<<1&14))))
	bE = lt
	goto cp
cs:
	ly = int32(*(*uint16)(unsafe.Add(a, uint32(fi+aa>>3*20+aa<<1&14))))
	bH = ly
	goto ct
b9:
	if aw == 1 {
		goto b
	}
	fn = *(*int32)(unsafe.Add(a, _consts[34]))
	fo = aw * 24
	fp = fn + fo
	fq = e + fp
	E = int32(*(*uint16)(unsafe.Add(a, uint32(fq)+6)))
	if 11 < uint32(E) {
		goto cv
	}
	if E == 0 {
		goto b
	}
	lE = *(*int32)(unsafe.Add(a, uint32(fq)+8))
	bI = e + lE + 8
	bJ = 0
cw:
	lF = *(*int32)(unsafe.Add(a, uint32(bI)))
	if lF == r {
		goto cx
	}
	fr = bJ + 1
	if E != fr {
		bI = bI + 12
		bJ = fr
		goto cw
	}
	goto b
Y:
	lQ = *(*int32)(unsafe.Add(a, uint32(e+fL+fo)+8))
	fM = e + lQ + fK*12
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	if fN == base.I32_trunc_sat_f64_u(u) {
		goto f
	}
	dA = int64(*(*uint8)(unsafe.Add(a, uint32(fM+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_s(fN)
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = dA
	jy = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = jz
	lR = Fn10130(m, b+544, b+528)
	a = m.M
	if lR == 0 {
		goto b
	}
	goto f
cx:
	fK = bJ + 1
	fL = fn
	goto Y
cv:
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	bK = F + fp
	fs = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	ft = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	aD = 32
cy:
	aE = aD << 1
	if aD < E<<1 {
		aD = aE
		goto cy
	}
	bL = aD + -1
	if fs != 0 {
		fA = fs
		goto cz
	}
	if uint32(aE) < 8193 {
		goto cA
	}
	lG = Fn10019(m, aE, 0)
	a = m.M
	ab = lG
t:
	fv = 2147483647
	if uint32(ab) < uint32(fv) {
		goto cB
	}
	aG = fv
cC:
	if E < 1 {
		goto cD
	}
	bN = 0
cE:
	lM = *(*int32)(unsafe.Add(a, uint32(F+ft+8+bN*12)))
	fw = lM
cF:
	fx = fw & bL
	fy = 1
	fz = F + aG + fx<<(uint(fy)%32)
	lN = int32(*(*uint16)(unsafe.Add(a, uint32(fz))))
	if lN != 0 {
		fw = fx + fy
		goto cF
	}
	bO = bN + 1
	*(*uint16)(unsafe.Add(a, uint32(fz))) = uint16(bO)
	if bO < E {
		bN = bO
		goto cE
	}
cD:
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = aG
	fA = aG
cz:
	fB = F + fA
	fC = r & bL
	fD = int32(*(*uint16)(unsafe.Add(a, uint32(fB+fC<<1))))
	if fD == 0 {
		goto Z
	}
	fE = fD
	fF = fC
cG:
	fG = fE & 65535
	lO = *(*int32)(unsafe.Add(a, uint32(F+ft+-4+fG*12)))
	if lO == r {
		goto cH
	}
	fH = 1
	fI = (fF + fH) & bL
	fJ = int32(*(*uint16)(unsafe.Add(a, uint32(fB+fI<<(uint(fH)%32)))))
	if fJ == 0 {
		goto Z
	}
	fE = fJ
	fF = fI
	goto cG
aa:
	if bP == 0 {
		goto b
	}
	lP = *(*int32)(unsafe.Add(a, _consts[34]))
	fK = bP
	fL = lP
	goto Y
cA:
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aE)>>3))+uint32(_consts[35]))))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(fu<<1)+uint32(_consts[36]))))
	bM = fu * 12
	G = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[37])))
	lH = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[38])))
	if uint32(lH) <= uint32(G) {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[37]))) = G + aF
	lI = 0
	lJ = *(*int32)(unsafe.Add(a, _consts[39]))
	lK = 254
	*(*uint8)(unsafe.Add(a, uint32(lJ+int32(uint32(G)>>4)))) = uint8(lK)
	if aF == lI {
		ab = G
		goto t
	}
	base.MemoryFill(m, F+G, int32(0), aF)
	ab = G
	goto t
cI:
	lL = Fn10019(m, aF, 0)
	a = m.M
	ab = lL
	goto t
cB:
	aG = ab
	goto cC
Z:
	bP = 0
	goto aa
cH:
	bP = fG
	goto aa
b5:
	fO = -2147483648
	goto b6
b7:
	fP = 0
	goto b8
a4:
	jI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = jN
	Fn9136(m, b+2144, b+192, b+176, b+160, x)
	a = m.M
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	goto a5
a7:
	fR = bR
	goto a8
q:
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(aX)
	cn = base.F64_convert_i32_s(d)
	if -1 < d {
		aY = d
		goto cJ
	}
	if base.F64_gt(cn, float64(0)) != 0 {
		goto cK
	}
	g0 = 0
cL:
	aY = g0
cJ:
	if 2147483646 < uint32(aY) {
		goto ab
	}
	if base.F64_ne(cn, base.F64_convert_i32_u(aY)) != 0 {
		goto ab
	}
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j8
	Fn10112(m, aX, aY, b+208)
	a = m.M
	goto d
m:
	jY = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = jZ
	mI = *(*int32)(unsafe.Add(a, _consts[34]))
	m7 = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	gW = f + base.I32_trunc_sat_f64_u(m7)
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(gW)+6)))
	if ci != 0 {
		goto cM
	}
	gX = gW + 12
cN:
	mJ = *(*int32)(unsafe.Add(a, uint32(gX)))
	if ci != 0 {
		goto cO
	}
	gY = 20
cP:
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(f+mJ+(aW+-1)*gY+16))))
	if mK&2 == 0 {
		goto cQ
	}
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j3
	Fn9300(m, b+2144, b+304, b+288)
	a = m.M
	mL = m.ExcPending
	if mL != 0 {
		goto a
	}
	m8 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aX = base.I32_trunc_sat_f64_u(m8)
	goto q
cR:
	aW = b8 + 1
	goto m
ac:
	if ch == 0 {
		goto c
	}
	aW = ch
	goto m
ad:
	if base.F64_lt(O, float64(0)) != 0 {
		goto cS
	}
	gU = 2147483647
cT:
	if base.F64_ne(O, O) != 0 {
		goto cU
	}
	gV = gU
cV:
	ch = gV
	goto ac
aR:
	if base.I32_wrap_i64(q) != 5 {
		goto cW
	}
	gs = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if gs == 0 {
		goto c
	}
	mp = 0
	mq = *(*int32)(unsafe.Add(a, _consts[34]))
	mr = *(*int32)(unsafe.Add(a, uint32(f+mq+aK*24)+8))
	aQ = mr + f + 17
	b8 = mp
cX:
	ms = *(*int32)(unsafe.Add(a, uint32(aQ+-5)))
	if ms != base.I32_trunc_sat_f64_u(v) {
		goto cY
	}
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if mt&255 == 5 {
		goto cR
	}
cY:
	gt = b8 + 1
	if gs != gt {
		aQ = aQ + 12
		b8 = gt
		goto cX
	}
	goto c
g:
	if I == 0 {
		goto c
	}
	mo = *(*int32)(unsafe.Add(a, uint32(H)+12))
	O = base.F64_add(base.F64_div(base.F64_convert_i32_s(I-mo), float64(20)), float64(1))
	if base.F64_gt(O, float64(-2.147483649e+09)) == 0 {
		goto ad
	}
	if base.F64_lt(O, float64(2.147483648e+09)) == 0 {
		goto ad
	}
	ch = base.I32_trunc_sat_f64_s(O)
	goto ac
aS:
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if f9&8 != 0 {
		goto cZ
	}
	if bY < 1 {
		goto c
	}
	ag = af
c0:
	bZ = f + ag
	ma = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if ma != s {
		goto c1
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bZ+4)))
	if ga == base.I32_trunc_sat_f64_u(v) {
		I = ag
		goto g
	}
	dB = int64(*(*uint8)(unsafe.Add(a, uint32(bZ+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_s(ga)
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = dB
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = jR
	mb = Fn10130(m, b+336, b+320)
	a = m.M
	if mb != 0 {
		I = ag
		goto g
	}
c1:
	gb = ag + 20
	if gb < f3 {
		ag = gb
		goto c0
	}
	goto c
aT:
	f6 = f4
	goto aU
cZ:
	if f9&32 == 0 {
		goto c2
	}
	jS = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = jT
	gc = b + 2144
	mc = 0
	gd = *(*int32)(unsafe.Add(a, _consts[1]))
	m6 = *(*float64)(unsafe.Add(a, uint32(b+384)))
	aM = gd + base.I32_trunc_sat_f64_u(m6)
	md = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	b0 = gd + md
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+19)))
	aN = b1 & 31
	ge = *(*int32)(unsafe.Add(a, uint32(aM)))
	gf = int32(1) << (uint(b1) % 32)
	if gf < 16 {
		aO = mc
		goto ae
	}
	if 15 < uint32(aN) {
		goto c3
	}
	al = base.F64_convert_i32_u(int32(5) << (uint(aN) % 32))
c4:
	if base.F64_gt(al, float64(-2.147483649e+09)) == 0 {
		goto af
	}
	if base.F64_lt(al, float64(2.147483648e+09)) == 0 {
		goto af
	}
	aO = base.I32_trunc_sat_f64_s(al)
ae:
	b2 = int32(int64(b0) + int64(int32(20)<<(uint(b1)%32)))
	if aO == 0 {
		goto c5
	}
	base.MemoryFill(m, b2, int32(0), aO)
c5:
	if ge < 1 {
		goto c6
	}
	aP = 0
c7:
	mf = *(*int32)(unsafe.Add(a, uint32(b0+aP*20)))
	gg = mf
c8:
	ah = gg & int32(int64(int32(2)<<(uint(aN)%32))+int64(int32(-1)))
	if gf < 32769 {
		goto c9
	}
	gh = 2
	gi = b2 + int32(uint32(ah)>>(uint(gh)%32))*20 + ah<<(uint(gh)%32)&12
	mg = *(*int32)(unsafe.Add(a, uint32(gi)))
	if mg != 0 {
		goto ag
	}
	gj = aP + 1
	*(*int32)(unsafe.Add(a, uint32(gi))) = gj
	b3 = gj
da:
	if b3 != ge {
		aP = b3
		goto c7
	}
c6:
	dC = 0
	*(*int64)(unsafe.Add(a, uint32(gc))) = dC
	*(*int64)(unsafe.Add(a, uint32(gc)+8)) = dC
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+4)))
	mj = mi & 223
	*(*uint8)(unsafe.Add(a, uint32(aM)+4)) = uint8(mj)
c2:
	gm = f + af
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(gm)+19)))
	gn = int32(int64(gm) + int64(int32(20)<<(uint(b4)%32)))
	gp = s
db:
	ai = gp & int32(int64(int32(2)<<(uint(b4)%32))+int64(int32(-1)))
	if int32(1)<<(uint(b4)%32) < 32769 {
		goto dc
	}
	gq = 2
	mk = *(*int32)(unsafe.Add(a, uint32(gn+int32(uint32(ai)>>(uint(gq)%32))*20+ai<<(uint(gq)%32)&12)))
	b5 = mk
dd:
	if b5 == 0 {
		goto c
	}
	b6 = af + -20 + b5*20
	b7 = f + b6
	mm = *(*int32)(unsafe.Add(a, uint32(b7)))
	if mm != s {
		goto de
	}
	gr = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	if gr == base.I32_trunc_sat_f64_u(v) {
		I = b6
		goto g
	}
	dD = int64(*(*uint8)(unsafe.Add(a, uint32(b7)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_s(gr)
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = dD
	jU = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = jV
	mn = Fn10130(m, b+368, b+352)
	a = m.M
	if mn != 0 {
		I = b6
		goto g
	}
de:
	gp = ai + 1
	goto db
af:
	me = Fn10005(m, al)
	a = m.M
	aO = me
	goto ae
c3:
	al = base.F64_convert_i32_s(int32(10) << (uint(aN) % 32))
	goto c4
df:
	gl = aP + 1
	*(*uint16)(unsafe.Add(a, uint32(gk))) = uint16(gl)
	b3 = gl
	goto da
ag:
	gg = ah + 1
	goto c8
c9:
	gk = b2 + ah>>3*20 + ah<<1&14
	mh = int32(*(*uint16)(unsafe.Add(a, uint32(gk))))
	if mh == 0 {
		goto df
	}
	goto ag
dc:
	ml = int32(*(*uint16)(unsafe.Add(a, uint32(gn+ai>>3*20+ai<<1&14))))
	b5 = ml
	goto dd
cW:
	if aK == 1 {
		goto c
	}
	gu = *(*int32)(unsafe.Add(a, _consts[34]))
	gv = aK * 24
	gw = gu + gv
	gx = f + gw
	J = int32(*(*uint16)(unsafe.Add(a, uint32(gx)+6)))
	if 11 < uint32(J) {
		goto dg
	}
	if J == 0 {
		goto c
	}
	mu = *(*int32)(unsafe.Add(a, uint32(gx)+8))
	b9 = f + mu + 8
	ca = 0
dh:
	mv = *(*int32)(unsafe.Add(a, uint32(b9)))
	if mv == s {
		goto di
	}
	gy = ca + 1
	if J != gy {
		b9 = b9 + 12
		ca = gy
		goto dh
	}
	goto c
ah:
	mG = *(*int32)(unsafe.Add(a, uint32(f+gR+gv)+8))
	gS = f + mG + aV*12
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	if gT == base.I32_trunc_sat_f64_u(v) {
		aW = aV
		goto m
	}
	dE = int64(*(*uint8)(unsafe.Add(a, uint32(gS+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_s(gT)
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = dE
	jW = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = jX
	mH = Fn10130(m, b+416, b+400)
	a = m.M
	if mH == 0 {
		goto c
	}
	aW = aV
	goto m
di:
	aV = ca + 1
	gR = gu
	goto ah
dg:
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	cb = K + gw
	gz = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	gA = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	aR = 32
dj:
	aS = aR << 1
	if aR < J<<1 {
		aR = aS
		goto dj
	}
	cc = aR + -1
	if gz != 0 {
		gH = gz
		goto dk
	}
	if uint32(aS) < 8193 {
		goto dl
	}
	mw = Fn10019(m, aS, 0)
	a = m.M
	aj = mw
u:
	gC = 2147483647
	if uint32(aj) < uint32(gC) {
		goto dm
	}
	aU = gC
dn:
	if J < 1 {
		goto do
	}
	ce = 0
dp:
	mC = *(*int32)(unsafe.Add(a, uint32(K+gA+8+ce*12)))
	gD = mC
dq:
	gE = gD & cc
	gF = 1
	gG = K + aU + gE<<(uint(gF)%32)
	mD = int32(*(*uint16)(unsafe.Add(a, uint32(gG))))
	if mD != 0 {
		gD = gE + gF
		goto dq
	}
	cf = ce + 1
	*(*uint16)(unsafe.Add(a, uint32(gG))) = uint16(cf)
	if cf < J {
		ce = cf
		goto dp
	}
do:
	*(*int32)(unsafe.Add(a, uint32(cb)+12)) = aU
	gH = aU
dk:
	gI = K + gH
	gJ = s & cc
	gK = int32(*(*uint16)(unsafe.Add(a, uint32(gI+gJ<<1))))
	if gK == 0 {
		goto ai
	}
	gL = gK
	gM = gJ
dr:
	gN = gL & 65535
	mE = *(*int32)(unsafe.Add(a, uint32(K+gA+-4+gN*12)))
	if mE == s {
		goto ds
	}
	gO = 1
	gP = (gM + gO) & cc
	gQ = int32(*(*uint16)(unsafe.Add(a, uint32(gI+gP<<(uint(gO)%32)))))
	if gQ == 0 {
		goto ai
	}
	gL = gQ
	gM = gP
	goto dr
aj:
	if cg == 0 {
		goto c
	}
	mF = *(*int32)(unsafe.Add(a, _consts[34]))
	aV = cg
	gR = mF
	goto ah
dl:
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aS)>>3))+uint32(_consts[35]))))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(gB<<1)+uint32(_consts[36]))))
	cd = gB * 12
	L = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[37])))
	mx = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[38])))
	if uint32(mx) <= uint32(L) {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[37]))) = L + aT
	my = 0
	mz = *(*int32)(unsafe.Add(a, _consts[39]))
	mA = 254
	*(*uint8)(unsafe.Add(a, uint32(mz+int32(uint32(L)>>4)))) = uint8(mA)
	if aT == my {
		aj = L
		goto u
	}
	base.MemoryFill(m, K+L, int32(0), aT)
	aj = L
	goto u
dt:
	mB = Fn10019(m, aT, 0)
	a = m.M
	aj = mB
	goto u
dm:
	aU = aj
	goto dn
ai:
	cg = 0
	goto aj
ds:
	cg = gN
	goto aj
cS:
	gU = -2147483648
	goto cT
cU:
	gV = 0
	goto cV
cQ:
	Fn10017(m, 42, 4472)
	a = m.M
	mM = m.ExcPending
	if mM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	gX = f + mI + ci*24 + 8
	goto cN
cO:
	gY = 12
	goto cP
cK:
	g0 = -1
	goto cL
ab:
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = cn
	dF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = dF
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ka
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dF
	kb = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = kd
	Fn9292(m, b+2144, b+256, b+240, b+224)
	a = m.M
	mS = m.ExcPending
	if mS != 0 {
		goto a
	}
	goto d
	goto d
}

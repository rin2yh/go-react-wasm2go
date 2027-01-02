package p116

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p115"
	"unsafe"
)

func Fn646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var cu, a, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, ac, cG, cH int32
	var cI, cJ, cK, cL, cM, f, ad, ae, af, cN, cO, ag, cP, cQ, cR, cS int32
	var cT, cU, cV, ah, F, ai, d, aj, cW, cX, ak, cY, G, cZ, c0, c1 int32
	var al, am, c2, c3, c4, t, o, c5, c6, c7, c8, c9, da, H, an, I int32
	var db, dc, ao, J, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do int32
	var dp, ap, K, L, aq, N, v, u, dq, dr, ds, dt, du, dv, dw, dx int32
	var dy, dz, dA, ar, dB, dC, dD, dE, dF, dG, dH, g, as, at, au, dI int32
	var dJ, av, dK, dL, dM, dN, dO, dP, aw, ax, dQ, dR, w, dS, dT, dU int32
	var dV, dW, ay, h, az, O, dX, dY, dZ, aA, d0, d1, d2, d3, d4, d5 int32
	var aB, i, aC, P, d6, d7, d8, aD, d9, ea, eb, ec, ed, ee, aE, Q int32
	var ef, eg, eh, ei, ej, ek, aF, aG, R, x, el, em, en, eo, p, aH int32
	var ep, y, eq, er, es, aI, aJ, S, z, et, eu, ev, ew, q, aK, ex int32
	var A, ey, ez, aL, aM, T, B, eA, eB, eC, eD, r, aN, eE, C, eF int32
	var eG int32
	var c, aO, eH, eI, eJ, eK, eL, eM, eN, aP, eO, eP, eQ, eR, eS, eT int64
	var aQ, aR, eU, eV, eW, eX, aS, eY, eZ, e0, e1, e2, e3, e4, e5, e6 int64
	var e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm int64
	var fn, fo, fp, fq, fr, aT, aU, aV, fs, aW, aX, aY, aZ, ft, fu, fv int64
	var fw, fx, fy, fz, fA, fB, fC, fD, fE, a0, fF, a1, a2, fG, fH, a3 int64
	var a4, j, fI, fJ, k, a5, a6, fK, fL, fM, fN, fO, a7, a8, fP, a9 int64
	var fQ, U, V, fR, fS, fT, ba, fU, fV, W, fW, fX, X, fY, bb, fZ int64
	var f0, bc, f1, f2, bd, be, f3, f4, f5, f6, f7, f8, f9, ga, D, gb int64
	var gc, gd, ge, bf, gf, gg, bg, gh, gi, gj, gk, gl, gm, gn, gp, gq int64
	var gr, bh, gs, gt, gu, gv, bi, bj, gw, gx, gy, gz, bk, bl, gA, gB int64
	var gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, bm, bn, bo, bp int64
	var bq, br, gO, gP, gQ, gR, gS, gT, bs, gU, gV, Y, E, bt, gW, gX int64
	var gY, gZ, g0, g1, g2, g3, g4, g5, bu, bv, bw, bx, by, bz, g6, g7 int64
	var g8, g9, ha, hb, bA, hc, hd, bB, bC, he, hf, bD, hg, hh, hi, hj int64
	var hk, hl, hm, hn, bE, bF, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx int64
	var hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, bG, bH, bI, hI, bJ, bK int64
	var Z, aa, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW int64
	var bL, bM, hX, hY, hZ, bN, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9 int64
	var ia, ib, ic, l, id, ie, ig, ih, ii, ij, ik, il, im, in, bO, bP int64
	var bQ, io, ip, iq, ir, is, it, iu, iv, iw, bR, bS, bT, ix, iy, iz int64
	var iA, iB, bU, bV, iC, bW, iD, iE, iF, iG, iH, iI, iJ, n, iK, iL int64
	var iM, iN, iO, iP, bX, bY, iQ, bZ, iR, iS, iT, iU, iV, iW, iX, iY int64
	var iZ, b0, b1, b2, b3, i0, i1, b4, b5, ab, i2, b6, i3, i4, i5, i6 int64
	var i7, i8, i9, ja, jb, jc, b7, jd, je, b8, b9, jf, jg, jh, ji, jj int64
	var jk, ca, jl, jm, jn, jo, jp, jq, jr, cb, cc, js, jt, ju, jv, jw int64
	var jx, cd, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI, ce, jJ, jK int64
	var jL, jM, jN, jO, jP, cf int64
	var jQ, jR, jS, jT, jU, jV, cg, jW, jX, ch, ci, jY, jZ, j0, j1, cj float64
	var ck, j2, j3, cl, cm, cn, j4, j5, j6, j7, j8, co, j9, cp, e, ka float64
	var kb, kc, s, kd, ke, cq, cr, cs, ct float64
	_, _ = c6, dS
	cu = m.G0
	a = cu - 5184
	m.G0 = a
	if 33030144 <= uint32(a+3136) {
		goto t
	}
	cv = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(cv-(a+3136)) < 131073 {
		goto t
	}
	Fn8678(m, a+3136)
	b = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
t:
	c = 0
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
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = c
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
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = c
	aO = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if aO == c {
		goto u
	}
	if aO != 7 {
		goto M
	}
	jQ = *(*float64)(unsafe.Add(b, uint32(l2)))
	if base.I32_trunc_sat_f64_u(jQ) == 0 {
		goto u
	}
M:
	eH = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = eI
	Fn10157(m, a+3120, a+2288, 677688, 5148456)
	b = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	eJ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = eK
	eL = int64(*(*uint32)(unsafe.Add(b, uint32(a)+3128)))
	jR = *(*float64)(unsafe.Add(b, uint32(a)+3120))
	Fn10157(m, a+3088, a+2272, 677672, 5148528)
	b = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = eN
	aP = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if aP == 0 {
		goto v
	}
	if aP != 7 {
		goto N
	}
	jS = *(*float64)(unsafe.Add(b, uint32(l3)))
	if base.I32_trunc_sat_f64_u(jS) == 0 {
		goto v
	}
N:
	eO = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = eP
	Fn10157(m, a+3056, a+2256, 677776, 5148600)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = eT
	Fn10157(m, a+3024, a+2240, 677760, 5148672)
	b = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	aQ = -4616189618054758400
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = aQ
	aR = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = aR
	eU = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = eU
	eV = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = eX
	Fn9940(m, a+3008, a+2224, a+2208)
	b = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	if aS == 0 {
		goto d
	}
	if aS != 7 {
		goto O
	}
	jT = *(*float64)(unsafe.Add(b, uint32(a)+3008))
	if base.I32_trunc_sat_f64_u(jT) == 0 {
		goto d
	}
O:
	eY = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = eZ
	Fn10157(m, a+2992, a+2192, 111736, 5148744)
	b = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	if e0 != 1 {
		goto w
	}
	e1 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if e1 != 1 {
		goto w
	}
	jU = *(*float64)(unsafe.Add(b, uint32(a)+2992))
	jV = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.F64_le(jU, jV) != 0 {
		goto x
	}
d:
	bA = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = bA
	hc = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = hc
	hd = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = hd
	bB = -4616189618054758400
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = bA
	Fn9940(m, a+2736, a+1072, a+1056)
	b = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	if bC == 0 {
		goto e
	}
	if bC != 7 {
		goto P
	}
	j5 = *(*float64)(unsafe.Add(b, uint32(a)+2736))
	if base.I32_trunc_sat_f64_u(j5) == 0 {
		goto e
	}
P:
	he = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = he
	hf = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = hf
	Fn10157(m, a+2624, a+1040, 111736, 5149464)
	b = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = bD
	hg = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = hg
	if bD != 1 {
		goto y
	}
	hh = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if hh != 1 {
		goto y
	}
	j6 = *(*float64)(unsafe.Add(b, uint32(a)+2992))
	j7 = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.F64_le(j6, j7) != 0 {
		goto z
	}
e:
	cf = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = cf
	*(*int64)(unsafe.Add(b, uint32(l0))) = cf
	m.G0 = a + 5184
	return
a:
	return
u:
	Fn10017(m, 42, 96968)
	b = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn10017(m, 42, 96968)
	b = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if eL != 72 {
		goto Q
	}
	cF = 0
	ac = *(*int32)(unsafe.Add(b, _consts[1]))
	cG = *(*int32)(unsafe.Add(b, uint32(ac+base.I32_trunc_sat_f64_u(jR))+12))
	if cG == cF {
		goto R
	}
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = e7
	Fn10157(m, a+2960, a+2096, 212544, 5148816)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = fb
	Fn9881(m, a+2976, a+2080, a+2064)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
S:
	fg = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = fh
	f = ac
T:
	ad = 0
	ae = Fn10106(m, ad, 2)
	b = m.M
	af = f + ae
	*(*int32)(unsafe.Add(b, uint32(af))) = ad
	fq = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = fr
	Fn10157(m, a+2624, a+2032, 455248, 5148888)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	cg = base.F64_convert_i32_u(ae)
	*(*float64)(unsafe.Add(b, uint32(a)+2608)) = cg
	aT = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = aU
	aV = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = aT
	fs = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = fs
	Fn9212(m, a+2624, a+2016, a+2000)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+2976)) = cg
	ag = 0
	cP = *(*int32)(unsafe.Add(b, _consts[2]))
	cQ = Fn10113(m, cP+7687, ag)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+2960)) = base.F64_convert_i32_u(cQ)
	cR = *(*int32)(unsafe.Add(b, uint32(af)+12))
	if cR == ag {
		goto U
	}
	aW = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = aW
	Fn10157(m, a+2912, a+1984, 435952, 5149248)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = aY
	ft = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = fw
	Fn9870(m, a+2624, a+1968, a+1952, a+1936)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	fx = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = fx
	fy = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = fy
V:
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = a0
	fF = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = fF
	a1 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = a1
	a2 = a0 & 4294967295
	if a2 == 72 {
		goto W
	}
	fG = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = fH
	Fn9115(m, a+2624, a+1888)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = a3
	Fn10116(m, a+1872)
	b = m.M
W:
	jW = *(*float64)(unsafe.Add(b, uint32(a)+2992))
	ah = base.I32_trunc_sat_f64_u(jW)
	F = f + ah
	ai = int32(*(*uint8)(unsafe.Add(b, _consts[3])))
	d = 0
h:
	if a2 != 72 {
		goto X
	}
	aj = *(*int32)(unsafe.Add(b, uint32(F)))
	if aj <= d {
		goto i
	}
	if uint32(aj) <= uint32(d) {
		goto j
	}
	cW = *(*int32)(unsafe.Add(b, uint32(F)+8))
	if uint32(cW) <= uint32(d) {
		goto j
	}
	cX = *(*int32)(unsafe.Add(b, uint32(F)+4))
	j = *(*int64)(unsafe.Add(b, uint32(f+cX+d<<3)))
	if j == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(j) {
		goto Y
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = j
k:
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = a8
	fP = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = fP
	if base.I32_wrap_i64(a8) != 0 {
		goto Z
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2592)) = base.F64_convert_i32_u(ah)
	a9 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = a9
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = fQ
	Fn9424(m, a+2928, a+1808, d)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
Z:
	t = a + 2928
	o = d + 1
l:
	U = *(*int64)(unsafe.Add(b, uint32(t)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = U
	V = *(*int64)(unsafe.Add(b, uint32(t)))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = U
	fR = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = fR
	fS = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = fS
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = U
	Fn9879(m, a+2880, a+1792, a+1776)
	b = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	fT = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = fT
	ba = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = ba
	if ba != 1 {
		goto aa
	}
	jZ = *(*float64)(unsafe.Add(b, uint32(a)+2928))
	if base.F64_eq(jZ, float64(-1)) != 0 {
		d = o
		goto h
	}
aa:
	fU = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = fV
	W = int64(*(*uint32)(unsafe.Add(b, uint32(a)+3080)))
	c6 = base.B2i32(W != 72)
	if W != 72 {
		goto ab
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = 1
	j0 = *(*float64)(unsafe.Add(b, uint32(a)+3072))
	c7 = *(*int32)(unsafe.Add(b, uint32(f+base.I32_trunc_sat_f64_u(j0))))
	*(*float64)(unsafe.Add(b, uint32(a)+2896)) = base.F64_convert_i32_u(c7)
	H = a + 2896
A:
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = 1
	j1 = *(*float64)(unsafe.Add(b, uint32(H)))
	*(*float64)(unsafe.Add(b, uint32(a)+2864)) = base.F64_add(j1, float64(-1))
ac:
	cj = *(*float64)(unsafe.Add(b, uint32(a)+2880))
	bd = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	ck = *(*float64)(unsafe.Add(b, uint32(a)+2864))
	be = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	if be != 1 {
		goto ad
	}
	if bd != 1 {
		goto c
	}
	if base.F64_ne(cj, ck) != 0 {
		goto c
	}
f:
	if W != 72 {
		goto ae
	}
	j4 = *(*float64)(unsafe.Add(b, uint32(a)+3072))
	dn = *(*int32)(unsafe.Add(b, uint32(f+base.I32_trunc_sat_f64_u(j4))+12))
	if dn == 0 {
		goto af
	}
	bm = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = bm
	Fn10157(m, a+2848, a+1248, 262536, 5149392)
	b = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = bp
	bq = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = bq
	br = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = bo
	gO = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = gO
	gP = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = gP
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = gQ
	gR = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = gR
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = bq
	Fn9876(m, a+2624, a+1232, a+1216, a+1200, a+1184)
	b = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	gS = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = gS
	gT = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = gT
ag:
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = g4
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = g5
	d = o
	goto h
w:
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = e5
	cD = Fn10149(m, a+2176, a+2160)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	if 0 < cD {
		goto d
	}
	goto x
Q:
	fi = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = fj
	Fn10157(m, a+2944, a+2144, 212544, 6279432)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	fk = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = fn
	Fn9881(m, a+2624, a+2128, a+2112)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	fo = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = fo
	fp = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = fp
	cM = *(*int32)(unsafe.Add(b, _consts[1]))
	f = cM
	goto T
R:
	fc = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = fd
	Fn8734(m, a+2624, a+2048)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	fe = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = ff
	goto S
U:
	fz = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = fA
	fB = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = fB
	fC = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = fC
	Fn8739(m, a+2624, a+1920, a+1904)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	fD = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = fE
	goto V
j:
	a7 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = a7
	goto k
i:
	fM = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	if fM != 0 {
		goto ah
	}
	jY = *(*float64)(unsafe.Add(b, uint32(a)+2976))
	if base.I32_trunc_sat_f64_u(jY) == 0 {
		goto d
	}
ah:
	Fn10117(m)
	b = m.M
	fN = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = fO
	Fn9116(m, a+2624, a+1824)
	b = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto d
X:
	fI = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = fJ
	Fn9207(m, a+2896, a+1856)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	jX = *(*float64)(unsafe.Add(b, uint32(a)+2976))
	G = f + base.I32_trunc_sat_f64_u(jX)
	cZ = *(*int32)(unsafe.Add(b, uint32(G)))
	if uint32(cZ) < 3 {
		goto m
	}
	c0 = *(*int32)(unsafe.Add(b, uint32(G)+8))
	if uint32(c0) <= 2 {
		goto m
	}
	c1 = *(*int32)(unsafe.Add(b, uint32(G)+4))
	k = *(*int64)(unsafe.Add(b, uint32(f+c1)+16))
	if k == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(k) {
		goto ai
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = k
n:
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	if 1 < uint64(a6+-1) {
		goto aj
	}
	ch = *(*float64)(unsafe.Add(b, uint32(a)+2576))
	ci = float64(0)
	if base.F64_gt(ch, ci)|base.F64_lt(ch, ci) != 1 {
		t = a + 2896
		o = d
		goto l
	}
	goto i
Y:
	if j&4398046511104 != 0 {
		ak = a + 2624
		*(*int64)(unsafe.Add(b, uint32(ak)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ak))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2624)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto k
m:
	a5 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = a5
	goto n
ai:
	if k&4398046511104 != 0 {
		al = a + 2576
		*(*int64)(unsafe.Add(b, uint32(al)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(al))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2576)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto n
aj:
	am = a + 2896
	if a6 == 0 {
		t = am
		o = d
		goto l
	}
	fK = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = fL
	c2 = Fn10003(m, a+1840)
	b = m.M
	if c2 == 0 {
		t = am
		o = d
		goto l
	}
	goto i
ab:
	fW = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = fX
	Fn9872(m, a+2624, a+1760)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = X
	fY = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = fY
	if base.I32_wrap_i64(X) != 4 {
		goto ak
	}
	bb = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = bb
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = fZ
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = f0
	bc = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = bb
	Fn9070(m, a+2864, 1, a+1728, a+1712)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto ac
ak:
	if X == 1 {
		H = a + 2896
		goto A
	}
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = f1
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = f2
	Fn9067(m, a+2624, a+1744)
	b = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	H = a + 2624
	goto A
c:
	D = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = D
	gb = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = gb
	if D == 0 {
		goto B
	}
	if D != 7 {
		goto al
	}
	j2 = *(*float64)(unsafe.Add(b, uint32(a)+2848))
	if base.I32_trunc_sat_f64_u(j2) == 0 {
		goto B
	}
al:
	ao = 0
	J = Fn10106(m, ao, 2)
	b = m.M
	gc = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = gd
	Fn10109(m, J, ao, a+1632)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(f+J))) = 1
	ge = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	if ge != 1 {
		goto am
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = 1
	j3 = *(*float64)(unsafe.Add(b, uint32(a)+2880))
	*(*float64)(unsafe.Add(b, uint32(a)+2832)) = base.F64_add(j3, float64(1))
an:
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = 72
	gh = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = gh
	gi = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = gj
	gk = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = gk
	cl = base.F64_convert_i32_u(J)
	*(*float64)(unsafe.Add(b, uint32(a)+2528)) = cl
	Fn9877(m, a+2512, a+1584, a+1568)
	b = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	gl = *(*int64)(unsafe.Add(b, uint32(a)+2528))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(a)+2536))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = gm
	gn = *(*int64)(unsafe.Add(b, uint32(a)+2512))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+2520))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = gp
	Fn9212(m, a+2624, a+1552, a+1536)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+2816)) = cl
	if base.I32_wrap_i64(D) != 11 {
		goto ao
	}
	gq = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = gq
	gr = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = gr
	Fn8778(m, a+2496, a+1456)
	b = m.M
	bh = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	if 1 < uint64(bh+-1) {
		goto ap
	}
	cm = *(*float64)(unsafe.Add(b, uint32(a)+2496))
	cn = float64(0)
	if base.F64_gt(cm, cn)|base.F64_lt(cm, cn) == 1 {
		goto C
	}
D:
	gG = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = gG
	gH = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = gH
	gI = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = gI
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = gJ
	Fn8951(m, a+2624, a+1360, a+1344)
	b = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	gK = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = gK
	gL = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = gL
aq:
	gM = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = gM
	gN = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = gN
	goto f
ad:
	an = base.I32_wrap_i64(bd)
	I = base.I32_wrap_i64(be)
	if I&-129 != 67 {
		goto ar
	}
	if an&-129 == 67 {
		goto as
	}
ar:
	if I != an {
		goto c
	}
	if I != 4 {
		goto at
	}
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = f3
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = f5
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = f6
	db = Fn10146(m, a+1696, a+1680)
	b = m.M
	if db != 0 {
		goto c
	}
	goto f
as:
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = f7
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = f9
	ga = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = ga
	dc = Fn10130(m, a+1664, a+1648)
	b = m.M
	if dc != 0 {
		goto f
	}
	goto c
at:
	if base.I32_trunc_sat_f64_u(cj) != base.I32_trunc_sat_f64_u(ck) {
		goto c
	}
	goto f
B:
	Fn10017(m, 42, 97192)
	b = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	bf = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = bf
	gf = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = gg
	bg = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = bf
	Fn9558(m, a+2832, a+1616, a+1600)
	b = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto an
ao:
	bk = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = bk
	Fn10157(m, a+2672, a+1520, 663496, 6279504)
	b = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	gA = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = gA
	gB = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = gB
	gC = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = gC
	gD = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = gD
	gE = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = gE
	gF = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = gF
	Fn9870(m, a+2800, a+1504, a+1488, a+1472)
	b = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto f
C:
	gu = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = gu
	gv = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = gv
	Fn10157(m, a+2768, a+1424, 663496, 5149320)
	b = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = bi
	gw = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = gx
	gy = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = gy
	gz = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = gz
	Fn9870(m, a+2784, a+1408, a+1392, a+1376)
	b = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto aq
ap:
	if bh == 0 {
		goto D
	}
	gs = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = gs
	gt = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = gt
	dg = Fn10003(m, a+1440)
	b = m.M
	if dg == 0 {
		goto D
	}
	goto C
ae:
	bu = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = bu
	Fn10157(m, a+2624, a+1328, 262536, 6279576)
	b = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = bx
	by = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = by
	bz = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = bw
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = g6
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = g7
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = g8
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = g9
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = by
	Fn9876(m, a+2624, a+1312, a+1296, a+1280, a+1264)
	b = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	ha = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = ha
	hb = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = hb
	d = o
	goto h
af:
	ap = 72
	K = Fn10049(m, ai, ap)
	b = m.M
	L = f + K
	bs = 2
	*(*int64)(unsafe.Add(b, uint32(L)+8)) = bs
	aq = 16
	*(*int32)(unsafe.Add(b, uint32(L)+4)) = K + aq
	N = 0
	*(*int32)(unsafe.Add(b, uint32(L))) = N
	v = Fn10049(m, ai, ap)
	b = m.M
	u = f + v
	*(*int64)(unsafe.Add(b, uint32(u)+8)) = bs
	*(*int32)(unsafe.Add(b, uint32(u)+4)) = v + aq
	*(*int32)(unsafe.Add(b, uint32(u))) = N
	gU = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = gU
	gV = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = gV
	Fn10109(m, v, N, a+1168)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(u))) = 2
	Y = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(u)+24)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = Y
	*(*float64)(unsafe.Add(b, uint32(a)+2448)) = base.F64_convert_i32_u(K)
	E = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = E
	bt = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = E
	*(*float64)(unsafe.Add(b, uint32(a)+2432)) = base.F64_convert_i32_u(v)
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = E
	gW = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = gW
	gX = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = gX
	gY = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = gY
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = gZ
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = Y
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+2448))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = g0
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = E
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = g1
	Fn8740(m, a+2624, a+1152, a+1136, a+1120, a+1104, a+1088)
	b = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = g2
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = g3
	goto ag
z:
	dz = *(*int32)(unsafe.Add(b, uint32(a)+3112))
	if dz != 72 {
		goto au
	}
	dA = 0
	ar = *(*int32)(unsafe.Add(b, _consts[1]))
	j8 = *(*float64)(unsafe.Add(b, uint32(a)+3104))
	dB = *(*int32)(unsafe.Add(b, uint32(ar+base.I32_trunc_sat_f64_u(j8))+12))
	if dB == dA {
		goto av
	}
	hm = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = hm
	hn = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = hn
	Fn10157(m, a+2624, a+944, 212544, 5149536)
	b = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = bE
	ho = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = ho
	hp = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = hp
	Fn9881(m, a+2624, a+928, a+912)
	b = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	hq = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = hq
	hr = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = hr
aw:
	hw = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = hw
	hx = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = hx
	g = ar
ax:
	as = 0
	at = Fn10106(m, as, 2)
	b = m.M
	au = g + at
	*(*int32)(unsafe.Add(b, uint32(au))) = as
	hG = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = hG
	hH = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = hH
	Fn10157(m, a+2624, a+880, 455248, 5149608)
	b = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	co = base.F64_convert_i32_u(at)
	*(*float64)(unsafe.Add(b, uint32(a)+2384)) = co
	bG = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = bH
	bI = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = bG
	hI = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = hI
	Fn9212(m, a+2624, a+864, a+848)
	b = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+2976)) = co
	av = 0
	dK = *(*int32)(unsafe.Add(b, _consts[2]))
	dL = Fn10113(m, dK+7688, av)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+2960)) = base.F64_convert_i32_u(dL)
	dM = *(*int32)(unsafe.Add(b, uint32(au)+12))
	if dM == av {
		goto ay
	}
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = bJ
	Fn10157(m, a+2624, a+832, 435952, 5149968)
	b = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = Z
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = hJ
	hK = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = hK
	hL = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = hL
	hM = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = hM
	Fn9870(m, a+2624, a+816, a+800, a+784)
	b = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	hN = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = hN
	hO = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = hO
az:
	hV = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = hV
	hW = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = hW
	bL = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	if bL == 0 {
		goto E
	}
	if bL != 7 {
		goto aA
	}
	j9 = *(*float64)(unsafe.Add(b, uint32(a)+3072))
	if base.I32_trunc_sat_f64_u(j9) == 0 {
		goto E
	}
aA:
	aw = 0
	ax = Fn10106(m, aw, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(g+ax))) = aw
	cp = base.F64_convert_i32_u(ax)
	*(*float64)(unsafe.Add(b, uint32(a)+2368)) = cp
	bM = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bM
	hX = *(*int64)(unsafe.Add(b, uint32(a)+2368))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = hX
	hY = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = hY
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = hZ
	Fn9212(m, a+2624, a+736, a+720)
	b = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2352)) = cp
	bN = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = bN
	h0 = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = h0
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = h1
	h2 = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = h2
	Fn9899(m, a+2624, a+704, a+688)
	b = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(a)+2728))
	dS = base.B2i32(w != 72)
	e = float64(1)
aB:
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2992)) = e
	if w != 72 {
		goto aC
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = 1
	ka = *(*float64)(unsafe.Add(b, uint32(a)+2720))
	dT = *(*int32)(unsafe.Add(b, uint32(g+base.I32_trunc_sat_f64_u(ka))))
	*(*float64)(unsafe.Add(b, uint32(a)+2976)) = base.F64_convert_i32_u(dT)
aD:
	h7 = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	if h7 != 1 {
		goto F
	}
	h8 = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	if h8 != 1 {
		goto F
	}
	kb = *(*float64)(unsafe.Add(b, uint32(a)+2992))
	kc = *(*float64)(unsafe.Add(b, uint32(a)+2976))
	if base.F64_lt(kb, kc) == 0 {
		goto e
	}
aE:
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = 1
	s = base.F64_add(e, float64(-1))
	*(*float64)(unsafe.Add(b, uint32(a)+2960)) = s
	if w != 72 {
		goto aF
	}
	if base.F64_gt(s, float64(-1)) == 0 {
		goto G
	}
	if base.F64_lt(s, float64(4.294967296e+09)) == 0 {
		goto G
	}
	h = base.I32_trunc_sat_f64_u(s)
aG:
	if 2147483646 < uint32(h) {
		goto H
	}
	if base.F64_ne(s, base.F64_convert_i32_u(h)) != 0 {
		goto H
	}
	kd = *(*float64)(unsafe.Add(b, uint32(a)+2720))
	az = base.I32_trunc_sat_f64_u(kd)
	O = g + az
	dX = *(*int32)(unsafe.Add(b, uint32(O)))
	if uint32(dX) <= uint32(h) {
		goto o
	}
	dY = *(*int32)(unsafe.Add(b, uint32(O)+8))
	if uint32(dY) <= uint32(h) {
		goto o
	}
	dZ = *(*int32)(unsafe.Add(b, uint32(O)+4))
	l = *(*int64)(unsafe.Add(b, uint32(g+dZ+h<<3)))
	if l == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(l) {
		goto aH
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = l
p:
	bV = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = bV
	iC = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = iC
	if base.I32_wrap_i64(bV) != 0 {
		goto aI
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2336)) = base.F64_convert_i32_u(az)
	bW = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bW
	iD = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = iD
	Fn9424(m, a+2624, a+464, h)
	b = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	iE = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = iE
	iF = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = iF
aI:
	iG = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = iG
	iH = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = iH
aJ:
	iI = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = iI
	iJ = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = iJ
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2960)) = e
	if base.F64_gt(e, float64(-1)) == 0 {
		goto I
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto I
	}
	i = base.I32_trunc_sat_f64_u(e)
aK:
	if 2147483646 < uint32(i) {
		goto J
	}
	if base.F64_ne(e, base.F64_convert_i32_u(i)) != 0 {
		goto J
	}
	ke = *(*float64)(unsafe.Add(b, uint32(a)+2720))
	aC = base.I32_trunc_sat_f64_u(ke)
	P = g + aC
	d6 = *(*int32)(unsafe.Add(b, uint32(P)))
	if uint32(d6) <= uint32(i) {
		goto q
	}
	d7 = *(*int32)(unsafe.Add(b, uint32(P)+8))
	if uint32(d7) <= uint32(i) {
		goto q
	}
	d8 = *(*int32)(unsafe.Add(b, uint32(P)+4))
	n = *(*int64)(unsafe.Add(b, uint32(g+d8+i<<3)))
	if n == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(n) {
		goto aL
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = n
r:
	bY = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = bY
	iQ = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = iQ
	if base.I32_wrap_i64(bY) != 0 {
		goto aM
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2320)) = base.F64_convert_i32_u(aC)
	bZ = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bZ
	iR = *(*int64)(unsafe.Add(b, uint32(a)+2320))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = iR
	Fn9424(m, a+2624, a+416, i)
	b = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	iS = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = iS
	iT = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = iT
aM:
	iU = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = iU
	iV = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = iV
s:
	iW = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = iW
	iX = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = iX
	iY = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = iY
	iZ = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = iZ
	Fn10157(m, a+2624, a+400, 244576, 5150040)
	b = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = b1
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = b1
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = b0
	Fn10157(m, a+2624, a+384, 128040, 5150112)
	b = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = b2
	i0 = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = i0
	i1 = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = i1
	Fn10157(m, a+2624, a+368, 244576, 5150184)
	b = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = b4
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = b4
	Fn10157(m, a+2624, a+352, 128040, 5150256)
	b = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = ab
	i2 = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = i2
	cq = *(*float64)(unsafe.Add(b, uint32(a)+2944))
	cr = *(*float64)(unsafe.Add(b, uint32(a)+2896))
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	if b6 != 1 {
		goto aN
	}
	if ab != 1 {
		goto b
	}
	if base.F64_eq(cq, cr) != 0 {
		goto g
	}
b:
	e = base.F64_add(e, float64(1))
	goto aB
y:
	hi = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = hi
	hj = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = hj
	hk = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = hk
	hl = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = hl
	dx = Fn10149(m, a+1024, a+1008)
	b = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	if 0 < dx {
		goto e
	}
	goto z
au:
	hy = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = hy
	hz = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = hz
	Fn10157(m, a+2752, a+992, 212544, 6279648)
	b = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	hA = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = hA
	hB = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = hB
	hC = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = hC
	hD = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = hD
	Fn9881(m, a+2624, a+976, a+960)
	b = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	hE = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = hE
	hF = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = hF
	dH = *(*int32)(unsafe.Add(b, _consts[1]))
	g = dH
	goto ax
av:
	hs = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = hs
	ht = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = ht
	Fn8734(m, a+2624, a+896)
	b = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	hu = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = hu
	hv = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = hv
	goto aw
ay:
	hP = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = hP
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = hQ
	hR = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = hR
	hS = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = hS
	Fn8739(m, a+2624, a+768, a+752)
	b = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	hT = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = hT
	hU = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = hU
	goto az
E:
	Fn10017(m, 42, 97192)
	b = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	h3 = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = h3
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = h4
	Fn9872(m, a+2624, a+672)
	b = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	h5 = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = h5
	h6 = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = h6
	goto aD
F:
	h9 = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = h9
	ia = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = ia
	ib = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = ib
	ic = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = ic
	dV = Fn10149(m, a+656, a+640)
	b = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	if dV != -1 {
		goto e
	}
	goto aE
o:
	bU = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = bU
	goto p
aF:
	if w&-129 == 67 {
		goto aO
	}
	ik = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = ik
	il = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = il
	im = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = im
	in = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = in
	Fn9878(m, a+2624, a+624, a+608)
	b = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2960)) = e
	bO = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = bP
	bQ = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bQ
	io = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = io
	ip = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = ip
	iq = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = iq
	Fn9878(m, a+2624, a+592, a+576)
	b = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	ir = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = ir
	is = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = is
	goto s
G:
	if base.F64_gt(s, float64(0)) != 0 {
		goto aP
	}
	ay = 0
aQ:
	h = ay
	goto aG
aP:
	ay = -1
	goto aQ
H:
	id = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = id
	ie = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ie
	ig = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = ig
	ih = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = ih
	Fn9878(m, a+2624, a+496, a+480)
	b = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	ii = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = ii
	ij = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = ij
	goto aJ
aH:
	if l&4398046511104 != 0 {
		aA = a + 2624
		*(*int64)(unsafe.Add(b, uint32(aA)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aA))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2624)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto p
aO:
	it = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = it
	iu = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = iu
	iv = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = iv
	iw = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = iw
	Fn9060(m, a+2624, a+560, a+544)
	b = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2960)) = e
	bR = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = bS
	bT = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bT
	ix = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = ix
	iy = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = iy
	iz = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = iz
	Fn9060(m, a+2624, a+528, a+512)
	b = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	iA = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = iA
	iB = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = iB
	goto s
I:
	if base.F64_gt(e, float64(0)) != 0 {
		goto aR
	}
	aB = 0
aS:
	i = aB
	goto aK
aR:
	aB = -1
	goto aS
q:
	bX = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = bX
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = bX
	goto r
J:
	iK = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = iK
	iL = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = iL
	iM = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = iM
	iN = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = iN
	Fn9878(m, a+2624, a+448, a+432)
	b = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	iO = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = iO
	iP = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = iP
	goto s
aL:
	if n&4398046511104 != 0 {
		aD = a + 2624
		*(*int64)(unsafe.Add(b, uint32(aD)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aD))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2624)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto r
g:
	eh = *(*int32)(unsafe.Add(b, uint32(a)+3048))
	if eh != 11 {
		goto aT
	}
	jb = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = jb
	jc = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = jc
	Fn8778(m, a+2304, a+176)
	b = m.M
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	if 1 < uint64(b7+-1) {
		goto aU
	}
	cs = *(*float64)(unsafe.Add(b, uint32(a)+2304))
	ct = float64(0)
	if base.F64_gt(cs, ct)|base.F64_lt(cs, ct) == 1 {
		goto K
	}
L:
	ez = 2
	aL = int32(*(*uint8)(unsafe.Add(b, _consts[3])))
	aM = int32(*(*uint16)(unsafe.Add(b, uint32(aL<<1)+uint32(_consts[4]))))
	T = aL * 12
	B = *(*int32)(unsafe.Add(b, uint32(T)+uint32(_consts[5])))
	eA = *(*int32)(unsafe.Add(b, uint32(T)+uint32(_consts[6])))
	if uint32(eA) <= uint32(B) {
		goto aV
	}
	*(*int32)(unsafe.Add(b, uint32(T)+uint32(_consts[5]))) = B + aM
	eB = *(*int32)(unsafe.Add(b, _consts[7]))
	eC = 72
	*(*uint8)(unsafe.Add(b, uint32(eB+int32(uint32(B)>>4)))) = uint8(eC)
	r = B
aW:
	aN = 0
	eE = *(*int32)(unsafe.Add(b, _consts[1]))
	C = eE + r
	*(*int32)(unsafe.Add(b, uint32(C)+12)) = aN
	*(*int32)(unsafe.Add(b, uint32(C)+8)) = ez
	*(*int32)(unsafe.Add(b, uint32(C)+4)) = r + 16
	*(*int32)(unsafe.Add(b, uint32(C))) = aN
	jF = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = jF
	jG = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = jG
	Fn10109(m, r, 0, a+48)
	b = m.M
	jH = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = jH
	jI = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = jI
	Fn10109(m, r, 1, a+32)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2832)) = base.F64_convert_i32_u(r)
	ce = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = ce
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ce
	jJ = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = jJ
	jK = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = jK
	jL = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a))) = jL
	Fn8951(m, a+2624, a+16, a)
	b = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	jM = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = jM
	jN = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = jN
aX:
	jO = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = jO
	jP = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = jP
	goto b
aN:
	aE = base.I32_wrap_i64(ab)
	Q = base.I32_wrap_i64(b6)
	if Q&-129 != 67 {
		goto aY
	}
	if aE&-129 == 67 {
		goto aZ
	}
aY:
	if Q != aE {
		goto b
	}
	if Q != 4 {
		goto a0
	}
	i3 = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = i3
	i4 = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = i4
	i5 = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = i5
	i6 = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = i6
	ef = Fn10146(m, a+336, a+320)
	b = m.M
	if ef == 0 {
		goto g
	}
	goto b
aZ:
	i7 = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = i7
	i8 = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = i8
	i9 = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = i9
	ja = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ja
	eg = Fn10130(m, a+304, a+288)
	b = m.M
	if eg == 0 {
		goto b
	}
	goto g
a0:
	if base.I32_trunc_sat_f64_u(cq) == base.I32_trunc_sat_f64_u(cr) {
		goto g
	}
	goto b
aT:
	cb = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = cb
	Fn10157(m, a+2624, a+272, 663496, 6279720)
	b = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	js = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = js
	jt = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = jt
	es = 2
	aI = int32(*(*uint8)(unsafe.Add(b, _consts[3])))
	aJ = int32(*(*uint16)(unsafe.Add(b, uint32(aI<<1)+uint32(_consts[4]))))
	S = aI * 12
	z = *(*int32)(unsafe.Add(b, uint32(S)+uint32(_consts[5])))
	et = *(*int32)(unsafe.Add(b, uint32(S)+uint32(_consts[6])))
	if uint32(et) <= uint32(z) {
		goto a1
	}
	*(*int32)(unsafe.Add(b, uint32(S)+uint32(_consts[5]))) = z + aJ
	eu = *(*int32)(unsafe.Add(b, _consts[7]))
	ev = 72
	*(*uint8)(unsafe.Add(b, uint32(eu+int32(uint32(z)>>4)))) = uint8(ev)
	q = z
a2:
	aK = 0
	ex = *(*int32)(unsafe.Add(b, _consts[1]))
	A = ex + q
	*(*int32)(unsafe.Add(b, uint32(A)+12)) = aK
	*(*int32)(unsafe.Add(b, uint32(A)+8)) = es
	*(*int32)(unsafe.Add(b, uint32(A)+4)) = q + 16
	*(*int32)(unsafe.Add(b, uint32(A))) = aK
	ju = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ju
	jv = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = jv
	Fn10109(m, q, 0, a+256)
	b = m.M
	jw = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = jw
	jx = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = jx
	Fn10109(m, q, 1, a+240)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2656)) = base.F64_convert_i32_u(q)
	cd = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = cd
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = cd
	jy = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = jy
	jz = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = jz
	jA = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = jA
	jB = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = jB
	jC = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = jC
	Fn9870(m, a+2624, a+224, a+208, a+192)
	b = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	jD = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = jD
	jE = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = jE
	goto b
K:
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = b8
	Fn10157(m, a+2816, a+144, 663496, 5150328)
	b = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	jf = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = jf
	jg = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = jg
	ek = 2
	aF = int32(*(*uint8)(unsafe.Add(b, _consts[3])))
	aG = int32(*(*uint16)(unsafe.Add(b, uint32(aF<<1)+uint32(_consts[4]))))
	R = aF * 12
	x = *(*int32)(unsafe.Add(b, uint32(R)+uint32(_consts[5])))
	el = *(*int32)(unsafe.Add(b, uint32(R)+uint32(_consts[6])))
	if uint32(el) <= uint32(x) {
		goto a3
	}
	*(*int32)(unsafe.Add(b, uint32(R)+uint32(_consts[5]))) = x + aG
	em = *(*int32)(unsafe.Add(b, _consts[7]))
	en = 72
	*(*uint8)(unsafe.Add(b, uint32(em+int32(uint32(x)>>4)))) = uint8(en)
	p = x
a4:
	aH = 0
	ep = *(*int32)(unsafe.Add(b, _consts[1]))
	y = ep + p
	*(*int32)(unsafe.Add(b, uint32(y)+12)) = aH
	*(*int32)(unsafe.Add(b, uint32(y)+8)) = ek
	*(*int32)(unsafe.Add(b, uint32(y)+4)) = p + 16
	*(*int32)(unsafe.Add(b, uint32(y))) = aH
	jh = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = jh
	ji = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ji
	Fn10109(m, p, 0, a+128)
	b = m.M
	jj = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = jj
	jk = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = jk
	Fn10109(m, p, 1, a+112)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2784)) = base.F64_convert_i32_u(p)
	ca = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = ca
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ca
	jl = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = jl
	jm = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = jm
	jn = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = jn
	jo = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = jo
	jp = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = jp
	Fn9870(m, a+2624, a+96, a+80, a+64)
	b = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	jq = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = jq
	jr = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = jr
	goto aX
aU:
	if b7 == 0 {
		goto L
	}
	jd = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = jd
	je = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = je
	ei = Fn10003(m, a+160)
	b = m.M
	if ei == 0 {
		goto L
	}
	goto K
a3:
	eo = Fn10019(m, aG, 72)
	b = m.M
	p = eo
	goto a4
a1:
	ew = Fn10019(m, aJ, 72)
	b = m.M
	q = ew
	goto a2
aV:
	eD = Fn10019(m, aM, 72)
	b = m.M
	r = eD
	goto aW
}
func Fn2832(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bJ, b, bK, bL, bM, f, e, d, bN, bO, bP, A, bQ, bR, bS, bT int32
	var B, bU, bV, bW, bX, C, bY, bZ, b0, b1, D, b2, b3, b4, b5, E int32
	var b6, b7, b8, b9, ca, cb, F, G, cc, cd, ce, cf, H, cg, I, J int32
	var ch, ci, cj, ck, K, cl, cm, cn, L, co, cp, cq, cr, cs, ct, cu int32
	var N, O, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI int32
	var cJ, cK, cL, cM, cN, P, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var Q, R, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db int32
	var dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr int32
	var ds, dt, du, dv, dw, dx, dy int32
	var c, dz, dA, S, dB, dC, T, dD, dE, dF, dG, dH, U, dI, dJ, V int64
	var W, dK, dL, X, Y, dM, dN, Z, dO, dP, aa, ab, dQ, dR, ac, dS int64
	var dT, s, dU, ad, dV, dW, ae, dX, dY, af, ag, dZ, d0, d1, d2, d3 int64
	var ah, d4, d5, ai, d6, d7, aj, d8, d9, ea, ak, eb, ec, al, am, ed int64
	var ee, ef, i, an, ao, eg, eh, ei, ej, ek, el, em, ap, en, eo, aq int64
	var ep, eq, ar, er, es, et, eu, ev, ew, ex, ey, ez, eA, j, eB, eC int64
	var eD, eE, eF, eG, eH, eI, eJ, as, at, au, eK, eL, eM, eN, eO, eP int64
	var av, eQ, eR, eS, aw, ax, eT, eU, k, eV, eW, eX, eY, ay, eZ, e0 int64
	var e1, e2, e3, e4, e5, e6, e7, e8, e9, az, aA, aB, fa, fb, aC, aD int64
	var fc, fd, fe, ff, fg, fh, fi, aE, aF, aG, fj, fk, aH, aI, fl, fm int64
	var fn, fo, fp, fq, fr, aJ, aK, fs, ft, aL, aM, fu, fv, fw, fx, fy int64
	var fz, fA, aN, aO, fB, fC, fD, fE, fF, fG, fH, t, fI, fJ, fK, fL int64
	var fM, fN, fO, fP, fQ, aP, aQ, fR, fS, aR, aS, aT, fT, fU, aU, aV int64
	var fV, fW, aW, aX, aY, fX, fY, aZ, fZ, f0, a0, f1, f2, f3, f4, f5 int64
	var a1, a2, a3, f6, f7, f8, l, a4, a5, f9, ga, gb, gc, gd, ge, gf int64
	var gg, gh, a6, a7, a8, gi, gj, gk, a9, ba, bb, gl, gm, gn, gp, bc int64
	var gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF int64
	var gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV int64
	var gW, gX, n, bd, gY, gZ, be, g0, g1, g2, g3, g4, bf, g5, g6, g7 int64
	var g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn int64
	var ho, hp, hq, hr, bg, bh, hs, ht, u, hu, hv, bi, bj, hw, hx, hy int64
	var bk, bl, bm, hz, hA, hB, hC, g, hD, o, hE, hF, hG, hH, hI, hJ int64
	var hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ int64
	var h0, h1, h2, h3, p, h4, h5, h6, h7, bn, bo, h8, h9, q, bp, ia int64
	var ib, bq, ic, id, ie, ig, h, ih, r, ii, ij, ik, il, im, in, io int64
	var ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, br int64
	var bs, iE, iF, v, iG, iH, bt int64
	var iI, bu, bv, bw, bx, iJ, iK, iL, by, bz, bA, iM, iN, iO, iP, bB float64
	var iQ, bC, bD, bE, iR, bF, bG, bH, w, x, bI, y, z float64
	bJ = m.G0
	b = bJ - 5504
	m.G0 = b
	if 33030144 <= uint32(b+3440) {
		goto g
	}
	bK = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(bK-(b+3440)) < 131073 {
		goto g
	}
	Fn8678(m, b+3440)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
g:
	c = 0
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
	dz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = dA
	Fn10157(m, b+3424, b+1808, 125304, 5768232)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+3432))
	if f|128 != 195 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	iI = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	d = e + base.I32_trunc_sat_f64_u(iI)
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	switch bN + -7 {
	case 0:
		goto A
	default:
	case 2:
		goto B
	case 4:
		goto C
	case 5:
		goto D
	case 6:
		goto E
	case 7:
		goto F
	case 8:
		goto G
	case 10:
		goto H
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695395412062765056
c:
	m.G0 = b + 5504
	return
a:
	return
h:
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = bF
	bj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = bj
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hy
	Fn10157(m, b+5488, b+704, 747848, 5768736)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bk
	Fn2831(m, b+3280, l1, b+688)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	if 1 < uint64(bm+-1) {
		goto I
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	bH = float64(0)
	if base.F64_gt(bG, bH)|base.F64_lt(bG, bH) == 1 {
		goto i
	}
j:
	ie = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ig
	Fn10157(m, b+5488, b+528, 747848, 5769024)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = h
	ih = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = ih
	if h == 0 {
		goto J
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+3408))
	if h != 7 {
		r = h
		z = y
		goto k
	}
	if base.I32_trunc_sat_f64_u(y) != 0 {
		r = h
		z = y
		goto k
	}
J:
	r = 67
	z = float64(831864)
k:
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = r
	if r&4294967167 != 67 {
		goto K
	}
	ii = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ij
L:
	im = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	if io&4294967167 != 67 {
		goto M
	}
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = iq
N:
	it = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = iw
	Fn10157(m, b+3344, b+480, 724936, 5769096)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = iy
	Fn9896(m, b+3328, b+464)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	iz = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	if iz&4294967167 != 67 {
		goto O
	}
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = iB
l:
	br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = 4695392663283695616
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = iF
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = 4676634170280116224
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = iH
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = v
	bt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = bt
	Fn10143(m, l0, 7, b+2544)
	a = m.M
	goto c
m:
	bF = float64(127456)
	goto h
n:
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = bC
	a8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = a8
	gi = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gk
	Fn10157(m, b+5488, b+1040, 747848, 5769240)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = a9
	Fn2831(m, b+3232, l1, b+1024)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	if 1 < uint64(bb+-1) {
		goto P
	}
	bD = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	bE = float64(0)
	if base.F64_gt(bD, bE)|base.F64_lt(bD, bE) == 1 {
		goto o
	}
p:
	g3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = g4
	Fn10157(m, b+5488, b+864, 747848, 5769528)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = bf
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = g5
	if bf&4294967167 != 67 {
		goto Q
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = g7
R:
	ha = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	if hc&4294967167 != 67 {
		goto S
	}
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = he
T:
	hh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hk
	Fn10157(m, b+3360, b+816, 725136, 5769600)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hm
	Fn9896(m, b+3344, b+800)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	if hn&4294967167 != 67 {
		goto U
	}
	ho = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = hp
V:
	bg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = 4695393075600556032
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = ht
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = 4676634170280116224
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = hv
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = u
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = bi
	Fn10143(m, l0, 7, b+2288)
	a = m.M
	goto c
q:
	bC = float64(127448)
	goto n
d:
	a3 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = a3
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = base.F64_convert_i32_u(l1)
	Q = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = base.F64_convert_i32_u(Q)
	R = e + Q
	f6 = int64(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[10]))))
	iQ = *(*float64)(unsafe.Add(a, uint32(R)+uint32(_consts[11])))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = iQ
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f8
	Fn10157(m, b+3360, b+368, 473728, 5768592)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = l
	a4 = 4683507217465344000
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = a4
	a5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a4
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gc
	Fn9876(m, b+3344, b+352, b+336, b+320, b+304)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	if gd&4294967167 != 67 {
		goto W
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = gf
X:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = 4695392388405788672
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = 0
	Fn10143(m, l0, 3, b+2800)
	a = m.M
	goto c
Y:
	fZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = f0
	Fn10157(m, b+5488, b+1568, 747848, 5770608)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = a0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = f1
	if a0&4294967167 != 67 {
		goto Z
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = f3
aa:
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = 4695395549501718528
	Fn10143(m, l0, 3, b+1824)
	a = m.M
	goto c
ab:
	aY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = aY
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fY
	aZ = 4694458215839039488
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aY
	cV = Fn10130(m, b+1600, b+1584)
	a = m.M
	if cV != 0 {
		goto Y
	}
	goto b
r:
	aW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = 4695395137184858112
	Fn10143(m, l0, 3, b+1872)
	a = m.M
	goto c
ac:
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = fW
	Fn9072(m, b+5488, b+1744)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto r
s:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = 4695394862306951168
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = 0
	Fn10143(m, l0, 3, b+1920)
	a = m.M
	goto c
ad:
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fU
	Fn9072(m, b+5488, b+1616)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto s
t:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = aS
	aT = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = 4695394518709567488
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = 4695394724867997696
	Fn10143(m, l0, 3, b+2000)
	a = m.M
	goto c
ae:
	fR = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fS
	Fn9072(m, b+5488, b+1488)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto t
af:
	fa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fb
	Fn10157(m, b+5488, b+1376, 444352, 5769816)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aC
	cD = Fn10129(m, b+1360, 722592, 9)
	a = m.M
	if cD == 0 {
		goto ag
	}
	fc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fd
	Fn10157(m, b+3392, b+1344, 722640, 5769888)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	if fe&4294967167 != 67 {
		goto ah
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = fg
ai:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = aF
	aG = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = 4695393281758986240
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = 4695393694075846656
	Fn10143(m, l0, 3, b+2192)
	a = m.M
	goto c
u:
	az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = aA
	aB = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = 4695393281758986240
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = 4695393556636893184
	Fn10143(m, l0, 3, b+2240)
	a = m.M
	goto c
aj:
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = e9
	Fn9072(m, b+5488, b+1392)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto u
e:
	bC = float64(127432)
	goto n
ak:
	if s == 0 {
		goto e
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = e7
	cA = Fn10003(m, b+1056)
	a = m.M
	if cA != 0 {
		goto q
	}
	goto e
f:
	bF = float64(127440)
	goto h
al:
	if aa == 0 {
		goto f
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = e5
	cz = Fn10003(m, b+720)
	a = m.M
	if cz != 0 {
		goto m
	}
	goto f
am:
	eM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eN
	Fn10157(m, b+3408, b+400, 473728, 5768448)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b)+3416))
	if cs != 72 {
		goto an
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = 1
	iL = *(*float64)(unsafe.Add(a, uint32(b)+3408))
	ct = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(iL))))
	by = base.F64_convert_i32_u(ct)
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = by
	bA = by
ao:
	if base.F64_eq(bA, float64(1)) != 0 {
		goto v
	}
	goto d
w:
	ew = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = ex
	L = e + l1
	ey = int64(*(*uint8)(unsafe.Add(a, uint32(L)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = ey
	iK = *(*float64)(unsafe.Add(a, uint32(L)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = iK
	ez = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eA
	Fn10157(m, b+3344, b+64, 45304, 5768376)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	eB = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eE
	Fn9870(m, b+3328, b+48, b+32, b+16)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	if eF&4294967167 != 67 {
		goto ap
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = eH
aq:
	as = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = at
	au = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = 4695392044808404992
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = 4695392250966835200
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = 195
	Fn10143(m, l0, 5, b+2976)
	a = m.M
	goto c
ar:
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ev
	Fn9072(m, b+5488, b+80)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	goto w
C:
	if f != 195 {
		goto as
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	K = cj
at:
	if K != 105 {
		goto b
	}
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = ap
	en = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = eo
	aq = 4694457872241655808
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ap
	cl = Fn10130(m, b+1792, b+1776)
	a = m.M
	if cl == 0 {
		goto b
	}
	ep = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = eq
	Fn10157(m, b+5488, b+1760, 747848, 5770536)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = ar
	er = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = er
	if ar&4294967167 != 67 {
		goto ac
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = et
	goto r
H:
	if f != 195 {
		goto au
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	H = ce
av:
	if H != 117 {
		goto b
	}
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = ak
	eb = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ec
	al = 4694725259725635584
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = ak
	cg = Fn10130(m, b+1728, b+1712)
	a = m.M
	if cg == 0 {
		goto b
	}
	am = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = am
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = base.F64_convert_i32_u(l1)
	I = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = base.F64_convert_i32_u(I)
	J = e + I
	ed = int64(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[10]))))
	iJ = *(*float64)(unsafe.Add(a, uint32(J)+uint32(_consts[11])))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = iJ
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ef
	Fn10157(m, b+3360, b+1696, 212688, 5770464)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = i
	an = 4687098222441660416
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = an
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = an
	eg = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ej
	Fn9876(m, b+3344, b+1680, b+1664, b+1648, b+1632)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	if ek&4294967167 != 67 {
		goto ad
	}
	el = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = em
	goto s
G:
	if f != 195 {
		goto aw
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	F = ca
ax:
	G = F & 65535
	if G == 105 {
		goto ab
	}
	if G != 110 {
		goto b
	}
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = ah
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = d5
	ai = 4694674613471281152
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ah
	cc = Fn10130(m, b+1536, b+1520)
	a = m.M
	if cc == 0 {
		goto b
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = d7
	Fn10157(m, b+5488, b+1504, 748272, 5770392)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = aj
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = d8
	if aj&4294967167 != 67 {
		goto ae
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ea
	goto t
F:
	if f != 195 {
		goto ay
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	E = b4
az:
	if E != 105 {
		goto b
	}
	ad = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = ad
	dV = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = dW
	ae = 4694691106145697792
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ad
	b6 = Fn10130(m, b+1472, b+1456)
	a = m.M
	if b6 == 0 {
		goto b
	}
	dX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dY
	Fn10157(m, b+5488, b+1440, 444352, 5769672)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = af
	b8 = Fn10129(m, b+1424, 726216, 11)
	a = m.M
	if b8 == 0 {
		goto af
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = d0
	Fn10157(m, b+3392, b+1408, 142880, 5769744)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	if d1&4294967167 != 67 {
		goto aj
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = d3
	goto u
B:
	if f != 195 {
		goto aA
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	D = b0
aB:
	if D != 116 {
		goto b
	}
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = ab
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dR
	ac = 4694672758045409280
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ab
	b2 = Fn10130(m, b+1104, b+1088)
	a = m.M
	if b2 == 0 {
		goto b
	}
	dS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dT
	Fn10157(m, b+5488, b+1072, 723208, 5769168)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = s
	dU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = dU
	if 1 < uint64(s+-1) {
		goto ak
	}
	bw = *(*float64)(unsafe.Add(a, uint32(b)+3408))
	bx = float64(0)
	if base.F64_gt(bw, bx)|base.F64_lt(bw, bx) != 1 {
		goto e
	}
	goto q
A:
	if f != 195 {
		goto aC
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	C = bW
aD:
	if C != 116 {
		goto b
	}
	Y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = Y
	dM = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dN
	Z = 4694671040058490880
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = Y
	bY = Fn10130(m, b+768, b+752)
	a = m.M
	if bY == 0 {
		goto b
	}
	dO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dP
	Fn10157(m, b+3408, b+736, 723208, 5768664)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	if 1 < uint64(aa+-1) {
		goto al
	}
	bu = *(*float64)(unsafe.Add(a, uint32(b)+3408))
	bv = float64(0)
	if base.F64_gt(bu, bv)|base.F64_lt(bu, bv) != 1 {
		goto f
	}
	goto m
E:
	if f != 195 {
		goto aE
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	B = bS
aF:
	if B != 105 {
		goto b
	}
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = U
	dI = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dJ
	V = 4694544596221296640
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = U
	bU = Fn10130(m, b+432, b+416)
	a = m.M
	if bU != 0 {
		goto am
	}
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = W
	dK = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dL
	X = 4694350532418994176
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	bV = Fn10130(m, b+160, b+144)
	a = m.M
	if bV == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4695395412062765056
	goto c
D:
	if f != 195 {
		goto aG
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	A = bO
aH:
	if A != 105 {
		goto b
	}
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = S
	dB = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dC
	T = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	bQ = Fn10130(m, b+128, b+112)
	a = m.M
	if bQ == 0 {
		goto b
	}
	dD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dE
	Fn10157(m, b+3408, b+96, 232304, 5768304)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	if dF&4294967167 != 67 {
		goto ar
	}
	dG = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = dH
	goto w
aG:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	A = bP
	goto aH
aE:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	B = bT
	goto aF
aC:
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	C = bX
	goto aD
aA:
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	D = b1
	goto aB
ay:
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	E = b5
	goto az
aw:
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	F = cb
	goto ax
au:
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	H = cf
	goto av
as:
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	K = ck
	goto at
ap:
	eI = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b))) = eJ
	Fn9072(m, b+5488, b)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	goto aq
v:
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = 37
	N = *(*int32)(unsafe.Add(a, uint32(e+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = base.F64_convert_i32_u(N)
	O = e + N
	eQ = int64(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[12]))))
	iM = *(*float64)(unsafe.Add(a, uint32(O)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+3344)) = iM
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eS
	Fn10157(m, b+3328, b+272, 473728, 5768520)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	aw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = aw
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aw
	eT = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eU
	Fn9878(m, b+3312, b+256, b+240)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	eV = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eY
	Fn9870(m, b+5488, b+224, b+208, b+192)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	iN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ay
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = iN
	if ay&4294967167 != 67 {
		goto aI
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = e0
aJ:
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = 0
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = e3
	iO = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = iO
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = 4695392044808404992
	Fn10143(m, l0, 3, b+2880)
	a = m.M
	goto c
aK:
	if base.I32_wrap_i64(av) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(bz) != 1 {
		goto d
	}
	goto v
an:
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eP
	Fn9872(m, b+3392, b+384)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+3392))
	av = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	if av != 1 {
		goto aK
	}
	bA = bz
	goto ao
aI:
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e2
	Fn9072(m, b+2928, b+176)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	goto aJ
ag:
	fj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fk
	Fn10157(m, b+5488, b+1312, 444352, 5769960)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aH
	cH = Fn10129(m, b+1296, 206696, 8)
	a = m.M
	if cH == 0 {
		goto aL
	}
	fl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fm
	Fn10157(m, b+3392, b+1280, 206696, 5770032)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	if fn&4294967167 != 67 {
		goto aM
	}
	fo = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = fp
aN:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = 4695393831514800128
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = 4683926956029247488
	Fn10143(m, l0, 3, b+2144)
	a = m.M
	goto c
ah:
	fh = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fi
	Fn9072(m, b+5488, b+1328)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto ai
aL:
	fs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ft
	Fn10157(m, b+5488, b+1248, 444352, 5770104)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aL
	cL = Fn10129(m, b+1232, 244120, 5)
	a = m.M
	if cL == 0 {
		goto aO
	}
	fu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fv
	Fn10157(m, b+3392, b+1216, 137896, 5770176)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	if fw&4294967167 != 67 {
		goto aP
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = fy
aQ:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = 4695394106392707072
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = 0
	Fn10143(m, l0, 3, b+2096)
	a = m.M
	goto c
aM:
	fq = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fr
	Fn9072(m, b+5488, b+1264)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto aN
aO:
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = base.F64_convert_i32_u(l1)
	P = e + l1
	fB = int64(*(*uint8)(unsafe.Add(a, uint32(P)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = fB
	iP = *(*float64)(unsafe.Add(a, uint32(P)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = iP
	fC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fD
	Fn10157(m, b+3376, b+1184, 444352, 5770248)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	fE = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fH
	Fn9878(m, b+5488, b+1168, b+1152)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if t == 0 {
		goto x
	}
	bB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if t != 7 {
		goto aR
	}
	if base.I32_trunc_sat_f64_u(bB) == 0 {
		goto x
	}
aR:
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = bB
aS:
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if fM&4294967167 != 67 {
		goto aT
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = fO
aU:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = 4695394449990090752
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = 0
	Fn10143(m, l0, 3, b+2048)
	a = m.M
	goto c
aP:
	fz = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fA
	Fn9072(m, b+5488, b+1200)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto aQ
x:
	fI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fJ
	Fn10157(m, b+3344, b+1136, 444352, 5770320)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = fL
	goto aS
aT:
	fP = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fQ
	Fn9072(m, b+5488, b+1120)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	goto aU
Z:
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = f5
	Fn9072(m, b+5488, b+1552)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto aa
W:
	gg = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gh
	Fn9072(m, b+5488, b+288)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto X
o:
	gn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gp
	Fn10157(m, b+5488, b+992, 747848, 5769312)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = bc
	gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = gq
	if bc&4294967167 != 67 {
		goto aV
	}
	gr = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = gs
aW:
	gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	if gx&4294967167 != 67 {
		goto aX
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = gz
aY:
	gC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gF
	Fn10157(m, b+3360, b+944, 725136, 5769384)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gH
	Fn9896(m, b+3344, b+928)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	if gI&4294967167 != 67 {
		goto aZ
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = gK
a0:
	gN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gQ
	Fn10157(m, b+3312, b+896, 760424, 5769456)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	if gR&4294967167 != 67 {
		goto a1
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = gT
a2:
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = 4695393075600556032
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = gX
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = n
	bd = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = bd
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = gZ
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = n
	be = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = be
	iR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = g2
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = g0
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = iR
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = bd
	Fn10143(m, l0, 9, b+2400)
	a = m.M
	goto c
P:
	if bb == 0 {
		goto p
	}
	gl = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gm
	c3 = Fn10003(m, b+1008)
	a = m.M
	if c3 == 0 {
		goto p
	}
	goto o
aV:
	gt = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gu
	Fn9072(m, b+5488, b+976)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto aW
aX:
	gA = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gB
	Fn9072(m, b+5488, b+960)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto aY
aZ:
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gM
	Fn9072(m, b+5488, b+912)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto a0
a1:
	gU = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gV
	Fn9072(m, b+5488, b+880)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto a2
Q:
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = g9
	Fn9072(m, b+5488, b+848)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto R
S:
	hf = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hg
	Fn9072(m, b+5488, b+832)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto T
U:
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hr
	Fn9072(m, b+5488, b+784)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto V
i:
	hB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = hC
	Fn10157(m, b+5488, b+656, 747848, 5768808)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = g
	hD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = hD
	if g == 0 {
		goto a3
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+3408))
	if g != 7 {
		o = g
		x = w
		goto y
	}
	if base.I32_trunc_sat_f64_u(w) != 0 {
		o = g
		x = w
		goto y
	}
a3:
	o = 67
	x = float64(831864)
y:
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = o
	if o&4294967167 != 67 {
		goto a4
	}
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = hF
a5:
	hI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	if hK&4294967167 != 67 {
		goto a6
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = hM
a7:
	hP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hS
	Fn10157(m, b+3344, b+608, 724936, 5768880)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hU
	Fn9896(m, b+3328, b+592)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	if hV&4294967167 != 67 {
		goto a8
	}
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = hX
a9:
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = h3
	Fn10157(m, b+5488, b+560, 760424, 5768952)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if p == 0 {
		goto ba
	}
	bI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if p != 7 {
		goto z
	}
	if base.I32_trunc_sat_f64_u(bI) != 0 {
		goto z
	}
ba:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = 4695392938161602560
bb:
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = h5
bc:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 67
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = 4695392663283695616
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = h9
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = q
	bp = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = bp
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = ib
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = q
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = bq
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = id
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = bq
	Fn10143(m, l0, 9, b+2656)
	a = m.M
	goto c
I:
	if bm == 0 {
		goto j
	}
	hz = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hA
	dk = Fn10003(m, b+672)
	a = m.M
	if dk == 0 {
		goto j
	}
	goto i
a4:
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hH
	Fn9072(m, b+5488, b+640)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto a5
a6:
	hN = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hO
	Fn9072(m, b+5488, b+624)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto a7
a8:
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hZ
	Fn9072(m, b+5488, b+576)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto a9
bd:
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = h7
	Fn9072(m, b+2928, b+544)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto bc
z:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = p
	if p&4294967167 != 67 {
		goto bd
	}
	goto bb
K:
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = il
	Fn9072(m, b+5488, b+512)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto L
M:
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = is
	Fn9072(m, b+5488, b+496)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto N
O:
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = iD
	Fn9072(m, b+5488, b+448)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn3829(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var c3, a, c4, c5, ao, d, o, c6, p, P, c7, ap, aq, ar, c8, c9 int32
	var da, as, q, db, r, Q, dc, at, au, av, dd, de, df, aw, s, dg int32
	var t, R, dh, ax, ay, az, di, dj, dk, dl, dm, dn, do, dp, dq, dr int32
	var aA, u, ds, v, S, dt, aB, aC, aD, du, dv, dw, dx, dy, dz, dA int32
	var dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, T, dN, dO, dP int32
	var dQ, dR, dS, aE, dT, dU, aF, dV, dW, dX, dY, aG, aH, dZ, d0, d1 int32
	var d2, aI, aJ, d3, d4, d5, d6, e, d7, d8, g, U, d9, ea, eb, ec int32
	var f, aK, V, ed, ee, ef, eg, w, eh, x, W, ei, aL, aM, aN, ej int32
	var ek, aO, y, el, z, X, em, aP, aQ, aR, en, eo, ep, eq, er, es int32
	var et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, aS, eG, aT int32
	var A, eH, B, Y, eI, aU, aV, aW, eJ, eK, aX, C, eL, D, Z, eM int32
	var aY, aZ, a0, eN, eO, eP, eQ, eR, eS, eT, eU, eV int32
	var c, eW, eX, eY, eZ, a1, a2, e0, e1, a3, e2, e3, e4, e5, e6, e7 int64
	var a4, a5, e8, e9, a6, fa, fb, fc, fd, fe, ff, a7, a8, fg, fh, a9 int64
	var fi, fj, ba, bb, fk, fl, fm, fn, bc, fo, fp, fq, fr, fs, bd, be int64
	var ft, fu, fv, fw, fx, fy, bf, bg, fz, fA, bh, fB, fC, fD, fE, bi int64
	var bj, fF, fG, aa, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS int64
	var fT, fU, fV, bk, bl, fW, fX, ab, fY, fZ, f0, f1, f2, bm, bn, f3 int64
	var f4, f5, f6, f7, f8, f9, ga, bo, bp, gb, gc, bq, gd, ge, gf, gg int64
	var br, bs, gh, gi, gj, gk, bt, bu, gl, gm, bv, bw, E, bx, gn, gp int64
	var by, bz, ac, ad, bA, bB, gq, gr, bC, gs, gt, bD, gu, gv, gw, gx int64
	var bE, bF, bG, F, gy, gz, gA, gB, gC, gD, gE, bH, gF, gG, bI, bJ int64
	var bK, bL, gH, gI, bM, bN, gJ, gK, gL, gM, bO, gN, gO, bP, bQ, bR int64
	var bS, gP, gQ, bT, bU, gR, gS, gT, gU, gV, gW, bV, gX, gY, gZ, g0 int64
	var bW, bX, ae, g1, g2, bY, G, g3, g4, g5, g6, g7, H, g8, g9, ha int64
	var hb, hc, hd, he, hf, I, bZ, b0, b1, hg, hh, hi, hj, hk, hl, af int64
	var hm, hn, ho, b2, J, hp, hq, hr, b3, K, b4, b5, hs, L, ht, hu int64
	var hv, hw, hx, hy, hz, hA, h, b6, b7, hB, hC, hD, hE, hF, hG, hH int64
	var hI, hJ, ag, ah, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, ai, aj int64
	var hU, hV, hW, hX, b8, b9, ak, al, hY, hZ, h0, h1, ca, cb, h2, h3 int64
	var cc, h4, h5, h6, h7, h8, cd, h9, ia, ib, ic, id, ie, ig, ih, ii int64
	var ij, ik, il, im, in, io, ce, cf, cg, ch, ip, iq, ir, is, it, iu int64
	var N, iv, iw, ix, iy, iz, iA, ci, i, cj, iB, iC, iD, iE, iF, iG int64
	var iH, iI, iJ, am, an, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, ck int64
	var cl, iU, iV, cm, cn, iW, iX, iY, iZ, i0, i1, co, j, cp, cq, cr int64
	var cs, i2, i3, ct, k, cu, cv, cw, cx, i4, i5, cy, l, cz, cA, cB int64
	var cC, i6, i7 int64
	var i8, i9, cD, cE, ja, jb, cF, cG, jc, jd, cH, cI, je, jf, jg, jh float64
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, ji, cX float64
	var cY, cZ, c0, c1, c2, O, jj, jk, jl, n, jm, jn, jo, jp, jq, jr float64
	var js, jt, ju, jv, jw, jx, jy, jz, jA, jB float64
	c3 = m.G0
	a = c3 - 5568
	m.G0 = a
	if 33030144 <= uint32(a+3504) {
		goto l
	}
	c4 = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(c4-(a+3504)) < 131073 {
		goto l
	}
	Fn8678(m, a+3504)
	b = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
l:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = c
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
	ao = 0
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	i8 = *(*float64)(unsafe.Add(b, uint32(l3)))
	eW = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if eW == 7 {
		goto K
	}
	o = ao
L:
	if o == 0 {
		p = ao
		goto M
	}
	c6 = int32(*(*uint16)(unsafe.Add(b, uint32(d+o)+6)))
	p = c6
M:
	if p == 0 {
		goto m
	}
	P = *(*int32)(unsafe.Add(b, uint32(d+p<<2&28)+uint32(_consts[16])))
	if int32(uint32(P)>>16) != p {
		goto m
	}
	c7 = *(*int32)(unsafe.Add(b, uint32(d+o)+12))
	ap = d + c7
	aq = P & 65535
	ar = aq << 3
	eX = int64(*(*uint8)(unsafe.Add(b, uint32(ap+aq+ar&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = eX
	i9 = *(*float64)(unsafe.Add(b, uint32(ap+ar+P&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = i9
N:
	a1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = a1
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = a1
	e0 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = e1
	Fn9881(m, a+3152, a+2480, a+2464)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	if 1 < uint64(a3+-1) {
		goto O
	}
	cD = *(*float64)(unsafe.Add(b, uint32(a)+3152))
	cE = float64(0)
	if base.F64_gt(cD, cE)|base.F64_lt(cD, cE) == 1 {
		goto n
	}
c:
	cy = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = cy
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = l
	cz = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = cz
	cA = 4691660920819023872
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = cA
	cB = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = cB
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = l
	cC = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = cC
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = cC
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = cy
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = cz
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = cA
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = cB
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = l
	Fn9118(m, a+3120, a+64, a+48, a+32, a+16)
	b = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	i6 = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = i6
	i7 = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a))) = i7
	Fn10015(m, a)
	b = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
K:
	o = base.I32_trunc_sat_f64_u(i8)
	goto L
m:
	eY = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = eZ
	Fn9162(m, a+5552, a+2496, 101464, 4129224)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto N
n:
	as = 0
	ja = *(*float64)(unsafe.Add(b, uint32(l3)))
	e4 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if e4 == 7 {
		goto P
	}
	q = as
Q:
	if q == 0 {
		r = as
		goto R
	}
	db = int32(*(*uint16)(unsafe.Add(b, uint32(d+q)+6)))
	r = db
R:
	if r == 0 {
		goto o
	}
	Q = *(*int32)(unsafe.Add(b, uint32(d+r<<2&28)+uint32(_consts[17])))
	if int32(uint32(Q)>>16) != r {
		goto o
	}
	dc = *(*int32)(unsafe.Add(b, uint32(d+q)+12))
	at = d + dc
	au = Q & 65535
	av = au << 3
	e5 = int64(*(*uint8)(unsafe.Add(b, uint32(at+au+av&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = e5
	jb = *(*float64)(unsafe.Add(b, uint32(at+av+Q&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = jb
S:
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = a4
	e8 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = e9
	Fn9881(m, a+3136, a+2416, a+2400)
	b = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	if 1 < uint64(a6+-1) {
		goto T
	}
	cF = *(*float64)(unsafe.Add(b, uint32(a)+3136))
	cG = float64(0)
	if base.F64_gt(cF, cG)|base.F64_lt(cF, cG) == 1 {
		goto c
	}
p:
	aw = 0
	jc = *(*float64)(unsafe.Add(b, uint32(l3)))
	fc = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if fc == 7 {
		goto U
	}
	s = aw
V:
	if s == 0 {
		t = aw
		goto W
	}
	dg = int32(*(*uint16)(unsafe.Add(b, uint32(d+s)+6)))
	t = dg
W:
	if t == 0 {
		goto q
	}
	R = *(*int32)(unsafe.Add(b, uint32(d+t<<2&28)+uint32(_consts[18])))
	if int32(uint32(R)>>16) != t {
		goto q
	}
	dh = *(*int32)(unsafe.Add(b, uint32(d+s)+12))
	ax = d + dh
	ay = R & 65535
	az = ay << 3
	fd = int64(*(*uint8)(unsafe.Add(b, uint32(ax+ay+az&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = fd
	jd = *(*float64)(unsafe.Add(b, uint32(ax+az+R&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = jd
X:
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = a7
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = a7
	fg = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = fh
	Fn9881(m, a+3040, a+2352, a+2336)
	b = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	if 1 < uint64(a9+-1) {
		goto Y
	}
	cH = *(*float64)(unsafe.Add(b, uint32(a)+3040))
	cI = float64(0)
	if base.F64_gt(cH, cI)|base.F64_lt(cH, cI) == 1 {
		goto r
	}
d:
	bd = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = bd
	be = 4684283197796646912
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = be
	ft = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = fu
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = bd
	Fn9900(m, a+3440, a+2144, a+2128)
	b = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	aA = 0
	jg = *(*float64)(unsafe.Add(b, uint32(l3)))
	fv = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if fv == 7 {
		goto Z
	}
	u = aA
aa:
	if u == 0 {
		v = aA
		goto ab
	}
	ds = int32(*(*uint16)(unsafe.Add(b, uint32(d+u)+6)))
	v = ds
ab:
	if v == 0 {
		goto s
	}
	S = *(*int32)(unsafe.Add(b, uint32(d+v<<2&28)+uint32(_consts[19])))
	if int32(uint32(S)>>16) != v {
		goto s
	}
	dt = *(*int32)(unsafe.Add(b, uint32(d+u)+12))
	aB = d + dt
	aC = S & 65535
	aD = aC << 3
	fw = int64(*(*uint8)(unsafe.Add(b, uint32(aB+aC+aD&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = fw
	jh = *(*float64)(unsafe.Add(b, uint32(aB+aD+S&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = jh
ac:
	bf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = bf
	fz = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = fA
	Fn9881(m, a+2912, a+2096, a+2080)
	b = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	if 1 < uint64(bh+-1) {
		goto ad
	}
	cJ = *(*float64)(unsafe.Add(b, uint32(a)+2912))
	cK = float64(0)
	if base.F64_gt(cJ, cK)|base.F64_lt(cJ, cK) == 1 {
		goto t
	}
u:
	ca = 4684288695354785792
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = ca
	cb = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = cb
	h2 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = h2
	h3 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = h3
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = ca
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = cb
	Fn9900(m, a+5552, a+608, a+592)
	b = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = cc
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = h4
	if base.I32_wrap_i64(cc) != 72 {
		goto ae
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = 1
	ju = *(*float64)(unsafe.Add(b, uint32(a)+3472))
	es = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(ju))))
	*(*float64)(unsafe.Add(b, uint32(a)+3456)) = base.F64_convert_i32_u(es)
af:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = 0
	cd = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = cd
	h9 = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	if h9 != cd {
		goto ag
	}
	jv = *(*float64)(unsafe.Add(b, uint32(a)+3456))
	if base.F64_gt(jv, float64(0)) == 0 {
		goto v
	}
ah:
	co = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = co
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = j
	cp = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = cp
	cq = 4691662020330651648
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = cq
	cr = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = cr
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = j
	cs = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = cs
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = cs
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = co
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = cp
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = cq
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = cr
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = j
	Fn9118(m, a+2624, a+144, a+128, a+112, a+96)
	b = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	i2 = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = i2
	i3 = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = i3
	Fn10015(m, a+80)
	b = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	if a3 == 0 {
		goto c
	}
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = e3
	da = Fn10003(m, a+2448)
	b = m.M
	if da == 0 {
		goto c
	}
	goto n
P:
	q = base.I32_trunc_sat_f64_u(ja)
	goto Q
o:
	e6 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = e7
	Fn9162(m, a+5552, a+2432, 101432, 4129296)
	b = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto S
T:
	if a6 == 0 {
		goto p
	}
	fa = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = fb
	df = Fn10003(m, a+2384)
	b = m.M
	if df != 0 {
		goto c
	}
	goto p
U:
	s = base.I32_trunc_sat_f64_u(jc)
	goto V
q:
	fe = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = ff
	Fn9162(m, a+5552, a+2368, 101584, 4129368)
	b = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto X
w:
	ct = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = ct
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = k
	cu = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = cu
	cv = 4691662020330651648
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = cv
	cw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = cw
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = k
	cx = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = cx
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = cx
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = ct
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = cu
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = cv
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = cw
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = k
	Fn9118(m, a+3008, a+2224, a+2208, a+2192, a+2176)
	b = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	i4 = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = i4
	i5 = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = i5
	Fn10015(m, a+2160)
	b = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ba = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = ba
	bb = 4684288695354785792
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = bb
	fk = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = fl
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = ba
	Fn9900(m, a+3472, a+2304, a+2288)
	b = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	dm = *(*int32)(unsafe.Add(b, uint32(a)+3480))
	if dm != 72 {
		goto ai
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = 1
	je = *(*float64)(unsafe.Add(b, uint32(a)+3472))
	dn = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(je))))
	*(*float64)(unsafe.Add(b, uint32(a)+3456)) = base.F64_convert_i32_u(dn)
aj:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = 0
	bc = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = bc
	fo = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	if fo != bc {
		goto ak
	}
	jf = *(*float64)(unsafe.Add(b, uint32(a)+3456))
	if base.F64_gt(jf, float64(0)) == 0 {
		goto d
	}
	goto w
Y:
	if a9 == 0 {
		goto d
	}
	fi = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = fi
	fj = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = fj
	dk = Fn10003(m, a+2320)
	b = m.M
	if dk == 0 {
		goto d
	}
	goto r
ai:
	fm = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = fn
	Fn9872(m, a+3456, a+2272)
	b = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto aj
ak:
	fp = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = fs
	dp = Fn10149(m, a+2256, a+2240)
	b = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	if dp == 1 {
		goto w
	}
	goto d
Z:
	u = base.I32_trunc_sat_f64_u(jg)
	goto aa
s:
	fx = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = fx
	fy = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = fy
	Fn9162(m, a+5552, a+2112, 101488, 4129440)
	b = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto ac
e:
	i0 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = i0
	i1 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = i1
	m.G0 = a + 5568
	return
t:
	fD = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = fE
	Fn10157(m, a+5552, a+2048, 103928, 4129512)
	b = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = bi
	fF = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = fF
	fG = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = fG
	Fn9881(m, a+5552, a+2032, a+2016)
	b = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = aa
	fH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = fH
	if 1 < uint64(aa+-1) {
		goto al
	}
	cL = *(*float64)(unsafe.Add(b, uint32(a)+3456))
	cM = float64(0)
	if base.F64_gt(cL, cM)|base.F64_lt(cL, cM) != 1 {
		goto f
	}
x:
	fS = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = fV
	Fn10157(m, a+5552, a+1936, 103960, 4129656)
	b = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = bk
	bl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = bk
	fW = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = fX
	Fn9881(m, a+5552, a+1920, a+1904)
	b = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = ab
	fY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = fY
	if 1 < uint64(ab+-1) {
		goto am
	}
	cN = *(*float64)(unsafe.Add(b, uint32(a)+3456))
	cO = float64(0)
	if base.F64_gt(cN, cO)|base.F64_lt(cN, cO) != 1 {
		goto g
	}
y:
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = f7
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = f9
	ga = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = ga
	Fn10157(m, a+5552, a+1824, 217728, 4129800)
	b = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = bo
	gb = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = gb
	gc = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = gc
	Fn9881(m, a+2896, a+1808, a+1792)
	b = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	if 1 < uint64(bq+-1) {
		goto an
	}
	cP = *(*float64)(unsafe.Add(b, uint32(a)+2896))
	cQ = float64(0)
	if base.F64_gt(cP, cQ)|base.F64_lt(cP, cQ) == 1 {
		goto z
	}
A:
	gh = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = gh
	gi = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = gi
	Fn10157(m, a+5552, a+1728, 268120, 4130016)
	b = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	gj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = gj
	gk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = gk
	T = a + 3408
ao:
	bt = *(*int64)(unsafe.Add(b, uint32(T)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = bt
	bu = *(*int64)(unsafe.Add(b, uint32(T)))
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = bt
	gl = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = gm
	Fn10157(m, a+5552, a+1712, 214592, 4130088)
	b = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = bv
	bw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = bv
	Fn10157(m, a+5552, a+1696, 111736, 4130160)
	b = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = E
	bx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = E
	if 1 < uint64(E+-1) {
		goto ap
	}
	cR = *(*float64)(unsafe.Add(b, uint32(a)+3456))
	cS = float64(0)
	if base.F64_gt(cR, cS)|base.F64_lt(cR, cS) != 1 {
		goto h
	}
aq:
	bH = *(*int64)(unsafe.Add(b, uint32(a)+3400))
	if 1 < uint64(bH+-1) {
		goto ar
	}
	aG = 1
	cX = *(*float64)(unsafe.Add(b, uint32(a)+3392))
	cY = float64(0)
	if base.F64_gt(cX, cY)|base.F64_lt(cX, cY) == aG {
		goto B
	}
	e = aG
b:
	bV = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	if 1 < uint64(bV+-1) {
		goto as
	}
	c1 = *(*float64)(unsafe.Add(b, uint32(a)+3424))
	c2 = float64(0)
	if base.F64_gt(c1, c2)|base.F64_lt(c1, c2) == 1 {
		goto C
	}
D:
	ae = 37
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = ae
	O = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+3456)) = O
	g = d + l1
	g1 = int64(*(*uint8)(unsafe.Add(b, uint32(g)+528)))
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = g1
	jj = *(*float64)(unsafe.Add(b, uint32(g)+520))
	*(*float64)(unsafe.Add(b, uint32(a)+3408)) = jj
	U = Fn10106(m, 0, 2)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = ae
	*(*float64)(unsafe.Add(b, uint32(a)+3360)) = O
	g2 = int64(*(*uint8)(unsafe.Add(b, uint32(g)+544)))
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = g2
	jk = *(*float64)(unsafe.Add(b, uint32(g)+536))
	*(*float64)(unsafe.Add(b, uint32(a)+3328)) = jk
	*(*float64)(unsafe.Add(b, uint32(a)+3312)) = O
	bY = int64(*(*uint8)(unsafe.Add(b, uint32(g)+512)))
	jl = *(*float64)(unsafe.Add(b, uint32(g)+504))
	*(*float64)(unsafe.Add(b, uint32(a)+3280)) = jl
	G = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = bY
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = g3
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = G
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = g4
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = g5
	Fn9870(m, a+3264, a+1248, a+1232, a+1216)
	b = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = g6
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = g7
	Fn10157(m, a+3248, a+1200, 214592, 4130808)
	b = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	H = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = H
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+3328))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = g8
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+3336))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = g9
	ha = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = ha
	hb = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = hb
	hc = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = hc
	hd = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = hd
	Fn9876(m, a+2816, a+1184, a+1168, a+1152, a+1136)
	b = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	he = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = he
	hf = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = hf
	Fn10112(m, U, 0, a+1120)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+U))) = 1
	I = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = I
	bZ = 4683242235163049984
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = bZ
	b0 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = b0
	*(*float64)(unsafe.Add(b, uint32(a)+3232)) = base.F64_convert_i32_u(U)
	b1 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = b1
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = b1
	hg = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = hg
	hh = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = hh
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = b0
	hi = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = hi
	Fn9876(m, a+5552, a+1104, a+1088, a+1072, a+1056)
	b = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	hj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = hj
	hk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = hk
	n = O
at:
	hl = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	af = 37
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = af
	hm = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*float64)(unsafe.Add(b, uint32(a)+3472)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = hl
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = hm
	f = d + l1
	hn = int64(*(*uint8)(unsafe.Add(b, uint32(f)+560)))
	jm = *(*float64)(unsafe.Add(b, uint32(f)+552))
	*(*float64)(unsafe.Add(b, uint32(a)+3456)) = jm
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = hn
	aK = 0
	V = Fn10106(m, aK, 2)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = af
	*(*float64)(unsafe.Add(b, uint32(a)+3408)) = n
	ho = int64(*(*uint8)(unsafe.Add(b, uint32(f)+576)))
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = ho
	jn = *(*float64)(unsafe.Add(b, uint32(f)+568))
	*(*float64)(unsafe.Add(b, uint32(a)+3360)) = jn
	*(*float64)(unsafe.Add(b, uint32(a)+3328)) = n
	b2 = int64(*(*uint8)(unsafe.Add(b, uint32(f)+512)))
	jo = *(*float64)(unsafe.Add(b, uint32(f)+504))
	*(*float64)(unsafe.Add(b, uint32(a)+3312)) = jo
	J = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = b2
	hp = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = hp
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = J
	hq = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = hq
	hr = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = hr
	Fn9870(m, a+3280, a+1040, a+1024, a+1008)
	b = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+3264)) = n
	b3 = int64(*(*uint8)(unsafe.Add(b, uint32(f)+160)))
	jp = *(*float64)(unsafe.Add(b, uint32(f)+152))
	*(*float64)(unsafe.Add(b, uint32(a)+3248)) = jp
	K = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = K
	b4 = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = b4
	b5 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = b4
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = b5
	hs = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = hs
	Fn9870(m, a+3232, a+992, a+976, a+960)
	b = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	L = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = L
	ht = *(*int64)(unsafe.Add(b, uint32(a)+3360))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = ht
	hu = *(*int64)(unsafe.Add(b, uint32(a)+3368))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = hu
	hv = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = hv
	hw = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = hw
	hx = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = hx
	hy = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = hy
	Fn9876(m, a+2704, a+944, a+928, a+912, a+896)
	b = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	hz = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = hz
	hA = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = hA
	Fn10112(m, V, 0, a+880)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+V))) = 1
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = h
	*(*float64)(unsafe.Add(b, uint32(a)+3200)) = base.F64_convert_i32_u(V)
	b6 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = b6
	b7 = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = b7
	hB = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = hB
	hC = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = hC
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = b6
	hD = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = hD
	Fn9876(m, a+3216, a+864, a+848, a+832, a+816)
	b = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	hE = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = hE
	hF = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = hF
	jq = *(*float64)(unsafe.Add(b, uint32(l3)))
	hG = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if hG == 7 {
		goto au
	}
	w = 0
av:
	if w == 0 {
		x = aK
		goto aw
	}
	eh = int32(*(*uint16)(unsafe.Add(b, uint32(d+w)+6)))
	x = eh
aw:
	if x == 0 {
		goto E
	}
	W = *(*int32)(unsafe.Add(b, uint32(d+x<<2&28)+uint32(_consts[20])))
	if int32(uint32(W)>>16) != x {
		goto E
	}
	ei = *(*int32)(unsafe.Add(b, uint32(d+w)+12))
	aL = d + ei
	aM = W & 65535
	aN = aM << 3
	hH = int64(*(*uint8)(unsafe.Add(b, uint32(aL+aM+aN&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = hH
	jr = *(*float64)(unsafe.Add(b, uint32(aL+aN+W&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = jr
ax:
	ag = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = ag
	hK = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = hK
	hL = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = hL
	hM = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = hM
	hN = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = hN
	Fn9870(m, a+5552, a+784, a+768, a+752)
	b = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	hO = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = hO
	hP = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = hP
	aO = 0
	js = *(*float64)(unsafe.Add(b, uint32(l3)))
	hQ = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if hQ == 7 {
		goto ay
	}
	y = aO
az:
	if y == 0 {
		z = aO
		goto aA
	}
	el = int32(*(*uint16)(unsafe.Add(b, uint32(d+y)+6)))
	z = el
aA:
	if z == 0 {
		goto F
	}
	X = *(*int32)(unsafe.Add(b, uint32(d+z<<2&28)+uint32(_consts[21])))
	if int32(uint32(X)>>16) != z {
		goto F
	}
	em = *(*int32)(unsafe.Add(b, uint32(d+y)+12))
	aP = d + em
	aQ = X & 65535
	aR = aQ << 3
	hR = int64(*(*uint8)(unsafe.Add(b, uint32(aP+aQ+aR&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = hR
	jt = *(*float64)(unsafe.Add(b, uint32(aP+aR+X&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = jt
aB:
	ai = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = ai
	hU = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = hU
	hV = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = hV
	hW = *(*int64)(unsafe.Add(b, uint32(a)+3296))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = hW
	hX = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = hX
	Fn9870(m, a+5552, a+720, a+704, a+688)
	b = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	if e != 0 {
		goto e
	}
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+3376))
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = b8
	Fn10157(m, a+5552, a+672, 433072, 4131024)
	b = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = ak
	hY = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = hY
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+3376))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = hZ
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = ak
	h0 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = h0
	h1 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = h1
	Fn9870(m, a+5552, a+656, a+640, a+624)
	b = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	goto e
ad:
	if bh == 0 {
		goto u
	}
	fB = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = fB
	fC = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = fC
	dw = Fn10003(m, a+2064)
	b = m.M
	if dw == 0 {
		goto u
	}
	goto t
f:
	fK = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = fL
	Fn10157(m, a+3408, a+1984, 99080, 4129584)
	b = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	fM = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = fM
	fN = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = fP
	Fn9881(m, a+5552, a+1968, a+1952)
	b = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = fR
	goto x
al:
	if aa == 0 {
		goto f
	}
	fI = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = fJ
	dz = Fn10003(m, a+2000)
	b = m.M
	if dz != 0 {
		goto x
	}
	goto f
g:
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = f1
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = f2
	Fn10157(m, a+5552, a+1872, 99104, 4129728)
	b = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = bm
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = f3
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = f4
	Fn9881(m, a+5552, a+1856, a+1840)
	b = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = f5
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = f6
	goto y
am:
	if ab == 0 {
		goto g
	}
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = fZ
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = f0
	dE = Fn10003(m, a+1888)
	b = m.M
	if dE != 0 {
		goto y
	}
	goto g
z:
	gf = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = gg
	Fn10157(m, a+5552, a+1760, 268120, 4129872)
	b = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = br
	bs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = br
	Fn10157(m, a+3360, a+1744, 317016, 4129944)
	b = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	T = a + 3360
	goto ao
an:
	if bq == 0 {
		goto A
	}
	gd = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = ge
	dJ = Fn10003(m, a+1776)
	b = m.M
	if dJ == 0 {
		goto A
	}
	goto z
i:
	e = 0
	goto b
h:
	by = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+3376))
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = by
	Fn10157(m, a+5552, a+1472, 433736, 4130232)
	b = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = ad
	bA = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = bA
	bB = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = ac
	gq = *(*int64)(unsafe.Add(b, uint32(a)+3376))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = gq
	gr = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = gr
	Fn9870(m, a+3344, a+1456, a+1440, a+1424)
	b = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	if 1 < uint64(bC+-1) {
		goto aC
	}
	cT = *(*float64)(unsafe.Add(b, uint32(a)+3424))
	cU = float64(0)
	if base.F64_gt(cT, cU)|base.F64_lt(cT, cU) != 1 {
		goto j
	}
k:
	gw = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = gx
	Fn10157(m, a+5552, a+1376, 214592, 4130304)
	b = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+3408)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = bF
	aF = d + l1
	bG = int64(*(*uint8)(unsafe.Add(b, uint32(aF)+512)))
	ji = *(*float64)(unsafe.Add(b, uint32(aF)+504))
	*(*float64)(unsafe.Add(b, uint32(a)+3360)) = ji
	F = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = bG
	gy = *(*int64)(unsafe.Add(b, uint32(a)+3360))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = gy
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = F
	gz = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = gz
	gA = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = gA
	Fn9870(m, a+3328, a+1360, a+1344, a+1328)
	b = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	dW = *(*int32)(unsafe.Add(b, uint32(a)+3464))
	if dW == 0 {
		goto aD
	}
	gB = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = gB
	gC = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = gC
	gD = *(*int64)(unsafe.Add(b, uint32(a)+3328))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = gD
	gE = *(*int64)(unsafe.Add(b, uint32(a)+3336))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = gE
	Fn9166(m, a+3312, a+1312, 111736, a+1296, 4130376, 1)
	b = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	goto i
ap:
	if E == 0 {
		goto h
	}
	gn = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = gp
	dP = Fn10003(m, a+1680)
	b = m.M
	if dP != 0 {
		goto aq
	}
	goto h
j:
	bD = *(*int64)(unsafe.Add(b, uint32(a)+3400))
	if 1 < uint64(bD+-1) {
		goto aE
	}
	cV = *(*float64)(unsafe.Add(b, uint32(a)+3392))
	cW = float64(0)
	if base.F64_gt(cV, cW)|base.F64_lt(cV, cW) == 1 {
		goto k
	}
	goto i
aC:
	if bC == 0 {
		goto j
	}
	gs = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = gs
	gt = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = gt
	dS = Fn10003(m, a+1408)
	b = m.M
	if dS != 0 {
		goto k
	}
	goto j
aE:
	aE = 0
	if bD == 0 {
		e = aE
		goto b
	}
	gu = *(*int64)(unsafe.Add(b, uint32(a)+3400))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = gu
	gv = *(*int64)(unsafe.Add(b, uint32(a)+3392))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = gv
	dT = Fn10003(m, a+1392)
	b = m.M
	if dT == 0 {
		e = aE
		goto b
	}
	goto k
aD:
	Fn10017(m, 42, 96824)
	b = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bI = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+3376))
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = bI
	Fn10157(m, a+5552, a+1648, 433872, 4130448)
	b = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = bK
	gH = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = gH
	gI = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = gI
	Fn10157(m, a+5552, a+1632, 368, 4130520)
	b = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = bN
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = gJ
	gK = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = gK
	gL = *(*int64)(unsafe.Add(b, uint32(a)+3376))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = gL
	gM = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = gM
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = bM
	Fn9870(m, a+2848, a+1616, a+1600, a+1584)
	b = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	if 1 < uint64(bO+-1) {
		goto aF
	}
	aI = 1
	cZ = *(*float64)(unsafe.Add(b, uint32(a)+2848))
	c0 = float64(0)
	if base.F64_gt(cZ, c0)|base.F64_lt(cZ, c0) == aI {
		goto G
	}
	e = aI
	goto b
ar:
	aH = 1
	if bH == 0 {
		e = aH
		goto b
	}
	gF = *(*int64)(unsafe.Add(b, uint32(a)+3400))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = gF
	gG = *(*int64)(unsafe.Add(b, uint32(a)+3392))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = gG
	dZ = Fn10003(m, a+1664)
	b = m.M
	if dZ == 0 {
		e = aH
		goto b
	}
	goto B
G:
	bP = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = bP
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+3376))
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = bP
	Fn10157(m, a+5552, a+1552, 433736, 4130592)
	b = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = bR
	gP = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = gP
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = gQ
	Fn10157(m, a+5552, a+1536, 368, 4130664)
	b = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = bT
	bU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = bU
	gR = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = gR
	gS = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = gS
	gT = *(*int64)(unsafe.Add(b, uint32(a)+3376))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = gT
	gU = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = gU
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = bT
	Fn9870(m, a+5552, a+1520, a+1504, a+1488)
	b = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	gV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = gV
	gW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = gW
	goto i
aF:
	aJ = 1
	if bO == 0 {
		e = aJ
		goto b
	}
	gN = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = gN
	gO = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = gO
	d3 = Fn10003(m, a+1568)
	b = m.M
	if d3 == 0 {
		e = aJ
		goto b
	}
	goto G
C:
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = gZ
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = g0
	Fn10157(m, a+5552, a+1264, 214592, 4130736)
	b = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = bX
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = bX
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = bW
	n = base.F64_convert_i32_u(l1)
	goto at
as:
	if bV == 0 {
		goto D
	}
	gX = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = gX
	gY = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = gY
	d7 = Fn10003(m, a+1280)
	b = m.M
	if d7 == 0 {
		goto D
	}
	goto C
au:
	w = base.I32_trunc_sat_f64_u(jq)
	goto av
E:
	hI = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = hI
	hJ = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = hJ
	Fn9162(m, a+5552, a+800, 455472, 4130880)
	b = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	goto ax
ay:
	y = base.I32_trunc_sat_f64_u(js)
	goto az
F:
	hS = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = hS
	hT = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = hT
	Fn9162(m, a+5552, a+736, 435256, 4130952)
	b = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	goto aB
ae:
	h5 = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = h5
	h6 = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = h6
	Fn9872(m, a+5552, a+576)
	b = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	h7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = h7
	h8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = h8
	goto af
v:
	ie = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = ie
	ig = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = ig
	Fn10157(m, a+3488, a+528, 217480, 4131096)
	b = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	ih = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = ih
	ii = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = ii
	ij = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = ij
	ik = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ik
	Fn9881(m, a+3184, a+512, a+496)
	b = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	il = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = il
	im = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = im
	Fn9551(m, a+5552, a+480)
	b = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	in = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = in
	io = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = io
	ez = 0
	eA = *(*int32)(unsafe.Add(b, _consts[2]))
	eB = Fn10113(m, eA+3598, l1)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+3472)) = base.F64_convert_i32_u(eB)
	jw = *(*float64)(unsafe.Add(b, uint32(a)+3488))
	eC = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(jw))+12))
	if eC == ez {
		goto aG
	}
	ce = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = ce
	Fn10157(m, a+5552, a+464, 97256, 4131168)
	b = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = cg
	ip = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = ip
	iq = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = iq
	ir = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = ir
	is = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = is
	Fn9870(m, a+5552, a+448, a+432, a+416)
	b = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	it = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = it
	iu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = iu
aH:
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+3488)) = base.F64_convert_i32_u(l1)
	aS = d + l1
	ci = int64(*(*uint8)(unsafe.Add(b, uint32(aS)+560)))
	jx = *(*float64)(unsafe.Add(b, uint32(aS)+552))
	*(*float64)(unsafe.Add(b, uint32(a)+3472)) = jx
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = i
	cj = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = cj
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = ci
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = ci
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = cj
	iB = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = iB
	iC = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = iC
	iD = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = iD
	Fn9876(m, a+3168, a+352, a+336, a+320, a+304)
	b = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	iE = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = iE
	iF = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = iF
	aT = 0
	jy = *(*float64)(unsafe.Add(b, uint32(l3)))
	iG = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if iG == 7 {
		goto aI
	}
	A = aT
aJ:
	if A == 0 {
		B = aT
		goto aK
	}
	eH = int32(*(*uint16)(unsafe.Add(b, uint32(d+A)+6)))
	B = eH
aK:
	if B == 0 {
		goto H
	}
	Y = *(*int32)(unsafe.Add(b, uint32(d+B<<2&28)+uint32(_consts[22])))
	if int32(uint32(Y)>>16) != B {
		goto H
	}
	eI = *(*int32)(unsafe.Add(b, uint32(d+A)+12))
	aU = d + eI
	aV = Y & 65535
	aW = aV << 3
	iH = int64(*(*uint8)(unsafe.Add(b, uint32(aU+aV+aW&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = iH
	jz = *(*float64)(unsafe.Add(b, uint32(aU+aW+Y&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = jz
aL:
	am = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = am
	iK = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = iK
	iL = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = iL
	iM = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = iM
	iN = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = iN
	Fn9870(m, a+5552, a+272, a+256, a+240)
	b = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	iO = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = iO
	iP = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = iP
	aX = 0
	jA = *(*float64)(unsafe.Add(b, uint32(l3)))
	iQ = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if iQ == 7 {
		goto aM
	}
	C = aX
aN:
	if C == 0 {
		D = aX
		goto aO
	}
	eL = int32(*(*uint16)(unsafe.Add(b, uint32(d+C)+6)))
	D = eL
aO:
	if D == 0 {
		goto I
	}
	Z = *(*int32)(unsafe.Add(b, uint32(d+D<<2&28)+uint32(_consts[23])))
	if int32(uint32(Z)>>16) != D {
		goto I
	}
	eM = *(*int32)(unsafe.Add(b, uint32(d+C)+12))
	aY = d + eM
	aZ = Z & 65535
	a0 = aZ << 3
	iR = int64(*(*uint8)(unsafe.Add(b, uint32(aY+aZ+a0&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = iR
	jB = *(*float64)(unsafe.Add(b, uint32(aY+a0+Z&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = jB
J:
	ck = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = ck
	iU = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = iU
	iV = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = iV
	Fn10157(m, a+5552, a+208, 214592, 4131384)
	b = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = cn
	iW = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = iW
	iX = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = iX
	iY = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	iZ = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = cn
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = cm
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = iZ
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = iY
	Fn9870(m, a+5552, a+192, a+176, a+160)
	b = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	goto e
ag:
	ia = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = ia
	ib = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = ib
	ic = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = ic
	id = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = id
	eu = Fn10149(m, a+560, a+544)
	b = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	if eu == 1 {
		goto ah
	}
	goto v
aG:
	N = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = N
	iv = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = iv
	iw = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = iw
	ix = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ix
	iy = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = iy
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = N
	Fn8733(m, a+5552, a+400, a+384, a+368)
	b = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	iz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = iz
	iA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = iA
	goto aH
aI:
	A = base.I32_trunc_sat_f64_u(jy)
	goto aJ
H:
	iI = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = iI
	iJ = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = iJ
	Fn9162(m, a+5552, a+288, 455472, 4131240)
	b = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	goto aL
aM:
	C = base.I32_trunc_sat_f64_u(jA)
	goto aN
I:
	iS = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = iS
	iT = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = iT
	Fn9162(m, a+5552, a+224, 435256, 4131312)
	b = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	goto J
	goto J
}
func Fn4654(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var cm, b, cn, co, z, cp, cq, cr, cs, ct, cu, cv, e, cw, cx, cy int32
	var al, cz, cA, cB, cC, cD, cE, cF, cG, am, cH, cI, cJ, i, cK, J int32
	var K, an, cL, cM, cN, f, cO, h, cP, cQ, cR, cS, cT, cU, ao, n int32
	var cV, cW, cX, cY, cZ, c0, c1, ap, aq, ar, o, c2, c3, c4, c5, c6 int32
	var c7, as, p, c8, c9, da, db, dc, dd, de, df, dg, dh, R, di, at int32
	var L, dj, dk, dl, au, N, av, aw, S, dm, dn, C, ax, ay, do, dp int32
	var dq, az, aA, aB, aC, aD, dr, aE, aF, ds, dt, du, dv, A, aG, D int32
	var dw, T, dx, aH, aI, q, dy, dz, dA, dB, dC, aJ, r, dD, dE, dF int32
	var dG, dH, dI, dJ, aK, aL, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT int32
	var dU, U, dV, aM, O, dW, dX, dY, aN, P, aO, aP, V, dZ, d0, E int32
	var aQ, aR, d1, d2, d3, aS, aT, aU, aV, aW, d4, aX, aY, d5, d6, F int32
	var d7, d8, d9, j, ea, eb, ec, aZ, ed, a0, ee, ef, eg, eh, ei, ej int32
	var ek, el, em, en, eo int32
	var d, Q, a1, ep, eq, er, es, et, eu, a2, ev, ew, ex, ey, ez, eA int64
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, a3, eN, eO, eP int64
	var a4, a5, eQ, eR, eS, eT, eU, eV, a6, a7, eW, eX, eY, eZ, e0, a8 int64
	var e1, e2, e3, a9, e4, e5, ba, e6, e7, e8, bb, e9, fa, fb, fc, fd int64
	var fe, ff, fg, bc, bd, be, bf, bg, fh, bh, fi, fj, fk, fl, fm, fn int64
	var fo, fp, W, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, bi, s, fA int64
	var fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, bj int64
	var bk, fQ, bl, fR, fS, fT, t, fU, fV, fW, fX, fY, fZ, f0, f1, f2 int64
	var f3, f4, f5, f6, f7, f8, f9, u, ga, gb, gc, gd, ge, gf, gg, gh int64
	var gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, bm, bn, gt, bo, gu, gv int64
	var gw, gx, gy, gz, gA, k, gB, gC, gD, gE, gF, gG, bp, bq, gH, br int64
	var gI, gJ, gK, gL, gM, bs, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW int64
	var gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc int64
	var hd, he, hf, hg, hh, bt, bu, bv, hi, hj, hk, hl, hm, hn, ho, hp int64
	var hq, hr, X, v, hs, ht, hu, hv, bw, bx, hw, by, hx, hy, hz, hA int64
	var hB, Y, hC, w, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO int64
	var hP, hQ, hR, hS, hT, hU, bz, bA, hV, bB, hW, hX, hY, hZ, h0, h1 int64
	var Z, h2, h3, h4, h5, h6, h7, aa, h8, h9, ia, ib, ab, ic, id, ie int64
	var ig, ih, ac, ii, ij, ik, il, im, ad, in, io, ip, iq, ir, is, it int64
	var l, iu, iv, iw, ix, iy, iz, iA, iB, bC, bD, iC, iD, iE, iF, iG int64
	var iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW int64
	var iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc int64
	var jd, je, jf, jg, jh, ji, bE, jj, jk, bF, jl, ae, bG, bH, bI, bJ int64
	var jm, bK, af, bL, jn, jo, jp, jq, jr, js, jt, ju, ag, jv, bM, jw int64
	var jx, jy, jz, jA, bN, jB, jC, jD, jE, jF, jG, jH, jI, jJ, bO, jK int64
	var bP, bQ, B, bR, bS, bT, jL, jM int64
	var jN, bU, bV, bW, bX, jO, jP, jQ, bY, jR, jS, jT, bZ, b0, jU, jV float64
	var b1, b2, ah, c, jW, jX, jY, jZ, j0, x, j1, j2, b3, ai, b4, b5 float64
	var b6, j3, g, G, b7, b8, b9, ca, cb, cc, cd, ce, cf, j4, H, j5 float64
	var j6, y, I, j7, j8, cg, aj, ch, ak, ci, cj, ck, j9, ka, kb, cl float64
	var kc, kd, ke, kf float64
	_, _, _, _ = cP, cQ, df, dS
	cm = m.G0
	b = cm - 4736
	m.G0 = b
	if 33030144 <= uint32(b+2672) {
		goto D
	}
	cn = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cn-(b+2672)) < 131073 {
		goto D
	}
	Fn8678(m, b+2672)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
D:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = d
	jN = *(*float64)(unsafe.Add(a, uint32(l5)))
	z = base.I32_trunc_sat_f64_u(jN)
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if Q != 7 {
		goto ap
	}
	if z == 0 {
		goto aq
	}
ap:
	a1 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 1 < uint64(a1+-1) {
		goto ar
	}
	bU = *(*float64)(unsafe.Add(a, uint32(l7)))
	bV = float64(0)
	if base.F64_gt(bU, bV)|base.F64_lt(bU, bV) == 1 {
		goto E
	}
F:
	cv = *(*int32)(unsafe.Add(a, _consts[1]))
	e = cv + l2
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	jO = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = jO
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = a3
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = eN
	Fn9067(m, b+2656, b+1936)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = eP
	cx = *(*int32)(unsafe.Add(a, uint32(b)+2664))
	if cx != 4 {
		goto as
	}
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = a4
	a5 = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = a4
	Fn9085(m, b+2608, b+1920)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	al = base.B2i32(eQ == 1)
at:
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	if eR != 1 {
		goto G
	}
	if al == 0 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 1
	jP = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	jQ = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	bY = base.F64_add(jP, jQ)
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = bY
	cz = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(cz)
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = bY
H:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = 4643000109586448384
	a7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = a7
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	if eW != a7 {
		goto au
	}
	jS = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	if base.F64_gt(jS, float64(250)) != 0 {
		goto I
	}
b:
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = bb
	e9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = fa
	Fn8719(m, b+4720, b+1664)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	jV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	if base.F64_eq(jV, float64(0)) != 0 {
		goto av
	}
	if Q != 72 {
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 1
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	cH = *(*int32)(unsafe.Add(a, uint32(am+z)))
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = base.F64_convert_i32_u(cH)
	i = am
ax:
	cK = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	J = Fn10049(m, cK, 72)
	a = m.M
	K = i + J
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = J + 16
	an = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = an
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fg
	Fn10109(m, J, an, b+976)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K))) = 1
	bc = 4680766134977298432
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bc
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = bd
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = base.F64_convert_i32_u(J)
	be = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = be
	bf = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bf
	bg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bd
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fh
	Fn8862(m, b+2512, b+960, b+944, b+928)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 1 < uint64(bh+-1) {
		goto ay
	}
	b1 = *(*float64)(unsafe.Add(a, uint32(l7)))
	b2 = float64(0)
	if base.F64_gt(b1, b2)|base.F64_lt(b1, b2) == 1 {
		goto J
	}
f:
	f = i + z
	cO = *(*int32)(unsafe.Add(a, _consts[2]))
	ah = base.F64_convert_i32_u(z)
	h = base.I32_wrap_i64(Q)
	cP = base.B2i32(h != 72)
	cQ = base.B2i32(h&-129 != 67)
	W = 0
	c = float64(0)
az:
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = c
	if h != 72 {
		goto aA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 1
	cR = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = base.F64_convert_i32_u(cR)
aB:
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	if fs != 1 {
		goto K
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	if ft != 1 {
		goto K
	}
	jW = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	jX = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	if base.F64_lt(jW, jX) != 0 {
		goto L
	}
M:
	bE = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 1 < uint64(bE+-1) {
		goto aC
	}
	cj = *(*float64)(unsafe.Add(a, uint32(l7)))
	ck = float64(0)
	if base.F64_gt(cj, ck)|base.F64_lt(cj, ck) != 1 {
		goto g
	}
d:
	ej = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ej == 0 {
		goto aD
	}
	jE = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = jH
	Fn10004(m, l0, b+624, b+608)
	a = m.M
c:
	m.G0 = b + 4736
	return
a:
	return
N:
	el = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(el)
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	kf = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = kf
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bO
	jK = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = jK
	Fn9908(m, b+4720, b+1792)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	bP = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = bP
	bQ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bQ
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = B
	bR = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bR
	bS = 4692845369720045568
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = bS
	bT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = B
	Fn9118(m, b+2368, b+1776, b+1760, b+1744, b+1728)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	jL = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = jM
	Fn10015(m, b+1712)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = g
	Fn10017(m, 42, 96824)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	cu = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cu == 0 {
		goto aF
	}
	eH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eK
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto c
E:
	er = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = eu
	Fn9886(m, b+2416, b+2048, b+2032)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	if 1 < uint64(a2+-1) {
		goto aG
	}
	bW = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	bX = float64(0)
	if base.F64_gt(bW, bX)|base.F64_lt(bW, bX) == 1 {
		goto O
	}
	goto b
ar:
	if a1 == 0 {
		goto F
	}
	ep = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = eq
	cp = Fn10003(m, b+2064)
	a = m.M
	if cp == 0 {
		goto F
	}
	goto E
O:
	ex = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = eA
	Fn9900(m, b+2656, b+2000, b+1984)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ct == 0 {
		goto aH
	}
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = eE
	Fn10004(m, l0, b+1968, b+1952)
	a = m.M
	goto c
aG:
	if a2 == 0 {
		goto b
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ew
	cr = Fn10003(m, b+2016)
	a = m.M
	if cr == 0 {
		goto b
	}
	goto O
aH:
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eG
	goto c
aF:
	eL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eM
	goto c
as:
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = 4607182418800017408
	al = 1
	goto at
G:
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = eV
	Fn9558(m, b+2592, b+1904, b+1888)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	jR = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(a6)
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = jR
	if uint32(base.I32_wrap_i64(a6)) < 3 {
		goto H
	}
	Fn10056(m, l2)
	a = m.M
	goto H
I:
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	jT = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = jT
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = a8
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = e3
	Fn9886(m, b+2384, b+1840, b+1824)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	if 1 < uint64(a9+-1) {
		goto aI
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	b0 = float64(0)
	if base.F64_gt(bZ, b0)|base.F64_lt(bZ, b0) != 1 {
		goto h
	}
	goto N
au:
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = e0
	cB = Fn10149(m, b+1872, b+1856)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	if cB != 1 {
		goto b
	}
	goto I
h:
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = base.F64_convert_i32_u(l2)
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	jU = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = jU
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ba
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = e8
	Fn9887(m, b+4720, b+1696, b+1680)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto b
aI:
	if a9 == 0 {
		goto h
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = e5
	cE = Fn10003(m, b+1808)
	a = m.M
	if cE != 0 {
		goto N
	}
	goto h
av:
	Fn9120(m, b+4720, 2)
	a = m.M
	bt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bt
	bv = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	if 1 < uint64(bv+-1) {
		goto aJ
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(l7)))
	b6 = float64(0)
	if base.F64_gt(b5, b6)|base.F64_lt(b5, b6) == 1 {
		goto P
	}
i:
	hq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = hr
	Fn9551(m, b+2448, b+1584)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	j3 = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	aG = base.I32_trunc_sat_f64_u(j3)
	D = A + aG
	dw = *(*int32)(unsafe.Add(a, uint32(D)))
	if dw != 0 {
		goto aK
	}
	ci = float64(0)
aL:
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = ci
	goto M
aw:
	fb = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fc
	Fn9872(m, b+4720, b+992)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	fd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = fe
	cJ = *(*int32)(unsafe.Add(a, _consts[1]))
	i = cJ
	goto ax
J:
	fk = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fp
	Fn9901(m, b+4720, b+896, b+880, b+864)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto f
ay:
	if bh == 0 {
		goto f
	}
	fi = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fj
	cM = Fn10003(m, b+912)
	a = m.M
	if cM == 0 {
		goto f
	}
	goto J
aA:
	fq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fr
	Fn9872(m, b+2640, b+848)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto aB
L:
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = fz
	bi = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bi
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bi
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = c
	if h != 72 {
		goto aM
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto Q
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto Q
	}
	n = base.I32_trunc_sat_f64_u(c)
aN:
	if 2147483646 < uint32(n) {
		goto R
	}
	if base.F64_ne(c, base.F64_convert_i32_u(n)) != 0 {
		goto R
	}
	cV = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(cV) <= uint32(n) {
		goto j
	}
	cW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(cW) <= uint32(n) {
		goto j
	}
	cX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	s = *(*int64)(unsafe.Add(a, uint32(i+cX+n<<3)))
	if s == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(s) {
		goto aO
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = s
k:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bk
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = fQ
	if base.I32_wrap_i64(bk) != 0 {
		goto aP
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = ah
	bl = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bl
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fR
	Fn9424(m, b+2560, b+496, n)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
aP:
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = fT
l:
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = c
	ap = *(*int32)(unsafe.Add(a, uint32(b)+2584))
	aq = base.B2i32(uint32(ap&-5) < 3) | base.B2i32(ap&-129 == 67)
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = base.F64_convert_i32_u(aq)
	if aq == 0 {
		goto aQ
	}
	if h != 72 {
		goto aR
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto S
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto S
	}
	o = base.I32_trunc_sat_f64_u(c)
aS:
	if 2147483646 < uint32(o) {
		goto T
	}
	if base.F64_ne(c, base.F64_convert_i32_u(o)) != 0 {
		goto T
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(c2) <= uint32(o) {
		goto m
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(c3) <= uint32(o) {
		goto m
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	t = *(*int64)(unsafe.Add(a, uint32(i+c4+o<<3)))
	if t == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(t) {
		goto aT
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = t
n:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bq
	gH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = gH
	if base.I32_wrap_i64(bq) != 0 {
		goto aU
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = ah
	br = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = br
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gI
	Fn9424(m, b+2480, b+176, o)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
aU:
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = gK
o:
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = gM
	bs = W
aV:
	R = *(*int32)(unsafe.Add(a, uint32(b)+2632))
	if R == 72 {
		goto aW
	}
	if R == 81 {
		goto aX
	}
	if R != 0 {
		goto aY
	}
	Fn10017(m, 42, 96824)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fx
	cT = Fn10149(m, b+832, b+816)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	if cT != -1 {
		goto M
	}
	goto L
j:
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bj
	goto k
aM:
	if h&-129 != 67 {
		goto aZ
	}
	fE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fH
	Fn9060(m, b+4720, b+560, b+544)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = fJ
	goto l
Q:
	if base.F64_gt(c, float64(0)) != 0 {
		goto a0
	}
	ao = 0
a1:
	n = ao
	goto aN
a0:
	ao = -1
	goto a1
R:
	fA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fD
	Fn9878(m, b+2576, b+528, b+512)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto l
aO:
	if s&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto k
aZ:
	fK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fN
	Fn9878(m, b+4720, b+592, b+576)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	fO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = fP
	goto l
m:
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bp
	goto n
aQ:
	if h != 72 {
		goto a2
	}
	if base.F64_gt(c, float64(-1)) == 0 {
		goto U
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto U
	}
	p = base.I32_trunc_sat_f64_u(c)
a3:
	if 2147483646 < uint32(p) {
		goto V
	}
	if base.F64_ne(c, base.F64_convert_i32_u(p)) != 0 {
		goto V
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(c8) <= uint32(p) {
		goto p
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(c9) <= uint32(p) {
		goto p
	}
	da = *(*int32)(unsafe.Add(a, uint32(f)+4))
	u = *(*int64)(unsafe.Add(a, uint32(i+da+p<<3)))
	if u == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(u) {
		goto a4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = u
q:
	bn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bn
	gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = gt
	if base.I32_wrap_i64(bn) != 0 {
		goto a5
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = ah
	bo = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bo
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gu
	Fn9424(m, b+4720, b+384, p)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = gw
a5:
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = gy
r:
	if W == 6 {
		goto a6
	}
	df = Fn10113(m, cO+4690, l2)
	a = m.M
a6:
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gA
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = k
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = k
	gD = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gG
	Fn4654(m, b+2544, b+368, l2, b+352, b+336, b+320, b+304, b+288)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	bs = 6
	goto aV
aR:
	if h&-129 != 67 {
		goto a7
	}
	fY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f1
	Fn9060(m, b+4720, b+240, b+224)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = f3
	goto o
S:
	if base.F64_gt(c, float64(0)) != 0 {
		goto a8
	}
	ar = 0
a9:
	o = ar
	goto aS
a8:
	ar = -1
	goto a9
T:
	fU = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fX
	Fn9878(m, b+2496, b+208, b+192)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto o
aT:
	if t&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto n
a7:
	f4 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = f7
	Fn9878(m, b+4720, b+272, b+256)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = f9
	goto o
p:
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bm
	goto q
a2:
	if h&-129 != 67 {
		goto ba
	}
	gg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gj
	Fn9060(m, b+4720, b+448, b+432)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	gk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = gl
	goto r
U:
	if base.F64_gt(c, float64(0)) != 0 {
		goto bb
	}
	as = 0
bc:
	p = as
	goto a3
bb:
	as = -1
	goto bc
V:
	ga = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gd
	Fn9878(m, b+4720, b+416, b+400)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = gf
	goto r
a4:
	if u&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto q
ba:
	gm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gq
	Fn9878(m, b+4720, b+480, b+464)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	gr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = gs
	goto r
s:
	W = bs
	c = base.F64_add(c, float64(1))
	goto az
aY:
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hh
	Fn9292(m, b+2528, b+64, b+48, b+32)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto s
aX:
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	if g1 != 1 {
		goto bd
	}
	jZ = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	x = jZ
be:
	if base.F64_gt(c, float64(-1)) == 0 {
		goto W
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto W
	}
	N = base.I32_trunc_sat_f64_u(c)
bf:
	if base.F64_ne(c, base.F64_convert_i32_u(N)) != 0 {
		goto X
	}
	j1 = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	av = i + base.I32_trunc_sat_f64_u(j1)
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if aw != -1 {
		aD = aw
		goto bg
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g7
	S = b + 144
	dm = 0
	dn = m.G0
	C = dn - 16
	m.G0 = C
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	j2 = *(*float64)(unsafe.Add(a, uint32(S)))
	ay = ax + base.I32_trunc_sat_f64_u(j2)
	do = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(do-dp+ax)))
	if dq&2147483647 == 2147483646 {
		aC = dm
		goto bh
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(S)+8))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(C))) = g9
	az = Fn9061(m, C)
	a = m.M
	aA = 0
	if aA < az {
		goto bi
	}
	aB = aA
bj:
	aC = aB
bh:
	m.G0 = C + 16
	aD = aC
bg:
	if uint32(aD) <= uint32(N) {
		goto X
	}
	dr = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if base.F64_lt(base.F64_abs(x), float64(9.223372036854776e+18)) == 0 {
		goto bk
	}
	aF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
bl:
	*(*uint8)(unsafe.Add(a, uint32(i+dr+N)+4)) = uint8(aF)
X:
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = hb
	goto s
aW:
	jY = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	if base.F64_gt(c, float64(-1)) == 0 {
		goto Y
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto Y
	}
	L = base.I32_trunc_sat_f64_u(c)
bm:
	if 2147483646 < uint32(L) {
		goto Z
	}
	if base.F64_ne(c, base.F64_convert_i32_u(L)) != 0 {
		goto Z
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gO
	Fn10112(m, base.I32_trunc_sat_f64_u(jY), L, b+80)
	a = m.M
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = gQ
bn:
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = g0
	goto s
Y:
	if base.F64_gt(c, float64(0)) != 0 {
		goto bo
	}
	at = 0
bp:
	L = at
	goto bm
bo:
	at = -1
	goto bp
Z:
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gW
	Fn9292(m, b+4720, b+128, b+112, b+96)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	gX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = gY
	goto bn
bd:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+2552))
	if dk != 1 {
		goto bq
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = g3
br:
	j0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	x = j0
	goto be
bq:
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g5
	Fn9062(m, b+4720, b+160)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto br
W:
	if base.F64_gt(c, float64(0)) != 0 {
		goto bs
	}
	au = 0
bt:
	N = au
	goto bf
bs:
	au = -1
	goto bt
bi:
	aB = az
	goto bj
bk:
	if 9218868437227405311 < base.I64_reinterpret_f64(x)&9223372036854775807 {
		aE = 0
		goto bu
	}
	b3 = float64(4.294967296e+09)
	ai = base.F64_copysign(base.F64_sub(x, base.F64_mul(base.F64_trunc(base.F64_mul(x, float64(2.3283064365386963e-10))), b3)), x)
	if base.F64_lt(ai, float64(0)) != 0 {
		goto bv
	}
	b4 = ai
bw:
	aE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b4))
bu:
	aF = aE
	goto bl
bv:
	b4 = base.F64_add(ai, b3)
	goto bw
P:
	hk = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = hp
	Fn9901(m, b+4720, b+1632, b+1616, b+1600)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto i
aJ:
	if bv == 0 {
		goto i
	}
	hi = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = hj
	dt = Fn10003(m, b+1648)
	a = m.M
	if dt == 0 {
		goto i
	}
	goto P
aK:
	T = A + z
	dx = *(*int32)(unsafe.Add(a, _consts[2]))
	aH = base.I32_wrap_i64(Q)
	X = 0
	g = float64(0)
bx:
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = g
	if base.F64_gt(g, float64(-1)) == 0 {
		goto aa
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto aa
	}
	q = base.I32_trunc_sat_f64_u(g)
by:
	if 2147483646 < uint32(q) {
		goto ab
	}
	if base.F64_ne(g, base.F64_convert_i32_u(q)) != 0 {
		goto ab
	}
	dy = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(dy) <= uint32(q) {
		goto t
	}
	dz = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(dz) <= uint32(q) {
		goto t
	}
	dA = *(*int32)(unsafe.Add(a, uint32(D)+4))
	v = *(*int64)(unsafe.Add(a, uint32(A+dA+q<<3)))
	if v == 0 {
		goto t
	}
	if 18444492273895866367 < uint64(v) {
		goto bz
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = v
u:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bx
	hw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = hw
	if base.I32_wrap_i64(bx) != 0 {
		goto bA
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_u(aG)
	by = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = by
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = hx
	Fn9424(m, b+4720, b+1536, q)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	hy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = hz
bA:
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = hB
bB:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = Y
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = hC
	if aH != 72 {
		goto bC
	}
	if Y != 1 {
		goto v
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	if base.F64_gt(G, float64(-1)) == 0 {
		goto ac
	}
	if base.F64_lt(G, float64(4.294967296e+09)) == 0 {
		goto ac
	}
	r = base.I32_trunc_sat_f64_u(G)
bD:
	if 2147483646 < uint32(r) {
		goto ad
	}
	if base.F64_ne(G, base.F64_convert_i32_u(r)) != 0 {
		goto ad
	}
	dD = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(dD) <= uint32(r) {
		goto w
	}
	dE = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if uint32(dE) <= uint32(r) {
		goto w
	}
	dF = *(*int32)(unsafe.Add(a, uint32(T)+4))
	w = *(*int64)(unsafe.Add(a, uint32(A+dF+r<<3)))
	if w == 0 {
		goto w
	}
	if 18444492273895866367 < uint64(w) {
		goto bE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = w
x:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bA
	hV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = hV
	if base.I32_wrap_i64(bA) != 0 {
		goto bF
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_u(z)
	bB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = bB
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = hW
	Fn9424(m, b+4720, b+1424, r)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = hY
bF:
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = h0
y:
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = h1
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = h4
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 2
	aK = base.I32_wrap_i64(Z)
	aL = base.B2i32(uint32(aK&-5) < 3) | base.B2i32(aK&-129 == 67)
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = base.F64_convert_i32_u(aL)
	if aL == 0 {
		goto bG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = b7
	bC = X
bH:
	bD = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2648)))
	dU = *(*int32)(unsafe.Add(a, uint32(b)+2632))
	if dU != 1 {
		goto bI
	}
	U = base.I32_wrap_i64(bD)
	if U == 72 {
		goto bJ
	}
	if U == 81 {
		goto bK
	}
	if U != 0 {
		goto bL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = g
	Fn10017(m, 42, 96824)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	ci = ak
	goto aL
aa:
	if base.F64_gt(g, float64(0)) != 0 {
		goto bN
	}
	aI = 0
bO:
	q = aI
	goto by
bN:
	aI = -1
	goto bO
t:
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bw
	goto u
ab:
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = hv
	Fn9290(m, b+2624, b+1568, b+1552)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto bB
bz:
	if v&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto u
w:
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = bz
	goto x
v:
	hP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = hS
	Fn9878(m, b+4720, b+1488, b+1472)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	hT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = hU
	goto y
bC:
	if aH&-129 != 67 {
		goto v
	}
	if Y != 1 {
		goto v
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = hM
	Fn9060(m, b+4720, b+1520, b+1504)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	hN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = hO
	goto y
ac:
	if base.F64_gt(G, float64(0)) != 0 {
		goto bP
	}
	aJ = 0
bQ:
	r = aJ
	goto bD
bP:
	aJ = -1
	goto bQ
ad:
	hD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = hG
	Fn9878(m, b+4720, b+1456, b+1440)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	hH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = hI
	goto y
bE:
	if w&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto x
bG:
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = b7
	h5 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = h7
	aa = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = aa
	if 1 < uint64(aa+-1) {
		goto bR
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(l7)))
	b9 = float64(0)
	if base.F64_gt(b8, b9)|base.F64_lt(b8, b9) != 1 {
		goto z
	}
ae:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ab
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = ic
	if 1 < uint64(ab+-1) {
		goto bS
	}
	ca = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	cb = float64(0)
	if base.F64_gt(ca, cb)|base.F64_lt(ca, cb) != 1 {
		goto A
	}
af:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = ac
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = ii
	if 1 < uint64(ac+-1) {
		goto bT
	}
	cc = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	cd = float64(0)
	if base.F64_gt(cc, cd)|base.F64_lt(cc, cd) != 1 {
		goto B
	}
ag:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = ad
	in = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = in
	if 1 < uint64(ad+-1) {
		goto bU
	}
	ce = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	cf = float64(0)
	if base.F64_gt(ce, cf)|base.F64_lt(ce, cf) != 1 {
		goto C
	}
ah:
	if X == 6 {
		goto bV
	}
	dS = Fn10113(m, dx+4690, l2)
	a = m.M
bV:
	is = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = it
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = l
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = iv
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = l
	iw = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = iz
	Fn4654(m, b+4720, b+1280, l2, b+1264, b+1248, b+1232, b+1216, b+1200)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	iA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = iB
	bC = 6
	goto bH
z:
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ib
	dL = Fn10129(m, b+1392, 127208, 15)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = base.F64_convert_i32_s(dL)
	goto ae
bR:
	if aa == 0 {
		goto z
	}
	h8 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = h9
	dK = Fn10003(m, b+1408)
	a = m.M
	if dK != 0 {
		goto ae
	}
	goto z
A:
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ih
	dN = Fn10129(m, b+1360, 127256, 13)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = base.F64_convert_i32_s(dN)
	goto af
bS:
	if ab == 0 {
		goto A
	}
	id = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ie
	dM = Fn10003(m, b+1376)
	a = m.M
	if dM != 0 {
		goto af
	}
	goto A
B:
	il = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = im
	dP = Fn10129(m, b+1328, 127232, 16)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = base.F64_convert_i32_s(dP)
	goto ag
bT:
	if ac == 0 {
		goto B
	}
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ik
	dO = Fn10003(m, b+1344)
	a = m.M
	if dO != 0 {
		goto ag
	}
	goto B
C:
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ir
	dR = Fn10129(m, b+1296, 207456, 5)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = base.F64_convert_i32_s(dR)
	goto ah
bU:
	if ad == 0 {
		goto C
	}
	io = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ip
	dQ = Fn10003(m, b+1312)
	a = m.M
	if dQ != 0 {
		goto ah
	}
	goto C
e:
	jh = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = ji
	ak = base.F64_add(g, float64(1))
	d7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if base.F64_lt(ak, base.F64_convert_i32_u(d7)) != 0 {
		X = bC
		g = ak
		goto bx
	}
	goto bM
bI:
	if bD == 0 {
		goto aE
	}
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = je
	Fn9292(m, b+4720, b+1184, b+1168, b+1152)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	jf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = jg
	F = b + 2496
	goto e
bL:
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = i6
	Fn9292(m, b+4720, b+1040, b+1024, b+1008)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = i8
	F = b + 2560
	goto e
bK:
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	if iQ != 1 {
		goto bW
	}
	j5 = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	y = j5
bX:
	I = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	if base.F64_gt(I, float64(-1)) == 0 {
		goto ai
	}
	if base.F64_lt(I, float64(4.294967296e+09)) == 0 {
		goto ai
	}
	P = base.I32_trunc_sat_f64_u(I)
bY:
	if base.F64_ne(I, base.F64_convert_i32_u(P)) != 0 {
		goto aj
	}
	j7 = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	aO = A + base.I32_trunc_sat_f64_u(j7)
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if aP != -1 {
		aW = aP
		goto bZ
	}
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = iW
	V = b + 1120
	dZ = 0
	d0 = m.G0
	E = d0 - 16
	m.G0 = E
	aQ = *(*int32)(unsafe.Add(a, _consts[1]))
	j8 = *(*float64)(unsafe.Add(a, uint32(V)))
	aR = aQ + base.I32_trunc_sat_f64_u(j8)
	d1 = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(d1-d2+aQ)))
	if d3&2147483647 == 2147483646 {
		aV = dZ
		goto b0
	}
	iX = *(*int64)(unsafe.Add(a, uint32(V)+8))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(E))) = iY
	aS = Fn9061(m, E)
	a = m.M
	aT = 0
	if aT < aS {
		goto b1
	}
	aU = aT
b2:
	aV = aU
b0:
	m.G0 = E + 16
	aW = aV
bZ:
	if uint32(aW) <= uint32(P) {
		goto aj
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if base.F64_lt(base.F64_abs(y), float64(9.223372036854776e+18)) == 0 {
		goto b3
	}
	aY = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(y))
b4:
	*(*uint8)(unsafe.Add(a, uint32(A+d4+P)+4)) = uint8(aY)
aj:
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = i0
	F = b + 2560
	goto e
bJ:
	j4 = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	H = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	if base.F64_gt(H, float64(-1)) == 0 {
		goto ak
	}
	if base.F64_lt(H, float64(4.294967296e+09)) == 0 {
		goto ak
	}
	O = base.I32_trunc_sat_f64_u(H)
b5:
	if 2147483646 < uint32(O) {
		goto al
	}
	if base.F64_ne(H, base.F64_convert_i32_u(O)) != 0 {
		goto al
	}
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = iD
	Fn10112(m, base.I32_trunc_sat_f64_u(j4), O, b+1056)
	a = m.M
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = iF
b6:
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = iP
	F = b + 2560
	goto e
ak:
	if base.F64_gt(H, float64(0)) != 0 {
		goto b7
	}
	aM = 0
b8:
	O = aM
	goto b5
b7:
	aM = -1
	goto b8
al:
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = iL
	Fn9292(m, b+4720, b+1104, b+1088, b+1072)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	iM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = iN
	goto b6
bW:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+2600))
	if dX != 1 {
		goto b9
	}
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = iS
ca:
	j6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	y = j6
	goto bX
b9:
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = iU
	Fn9062(m, b+4720, b+1136)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	goto ca
ai:
	if base.F64_gt(I, float64(0)) != 0 {
		goto cb
	}
	aN = 0
cc:
	P = aN
	goto bY
cb:
	aN = -1
	goto cc
b1:
	aU = aS
	goto b2
b3:
	if 9218868437227405311 < base.I64_reinterpret_f64(y)&9223372036854775807 {
		aX = 0
		goto cd
	}
	cg = float64(4.294967296e+09)
	aj = base.F64_copysign(base.F64_sub(y, base.F64_mul(base.F64_trunc(base.F64_mul(y, float64(2.3283064365386963e-10))), cg)), y)
	if base.F64_lt(aj, float64(0)) != 0 {
		goto ce
	}
	ch = aj
cf:
	aX = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ch))
cd:
	aY = aX
	goto b4
ce:
	ch = base.F64_add(aj, cg)
	goto cf
g:
	d9 = *(*int32)(unsafe.Add(a, _consts[1]))
	j = d9 + l2
	bF = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	j9 = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = j9
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bF
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = jl
	Fn9067(m, b+4720, b+784)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = ae
	bG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = ae
	if base.I32_wrap_i64(ae) != 4 {
		goto cg
	}
	bH = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = bH
	bI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bI
	Fn9085(m, b+4720, b+768)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bJ
	jm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = jm
	af = bJ
ch:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	if base.I32_wrap_i64(bL) == 4 {
		goto am
	}
	if af&4294967295 == 4 {
		goto am
	}
	if bL == 1 {
		aZ = b + 2624
		goto ci
	}
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = jo
	Fn9067(m, b+4720, b+752)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	aZ = b + 4720
ci:
	ka = *(*float64)(unsafe.Add(a, uint32(aZ)))
	if af == 1 {
		a0 = b + 2608
		goto cj
	}
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = jq
	Fn9067(m, b+2080, b+736)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	a0 = b + 2080
cj:
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 1
	kb = *(*float64)(unsafe.Add(a, uint32(a0)))
	cl = base.F64_sub(ka, kb)
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = cl
	ee = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(ee)
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = cl
an:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = 4643000109586448384
	bM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bM
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	if jw != bM {
		goto ck
	}
	kd = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	if base.F64_gt(kd, float64(250)) != 0 {
		goto ao
	}
	goto d
aC:
	if bE == 0 {
		goto g
	}
	jj = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = jk
	d8 = Fn10003(m, b+800)
	a = m.M
	if d8 != 0 {
		goto d
	}
	goto g
cg:
	bK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = 4607182418800017408
	af = bK
	goto ch
am:
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ju
	Fn9070(m, b+4720, 1, b+720, b+704)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = ag
	jv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = jv
	kc = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(ag)
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = kc
	if uint32(base.I32_wrap_i64(ag)) < 3 {
		goto an
	}
	Fn10056(m, l2)
	a = m.M
	goto an
ao:
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = base.F64_convert_i32_u(l2)
	bN = int64(*(*uint8)(unsafe.Add(a, uint32(j)+32)))
	ke = *(*float64)(unsafe.Add(a, uint32(j)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = ke
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bN
	jB = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = jD
	Fn9905(m, b+4720, b+656, b+640)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto d
ck:
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = jA
	eg = Fn10149(m, b+688, b+672)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	if eg != 1 {
		goto d
	}
	goto ao
aD:
	jI = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jJ
	goto c
}
func Fn6121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c4, b, c5, c6, c7, c8, d, e, c9, da, ay, f, db, az, dc, dd int32
	var de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt int32
	var du, dv, aa, aA, g, aB, ab, dw, dx, dy, dz, dA, dB, dC, dD, dE int32
	var ac, dF, aC, I, dG, dH, dI, aD, J, aE, aF, ad, dJ, dK, p, aG int32
	var aH, dL, dM, dN, aI, aJ, aK, aL, aM, dO, aN, aO, dP, dQ, dR, dS int32
	var dT, ae, dU, aP, K, dV, dW, aQ, L, aR, aS, af, dX, dY, q, aT int32
	var aU, dZ, d0, d1, aV, aW, aX, aY, aZ, d2, a0, a1, d3, d4, d5, d6 int32
	var d7, ag, d8, a2, N, d9, ea, a3, O, a4, a5, ah, eb, ec, r, a6 int32
	var a7, ed, ee, ef, a8, a9, ba, bb, bc, eg, bd, be, eh, ei, ej, ek int32
	var el, em, en, bf, l, eo, bg, ep, eq, er, ai, es, bh, P, et, eu int32
	var ev, bi, Q, bj, bk, aj, ew, ex, s, bl, bm, ey, ez, eA, bn, bo int32
	var bp, bq, br, eB, bs, bt, eC, eD, eE, ak, eF, bu, R, eG, eH, eI int32
	var bv, S, bw, bx, al, eJ, eK, t, by, bz, eL, eM, eN, bA, bB, bC int32
	var bD, bE, eO, bF, bG, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY int32
	var c, eZ, e0, am, e1, e2, e3, e4, e5, e6, bH, e7, e8, bI, T, e9 int64
	var fa, fb, fc, fd, fe, ff, bJ, fg, fh, fi, bK, fj, fk, fl, U, fm int64
	var fn, fo, fp, fq, fr, V, bL, bM, bN, bO, fs, an, ft, fu, fv, fw int64
	var fx, fy, fz, fA, bP, bQ, W, fB, fC, fD, fE, fF, fG, fH, fI, fJ int64
	var fK, fL, fM, ao, fN, fO, fP, bR, bS, fQ, fR, u, bT, fS, fT, fU int64
	var bU, fV, fW, fX, fY, ap, fZ, f0, f1, bV, bW, bX, f2, f3, f4, f5 int64
	var f6, f7, h, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk int64
	var gl, gm, gn, gp, bY, bZ, gq, b0, gr, gs, gt, gu, gv, b1, gw, gx int64
	var gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN int64
	var gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3 int64
	var g4, g5, g6, b2, b3, b4, g7, g8, b5, aq, b6, b7, b8, g9, ha, hb int64
	var hc, hd, b9, ca, cb, he, hf, hg, hh, cc, cd, hi, hj, hk, hl, hm int64
	var hn, ho, hp, ce, cf, hq, hr, hs, ht, cg, ch, hu, hv, ci, ar, cj int64
	var ck, cl, hw, hx, hy, hz, hA, cm, cn, co, hB, hC, hD, hE, cp, cq int64
	var hF, hG, hH, hI, hJ, hK, hL, hM, cr, cs, hN, hO, hP, hQ, ct, cu int64
	var hR, hS, hT, hU, cv, cw, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4 int64
	var h5, cx, h6, h7, h8, cy, h9, ia, ib, ic, id, ie, ig, ih, ii, ij int64
	var ik, il, im, in, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz int64
	var iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, cz int64
	var cA, cB, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, cC, iZ, i0, i1 int64
	var i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, je, jf, jg, jh int64
	var ji, jj, jk, jl, jm, jn, jo, jp, cD, cE, X, jq, jr, js, jt, ju int64
	var cF, Y, jv, jw, jx, jy, jz, jA, jB, jC, jD int64
	var cG, v, jE, jF, jG, cH, jH, jI, w, jJ, as, jK, cI, cJ, Z, cK float64
	var cL, cM, jL, jM, cN, x, jN, y, jO, jP, i, z, jQ, jR, cO, at float64
	var cP, cQ, cR, jS, A, jT, cS, n, B, jU, jV, cT, au, cU, jW, C float64
	var jX, cV, o, D, jY, jZ, cW, av, cX, j0, cY, j1, E, j2, j, F float64
	var j3, j4, cZ, aw, c0, j5, G, j6, j7, c1, j8, j9, k, H, ka, kb float64
	var c2, ax, c3, kc, kd float64
	c4 = m.G0
	b = c4 - 4576
	m.G0 = b
	if 33030144 <= uint32(b+2512) {
		goto n
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(c5-(b+2512)) < 131073 {
		goto n
	}
	Fn8678(m, b+2512)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
n:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = c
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
	eZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = e0
	Fn10157(m, b+2464, b+1880, 594824, 5438400)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	if am == 0 {
		goto o
	}
	cG = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	if am != 7 {
		goto S
	}
	if base.I32_trunc_sat_f64_u(cG) == 0 {
		goto o
	}
S:
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = am
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = cG
T:
	e3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = e6
	Fn6120(m, b+2496, l1, b+1864, b+1848)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	bH = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bH
	v = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = v
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	e = d + l1
	e7 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = e7
	jE = *(*float64)(unsafe.Add(a, uint32(e)+1592))
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = jE
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = v
	e8 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = e8
	jF = *(*float64)(unsafe.Add(a, uint32(e)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = jF
	Fn9120(m, b+2400, 2)
	a = m.M
	bI = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[26]))))
	jG = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = jG
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bI
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = T
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = bI
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = fd
	Fn9876(m, b+2368, b+1832, b+1816, b+1800, b+1784)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	fe = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ff
	Fn10157(m, b+4560, b+1768, 704848, 5438472)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bJ
	cH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = cH
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = fh
	ay = 3
	Fn9120(m, b+2320, ay)
	a = m.M
	jH = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	f = d + base.I32_trunc_sat_f64_u(jH)
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = cH
	db = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(db)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4694293357814349824
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(bJ)
	jI = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = jI
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(fi)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(ay)
	az = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	if az != 0 {
		goto U
	}
	dc = Fn10115(m, 710832)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = base.F64_convert_i32_u(dc)
	bK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bK
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = fl
	Fn9394(m, b+4560, b+1752, 2470056, b+1736)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
V:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = U
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = U
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = fr
	Fn9876(m, b+2416, b+1720, b+1704, b+1688, b+1672)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = 4696665622870753280
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = V
	df = *(*int32)(unsafe.Add(a, _consts[2]))
	w = *(*float64)(unsafe.Add(a, uint32(l4)))
	bL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	bM = bL + -1
	if 3 < uint64(bM) {
		goto f
	}
	switch base.I32_wrap_i64(bM) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto W
	}
	bN = base.I64_reinterpret_f64(w)
	if 18444492273895866367 < uint64(bN) {
		goto X
	}
	bO = bN
Y:
	an = bO
p:
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = an
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fy
	Fn9927(m, b+2480, 2, df+8610, b+1656, 0, b+1640, b+1624, 1, b+2120)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fA
	Fn9115(m, b+4560, b+1608)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bP
	Fn10116(m, b+1592)
	a = m.M
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = W
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = fC
	di = Fn9956(m, b+1576, b+1560, 0)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	if di != 0 {
		goto Z
	}
aa:
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fE
	Fn9957(m, b+4560, b+1544)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fI
	dl = Fn9958(m, b+1528)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	if dl == 0 {
		goto ab
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = fK
	Fn9477(m, b+4560, b+1512)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	fL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = fM
ab:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = ao
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = fN
	if ao == 0 {
		goto q
	}
	if ao != 7 {
		goto ac
	}
	jJ = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	if base.I32_trunc_sat_f64_u(jJ) == 0 {
		goto q
	}
ac:
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fP
	Fn10157(m, b+4560, b+1496, 130592, 5438544)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bR
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fR
	Fn10157(m, b+4560, b+1480, 3152, 5438616)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = v
	as = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	u = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	bT = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[26]))))
	jK = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[27])))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = jK
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bT
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fU
	Fn6084(m, b+4560, b+1464, b+1448)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	if 1 < uint64(bU+-1) {
		goto ad
	}
	cI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	cJ = float64(0)
	if base.F64_gt(cI, cJ)|base.F64_lt(cI, cJ) == 1 {
		goto r
	}
b:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = X
	jq = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jr
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	eR = Fn9956(m, b+120, b+104, 0)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	if eR == 0 {
		goto aa
	}
Z:
	js = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	if js != 0 {
		goto ae
	}
	kc = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	if base.I32_trunc_sat_f64_u(kc) == 0 {
		goto af
	}
ae:
	Fn10117(m)
	a = m.M
	jt = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ju
	Fn9116(m, b+4560, b+88)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
af:
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = v
	cF = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1408)))
	kd = *(*float64)(unsafe.Add(a, uint32(e)+1400))
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = kd
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	jv = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jx
	Fn9870(m, b+2448, b+72, b+56, b+40)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if eV == 0 {
		goto ag
	}
	jy = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = jB
	Fn10004(m, l0, b+24, b+8)
	a = m.M
ah:
	m.G0 = b + 4576
	return
a:
	return
o:
	Fn9120(m, b+2432, 2)
	a = m.M
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = e2
	goto T
U:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(az)
	goto V
f:
	an = bL<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(w)) | -2251799813685248
	goto p
W:
	if base.F64_ge(w, float64(0)) == 0 {
		goto ai
	}
	if base.F64_lt(w, float64(4.294967296e+09)) != 0 {
		goto f
	}
ai:
	fs = Fn9997(m, w)
	a = m.M
	an = fs
	goto p
X:
	bO = 9221120237041090560
	goto Y
aj:
	Fn10017(m, 42, 96824)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn10017(m, 42, 96824)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Fn10017(m, 42, 96824)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	if 1 < uint64(b4+-1) {
		goto am
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	cR = float64(0)
	if base.F64_gt(cQ, cR)|base.F64_lt(cQ, cR) == 1 {
		goto s
	}
t:
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hv
	d6 = Fn10129(m, b+840, 568, 5)
	a = m.M
	if d6 == 0 {
		goto an
	}
	ci = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2424)))
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+2312))
	if d7 != 1 {
		goto ao
	}
	ag = base.I32_wrap_i64(ci)
	if ag == 72 {
		goto ap
	}
	if ag == 81 {
		goto aq
	}
	if ag != 0 {
		goto ar
	}
	Fn10017(m, 42, 96824)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b1 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2392)))
	dE = *(*int32)(unsafe.Add(a, uint32(b)+2376))
	if dE != 1 {
		goto as
	}
	ac = base.I32_wrap_i64(b1)
	if ac == 72 {
		goto at
	}
	if ac == 81 {
		goto au
	}
	if ac != 0 {
		goto av
	}
	Fn10017(m, 42, 96824)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bZ
	gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = gq
	if base.I32_wrap_i64(bZ) != 0 {
		goto aw
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2072)) = base.F64_convert_i32_u(aB)
	b0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = b0
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = gr
	Fn9424(m, b+4560, b+1256, g)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = gt
aw:
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = gv
	goto d
g:
	bY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bY
	goto e
q:
	Fn10017(m, 42, 96968)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ds = base.B2i32(u == 0)
	if ds == 0 {
		goto ax
	}
	Z = float64(1)
ay:
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = Z
	cK = float64(0)
	if base.F64_gt(Z, cK)|base.F64_lt(Z, cK) != 0 {
		goto az
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fY
	dt = Fn10129(m, b+1416, 560, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = base.F64_convert_i32_s(dt)
az:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = ap
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = fZ
	if 1 < uint64(ap+-1) {
		goto aA
	}
	cL = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	cM = float64(0)
	if base.F64_gt(cL, cM)|base.F64_lt(cL, cM) == 1 {
		goto u
	}
	goto c
ad:
	if bU == 0 {
		goto b
	}
	fV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = fW
	dr = Fn10003(m, b+1432)
	a = m.M
	if dr == 0 {
		goto b
	}
	goto r
ax:
	Z = base.F64_convert_i32_u(base.B2i32(u == 7) & base.B2i32(base.I32_trunc_sat_f64_u(as) == 0))
	goto ay
u:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = v
	jL = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[31])))
	*(*float64)(unsafe.Add(a, uint32(b)+2088)) = jL
	bX = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[32]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bV
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = f2
	Fn8774(m, b+4560, b+1384, b+1368)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	jM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	if base.F64_eq(jM, float64(0)) != 0 {
		goto c
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = f6
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[32]))))
	cN = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[31])))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = base.I64_extend_i32_u(aa)
	if aa != 72 {
		goto aB
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	if f7 != 1 {
		goto h
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	if base.F64_gt(x, float64(-1)) == 0 {
		goto v
	}
	if base.F64_lt(x, float64(4.294967296e+09)) == 0 {
		goto v
	}
	g = base.I32_trunc_sat_f64_u(x)
aC:
	if 2147483646 < uint32(g) {
		goto w
	}
	if base.F64_ne(x, base.F64_convert_i32_u(g)) != 0 {
		goto w
	}
	aB = base.I32_trunc_sat_f64_u(cN)
	ab = d + aB
	dw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(dw) <= uint32(g) {
		goto g
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if uint32(dx) <= uint32(g) {
		goto g
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	h = *(*int64)(unsafe.Add(a, uint32(d+dy+g<<3)))
	if h == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(h) {
		goto aD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = h
	goto e
aA:
	if ap == 0 {
		goto c
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = f1
	du = Fn10003(m, b+1400)
	a = m.M
	if du == 0 {
		goto c
	}
	goto u
h:
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = gm
	Fn9878(m, b+4560, b+1320, b+1304)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	gn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = gp
	goto d
aB:
	if aa&127 != 67 {
		goto h
	}
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	if gc != 1 {
		goto h
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = gg
	Fn9060(m, b+4560, b+1352, b+1336)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	gh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = gi
	goto d
v:
	if base.F64_gt(x, float64(0)) != 0 {
		goto aE
	}
	aA = 0
aF:
	g = aA
	goto aC
aE:
	aA = -1
	goto aF
w:
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = gb
	Fn9878(m, b+2336, b+1288, b+1272)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto d
aD:
	if h&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto e
as:
	if b1 == 0 {
		goto aG
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = g6
	Fn9292(m, b+4560, b+1240, b+1224, b+1208)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = b2
	goto b
i:
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = g0
	goto b
av:
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = gY
	Fn9292(m, b+2256, b+1096, b+1080, b+1064)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto i
au:
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	if gI != 1 {
		goto aH
	}
	jO = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	i = jO
aI:
	z = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	if base.F64_gt(z, float64(-1)) == 0 {
		goto x
	}
	if base.F64_lt(z, float64(4.294967296e+09)) == 0 {
		goto x
	}
	J = base.I32_trunc_sat_f64_u(z)
aJ:
	if base.F64_ne(z, base.F64_convert_i32_u(J)) != 0 {
		goto y
	}
	jQ = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	aE = d + base.I32_trunc_sat_f64_u(jQ)
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if aF != -1 {
		aM = aF
		goto aK
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = gO
	ad = b + 1176
	dJ = 0
	dK = m.G0
	p = dK - 16
	m.G0 = p
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	jR = *(*float64)(unsafe.Add(a, uint32(ad)))
	aH = aG + base.I32_trunc_sat_f64_u(jR)
	dL = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(dL-dM+aG)))
	if dN&2147483647 == 2147483646 {
		aL = dJ
		goto aL
	}
	gP = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(p))) = gQ
	aI = Fn9061(m, p)
	a = m.M
	aJ = 0
	if aJ < aI {
		goto aM
	}
	aK = aJ
aN:
	aL = aK
aL:
	m.G0 = p + 16
	aM = aL
aK:
	if uint32(aM) <= uint32(J) {
		goto y
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto aO
	}
	aO = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
aP:
	*(*uint8)(unsafe.Add(a, uint32(d+dO+J)+4)) = uint8(aO)
y:
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = gS
	goto i
at:
	jN = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	y = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	if base.F64_gt(y, float64(-1)) == 0 {
		goto z
	}
	if base.F64_lt(y, float64(4.294967296e+09)) == 0 {
		goto z
	}
	I = base.I32_trunc_sat_f64_u(y)
aQ:
	if 2147483646 < uint32(I) {
		goto A
	}
	if base.F64_ne(y, base.F64_convert_i32_u(I)) != 0 {
		goto A
	}
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = gx
	Fn10112(m, base.I32_trunc_sat_f64_u(jN), I, b+1112)
	a = m.M
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = gz
aR:
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = gH
	goto i
z:
	if base.F64_gt(y, float64(0)) != 0 {
		goto aS
	}
	aC = 0
aT:
	I = aC
	goto aQ
aS:
	aC = -1
	goto aT
A:
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gF
	Fn9292(m, b+2240, b+1160, b+1144, b+1128)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto aR
aH:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+2344))
	if dH != 1 {
		goto aU
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = gK
aV:
	jP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	i = jP
	goto aI
aU:
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = gM
	Fn9062(m, b+4560, b+1192)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto aV
x:
	if base.F64_gt(z, float64(0)) != 0 {
		goto aW
	}
	aD = 0
aX:
	J = aD
	goto aJ
aW:
	aD = -1
	goto aX
aM:
	aK = aI
	goto aN
aO:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		aN = 0
		goto aY
	}
	cO = float64(4.294967296e+09)
	at = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), cO)), i)
	if base.F64_lt(at, float64(0)) != 0 {
		goto aZ
	}
	cP = at
a0:
	aN = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cP))
aY:
	aO = aN
	goto aP
aZ:
	cP = base.F64_add(at, cO)
	goto a0
aG:
	Fn10017(m, 42, 96824)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	b5 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2424)))
	dT = *(*int32)(unsafe.Add(a, uint32(b)+2312))
	if dT != 1 {
		goto a1
	}
	ae = base.I32_wrap_i64(b5)
	if ae == 72 {
		goto a2
	}
	if ae == 81 {
		goto a3
	}
	if ae != 0 {
		goto a4
	}
	Fn10017(m, 42, 96824)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	if b4 == 0 {
		goto t
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = g8
	dS = Fn10003(m, b+1048)
	a = m.M
	if dS == 0 {
		goto t
	}
	goto s
a1:
	if b5 == 0 {
		goto a5
	}
	ce = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ce
	cf = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = cf
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ht
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cf
	Fn9292(m, b+4560, b+1032, b+1016, b+1000)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = cg
	goto b
j:
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = hp
	goto b
a4:
	cc = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = cc
	cd = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cd
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hl
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cd
	Fn9292(m, b+4560, b+888, b+872, b+856)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	hm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = hn
	goto j
a3:
	ca = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ca
	cb = 2
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ca
	Fn9062(m, b+2024, b+984)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+2024))
	B = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	if base.F64_gt(B, float64(-1)) == 0 {
		goto B
	}
	if base.F64_lt(B, float64(4.294967296e+09)) == 0 {
		goto B
	}
	L = base.I32_trunc_sat_f64_u(B)
a6:
	if base.F64_ne(B, base.F64_convert_i32_u(L)) != 0 {
		goto C
	}
	jU = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	aR = d + base.I32_trunc_sat_f64_u(jU)
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if aS != -1 {
		aZ = aS
		goto a7
	}
	he = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = hf
	af = b + 968
	dX = 0
	dY = m.G0
	q = dY - 16
	m.G0 = q
	aT = *(*int32)(unsafe.Add(a, _consts[1]))
	jV = *(*float64)(unsafe.Add(a, uint32(af)))
	aU = aT + base.I32_trunc_sat_f64_u(jV)
	dZ = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(dZ-d0+aT)))
	if d1&2147483647 == 2147483646 {
		aY = dX
		goto a8
	}
	hg = *(*int64)(unsafe.Add(a, uint32(af)+8))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(q))) = hh
	aV = Fn9061(m, q)
	a = m.M
	aW = 0
	if aW < aV {
		goto a9
	}
	aX = aW
ba:
	aY = aX
a8:
	m.G0 = q + 16
	aZ = aY
a7:
	if uint32(aZ) <= uint32(L) {
		goto C
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto bb
	}
	a1 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
bc:
	*(*uint8)(unsafe.Add(a, uint32(d+d2+L)+4)) = uint8(a1)
C:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = 4607182418800017408
	goto j
a2:
	jS = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	A = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	if base.F64_gt(A, float64(-1)) == 0 {
		goto D
	}
	if base.F64_lt(A, float64(4.294967296e+09)) == 0 {
		goto D
	}
	K = base.I32_trunc_sat_f64_u(A)
bd:
	if 2147483646 < uint32(K) {
		goto E
	}
	if base.F64_ne(A, base.F64_convert_i32_u(K)) != 0 {
		goto E
	}
	aq = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = aq
	b6 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aq
	Fn10112(m, base.I32_trunc_sat_f64_u(jS), K, b+904)
	a = m.M
	b9 = aq
	cS = float64(1)
be:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = b9
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = cS
	goto j
D:
	if base.F64_gt(A, float64(0)) != 0 {
		goto bf
	}
	aP = 0
bg:
	K = aP
	goto bd
bf:
	aP = -1
	goto bg
E:
	b7 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = b7
	b8 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = b8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = hc
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = b8
	Fn9292(m, b+4560, b+952, b+936, b+920)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	hd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	jT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	b9 = hd
	cS = jT
	goto be
B:
	if base.F64_gt(B, float64(0)) != 0 {
		goto bh
	}
	aQ = 0
bi:
	L = aQ
	goto a6
bh:
	aQ = -1
	goto bi
a9:
	aX = aV
	goto ba
bb:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		a0 = 0
		goto bj
	}
	cT = float64(4.294967296e+09)
	au = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), cT)), n)
	if base.F64_lt(au, float64(0)) != 0 {
		goto bk
	}
	cU = au
bl:
	a0 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cU))
bj:
	a1 = a0
	goto bc
bk:
	cU = base.F64_add(au, cT)
	goto bl
a5:
	Fn10017(m, 42, 96824)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	if u == 0 {
		goto b
	}
	if u != 7 {
		goto bm
	}
	if base.I32_trunc_sat_f64_u(as) == 0 {
		goto b
	}
bm:
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = hS
	Fn5659(m, b+2384, l1, b+632)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hU
	Fn10157(m, b+4560, b+616, 220952, 5438688)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cv
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hW
	Fn9881(m, b+2224, b+600, b+584)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hY
	em = Fn10129(m, b+568, 149488, 6)
	a = m.M
	if em == 0 {
		goto F
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = h0
	en = Fn10129(m, b+552, 704000, 22)
	a = m.M
	if en == 0 {
		goto F
	}
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = h4
	j0 = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	bf = 2
	Fn9120(m, b+2352, bf)
	a = m.M
	cY = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	l = d + base.I32_trunc_sat_f64_u(cY)
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(h5)
	eo = 195
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(eo)
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = 4686685630703337472
	*(*float64)(unsafe.Add(a, uint32(l)+24)) = j0
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(bf)
	bg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33])))
	if bg != 0 {
		goto bn
	}
	ep = Fn10115(m, 710872)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1912)) = base.F64_convert_i32_u(ep)
	cx = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cx
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = h8
	Fn9394(m, b+4560, b+536, 2470128, b+520)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
bo:
	cy = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2392)))
	er = *(*int32)(unsafe.Add(a, uint32(b)+2376))
	if er != 1 {
		goto bp
	}
	ai = base.I32_wrap_i64(cy)
	if ai == 72 {
		goto bq
	}
	if ai == 81 {
		goto br
	}
	if ai != 0 {
		goto bs
	}
	Fn10017(m, 42, 96824)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	if ci == 0 {
		goto al
	}
	cr = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = cr
	cs = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = cs
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hQ
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cs
	Fn9292(m, b+4560, b+824, b+808, b+792)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ct
	goto b
k:
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = hM
	goto b
ar:
	cp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = cp
	cq = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cq
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hI
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cq
	Fn9292(m, b+4560, b+680, b+664, b+648)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = hK
	goto k
aq:
	cn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cn
	co = 2
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = co
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = cn
	Fn9062(m, b+2024, b+776)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+2024))
	D = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	if base.F64_gt(D, float64(-1)) == 0 {
		goto G
	}
	if base.F64_lt(D, float64(4.294967296e+09)) == 0 {
		goto G
	}
	O = base.I32_trunc_sat_f64_u(D)
bt:
	if base.F64_ne(D, base.F64_convert_i32_u(O)) != 0 {
		goto H
	}
	jY = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	a4 = d + base.I32_trunc_sat_f64_u(jY)
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if a5 != -1 {
		bc = a5
		goto bu
	}
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = hC
	ah = b + 760
	eb = 0
	ec = m.G0
	r = ec - 16
	m.G0 = r
	a6 = *(*int32)(unsafe.Add(a, _consts[1]))
	jZ = *(*float64)(unsafe.Add(a, uint32(ah)))
	a7 = a6 + base.I32_trunc_sat_f64_u(jZ)
	ed = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(ed-ee+a6)))
	if ef&2147483647 == 2147483646 {
		bb = eb
		goto bv
	}
	hD = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(r))) = hE
	a8 = Fn9061(m, r)
	a = m.M
	a9 = 0
	if a9 < a8 {
		goto bw
	}
	ba = a9
bx:
	bb = ba
bv:
	m.G0 = r + 16
	bc = bb
bu:
	if uint32(bc) <= uint32(O) {
		goto H
	}
	eg = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if base.F64_lt(base.F64_abs(o), float64(9.223372036854776e+18)) == 0 {
		goto by
	}
	be = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
bz:
	*(*uint8)(unsafe.Add(a, uint32(d+eg+O)+4)) = uint8(be)
H:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = 0
	goto k
ap:
	jW = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	C = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	if base.F64_gt(C, float64(-1)) == 0 {
		goto I
	}
	if base.F64_lt(C, float64(4.294967296e+09)) == 0 {
		goto I
	}
	N = base.I32_trunc_sat_f64_u(C)
bA:
	if 2147483646 < uint32(N) {
		goto J
	}
	if base.F64_ne(C, base.F64_convert_i32_u(N)) != 0 {
		goto J
	}
	ar = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ar
	cj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ar
	Fn10112(m, base.I32_trunc_sat_f64_u(jW), N, b+696)
	a = m.M
	cm = ar
	cV = float64(0)
bB:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = cm
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = cV
	goto k
I:
	if base.F64_gt(C, float64(0)) != 0 {
		goto bC
	}
	a2 = 0
bD:
	N = a2
	goto bA
bC:
	a2 = -1
	goto bD
J:
	ck = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ck
	cl = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = cl
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = hz
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cl
	Fn9292(m, b+4560, b+744, b+728, b+712)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	hA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	jX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	cm = hA
	cV = jX
	goto bB
G:
	if base.F64_gt(D, float64(0)) != 0 {
		goto bE
	}
	a3 = 0
bF:
	O = a3
	goto bt
bE:
	a3 = -1
	goto bF
bw:
	ba = a8
	goto bx
by:
	if 9218868437227405311 < base.I64_reinterpret_f64(o)&9223372036854775807 {
		bd = 0
		goto bG
	}
	cW = float64(4.294967296e+09)
	av = base.F64_copysign(base.F64_sub(o, base.F64_mul(base.F64_trunc(base.F64_mul(o, float64(2.3283064365386963e-10))), cW)), o)
	if base.F64_lt(av, float64(0)) != 0 {
		goto bH
	}
	cX = av
bI:
	bd = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cX))
bG:
	be = bd
	goto bz
bH:
	cX = base.F64_add(av, cW)
	goto bI
F:
	cB = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2424)))
	eE = *(*int32)(unsafe.Add(a, uint32(b)+2312))
	if eE != 1 {
		goto bJ
	}
	ak = base.I32_wrap_i64(cB)
	if ak == 72 {
		goto bK
	}
	if ak == 81 {
		goto bL
	}
	if ak != 0 {
		goto bM
	}
	Fn10017(m, 42, 96824)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(bg)
	goto bo
bp:
	if cy == 0 {
		goto ak
	}
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = iO
	Fn9292(m, b+4560, b+504, b+488, b+472)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cz
	goto b
l:
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = iI
	goto b
bs:
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iE
	Fn9292(m, b+4560, b+360, b+344, b+328)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	iF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = iG
	goto l
br:
	io = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if io == 1 {
		j = cY
		goto bN
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b)+2360))
	if eu != 1 {
		goto bO
	}
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = iq
bP:
	j2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	j = j2
bN:
	F = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	if base.F64_gt(F, float64(-1)) == 0 {
		goto K
	}
	if base.F64_lt(F, float64(4.294967296e+09)) == 0 {
		goto K
	}
	Q = base.I32_trunc_sat_f64_u(F)
bQ:
	if base.F64_ne(F, base.F64_convert_i32_u(Q)) != 0 {
		goto L
	}
	j3 = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	bj = d + base.I32_trunc_sat_f64_u(j3)
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if bk != -1 {
		br = bk
		goto bR
	}
	it = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = iu
	aj = b + 440
	ew = 0
	ex = m.G0
	s = ex - 16
	m.G0 = s
	bl = *(*int32)(unsafe.Add(a, _consts[1]))
	j4 = *(*float64)(unsafe.Add(a, uint32(aj)))
	bm = bl + base.I32_trunc_sat_f64_u(j4)
	ey = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(ey-ez+bl)))
	if eA&2147483647 == 2147483646 {
		bq = ew
		goto bS
	}
	iv = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(s))) = iw
	bn = Fn9061(m, s)
	a = m.M
	bo = 0
	if bo < bn {
		goto bT
	}
	bp = bo
bU:
	bq = bp
bS:
	m.G0 = s + 16
	br = bq
bR:
	if uint32(br) <= uint32(Q) {
		goto L
	}
	eB = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if base.F64_lt(base.F64_abs(j), float64(9.223372036854776e+18)) == 0 {
		goto bV
	}
	bt = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
bW:
	*(*uint8)(unsafe.Add(a, uint32(d+eB+Q)+4)) = uint8(bt)
L:
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = iy
	goto l
bq:
	j1 = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	E = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	if base.F64_gt(E, float64(-1)) == 0 {
		goto M
	}
	if base.F64_lt(E, float64(4.294967296e+09)) == 0 {
		goto M
	}
	P = base.I32_trunc_sat_f64_u(E)
bX:
	if 2147483646 < uint32(P) {
		goto N
	}
	if base.F64_ne(E, base.F64_convert_i32_u(P)) != 0 {
		goto N
	}
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ia
	Fn10112(m, base.I32_trunc_sat_f64_u(j1), P, b+376)
	a = m.M
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = ic
bY:
	im = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = in
	goto l
M:
	if base.F64_gt(E, float64(0)) != 0 {
		goto bZ
	}
	bh = 0
b0:
	P = bh
	goto bX
bZ:
	bh = -1
	goto b0
N:
	id = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ij
	Fn9292(m, b+4560, b+424, b+408, b+392)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	ik = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = il
	goto bY
bO:
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = is
	Fn9062(m, b+4560, b+456)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	goto bP
K:
	if base.F64_gt(F, float64(0)) != 0 {
		goto b1
	}
	bi = 0
b2:
	Q = bi
	goto bQ
b1:
	bi = -1
	goto b2
bT:
	bp = bn
	goto bU
bV:
	if 9218868437227405311 < base.I64_reinterpret_f64(j)&9223372036854775807 {
		bs = 0
		goto b3
	}
	cZ = float64(4.294967296e+09)
	aw = base.F64_copysign(base.F64_sub(j, base.F64_mul(base.F64_trunc(base.F64_mul(j, float64(2.3283064365386963e-10))), cZ)), j)
	if base.F64_lt(aw, float64(0)) != 0 {
		goto b4
	}
	c0 = aw
b5:
	bs = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c0))
b3:
	bt = bs
	goto bW
b4:
	c0 = base.F64_add(aw, cZ)
	goto b5
bJ:
	if cB == 0 {
		goto aj
	}
	jk = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = jp
	Fn9292(m, b+4560, b+312, b+296, b+280)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = cD
	goto b
m:
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = jj
	goto b
bM:
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = jf
	Fn9292(m, b+4560, b+168, b+152, b+136)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	jg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = jh
	goto m
bL:
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	if iZ != 1 {
		goto b6
	}
	j8 = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	k = j8
b7:
	H = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	if base.F64_gt(H, float64(-1)) == 0 {
		goto O
	}
	if base.F64_lt(H, float64(4.294967296e+09)) == 0 {
		goto O
	}
	S = base.I32_trunc_sat_f64_u(H)
b8:
	if base.F64_ne(H, base.F64_convert_i32_u(S)) != 0 {
		goto P
	}
	ka = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	bw = d + base.I32_trunc_sat_f64_u(ka)
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if bx != -1 {
		bE = bx
		goto b9
	}
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = i5
	al = b + 248
	eJ = 0
	eK = m.G0
	t = eK - 16
	m.G0 = t
	by = *(*int32)(unsafe.Add(a, _consts[1]))
	kb = *(*float64)(unsafe.Add(a, uint32(al)))
	bz = by + base.I32_trunc_sat_f64_u(kb)
	eL = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	eN = *(*int32)(unsafe.Add(a, uint32(eL-eM+by)))
	if eN&2147483647 == 2147483646 {
		bD = eJ
		goto ca
	}
	i6 = *(*int64)(unsafe.Add(a, uint32(al)+8))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(t))) = i7
	bA = Fn9061(m, t)
	a = m.M
	bB = 0
	if bB < bA {
		goto cb
	}
	bC = bB
cc:
	bD = bC
ca:
	m.G0 = t + 16
	bE = bD
b9:
	if uint32(bE) <= uint32(S) {
		goto P
	}
	eO = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if base.F64_lt(base.F64_abs(k), float64(9.223372036854776e+18)) == 0 {
		goto cd
	}
	bG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
ce:
	*(*uint8)(unsafe.Add(a, uint32(d+eO+S)+4)) = uint8(bG)
P:
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = i9
	goto m
bK:
	j5 = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	G = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	if base.F64_gt(G, float64(-1)) == 0 {
		goto Q
	}
	if base.F64_lt(G, float64(4.294967296e+09)) == 0 {
		goto Q
	}
	R = base.I32_trunc_sat_f64_u(G)
cf:
	if 2147483646 < uint32(R) {
		goto R
	}
	if base.F64_ne(G, base.F64_convert_i32_u(R)) != 0 {
		goto R
	}
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = iQ
	Fn10112(m, base.I32_trunc_sat_f64_u(j5), R, b+184)
	a = m.M
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	j6 = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	cC = iR
	c1 = j6
cg:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = cC
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = c1
	goto m
Q:
	if base.F64_gt(G, float64(0)) != 0 {
		goto ch
	}
	bu = 0
ci:
	R = bu
	goto cf
ch:
	bu = -1
	goto ci
R:
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = iX
	Fn9292(m, b+4560, b+232, b+216, b+200)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	iY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	j7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	cC = iY
	c1 = j7
	goto cg
b6:
	eH = *(*int32)(unsafe.Add(a, uint32(b)+2232))
	if eH != 1 {
		goto cj
	}
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = i1
ck:
	j9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	k = j9
	goto b7
cj:
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i3
	Fn9062(m, b+4560, b+264)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	goto ck
O:
	if base.F64_gt(H, float64(0)) != 0 {
		goto cl
	}
	bv = 0
cm:
	S = bv
	goto b8
cl:
	bv = -1
	goto cm
cb:
	bC = bA
	goto cc
cd:
	if 9218868437227405311 < base.I64_reinterpret_f64(k)&9223372036854775807 {
		bF = 0
		goto cn
	}
	c2 = float64(4.294967296e+09)
	ax = base.F64_copysign(base.F64_sub(k, base.F64_mul(base.F64_trunc(base.F64_mul(k, float64(2.3283064365386963e-10))), c2)), k)
	if base.F64_lt(ax, float64(0)) != 0 {
		goto co
	}
	c3 = ax
cp:
	bF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c3))
cn:
	bG = bF
	goto ce
co:
	c3 = base.F64_add(ax, c2)
	goto cp
ag:
	jC = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jD
	goto ah
}
func Fn8698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a int32
	a = m.Wasi_snapshot_preview1.Fd_read(m, l0, l1, l2, l3)
	return a & 65535
}
func Fn9223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var x, ds, b, bT, D, i, j, k, l, n, o, a6, ac, ao, aK, a7 int32
	var bU, ap, dt, y, a8, bV, A, J, du, S, bW, ad, K, a9, dv, dw int32
	var dx, bX, L, ba, dy, dz, dA, bY, w, dB, bZ, b0, dC, dD, b1, bb int32
	var bc, aq, b2, dE, dF, b3, dG, b4, dH, b5, b6, c, ar, d, f, g int32
	var e, b7, h, dI, dJ, N, b8, b9, dK, ca, aL, cb, dL, dM, dN, bd int32
	var cc, dO, cd, be, bf, aM, as, dP, s, p, q, t, r, bg, at, C int32
	var ce, bh, u, ae, dQ, dR, dS, cf, dT, dU, dV, dW, dX, dY, dZ, cg int32
	var ch, d0, ci, aN, d1, aO, aP, cj, au, ck, cl, av, bi, d2, bj, bk int32
	var d3, bl, aw, cm, bm, aQ, af, d4, d5, d6, cn, d7, d8, d9, ea, co int32
	var cp, eb, bn, bo, aR, cq, cr, ec, cs, aS, ed, aT, aU, ct, ax, cu int32
	var cv, ay, bp, ee, bq, br, ef, bs, bt, cw, eg, eh, bu, ei, ej, E int32
	var F, G, H, bv, az, aV, ek, el, cx, cy, ag, ah, ai, aj, ak, aA int32
	var cz, bw, em, en, eo, bx, ep, eq, er, es, cA, et, eu, cB, ev, by int32
	var bz, bA, aW, I, cC, ew, ex, cD, ey, ez, eA, eB, cE, eC, aX, eD int32
	var cF, cG, eE, aB, aC, aD, aE, aF, aG, eF, eG, eH, cH, cI, cJ, cK int32
	var cL, cM, bB, eI, eJ, eK, eL, cN, eM, cO, cP, bC, cQ, cR, eN, bD int32
	var eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0 int32
	var v, e1, e2, aY, cS, cT, e3, e4, e5, e6, e7, bE, O, e8, bF, P int64
	var e9, z, fa, al, cU, cV, fb, fc, cW, cX, fd, fe, ff, fg, fh, fi int64
	var fj, cY, cZ, T, c0, fk, fl, fm, c1, fn, fo, fp, fq, fr, fs, ft int64
	var fu, c2, c3, fv, fw, bG, fx, fy, fz, c4, fA, fB, fC, fD, fE, bH int64
	var U, fF, fG, fH, fI, fJ, fK, V, fL, fM, fN, fO, fP, fQ, fR, fS int64
	var c5, fT, fU, fV, bI, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, c6 int64
	var c7, f6, f7, f8, f9, c8, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj int64
	var gk, gl, gm, gn, gp, gq, gr, gs, gt, W, c9, gu, gv, aZ, gw, gx int64
	var gy, gz, gA, gB, da, db, gC, gD, dc, dd, bJ, X, gE, am, gF, gG int64
	var bK, Y, de, df, gH, gI, aH, gJ, gK, gL, gM, gN, gO, gP, gQ, gR int64
	var gS, gT, gU, gV, gW, gX, gY, dg, Z, dh, gZ, g0, g1 int64
	var g2, g3, bL, g4, di, bM, g5, dj, B, g6, g7, g8, g9, ha, hb, hc float64
	var dk, a0, hd, dl, dm, aI, aa, a1, he, a2, Q, bN, hf, hg, ab, hh float64
	var dn, aJ, do, a3, hi, a4, R, bO, bP, dp, hj, hk, bQ, hl, an, bR float64
	var dq, dr, a5, bS float64
	_, _, _, _, _ = dB, dD, dE, en, eG
	x = 0
	ds = m.G0
	b = ds - 1552
	m.G0 = b
	bT = -1
	D = x
	i = x
	j = x
	k = x
	l = x
	n = x
	o = x
	a6 = x
	ac = x
	ao = x
	aK = x
	a7 = x
	bU = x
S:
	if bT != 1 {
		goto T
	}
	c = D
	ar = a6
	d = ac
	f = ao
	g = aK
	e = a7
	b7 = bU
U:
	if b7 != 0 {
		goto V
	}
	cU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = cU
	cV = 4678298830884569088
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1528)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1536)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1540)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1544)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = e
	h = ar & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1535)) = uint8(h)
	fb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cU
	Fn9303(m, b+1472, b+680, b+664, 1460139388)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	if base.I32_wrap_i64(cW) == 6 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1528)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1536)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1540)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1544)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1535)) = uint8(h)
	Fn10017(m, 42, 58704)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
k:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(l0))) = g1
	m.G0 = b + 1552
	return
X:
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = int64(uint64(Z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(base.I32_wrap_i64(Z))
	goto d
a:
	eM = int32(m.ExcTag)
	gZ = int64(m.ExcVals[0])
	m.ExcPending = 0
	if eM == 0 {
		goto Y
	}
	m.ExcPending = 1
Z:
	return
T:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1528)) = D
	ap = a6 & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1535)) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(b)+1536)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+1540)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+1544)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = a7
	e1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = e2
	Fn8769(m, b+1264, b+808)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	aY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aY
	g2 = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	y = base.I32_trunc_sat_f64_u(g2)
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(y)
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1528)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1536)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+1540)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+1544)) = aK
	*(*uint8)(unsafe.Add(a, uint32(b)+1535)) = uint8(ap)
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = y
	a8 = 0
	bV = 4
	A = Fn10106(m, a8, bV)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aY
	cS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cS
	cT = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1528)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1536)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+1540)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+1544)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(A)
	*(*uint8)(unsafe.Add(a, uint32(b)+1535)) = uint8(ap)
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cT
	Fn10112(m, A, a8, b+792)
	a = m.M
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e4
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1528)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1536)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+1544)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = y
	*(*uint8)(unsafe.Add(a, uint32(b)+1535)) = uint8(ap)
	J = l0 + 8
	*(*int32)(unsafe.Add(a, uint32(b)+1540)) = J
	du = Fn10106(m, a8, bV)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1528)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+1540)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+1544)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(du)
	*(*uint8)(unsafe.Add(a, uint32(b)+1535)) = uint8(ap)
	S = b + 1416
	*(*int32)(unsafe.Add(a, uint32(b)+1536)) = S
	g3 = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aY
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = e5
	Fn10112(m, base.I32_trunc_sat_f64_u(g3), 1, b+776)
	a = m.M
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e7
	bW = 2
	ad = base.B2i32(l3 == bW)
	if l3 != bW {
		goto aa
	}
	bL = float64(0)
	bE = 0
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	a9 = K + y
	dv = *(*int32)(unsafe.Add(a, uint32(a9)))
	if uint32(dv) < 3 {
		w = K
		B = bL
		z = bE
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	if uint32(dw) < 3 {
		w = K
		B = bL
		z = bE
		goto b
	}
	dx = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	O = *(*int64)(unsafe.Add(a, uint32(K+dx)+16))
	if O == 0 {
		w = K
		B = bL
		z = bE
		goto b
	}
	if 18444492273895866367 < uint64(O) {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = O
	w = K
	B = base.F64_reinterpret_i64(O)
	z = 1
b:
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1528)) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+1535)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(b)+1536)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+1540)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+1544)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = y
	g6 = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = z
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fa
	Fn10112(m, base.I32_trunc_sat_f64_u(g6), 2, b+760)
	a = m.M
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1528)) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+1535)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(b)+1536)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+1540)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+1544)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = al
	Fn10112(m, A, 3, b+744)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
	dB = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[34]))
	b0 = bZ + 1
	*(*int32)(unsafe.Add(a, _consts[34])) = b0
	dC = *(*int32)(unsafe.Add(a, _consts[35]))
	if bZ < dC {
		b4 = b0
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1528)) = w
	*(*uint8)(unsafe.Add(a, uint32(b)+1535)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(b)+1536)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+1540)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+1544)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = y
	dD = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[34]))
	bb = *(*int32)(unsafe.Add(a, _consts[35]))
	if b1 <= bb {
		b2 = bb
		goto ac
	}
	bc = bb
ad:
	if bc != 0 {
		goto ae
	}
	aq = 8
af:
	if aq < b1 {
		bc = aq
		goto ad
	}
	*(*int32)(unsafe.Add(a, _consts[35])) = aq
	b2 = aq
ac:
	dE = 0
	dF = *(*int32)(unsafe.Add(a, _consts[36]))
	b3 = Fn8674(m, dF, b2*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[36])) = b3
	if b3 != 0 {
		goto ag
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	bM = float64(0)
	bF = 0
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	ba = L + y
	dy = *(*int32)(unsafe.Add(a, uint32(ba)))
	if uint32(dy) < 2 {
		w = L
		B = bM
		z = bF
		goto b
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	if uint32(dz) < 2 {
		w = L
		B = bM
		z = bF
		goto b
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	P = *(*int64)(unsafe.Add(a, uint32(L+dA)+8))
	if P == 0 {
		w = L
		B = bM
		z = bF
		goto b
	}
	if 18444492273895866367 < uint64(P) {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = P
	w = L
	B = base.F64_reinterpret_i64(P)
	z = 1
	goto b
ab:
	if O&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1508)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+1504)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+1512)) = k
		*(*int32)(unsafe.Add(a, uint32(b)+1516)) = l
		*(*int32)(unsafe.Add(a, uint32(b)+1520)) = n
		*(*int32)(unsafe.Add(a, uint32(b)+1524)) = o
		*(*int32)(unsafe.Add(a, uint32(b)+1528)) = D
		*(*uint8)(unsafe.Add(a, uint32(b)+1535)) = uint8(ad)
		*(*int32)(unsafe.Add(a, uint32(b)+1536)) = S
		*(*int32)(unsafe.Add(a, uint32(b)+1540)) = J
		*(*int32)(unsafe.Add(a, uint32(b)+1544)) = A
		*(*int32)(unsafe.Add(a, uint32(b)+1548)) = y
		bX = b + 1232
		*(*int64)(unsafe.Add(a, uint32(bX)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bX))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(O)), float64(2.251799813685248e+15))
		e8 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
		g4 = *(*float64)(unsafe.Add(a, uint32(b)+1232))
		w = K
		B = g4
		z = e8
		goto b
	}
	di = base.F64_convert_i32_u(base.I32_wrap_i64(O))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = di
	w = K
	B = di
	z = int64(uint64(O)>>43) & 255
	goto b
ah:
	if P&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1508)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+1504)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+1512)) = k
		*(*int32)(unsafe.Add(a, uint32(b)+1516)) = l
		*(*int32)(unsafe.Add(a, uint32(b)+1520)) = n
		*(*int32)(unsafe.Add(a, uint32(b)+1524)) = o
		*(*int32)(unsafe.Add(a, uint32(b)+1528)) = D
		*(*uint8)(unsafe.Add(a, uint32(b)+1535)) = uint8(ad)
		*(*int32)(unsafe.Add(a, uint32(b)+1536)) = S
		*(*int32)(unsafe.Add(a, uint32(b)+1540)) = J
		*(*int32)(unsafe.Add(a, uint32(b)+1544)) = A
		*(*int32)(unsafe.Add(a, uint32(b)+1548)) = y
		bY = b + 1216
		*(*int64)(unsafe.Add(a, uint32(bY)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bY))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(P)), float64(2.251799813685248e+15))
		e9 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
		g5 = *(*float64)(unsafe.Add(a, uint32(b)+1216))
		w = L
		B = g5
		z = e9
		goto b
	}
	dj = base.F64_convert_i32_u(base.I32_wrap_i64(P))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = dj
	w = L
	B = dj
	z = int64(uint64(P)>>43) & 255
	goto b
v:
	dH = *(*int32)(unsafe.Add(a, _consts[36]))
	b5 = dH + b4*164 + -164
	b6 = b + 828
	if b6 == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(b5))) = b6
	c = w
	ar = ad
	d = S
	f = J
	g = A
	e = y
	b7 = 0
	goto U
ag:
	dG = *(*int32)(unsafe.Add(a, _consts[34]))
	b4 = dG
	goto v
ae:
	aq = bc << 1
	goto af
ai:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bB = c + e
	eI = *(*int32)(unsafe.Add(a, uint32(bB)))
	if eI == 0 {
		goto aj
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	if eJ != 0 {
		goto ak
	}
aj:
	dg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dg
	goto d
f:
	if l3 == 3 {
		goto al
	}
	gV = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gW
	*(*int64)(unsafe.Add(a, uint32(d))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+1528)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1536)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1540)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1544)) = g
	*(*uint8)(unsafe.Add(a, uint32(b)+1535)) = uint8(h)
	if h != 0 {
		goto am
	}
	bS = float64(0)
an:
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = e
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gY
	Fn9184(m, b+896, b+8, base.I32_trunc_sat_f64_s(bS))
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
al:
	eG = 0
	eH = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = eH + -1
	cH = aB
	cI = aC
	cJ = aD
	cK = aE
	cL = aF
	cM = aG
	goto w
ao:
	gA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gB
	da = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = da
	cB = 0
	db = int64(*(*uint32)(unsafe.Add(a, uint32(f))))
	if db == 72 {
		by = cB
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1528)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1536)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1540)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1544)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1535)) = uint8(h)
	gC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = gD
	Fn9115(m, b+992, b+648)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1528)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1536)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1540)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1544)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1535)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dd
	Fn10116(m, b+632)
	a = m.M
	hj = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	by = base.I32_trunc_sat_f64_u(hj)
ap:
	bz = c + by
	hk = *(*float64)(unsafe.Add(a, uint32(l0)))
	bA = c + base.I32_trunc_sat_f64_u(hk)
	aW = cB
	I = 0
aq:
	if db != 72 {
		goto ar
	}
	cC = *(*int32)(unsafe.Add(a, uint32(bA)))
	if cC <= I {
		goto l
	}
	bQ = float64(0)
	bJ = 0
	if uint32(cC) <= uint32(I) {
		an = bQ
		am = bJ
		goto e
	}
	ew = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	if uint32(ew) <= uint32(I) {
		an = bQ
		am = bJ
		goto e
	}
	ex = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	X = *(*int64)(unsafe.Add(a, uint32(c+ex+I<<3)))
	if X == 0 {
		an = bQ
		am = bJ
		goto e
	}
	if 18444492273895866367 < uint64(X) {
		goto as
	}
	an = base.F64_reinterpret_i64(X)
	am = 1
e:
	a5 = an
	aH = am
	aX = I + 1
m:
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aH
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1528)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1536)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1540)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1544)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1535)) = uint8(h)
	gJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gP
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aH
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gR
	Fn8919(m, b+928, b+568, b+552, b+536, b+520, b+504, aW, l3)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	cF = aW + 1
	if cF < aW {
		goto at
	}
	cG = cF
au:
	aW = cG
	I = aX
	goto aq
V:
	en = 0
	eo = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = eo + -1
	gs = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = gs
	gt = *(*int64)(unsafe.Add(a, _consts[38]))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = gt
	bx = c + e
	ep = *(*int32)(unsafe.Add(a, uint32(bx)))
	if uint32(ep) < 3 {
		goto n
	}
	eq = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	if uint32(eq) <= 2 {
		goto n
	}
	er = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	W = *(*int64)(unsafe.Add(a, uint32(c+er)+16))
	if W == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(W) {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = W
o:
	gu = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gv
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1528)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1536)) = d
	et = ar & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1535)) = uint8(et)
	*(*int32)(unsafe.Add(a, uint32(b)+1540)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1544)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = e
	gw = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = aZ
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gz
	Fn9870(m, b+848, b+728, b+712, b+696)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	cH = i
	cI = j
	cJ = k
	cK = l
	cL = n
	cM = o
	goto w
W:
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cW
	g7 = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = g7
	g8 = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_eq(g8, float64(0)) != 0 {
		goto ao
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if N&-129 == 67 {
		goto x
	}
	if N < 6 {
		goto x
	}
	g9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	b8 = base.I32_trunc_sat_f64_u(g9)
	b9 = 0
	if base.B2i32(N == 7)&base.B2i32(b8 == b9) == b9 {
		goto aw
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1528)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1536)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1540)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1544)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1535)) = uint8(h)
	Fn10017(m, 42, 58744)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto k
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1528)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1536)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1540)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1544)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1535)) = uint8(h)
	ca = Fn10106(m, 0, 4)
	a = m.M
	cX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1528)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1536)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1540)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1544)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = base.F64_convert_i32_u(ca)
	*(*uint8)(unsafe.Add(a, uint32(b)+1535)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cX
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fd
	Fn10112(m, g, 3, b+488)
	a = m.M
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ff
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aL&-129 == 67 {
		goto y
	}
	if aL < 6 {
		goto y
	}
	ha = *(*float64)(unsafe.Add(a, uint32(l2)))
	cb = 0
	if base.B2i32(aL == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ha) == cb) == cb {
		goto ax
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1528)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1536)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1540)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1544)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1535)) = uint8(h)
	Fn10017(m, 42, 5040)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto k
ax:
	if aL != 33 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1528)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1536)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1540)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1544)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1535)) = uint8(h)
	fg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fh
	Fn8828(m, b+1184, b+456)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
az:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 72
	hb = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	bd = base.I32_trunc_sat_f64_u(hb)
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(bd)
	cc = c + bd
	dO = *(*int32)(unsafe.Add(a, uint32(cc)))
	if dO == 0 {
		aB = i
		aC = j
		aD = k
		aE = l
		aF = n
		aG = o
		goto f
	}
	cY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cd = base.I32_wrap_i64(cY)
	cZ = cY & 4294967295
	hc = *(*float64)(unsafe.Add(a, uint32(l2)))
	be = base.I32_trunc_sat_f64_u(hc)
	bf = 0
	aM = c + bd
	as = c + b8
	dP = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	dk = base.F64_convert_i32_u(be)
	s = i
	p = j
	q = k
	t = l
	r = n
	bg = o
	a0 = float64(0)
	at = bf
	C = bf
	ce = cc
aA:
	if at <= -1 {
		goto aB
	}
	u = bg
	ae = at
aC:
	if 2147483646 < uint32(ae) {
		goto z
	}
	if base.F64_ne(a0, base.F64_convert_i32_u(ae)) != 0 {
		goto z
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ce)))
	if uint32(dQ) <= uint32(ae) {
		goto p
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if uint32(dR) <= uint32(ae) {
		goto p
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	T = *(*int64)(unsafe.Add(a, uint32(c+dS+ae<<3)))
	if T == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(T) {
		goto aD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = T
q:
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fo
aE:
	fp = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fq
	if base.B2i32(cd&-129 == 67)|(base.B2i32(cd < 6)|base.B2i32(cZ == 7)&base.B2i32(be == bf)) == 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1528)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1536)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1540)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1544)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1535)) = uint8(h)
	Fn10017(m, 42, 58360)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	goto k
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1528)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1536)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1540)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1544)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1535)) = uint8(h)
	fi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fj
	Fn9310(m, b+1184, b+472, 3)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto az
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+1528)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1536)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1540)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1544)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1535)) = uint8(h)
	if base.F64_gt(a0, float64(0)) != 0 {
		goto aG
	}
	bh = 0
aH:
	u = bh
	ae = bh
	goto aC
aG:
	bh = -1
	goto aH
p:
	c1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c1
	goto q
z:
	c0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c0
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1528)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1536)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1540)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1544)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1535)) = uint8(h)
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c0
	Fn9290(m, l0, b+440, b+424)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto aE
aD:
	if T&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1508)) = p
		*(*int32)(unsafe.Add(a, uint32(b)+1504)) = s
		*(*int32)(unsafe.Add(a, uint32(b)+1512)) = q
		*(*int32)(unsafe.Add(a, uint32(b)+1516)) = t
		*(*int32)(unsafe.Add(a, uint32(b)+1520)) = r
		*(*int32)(unsafe.Add(a, uint32(b)+1524)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+1528)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+1536)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+1540)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+1544)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+1548)) = e
		*(*uint8)(unsafe.Add(a, uint32(b)+1535)) = uint8(h)
		cf = b + 1168
		*(*int64)(unsafe.Add(a, uint32(cf)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cf))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(T)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = int64(uint64(T)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(base.I32_wrap_i64(T))
	goto q
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1528)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1536)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1540)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1544)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1535)) = uint8(h)
	fr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fu
	Fn9305(m, b+1328, b+408, b+392)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, uint32(b)+1336))
	if dW != 0 {
		goto aI
	}
	hd = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	if base.I32_trunc_sat_f64_u(hd) == 0 {
		ag = s
		ah = p
		ai = q
		aj = t
		ak = r
		aA = C
		goto g
	}
aI:
	c2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c2
	c3 = 4659044183258955776
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1528)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1536)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1540)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1544)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1535)) = uint8(h)
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c2
	Fn9303(m, b+1136, b+376, b+360, -2091850227)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bG
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fx
	if 1 < uint64(bG+-1) {
		goto aJ
	}
	dl = *(*float64)(unsafe.Add(a, uint32(l0)))
	dm = float64(0)
	if base.F64_gt(dl, dm)|base.F64_lt(dl, dm) == 1 {
		goto A
	}
	ag = s
	ah = p
	ai = q
	aj = t
	ak = r
	aA = C
g:
	cz = at + 1
	if cz < at {
		goto aK
	}
	bw = cz
aL:
	dp = base.F64_convert_i32_s(bw)
	em = *(*int32)(unsafe.Add(a, uint32(aM)))
	if base.F64_lt(dp, base.F64_convert_i32_u(em)) != 0 {
		s = ag
		p = ah
		q = ai
		t = aj
		r = ak
		bg = u
		a0 = dp
		at = bw
		C = aA
		ce = aM
		goto aA
	}
	aB = ag
	aC = ah
	aD = ai
	aE = aj
	aF = ak
	aG = u
	goto f
A:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+1352))
	if dZ != 1 {
		goto aM
	}
	if 80 < N {
		goto aN
	}
	if N == 67 {
		goto B
	}
	if base.B2i32(N == 72) == 0 {
		goto C
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	if base.F64_gt(aI, float64(-1)) == 0 {
		goto D
	}
	if base.F64_lt(aI, float64(4.294967296e+09)) == 0 {
		goto D
	}
	aQ = r
	af = base.I32_trunc_sat_f64_u(aI)
aO:
	if 2147483646 < uint32(af) {
		goto E
	}
	if base.F64_ne(aI, base.F64_convert_i32_u(af)) != 0 {
		goto E
	}
	bN = float64(0)
	bH = 0
	d4 = *(*int32)(unsafe.Add(a, uint32(as)))
	if uint32(d4) <= uint32(af) {
		ab = bN
		V = bH
		goto c
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if uint32(d5) <= uint32(af) {
		ab = bN
		V = bH
		goto c
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	U = *(*int64)(unsafe.Add(a, uint32(c+d6+af<<3)))
	if U == 0 {
		ab = bN
		V = bH
		goto c
	}
	if 18444492273895866367 < uint64(U) {
		goto aP
	}
	ab = base.F64_reinterpret_i64(U)
	V = 1
c:
	*(*int64)(unsafe.Add(a, uint32(d))) = V
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = ab
	E = p
	F = q
	G = t
	H = aQ
h:
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = c6
	bP = base.F64_convert_i32_s(C)
	if C <= -1 {
		goto aQ
	}
	az = s
	aV = C
aR:
	if 2147483646 < uint32(aV) {
		goto F
	}
	if base.F64_ne(bP, base.F64_convert_i32_u(aV)) != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1528)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1536)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1540)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1544)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1535)) = uint8(h)
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f7
	Fn10112(m, ca, aV, b+104)
	a = m.M
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(l0))) = f9
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1528)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1536)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1540)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1544)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1535)) = uint8(h)
	gh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gr
	Fn8919(m, b+1008, b+88, b+72, b+56, b+40, b+24, C, l3)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	cx = C + 1
	if cx < C {
		goto aT
	}
	cy = cx
aU:
	ag = az
	ah = E
	ai = F
	aj = G
	ak = H
	aA = cy
	goto g
aJ:
	if bG == 0 {
		ag = s
		ah = p
		ai = q
		aj = t
		ak = r
		aA = C
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1528)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1536)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1540)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1544)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1535)) = uint8(h)
	fy = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fz
	dY = Fn10003(m, b+344)
	a = m.M
	if dY == 0 {
		ag = s
		ah = p
		ai = q
		aj = t
		ak = r
		aA = C
		goto g
	}
	goto A
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1528)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1536)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1540)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1544)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1535)) = uint8(h)
	f0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f3
	Fn9290(m, b+1056, b+328, b+312)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = f5
	E = p
	F = q
	G = t
	H = r
	goto h
C:
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1528)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1536)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1540)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1544)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1535)) = uint8(h)
	fW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fZ
	Fn9290(m, b+1408, b+184, b+168)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	E = p
	F = q
	G = t
	H = r
	goto h
aV:
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	if base.F64_gt(aJ, float64(-1)) == 0 {
		goto G
	}
	if base.F64_lt(aJ, float64(4.294967296e+09)) == 0 {
		goto G
	}
	bo = q
	aR = base.I32_trunc_sat_f64_u(aJ)
aW:
	do = float64(0)
	c5 = 0
	if base.F64_ne(aJ, base.F64_convert_i32_u(aR)) != 0 {
		bu = p
		bI = c5
		bO = do
		goto H
	}
	cq = *(*int32)(unsafe.Add(a, uint32(as)))
	if cq != -1 {
		bt = p
		cw = cq
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1528)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1536)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1540)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1544)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1535)) = uint8(h)
	fT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fU
	cr = b + 296
	a3 = float64(0)
	ec = 0
	cs = *(*int32)(unsafe.Add(a, _consts[1]))
	hi = *(*float64)(unsafe.Add(a, uint32(cr)))
	aS = cs + base.I32_trunc_sat_f64_u(hi)
	ed = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(cs+(ed-aT)+-4)))
	if aU < ec {
		R = a3
		goto i
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aS)))
	if -1 < ct {
		br = ct
		goto I
	}
	fV = *(*int64)(unsafe.Add(a, uint32(cr)+8))
	ax = base.I32_wrap_i64(fV)
	if 83 <= ax {
		goto aY
	}
	ay = 1
r:
	bp = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	if -1 < bp {
		goto aZ
	}
	if aU < aT {
		R = a3
		goto i
	}
	a4 = base.F64_floor(base.F64_div(base.F64_convert_i32_s(aU-aT), base.F64_convert_i32_u(ay)))
	if base.F64_gt(a4, float64(-2.147483649e+09)) == 0 {
		goto J
	}
	if base.F64_lt(a4, float64(2.147483648e+09)) == 0 {
		goto J
	}
	bq = base.I32_trunc_sat_f64_s(a4)
a0:
	if bq < 0 {
		R = a3
		goto i
	}
	br = bq
I:
	R = base.F64_convert_i32_u(br)
i:
	if base.F64_gt(R, float64(-2.147483649e+09)) == 0 {
		goto K
	}
	if base.F64_lt(R, float64(2.147483648e+09)) == 0 {
		goto K
	}
	bs = base.I32_trunc_sat_f64_s(R)
a1:
	bt = bs
	cw = bs
aX:
	if uint32(cw) <= uint32(aR) {
		bu = bt
		bI = c5
		bO = do
		goto H
	}
	eg = *(*int32)(unsafe.Add(a, uint32(as)+4))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(c+eg+aR)+4)))
	bu = bt
	bI = 1
	bO = base.F64_convert_i32_u(eh)
H:
	*(*int64)(unsafe.Add(a, uint32(d))) = bI
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = bO
	E = bu
	F = bo
	G = t
	H = r
	goto h
L:
	if (base.F64_lt(aa, float64(0))|base.F64_ge(aa, base.F64_convert_i32_s(cm))^-1)&base.F64_eq(base.F64_trunc(dn), aa) != 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1528)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1536)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1540)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1544)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1535)) = uint8(h)
	fN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fQ
	Fn9290(m, b+1072, b+248, b+232)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
M:
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fS
	E = p
	F = q
	G = aw
	H = r
	goto h
N:
	hh = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	dn = hh
	goto L
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1528)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1536)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1540)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1544)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1535)) = uint8(h)
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fM
	Fn9062(m, b+1488, b+264)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	goto N
D:
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1528)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1536)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1540)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1544)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1535)) = uint8(h)
	if base.F64_gt(aI, float64(0)) != 0 {
		goto a4
	}
	bm = 0
a5:
	aQ = bm
	af = bm
	goto aO
B:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	aa = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	cg = *(*int32)(unsafe.Add(a, uint32(c+be)))
	if cg != -1 {
		aw = t
		cm = cg
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1528)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1536)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1540)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1544)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1535)) = uint8(h)
	fA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fB
	ch = b + 280
	a1 = float64(0)
	d0 = 0
	ci = *(*int32)(unsafe.Add(a, _consts[1]))
	he = *(*float64)(unsafe.Add(a, uint32(ch)))
	aN = ci + base.I32_trunc_sat_f64_u(he)
	d1 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(ci+(d1-aO)+-4)))
	if aP < d0 {
		Q = a1
		goto j
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aN)))
	if -1 < cj {
		bk = cj
		goto O
	}
	fC = *(*int64)(unsafe.Add(a, uint32(ch)+8))
	au = base.I32_wrap_i64(fC)
	if 83 <= au {
		goto a7
	}
	av = 1
s:
	bi = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	if -1 < bi {
		goto a8
	}
	if aP < aO {
		Q = a1
		goto j
	}
	a2 = base.F64_floor(base.F64_div(base.F64_convert_i32_s(aP-aO), base.F64_convert_i32_u(av)))
	if base.F64_gt(a2, float64(-2.147483649e+09)) == 0 {
		goto P
	}
	if base.F64_lt(a2, float64(2.147483648e+09)) == 0 {
		goto P
	}
	bj = base.I32_trunc_sat_f64_s(a2)
a9:
	if bj < 0 {
		Q = a1
		goto j
	}
	bk = bj
O:
	Q = base.F64_convert_i32_u(bk)
j:
	if base.F64_gt(Q, float64(-2.147483649e+09)) == 0 {
		goto Q
	}
	if base.F64_lt(Q, float64(2.147483648e+09)) == 0 {
		goto Q
	}
	bl = base.I32_trunc_sat_f64_s(Q)
ba:
	aw = bl
	cm = bl
a6:
	if c4 == 1 {
		dn = aa
		goto L
	}
	if base.I32_wrap_i64(c4) != 1 {
		goto a3
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fE
	goto N
aN:
	if N == 81 {
		goto aV
	}
	if base.B2i32(N == 195) == 0 {
		goto C
	}
	goto B
a7:
	if !(85 <= uint32(au)) {
		av = 2
		goto s
	}
	if !(87 <= uint32(au)) {
		av = 4
		goto s
	}
	if au == 90 {
		goto bb
	}
	ck = 8
bc:
	if au == 89 {
		goto bd
	}
	cl = ck
be:
	av = cl
	goto s
bb:
	ck = 4
	goto bc
bd:
	cl = 2
	goto be
P:
	d2 = Fn10005(m, a2)
	a = m.M
	bj = d2
	goto a9
a8:
	if bi*av+aO <= aP {
		bk = bi
		goto O
	}
	Q = a1
	goto j
Q:
	d3 = Fn10005(m, Q)
	a = m.M
	bl = d3
	goto ba
a4:
	bm = -1
	goto a5
E:
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1528)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1536)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1540)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1544)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1535)) = uint8(h)
	fG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fJ
	Fn9290(m, b+1088, b+216, b+200)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	hg = *(*float64)(unsafe.Add(a, uint32(b)+1088))
	ab = hg
	V = fK
	goto c
aP:
	if U&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1508)) = p
		*(*int32)(unsafe.Add(a, uint32(b)+1504)) = s
		*(*int32)(unsafe.Add(a, uint32(b)+1512)) = q
		*(*int32)(unsafe.Add(a, uint32(b)+1516)) = t
		*(*int32)(unsafe.Add(a, uint32(b)+1520)) = aQ
		*(*int32)(unsafe.Add(a, uint32(b)+1524)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+1528)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+1536)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+1540)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+1544)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+1548)) = e
		*(*uint8)(unsafe.Add(a, uint32(b)+1535)) = uint8(h)
		cn = b + 1104
		*(*int64)(unsafe.Add(a, uint32(cn)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cn))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(U)), float64(2.251799813685248e+15))
		fF = *(*int64)(unsafe.Add(a, uint32(b)+1112))
		hf = *(*float64)(unsafe.Add(a, uint32(b)+1104))
		ab = hf
		V = fF
		goto c
	}
	ab = base.F64_convert_i32_u(base.I32_wrap_i64(U))
	V = int64(uint64(U)>>43) & 255
	goto c
a2:
	if cZ == 195 {
		*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 195
		ea = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(base.F64_add(aa, dk)))+4)))
		*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(ea<<3 + 704)
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1528)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1536)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1540)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1544)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1535)) = uint8(h)
	co = Fn10049(m, dP, 67)
	a = m.M
	cp = c + co
	*(*int32)(unsafe.Add(a, uint32(cp))) = 1
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(base.F64_add(base.F64_add(aa, aa), dk)))+4)))
	*(*uint16)(unsafe.Add(a, uint32(cp)+4)) = uint16(eb)
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 67
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(co)
	goto M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1528)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1536)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1540)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1544)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1535)) = uint8(h)
	if base.F64_gt(aJ, float64(0)) != 0 {
		goto bf
	}
	bn = 0
bg:
	bo = bn
	aR = bn
	goto aW
bf:
	bn = -1
	goto bg
aY:
	if !(85 <= uint32(ax)) {
		ay = 2
		goto r
	}
	if !(87 <= uint32(ax)) {
		ay = 4
		goto r
	}
	if ax == 90 {
		goto bh
	}
	cu = 8
bi:
	if ax == 89 {
		goto bj
	}
	cv = cu
bk:
	ay = cv
	goto r
bh:
	cu = 4
	goto bi
bj:
	cv = 2
	goto bk
J:
	ee = Fn10005(m, a4)
	a = m.M
	bq = ee
	goto a0
aZ:
	if bp*ay+aT <= aU {
		br = bp
		goto I
	}
	R = a3
	goto i
K:
	ef = Fn10005(m, R)
	a = m.M
	bs = ef
	goto a1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1528)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1536)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1540)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1544)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1535)) = uint8(h)
	if base.F64_gt(bP, float64(0)) != 0 {
		goto bl
	}
	bv = 0
bm:
	az = bv
	aV = bv
	goto aR
bl:
	bv = -1
	goto bm
F:
	c8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c8
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+1528)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1536)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1540)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1544)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1535)) = uint8(h)
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c8
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ge
	Fn9292(m, b+1040, b+152, b+136, b+120)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gg
	goto aS
aT:
	cy = 2147483647
	goto aU
aK:
	bw = 2147483647
	goto aL
n:
	c9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c9
	goto o
av:
	if W&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1508)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+1504)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+1512)) = k
		*(*int32)(unsafe.Add(a, uint32(b)+1516)) = l
		*(*int32)(unsafe.Add(a, uint32(b)+1520)) = n
		*(*int32)(unsafe.Add(a, uint32(b)+1524)) = o
		*(*int32)(unsafe.Add(a, uint32(b)+1528)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+1536)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+1540)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+1544)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+1548)) = e
		es = ar & 1
		*(*uint8)(unsafe.Add(a, uint32(b)+1535)) = uint8(es)
		cA = b + 880
		*(*int64)(unsafe.Add(a, uint32(cA)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cA))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(W)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = int64(uint64(W)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(base.I32_wrap_i64(W))
	goto o
l:
	gS = *(*int64)(unsafe.Add(a, uint32(d)))
	if gS != 0 {
		goto bn
	}
	if by == 0 {
		aB = i
		aC = j
		aD = k
		aE = l
		aF = n
		aG = o
		goto f
	}
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1528)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1536)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1540)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1544)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1535)) = uint8(h)
	Fn10117(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1528)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1536)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1540)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1544)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1535)) = uint8(h)
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gU
	Fn9116(m, b+912, b+584)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	aB = i
	aC = j
	aD = k
	aE = l
	aF = n
	aG = o
	goto f
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1528)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1536)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1540)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1544)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1535)) = uint8(h)
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = gG
	Fn9207(m, b+960, b+616)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+968))
	bR = *(*float64)(unsafe.Add(a, uint32(b)+960))
	ez = *(*int32)(unsafe.Add(a, uint32(bz)))
	if uint32(ez) < 3 {
		goto t
	}
	eA = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	if uint32(eA) <= 2 {
		goto t
	}
	eB = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	Y = *(*int64)(unsafe.Add(a, uint32(c+eB)+16))
	if Y == 0 {
		goto t
	}
	if 18444492273895866367 < uint64(Y) {
		goto bo
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = Y
u:
	df = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if 1 < uint64(df+-1) {
		goto bp
	}
	dq = *(*float64)(unsafe.Add(a, uint32(b)+944))
	dr = float64(0)
	if base.F64_gt(dq, dr)|base.F64_lt(dq, dr) != 1 {
		a5 = bR
		aH = bK
		aX = I
		goto m
	}
	goto l
as:
	if X&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1508)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+1504)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+1512)) = k
		*(*int32)(unsafe.Add(a, uint32(b)+1516)) = l
		*(*int32)(unsafe.Add(a, uint32(b)+1520)) = n
		*(*int32)(unsafe.Add(a, uint32(b)+1524)) = o
		*(*int32)(unsafe.Add(a, uint32(b)+1528)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+1536)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+1540)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+1544)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+1548)) = e
		*(*uint8)(unsafe.Add(a, uint32(b)+1535)) = uint8(h)
		cD = b + 976
		*(*int64)(unsafe.Add(a, uint32(cD)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cD))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(X)), float64(2.251799813685248e+15))
		gE = *(*int64)(unsafe.Add(a, uint32(b)+984))
		hl = *(*float64)(unsafe.Add(a, uint32(b)+976))
		an = hl
		am = gE
		goto e
	}
	an = base.F64_convert_i32_u(base.I32_wrap_i64(X))
	am = int64(uint64(X)>>43) & 255
	goto e
t:
	de = 0
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = de
	goto u
bo:
	if Y&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+1508)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+1504)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+1512)) = k
		*(*int32)(unsafe.Add(a, uint32(b)+1516)) = l
		*(*int32)(unsafe.Add(a, uint32(b)+1520)) = n
		*(*int32)(unsafe.Add(a, uint32(b)+1524)) = o
		*(*int32)(unsafe.Add(a, uint32(b)+1528)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+1536)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+1540)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+1544)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+1548)) = e
		*(*uint8)(unsafe.Add(a, uint32(b)+1535)) = uint8(h)
		cE = b + 944
		*(*int64)(unsafe.Add(a, uint32(cE)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cE))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(Y)), float64(2.251799813685248e+15))
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = int64(uint64(Y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(base.I32_wrap_i64(Y))
	goto u
bp:
	if df == 0 {
		a5 = bR
		aH = bK
		aX = I
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+1528)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1536)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1540)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1544)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+1535)) = uint8(h)
	gH = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = gI
	eC = Fn10003(m, b+600)
	a = m.M
	if eC != 0 {
		goto l
	}
	a5 = bR
	aH = bK
	aX = I
	goto m
at:
	cG = 2147483647
	goto au
am:
	bS = float64(3)
	goto an
ak:
	eK = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	Z = *(*int64)(unsafe.Add(a, uint32(c+eK)))
	if Z == 0 {
		dh = 0
		*(*int64)(unsafe.Add(a, uint32(b)+840)) = dh
		*(*int64)(unsafe.Add(a, uint32(b)+832)) = dh
		goto d
	}
	if !(18444492273895866367 < uint64(Z)) {
		*(*int64)(unsafe.Add(a, uint32(b)+840)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+832)) = Z
		goto d
	}
	if Z&4398046511104 == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1508)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+1516)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+1520)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+1528)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+1536)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+1540)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+1544)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+1548)) = e
	eL = ar & 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1535)) = uint8(eL)
	cN = b + 832
	*(*int64)(unsafe.Add(a, uint32(cN)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(cN))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(Z)), float64(2.251799813685248e+15))
	goto d
Y:
	cO = int32(gZ)
	m.G0 = b
	cP = *(*int32)(unsafe.Add(a, uint32(cO+4)))
	bC = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = b + 828
	cR = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	if cR == 0 {
		goto R
	}
	if cQ == 0 {
		goto R
	}
	eN = *(*int32)(unsafe.Add(a, uint32(bC)))
	if eN == cQ {
		goto bq
	}
	bD = 0
br:
	if bD != 0 {
		eO = *(*int32)(unsafe.Add(a, uint32(b)+1548))
		eP = *(*int32)(unsafe.Add(a, uint32(b)+1544))
		eQ = *(*int32)(unsafe.Add(a, uint32(b)+1540))
		eR = *(*int32)(unsafe.Add(a, uint32(b)+1536))
		eS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1535)))
		eT = *(*int32)(unsafe.Add(a, uint32(b)+1528))
		eU = *(*int32)(unsafe.Add(a, uint32(b)+1524))
		eV = *(*int32)(unsafe.Add(a, uint32(b)+1520))
		eW = *(*int32)(unsafe.Add(a, uint32(b)+1516))
		eX = *(*int32)(unsafe.Add(a, uint32(b)+1512))
		eY = *(*int32)(unsafe.Add(a, uint32(b)+1508))
		eZ = *(*int32)(unsafe.Add(a, uint32(b)+1504))
		bT = bD
		D = eT
		i = eZ
		j = eY
		k = eX
		l = eW
		n = eV
		o = eU
		a6 = eS
		ac = eR
		ao = eQ
		aK = eP
		a7 = eO
		bU = cP
		goto S
	}
	Fn66(m, bC, cP)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	bD = cR
	goto br
}

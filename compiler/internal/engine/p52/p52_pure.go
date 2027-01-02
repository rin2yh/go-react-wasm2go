package p52

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p51"
	"unsafe"
)

func Fn160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var c7, b, c8, c9, da, db, dc, dd, al, x, am, de, df, dg, dh, an int32
	var s, di, ao, dj, dk, f, t, dl, dm, dn, do, dp, N, ap, aq, k int32
	var dq, dr, ar, ds, dt, as, n, at, du, dv, dw, dx, au, av, g, dy int32
	var dz, aw, dA, dB, ax, u, dC, ay, dD, dE, az, aA, dF, dG, aB, v int32
	var dH, aC, dI, dJ, y, d, dK, aD, O, e, aE, dL, dM, dN, P, dO int32
	var dP, dQ, aF, aG, dR, dS, z, h, dT, dU, dV, dW, dX, dY, dZ, aH int32
	var Q, d0, d1, R, d2, aI, d3, S, T, aJ, U, i, aK, d4, d5, d6 int32
	var d7, d8, d9, aL, aM, ea, eb, A, B, ec, aN, aO, C, ed, V, ee int32
	var ef, D, eg, eh, aP, aQ, W, E, ei, ej, ek, el, w, aR, em, F int32
	var G, X, en, eo, ep, eq, er, es, et, eu, ev, aS, ew, ex, aT, ey int32
	var ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, aU, eJ, eK, eL, eM, eN int32
	var eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, aV, j int32
	var e2, e3, aW, e4, e5, e6, e7, aX, l, aY, aZ, e8, e9, fa, fb int32
	var c, fc, fd, fe, ff, fg, fh, fi, fj, a0, fk, fl, a1, a2, fm, fn int64
	var a3, fo, fp, fq, fr, fs, a4, ft, fu, fv, fw, a5, fx, fy, fz, a6 int64
	var fA, a7, a8, fB, fC, fD, fE, Y, fF, a9, fG, fH, fI, fJ, fK, fL int64
	var ba, fM, fN, fO, fP, fQ, bb, bc, fR, fS, fT, fU, fV, fW, fX, fY int64
	var fZ, f0, f1, f2, f3, bd, be, f4, f5, f6, bf, f7, f8, f9, ga, gb int64
	var gc, bg, gd, ge, gf, gg, gh, gi, gj, bh, gk, gl, gm, gn, gp, gq int64
	var bi, gr, gs, gt, bj, gu, gv, gw, bk, bl, gx, gy, bm, bn, o, gz int64
	var gA, p, bo, bp, gB, gC, bq, br, gD, bs, gE, gF, gG, bt, bu, gH int64
	var gI, bv, bw, bx, by, gJ, gK, gL, gM, bz, bA, bB, bC, bD, bE, Z int64
	var gN, bF, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, aa, gZ, bG int64
	var bH, g0, g1, bI, bJ, q, g2, g3, r, bK, bL, g4, g5, bM, bN, g6 int64
	var bO, g7, g8, g9, ab, ac, ha, hb, bP, bQ, bR, bS, hc, hd, he, hf int64
	var hg, hh, hi, hj, hk, bT, bU, bV, hl, bW, bX, hm, hn, ho, hp, bY int64
	var bZ, ad, hq, hr, hs, b0, b1, b2, b3, b4, b5, ht, hu, b6, hv, hw int64
	var hx, hy, hz, hA, hB, hC, H, hD, hE, hF, hG, b7, b8, hH, hI, hJ int64
	var hK, I, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, b9, hV, hW, hX int64
	var hY, hZ, h0, ae, af, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ca int64
	var cb, ib, ic, id, ie, J, ig, ih, ii, ij, ik, il, im, in, cc, cd int64
	var ce, cf, cg, ch, io, ip, ci, iq, ir, cj, is, it, iu, iv, ck, iw int64
	var ix, cl, cm, cn, co, cp, cq, iy, iz, cr, cs, ct, cu, iA, iB, iC int64
	var iD, iE, iF, cv, iG, iH, cw, iI, iJ, iK, iL, iM, iN, iO, iP, iQ int64
	var cx, iR, iS, iT, iU, iV, iW, iX, iY, iZ, cy, cz, K, i0, i1, i2 int64
	var i3, i4, i5, i6, i7, cA, cB, ag, ah, cC, cD, i8, i9, ja, jb, cE int64
	var cF, jc, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, cG, jn, jo, jp int64
	var jq, jr, js, jt, ju, jv, cH, cI, cJ, cK, jw, jx, jy, jz, jA, cL int64
	var jB, jC, jD, jE, jF, jG, jH, jI, jJ, cM, cN, jK, jL, jM, jN, cO int64
	var jO, L, jP, jQ, ai, jR, jS, cP, jT, cQ, jU, cR, jV, jW, jX, jY float64
	var aj, jZ, j0, j1, j2, cS, cT, cU, cV, j3, j4, j5, cW, cX, cY, j6 float64
	var cZ, j7, ak, c0, j8, j9, c1, c2, ka, c3, c4, c5, c6, kb, kc, kd float64
	var ke float64
	c7 = m.G0
	b = c7 - 5200
	m.G0 = b
	if 33030144 <= uint32(b+3136) {
		goto u
	}
	c8 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(c8-(b+3136)) < 131073 {
		goto u
	}
	Fn8678(m, b+3136)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
u:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = c
	fc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = fd
	Fn10157(m, b+3088, b+2208, 183536, 6170856)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = ff
	Fn10157(m, b+3072, b+2192, 111736, 6170928)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	fg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = fj
	Fn9900(m, b+3104, b+2176, b+2160)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	if a0 == 0 {
		goto v
	}
	if a0 != 7 {
		goto M
	}
	jO = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	if base.I32_trunc_sat_f64_u(jO) == 0 {
		goto v
	}
M:
	fk = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = fl
	Fn10157(m, b+5184, b+2144, 481304, 6171000)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = a1
	al = 0
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	am = Fn10106(m, al, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x+am))) = al
	fm = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = fn
	Fn10157(m, b+3056, b+2128, 430584, 6171072)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	L = base.F64_convert_i32_u(am)
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = L
	a3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = a3
	fo = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = fq
	Fn9212(m, b+5184, b+2112, b+2096)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	fr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = fs
	Fn10157(m, b+3040, b+2080, 430584, 6171144)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = L
	a4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = a4
	ft = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = fv
	Fn9212(m, b+5184, b+2064, b+2048)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = L
	an = 2
	Fn9120(m, b+3008, an)
	a = m.M
	jP = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	s = x + base.I32_trunc_sat_f64_u(jP)
	jQ = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	*(*float64)(unsafe.Add(a, uint32(s)+24)) = jQ
	fw = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*uint8)(unsafe.Add(a, uint32(s)+16)) = uint8(fw)
	di = 72
	*(*uint8)(unsafe.Add(a, uint32(s)+17)) = uint8(di)
	*(*float64)(unsafe.Add(a, uint32(s)+32)) = L
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(an)
	ao = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[4])))
	if ao != 0 {
		goto N
	}
	dj = Fn10115(m, 899552)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = base.F64_convert_i32_u(dj)
	a5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = a5
	fx = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = fz
	Fn9394(m, b+5184, b+2032, 2617440, b+2016)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	y = b + 3008
	d = x
c:
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = bj
	gu = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = gw
	bk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = bk
	bl = bk & 4294967295
	if bl == 72 {
		goto O
	}
	gx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gy
	Fn9115(m, b+5184, b+1616)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bm
	Fn10116(m, b+1600)
	a = m.M
O:
	j1 = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	aD = base.I32_trunc_sat_f64_u(j1)
	O = d + aD
	e = 0
b:
	if bl != 72 {
		goto P
	}
	aE = *(*int32)(unsafe.Add(a, uint32(O)))
	if aE <= e {
		goto d
	}
	if uint32(aE) <= uint32(e) {
		goto e
	}
	dL = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if uint32(dL) <= uint32(e) {
		goto e
	}
	dM = *(*int32)(unsafe.Add(a, uint32(O)+4))
	o = *(*int64)(unsafe.Add(a, uint32(d+dM+e<<3)))
	if o == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(o) {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = o
f:
	br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = br
	gD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = gD
	if base.I32_wrap_i64(br) != 0 {
		goto R
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = base.F64_convert_i32_u(aD)
	bs = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bs
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gE
	Fn9424(m, b+5184, b+1552, e)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = gG
R:
	z = b + 3024
	h = e + 1
g:
	bt = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bt
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = gI
	Fn10157(m, b+5184, b+1536, 481304, 6171648)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bv
	Fn10157(m, b+5184, b+1520, 139696, 6171720)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bx
	dV = Fn10129(m, b+1504, 628312, 10)
	a = m.M
	if dV == 0 {
		e = h
		goto b
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = gM
	Fn10157(m, b+5184, b+1488, 481304, 6171792)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bz
	Fn10157(m, b+5184, b+1472, 3152, 6171864)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = bB
	Fn10157(m, b+5184, b+1456, 183536, 6171936)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bD
	Fn10157(m, b+5184, b+1440, 593888, 6172008)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = Z
	gN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = gN
	cU = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	cV = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	bF = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	if bF != 1 {
		goto S
	}
	if Z != 1 {
		e = h
		goto b
	}
	if base.F64_ne(cU, cV) != 0 {
		e = h
		goto b
	}
	R = 1
w:
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	if gW != 0 {
		goto T
	}
	j3 = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	if base.I32_trunc_sat_f64_u(j3) == 0 {
		goto U
	}
T:
	Fn10117(m)
	a = m.M
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = gY
	Fn9116(m, b+5184, b+1360)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
U:
	if R != 0 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = 7
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = aa
	gZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = gZ
	bG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = bG
	aI = 0
	bH = bG & 4294967295
	if bH == 72 {
		S = aI
		goto V
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = g1
	Fn9115(m, b+5184, b+1344)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bI
	Fn10116(m, b+1328)
	a = m.M
	j4 = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	S = base.I32_trunc_sat_f64_u(j4)
V:
	T = d + S
	j5 = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	aJ = base.I32_trunc_sat_f64_u(j5)
	U = d + aJ
	i = aI
W:
	if bH != 72 {
		goto X
	}
	aK = *(*int32)(unsafe.Add(a, uint32(U)))
	if aK <= i {
		goto h
	}
	if uint32(aK) <= uint32(i) {
		goto i
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if uint32(d4) <= uint32(i) {
		goto i
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	q = *(*int64)(unsafe.Add(a, uint32(d+d5+i<<3)))
	if q == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(q) {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = q
j:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = bN
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = g6
	if base.I32_wrap_i64(bN) != 0 {
		goto Z
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = base.F64_convert_i32_u(aJ)
	bO = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bO
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = g7
	Fn9424(m, b+5184, b+1280, i)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = g9
Z:
	A = b + 3024
	B = i + 1
k:
	ab = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = ab
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = hb
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ab
	Fn159(m, b+2864, b+1264, b+1248)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	cY = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	if bP != 1 {
		goto aa
	}
	if base.F64_ne(cY, float64(0)) != 0 {
		goto l
	}
	V = 1
y:
	he = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	if he != 0 {
		goto ab
	}
	if S == 0 {
		goto ac
	}
ab:
	Fn10117(m)
	a = m.M
	hf = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = hg
	Fn9116(m, b+5184, b+1200)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
ac:
	if V != 0 {
		goto x
	}
	hh = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = hk
	Fn10157(m, b+5184, b+1184, 593312, 6175392)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = 37
	cZ = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = bU
	D = d + l1
	bV = int64(*(*uint8)(unsafe.Add(a, uint32(D)+1104)))
	j7 = *(*float64)(unsafe.Add(a, uint32(D)+1096))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = j7
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bV
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = hl
	Fn10157(m, b+5184, b+1168, 465008, 6175464)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = bW
	eh = 3
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(aP<<1)+uint32(_consts[6]))))
	W = aP * 12
	E = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[7])))
	ei = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[8])))
	if uint32(ei) <= uint32(E) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[7]))) = E + aQ
	ej = *(*int32)(unsafe.Add(a, _consts[9]))
	ek = 72
	*(*uint8)(unsafe.Add(a, uint32(ej+int32(uint32(E)>>4)))) = uint8(ek)
	w = E
ae:
	aR = 0
	em = *(*int32)(unsafe.Add(a, _consts[3]))
	F = em + w
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = eh
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = w + 16
	*(*int32)(unsafe.Add(a, uint32(F))) = aR
	G = d + w
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = -536561673454640
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = -536561673454768
	*(*int32)(unsafe.Add(a, uint32(G))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = 37
	X = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[10]))))
	ak = *(*float64)(unsafe.Add(a, uint32(D)+uint32(_consts[11])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.I64_extend_i32_u(X) & 255
	if 1 < uint32((X+-1)&255) {
		goto af
	}
	c0 = float64(0)
	if base.F64_gt(ak, c0)|base.F64_lt(ak, c0) != 1 {
		goto m
	}
z:
	ht = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = hu
	Fn156(m, b+5184, b+1040)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = b6
	hv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = hv
	if b6&4294967167 != 67 {
		goto ag
	}
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = hx
ah:
	hA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = hC
	H = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = H
	if H == 0 {
		goto A
	}
	j9 = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	aS = base.I32_trunc_sat_f64_u(j9)
	if H != 7 {
		goto ai
	}
	if aS == 0 {
		goto A
	}
ai:
	ew = *(*int32)(unsafe.Add(a, _consts[12]))
	ex = Fn10113(m, ew+8405, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = base.F64_convert_i32_u(ex)
	aT = base.I32_wrap_i64(H)
	if aT == 81 {
		goto aj
	}
	if aT != 72 {
		goto ak
	}
	ey = *(*int32)(unsafe.Add(a, uint32(d+aS)+12))
	if ey == 0 {
		goto al
	}
	hD = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hG
	Fn10157(m, b+2800, b+864, 97256, 6176832)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = b8
	hH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	hI = *(*int64)(unsafe.Add(a, uint32(l5)))
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hK
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hI
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hH
	Fn9870(m, b+2832, b+848, b+832, b+816)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
am:
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = hS
B:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+2856))
	if aU == 81 {
		goto an
	}
	if aU != 72 {
		goto ao
	}
	ka = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	eJ = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(ka))+12))
	if eJ == 0 {
		goto ap
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cc
	Fn10157(m, b+2784, b+560, 97264, 6176976)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	ce = 4687098222441660416
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = ce
	cf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cg
	io = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ip
	Fn9870(m, b+2816, b+544, b+528, b+512)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
aq:
	is = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = it
C:
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	if iK&4294967167 != 67 {
		goto ar
	}
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = iM
as:
	iP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = iQ
	cx = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	if 1 < uint64(cx+-1) {
		goto at
	}
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	c6 = float64(0)
	if base.F64_gt(c5, c6)|base.F64_lt(c5, c6) == 1 {
		goto D
	}
E:
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = 4695982276394090496
au:
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	if iV&4294967167 != 67 {
		goto av
	}
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = iX
aw:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = cz
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = 4695979939931881472
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = i1
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = 4695980420968218624
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = i3
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = 4695980833285079040
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = 0
	Fn10143(m, b+5184, 7, b+2288)
	a = m.M
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = i5
ax:
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = i7
	Fn10112(m, w, 2, b+336)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = base.F64_convert_i32_u(w)
	eX = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if eX == 0 {
		goto ay
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cA
	Fn10157(m, b+5184, b+320, 97264, 6177120)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = ag
	cC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = cC
	cD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ag
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i9
	Fn9870(m, b+5184, b+304, b+288, b+272)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	ja = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = jb
az:
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = jh
	Fn9918(m, b+5184, b+224)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	ji = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = jj
	aV = 4
	Fn9120(m, b+5184, aV)
	a = m.M
	jk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = jl
	kb = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	j = d + base.I32_trunc_sat_f64_u(kb)
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4695977053713858560
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4694395200078872576
	e2 = 50115
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(e2)
	kc = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = kc
	jm = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(jm)
	e3 = 7
	*(*uint8)(unsafe.Add(a, uint32(j)+19)) = uint8(e3)
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = 0
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aV)
	aW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[13])))
	if aW != 0 {
		goto aA
	}
	e4 = Fn10115(m, 900528)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_convert_i32_u(e4)
	cG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cG
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = jp
	Fn9394(m, b+5184, b+208, 2617872, b+192)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
aB:
	jq = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = jv
	Fn9870(m, b+5184, b+176, b+160, b+144)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cH
	Fn10157(m, b+5184, b+128, 593496, 6177192)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = cJ
	jw = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = jx
	aX = 3
	Fn9120(m, b+5184, aX)
	a = m.M
	jy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = jz
	kd = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	l = d + base.I32_trunc_sat_f64_u(kd)
	aY = 195
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(aY)
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4688354277037441024
	ke = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = ke
	jA = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(jA)
	*(*uint8)(unsafe.Add(a, uint32(l)+18)) = uint8(aY)
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = 4695983101027811328
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aX)
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[14])))
	if aZ != 0 {
		goto aC
	}
	e8 = Fn10115(m, 900632)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = base.F64_convert_i32_u(e8)
	cL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cL
	jB = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jD
	Fn9394(m, b+5184, b+112, 2617944, b+96)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
aD:
	jE = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jJ
	Fn9870(m, b+5184, b+80, b+64, b+48)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = cN
	jK = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jN
	*(*int64)(unsafe.Add(a, uint32(b))) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cM
	Fn9870(m, b+5184, b+32, b+16, b)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
x:
	cO = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cO
	*(*int64)(unsafe.Add(a, uint32(l0))) = cO
	m.G0 = b + 5200
	return
a:
	return
v:
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 37
	ai = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = ai
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	t = f + l1
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(t)+1120)))
	jR = *(*float64)(unsafe.Add(a, uint32(t)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = jR
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = a6
	fA = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = fA
	Fn10157(m, b+5184, b+2000, 487464, 6171216)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = a7
	fB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = fC
	Fn10157(m, b+3024, b+1984, 183536, 6171288)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = fE
	Fn10157(m, b+5184, b+1968, 368, 6171360)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = Y
	fF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = fF
	if Y == 0 {
		goto aE
	}
	if Y != 7 {
		goto F
	}
	jS = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	if base.I32_trunc_sat_f64_u(jS) != 0 {
		goto F
	}
aE:
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = a9
aF:
	fK = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = fL
	dp = Fn10129(m, b+1936, 469880, 5)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = base.F64_convert_i32_s(dp)
	N = Fn10106(m, 0, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = ai
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[15]))))
	cP = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[16])))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = base.I64_extend_i32_u(ap) & 255
	aq = 3
	Fn9120(m, b+2928, aq)
	a = m.M
	jT = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	k = f + base.I32_trunc_sat_f64_u(jT)
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(ap)
	dq = 195
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(dq)
	dr = 7
	*(*uint8)(unsafe.Add(a, uint32(k)+18)) = uint8(dr)
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = cP
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[17])))
	if ar != 0 {
		goto aG
	}
	ds = Fn10115(m, 899664)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = base.F64_convert_i32_u(ds)
	ba = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ba
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = fO
	Fn9394(m, b+5184, b+1920, 2617512, b+1904)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
aH:
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fQ
	Fn10112(m, N, 0, b+1888)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+N))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 72
	cQ = base.F64_convert_i32_u(N)
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = cQ
	as = 4
	Fn9120(m, b+2896, as)
	a = m.M
	jU = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	n = f + base.I32_trunc_sat_f64_u(jU)
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 122161091
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = bb
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = 4695974579812696064
	*(*float64)(unsafe.Add(a, uint32(n)+40)) = cQ
	*(*int64)(unsafe.Add(a, uint32(n)+48)) = bb
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(as)
	at = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[18])))
	if at != 0 {
		goto aI
	}
	du = Fn10115(m, 899704)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = base.F64_convert_i32_u(du)
	bc = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bc
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fT
	Fn9394(m, b+5184, b+1872, 2617584, b+1856)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
aJ:
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = f1
	Fn9876(m, b+5184, b+1840, b+1824, b+1808, b+1792)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = f3
	Fn10157(m, b+5184, b+1776, 183536, 6171504)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = be
	au = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[15]))))
	cR = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[16])))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = base.I64_extend_i32_u(au) & 255
	av = 5
	Fn9120(m, b+5184, av)
	a = m.M
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = f5
	jV = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	g = f + base.I32_trunc_sat_f64_u(jV)
	dy = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(dy)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4681760093488807936
	jW = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = jW
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(f6)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(au)
	dz = 707
	*(*uint16)(unsafe.Add(a, uint32(g)+19)) = uint16(dz)
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = cR
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = 4691818425859702784
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = 0
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(av)
	aw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[19])))
	if aw != 0 {
		goto aK
	}
	dA = Fn10115(m, 899752)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = base.F64_convert_i32_u(dA)
	bf = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bf
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = f9
	Fn9394(m, b+5184, b+1760, 2617656, b+1744)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
aL:
	ga = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = gb
	ax = 2
	Fn9120(m, b+2992, ax)
	a = m.M
	jX = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	u = f + base.I32_trunc_sat_f64_u(jX)
	dC = 195
	*(*uint8)(unsafe.Add(a, uint32(u)+16)) = uint8(dC)
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = 4693644371076055040
	jY = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	*(*float64)(unsafe.Add(a, uint32(u)+32)) = jY
	gc = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*uint8)(unsafe.Add(a, uint32(u)+17)) = uint8(gc)
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(ax)
	ay = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[20])))
	if ay != 0 {
		goto aM
	}
	dD = Fn10115(m, 899808)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = base.F64_convert_i32_u(dD)
	bg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bg
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gf
	Fn9394(m, b+5184, b+1728, 2617728, b+1712)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
aN:
	gg = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = gh
	az = 0
	aA = Fn10106(m, az, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+aA))) = az
	gi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gj
	Fn10157(m, b+2960, b+1696, 430584, 6171576)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	aj = base.F64_convert_i32_u(aA)
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = aj
	bh = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bh
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gm
	Fn9212(m, b+5184, b+1680, b+1664)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = aj
	aB = 2
	Fn9120(m, b+5184, aB)
	a = m.M
	gn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = gp
	jZ = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	v = f + base.I32_trunc_sat_f64_u(jZ)
	j0 = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	*(*float64)(unsafe.Add(a, uint32(v)+24)) = j0
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*uint8)(unsafe.Add(a, uint32(v)+16)) = uint8(gq)
	dH = 72
	*(*uint8)(unsafe.Add(a, uint32(v)+17)) = uint8(dH)
	*(*float64)(unsafe.Add(a, uint32(v)+32)) = aj
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(aB)
	aC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[21])))
	if aC != 0 {
		goto aO
	}
	dI = Fn10115(m, 899840)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = base.F64_convert_i32_u(dI)
	bi = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bi
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = gt
	Fn9394(m, b+5184, b+1648, 2617800, b+1632)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	y = b + 2928
	d = f
	goto c
N:
	*(*uint16)(unsafe.Add(a, uint32(s)+6)) = uint16(ao)
	y = b + 3008
	d = x
	goto c
F:
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = fH
	Fn10157(m, b+2976, b+1952, 139696, 6171432)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = fJ
	goto aF
aG:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(ar)
	goto aH
aI:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(at)
	goto aJ
aK:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(aw)
	goto aL
aM:
	*(*uint16)(unsafe.Add(a, uint32(u)+6)) = uint16(ay)
	goto aN
aO:
	*(*uint16)(unsafe.Add(a, uint32(v)+6)) = uint16(aC)
	y = b + 2928
	d = f
	goto c
d:
	R = 0
	goto w
aP:
	R = 1
	goto w
e:
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = bq
	goto f
P:
	gz = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = gA
	Fn9207(m, b+2944, b+1584)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	j2 = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	P = d + base.I32_trunc_sat_f64_u(j2)
	dO = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(dO) < 3 {
		goto n
	}
	dP = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if uint32(dP) <= 2 {
		goto n
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	p = *(*int64)(unsafe.Add(a, uint32(d+dQ)+16))
	if p == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(p) {
		goto aQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = p
o:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	if 1 < uint64(bp+-1) {
		goto aR
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	cT = float64(0)
	if base.F64_gt(cS, cT)|base.F64_lt(cS, cT) == 1 {
		goto d
	}
	z = b + 2944
	h = e
	goto g
Q:
	if o&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto f
n:
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = bo
	goto o
aQ:
	if p&4398046511104 != 0 {
		aF = b + 2576
		*(*int64)(unsafe.Add(a, uint32(aF)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto o
aR:
	aG = b + 2944
	if bp == 0 {
		z = aG
		h = e
		goto g
	}
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = gC
	dR = Fn10003(m, b+1568)
	a = m.M
	if dR != 0 {
		goto d
	}
	z = aG
	h = e
	goto g
S:
	aH = base.I32_wrap_i64(Z)
	Q = base.I32_wrap_i64(bF)
	if Q&-129 != 67 {
		goto aS
	}
	if aH&-129 == 67 {
		goto aT
	}
aS:
	if Q != aH {
		e = h
		goto b
	}
	if Q != 4 {
		goto aU
	}
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = gR
	d0 = Fn10146(m, b+1424, b+1408)
	a = m.M
	if d0 != 0 {
		e = h
		goto b
	}
G:
	goto aP
aT:
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = gV
	d1 = Fn10130(m, b+1392, b+1376)
	a = m.M
	if d1 == 0 {
		e = h
		goto b
	}
	goto G
aU:
	if base.I32_trunc_sat_f64_u(cU) != base.I32_trunc_sat_f64_u(cV) {
		e = h
		goto b
	}
	goto G
h:
	V = 0
	goto y
i:
	bM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = bM
	goto j
X:
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = g3
	Fn9207(m, b+2912, b+1312)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(d7) < 3 {
		goto p
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if uint32(d8) <= 2 {
		goto p
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	r = *(*int64)(unsafe.Add(a, uint32(d+d9)+16))
	if r == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(r) {
		goto aV
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = r
q:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	if 1 < uint64(bL+-1) {
		goto aW
	}
	cW = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	cX = float64(0)
	if base.F64_gt(cW, cX)|base.F64_lt(cW, cX) == 1 {
		goto h
	}
	A = b + 2912
	B = i
	goto k
Y:
	if q&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto j
p:
	bK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = bK
	goto q
aV:
	if r&4398046511104 != 0 {
		aL = b + 2544
		*(*int64)(unsafe.Add(a, uint32(aL)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aL))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto q
aW:
	aM = b + 2912
	if bL == 0 {
		A = aM
		B = i
		goto k
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = g5
	ea = Fn10003(m, b+1296)
	a = m.M
	if ea != 0 {
		goto h
	}
	A = aM
	B = i
	goto k
l:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	if bQ == 0 {
		goto aX
	}
	aO = b + 2880
	if bQ != 7 {
		C = aO
		goto H
	}
	j6 = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	if base.I32_trunc_sat_f64_u(j6) != 0 {
		C = aO
		goto H
	}
aX:
	C = b + 2864
H:
	bR = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bR
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = hd
	Fn157(m, b+2880, b+1232, b+1216)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	i = B
	goto W
aa:
	aN = 1
	if base.I32_wrap_i64(bP) != aN {
		goto l
	}
	if base.I32_trunc_sat_f64_u(cY) == 0 {
		V = aN
		goto y
	}
	goto l
ad:
	el = Fn10019(m, aQ, 72)
	a = m.M
	w = el
	goto ae
I:
	im = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = in
	goto B
r:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = J
	ig = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ij
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = J
	Fn9106(m, b+5184, b+912, b+896, b+880)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	ik = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = il
	goto I
A:
	Fn10017(m, 42, 97192)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = 0
	goto ax
m:
	ho = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = hp
	Fn10157(m, b+5184, b+1136, 183536, 6175536)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bY
	Fn10157(m, b+5184, b+1120, 368, 6175608)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = ad
	hq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = hq
	if ad == 0 {
		goto s
	}
	if ad != 7 {
		goto aY
	}
	j8 = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	if base.I32_trunc_sat_f64_u(j8) == 0 {
		goto s
	}
aY:
	hr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = hs
	Fn10157(m, b+5184, b+1104, 183536, 6175680)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = b0
	Fn10157(m, b+5184, b+1088, 368, 6175752)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = b2
	Fn10157(m, b+5184, b+1072, 139696, 6175824)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = b4
	et = Fn10129(m, b+1056, 469880, 5)
	a = m.M
	if et == 0 {
		goto s
	}
	goto z
af:
	if X&255 == 0 {
		goto m
	}
	hm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = hn
	en = Fn10003(m, b+1152)
	a = m.M
	if en != 0 {
		goto z
	}
	goto m
ag:
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = hz
	Fn9072(m, b+5184, b+1024)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	goto ah
ak:
	h7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ia
	Fn10157(m, b+2768, b+752, 97256, 6328536)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cb
	ib = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	ic = *(*int64)(unsafe.Add(a, uint32(l5)))
	id = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ie
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ic
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ib
	Fn9870(m, b+2848, b+736, b+720, b+704)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto B
aj:
	hT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = hU
	Fn8778(m, b+2512, b+1008)
	a = m.M
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	if 1 < uint64(b9+-1) {
		goto aZ
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+2512))
	c2 = float64(0)
	if base.F64_gt(c1, c2)|base.F64_lt(c1, c2) == 1 {
		goto J
	}
	goto r
al:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = I
	hL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hO
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = I
	Fn8733(m, b+5184, b+800, b+784, b+768)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	hP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = hQ
	goto am
J:
	hX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = h0
	Fn10157(m, b+5184, b+976, 97256, 6176904)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ae
	h1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = h4
	Fn9870(m, b+5184, b+960, b+944, b+928)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = h6
	goto I
aZ:
	if b9 == 0 {
		goto r
	}
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = hW
	eC = Fn10003(m, b+992)
	a = m.M
	if eC == 0 {
		goto r
	}
	goto J
K:
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = iJ
	goto C
t:
	cv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = cv
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = iH
	cw = 4687098222441660416
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cv
	Fn9179(m, b+2816, b+592, b+576)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	goto K
ao:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cr
	Fn10157(m, b+2752, b+464, 97264, 6328608)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	ct = 4687098222441660416
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = ct
	cu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cu
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = iD
	Fn9870(m, b+5184, b+448, b+432, b+416)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	iE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = iF
	goto C
an:
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = iv
	Fn8778(m, b+2448, b+688)
	a = m.M
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	if 1 < uint64(ck+-1) {
		goto a0
	}
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	c4 = float64(0)
	if base.F64_gt(c3, c4)|base.F64_lt(c3, c4) == 1 {
		goto L
	}
	goto t
ap:
	ci = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = ci
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ir
	cj = 4687098222441660416
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ci
	Fn9192(m, b+2816, b+496, b+480)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	goto aq
L:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cl
	Fn10157(m, b+2784, b+656, 97264, 6177048)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	cn = 4687098222441660416
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = cn
	co = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cp
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = iz
	Fn9870(m, b+2816, b+640, b+624, b+608)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	goto K
a0:
	if ck == 0 {
		goto t
	}
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ix
	eN = Fn10003(m, b+672)
	a = m.M
	if eN == 0 {
		goto t
	}
	goto L
ar:
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = iO
	Fn9072(m, b+5184, b+400)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	goto as
D:
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = iU
	Fn158(m, b+2800, b+368)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	goto au
at:
	if cx == 0 {
		goto E
	}
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = iS
	eU = Fn10003(m, b+384)
	a = m.M
	if eU == 0 {
		goto E
	}
	goto D
av:
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = iZ
	Fn9072(m, b+5184, b+352)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	goto aw
ay:
	cE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = cE
	cF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = cF
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = jd
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cF
	Fn9192(m, b+5184, b+256, b+240)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	je = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = jf
	goto az
aA:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(aW)
	goto aB
aC:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(aZ)
	goto aD
}
func Fn1488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g2, b, g3, g4, g5, c, U, e, g6, i, g7, j, V, g8, bc, bd int32
	var be, g9, ha, k, f, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl int32
	var hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB int32
	var hC, hD, hE, hF, bf, l, hG, n, W, hH, bg, bh, bi, hI, hJ, bj int32
	var o, hK, p, X, hL, bk, bl, bm, hM, hN, hO, hP, hQ, bn, q, hR int32
	var r, Y, hS, bo, bp, bq, hT, hU, br, s, hV, t, Z, hW, bs, bt int32
	var bu, hX, hY, hZ, bv, u, h0, v, aa, h1, bw, bx, by, h2, h3, h4 int32
	var h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il int32
	var im, in, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB int32
	var iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR int32
	var iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, bz, bA, i2, i3, i4, i5 int32
	var bB, bC, i6, i7, i8, i9, ja, w, jb, bD, jc, jd, je, jf, jg, jh int32
	var ji, jj, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, bE, bF, jv int32
	var jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL int32
	var jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1 int32
	var j2, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh int32
	var ki, kj, kk, kl, km, kn, bG, ko, kp, kq, kr, ks, kt, ku, kv, kw int32
	var kx, ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM int32
	var kN, kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2 int32
	var k3, k4, k5, k6, k7, bH, ab, k8, k9, la, lb, lc, ld, le, lf, lg int32
	var bI, x, lh, y, ac, li, bJ, bK, bL, lj, lk, ll, bM, bN, bO, bP int32
	var z, lm, A, ad, ln, bQ, bR, bS, lo, lp, bT, B, lq, C, ae, lr int32
	var bU, bV, bW, ls, lt, bX, D, lu, E, af, lv, bY, bZ, b0, lw, b1 int32
	var b2, lx, b3, F, ly, G, ag, lz, b4, b5, b6, lA, lB, lC, b7, H int32
	var lD, I, ah, lE, b8, b9, ca, lF, lG, cb, J, lH, K, ai, lI, cc int32
	var cd, ce, lJ, cf, L, lK, N, aj, lL, cg, ch, ci, lM, lN, lO int32
	var d, lP, ak, cj, lQ, lR, lS, lT, al, lU, lV, lW, ck, cl, lX, lY int64
	var cm, cn, lZ, l4, co, cp, l5, l6, cq, cr, l7, l8, cs, ct, l9, ma int64
	var cu, cv, mb, mc, cw, cx, md, me, cy, cz, mf, mg, cA, cB, mh, mi int64
	var cC, cD, mj, mk, cE, cF, ml, mm, cG, cH, mn, mo, cI, cJ, mp, mq int64
	var cK, cL, mr, ms, cM, cN, mt, mu, cO, cP, mv, mw, cQ, cR, mx, my int64
	var cS, cT, mz, mA, cU, cV, mB, mC, cW, cX, mD, mE, cY, cZ, mF, mG int64
	var c0, c1, mH, mI, c2, c3, mJ, mK, c4, c5, mL, mM, c6, c7, mN, mO int64
	var c8, c9, mP, mQ, da, db, mR, mS, dc, mT, mU, O, dd, mV, mW, mX int64
	var mY, de, df, mZ, m0, m1, m2, m3, m4, dg, dh, m5, m6, m7, m8, di int64
	var dj, m9, na, dk, nb, nc, nd, ne, nf, ng, nh, ni, am, an, nj, nk int64
	var nl, nm, nn, no, np, nq, dl, dm, nr, ns, nt, nu, nv, nw, nx, ny int64
	var nz, nA, nB, nC, ao, ap, dn, do, nD, nE, nF, nG, nH, nI, nJ, nK int64
	var dp, dq, nL, nM, nN, nO, nP, nQ, nR, nS, nT, nU, nV, nW, nX, nY int64
	var dr, ds, nZ, n0, n1, n2, n3, n4, n5, n6, n7, n8, n9, oa, ob, oc int64
	var dt, du, od, oe, of, og, oh, oi, oj, ok, ol, om, on, oo, dv, dw int64
	var op, oq, or, os, ot, ou, aq, ar, dx, dy, ov, ow, ox, oy, oz, oA int64
	var as, at, dz, dA, oB, oC, oD, oE, dB, dC, dD, dE, oF, oG, oH, oI int64
	var oJ, oK, oL, oM, oN, oO, oP, oQ, au, av, oR, oS, oT, oU, oV, oW int64
	var oX, oY, aw, ax, dF, dG, dH, dI, oZ, o0, o1, o2, o3, o4, o5, o6 int64
	var ay, az, dJ, dK, P, Q, o7, o8, o9, pa, pb, pc, dL, dM, pd, pe int64
	var pf, pg, dN, dO, ph, pi, pj, pk, pl, pm, dP, dQ, pn, po, pp, pq int64
	var pr, ps, pt, pu, pv, pw, px, py, pz, pA, pB, pC, pD, pE, pF, pG int64
	var dR, dS, pH, pI, pJ, pK, pL, pM, pN, pO, dT, dU, pP, pQ, pR, pS int64
	var pT, pU, aA, aB, dV, dW, pV, pW, pX, pY, dX, dY, pZ, p0, p1, p2 int64
	var p3, p4, dZ, d0, p5, p6, p7, p8, p9, qa, qb, qc, qd, qe, d1, qf int64
	var qg, qh, qi, qj, qk, ql, qm, qn, d2, d3, d4, d5, qo, qp, qq, qr int64
	var aC, aD, d6, d7, qs, qt, qu, qv, qw, qx, d8, d9, ea, qy, eb, ec int64
	var qz, qA, qB, qC, qD, qE, qF, qG, qH, qI, qJ, qK, ed, ee, ef, qL int64
	var qM, qN, qO, qP, qQ, qR, qS, qT, qU, qV, qW, eg, qX, qY, qZ, q0 int64
	var q1, q2, q3, q4, q5, q6, q7, q8, q9, ra, rb, eh, ei, rc, rd, re int64
	var rf, rg, rh, aE, aF, ej, ek, el, em, ri, rj, rk, rl, rm, rn, aG int64
	var aH, en, eo, ep, eq, ro, rp, rq, rr, rs, rt, aI, aJ, er, es, ru int64
	var rv, rw, rx, ry, rz, aK, aL, et, R, eu, rA, rB, ev, rC, rD, rE int64
	var rF, rG, rH, aM, aN, rI, rJ, rK, rL, rM, rN, rO, rP, rQ, rR, rS int64
	var rT, rU, rV, ew, S, rW, rX, rY, ex, rZ, r0, ey, r1, r2, ez, r3 int64
	var r4, r5, r6, eA, eB, eC, r7, r8, r9, sa, sb, sc, sd, eD, eE, se int64
	var sf, sg, sh, eF, si, sj, eG, sk, sl, sm, sn, eH, eI, so, sp, sq int64
	var sr, ss, st, su, sv, sw, sx, eJ, sy, sz, eK, eL, sA, sB, eM, sC int64
	var sD, sE, sF, eN, eO, sG, sH, sI, sJ, eP, eQ, sK, sL, eR, eS, eT int64
	var sM, sN, sO, sP, sQ, eU, sR, sS, eV, eW, sT, sU, eX, sV, sW, sX int64
	var sY, eY, eZ, sZ, s0, s1, s2, e0, e1, s3, s4, e2, e3, T, e4, s5 int64
	var s6, s7, s8, s9, ta, tb, e5, tc, td, te, tf, tg, th, aO, aP, e6 int64
	var e7, ti, tj, e8, tk, tl, tm, tn, to, tp, tq, tr, ts, tt, tu, tv int64
	var tw, tx, ty, tz, e9, fa, tA, tB, fb, fc, tC, tD, tE, tF, fd, fe int64
	var tG, tH, tI, tJ, ff, fg, tK, tL, tM, tN, tO, tP, fh, fi, tQ, tR int64
	var tS, tT, tU, tV, tW, tX, tY, tZ, t0, t1, fj, fk, fl, fm, t2, t3 int64
	var fn, fo, fp, fq, t4, t5, t6, t7, fr, fs, t8, t9, ua, ub, ft, fu int64
	var uc, ud, fv, ue, uf, ug, uh, fw, fx, ui, uj, fy, fz, uk, ul, fA int64
	var um, un, uo, up, aQ, uq, ur, us, fB, fC, fD, fE, ut, uu, uv, uw int64
	var aR, aS, ux, uy, uz, uA, uB, uC, uD, uE, uF, uG, fF, fG, uH, uI int64
	var uJ, uK, aT, aU, uL, uM, uN, uO, fH, fI, uP, uQ, uR, uS, uT, uU int64
	var fJ, uV, uW, uX, uY, fK, fL, uZ, u0, fM, fN, u1, u2, u3, u4, u5 int64
	var u6, fO, fP, u7, u8, u9, va, aV, aW, vb, vc, vd, ve, fQ, fR, vf int64
	var vg, vh, vi, vj, vk, fS, vl, vm, fT, vn, vo, vp, vq, aX, aY, vr int64
	var vs, vt, vu, vv, vw, vx, vy, fU, fV, vz, vA, vB, vC, aZ, a0, vD int64
	var vE, vF, vG, fW, fX, fY, fZ, vH, vI, vJ, vK, f0, f1, vL, vM, f2 int64
	var vN, vO, vP, vQ, f3, f4, vR, vS, f5, vT, vU, vV, vW, vX, vY, vZ int64
	var v0, f6, f7, v1, v2, v3, v4, a1, a2, v5, v6, v7, v8, v9, wa, wb int64
	var wc, f8, f9, ga, wd, we, wf, wg, wh, wi, wj, wk, wl, wm, wn, gb int64
	var gc, wo, wp, wq, wr, ws, wt, gd, ge, wu, wv, ww, wx, gf, gg, wy int64
	var wz, gh, wA, wB, wC, wD, wE, wF, a3, wG, gi, gj, wH, wI, wJ, wK int64
	var wL, wM, wN, wO, wP, wQ, wR, wS, a4, a5, wT, wU, wV, wW, wX, wY int64
	var wZ, w0, a6, a7, gk, gl, w1, w2, w3, w4, w5, w6, w7, w8, w9, xa int64
	var gm, gn, gp, xb, xc, xd, xe, xf, xg, xh, gq, gr, xi, xj, xk, xl int64
	var xm, xn, xo, xp, xq, xr, xs, xt, xu, xv, a8, a9, gs, gt, xw, xx int64
	var xy, xz, xA, xB, xC, xD, xE, xF, gu, gv, xG, xH, xI, xJ, gw, gx int64
	var xK, xL, gy, gz, xM, xN, xO, xP, xQ, xR int64
	var xS, xT, xU, xV, h, xW, xX, xY, xZ, x0, gA, gB, x1, x2, x3, x4 float64
	var x5, x6, x7, x8, x9, ya, gC, gD, yb, gE, gF, gG, gH, gI, gJ, gK float64
	var gL, gM, gN, gO, gP, yc, gQ, gR, gS, gT, gU, gV, gW, gX, yd, ye float64
	var yf, g, gY, ba, gZ, g0, bb, g1, yg, yh, yi, yj, yk, yl, ym, yn float64
	var yo, yp, yq, yr, ys, yt, yu float64
	_, _ = hb, hc
	g2 = m.G0
	b = g2 - 10704
	m.G0 = b
	if 33030144 <= uint32(b+8640) {
		goto n
	}
	g3 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(g3-(b+8640)) < 131073 {
		goto n
	}
	Fn8678(m, b+8640)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
n:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = d
	g5 = 0
	c = *(*int32)(unsafe.Add(a, _consts[3]))
	U = Fn10114(m, l1, 1)
	a = m.M
	e = c + U
	xS = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = xS
	lP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(lP)
	g6 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(g6) < 3 {
		goto X
	}
	Fn10056(m, U)
	a = m.M
X:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = ak
	cj = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = cj
	xT = *(*float64)(unsafe.Add(a, uint32(l2)))
	lQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if lQ == cj {
		goto Y
	}
	i = 0
Z:
	if i == 0 {
		j = g5
		goto aa
	}
	g7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = g7
aa:
	if j == 0 {
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[62])))
	if int32(uint32(V)>>16) != j {
		goto o
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	bc = c + g8
	bd = V & 65535
	be = bd << 3
	lR = int64(*(*uint8)(unsafe.Add(a, uint32(bc+bd+be&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = lR
	xU = *(*float64)(unsafe.Add(a, uint32(bc+be+V&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = xU
ab:
	al = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = al
	lU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = lU
	if al == 0 {
		goto p
	}
	if al != 7 {
		goto ac
	}
	xV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	if base.I32_trunc_sat_f64_u(xV) == 0 {
		goto p
	}
ac:
	lV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[63]))) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = lW
	Fn10157(m, b+8576, b+6944, 97528, 3309504)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	ck = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	if ck != 1 {
		goto ad
	}
	if base.F64_eq(h, float64(79)) != 0 {
		goto q
	}
	if base.F64_eq(h, float64(83)) != 0 {
		goto r
	}
	if base.F64_eq(h, float64(78)) != 0 {
		goto s
	}
	if base.F64_ne(h, float64(90)) != 0 {
		goto f
	}
ae:
	xA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = xA
	xB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = xB
	cb = 0
	yr = *(*float64)(unsafe.Add(a, uint32(l2)))
	xC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if xC == 7 {
		goto af
	}
	J = cb
ag:
	if J == 0 {
		K = cb
		goto ah
	}
	lH = int32(*(*uint16)(unsafe.Add(a, uint32(c+J)+6)))
	K = lH
ah:
	if K == 0 {
		goto t
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+K<<2&28)+uint32(_consts[65])))
	if int32(uint32(ai)>>16) != K {
		goto t
	}
	lI = *(*int32)(unsafe.Add(a, uint32(c+J)+12))
	cc = c + lI
	cd = ai & 65535
	ce = cd << 3
	xD = int64(*(*uint8)(unsafe.Add(a, uint32(cc+cd+ce&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = xD
	ys = *(*float64)(unsafe.Add(a, uint32(cc+ce+ai&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = ys
ai:
	gu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = gv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = gv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = gu
	cf = 0
	yt = *(*float64)(unsafe.Add(a, uint32(l2)))
	xG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if xG == 7 {
		goto aj
	}
	L = cf
ak:
	if L == 0 {
		N = cf
		goto al
	}
	lK = int32(*(*uint16)(unsafe.Add(a, uint32(c+L)+6)))
	N = lK
al:
	if N == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+N<<2&28)+uint32(_consts[66])))
	if int32(uint32(aj)>>16) != N {
		goto u
	}
	lL = *(*int32)(unsafe.Add(a, uint32(c+L)+12))
	cg = c + lL
	ch = aj & 65535
	ci = ch << 3
	xH = int64(*(*uint8)(unsafe.Add(a, uint32(cg+ch+ci&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = xH
	yu = *(*float64)(unsafe.Add(a, uint32(cg+ci+aj&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = yu
v:
	gw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gw
	xK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = xK
	xL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = xL
	Fn9881(m, b+8528, b+912, b+896)
	a = m.M
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	gy = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[67]))) = gy
	gz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[68]))) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gy
	xM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = xM
	xN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = xN
	xO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = xO
	xP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = xP
	xQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = xQ
	xR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = xR
	Fn9876(m, l0, b+880, b+864, b+848, b+832)
	a = m.M
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
b:
	m.G0 = b + 10704
	return
a:
	return
Y:
	i = base.I32_trunc_sat_f64_u(xT)
	goto Z
o:
	lS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = lT
	Fn9162(m, b+10688, b+6960, 245536, 3309432)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	goto ab
g:
	gf = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[69]))) = gf
	gg = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[70]))) = gg
	wy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = wy
	wz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = wz
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gg
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gf
	Fn9906(m, b+7872, b+496, b+480)
	a = m.M
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	gh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	if 1 < uint64(gh+-1) {
		goto am
	}
	gW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	gX = float64(0)
	if base.F64_gt(gW, gX)|base.F64_lt(gW, gX) == 1 {
		goto w
	}
x:
	w5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = w5
	w6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = w6
	bX = 0
	yk = *(*float64)(unsafe.Add(a, uint32(l2)))
	w7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if w7 == 7 {
		goto an
	}
	D = bX
ao:
	if D == 0 {
		E = bX
		goto ap
	}
	lu = int32(*(*uint16)(unsafe.Add(a, uint32(c+D)+6)))
	E = lu
ap:
	if E == 0 {
		goto y
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[73])))
	if int32(uint32(af)>>16) != E {
		goto y
	}
	lv = *(*int32)(unsafe.Add(a, uint32(c+D)+12))
	bY = c + lv
	bZ = af & 65535
	b0 = bZ << 3
	w8 = int64(*(*uint8)(unsafe.Add(a, uint32(bY+bZ+b0&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = w8
	yl = *(*float64)(unsafe.Add(a, uint32(bY+b0+af&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = yl
aq:
	gm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = gm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 37
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = base.F64_convert_i32_u(b1)
	b2 = c + b1
	gp = int64(*(*uint8)(unsafe.Add(a, uint32(b2)+144)))
	ym = *(*float64)(unsafe.Add(a, uint32(b2)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = ym
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gp
	xb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = xb
	Fn10157(m, b+8512, b+224, 238008, 3310080)
	a = m.M
	lx = m.ExcPending
	if lx != 0 {
		goto a
	}
	xc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = xc
	xd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = xd
	b3 = 0
	yn = *(*float64)(unsafe.Add(a, uint32(l2)))
	xe = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if xe == 7 {
		goto ar
	}
	F = b3
as:
	if F == 0 {
		G = b3
		goto at
	}
	ly = int32(*(*uint16)(unsafe.Add(a, uint32(c+F)+6)))
	G = ly
at:
	if G == 0 {
		goto z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+G<<2&28)+uint32(_consts[74])))
	if int32(uint32(ag)>>16) != G {
		goto z
	}
	lz = *(*int32)(unsafe.Add(a, uint32(c+F)+12))
	b4 = c + lz
	b5 = ag & 65535
	b6 = b5 << 3
	xf = int64(*(*uint8)(unsafe.Add(a, uint32(b4+b5+b6&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = xf
	yo = *(*float64)(unsafe.Add(a, uint32(b4+b6+ag&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = yo
au:
	gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gq
	Fn10157(m, b+8464, b+192, 245552, 3310224)
	a = m.M
	lB = m.ExcPending
	if lB != 0 {
		goto a
	}
	xi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = xi
	xj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = xj
	xk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = xk
	xl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = xl
	xm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = xm
	xn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = xn
	xo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = xo
	xp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = xp
	Fn9876(m, b+10688, b+176, b+160, b+144, b+128)
	a = m.M
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	xq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = xq
	xr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = xr
	b7 = 0
	yp = *(*float64)(unsafe.Add(a, uint32(l2)))
	xs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if xs == 7 {
		goto av
	}
	H = b7
aw:
	if H == 0 {
		I = b7
		goto ax
	}
	lD = int32(*(*uint16)(unsafe.Add(a, uint32(c+H)+6)))
	I = lD
ax:
	if I == 0 {
		goto A
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+I<<2&28)+uint32(_consts[75])))
	if int32(uint32(ah)>>16) != I {
		goto A
	}
	lE = *(*int32)(unsafe.Add(a, uint32(c+H)+12))
	b8 = c + lE
	b9 = ah & 65535
	ca = b9 << 3
	xt = int64(*(*uint8)(unsafe.Add(a, uint32(b8+b9+ca&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = xt
	yq = *(*float64)(unsafe.Add(a, uint32(b8+ca+ah&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = yq
ay:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = a8
	gs = 4681780434453921792
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = gs
	gt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = gt
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a8
	xw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = xw
	xx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = xx
	xy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = xy
	xz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = xz
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gt
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gs
	Fn9876(m, l0, b+96, b+80, b+64, b+48)
	a = m.M
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	goto b
h:
	ws = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = ws
	wt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = wt
	Fn10155(m, b+10688, b+3648, 227976, 3314400, 1)
	a = m.M
	lc = m.ExcPending
	if lc != 0 {
		goto a
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ge
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = ge
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = gd
	wu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = wu
	wv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = wv
	Fn9881(m, b+7440, b+3632, b+3616)
	a = m.M
	ld = m.ExcPending
	if ld != 0 {
		goto a
	}
	ww = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = ww
	wx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = wx
	Fn10015(m, b+3600)
	a = m.M
	le = m.ExcPending
	if le != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	wm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = wm
	wn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = wn
	Fn10155(m, b+10688, b+1008, 227976, 3317496, 1)
	a = m.M
	k9 = m.ExcPending
	if k9 != 0 {
		goto a
	}
	gb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gb
	wo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = wo
	wp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = wp
	Fn9881(m, b+6976, b+992, b+976)
	a = m.M
	la = m.ExcPending
	if la != 0 {
		goto a
	}
	wq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = wq
	wr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = wr
	Fn10015(m, b+960)
	a = m.M
	lb = m.ExcPending
	if lb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	t0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = t0
	t1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = t1
	Fn10155(m, b+10688, b+2352, 245536, 3315840, 1)
	a = m.M
	kk = m.ExcPending
	if kk != 0 {
		goto a
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = fj
	Fn10157(m, b+10688, b+2336, 262992, 3315912)
	a = m.M
	kl = m.ExcPending
	if kl != 0 {
		goto a
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = fl
	t2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = t2
	t3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = t3
	Fn10155(m, b+10688, b+2320, 245536, 3315984, 1)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = fn
	Fn10157(m, b+10688, b+2304, 128016, 3316056)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	fp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = fq
	t4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = t4
	t5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = t5
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = fq
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = fp
	bG = Fn10154(m, b+2288, b+2272)
	a = m.M
	t6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = t6
	t7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = t7
	Fn10155(m, b+10688, b+2256, 245536, 3316128, 1)
	a = m.M
	ko = m.ExcPending
	if ko != 0 {
		goto a
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = fs
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = fr
	Fn10157(m, b+10688, b+2240, 263592, 3316200)
	a = m.M
	kp = m.ExcPending
	if kp != 0 {
		goto a
	}
	t8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = t8
	t9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = t9
	ua = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = ua
	ub = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = ub
	Fn10155(m, b+10688, b+2224, 269720, 3316272, 1)
	a = m.M
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = fu
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = ft
	uc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = uc
	ud = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = ud
	Fn9881(m, b+8352, b+2208, b+2192)
	a = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
	fv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	if 1 < uint64(fv+-1) {
		goto az
	}
	gM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	gN = float64(0)
	if base.F64_gt(gM, gN)|base.F64_lt(gM, gN) != 1 {
		goto j
	}
e:
	if bG == 0 {
		goto c
	}
	f0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = f0
	f1 = 4626041242239631360
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = f1
	vL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = vL
	vM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = vM
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = f0
	Fn9906(m, b+7040, b+1312, b+1296)
	a = m.M
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	if 1 < uint64(f2+-1) {
		goto aA
	}
	gS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	gT = float64(0)
	if base.F64_gt(gS, gT)|base.F64_lt(gS, gT) != 1 {
		goto c
	}
aB:
	vP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = vP
	vQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = vQ
	Fn10155(m, b+10688, b+1264, 267952, 3317280, 1)
	a = m.M
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = f4
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = f4
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = f3
	vR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = vR
	vS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = vS
	Fn9881(m, b+7008, b+1248, b+1232)
	a = m.M
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	if 1 < uint64(f5+-1) {
		goto aC
	}
	gU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	gV = float64(0)
	if base.F64_gt(gU, gV)|base.F64_lt(gU, gV) == 1 {
		goto c
	}
B:
	vV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = vV
	vW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = vW
	Fn9907(m, b+10688, b+1200)
	a = m.M
	k4 = m.ExcPending
	if k4 != 0 {
		goto a
	}
	vX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = vX
	vY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = vY
	vZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = vZ
	v0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = v0
	Fn10155(m, b+10688, b+1184, 281288, 3317352, 1)
	a = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f6
	v1 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = v1
	v2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = v2
	v3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = v3
	v4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = v4
	Fn10155(m, b+10688, b+1168, 244376, 3317424, 1)
	a = m.M
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = a1
	v5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = v5
	v6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = v6
	v7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = v7
	v8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = v8
	Fn9870(m, b+10688, b+1152, b+1136, b+1120)
	a = m.M
	k7 = m.ExcPending
	if k7 != 0 {
		goto a
	}
	v9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = v9
	wa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = wa
	bH = 0
	ab = Fn10106(m, bH, 2)
	a = m.M
	wb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = wb
	wc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = wc
	Fn10109(m, ab, bH, b+1104)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+ab))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = base.F64_convert_i32_u(ab)
	f8 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = f8
	f9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = f9
	ga = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = f9
	wd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = wd
	we = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = we
	wf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = wf
	wg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = wg
	wh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = wh
	wi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = wi
	wj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = wj
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = f8
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ga
	Fn9933(m, l0, b+1088, b+1072, b+1056, b+1040, b+1024)
	a = m.M
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	goto b
aD:
	Fn10017(m, 42, 96824)
	a = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	Fn10017(m, 42, 96824)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn10017(m, 42, 96968)
	a = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	tI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = tI
	tJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = tJ
	Fn10155(m, b+10688, b+6864, 265912, 3310656, 1)
	a = m.M
	kb = m.ExcPending
	if kb != 0 {
		goto a
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = ff
	tK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = tK
	tL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = tL
	Fn9881(m, b+10688, b+6848, b+6832)
	a = m.M
	kc = m.ExcPending
	if kc != 0 {
		goto a
	}
	tM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = tM
	tN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = tN
	tO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = tO
	tP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = tP
	Fn10155(m, b+10688, b+6816, 244072, 3310728, 1)
	a = m.M
	kd = m.ExcPending
	if kd != 0 {
		goto a
	}
	fh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = fh
	tQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = tQ
	tR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = tR
	Fn10155(m, b+8544, b+6800, 245536, 3310800, 1)
	a = m.M
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	tS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = tS
	tT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = tT
	Fn10157(m, b+8528, b+6784, 3152, 3310872)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	tU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = tU
	tV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = tV
	tW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = tW
	tX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = tX
	tY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = tY
	tZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = tZ
	Fn9870(m, l0, b+6768, b+6752, b+6736)
	a = m.M
	kg = m.ExcPending
	if kg != 0 {
		goto a
	}
	goto b
aF:
	eF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = eF
	si = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = si
	sj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = sj
	eG = 4639059459912499200
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = eF
	jE = Fn10154(m, b+3232, b+3216)
	a = m.M
	if jE == 0 {
		goto aG
	}
	sk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = sk
	sl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = sl
	sm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = sm
	sn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = sn
	Fn10155(m, b+10688, b+3200, 244192, 3314760, 1)
	a = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = eH
	so = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = so
	sp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = sp
	Fn10155(m, b+8544, b+3184, 245536, 3314832, 1)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	sq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = sq
	sr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = sr
	Fn10157(m, b+8528, b+3168, 3152, 3314904)
	a = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	ss = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = ss
	st = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = st
	su = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = su
	sv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = sv
	sw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = sw
	sx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = sx
	Fn9870(m, l0, b+3152, b+3136, b+3120)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	goto b
D:
	rM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = rM
	rN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = rN
	Fn10155(m, b+8560, b+3536, 264744, 3314544, 1)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	rO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = rO
	rP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = rP
	rQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = rQ
	rR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = rR
	Fn9881(m, b+8544, b+3520, b+3504)
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	rS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = rS
	rT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = rT
	rU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = rU
	rV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = rV
	Fn9885(m, b+8368, b+3488, b+3472)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = 37
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = base.F64_convert_i32_u(bE)
	bF = c + bE
	ew = int64(*(*uint8)(unsafe.Add(a, uint32(bF)+480)))
	yb = *(*float64)(unsafe.Add(a, uint32(bF)+472))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = yb
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = S
	rW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = rW
	rX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = rX
	rY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = rY
	Fn9870(m, b+7424, b+3456, b+3440, b+3424)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	ex = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	if 1 < uint64(ex+-1) {
		goto aH
	}
	gE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	gF = float64(0)
	if base.F64_gt(gE, gF)|base.F64_lt(gE, gF) != 1 {
		goto k
	}
E:
	r3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = r3
	r4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = r4
	r5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = r5
	r6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = r6
	Fn10155(m, b+10688, b+3360, 266632, 3314616, 1)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = eA
	jz = Fn10115(m, 291288)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = base.F64_convert_i32_u(jz)
	eC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = eC
	r7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = r7
	r8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = r8
	r9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = r9
	sa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = sa
	sb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = sb
	Fn9870(m, b+10688, b+3344, b+3328, b+3312)
	a = m.M
	jA = m.ExcPending
	if jA != 0 {
		goto a
	}
aI:
	sc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = sc
	sd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = sd
	Fn10155(m, b+10688, b+3296, 227976, 3314688, 1)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = eD
	se = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = se
	sf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = sf
	Fn9881(m, b+7376, b+3280, b+3264)
	a = m.M
	jC = m.ExcPending
	if jC != 0 {
		goto a
	}
	sg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = sg
	sh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = sh
	Fn10015(m, b+3248)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	rw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = rw
	rx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = rx
	ry = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = ry
	rz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = rz
	Fn10155(m, b+10688, b+3808, 244760, 3314256, 1)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aL
	et = 4687613068761366528
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = et
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = R
	eu = 4688306310842679296
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = aK
	rA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = rA
	rB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = rB
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = eu
	Fn9876(m, b+8384, b+3792, b+3776, b+3760, b+3744)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	if 1 < uint64(ev+-1) {
		goto aJ
	}
	gC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	gD = float64(0)
	if base.F64_gt(gC, gD)|base.F64_lt(gC, gD) == 1 {
		goto F
	}
	goto h
G:
	rq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = rq
	rr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = rr
	rs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = rs
	rt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = rt
	Fn10155(m, b+10688, b+3968, 291264, 3314184, 1)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aJ
	er = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = er
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = er
	es = 4688306173403725824
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = es
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = aI
	ru = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = ru
	rv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = rv
	Fn9870(m, l0, b+3952, b+3936, b+3920)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
	goto b
aK:
	rk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = rk
	rl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = rl
	rm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = rm
	rn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = rn
	Fn10155(m, b+10688, b+4112, 291224, 3314112, 1)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aH
	en = 4631389266797133824
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = en
	eo = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = eo
	ep = 4683509416488599552
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = ep
	eq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = eo
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = aG
	ro = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = ro
	rp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = rp
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = ep
	Fn9876(m, l0, b+4096, b+4080, b+4064, b+4048)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	goto b
aL:
	re = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = re
	rf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = rf
	rg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = rg
	rh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = rh
	Fn10155(m, b+10688, b+4224, 291224, 3314040, 1)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aF
	ej = 4632796641680687104
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = ej
	ek = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = ek
	el = 4683505018442088448
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = el
	em = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = em
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = aE
	ri = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = ri
	rj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = rj
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = em
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = el
	Fn9876(m, l0, b+4208, b+4192, b+4176, b+4160)
	a = m.M
	ji = m.ExcPending
	if ji != 0 {
		goto a
	}
	goto b
aM:
	qH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = qH
	qI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = qI
	qJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = qJ
	qK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = qK
	Fn10155(m, b+10688, b+4512, 245448, 3313536, 1)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = 37
	bB = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = base.F64_convert_i32_u(bB)
	bC = c + bB
	ef = int64(*(*uint8)(unsafe.Add(a, uint32(bC)+144)))
	x8 = *(*float64)(unsafe.Add(a, uint32(bC)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = x8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = ef
	qL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = qL
	Fn10157(m, b+8512, b+4496, 236832, 3313608)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	qM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = qM
	qN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = qN
	qO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = qO
	qP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = qP
	Fn10155(m, b+8480, b+4480, 245536, 3313680, 1)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	qQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = qQ
	qR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = qR
	Fn10157(m, b+8464, b+4464, 262944, 3313752)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	qS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = qS
	qT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = qT
	Fn10155(m, b+8416, b+4448, 245536, 3313824, 1)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	qU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = qU
	qV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = qV
	Fn10157(m, b+10688, b+4432, 3152, 3313896)
	a = m.M
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	x9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	qW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	Fn9120(m, b+8400, 2)
	a = m.M
	ya = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	w = c + base.I32_trunc_sat_f64_u(ya)
	*(*uint8)(unsafe.Add(a, uint32(w)+16)) = uint8(qW)
	*(*float64)(unsafe.Add(a, uint32(w)+24)) = x9
	jb = 1
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(jb)
	bD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[156])))
	if bD != 0 {
		goto aN
	}
	jc = Fn10115(m, 291200)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = base.F64_convert_i32_u(jc)
	eg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = eg
	qX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = qX
	qY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = qY
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = qZ
	Fn9394(m, b+10688, b+4416, 2219424, b+4400)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
aO:
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = q0
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = q1
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = q2
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = q3
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = q4
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = q5
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = q6
	q7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = q7
	q8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = q8
	q9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = q9
	Fn9933(m, b+10688, b+4384, b+4368, b+4352, b+4336, b+4320)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	ra = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = ra
	rb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = rb
	Fn10155(m, b+10688, b+4304, 244736, 3313968, 1)
	a = m.M
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = ei
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = eh
	rc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = rc
	rd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = rd
	Fn9881(m, l0, b+4288, b+4272)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	goto b
aP:
	pX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = pX
	pY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = pY
	Fn10155(m, b+10688, b+4960, 244960, 3312816, 1)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = dX
	pZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = pZ
	p0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = p0
	Fn9881(m, b+10688, b+4944, b+4928)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = p1
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = p2
	p3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = p3
	p4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = p4
	Fn9907(m, b+10688, b+4912)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto a
	}
	iP = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	if iP == 0 {
		goto aE
	}
	dZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187]))) = dZ
	d0 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188]))) = d0
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = p5
	p6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = p6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = d0
	Fn9166(m, b+10688, b+4896, 111656, b+4880, 3312888, 1)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	p7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = p7
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = p8
	p9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = p9
	qa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = qa
	qb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = qb
	qc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = qc
	Fn10155(m, b+8560, b+4864, 290880, 3312960, 1)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	qd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = qd
	qe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = qe
	iS = *(*int32)(unsafe.Add(a, _consts[12]))
	iT = Fn10113(m, iS+1968, U)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = base.F64_convert_i32_u(iT)
	d1 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = d1
	qf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = qf
	qg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = qh
	qi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = qi
	qj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = qj
	Fn9870(m, b+8512, b+4848, b+4832, b+4816)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
	iV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	if iV == 0 {
		goto aD
	}
	qk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = qk
	ql = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = ql
	qm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = qn
	Fn9166(m, b+8496, b+4800, 129200, b+4784, 3313176, 1)
	a = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47]))) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = d2
	Fn10157(m, b+10688, b+4768, 97528, 3313248)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = d4
	iY = Fn10129(m, b+4752, 101888, 16)
	a = m.M
	qo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = qo
	qp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = qp
	if iY == 0 {
		goto aQ
	}
	qq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = qq
	qr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = qr
	Fn10155(m, b+10688, b+4736, 245008, 3313320, 1)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = aD
	d6 = 4681484116070236160
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = d6
	d7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213]))) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = aC
	qs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = qs
	qt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = qt
	qu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217]))) = qu
	qv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = qv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = d6
	Fn9876(m, l0, b+4720, b+4704, b+4688, b+4672)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	goto b
H:
	pR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = pR
	pS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = pS
	pT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221]))) = pT
	pU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222]))) = pU
	Fn10155(m, b+10688, b+5056, 290904, 3312744, 1)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aB
	dV = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223]))) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = dV
	dW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225]))) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226]))) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = aA
	pV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = pV
	pW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = pW
	Fn9870(m, l0, b+5040, b+5024, b+5008)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	goto b
aR:
	pN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = pN
	pO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = pO
	Fn10155(m, b+10688, b+5168, 291176, 3312672, 1)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = dT
	pP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = pQ
	Fn9881(m, l0, b+5152, b+5136)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	goto b
I:
	pj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = pj
	pk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = pk
	pl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = pl
	pm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = pm
	Fn10155(m, b+10688, b+5408, 291136, 3312456, 1)
	a = m.M
	iC = m.ExcPending
	if iC != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = dQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = dP
	pn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = pn
	po = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = po
	pp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = pp
	pq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = pq
	Fn10155(m, b+8528, b+5392, 291152, 3312528, 1)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	pr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = pr
	ps = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241]))) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242]))) = pu
	Fn10155(m, b+8496, b+5376, 244960, 3312600, 1)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	pv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243]))) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244]))) = pw
	px = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = px
	py = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246]))) = py
	Fn9881(m, b+8480, b+5360, b+5344)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	pz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = pz
	pA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = pA
	pB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = pC
	pD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = pE
	pF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = pF
	pG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = pG
	Fn9876(m, b+8464, b+5328, b+5312, b+5296, b+5280)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	dR = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[255]))) = dR
	dS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[256]))) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = dR
	pH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = pH
	pI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = pI
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = pJ
	pK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = pK
	pL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = pL
	pM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = pM
	Fn9876(m, l0, b+5264, b+5248, b+5232, b+5216)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	goto b
aS:
	pf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = pf
	pg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = pg
	Fn10155(m, b+10688, b+5488, 291112, 3312384, 1)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = dN
	ph = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270]))) = pi
	Fn9881(m, b+8608, b+5472, b+5456)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	goto I
aT:
	pb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271]))) = pb
	pc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272]))) = pc
	Fn10155(m, b+10688, b+5568, 291080, 3312312, 1)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[273]))) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = dL
	pd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = pd
	pe = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[276]))) = pe
	Fn9881(m, l0, b+5552, b+5536)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	goto b
aU:
	o3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = o3
	o4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = o4
	o5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[277]))) = o5
	o6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278]))) = o6
	Fn10155(m, b+10688, b+5712, 269672, 3312240, 1)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = az
	dJ = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[279]))) = dJ
	dK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[280]))) = dK
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[281]))) = P
	Q = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[282]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[283]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[284]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = az
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = az
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = ay
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = o7
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = o8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[289]))) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290]))) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292]))) = P
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294]))) = P
	o9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[295]))) = o9
	pa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296]))) = pa
	Fn9924(m, l0, b+5696, b+5680, b+5664, b+5648, b+5632, b+5616)
	a = m.M
	ix = m.ExcPending
	if ix != 0 {
		goto a
	}
	goto b
aV:
	oV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = oV
	oW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = oX
	oY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = oY
	Fn10155(m, b+10688, b+5840, 280360, 3312168, 1)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ax
	dF = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[299]))) = dF
	dG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[300]))) = dG
	dH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[301]))) = dH
	dI = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[302]))) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304]))) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306]))) = aw
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = oZ
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308]))) = o0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = dH
	o1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = o1
	o2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = o2
	Fn9933(m, l0, b+5824, b+5808, b+5792, b+5776, b+5760)
	a = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	goto b
aW:
	oD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = oE
	Fn10155(m, b+10688, b+6032, 245536, 3311808, 1)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = dB
	Fn10157(m, b+10688, b+6016, 262992, 3311880)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = dD
	oF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317]))) = oF
	oG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = oG
	Fn10155(m, b+8544, b+6000, 245536, 3311952, 1)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	oH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = oI
	Fn10157(m, b+8528, b+5984, 128016, 3312024)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[321]))) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[322]))) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[323]))) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[324]))) = oM
	ir = Fn10154(m, b+5968, b+5952)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = base.F64_convert_i32_s(ir)
	oN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = oN
	oO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = oO
	oP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325]))) = oP
	oQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326]))) = oQ
	Fn10155(m, b+10688, b+5936, 281056, 3312096, 1)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = av
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = av
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = au
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327]))) = av
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = au
	oR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332]))) = oU
	Fn9870(m, l0, b+5920, b+5904, b+5888)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	goto b
aX:
	ox = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = oy
	oz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[333]))) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334]))) = oA
	Fn10155(m, b+10688, b+6128, 244320, 3311736, 1)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = at
	dz = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[335]))) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = dz
	dA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[338]))) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[339]))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[340]))) = as
	oB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[341]))) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[342]))) = oC
	Fn9870(m, l0, b+6112, b+6096, b+6080)
	a = m.M
	im = m.ExcPending
	if im != 0 {
		goto a
	}
	goto b
aY:
	or = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = or
	os = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = os
	ot = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[343]))) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[344]))) = ou
	Fn10155(m, b+10688, b+6224, 244320, 3311664, 1)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ar
	dx = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[345]))) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = dx
	dy = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[347]))) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[348]))) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349]))) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350]))) = aq
	ov = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351]))) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[352]))) = ow
	Fn9870(m, l0, b+6208, b+6192, b+6176)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	goto b
aZ:
	on = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[353]))) = on
	oo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[354]))) = oo
	Fn10155(m, b+10688, b+6304, 244296, 3311592, 1)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[355]))) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[356]))) = dv
	op = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[357]))) = op
	oq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[358]))) = oq
	Fn9881(m, l0, b+6288, b+6272)
	a = m.M
	ii = m.ExcPending
	if ii != 0 {
		goto a
	}
	goto b
a0:
	n9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[359]))) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[360]))) = oc
	Fn10155(m, b+10688, b+6432, 244248, 3311376, 1)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	dt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = du
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = du
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = dt
	od = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[361]))) = od
	oe = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[362]))) = oe
	Fn10155(m, b+8544, b+6416, 245536, 3311448, 1)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	of = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[363]))) = of
	og = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[364]))) = og
	Fn10157(m, b+8528, b+6400, 3152, 3311520)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	oh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[365]))) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[366]))) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[367]))) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[368]))) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[369]))) = ol
	om = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[370]))) = om
	Fn9870(m, l0, b+6384, b+6368, b+6352)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	goto b
a1:
	nV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = nW
	nX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[371]))) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[372]))) = nY
	Fn10155(m, b+10688, b+6560, 244168, 3311160, 1)
	a = m.M
	h8 = m.ExcPending
	if h8 != 0 {
		goto a
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = dr
	nZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[373]))) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[374]))) = n0
	Fn10155(m, b+8544, b+6544, 245536, 3311232, 1)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[375]))) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[376]))) = n2
	Fn10157(m, b+8528, b+6528, 3152, 3311304)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[377]))) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[378]))) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[379]))) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[380]))) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[381]))) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[382]))) = n8
	Fn9870(m, l0, b+6512, b+6496, b+6480)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	goto b
a2:
	nH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[383]))) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[384]))) = nK
	Fn10155(m, b+10688, b+6688, 244272, 3310944, 1)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	dp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = dp
	nL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[385]))) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[386]))) = nM
	Fn10155(m, b+8544, b+6672, 245536, 3311016, 1)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	nN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[387]))) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[388]))) = nO
	Fn10157(m, b+8528, b+6656, 3152, 3311088)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	nP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[389]))) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[390]))) = nQ
	nR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[391]))) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[392]))) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[393]))) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[394]))) = nU
	Fn9870(m, l0, b+6640, b+6624, b+6608)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	goto b
s:
	br = 0
	x3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	nn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if nn == 7 {
		goto a3
	}
	s = br
a4:
	if s == 0 {
		t = br
		goto a5
	}
	hV = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = hV
a5:
	if t == 0 {
		goto J
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[395])))
	if int32(uint32(Z)>>16) != t {
		goto J
	}
	hW = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	bs = c + hW
	bt = Z & 65535
	bu = bt << 3
	no = int64(*(*uint8)(unsafe.Add(a, uint32(bs+bt+bu&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = no
	x4 = *(*float64)(unsafe.Add(a, uint32(bs+bu+Z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = x4
a6:
	dl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dl
	nr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ns
	Fn9881(m, b+10688, b+800, b+784)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	nt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = nw
	Fn9907(m, b+10688, b+768)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	nx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ny
	bv = 0
	x5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	nz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if nz == 7 {
		goto a7
	}
	u = bv
a8:
	if u == 0 {
		v = bv
		goto a9
	}
	h0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = h0
a9:
	if v == 0 {
		goto K
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[396])))
	if int32(uint32(aa)>>16) != v {
		goto K
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	bw = c + h1
	bx = aa & 65535
	by = bx << 3
	nA = int64(*(*uint8)(unsafe.Add(a, uint32(bw+bx+by&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = nA
	x6 = *(*float64)(unsafe.Add(a, uint32(bw+by+aa&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = x6
ba:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = ao
	dn = 4681749648128344064
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[397]))) = dn
	do = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[398]))) = do
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ao
	nD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = nF
	nG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = nG
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dn
	Fn9876(m, l0, b+736, b+720, b+704, b+688)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	goto b
r:
	bj = 0
	xZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	m1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if m1 == 7 {
		goto bb
	}
	o = bj
bc:
	if o == 0 {
		p = bj
		goto bd
	}
	hK = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = hK
bd:
	if p == 0 {
		goto L
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[399])))
	if int32(uint32(X)>>16) != p {
		goto L
	}
	hL = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	bk = c + hL
	bl = X & 65535
	bm = bl << 3
	m2 = int64(*(*uint8)(unsafe.Add(a, uint32(bk+bl+bm&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = m2
	x0 = *(*float64)(unsafe.Add(a, uint32(bk+bm+X&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = x0
be:
	dg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dg
	m5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = m6
	Fn9881(m, b+8624, b+656, b+640)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	m7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = m8
	Fn9907(m, b+10688, b+624)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	di = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[400]))) = di
	dj = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[401]))) = dj
	m9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	na = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = na
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = m9
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dj
	Fn9906(m, b+7904, b+608, b+592)
	a = m.M
	hP = m.ExcPending
	if hP != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[402])))
	if 1 < uint64(dk+-1) {
		goto bf
	}
	gA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[403])))
	gB = float64(0)
	if base.F64_gt(gA, gB)|base.F64_lt(gA, gB) == 1 {
		goto M
	}
	goto g
q:
	bf = 0
	xX = *(*float64)(unsafe.Add(a, uint32(l2)))
	mV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if mV == 7 {
		goto bg
	}
	l = bf
bh:
	if l == 0 {
		n = bf
		goto bi
	}
	hG = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = hG
bi:
	if n == 0 {
		goto N
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[404])))
	if int32(uint32(W)>>16) != n {
		goto N
	}
	hH = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	bg = c + hH
	bh = W & 65535
	bi = bh << 3
	mW = int64(*(*uint8)(unsafe.Add(a, uint32(bg+bh+bi&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = mW
	xY = *(*float64)(unsafe.Add(a, uint32(bg+bi+W&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = xY
bj:
	de = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = df
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = de
	mZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = m0
	Fn9881(m, l0, b+16, b)
	a = m.M
	hJ = m.ExcPending
	if hJ != 0 {
		goto a
	}
	goto b
f:
	cl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[405]))) = cl
	lX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[406]))) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[407]))) = lY
	cm = 4633078116657397760
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[408]))) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[409]))) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[410]))) = cl
	hd = Fn10154(m, b+6928, b+6912)
	a = m.M
	if hd != 0 {
		goto C
	}
	cn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[411]))) = cn
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[412]))) = lZ
	l4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[413]))) = l4
	co = 4629418941960159232
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[414]))) = co
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[415]))) = co
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[416]))) = cn
	he = Fn10154(m, b+6896, b+6880)
	a = m.M
	if he != 0 {
		goto C
	}
	cp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[417]))) = cp
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[418]))) = l5
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[419]))) = l6
	cq = 4638989091168321536
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[420]))) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[421]))) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[422]))) = cp
	hf = Fn10154(m, b+6720, b+6704)
	a = m.M
	if hf != 0 {
		goto a2
	}
	cr = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[423]))) = cr
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[424]))) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[425]))) = l8
	cs = 4639024275540410368
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[426]))) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[427]))) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[428]))) = cr
	hg = Fn10154(m, b+6592, b+6576)
	a = m.M
	if hg != 0 {
		goto a1
	}
	ct = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = ct
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[430]))) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[431]))) = ma
	cu = 4638953906796232704
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432]))) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[433]))) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[434]))) = ct
	hh = Fn10154(m, b+6464, b+6448)
	a = m.M
	if hh != 0 {
		goto a0
	}
	cv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[435]))) = cv
	mb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[436]))) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[437]))) = mc
	cw = 4635611391447793664
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[438]))) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[439]))) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[440]))) = cv
	hi = Fn10154(m, b+6336, b+6320)
	a = m.M
	if hi != 0 {
		goto aZ
	}
	cx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[441]))) = cx
	md = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[442]))) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[443]))) = me
	cy = 4635681760191971328
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[444]))) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[445]))) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[446]))) = cx
	hj = Fn10154(m, b+6256, b+6240)
	a = m.M
	if hj != 0 {
		goto aY
	}
	cz = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[447]))) = cz
	mf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[448]))) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[449]))) = mg
	cA = 4635752128936148992
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[450]))) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[451]))) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[452]))) = cz
	hk = Fn10154(m, b+6160, b+6144)
	a = m.M
	if hk != 0 {
		goto aX
	}
	cB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[453]))) = cB
	mh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454]))) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455]))) = mi
	cC = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[456]))) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457]))) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = cB
	hl = Fn10154(m, b+6064, b+6048)
	a = m.M
	if hl != 0 {
		goto aW
	}
	cD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[459]))) = cD
	mj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460]))) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = mk
	cE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[462]))) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = cD
	hm = Fn10154(m, b+5872, b+5856)
	a = m.M
	if hm != 0 {
		goto aV
	}
	cF = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[465]))) = cF
	ml = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[466]))) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467]))) = mm
	cG = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[468]))) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[469]))) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[470]))) = cF
	hn = Fn10154(m, b+5744, b+5728)
	a = m.M
	if hn != 0 {
		goto aU
	}
	cH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[471]))) = cH
	mn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[472]))) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[473]))) = mo
	cI = 4634485491540951040
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[474]))) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[475]))) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[476]))) = cH
	ho = Fn10154(m, b+5600, b+5584)
	a = m.M
	if ho != 0 {
		goto aT
	}
	cJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[477]))) = cJ
	mp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[478]))) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479]))) = mq
	cK = 4628011567076605952
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[480]))) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[481]))) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482]))) = cJ
	hp = Fn10154(m, b+5520, b+5504)
	a = m.M
	if hp != 0 {
		goto aS
	}
	cL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[483]))) = cL
	mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[484]))) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[485]))) = ms
	cM = 4635329916471083008
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[486]))) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[487]))) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[488]))) = cL
	hq = Fn10154(m, b+5440, b+5424)
	a = m.M
	if hq != 0 {
		goto I
	}
	cN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[489]))) = cN
	mt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490]))) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491]))) = mu
	cO = 4635118810238550016
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[492]))) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = cN
	hr = Fn10154(m, b+5200, b+5184)
	a = m.M
	if hr != 0 {
		goto aR
	}
	cP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[493]))) = cP
	mv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[494]))) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[495]))) = mw
	cQ = 4627730092099895296
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[496]))) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[497]))) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498]))) = cP
	hs = Fn10154(m, b+5120, b+5104)
	a = m.M
	if hs != 0 {
		goto H
	}
	cR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[499]))) = cR
	mx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[500]))) = mx
	my = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[501]))) = my
	cS = 4627448617123184640
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[502]))) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = cR
	ht = Fn10154(m, b+5088, b+5072)
	a = m.M
	if ht != 0 {
		goto H
	}
	cT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[505]))) = cT
	mz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = mA
	cU = 4624633867356078080
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[508]))) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = cT
	hu = Fn10154(m, b+4992, b+4976)
	a = m.M
	if hu != 0 {
		goto aP
	}
	cV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[511]))) = cV
	mB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[512]))) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[513]))) = mC
	cW = 4639129828656676864
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[514]))) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[515]))) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[516]))) = cV
	hv = Fn10154(m, b+4544, b+4528)
	a = m.M
	if hv != 0 {
		goto aM
	}
	cX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[517]))) = cX
	mD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518]))) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[519]))) = mE
	cY = 4629841154425225216
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[520]))) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[521]))) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[522]))) = cX
	hw = Fn10154(m, b+4256, b+4240)
	a = m.M
	if hw != 0 {
		goto aL
	}
	cZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[523]))) = cZ
	mF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[524]))) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[525]))) = mG
	c0 = 4629700416936869888
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[526]))) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[527]))) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[528]))) = cZ
	hx = Fn10154(m, b+4144, b+4128)
	a = m.M
	if hx != 0 {
		goto aK
	}
	c1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[529]))) = c1
	mH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = mI
	c2 = 4630404104378646528
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[530]))) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = c1
	hy = Fn10154(m, b+4032, b+4016)
	a = m.M
	if hy != 0 {
		goto G
	}
	c3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[531]))) = c3
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = mK
	c4 = 4630544841867001856
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[532]))) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = c3
	hz = Fn10154(m, b+4000, b+3984)
	a = m.M
	if hz != 0 {
		goto G
	}
	c5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[533]))) = c5
	mL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = mM
	c6 = 4631389266797133824
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[534]))) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = c5
	hA = Fn10154(m, b+3904, b+3888)
	a = m.M
	if hA != 0 {
		goto l
	}
	c7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[535]))) = c7
	mN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = mO
	c8 = 4632796641680687104
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[536]))) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = c7
	hB = Fn10154(m, b+3872, b+3856)
	a = m.M
	if hB != 0 {
		goto l
	}
	c9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[537]))) = c9
	mP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = mQ
	da = 4628293042053316608
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[538]))) = da
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = c9
	hC = Fn10154(m, b+3840, b+3824)
	a = m.M
	if hC != 0 {
		goto l
	}
	db = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[539]))) = db
	mR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = mS
	dc = 4631811479262199808
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[540]))) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = db
	hD = Fn10154(m, b+3584, b+3568)
	a = m.M
	if hD == 0 {
		goto aF
	}
	mT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = mU
	Fn10155(m, b+10688, b+3552, 45304, 3314472, 1)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = O
	dd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = dd
	if O == 0 {
		goto bk
	}
	if O != 7 {
		goto D
	}
	xW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	if base.I32_trunc_sat_f64_u(xW) != 0 {
		goto D
	}
bk:
	Fn10017(m, 42, 97192)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	k = base.I32_trunc_sat_f64_u(h)
	f = base.I32_wrap_i64(ck)
	hb = base.B2i32(f != 1)
	if f != 1 {
		goto bl
	}
	if k == 79 {
		goto q
	}
bl:
	if f != 1 {
		goto bm
	}
	if k == 83 {
		goto r
	}
bm:
	hc = base.B2i32(f != 1)
	if f != 1 {
		goto bn
	}
	if k == 78 {
		goto s
	}
bn:
	if f != 1 {
		goto f
	}
	if k == 90 {
		goto ae
	}
	goto f
bg:
	l = base.I32_trunc_sat_f64_u(xX)
	goto bh
N:
	mX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = mY
	Fn9162(m, b+10688, b+32, 290984, 3309576)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	goto bj
bb:
	o = base.I32_trunc_sat_f64_u(xZ)
	goto bc
L:
	m3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = m4
	Fn9162(m, b+10688, b+672, 244960, 3309648)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	goto be
M:
	nd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = ne
	bn = 0
	x1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	nf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if nf == 7 {
		goto bo
	}
	q = bn
bp:
	if q == 0 {
		r = bn
		goto bq
	}
	hR = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = hR
bq:
	if r == 0 {
		goto O
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[541])))
	if int32(uint32(Y)>>16) != r {
		goto O
	}
	hS = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	bo = c + hS
	bp = Y & 65535
	bq = bp << 3
	ng = int64(*(*uint8)(unsafe.Add(a, uint32(bo+bp+bq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = ng
	x2 = *(*float64)(unsafe.Add(a, uint32(bo+bq+Y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = x2
br:
	am = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = am
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = am
	nj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = nm
	Fn9870(m, l0, b+544, b+528, b+512)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	goto b
bf:
	if dk == 0 {
		goto g
	}
	nb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[402])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = nc
	hQ = Fn10003(m, b+576)
	a = m.M
	if hQ == 0 {
		goto g
	}
	goto M
bo:
	q = base.I32_trunc_sat_f64_u(x1)
	goto bp
O:
	nh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = ni
	Fn9162(m, b+10688, b+560, 291000, 3309720)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	goto br
a3:
	s = base.I32_trunc_sat_f64_u(x3)
	goto a4
J:
	np = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = np
	nq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = nq
	Fn9162(m, b+10688, b+816, 244960, 3310368)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	goto a6
a7:
	u = base.I32_trunc_sat_f64_u(x5)
	goto a8
K:
	nB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = nC
	Fn9162(m, b+10688, b+752, 245008, 3310440)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	goto ba
aQ:
	qw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = qw
	qx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = qx
	Fn10155(m, b+10688, b+4656, 245448, 3313392, 1)
	a = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = 37
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = base.F64_convert_i32_u(bz)
	bA = c + bz
	ea = int64(*(*uint8)(unsafe.Add(a, uint32(bA)+144)))
	x7 = *(*float64)(unsafe.Add(a, uint32(bA)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = x7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = ea
	qy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[545]))) = qy
	Fn10157(m, b+10688, b+4640, 242592, 3313464)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ec
	qz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[546]))) = qz
	qA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[547]))) = qA
	qB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548]))) = qB
	qC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[549]))) = qC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[550]))) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[551]))) = eb
	qD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[552]))) = qD
	qE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[553]))) = qE
	Fn9876(m, b+7584, b+4624, b+4608, b+4592, b+4576)
	a = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	qF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[554])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555]))) = qF
	qG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[556])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557]))) = qG
	Fn10015(m, b+4560)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	*(*uint16)(unsafe.Add(a, uint32(w)+6)) = uint16(bD)
	goto aO
F:
	rE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = rE
	rF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = rF
	rG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = rG
	rH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = rH
	Fn10155(m, b+10688, b+3712, 291264, 3314328, 1)
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = aM
	rI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = rI
	rJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = rJ
	rK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = rK
	rL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = rL
	Fn9870(m, l0, b+3696, b+3680, b+3664)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	goto b
aJ:
	if ev == 0 {
		goto h
	}
	rC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = rC
	rD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = rD
	jp = Fn10003(m, b+3728)
	a = m.M
	if jp == 0 {
		goto h
	}
	goto F
k:
	ey = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[558]))) = ey
	r1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = r1
	r2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = r2
	ez = 4633922541587529728
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[559]))) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = ey
	jx = Fn10154(m, b+3392, b+3376)
	a = m.M
	if jx == 0 {
		goto aI
	}
	goto E
aH:
	if ex == 0 {
		goto k
	}
	rZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = rZ
	r0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = r0
	jw = Fn10003(m, b+3408)
	a = m.M
	if jw != 0 {
		goto E
	}
	goto k
aG:
	eJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[560]))) = eJ
	sy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = sy
	sz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = sz
	eK = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[561]))) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = eJ
	jJ = Fn10154(m, b+3104, b+3088)
	a = m.M
	if jJ != 0 {
		goto bs
	}
	eL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[562]))) = eL
	sA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = sA
	sB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = sB
	eM = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[563]))) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = eL
	jK = Fn10154(m, b+3072, b+3056)
	a = m.M
	if jK == 0 {
		goto bt
	}
bs:
	sC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = sC
	sD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = sD
	sE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = sE
	sF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = sF
	Fn10155(m, b+10688, b+3040, 280360, 3314976, 1)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = eN
	sG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = sG
	sH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = sH
	Fn10155(m, b+8544, b+3024, 245536, 3315048, 1)
	a = m.M
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	sI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = sI
	sJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = sJ
	Fn10157(m, b+8528, b+3008, 97528, 3315120)
	a = m.M
	jN = m.ExcPending
	if jN != 0 {
		goto a
	}
	eP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[564]))) = eP
	eQ = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[565]))) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = eP
	sK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = sK
	sL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = sL
	jO = Fn10154(m, b+2992, b+2976)
	a = m.M
	if jO != 0 {
		goto bu
	}
	gG = float64(3)
bv:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = gG
	eR = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = eR
	eS = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[566]))) = eS
	eT = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[567]))) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = eT
	sM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = sM
	sN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = sN
	sO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = sO
	sP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = sP
	sQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = sQ
	Fn9876(m, l0, b+2960, b+2944, b+2928, b+2912)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	goto b
bt:
	eU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[568]))) = eU
	sR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = sR
	sS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = sS
	eV = 4618441417868443648
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[569]))) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = eU
	jQ = Fn10154(m, b+2896, b+2880)
	a = m.M
	if jQ != 0 {
		goto bw
	}
	eW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[570]))) = eW
	sT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = sT
	sU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = sU
	eX = 4619567317775286272
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[571]))) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = eW
	jR = Fn10154(m, b+2864, b+2848)
	a = m.M
	if jR == 0 {
		goto bx
	}
bw:
	sV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = sV
	sW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = sW
	sX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = sX
	sY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = sY
	Fn10155(m, b+10688, b+2832, 269672, 3315192, 1)
	a = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = eY
	sZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = sZ
	s0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = s0
	Fn10155(m, b+8544, b+2816, 245536, 3315264, 1)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	s1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = s1
	s2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = s2
	Fn10157(m, b+8528, b+2800, 97528, 3315336)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	e0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[572]))) = e0
	e1 = 4618441417868443648
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[573]))) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = e0
	s3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = s3
	s4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = s4
	jV = Fn10154(m, b+2784, b+2768)
	a = m.M
	if jV != 0 {
		goto by
	}
	gH = float64(8)
bz:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = gH
	e2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = e2
	e3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[574]))) = e3
	T = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[575]))) = T
	e4 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[576]))) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[577]))) = T
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = e3
	s5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = s5
	s6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = s6
	s7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = s7
	s8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = s8
	s9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = s9
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = e4
	Fn9933(m, l0, b+2752, b+2736, b+2720, b+2704, b+2688)
	a = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	goto b
bu:
	gG = float64(4)
	goto bv
bx:
	ta = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = ta
	tb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = tb
	Fn1479(m, b+10688, b+2672)
	a = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	if 1 < uint64(e5+-1) {
		goto bA
	}
	gI = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	gJ = float64(0)
	if base.F64_gt(gI, gJ)|base.F64_lt(gI, gJ) == 1 {
		goto P
	}
	goto i
by:
	gH = float64(9)
	goto bz
P:
	te = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = te
	tf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = tf
	tg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = tg
	th = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = th
	Fn10155(m, b+10688, b+2640, 267832, 3315408, 1)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aP
	e6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[578]))) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = e6
	e7 = 4638707616191610880
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[579]))) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = aO
	ti = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = ti
	tj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = tj
	Fn9870(m, b+7200, b+2624, b+2608, b+2592)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[580])))
	if 1 < uint64(e8+-1) {
		goto bB
	}
	gK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[581])))
	gL = float64(0)
	if base.F64_gt(gK, gL)|base.F64_lt(gK, gL) == 1 {
		goto Q
	}
	goto d
bA:
	if e5 == 0 {
		goto i
	}
	tc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = tc
	td = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = td
	jY = Fn10003(m, b+2656)
	a = m.M
	if jY == 0 {
		goto i
	}
	goto P
Q:
	tm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = tm
	tn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = tn
	Fn10155(m, b+8544, b+2560, 245536, 3315480, 1)
	a = m.M
	j2 = m.ExcPending
	if j2 != 0 {
		goto a
	}
	to = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = to
	tp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = tp
	Fn10157(m, b+8528, b+2544, 128016, 3315552)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	tq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = tq
	tr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = tr
	ts = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = ts
	tt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = tt
	Fn10155(m, b+8496, b+2528, 262248, 3315624, 1)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	tu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = tu
	tv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = tv
	tw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = tw
	tx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = tx
	j5 = Fn10154(m, b+2512, b+2496)
	a = m.M
	if j5 != 0 {
		goto d
	}
	ty = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = ty
	tz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = tz
	Fn10155(m, b+10688, b+2480, 264904, 3315696, 1)
	a = m.M
	j6 = m.ExcPending
	if j6 != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = e9
	tA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = tA
	tB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = tB
	Fn9881(m, b+7168, b+2464, b+2448)
	a = m.M
	j7 = m.ExcPending
	if j7 != 0 {
		goto a
	}
	fb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[582]))) = fb
	fc = 4638355772470722560
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[583]))) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = fb
	tC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[584])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = tC
	tD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[585])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = tD
	j8 = Fn10154(m, b+2432, b+2416)
	a = m.M
	if j8 == 0 {
		goto d
	}
	tE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = tE
	tF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = tF
	Fn10155(m, b+10688, b+2400, 291328, 3315768, 1)
	a = m.M
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	fd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = fd
	tG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = tG
	tH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = tH
	Fn9881(m, l0, b+2384, b+2368)
	a = m.M
	ka = m.ExcPending
	if ka != 0 {
		goto a
	}
	goto b
bB:
	if e8 == 0 {
		goto d
	}
	tk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[580])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = tk
	tl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[581])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = tl
	j1 = Fn10003(m, b+2576)
	a = m.M
	if j1 == 0 {
		goto d
	}
	goto Q
j:
	ug = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = ug
	uh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = uh
	Fn10157(m, b+10688, b+2160, 368, 3316344)
	a = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = fx
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = fx
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = fw
	ku = Fn10129(m, b+2144, 135208, 5)
	a = m.M
	if ku == 0 {
		goto e
	}
	ui = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = ui
	uj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = uj
	Fn10155(m, b+10688, b+2128, 267952, 3316416, 1)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	fy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = fz
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = fz
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = fy
	uk = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = uk
	ul = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = ul
	Fn9881(m, b+7136, b+2112, b+2096)
	a = m.M
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	fA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[586])))
	if 1 < uint64(fA+-1) {
		goto bC
	}
	gO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[587])))
	gP = float64(0)
	if base.F64_gt(gO, gP)|base.F64_lt(gO, gP) == 1 {
		goto e
	}
R:
	uo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = uo
	up = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = up
	Fn10155(m, b+10688, b+2064, 245536, 3316488, 1)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aQ
	uq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uq
	if aQ == 0 {
		goto S
	}
	if aQ != 7 {
		goto bD
	}
	yc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	if base.I32_trunc_sat_f64_u(yc) == 0 {
		goto S
	}
bD:
	ur = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = ur
	us = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = us
	Fn10157(m, b+10688, b+2048, 97528, 3316560)
	a = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = fC
	fD = 4634485491540951040
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[588]))) = fD
	fE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[589]))) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = fB
	kA = Fn10154(m, b+2032, b+2016)
	a = m.M
	if kA == 0 {
		goto bE
	}
	ut = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = ut
	uu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uu
	uv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = uv
	uw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = uw
	Fn10155(m, b+10688, b+2000, 262600, 3316632, 1)
	a = m.M
	kB = m.ExcPending
	if kB != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aR
	ux = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ux
	uy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = uy
	uz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = uz
	uA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = uA
	Fn9870(m, b+10688, b+1984, b+1968, b+1952)
	a = m.M
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	uB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = uB
	uC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = uC
	Fn9907(m, b+10688, b+1936)
	a = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	uD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = uD
	uE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = uE
	uF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = uF
	uG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = uG
	Fn10155(m, b+10688, b+1920, 291360, 3316704, 1)
	a = m.M
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = fF
	uH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = uH
	uI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uI
	uJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = uJ
	uK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = uK
	Fn10155(m, b+10688, b+1904, 244376, 3316776, 1)
	a = m.M
	kF = m.ExcPending
	if kF != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aT
	uL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = uL
	uM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = uM
	uN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = uN
	uO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = uO
	Fn9870(m, b+10688, b+1888, b+1872, b+1856)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = fI
	uP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = uP
	uQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = uQ
	uR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = uR
	uS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = uS
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = fH
	Fn9870(m, l0, b+1840, b+1824, b+1808)
	a = m.M
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	goto b
az:
	if fv == 0 {
		goto j
	}
	ue = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ue
	uf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = uf
	ks = Fn10003(m, b+2176)
	a = m.M
	if ks != 0 {
		goto e
	}
	goto j
bC:
	if fA == 0 {
		goto R
	}
	um = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[586])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = um
	un = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[587])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = un
	kx = Fn10003(m, b+2080)
	a = m.M
	if kx != 0 {
		goto e
	}
	goto R
m:
	fS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[590]))) = fS
	vl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = vl
	vm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = vm
	fT = 4636033603912859648
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[591]))) = fT
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fT
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fS
	kS = Fn10154(m, b+1552, b+1536)
	a = m.M
	if kS == 0 {
		goto e
	}
	vn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = vn
	vo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = vo
	vp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = vp
	vq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = vq
	Fn10155(m, b+10688, b+1520, 262600, 3317064, 1)
	a = m.M
	kT = m.ExcPending
	if kT != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aX
	vr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = vr
	vs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = vs
	vt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = vt
	vu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = vu
	Fn9870(m, b+10688, b+1504, b+1488, b+1472)
	a = m.M
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
	vv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = vv
	vw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = vw
	vx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = vx
	vy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = vy
	Fn10155(m, b+10688, b+1456, 291064, 3317136, 1)
	a = m.M
	kV = m.ExcPending
	if kV != 0 {
		goto a
	}
	fU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = fU
	vz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = vz
	vA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = vA
	vB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = vB
	vC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = vC
	Fn10155(m, b+10688, b+1440, 244376, 3317208, 1)
	a = m.M
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aZ
	vD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = vD
	vE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = vE
	vF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = vF
	vG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = vG
	Fn9870(m, b+10688, b+1424, b+1408, b+1392)
	a = m.M
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
	fW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = fX
	fY = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[592]))) = fY
	fZ = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[593]))) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fY
	vH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = vH
	vI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = vI
	vJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = vJ
	vK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = vK
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fW
	Fn9876(m, l0, b+1376, b+1360, b+1344, b+1328)
	a = m.M
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	goto b
S:
	Fn10017(m, 42, 96968)
	a = m.M
	kR = m.ExcPending
	if kR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	uT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = uT
	uU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = uU
	Fn1479(m, b+10688, b+1792)
	a = m.M
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	if 1 < uint64(fJ+-1) {
		goto bF
	}
	gQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	gR = float64(0)
	if base.F64_gt(gQ, gR)|base.F64_lt(gQ, gR) != 1 {
		goto m
	}
bG:
	if bG == 0 {
		goto T
	}
	uX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = uX
	uY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = uY
	Fn10155(m, b+10688, b+1760, 264792, 3316848, 1)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = fL
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = fL
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fK
	uZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = uZ
	u0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = u0
	Fn9881(m, b+7104, b+1744, b+1728)
	a = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	fM = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[594]))) = fM
	fN = 4633781804099174400
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[595]))) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = fN
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = fM
	u1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[596])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = u1
	u2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[597])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = u2
	kM = Fn10154(m, b+1712, b+1696)
	a = m.M
	if kM == 0 {
		goto T
	}
	u3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = u3
	u4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = u4
	u5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = u5
	u6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = u6
	Fn10155(m, b+10688, b+1680, 291392, 3316920, 1)
	a = m.M
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	fO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = fP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = fP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = fO
	u7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = u7
	u8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = u8
	u9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = u9
	va = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = va
	Fn10155(m, b+10688, b+1664, 244376, 3316992, 1)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aV
	vb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = vb
	vc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = vc
	vd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = vd
	ve = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ve
	Fn9870(m, b+10688, b+1648, b+1632, b+1616)
	a = m.M
	kP = m.ExcPending
	if kP != 0 {
		goto a
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = fR
	vf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = vf
	vg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = vg
	vh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = vh
	vi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = vi
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fR
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fQ
	Fn9870(m, l0, b+1600, b+1584, b+1568)
	a = m.M
	kQ = m.ExcPending
	if kQ != 0 {
		goto a
	}
	goto b
bF:
	if fJ == 0 {
		goto m
	}
	uV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = uV
	uW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = uW
	kJ = Fn10003(m, b+1776)
	a = m.M
	if kJ == 0 {
		goto m
	}
	goto bG
T:
	vj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = vj
	vk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = vk
	goto b
c:
	wk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = wk
	wl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = wl
	goto b
aA:
	if f2 == 0 {
		goto c
	}
	vN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = vN
	vO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = vO
	k0 = Fn10003(m, b+1280)
	a = m.M
	if k0 == 0 {
		goto c
	}
	goto aB
aC:
	if f5 == 0 {
		goto B
	}
	vT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = vT
	vU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = vU
	k3 = Fn10003(m, b+1216)
	a = m.M
	if k3 != 0 {
		goto c
	}
	goto B
w:
	bI = 0
	yd = *(*float64)(unsafe.Add(a, uint32(l2)))
	wC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if wC == 7 {
		goto bH
	}
	x = bI
bI:
	if x == 0 {
		y = bI
		goto bJ
	}
	lh = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = lh
bJ:
	if y == 0 {
		goto U
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[598])))
	if int32(uint32(ac)>>16) != y {
		goto U
	}
	li = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	bJ = c + li
	bK = ac & 65535
	bL = bK << 3
	wD = int64(*(*uint8)(unsafe.Add(a, uint32(bJ+bK+bL&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = wD
	ye = *(*float64)(unsafe.Add(a, uint32(bJ+bL+ac&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = ye
bK:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = a3
	wG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = wG
	if base.I32_wrap_i64(a3) != 4 {
		goto bL
	}
	gi = 4647714815446351872
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[599]))) = gi
	gj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[600]))) = gj
	wH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = wH
	wI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = wI
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gi
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gj
	Fn9070(m, b+10688, 6, b+416, b+400)
	a = m.M
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	wJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = wJ
	wK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = wK
	yf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	bb = yf
bM:
	wN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = wN
	wO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = wO
	g1 = float64(0)
	if base.F64_gt(bb, g1)|base.F64_lt(bb, g1) != 1 {
		goto bN
	}
	bP = 0
	yg = *(*float64)(unsafe.Add(a, uint32(l2)))
	wP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if wP == 7 {
		goto bO
	}
	z = bP
bP:
	if z == 0 {
		A = bP
		goto bQ
	}
	lm = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = lm
bQ:
	if A == 0 {
		goto V
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[601])))
	if int32(uint32(ad)>>16) != A {
		goto V
	}
	ln = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	bQ = c + ln
	bR = ad & 65535
	bS = bR << 3
	wQ = int64(*(*uint8)(unsafe.Add(a, uint32(bQ+bR+bS&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = wQ
	yh = *(*float64)(unsafe.Add(a, uint32(bQ+bS+ad&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = yh
bR:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = a4
	wT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = wT
	wU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = wU
	wV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = wV
	wW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = wW
	Fn9870(m, l0, b+368, b+352, b+336)
	a = m.M
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	goto b
am:
	if gh == 0 {
		goto x
	}
	wA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = wA
	wB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = wB
	lg = Fn10003(m, b+464)
	a = m.M
	if lg == 0 {
		goto x
	}
	goto w
bH:
	x = base.I32_trunc_sat_f64_u(yd)
	goto bI
U:
	wE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = wE
	wF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = wF
	Fn9162(m, b+10688, b+448, 244056, 3309792)
	a = m.M
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	goto bK
bL:
	if a3 == 1 {
		bM = b + 8592
		goto bS
	}
	wL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = wL
	wM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = wM
	Fn9067(m, b+10688, b+432)
	a = m.M
	ll = m.ExcPending
	if ll != 0 {
		goto a
	}
	bM = b + 10688
bS:
	g = *(*float64)(unsafe.Add(a, uint32(bM)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto bT
	}
	bO = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
bU:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = 1
	g0 = base.F64_convert_i32_u(bO & 512)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = g0
	bb = g0
	goto bM
bT:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		bN = 0
		goto bV
	}
	gY = float64(4.294967296e+09)
	ba = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), gY)), g)
	if base.F64_lt(ba, float64(0)) != 0 {
		goto bW
	}
	gZ = ba
bX:
	bN = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gZ))
bV:
	bO = bN
	goto bU
bW:
	gZ = base.F64_add(ba, gY)
	goto bX
bN:
	bT = 0
	yi = *(*float64)(unsafe.Add(a, uint32(l2)))
	wX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if wX == 7 {
		goto bY
	}
	B = bT
bZ:
	if B == 0 {
		C = bT
		goto b0
	}
	lq = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = lq
b0:
	if C == 0 {
		goto W
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[602])))
	if int32(uint32(ae)>>16) != C {
		goto W
	}
	lr = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	bU = c + lr
	bV = ae & 65535
	bW = bV << 3
	wY = int64(*(*uint8)(unsafe.Add(a, uint32(bU+bV+bW&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = wY
	yj = *(*float64)(unsafe.Add(a, uint32(bU+bW+ae&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = yj
b1:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))) = a6
	gk = 4681780434453921792
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[603]))) = gk
	gl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[604]))) = gl
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a6
	w1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = w1
	w2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = w2
	w3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = w3
	w4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = w4
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gl
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gk
	Fn9876(m, l0, b+304, b+288, b+272, b+256)
	a = m.M
	lt = m.ExcPending
	if lt != 0 {
		goto a
	}
	goto b
bO:
	z = base.I32_trunc_sat_f64_u(yg)
	goto bP
V:
	wR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = wR
	wS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = wS
	Fn9162(m, b+10688, b+384, 291040, 3309864)
	a = m.M
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	goto bR
bY:
	B = base.I32_trunc_sat_f64_u(yi)
	goto bZ
W:
	wZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = wZ
	w0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = w0
	Fn9162(m, b+10688, b+320, 245008, 3309936)
	a = m.M
	ls = m.ExcPending
	if ls != 0 {
		goto a
	}
	goto b1
an:
	D = base.I32_trunc_sat_f64_u(yk)
	goto ao
y:
	w9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = w9
	xa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = xa
	Fn9162(m, b+10688, b+240, 245448, 3310008)
	a = m.M
	lw = m.ExcPending
	if lw != 0 {
		goto a
	}
	goto aq
ar:
	F = base.I32_trunc_sat_f64_u(yn)
	goto as
z:
	xg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = xg
	xh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = xh
	Fn9162(m, b+10688, b+208, 245536, 3310152)
	a = m.M
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
	goto au
av:
	H = base.I32_trunc_sat_f64_u(yp)
	goto aw
A:
	xu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = xu
	xv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = xv
	Fn9162(m, b+10688, b+112, 245008, 3310296)
	a = m.M
	lF = m.ExcPending
	if lF != 0 {
		goto a
	}
	goto ay
af:
	J = base.I32_trunc_sat_f64_u(yr)
	goto ag
t:
	xE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = xE
	xF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = xF
	Fn9162(m, b+10688, b+944, 291064, 3310512)
	a = m.M
	lJ = m.ExcPending
	if lJ != 0 {
		goto a
	}
	goto ai
aj:
	L = base.I32_trunc_sat_f64_u(yt)
	goto ak
u:
	xI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = xI
	xJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = xJ
	Fn9162(m, b+10688, b+928, 244960, 3310584)
	a = m.M
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	goto v
	goto v
}
func Fn8487(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var hv, b, hw, hx, c, i, e, hy, bE, bF, bG, hz, hA, hB, hC, hD int32
	var hE, bH, bI, bJ, bK, q, hF, bL, hG, hH, hI, bM, bN, bO, bP, r int32
	var hJ, bQ, hK, hL, hM, ai, aj, bR, bS, hN, hO, bT, bU, hP, bV, s int32
	var hQ, bW, hR, hS, hT, bX, bY, bZ, b0, hU, hV, hW, hX, b1, b2, hY int32
	var hZ, h0, h1, h2, h3, b3, b4, b5, aY, aZ, f, L, b6, h4, h5, h6 int32
	var a0, h7, h8, h9, b7, ia, ib, T, b8, ak, ic, id, ie, ig, ih, ii int32
	var al, ij, ik, il, im, in, io, ip, b9, a1, ca, a2, iq, a3, a4, U int32
	var am, ir, is, it, cb, iu, iv, iw, ix, iy, iz, iA, iB, cc, cd, iC int32
	var iD, iE, an, ao, ce, iF, iG, iH, cf, iI, iJ, iK, iL, iM, iN, iO int32
	var iP, cg, ch, ci, cj, j, iQ, ck, iR, iS, iT, cl, cm, cn, co, k int32
	var iU, cp, iV, iW, ap, aq, cq, iX, iY, cr, cs, iZ, ct, l, i0, cu int32
	var i1, i2, i3, i4, V, t, N, cv, cw, i5, i6, i7, cx, cy, w, cz int32
	var a5, i8, i9, ja, jb, jc, jd, je, cA, a6, cB, O, jf, cC, cD, jg int32
	var P, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, a7, cE, cF, jr, js int32
	var jt, ju, a8, cG, cH, jv, jw, jx, ar, as, cI, jy, jz, jA, jB, jC int32
	var jD, cJ, cK, cL, cM, cN, jE, jF, jG, jH, jI, jJ, jK, a9, jL, cO int32
	var at, jM, jN, jO, cP, au, cQ, cR, ba, jP, jQ, W, cS, cT, jR, jS int32
	var jT, cU, cV, cW, cX, cY, jU, cZ, c0, c1, bb, jV, bc, jW, jX, jY int32
	var jZ, j0, j1, j2, j3, j4, j5, j6, bd, c2, be, c3, c4, g, c5, j7 int32
	var j8, j9, bf, ka, kb, kc, c6, kd, ke, kf, X, n, bg, kg, c7, c8 int32
	var kh, ki, kj, c9, bh, da, Q, kk, db, kl, km, kn, Y, ko, kp, kq int32
	var kr, ks, kt, ku, kv, kw, kx, ky, dc, kz, dd, kA, de, kB, kC, kD int32
	var kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, df, bi, kP, dg, kQ int32
	var dh, h, kR, kS, di, kT, kU, kV, kW, kX, av, aw, dj, kY, kZ, k0 int32
	var k1, k2, k3, k4, bj, k5, dk, ax, k6, k7, k8, dl, ay, dm, dn, bk int32
	var k9, la, Z, do, dp, lb, lc, ld, dq, dr, ds, dt, du, le, dv, dw int32
	var lf, lg, lh, dx, dy, li, lj, lk, dz, dA, x, dB, bl, ll, lm, ln int32
	var lo, lp, lq, lr, dC, bm, dD, R, ls, dE, lt, lu, lv, lw, lx, ly int32
	var lz, lA, lB, lC, lD, lE, bn, az, lF, lG, lH, lI, lJ, bo, aA, lK int32
	var lL, lM, lN, aB, aC, dF, lO, lP, lQ, lR, lS, lT, dG, dH, dI, dJ int32
	var dK, lU, lV, lW, lX, lY, lZ, l4, l5, bp, l6, dL, aD, l7, l8, l9 int32
	var dM, aE, dN, dO, bq, ma, mb, aa, dP, dQ, mc, md, me, dR, dS, dT int32
	var dU, dV, mf, dW, dX, mg, mh, mi, mj, mk, ml, mm, mn, mo, mp, mq int32
	var mr, ms, mt, mu, mv, mw, mx, y int32
	var d, dY, dZ, my, mz, d0, d1, d2, d3, aF, mA, d4, mB, mC, mD, mE int64
	var d5, d6, mF, mG, mH, mI, mJ, d7, mK, mL, mM, mN, mO, mP, mQ, mR int64
	var mS, mT, mU, mV, d8, mW, mX, mY, mZ, m0, d9, m1, m2, m3, ea, eb int64
	var m4, m5, m6, m7, m8, ec, m9, na, nb, nc, nd, ne, nf, ng, nh, ed int64
	var ni, nj, nk, nl, nm, ee, nn, no, ef, np, nq, nr, ns, nt, nu, nv int64
	var nw, nx, ny, nz, nA, nB, nC, nD, eg, eh, nE, ei, nF, nG, ej, ek int64
	var z, nH, nI, A, el, em, nJ, nK, nL, nM, nN, en, nO, eo, ep, nP int64
	var nQ, nR, nS, nT, nU, o, B, eq, er, nV, nW, nX, nY, nZ, n0, es int64
	var n1, n2, n3, n4, n5, n6, et, n7, n8, n9, oa, aG, ob, eu, ev, br int64
	var bs, oc, od, oe, of, og, oh, oi, oj, ew, ok, ol, om, on, oo, op int64
	var oq, ex, ey, ez, eA, or, os, ot, ou, ov, ow, p, bt, eB, ox, oy int64
	var oz, oA, eC, oB, oC, oD, oE, oF, oG, oH, eD, oI, eE, eF, eG, eH int64
	var oJ, oK, oL, oM, oN, oO, oP, oQ, eI, oR, oS, oT, oU, oV, oW, oX int64
	var oY, oZ, o0, o1, o2, o3, o4, o5, o6, o7, o8, o9, eJ, pa, pb, pc int64
	var pd, pe, eK, pf, pg, ph, pi, pj, pk, pl, eL, eM, pm, pn, po, eN int64
	var pp, pq, pr, ps, pt, pu, pv, pw, px, py, pz, eO, eP, pA, eQ, pB int64
	var pC, pD, C, bu, eR, pE, pF, pG, eS, eT, pH, pI, D, pJ, pK, pL int64
	var pM, pN, pO, pP, pQ, pR, pS, pT, pU, pV, pW, pX, pY, eU, eV, pZ int64
	var eW, p0, p1, p2, p3, p4, p5, eX, p6, p7, p8, p9, qa, qb, qc, qd int64
	var qe, qf, qg, eY, qh, qi, qj, qk, ql, qm, qn, eZ, e0, e1, e2, aH int64
	var qo, aI, qp, qq, qr, qs, qt, qu, e3, e4, e5, e6, qv, qw, qx, qy int64
	var qz, qA, qB, qC, qD, qE, qF, qG, qH, qI, aJ, qJ, aK, qK, qL, qM int64
	var qN, qO, qP, e7, e8, e9, fa, qQ, qR, qS, qT, qU, qV, qW, qX, fb int64
	var qY, qZ, q0, q1, q2, q3, q4, fc, q5, q6, q7, q8, q9, fd, ra, rb int64
	var rc, rd, aL, fe, ff, re, rf, rg, rh, ri, fg, fh, aM, rj, rk, rl int64
	var rm, rn, ro, rp, rq, fi, rr, rs, rt, ru, rv, fj, fk, rw, rx, ry int64
	var rz, rA, rB, fl, rC, rD, rE, rF, rG, rH, rI, rJ, rK, rL, rM, rN int64
	var rO, rP, rQ, rR, rS, rT, rU, rV, rW, rX, rY, rZ, r0, r1, r2, r3 int64
	var r4, r5, r6, r7, r8, r9, sa, sb, sc, sd, se, sf, sg, sh, si, sj int64
	var sk, sl, sm, sn, so, sp, sq, sr, ss, fm, fn, st, su, fo, fp, fq int64
	var E, sv, sw, sx, sy, F, fr, fs, sz, sA, sB, sC, sD, ft, fu, sE int64
	var fv, sF, sG, sH, G, bv, sI, sJ, fw, sK, fx, fy, bw, bx, fz, fA int64
	var sL, sM, sN, sO, sP, fB, sQ, sR, sS, sT, sU, sV, sW, sX, sY, sZ int64
	var s0, fC, s1, s2, s3, s4, s5, s6, s7, fD, s8, s9, ta, tb, tc, fE int64
	var td, te, tf, tg, ab, fF, th, ti, aN, tj, fG, fH, fI, fJ, tk, tl int64
	var tm, tn, to, tp, aO, tq, tr, ts, tt, tu, tv, tw, tx, ty, tz, fK int64
	var tA, tB, fL, fM, fN, fO, tC, tD, tE, tF, tG, tH, tI, tJ, fP, tK int64
	var tL, tM, tN, tO, tP, tQ, fQ, S, fR, fS, fT, fU, tR, tS, aP, tT int64
	var tU, tV, tW, tX, tY, tZ, t0, t1, t2, t3, t4, t5, t6, t7, t8, fV int64
	var t9, ua, ub, fW, fX, fY, fZ, uc, ud, ue, uf, ug, uh, f0, ui, uj int64
	var uk, f1, f2, ul, um, un, uo, up, uq, ur, us, f3, f4, ut, uu, f5 int64
	var f6, uv, uw, ux, uy, f7, uz, uA, uB, uC, uD, uE, uF, uG, uH, uI int64
	var uJ, uK, uL, uM, uN, uO, uP, uQ, uR, uS, uT, uU, uV, uW, uX, uY int64
	var uZ, u0, u1, u2, u3, u4, u5, u6, u7, u8, u9, va, vb, vc, vd, ve int64
	var vf, f8, vg, f9, ga, by, bz, gb, gc, H, vh, vi, vj, vk, vl, vm int64
	var vn, vo, vp, vq, vr, vs, vt, vu, vv, vw, vx, vy, gd, ge, vz, gf int64
	var vA, vB, vC, vD, vE, vF, vG, vH, vI, vJ, gg, vK, vL, vM, vN, vO int64
	var vP, vQ, vR, vS, vT, vU, gh, vV, vW, vX, vY, vZ, v0, v1, gi, gj int64
	var gk, gl, aQ, v2, aR, v3, v4, v5, v6, v7, v8, gm, gn, gp, gq, v9 int64
	var wa, wb, wc, wd, we, wf, wg, wh, wi, wj, wk, wl, wm, aS, wn, aT int64
	var wo, wp, wq, wr, ws, wt, gr, gs, gt, gu, wu, wv, ww, wx, wy, wz int64
	var wA, wB, gv, wC, wD, wE, wF, wG, wH, wI, wJ, gw, wK, wL, wM, wN int64
	var wO, gx, wP, wQ, wR, wS, aU, gy, gz, wT, wU, wV, wW, wX, gA, gB int64
	var aV, wY, wZ, w0, w1, w2, w3, w4, w5, gC, w6, w7, w8, w9, xa, gD int64
	var gE, xb, xc, gF, gG, xd, xe, xf, xg, gH, xh, xi, xj, xk, xl, xm int64
	var xn, xo, xp, xq, xr, xs, xt, xu, xv, xw, xx, xy, xz, xA, xB, xC int64
	var xD, xE, xF, xG, xH, xI, xJ, xK, xL, xM, xN, xO, xP, xQ, xR, xS int64
	var xT, xU, xV, gI, gJ, gK, xW, xX, xY, aW, xZ, aX, x0, x1, x2, x3 int64
	var x4, x5, gL, gM, gN, gO, x6, x7, x8, x9, ya, yb, yc, yd int64
	var ye, yf, yg, gP, gQ, yh, gR, yi, yj, gS, yk, yl, ym, yn, yo, yp float64
	var gT, gU, yq, yr, ys, gV, gW, yt, yu, yv, yw, gX, gY, gZ, g0, yx float64
	var yy, g1, g2, yz, yA, yB, g3, yC, yD, yE, g4, yF, yG, yH, yI, yJ float64
	var yK, yL, u, yM, yN, g5, yO, yP, g6, yQ, yR, yS, yT, yU, g7, g8 float64
	var yV, yW, g9, yX, ac, yY, yZ, I, ad, y0, y1, ha, bA, hb, y2, y3 float64
	var hc, hd, y4, v, y5, he, y6, y7, bB, hf, y8, y9, hg, hh, za, zb float64
	var hi, hj, zc, hk, zd, ze, zf, zg, zh, ae, zi, zj, J, af, zk, zl float64
	var hl, bC, hm, zm, zn, hn, zo, zp, ho, zq, zr, zs, zt, zu, hp, hq float64
	var zv, zw, hr, zx, ag, zy, zz, K, ah, zA, zB, hs, bD, ht, zC, hu float64
	var zD float64
	_, _ = ie, im
	hv = m.G0
	b = hv - 8288
	m.G0 = b
	if 33030144 <= uint32(b+6224) {
		goto N
	}
	hw = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(hw-(b+6224)) < 131073 {
		goto N
	}
	Fn8678(m, b+6224)
	a = m.M
	hx = m.ExcPending
	if hx != 0 {
		goto a
	}
N:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[352]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[347]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[449]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[448]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[452]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[451]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[333]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[340]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[339]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[342]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[341]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[321]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[322]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[324]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[323]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[466]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[470]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[469]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[277]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = d
	c = *(*int32)(unsafe.Add(a, _consts[3]))
	i = Fn10114(m, l1, 5)
	a = m.M
	e = c + i
	ye = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = ye
	dY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(dY)
	if uint32(base.I32_wrap_i64(dY)) < 3 {
		goto aA
	}
	Fn10056(m, i)
	a = m.M
aA:
	yf = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = yf
	dZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(dZ)
	if uint32(base.I32_wrap_i64(dZ)) < 3 {
		goto aB
	}
	Fn10056(m, i)
	a = m.M
aB:
	my = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197]))) = my
	mz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = mz
	Fn10157(m, b+6192, b+4848, 3152, 5607168)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[352])))
	d1 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[352]))) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[351]))) = base.F64_convert_i32_u(bE)
	bF = *(*int32)(unsafe.Add(a, uint32(c+bE)))
	bG = c + bF
	d3 = int64(*(*uint8)(unsafe.Add(a, uint32(bG)+uint32(_consts[605]))))
	yg = *(*float64)(unsafe.Add(a, uint32(bG)+uint32(_consts[606])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[448]))) = yg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = d1
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[292]))) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[291]))) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350]))) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349]))) = d2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[347]))) = base.F64_convert_i32_u(bF)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[449]))) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199]))) = d3
	mA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[448])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198]))) = mA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200]))) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202]))) = d2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201]))) = d0
	Fn9870(m, b+5664, b+4832, b+4816, b+4800)
	a = m.M
	hz = m.ExcPending
	if hz != 0 {
		goto a
	}
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[289])))
	if 1 < uint64(d4+-1) {
		goto aC
	}
	gP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[290])))
	gQ = float64(0)
	if base.F64_gt(gP, gQ)|base.F64_lt(gP, gQ) != 1 {
		goto h
	}
aD:
	bX = 0
	bY = Fn10106(m, bX, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+bY))) = bX
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[351]))) = base.F64_convert_i32_u(bZ)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[352]))) = 37
	b0 = c + bZ
	yp = *(*float64)(unsafe.Add(a, uint32(b0)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[347]))) = yp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[320]))) = base.F64_convert_i32_u(bY)
	ed = int64(*(*uint8)(unsafe.Add(a, uint32(b0)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206]))) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = ed
	ni = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[347])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205]))) = ni
	Fn10157(m, b+6160, b+4768, 724328, 5607456)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	nj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[449])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208]))) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[448])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207]))) = nk
	Fn10157(m, b+6144, b+4752, 721928, 5607528)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[452])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = nm
	Fn10157(m, b+6128, b+4736, 473728, 5607600)
	a = m.M
	hW = m.ExcPending
	if hW != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334])))
	if 1 < uint64(ee+-1) {
		goto aE
	}
	gT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[333])))
	gU = float64(0)
	if base.F64_gt(gT, gU)|base.F64_lt(gT, gU) == 1 {
		goto O
	}
P:
	sh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[340]))) = sh
	si = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[339]))) = si
	Fn9120(m, b+8272, 2)
	a = m.M
	sj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[342]))) = sj
	sk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[341]))) = sk
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[340])))
	if j2 == 0 {
		goto aF
	}
	sl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = sl
	sm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = sm
	sn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[341])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = sn
	so = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[342])))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = so
	Fn9166(m, b+8272, b+2800, 3152, b+2784, 5609616, 1)
	a = m.M
	j3 = m.ExcPending
	if j3 != 0 {
		goto a
	}
	sp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = sp
	sq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = sq
	sr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = sr
	ss = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350])))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = ss
	Fn9045(m, b+6112, b+2768)
	a = m.M
	j4 = m.ExcPending
	if j4 != 0 {
		goto a
	}
	fm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[342]))) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[341]))) = fm
	fn = int64(*(*uint32)(unsafe.Add(a, uint32(b)+uint32(_consts[340]))))
	if fn == 72 {
		goto aG
	}
	st = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = st
	su = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[340])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = su
	Fn9115(m, b+8272, b+2752)
	a = m.M
	j5 = m.ExcPending
	if j5 != 0 {
		goto a
	}
	fo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[342]))) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[341]))) = fp
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = fp
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = fo
	Fn10116(m, b+2736)
	a = m.M
aG:
	j6 = 0
	bd = *(*int32)(unsafe.Add(a, _consts[12]))
	y2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[339])))
	c2 = base.I32_trunc_sat_f64_u(y2)
	be = c + c2
	c3 = int32(*(*uint8)(unsafe.Add(a, _consts[607])))
	fq = fn
	c4 = j6
aH:
	g = c4
d:
	if fq&4294967295 != 72 {
		goto aI
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(be)))
	if c5 <= g {
		goto i
	}
	if uint32(c5) <= uint32(g) {
		goto j
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(be)+8))
	if uint32(j7) <= uint32(g) {
		goto j
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(be)+4))
	E = *(*int64)(unsafe.Add(a, uint32(c+j8+g<<3)))
	if E == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(E) {
		goto aJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432]))) = E
k:
	fu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = fu
	sE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457]))) = sE
	if base.I32_wrap_i64(fu) != 0 {
		goto aK
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[259]))) = base.F64_convert_i32_u(c2)
	fv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[260]))) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = fv
	sF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = sF
	Fn9424(m, b+8272, b+2528, g)
	a = m.M
	kf = m.ExcPending
	if kf != 0 {
		goto a
	}
	sG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = sG
	sH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457]))) = sH
aK:
	X = b + 6048
	n = g + 1
l:
	G = *(*int64)(unsafe.Add(a, uint32(X)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455]))) = G
	bv = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454]))) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = G
	*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(G)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304]))) = bv
	v = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[304])))
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303]))) = G
	bg = base.I32_wrap_i64(G)
	if uint32(bg) < 3 {
		goto aL
	}
	Fn10056(m, i)
	a = m.M
aL:
	sI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455])))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = sI
	sJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454])))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = sJ
	kg = Fn10129(m, b+2512, 2752, 9)
	a = m.M
	if kg != 0 {
		g = n
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = 37
	c7 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[457]))) = base.F64_convert_i32_u(c7)
	c8 = c + c7
	fw = int64(*(*uint8)(unsafe.Add(a, uint32(c8)+32)))
	y5 = *(*float64)(unsafe.Add(a, uint32(c8)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = y5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = fw
	sK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = sK
	Fn10157(m, b+8272, b+2496, 724328, 5609688)
	a = m.M
	kh = m.ExcPending
	if kh != 0 {
		goto a
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = fx
	Fn10157(m, b+8272, b+2480, 721928, 5609760)
	a = m.M
	ki = m.ExcPending
	if ki != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317]))) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327]))) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bw
	Fn10157(m, b+8272, b+2464, 455464, 5609832)
	a = m.M
	kj = m.ExcPending
	if kj != 0 {
		goto a
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = fA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332]))) = fz
	sL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460]))) = sL
	sM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = sM
	c9 = 0
	bh = 2
	da = Fn10106(m, c9, bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+da))) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = 72
	he = base.F64_convert_i32_u(da)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = he
	Fn9120(m, b+8272, bh)
	a = m.M
	sN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = sN
	sO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = sO
	y6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[297])))
	Q = c + base.I32_trunc_sat_f64_u(y6)
	y7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[460])))
	*(*float64)(unsafe.Add(a, uint32(Q)+24)) = y7
	sP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461])))
	*(*uint8)(unsafe.Add(a, uint32(Q)+16)) = uint8(sP)
	kk = 72
	*(*uint8)(unsafe.Add(a, uint32(Q)+17)) = uint8(kk)
	*(*float64)(unsafe.Add(a, uint32(Q)+32)) = he
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(bh)
	db = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[608])))
	if db != 0 {
		goto aM
	}
	kl = Fn10115(m, 756504)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[263]))) = base.F64_convert_i32_u(kl)
	fB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[264]))) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = fB
	sQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = sQ
	sR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = sR
	sS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = sS
	Fn9394(m, b+8272, b+2448, 2502024, b+2432)
	a = m.M
	km = m.ExcPending
	if km != 0 {
		goto a
	}
aN:
	sT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = sT
	sU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = sU
	sV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = sV
	sW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = sW
	sX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = sX
	sY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = sY
	sZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = sZ
	s0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = s0
	Fn9876(m, b+5776, b+2416, b+2400, b+2384, b+2368)
	a = m.M
	kn = m.ExcPending
	if kn != 0 {
		goto a
	}
	bB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[310])))
	*(*float64)(unsafe.Add(a, uint32(e)+72)) = bB
	Y = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[309])))
	*(*uint8)(unsafe.Add(a, uint32(e)+80)) = uint8(Y)
	if uint32(Y) <= 2 {
		goto Q
	}
	Fn10056(m, i)
	a = m.M
	if Y != 33 {
		goto Q
	}
	ko = *(*int32)(unsafe.Add(a, _consts[609]))
	if ko != 0 {
		hf = float64(87832)
		goto aO
	}
	kp = Fn9365(m)
	a = m.M
	kq = m.ExcPending
	if kq != 0 {
		goto a
	}
	hf = base.F64_convert_i32_u(kp)
aO:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[257]))) = hf
	fC = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[258]))) = fC
	s1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = s1
	s2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = s2
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = fC
	s3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = s3
	Fn9164(m, b+8272, b+2336, b+2320)
	a = m.M
	kr = m.ExcPending
	if kr != 0 {
		goto a
	}
aP:
	y8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	if base.F64_ne(y8, float64(0)) != 0 {
		goto aQ
	}
	s6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = s6
	s7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = s7
	Fn10157(m, b+8272, b+2304, 710344, 5609904)
	a = m.M
	ku = m.ExcPending
	if ku != 0 {
		goto a
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = fD
	s8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457]))) = s8
	if base.I32_wrap_i64(fD) != 72 {
		goto aR
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = 1
	y9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[457])))
	kv = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(y9))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = base.F64_convert_i32_u(kv)
aS:
	fE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314])))
	if 1 < uint64(fE+-1) {
		goto aT
	}
	hg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[313])))
	hh = float64(0)
	if base.F64_gt(hg, hh)|base.F64_lt(hg, hh) == 1 {
		goto R
	}
S:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = 37
	dx = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[457]))) = base.F64_convert_i32_u(dx)
	dy = c + dx
	f8 = int64(*(*uint8)(unsafe.Add(a, uint32(dy)+32)))
	zm = *(*float64)(unsafe.Add(a, uint32(dy)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = zm
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = f8
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = f8
	vg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = vg
	Fn10157(m, b+8272, b+1440, 724344, 5610552)
	a = m.M
	li = m.ExcPending
	if li != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = f9
	Fn10157(m, b+8272, b+1424, 721928, 5610624)
	a = m.M
	lj = m.ExcPending
	if lj != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317]))) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327]))) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = by
	Fn10157(m, b+8272, b+1408, 455464, 5610696)
	a = m.M
	lk = m.ExcPending
	if lk != 0 {
		goto a
	}
	gb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332]))) = gb
	dz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[350])))
	if dz != 72 {
		goto aU
	}
	if G != 1 {
		goto m
	}
	if base.F64_gt(v, float64(-1)) == 0 {
		goto T
	}
	if base.F64_lt(v, float64(4.294967296e+09)) == 0 {
		goto T
	}
	x = base.I32_trunc_sat_f64_u(v)
aV:
	if 2147483646 < uint32(x) {
		goto U
	}
	if base.F64_ne(v, base.F64_convert_i32_u(x)) != 0 {
		goto U
	}
	zn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	dB = base.I32_trunc_sat_f64_u(zn)
	bl = c + dB
	ll = *(*int32)(unsafe.Add(a, uint32(bl)))
	if uint32(ll) <= uint32(x) {
		goto n
	}
	lm = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	if uint32(lm) <= uint32(x) {
		goto n
	}
	ln = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	H = *(*int64)(unsafe.Add(a, uint32(c+ln+x<<3)))
	if H == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(H) {
		goto aW
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432]))) = H
o:
	ge = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = ge
	vz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = vz
	if base.I32_wrap_i64(ge) != 0 {
		goto aX
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[227]))) = base.F64_convert_i32_u(dB)
	gf = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228]))) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = gf
	vA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = vA
	Fn9424(m, b+8272, b+1296, x)
	a = m.M
	lr = m.ExcPending
	if lr != 0 {
		goto a
	}
	vB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = vB
	vC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = vC
aX:
	vD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = vD
	vE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460]))) = vE
p:
	vF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = vF
	vG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = vG
	dC = 0
	bm = 2
	dD = Fn10106(m, dC, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+dD))) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = 72
	hn = base.F64_convert_i32_u(dD)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = hn
	Fn9120(m, b+8272, bm)
	a = m.M
	vH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = vH
	vI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306]))) = vI
	zo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[305])))
	R = c + base.I32_trunc_sat_f64_u(zo)
	zp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[463])))
	*(*float64)(unsafe.Add(a, uint32(R)+24)) = zp
	vJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464])))
	*(*uint8)(unsafe.Add(a, uint32(R)+16)) = uint8(vJ)
	ls = 72
	*(*uint8)(unsafe.Add(a, uint32(R)+17)) = uint8(ls)
	*(*float64)(unsafe.Add(a, uint32(R)+32)) = hn
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(bm)
	dE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[610])))
	if dE != 0 {
		goto aY
	}
	lt = Fn10115(m, 756656)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[229]))) = base.F64_convert_i32_u(lt)
	gg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230]))) = gg
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = gg
	vK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = vK
	vL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306])))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = vL
	vM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = vM
	Fn9394(m, b+8272, b+1280, 2502168, b+1264)
	a = m.M
	lu = m.ExcPending
	if lu != 0 {
		goto a
	}
aZ:
	vN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = vN
	vO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = vO
	vP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = vP
	vQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328])))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = vQ
	vR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305])))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = vR
	vS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306])))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = vS
	vT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = vT
	vU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = vU
	Fn9876(m, b+5696, b+1248, b+1232, b+1216, b+1200)
	a = m.M
	lv = m.ExcPending
	if lv != 0 {
		goto a
	}
	lw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	if lw != 33 {
		goto a0
	}
	lx = *(*int32)(unsafe.Add(a, _consts[609]))
	if lx != 0 {
		ho = float64(87832)
		goto a1
	}
	ly = Fn9365(m)
	a = m.M
	lz = m.ExcPending
	if lz != 0 {
		goto a
	}
	ho = base.F64_convert_i32_u(ly)
a1:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[225]))) = ho
	gh = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224]))) = gh
	vV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = vV
	vW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = vW
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = gh
	vX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = vX
	Fn9164(m, b+8272, b+1168, b+1152)
	a = m.M
	lA = m.ExcPending
	if lA != 0 {
		goto a
	}
a2:
	zq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	if base.F64_eq(zq, float64(0)) != 0 {
		goto a3
	}
	v0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457]))) = v0
	v1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = v1
	zr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[457])))
	lD = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(zr))+12))
	if lD == 0 {
		goto a4
	}
	gi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = gj
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gj
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gi
	Fn10157(m, b+8272, b+688, 111680, 5610768)
	a = m.M
	lE = m.ExcPending
	if lE != 0 {
		goto a
	}
	gk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317]))) = gl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327]))) = gl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = gk
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = aQ
	v2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = v2
	if aQ == 0 {
		goto V
	}
	if aQ != 7 {
		goto a5
	}
	zs = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	if base.I32_trunc_sat_f64_u(zs) == 0 {
		goto V
	}
a5:
	bn = Fn10114(m, i, 2)
	a = m.M
	az = c + bn
	*(*uint8)(unsafe.Add(a, uint32(az)+32)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(az)+16)) = uint8(bg)
	*(*float64)(unsafe.Add(a, uint32(az)+24)) = bB
	*(*float64)(unsafe.Add(a, uint32(az)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = base.F64_convert_i32_u(bn)
	lF = Fn10113(m, bd+6302, bn)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[460]))) = base.F64_convert_i32_u(lF)
	if base.I32_wrap_i64(aQ) != 32 {
		goto a6
	}
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[506]))) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[507]))) = aR
	v3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = v3
	v4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = v4
	v5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = v5
	v6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = v6
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aR
	Fn8768(m, b+8272, b+608, b+592, b+576)
	a = m.M
	lG = m.ExcPending
	if lG != 0 {
		goto a
	}
	v7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = v7
	v8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = v8
a7:
	wf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = wf
	wg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = wg
	wh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = wh
	wi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = wi
	wj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = wj
	wk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = wk
	Fn9870(m, b+8272, b+560, b+544, b+528)
	a = m.M
	lJ = m.ExcPending
	if lJ == 0 {
		wl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = wl
		wm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = wm
		g = n
		goto d
	}
a:
	return
e:
	yc = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = yc
	yd = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = yd
	m.G0 = b + 8288
	return
h:
	mD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = mE
	Fn10157(m, b+6144, b+272, 710344, 5607240)
	a = m.M
	hB = m.ExcPending
	if hB != 0 {
		goto a
	}
	hC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[452])))
	if hC != 72 {
		goto a8
	}
	yh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[451])))
	hD = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(yh))+12))
	if hD == 0 {
		goto a9
	}
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[452])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[342]))) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[341]))) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d5
	Fn10157(m, b+6080, b+160, 111680, 5607312)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
	mF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457]))) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455]))) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454]))) = mI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = 37
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = base.F64_convert_i32_u(bH)
	bI = c + bH
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+16)))
	gR = *(*float64)(unsafe.Add(a, uint32(bI)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = gR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = base.I64_extend_i32_u(bJ) & 255
	bK = 4
	Fn9120(m, b+6000, bK)
	a = m.M
	yi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[317])))
	q = c + base.I32_trunc_sat_f64_u(yi)
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = 4694469004796887040
	hF = 50115
	*(*uint16)(unsafe.Add(a, uint32(q)+16)) = uint16(hF)
	yj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[457])))
	*(*float64)(unsafe.Add(a, uint32(q)+40)) = yj
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458])))
	*(*uint8)(unsafe.Add(a, uint32(q)+18)) = uint8(mJ)
	*(*uint8)(unsafe.Add(a, uint32(q)+19)) = uint8(bJ)
	*(*float64)(unsafe.Add(a, uint32(q)+48)) = gR
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(bK)
	bL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[611])))
	if bL != 0 {
		goto ba
	}
	hG = Fn10115(m, 756280)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[294]))) = base.F64_convert_i32_u(hG)
	d7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[293]))) = d7
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d7
	mK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = mM
	Fn9394(m, b+8272, b+144, 2501664, b+128)
	a = m.M
	hH = m.ExcPending
	if hH != 0 {
		goto a
	}
bb:
	mN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[452])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = mS
	Fn9870(m, b+6112, b+112, b+96, b+80)
	a = m.M
	hI = m.ExcPending
	if hI != 0 {
		goto a
	}
	y = l2
	goto e
aC:
	if d4 == 0 {
		goto h
	}
	mB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[289])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204]))) = mB
	mC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203]))) = mC
	hA = Fn10003(m, b+4784)
	a = m.M
	if hA != 0 {
		goto aD
	}
	goto h
a8:
	ea = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[452])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455]))) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454]))) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ea
	Fn10157(m, b+6048, b+256, 111680, 6307152)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = m7
	bT = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[317]))) = base.F64_convert_i32_u(bT)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = 37
	bU = c + bT
	ym = *(*float64)(unsafe.Add(a, uint32(bU)+8))
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(bU)+16)))
	bV = 4
	Fn9120(m, b+5904, bV)
	a = m.M
	yn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	s = c + base.I32_trunc_sat_f64_u(yn)
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = 4694469004796887040
	hQ = 50115
	*(*uint16)(unsafe.Add(a, uint32(s)+16)) = uint16(hQ)
	yo = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[315])))
	*(*float64)(unsafe.Add(a, uint32(s)+40)) = yo
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316])))
	*(*uint8)(unsafe.Add(a, uint32(s)+18)) = uint8(m8)
	*(*uint8)(unsafe.Add(a, uint32(s)+19)) = uint8(hP)
	*(*float64)(unsafe.Add(a, uint32(s)+48)) = ym
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(bV)
	bW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[612])))
	if bW != 0 {
		goto bc
	}
	hR = Fn10115(m, 908648)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[475]))) = base.F64_convert_i32_u(hR)
	ec = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[476]))) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ec
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[475])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = nb
	Fn9394(m, b+8272, b+240, 5607384, b+224)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
bd:
	nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[452])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = nh
	Fn9870(m, b+6128, b+208, b+192, b+176)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	y = l2
	goto e
a9:
	mT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[342]))) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[341]))) = mU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = 37
	bM = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = base.F64_convert_i32_u(bM)
	bN = c + bM
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+16)))
	gS = *(*float64)(unsafe.Add(a, uint32(bN)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[454]))) = gS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455]))) = base.I64_extend_i32_u(bO) & 255
	bP = 4
	Fn9120(m, b+6048, bP)
	a = m.M
	yk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[457])))
	r = c + base.I32_trunc_sat_f64_u(yk)
	*(*int64)(unsafe.Add(a, uint32(r)+32)) = 4694676056580292608
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = 4694469004796887040
	hJ = 50115
	*(*uint16)(unsafe.Add(a, uint32(r)+16)) = uint16(hJ)
	yl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[341])))
	*(*float64)(unsafe.Add(a, uint32(r)+40)) = yl
	mV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[342])))
	*(*uint8)(unsafe.Add(a, uint32(r)+18)) = uint8(mV)
	*(*uint8)(unsafe.Add(a, uint32(r)+19)) = uint8(bO)
	*(*float64)(unsafe.Add(a, uint32(r)+48)) = gS
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(bP)
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[613])))
	if bQ != 0 {
		goto be
	}
	hK = Fn10115(m, 756328)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[295]))) = base.F64_convert_i32_u(hK)
	d8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[296]))) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d8
	mW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = mW
	mX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[295])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = mY
	Fn9394(m, b+8272, b+64, 2501736, b+48)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
bf:
	hM = int32(*(*uint8)(unsafe.Add(a, _consts[607])))
	ai = Fn10049(m, hM, 72)
	a = m.M
	aj = c + ai
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 2
	bR = 16
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ai + bR
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(aj))) = bS
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = m0
	Fn10109(m, ai, bS, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[472]))) = base.F64_convert_i32_u(ai)
	d9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[473]))) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d9
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[451])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[452])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[472])))
	*(*int64)(unsafe.Add(a, uint32(b))) = m3
	Fn9301(m, b+6112, b+bR, b)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	y = l2
	goto e
ba:
	*(*uint16)(unsafe.Add(a, uint32(q)+6)) = uint16(bL)
	goto bb
be:
	*(*uint16)(unsafe.Add(a, uint32(r)+6)) = uint16(bQ)
	goto bf
bc:
	*(*uint16)(unsafe.Add(a, uint32(s)+6)) = uint16(bW)
	goto bd
b:
	zC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	mn = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(zC))))
	if mn == 0 {
		y = l2
		goto e
	}
	mo = *(*int32)(unsafe.Add(a, _consts[609]))
	if mo != 0 {
		hu = float64(87832)
		goto bg
	}
	mp = Fn9365(m)
	a = m.M
	mq = m.ExcPending
	if mq != 0 {
		goto a
	}
	hu = base.F64_convert_i32_u(mp)
bg:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = hu
	gK = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = gK
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = gK
	xW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = xW
	xX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = xX
	xY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = xY
	Fn8940(m, b+8272, b+2672, b+2656)
	a = m.M
	mr = m.ExcPending
	if mr != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[352]))) = aW
	xZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351]))) = xZ
	if aW == 0 {
		goto bh
	}
	if aW != 7 {
		goto W
	}
	zD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	if base.I32_trunc_sat_f64_u(zD) != 0 {
		goto W
	}
bh:
	Fn10017(m, 42, 97192)
	a = m.M
	ms = m.ExcPending
	if ms != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[340]))) = 37
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[339]))) = base.F64_convert_i32_u(b1)
	b2 = c + b1
	ef = int64(*(*uint8)(unsafe.Add(a, uint32(b2)+32)))
	yq = *(*float64)(unsafe.Add(a, uint32(b2)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[341]))) = yq
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[342]))) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = ef
	np = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[341])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = np
	Fn10157(m, b+6080, b+4704, 724328, 5607672)
	a = m.M
	hY = m.ExcPending
	if hY != 0 {
		goto a
	}
	nq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217]))) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = nr
	Fn10157(m, b+6064, b+4688, 721928, 5607744)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	ns = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220]))) = nt
	Fn10157(m, b+6048, b+4672, 473728, 5607816)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	nu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[321]))) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[322]))) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[339]))) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[340]))) = nx
	Fn9120(m, b+6096, 2)
	a = m.M
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[340])))
	if h1 == 0 {
		goto bi
	}
	ny = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[542]))) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[543]))) = nz
	nA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[341])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[545]))) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[342])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[544]))) = nB
	Fn9166(m, b+8272, b+4656, 3152, b+4640, 5607888, 1)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	nC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = nD
	eg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[341]))) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[342]))) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[340]))) = eh
	nE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[339]))) = nE
	ei = eh & 4294967295
	if ei == 72 {
		goto bj
	}
	nF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[546]))) = nF
	nG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[547]))) = nG
	Fn9115(m, b+8272, b+4624)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[342]))) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[341]))) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[548]))) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[549]))) = ej
	Fn10116(m, b+4608)
	a = m.M
bj:
	b3 = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[12]))
	yr = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[339])))
	b5 = base.I32_trunc_sat_f64_u(yr)
	aY = c + b5
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[607])))
	f = b3
	L = b3
f:
	if ei != 72 {
		goto bk
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if b6 <= f {
		goto q
	}
	if uint32(b6) <= uint32(f) {
		goto r
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if uint32(h4) <= uint32(f) {
		goto r
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	z = *(*int64)(unsafe.Add(a, uint32(c+h5+f<<3)))
	if z == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(z) {
		goto bl
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432]))) = z
s:
	eP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = eP
	pA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457]))) = pA
	if base.I32_wrap_i64(eP) != 0 {
		goto bm
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[271]))) = base.F64_convert_i32_u(b5)
	eQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[272]))) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = eQ
	pB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[271])))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = pB
	Fn9424(m, b+8272, b+3888, f)
	a = m.M
	i4 = m.ExcPending
	if i4 != 0 {
		goto a
	}
	pC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = pC
	pD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457]))) = pD
bm:
	V = b + 6048
	t = f + 1
t:
	C = *(*int64)(unsafe.Add(a, uint32(V)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455]))) = C
	bu = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454]))) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = C
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[323]))) = bu
	u = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[323])))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[324]))) = C
	N = base.I32_wrap_i64(C)
	if uint32(N) < 3 {
		goto bn
	}
	Fn10056(m, i)
	a = m.M
bn:
	switch N + -1 {
	case 0, 4:
		goto X
	case 1, 2, 3:
		f = t
		goto f
	default:
	}
	if N == 195 {
		goto X
	}
	if N != 67 {
		f = t
		goto f
	}
X:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = 37
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[457]))) = base.F64_convert_i32_u(cv)
	cw = c + cv
	eR = int64(*(*uint8)(unsafe.Add(a, uint32(cw)+32)))
	yM = *(*float64)(unsafe.Add(a, uint32(cw)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = yM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = eR
	pE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = pE
	Fn10157(m, b+6016, b+3872, 724344, 5607960)
	a = m.M
	i5 = m.ExcPending
	if i5 != 0 {
		goto a
	}
	pF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = pF
	pG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315])))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = pG
	Fn10157(m, b+6000, b+3856, 721928, 5608032)
	a = m.M
	i6 = m.ExcPending
	if i6 != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327]))) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = eS
	Fn10157(m, b+5904, b+3840, 455464, 5608104)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	pH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332]))) = pH
	pI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = pI
	cx = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[350])))
	if cx != 72 {
		goto bo
	}
	if C != 1 {
		goto u
	}
	if base.F64_gt(u, float64(-1)) == 0 {
		goto Y
	}
	if base.F64_lt(u, float64(4.294967296e+09)) == 0 {
		goto Y
	}
	w = base.I32_trunc_sat_f64_u(u)
bp:
	if 2147483646 < uint32(w) {
		goto Z
	}
	if base.F64_ne(u, base.F64_convert_i32_u(w)) != 0 {
		goto Z
	}
	yN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	cz = base.I32_trunc_sat_f64_u(yN)
	a5 = c + cz
	i8 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if uint32(i8) <= uint32(w) {
		goto v
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	if uint32(i9) <= uint32(w) {
		goto v
	}
	ja = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	D = *(*int64)(unsafe.Add(a, uint32(c+ja+w<<3)))
	if D == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(D) {
		goto bq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432]))) = D
w:
	eV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = eV
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = pZ
	if base.I32_wrap_i64(eV) != 0 {
		goto br
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[275]))) = base.F64_convert_i32_u(cz)
	eW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[276]))) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = eW
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = p0
	Fn9424(m, b+5856, b+3728, w)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
br:
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = p1
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460]))) = p2
x:
	p3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = p3
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = p4
	cA = 0
	a6 = 2
	cB = Fn10106(m, cA, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+cB))) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = 72
	g5 = base.F64_convert_i32_u(cB)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = g5
	Fn9120(m, b+5824, a6)
	a = m.M
	yO = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[305])))
	O = c + base.I32_trunc_sat_f64_u(yO)
	yP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[463])))
	*(*float64)(unsafe.Add(a, uint32(O)+24)) = yP
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464])))
	*(*uint8)(unsafe.Add(a, uint32(O)+16)) = uint8(p5)
	jf = 72
	*(*uint8)(unsafe.Add(a, uint32(O)+17)) = uint8(jf)
	*(*float64)(unsafe.Add(a, uint32(O)+32)) = g5
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(a6)
	cC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[614])))
	if cC != 0 {
		goto bs
	}
	cD = Fn10115(m, 756376)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[478]))) = base.F64_convert_i32_u(cD)
	eX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[479]))) = eX
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = eX
	p6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305])))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = p6
	p7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306])))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = p7
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[478])))
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = p8
	Fn9394(m, b+8272, b+3712, 2501808, b+3696)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	P = cD
bt:
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = p9
	qa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = qa
	qb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = qb
	qc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318])))
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = qc
	qd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305])))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = qd
	qe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306])))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = qe
	qf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = qf
	qg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = qg
	Fn9876(m, b+5936, b+3680, b+3664, b+3648, b+3632)
	a = m.M
	jh = m.ExcPending
	if jh != 0 {
		goto a
	}
	ji = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[325])))
	if ji != 33 {
		goto bu
	}
	jj = *(*int32)(unsafe.Add(a, _consts[609]))
	if jj != 0 {
		g6 = float64(87832)
		goto bv
	}
	jk = Fn9365(m)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	g6 = base.F64_convert_i32_u(jk)
bv:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[481]))) = g6
	eY = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[482]))) = eY
	qh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326])))
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = qh
	qi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325])))
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = qi
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = eY
	qj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[481])))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = qj
	Fn9164(m, b+8272, b+3600, b+3584)
	a = m.M
	jm = m.ExcPending
	if jm != 0 {
		goto a
	}
bw:
	yQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	if base.F64_eq(yQ, float64(0)) != 0 {
		goto bx
	}
	qm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457]))) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = qn
	yR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[457])))
	jp = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(yR))+12))
	if jp == 0 {
		goto by
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = eZ
	Fn10157(m, b+8272, b+3136, 111680, 5608176)
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317]))) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327]))) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = e1
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = aH
	qo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = qo
	if aH == 0 {
		goto aa
	}
	if aH != 7 {
		goto bz
	}
	yS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	if base.I32_trunc_sat_f64_u(yS) == 0 {
		goto aa
	}
bz:
	a7 = Fn10114(m, i, 1)
	a = m.M
	cE = c + a7
	*(*uint8)(unsafe.Add(a, uint32(cE)+16)) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(cE)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = base.F64_convert_i32_u(a7)
	cF = Fn10113(m, b4+6299, a7)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[460]))) = base.F64_convert_i32_u(cF)
	if base.I32_wrap_i64(aH) != 32 {
		goto bA
	}
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[265]))) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[266]))) = aI
	qp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326])))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = qp
	qq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325])))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = qq
	qr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = qr
	qs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = qs
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = aI
	Fn8768(m, b+8272, b+3056, b+3040, b+3024)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	qt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = qt
	qu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = qu
bB:
	qB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = qB
	qC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = qC
	qD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = qD
	qE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = qF
	qG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = qG
	Fn9870(m, b+8272, b+3008, b+2992, b+2976)
	a = m.M
	ju = m.ExcPending
	if ju != 0 {
		goto a
	}
	qH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = qH
	qI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = qI
	f = t
	L = cF
	goto f
aE:
	if ee == 0 {
		goto P
	}
	nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214]))) = nn
	no = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[333])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213]))) = no
	hX = Fn10003(m, b+4720)
	a = m.M
	if hX == 0 {
		goto P
	}
	goto O
bi:
	Fn10017(m, 42, 96824)
	a = m.M
	j1 = m.ExcPending
	if j1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	Fn10017(m, 42, 96824)
	a = m.M
	j0 = m.ExcPending
	if j0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn10017(m, 42, 97192)
	a = m.M
	jZ = m.ExcPending
	if jZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	Fn10017(m, 42, 97192)
	a = m.M
	jY = m.ExcPending
	if jY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	Fn10017(m, 42, 97192)
	a = m.M
	jX = m.ExcPending
	if jX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	eO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = eO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432]))) = eO
	goto s
q:
	nL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[342])))
	if nL != 0 {
		goto bE
	}
	yt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[341])))
	if base.I32_trunc_sat_f64_u(yt) == 0 {
		goto bF
	}
bE:
	Fn10117(m)
	a = m.M
	nM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[341])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[557]))) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[342])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[555]))) = nN
	Fn9116(m, b+8272, b+4560)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
bF:
	en = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308]))) = en
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = en
	nO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[339]))) = nO
	eo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[340]))) = eo
	ep = eo & 4294967295
	if ep != 7 {
		al = 0
		goto y
	}
	yu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[339])))
	T = base.I32_trunc_sat_f64_u(yu)
	b8 = c + T
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(b8)+6)))
	if ak == 0 {
		al = T
		goto y
	}
	nP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[513]))) = nP
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[512]))) = nQ
	ic = Fn9094(m, b+4544)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	if ic != 0 {
		al = T
		goto y
	}
	ie = 0
	ig = *(*int32)(unsafe.Add(a, _consts[3]))
	ih = *(*int32)(unsafe.Add(a, _consts[615]))
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(ig+ih+ak*24)+22)))
	if ii == 0 {
		goto bG
	}
	al = T
y:
	nR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[515]))) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[516]))) = nS
	Fn8826(m, b+8272, b+4528)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	nT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[341]))) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[342]))) = nU
	yv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[341])))
	ik = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(yv))))
	b9 = al
	a1 = ik
	ca = L
	a2 = 65536
bH:
	iq = *(*int32)(unsafe.Add(a, _consts[616]))
	if a1 != 0 {
		goto bI
	}
	bt = 0
bJ:
	eB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308])))
	if 1 < uint64(eB+-1) {
		goto bK
	}
	g1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[307])))
	g2 = float64(0)
	if base.F64_gt(g1, g2)|base.F64_lt(g1, g2) == 1 {
		goto ad
	}
	goto b
bk:
	nH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[342])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[551]))) = nH
	nI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[341])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[550]))) = nI
	Fn9207(m, b+6032, b+4592)
	a = m.M
	h6 = m.ExcPending
	if h6 != 0 {
		goto a
	}
	ys = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[341])))
	a0 = c + base.I32_trunc_sat_f64_u(ys)
	h7 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if uint32(h7) < 3 {
		goto z
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if uint32(h8) <= 2 {
		goto z
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	A = *(*int64)(unsafe.Add(a, uint32(c+h9)+16))
	if A == 0 {
		goto z
	}
	if 18444492273895866367 < uint64(A) {
		goto bL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[273]))) = A
A:
	em = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	if 1 < uint64(em+-1) {
		goto bM
	}
	gV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[273])))
	gW = float64(0)
	if base.F64_gt(gV, gW)|base.F64_lt(gV, gW) != 1 {
		V = b + 6032
		t = f
		goto t
	}
	goto q
bl:
	if z&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[432]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[432]))) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto s
z:
	el = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = el
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[273]))) = el
	goto A
bL:
	if A&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[273]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(A)), float64(2.251799813685248e+15))
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274]))) = int64(uint64(A)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[273]))) = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto A
bM:
	b7 = b + 6032
	if em == 0 {
		V = b7
		t = f
		goto t
	}
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[553]))) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[273])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[552]))) = nK
	ia = Fn10003(m, b+4576)
	a = m.M
	if ia == 0 {
		V = b7
		t = f
		goto t
	}
	goto q
bG:
	il = int32(*(*uint16)(unsafe.Add(a, uint32(b8))))
	im = 0
	in = *(*int32)(unsafe.Add(a, _consts[3]))
	io = *(*int32)(unsafe.Add(a, _consts[615]))
	ip = *(*int32)(unsafe.Add(a, uint32(in+io+ak*24)+8))
	b9 = T
	a1 = il
	ca = ip + 8
	a2 = ak
	goto bH
bI:
	yw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[341])))
	a3 = c + base.I32_trunc_sat_f64_u(yw)
	a4 = c
	o = 0
	U = ca + c + 4
	am = 0
bN:
	if a2 != 65536 {
		goto bO
	}
	ir = *(*int32)(unsafe.Add(a, uint32(a3)))
	if uint32(ir) <= uint32(am) {
		goto B
	}
	is = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if uint32(is) <= uint32(am) {
		goto B
	}
	it = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	B = *(*int64)(unsafe.Add(a, uint32(a4+it)))
	if B == 0 {
		goto B
	}
	if 18444492273895866367 < uint64(B) {
		goto bP
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432]))) = B
C:
	nV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = nW
bQ:
	iw = int32(*(*uint16)(unsafe.Add(a, uint32(c+b9)+6)))
	if a2 == iw {
		goto g
	}
	if ep != 7 {
		goto bR
	}
	ix = *(*int32)(unsafe.Add(a, _consts[616]))
	if ix == iq {
		goto g
	}
bR:
	nX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[145]))) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[144]))) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = n0
	Fn9434(m, b+5376, b+4512, b+4496)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242])))
	if 1 < uint64(es+-1) {
		goto bS
	}
	gX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[241])))
	gY = float64(0)
	if base.F64_gt(gX, gY)|base.F64_lt(gX, gY) == 1 {
		goto g
	}
	p = o
c:
	cf = am + 1
	if a1 != cf {
		a4 = a4 + 8
		o = p
		U = U + 12
		am = cf
		goto bN
	}
	bt = p
	goto bJ
B:
	er = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = er
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432]))) = er
	goto C
bO:
	cb = 4
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(U+cb))))
	if iu&cb == 0 {
		p = o
		goto c
	}
	eq = int64(*(*uint8)(unsafe.Add(a, uint32(U+5))))
	if eq == 5 {
		p = o
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = eq
	iv = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = base.F64_convert_i32_u(iv)
	goto bQ
bP:
	if B&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[432]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(B)), float64(2.251799813685248e+15))
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = int64(uint64(B)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[432]))) = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	goto C
g:
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[150]))) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[322])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153]))) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = n6
	Fn9886(m, b+5360, b+4464, b+4448)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243])))
	if 1 < uint64(et+-1) {
		goto bT
	}
	gZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	g0 = float64(0)
	if base.F64_gt(gZ, g0)|base.F64_lt(gZ, g0) != 1 {
		goto D
	}
	p = o
	goto c
bS:
	if es == 0 {
		p = o
		goto c
	}
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[241])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = n2
	iz = Fn10003(m, b+4480)
	a = m.M
	if iz == 0 {
		p = o
		goto c
	}
	goto g
D:
	if o == 0 {
		goto ae
	}
	if o != 7 {
		goto bU
	}
	yx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[307])))
	if base.I32_trunc_sat_f64_u(yx) == 0 {
		goto ae
	}
bU:
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455]))) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454]))) = oa
bV:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308]))) = aG
	ob = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307]))) = ob
	if base.I32_wrap_i64(aG) != 72 {
		goto bW
	}
	yy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[307])))
	iC = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(yy))+12))
	if iC == 0 {
		goto bX
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = eu
	Fn10157(m, b+8272, b+4352, 111680, 5609328)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317]))) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = br
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = br
	oc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = oc
	od = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = od
	oe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = oe
	of = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = of
	Fn9870(m, b+8272, b+4336, b+4320, b+4304)
	a = m.M
	iE = m.ExcPending
	if iE != 0 {
		goto a
	}
	og = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = og
	oh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457]))) = oh
bY:
	op = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455]))) = op
	oq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454]))) = oq
	p = aG
	goto c
bT:
	if et == 0 {
		goto D
	}
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154]))) = n8
	iB = Fn10003(m, b+4432)
	a = m.M
	if iB != 0 {
		p = o
		goto c
	}
	goto D
ae:
	cc = 0
	cd = Fn10106(m, cc, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+cd))) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455]))) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[454]))) = base.F64_convert_i32_u(cd)
	goto bV
bW:
	ex = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = ex
	Fn10157(m, b+8272, b+4416, 111680, 6307368)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306]))) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = ez
	or = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = or
	os = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = os
	ot = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = ou
	Fn9870(m, b+8272, b+4400, b+4384, b+4368)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	ov = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455]))) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454]))) = ow
	p = aG
	goto c
bX:
	an = Fn10049(m, aZ, 72)
	a = m.M
	ao = c + an
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = an + 16
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(ao))) = ce
	oi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176]))) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = oj
	Fn10109(m, an, ce, b+4288)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[245]))) = base.F64_convert_i32_u(an)
	ew = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[246]))) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[519]))) = ew
	ok = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177]))) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178]))) = ol
	om = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[518]))) = om
	Fn9301(m, b+8272, b+4272, b+4256)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	on = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = on
	oo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457]))) = oo
	goto bY
ad:
	if base.I32_wrap_i64(bt) != 72 {
		goto bZ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[340]))) = 1
	yz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[307])))
	iJ = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(yz))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[339]))) = base.F64_convert_i32_u(iJ)
b0:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432]))) = 0
	eC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = eC
	oB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[340])))
	if oB != eC {
		goto b1
	}
	yA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[339])))
	if base.F64_gt(yA, float64(0)) == 0 {
		goto b
	}
b2:
	oG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = oG
	oH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = oH
	Fn10157(m, b+8272, b+4176, 710344, 5609400)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[340]))) = eD
	oI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[339]))) = oI
	if base.I32_wrap_i64(eD) != 72 {
		goto b3
	}
	yB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[339])))
	iO = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(yB))+12))
	if iO == 0 {
		goto b4
	}
	eE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[340])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455]))) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454]))) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = eE
	Fn10157(m, b+8272, b+4064, 111680, 5609472)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457]))) = eH
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = oK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = 37
	cg = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[317]))) = base.F64_convert_i32_u(cg)
	ch = c + cg
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+16)))
	g3 = *(*float64)(unsafe.Add(a, uint32(ch)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[327]))) = g3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = base.I64_extend_i32_u(ci) & 255
	oL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = oM
	cj = 4
	Fn9120(m, b+8272, cj)
	a = m.M
	oN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = oN
	oO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332]))) = oO
	yC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[331])))
	j = c + base.I32_trunc_sat_f64_u(yC)
	iQ = 195
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(iQ)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4694725259725635584
	yD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[315])))
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = yD
	oP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316])))
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = g3
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(oP)
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(ci)
	yE = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*float64)(unsafe.Add(a, uint32(j)+48)) = yE
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*uint8)(unsafe.Add(a, uint32(j)+19)) = uint8(oQ)
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(cj)
	ck = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[617])))
	if ck != 0 {
		goto b5
	}
	iR = Fn10115(m, 756408)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[248]))) = base.F64_convert_i32_u(iR)
	eI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[247]))) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = eI
	oR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331])))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332])))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = oT
	Fn9394(m, b+8272, b+4048, 2501880, b+4032)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
b6:
	oU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457])))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458])))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = oV
	oW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[340])))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = oX
	oY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331])))
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332])))
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = oZ
	Fn9870(m, b+8272, b+4016, b+4000, b+3984)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = o0
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = o1
b7:
	pk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[342]))) = pk
	pl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[341]))) = pl
	goto b
bK:
	if eB == 0 {
		goto b
	}
	ox = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[522]))) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[521]))) = oy
	iI = Fn10003(m, b+4240)
	a = m.M
	if iI == 0 {
		goto b
	}
	goto ad
bZ:
	oz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = oA
	Fn9872(m, b+6112, b+4224)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	goto b0
b1:
	oC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[340])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = oE
	oF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = oF
	iL = Fn10149(m, b+4208, b+4192)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	if iL != 1 {
		goto b
	}
	goto b2
b3:
	eL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[340])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = eL
	Fn10157(m, b+8272, b+4160, 111680, 6307440)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	pm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306]))) = pm
	pn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = pn
	cr = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = base.F64_convert_i32_u(cr)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = 37
	cs = c + cr
	yI = *(*float64)(unsafe.Add(a, uint32(cs)+8))
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+16)))
	yJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[307])))
	yK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	po = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350])))
	ct = 4
	Fn9120(m, b+5744, ct)
	a = m.M
	yL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[466])))
	l = c + base.I32_trunc_sat_f64_u(yL)
	*(*uint8)(unsafe.Add(a, uint32(l)+18)) = uint8(iZ)
	i0 = 195
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(i0)
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(po)
	*(*uint8)(unsafe.Add(a, uint32(l)+19)) = uint8(bt)
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = yK
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4694725259725635584
	*(*float64)(unsafe.Add(a, uint32(l)+40)) = yI
	*(*float64)(unsafe.Add(a, uint32(l)+48)) = yJ
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(ct)
	cu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[618])))
	if cu != 0 {
		goto b8
	}
	i1 = Fn10115(m, 908696)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = base.F64_convert_i32_u(i1)
	eN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[254]))) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[528]))) = eN
	pp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[466])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[524]))) = pp
	pq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[525]))) = pq
	pr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[527]))) = pr
	Fn9394(m, b+8272, b+4144, 5609544, b+4128)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
b9:
	ps = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = pu
	pv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[340])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[466])))
	*(*int64)(unsafe.Add(a, uint32(b)+4080)) = pw
	px = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467])))
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = px
	Fn9870(m, b+8272, b+4112, b+4096, b+4080)
	a = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	py = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[342]))) = py
	pz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[341]))) = pz
	goto b
b4:
	o2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455]))) = o2
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454]))) = o3
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = 37
	cl = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[457]))) = base.F64_convert_i32_u(cl)
	cm = c + cl
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+16)))
	g4 = *(*float64)(unsafe.Add(a, uint32(cm)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = g4
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[307])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = o4
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = o5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = base.I64_extend_i32_u(cn) & 255
	co = 4
	Fn9120(m, b+8272, co)
	a = m.M
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317]))) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = o7
	yF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[317])))
	k = c + base.I32_trunc_sat_f64_u(yF)
	iU = 195
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(iU)
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4694725259725635584
	yG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[454])))
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = yG
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455])))
	*(*float64)(unsafe.Add(a, uint32(k)+40)) = g4
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(o8)
	*(*uint8)(unsafe.Add(a, uint32(k)+18)) = uint8(cn)
	yH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[315])))
	*(*float64)(unsafe.Add(a, uint32(k)+48)) = yH
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316])))
	*(*uint8)(unsafe.Add(a, uint32(k)+19)) = uint8(o9)
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(co)
	cp = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[619])))
	if cp != 0 {
		goto ca
	}
	iV = Fn10115(m, 756456)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[249]))) = base.F64_convert_i32_u(iV)
	eJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = eJ
	pa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = pa
	pb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318])))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = pb
	pc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = pc
	Fn9394(m, b+8272, b+3968, 2501952, b+3952)
	a = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
cb:
	ap = Fn10049(m, aZ, 72)
	a = m.M
	aq = c + ap
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = ap + 16
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(aq))) = cq
	pd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318])))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = pd
	pe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = pe
	Fn10109(m, ap, cq, b+3936)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[251]))) = base.F64_convert_i32_u(ap)
	eK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[252]))) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = eK
	pf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = pf
	pg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[340])))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = pg
	ph = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = ph
	Fn9301(m, b+8272, b+3920, b+3904)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	pi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[336]))) = pi
	pj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[337]))) = pj
	goto b7
b5:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(ck)
	goto b6
ca:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(cp)
	goto cb
b8:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(cu)
	goto b9
v:
	eU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432]))) = eU
	goto w
u:
	pT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = pT
	pU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350])))
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = pU
	pV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454])))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = pV
	pW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455])))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = pW
	Fn9878(m, b+8272, b+3792, b+3776)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	pX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = pX
	pY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460]))) = pY
	goto x
bo:
	if C != 1 {
		goto u
	}
	if cx&-129 != 67 {
		goto u
	}
	pN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = pN
	pO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350])))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = pO
	pP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454])))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455])))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = pQ
	Fn9060(m, b+8272, b+3824, b+3808)
	a = m.M
	jc = m.ExcPending
	if jc != 0 {
		goto a
	}
	pR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = pR
	pS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460]))) = pS
	goto x
Y:
	if base.F64_gt(u, float64(0)) != 0 {
		goto cc
	}
	cy = 0
cd:
	w = cy
	goto bp
cc:
	cy = -1
	goto cd
Z:
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350])))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = pJ
	pK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = pK
	pL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[454])))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = pL
	pM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[455])))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = pM
	Fn9878(m, b+5872, b+3760, b+3744)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	goto x
bq:
	if D&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[432]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(D)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[432]))) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto w
bs:
	*(*uint16)(unsafe.Add(a, uint32(O)+6)) = uint16(cC)
	P = L
	goto bt
bu:
	qk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326])))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = qk
	ql = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325])))
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = ql
	jn = *(*int32)(unsafe.Add(a, _consts[620]))
	Fn9034(m, b+8272, b+3616, 32, jn)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	goto bw
aa:
	goto bD
bx:
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326])))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = q3
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325])))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = q4
	Fn10157(m, b+8272, b+3568, 710344, 5608968)
	a = m.M
	jz = m.ExcPending
	if jz != 0 {
		goto a
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = fc
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457]))) = q5
	if base.I32_wrap_i64(fc) != 72 {
		goto ce
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = 1
	yU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[457])))
	jA = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(yU))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = base.F64_convert_i32_u(jA)
cf:
	fd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314])))
	if 1 < uint64(fd+-1) {
		goto cg
	}
	g7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[313])))
	g8 = float64(0)
	if base.F64_gt(g7, g8)|base.F64_lt(g7, g8) == 1 {
		goto af
	}
E:
	ru = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = ru
	rv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = rv
	Fn10157(m, b+8272, b+3360, 3152, 5609184)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457]))) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = fj
	rw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[323])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = rw
	rx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[324])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = rx
	ry = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326])))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = ry
	rz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325])))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = rz
	Fn10157(m, b+8272, b+3344, 3152, 5609256)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	rA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = rA
	rB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317]))) = rB
	fl = int64(*(*uint32)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))))
	jK = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[316])))
	if jK != 1 {
		goto ch
	}
	a9 = base.I32_wrap_i64(fl)
	if a9 == 72 {
		goto ci
	}
	if a9 == 81 {
		goto cj
	}
	if a9 != 0 {
		goto ck
	}
	Fn10017(m, 42, 96824)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
by:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = aJ
	qJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = qJ
	if aJ == 0 {
		goto ac
	}
	if aJ != 7 {
		goto cl
	}
	yT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[315])))
	if base.I32_trunc_sat_f64_u(yT) == 0 {
		goto ac
	}
cl:
	a8 = Fn10114(m, i, 1)
	a = m.M
	cG = c + a8
	*(*uint8)(unsafe.Add(a, uint32(cG)+16)) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(cG)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[317]))) = base.F64_convert_i32_u(a8)
	cH = Fn10113(m, b4+6300, a8)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[327]))) = base.F64_convert_i32_u(cH)
	if base.I32_wrap_i64(aJ) != 32 {
		goto cm
	}
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[267]))) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[268]))) = aK
	qK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = qK
	qL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = qL
	qM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = qM
	qN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328])))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = qN
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = aK
	Fn8768(m, b+8272, b+2896, b+2880, b+2864)
	a = m.M
	jv = m.ExcPending
	if jv != 0 {
		goto a
	}
	qO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = qO
	qP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = qP
cn:
	ar = Fn10049(m, aZ, 72)
	a = m.M
	as = c + ar
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = ar + 16
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(as))) = cI
	qW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = qW
	qX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = qX
	Fn10109(m, ar, cI, b+2848)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[269]))) = base.F64_convert_i32_u(ar)
	fb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[270]))) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = fb
	qY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = qY
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = qZ
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = q0
	Fn9301(m, b+8272, b+2832, b+2816)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = q1
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = q2
	f = t
	L = cH
	goto f
bA:
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = e3
	Fn10157(m, b+8272, b+3120, 54560, 6307224)
	a = m.M
	js = m.ExcPending
	if js != 0 {
		goto a
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306]))) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = e5
	qv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326])))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = qv
	qw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325])))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = qw
	qx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460])))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = qx
	qy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = qy
	Fn9870(m, b+8272, b+3104, b+3088, b+3072)
	a = m.M
	jt = m.ExcPending
	if jt != 0 {
		goto a
	}
	qz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = qz
	qA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = qA
	goto bB
cm:
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = e7
	Fn10157(m, b+8272, b+2960, 54560, 6307296)
	a = m.M
	jw = m.ExcPending
	if jw != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306]))) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = e9
	qQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = qQ
	qR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = qR
	qS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = qS
	qT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = qT
	Fn9870(m, b+8272, b+2944, b+2928, b+2912)
	a = m.M
	jx = m.ExcPending
	if jx != 0 {
		goto a
	}
	qU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = qU
	qV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = qV
	goto cn
ce:
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457])))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = q6
	q7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458])))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = q7
	Fn9872(m, b+8272, b+3552)
	a = m.M
	jB = m.ExcPending
	if jB != 0 {
		goto a
	}
	q8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = q8
	q9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = q9
	goto cf
af:
	rc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = rc
	rd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = rd
	Fn10157(m, b+8272, b+3520, 710344, 5609040)
	a = m.M
	jD = m.ExcPending
	if jD != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = aL
	fe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = fe
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317]))) = fe
	if aL == 0 {
		goto ab
	}
	if aL != 7 {
		goto co
	}
	yV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[317])))
	if base.I32_trunc_sat_f64_u(yV) == 0 {
		goto ab
	}
co:
	cJ = 0
	cK = Fn10106(m, cJ, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+cK))) = cJ
	ff = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = ff
	cL = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[327]))) = base.F64_convert_i32_u(cL)
	cM = *(*int32)(unsafe.Add(a, uint32(c+cL)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = base.F64_convert_i32_u(cM)
	cN = c + cM
	re = int64(*(*uint8)(unsafe.Add(a, uint32(cN)+uint32(_consts[621]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332]))) = re
	yW = *(*float64)(unsafe.Add(a, uint32(cN)+uint32(_consts[622])))
	rf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[324])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = rf
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = yW
	rg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[323])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460]))) = rg
	rh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[326])))
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = rh
	ri = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[325])))
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = ri
	Fn10157(m, b+8272, b+3504, 710344, 5609112)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	fg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[485]))) = 72
	g9 = base.F64_convert_i32_u(cK)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[484]))) = g9
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = aM
	rj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331])))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = rj
	rk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332])))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = rk
	rl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[324])))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = rl
	rm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[323])))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = rm
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = fg
	*(*int64)(unsafe.Add(a, uint32(b)+3440)) = fh
	Fn9876(m, b+5424, b+3488, b+3472, b+3456, b+3440)
	a = m.M
	jF = m.ExcPending
	if jF != 0 {
		goto a
	}
	rn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[484])))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = rn
	ro = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[485])))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = ro
	rp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[487])))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = rp
	rq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[488])))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = rq
	Fn9212(m, b+8272, b+3424, b+3408)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[239]))) = g9
	fi = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[240]))) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = fi
	rr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315])))
	*(*int64)(unsafe.Add(a, uint32(b)+3392)) = rr
	rs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = rs
	rt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[239])))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = rt
	Fn9899(m, b+8272, b+3392, b+3376)
	a = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
	goto E
cg:
	if fd == 0 {
		goto E
	}
	ra = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314])))
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = ra
	rb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(a, uint32(b)+3536)) = rb
	jC = Fn10003(m, b+3536)
	a = m.M
	if jC == 0 {
		goto E
	}
	goto af
ch:
	if fl == 0 {
		goto bC
	}
	r9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458])))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = r9
	sa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457])))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = sa
	sb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[323])))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = sb
	sc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[324])))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = sc
	sd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = sd
	se = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318])))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = se
	Fn9292(m, b+5840, b+3328, b+3312, b+3296)
	a = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	sf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = sf
	sg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327]))) = sg
	f = t
	L = P
	goto f
F:
	r7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = r7
	r8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327]))) = r8
	f = t
	L = bc
	goto f
ck:
	rZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457])))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = rZ
	r0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458])))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = r0
	r1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[323])))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = r1
	r2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[324])))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = r2
	r3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = r3
	r4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = r4
	Fn9292(m, b+8272, b+3184, b+3168, b+3152)
	a = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	r5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = r5
	r6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = r6
	bc = P
	goto F
cj:
	rO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318])))
	if rO != 1 {
		goto cp
	}
	yY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[317])))
	I = yY
cq:
	ad = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[315])))
	if base.F64_gt(ad, float64(-1)) == 0 {
		goto ag
	}
	if base.F64_lt(ad, float64(4.294967296e+09)) == 0 {
		goto ag
	}
	au = base.I32_trunc_sat_f64_u(ad)
cr:
	if base.F64_ne(ad, base.F64_convert_i32_u(au)) != 0 {
		bb = P
		goto ah
	}
	y0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[313])))
	cQ = c + base.I32_trunc_sat_f64_u(y0)
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if cR != -1 {
		cY = cR
		goto cs
	}
	rT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458])))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = rT
	rU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457])))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = rU
	ba = b + 3264
	jP = 0
	jQ = m.G0
	W = jQ - 16
	m.G0 = W
	cS = *(*int32)(unsafe.Add(a, _consts[3]))
	y1 = *(*float64)(unsafe.Add(a, uint32(ba)))
	cT = cS + base.I32_trunc_sat_f64_u(y1)
	jR = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	jS = *(*int32)(unsafe.Add(a, uint32(cT)+8))
	jT = *(*int32)(unsafe.Add(a, uint32(jR-jS+cS)))
	if jT&2147483647 == 2147483646 {
		cX = jP
		goto ct
	}
	rV = *(*int64)(unsafe.Add(a, uint32(ba)+8))
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = rV
	rW = *(*int64)(unsafe.Add(a, uint32(ba)))
	*(*int64)(unsafe.Add(a, uint32(W))) = rW
	cU = Fn9061(m, W)
	a = m.M
	cV = 0
	if cV < cU {
		goto cu
	}
	cW = cV
cv:
	cX = cW
ct:
	m.G0 = W + 16
	cY = cX
cs:
	if uint32(cY) <= uint32(au) {
		bb = P
		goto ah
	}
	jU = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	cZ = jU + au
	if base.F64_lt(base.F64_abs(I), float64(9.223372036854776e+18)) == 0 {
		goto cw
	}
	c1 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(I))
cx:
	*(*uint8)(unsafe.Add(a, uint32(c+cZ)+4)) = uint8(c1)
	bb = cZ
ah:
	rX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = rX
	rY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = rY
	bc = bb
	goto F
ci:
	yX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[313])))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[315])))
	if base.F64_gt(ac, float64(-1)) == 0 {
		goto ai
	}
	if base.F64_lt(ac, float64(4.294967296e+09)) == 0 {
		goto ai
	}
	at = base.I32_trunc_sat_f64_u(ac)
cy:
	if 2147483646 < uint32(at) {
		goto aj
	}
	if base.F64_ne(ac, base.F64_convert_i32_u(at)) != 0 {
		goto aj
	}
	rC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318])))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = rC
	rD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = rD
	Fn10112(m, base.I32_trunc_sat_f64_u(yX), at, b+3200)
	a = m.M
	rE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332]))) = rE
	rF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = rF
cz:
	rM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = rM
	rN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = rN
	bc = P
	goto F
ai:
	if base.F64_gt(ac, float64(0)) != 0 {
		goto cA
	}
	cO = 0
cB:
	at = cO
	goto cy
cA:
	cO = -1
	goto cB
aj:
	rG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = rG
	rH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457])))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = rH
	rI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[323])))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = rI
	rJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[324])))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = rJ
	rK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = rK
	rL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318])))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = rL
	Fn9292(m, b+5888, b+3248, b+3232, b+3216)
	a = m.M
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	goto cz
cp:
	jN = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[318])))
	if jN != 1 {
		goto cC
	}
	rP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = rP
	rQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432]))) = rQ
cD:
	yZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	I = yZ
	goto cq
cC:
	rR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = rR
	rS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = rS
	Fn9062(m, b+8272, b+3280)
	a = m.M
	jO = m.ExcPending
	if jO != 0 {
		goto a
	}
	goto cD
ag:
	if base.F64_gt(ad, float64(0)) != 0 {
		goto cE
	}
	cP = 0
cF:
	au = cP
	goto cr
cE:
	cP = -1
	goto cF
cu:
	cW = cU
	goto cv
cw:
	if 9218868437227405311 < base.I64_reinterpret_f64(I)&9223372036854775807 {
		c0 = 0
		goto cG
	}
	ha = float64(4.294967296e+09)
	bA = base.F64_copysign(base.F64_sub(I, base.F64_mul(base.F64_trunc(base.F64_mul(I, float64(2.3283064365386963e-10))), ha)), I)
	if base.F64_lt(bA, float64(0)) != 0 {
		goto cH
	}
	hb = bA
cI:
	c0 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(hb))
cG:
	c1 = c0
	goto cx
cH:
	hb = base.F64_add(bA, ha)
	goto cI
aF:
	Fn10017(m, 42, 96824)
	a = m.M
	mm = m.ExcPending
	if mm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cJ:
	Fn10017(m, 42, 96824)
	a = m.M
	ml = m.ExcPending
	if ml != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn10017(m, 42, 97192)
	a = m.M
	mk = m.ExcPending
	if mk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	Fn10017(m, 42, 97192)
	a = m.M
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	Fn10017(m, 42, 97192)
	a = m.M
	mi = m.ExcPending
	if mi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	goto cK
j:
	ft = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = ft
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432]))) = ft
	goto k
i:
	sB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[342])))
	if sB != 0 {
		goto cM
	}
	y4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[341])))
	if base.I32_trunc_sat_f64_u(y4) == 0 {
		goto b
	}
cM:
	Fn10117(m)
	a = m.M
	sC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[341])))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = sC
	sD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[342])))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = sD
	Fn9116(m, b+8272, b+2688)
	a = m.M
	ke = m.ExcPending
	if ke != 0 {
		goto a
	}
	goto b
aI:
	sv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[341])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = sv
	sw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[342])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = sw
	Fn9207(m, b+8272, b+2720)
	a = m.M
	j9 = m.ExcPending
	if j9 != 0 {
		goto a
	}
	sx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = sx
	sy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = sy
	y3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[341])))
	bf = c + base.I32_trunc_sat_f64_u(y3)
	ka = *(*int32)(unsafe.Add(a, uint32(bf)))
	if uint32(ka) < 3 {
		goto G
	}
	kb = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	if uint32(kb) <= 2 {
		goto G
	}
	kc = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	F = *(*int64)(unsafe.Add(a, uint32(c+kc)+16))
	if F == 0 {
		goto G
	}
	if 18444492273895866367 < uint64(F) {
		goto cN
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = F
H:
	fs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	if 1 < uint64(fs+-1) {
		goto cO
	}
	hc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	hd = float64(0)
	if base.F64_gt(hc, hd)|base.F64_lt(hc, hd) != 1 {
		X = b + 5840
		n = g
		goto l
	}
	goto i
aJ:
	if E&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[432]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(E)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[432]))) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto k
G:
	fr = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = fr
	goto H
cN:
	if F&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(F)), float64(2.251799813685248e+15))
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262]))) = int64(uint64(F)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[261]))) = base.F64_convert_i32_u(base.I32_wrap_i64(F))
	goto H
cO:
	c6 = b + 5840
	if fs == 0 {
		X = c6
		n = g
		goto l
	}
	sz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = sz
	sA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = sA
	kd = Fn10003(m, b+2704)
	a = m.M
	if kd == 0 {
		X = c6
		n = g
		goto l
	}
	goto i
aM:
	*(*uint16)(unsafe.Add(a, uint32(Q)+6)) = uint16(db)
	goto aN
Q:
	s4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = s4
	s5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = s5
	ks = *(*int32)(unsafe.Add(a, _consts[620]))
	Fn9034(m, b+8272, b+2352, 32, ks)
	a = m.M
	kt = m.ExcPending
	if kt != 0 {
		goto a
	}
	goto aP
I:
	t1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = t1
	t2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = t2
	t3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = t3
	t4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = t4
	df = 0
	bi = Fn10106(m, df, 2)
	a = m.M
	t5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = t5
	t6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = t6
	Fn10109(m, bi, df, b+1904)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+bi))) = 1
	hk = base.F64_convert_i32_u(bi)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = hk
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306]))) = 72
	kP = *(*int32)(unsafe.Add(a, uint32(e)))
	dg = c + kP
	zd = *(*float64)(unsafe.Add(a, uint32(dg)+8))
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+16)))
	dh = 6
	Fn9120(m, b+5760, dh)
	a = m.M
	ze = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[312])))
	h = c + base.I32_trunc_sat_f64_u(ze)
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 4694469004796887040
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4694457872241655808
	kR = 50115
	*(*uint16)(unsafe.Add(a, uint32(h)+16)) = uint16(kR)
	zf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[463])))
	*(*float64)(unsafe.Add(a, uint32(h)+40)) = zf
	t7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464])))
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(t7)
	zg = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[297])))
	*(*float64)(unsafe.Add(a, uint32(h)+48)) = zg
	t8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298])))
	kS = 72
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(kS)
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(t8)
	*(*uint8)(unsafe.Add(a, uint32(h)+21)) = uint8(kQ)
	*(*float64)(unsafe.Add(a, uint32(h)+56)) = hk
	*(*float64)(unsafe.Add(a, uint32(h)+64)) = zd
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(dh)
	di = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[623])))
	if di != 0 {
		goto cP
	}
	kT = Fn10115(m, 756592)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[503]))) = base.F64_convert_i32_u(kT)
	fV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[504]))) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = fV
	t9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = t9
	ua = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = ua
	ub = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[503])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ub
	Fn9394(m, b+8272, b+1888, 2502096, b+1872)
	a = m.M
	kU = m.ExcPending
	if kU != 0 {
		goto a
	}
cQ:
	if base.I32_wrap_i64(ab) != 72 {
		goto cR
	}
	kV = *(*int32)(unsafe.Add(a, uint32(c+dc)+12))
	if kV == 0 {
		goto cS
	}
	fW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[467]))) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[466]))) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = fW
	Fn10157(m, b+5728, b+1792, 111680, 5610264)
	a = m.M
	kW = m.ExcPending
	if kW != 0 {
		goto a
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[470])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278]))) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[469])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[277]))) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = fY
	uc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = uc
	ud = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ud
	ue = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ue
	uf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311])))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = uf
	Fn9870(m, b+8272, b+1776, b+1760, b+1744)
	a = m.M
	kX = m.ExcPending
	if kX != 0 {
		goto a
	}
am:
	ur = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ur
	us = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = us
	Fn10157(m, b+8272, b+1680, 3152, 5610336)
	a = m.M
	k1 = m.ExcPending
	if k1 != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = f4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317]))) = f4
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = f3
	ut = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ut
	uu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = uu
	Fn10157(m, b+8272, b+1664, 3152, 5610408)
	a = m.M
	k2 = m.ExcPending
	if k2 != 0 {
		goto a
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327]))) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = f5
	uv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = uv
	uw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = uw
	Fn10157(m, b+8272, b+1648, 3152, 5610480)
	a = m.M
	k3 = m.ExcPending
	if k3 != 0 {
		goto a
	}
	ux = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332]))) = ux
	uy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = uy
	f7 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))))
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	if k4 != 1 {
		goto cT
	}
	bj = base.I32_wrap_i64(f7)
	if bj == 72 {
		goto cU
	}
	if bj == 81 {
		goto cV
	}
	if bj != 0 {
		goto cW
	}
	Fn10017(m, 42, 96824)
	a = m.M
	k5 = m.ExcPending
	if k5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	tZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = tZ
	t0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460]))) = t0
	goto I
J:
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[500]))) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[501]))) = aP
	tT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = tT
	tU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = tU
	tV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = tV
	tW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = tW
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = aP
	Fn9106(m, b+8272, b+2128, b+2112, b+2096)
	a = m.M
	kO = m.ExcPending
	if kO != 0 {
		goto a
	}
	tX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = tX
	tY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = tY
	goto an
ao:
	Fn10017(m, 42, 97192)
	a = m.M
	kN = m.ExcPending
	if kN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Fn10017(m, 42, 97192)
	a = m.M
	kM = m.ExcPending
	if kM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	fQ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = fQ
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231]))) = S
	fR = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232]))) = fR
	fS = 4694745806849179648
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233]))) = fS
	fT = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234]))) = fT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = S
	fU = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = fU
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fU
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fQ
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = fR
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fT
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = S
	Fn9118(m, b+5200, b+352, b+336, b+320, b+304)
	a = m.M
	kK = m.ExcPending
	if kK != 0 {
		goto a
	}
	tR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[491])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = tR
	tS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[490])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = tS
	Fn10015(m, b+288)
	a = m.M
	kL = m.ExcPending
	if kL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	s9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = s9
	ta = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = ta
	Fn9872(m, b+8272, b+2288)
	a = m.M
	kw = m.ExcPending
	if kw != 0 {
		goto a
	}
	tb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = tb
	tc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = tc
	goto aS
R:
	tf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = tf
	tg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = tg
	Fn10157(m, b+8272, b+2256, 710344, 5609976)
	a = m.M
	ky = m.ExcPending
	if ky != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = ab
	fF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317]))) = fF
	if ab == 0 {
		goto ap
	}
	za = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[317])))
	dc = base.I32_trunc_sat_f64_u(za)
	if ab != 7 {
		goto cX
	}
	if dc == 0 {
		goto ap
	}
cX:
	th = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = th
	ti = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = ti
	Fn10157(m, b+5920, b+2240, 710344, 5610048)
	a = m.M
	kz = m.ExcPending
	if kz != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = aN
	tj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = tj
	if aN == 0 {
		goto ao
	}
	zb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	dd = base.I32_trunc_sat_f64_u(zb)
	if aN != 7 {
		goto cY
	}
	if dd == 0 {
		goto ao
	}
cY:
	kA = Fn10113(m, bd+6301, i)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = base.F64_convert_i32_u(kA)
	de = base.I32_wrap_i64(aN)
	if de == 81 {
		goto cZ
	}
	if de != 72 {
		goto c0
	}
	kB = *(*int32)(unsafe.Add(a, uint32(c+dd)+12))
	if kB == 0 {
		goto c1
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = fH
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = fH
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = fG
	Fn10157(m, b+8272, b+2080, 97256, 5610120)
	a = m.M
	kC = m.ExcPending
	if kC != 0 {
		goto a
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306]))) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = fI
	tk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = tk
	tl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = tl
	tm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = tm
	tn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = tn
	Fn9870(m, b+8272, b+2064, b+2048, b+2032)
	a = m.M
	kD = m.ExcPending
	if kD != 0 {
		goto a
	}
	to = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = to
	tp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = tp
c2:
	tw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = tw
	tx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460]))) = tx
	goto I
aT:
	if fE == 0 {
		goto S
	}
	td = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = td
	te = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = te
	kx = Fn10003(m, b+2272)
	a = m.M
	if kx == 0 {
		goto S
	}
	goto R
c0:
	tI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = tI
	tJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = tJ
	Fn10157(m, b+8272, b+1968, 97256, 6307512)
	a = m.M
	kI = m.ExcPending
	if kI != 0 {
		goto a
	}
	zc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[312]))) = zc
	fP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311]))) = fP
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = fP
	tK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = tK
	tL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = tL
	tM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = tM
	tN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = tN
	tO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = tO
	Fn9870(m, b+8272, b+1952, b+1936, b+1920)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	tP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = tP
	tQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460]))) = tQ
	goto I
cZ:
	ty = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = ty
	tz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = tz
	Fn8778(m, b+5104, b+2224)
	a = m.M
	fK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	if 1 < uint64(fK+-1) {
		goto c3
	}
	hi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[497])))
	hj = float64(0)
	if base.F64_gt(hi, hj)|base.F64_lt(hi, hj) == 1 {
		goto aq
	}
	goto J
c1:
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[494]))) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[495]))) = aO
	tq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = tq
	tr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = tr
	ts = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = ts
	tt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = tt
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aO
	Fn8733(m, b+8272, b+2016, b+2000, b+1984)
	a = m.M
	kE = m.ExcPending
	if kE != 0 {
		goto a
	}
	tu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = tu
	tv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = tv
	goto c2
aq:
	fL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = fM
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = fM
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = fL
	Fn10157(m, b+8272, b+2192, 97256, 5610192)
	a = m.M
	kG = m.ExcPending
	if kG != 0 {
		goto a
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[306]))) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[305]))) = fO
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = fO
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = fN
	tC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = tC
	tD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = tD
	tE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = tE
	tF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = tF
	Fn9870(m, b+8272, b+2176, b+2160, b+2144)
	a = m.M
	kH = m.ExcPending
	if kH != 0 {
		goto a
	}
	tG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = tG
	tH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = tH
	goto an
c3:
	if fK == 0 {
		goto J
	}
	tA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[498])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = tA
	tB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[497])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = tB
	kF = Fn10003(m, b+2208)
	a = m.M
	if kF == 0 {
		goto J
	}
	goto aq
cP:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(di)
	goto cQ
cR:
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278]))) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[277]))) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = f1
	Fn10157(m, b+5680, b+1856, 111680, 6307584)
	a = m.M
	kZ = m.ExcPending
	if kZ != 0 {
		goto a
	}
	ul = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ul
	um = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = um
	un = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = un
	uo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = uo
	up = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = up
	uq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = uq
	Fn9870(m, b+8272, b+1840, b+1824, b+1808)
	a = m.M
	k0 = m.ExcPending
	if k0 != 0 {
		goto a
	}
	goto am
cS:
	av = Fn10049(m, c3, 72)
	a = m.M
	aw = c + av
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = av + 16
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(aw))) = dj
	ug = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[311])))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ug
	uh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = uh
	Fn10109(m, av, dj, b+1728)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[221]))) = base.F64_convert_i32_u(av)
	f0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222]))) = f0
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = f0
	ui = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ui
	uj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = uj
	uk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = uk
	Fn9301(m, b+8272, b+1712, b+1696)
	a = m.M
	kY = m.ExcPending
	if kY != 0 {
		goto a
	}
	goto am
cT:
	if f7 == 0 {
		goto c4
	}
	u8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = u8
	u9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315])))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = u9
	va = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = va
	vb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = vb
	vc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = vc
	vd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332])))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = vd
	Fn9292(m, b+5712, b+1632, b+1616, b+1600)
	a = m.M
	lg = m.ExcPending
	if lg != 0 {
		goto a
	}
	ve = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = ve
	vf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[277])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460]))) = vf
	g = n
	goto d
K:
	u6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = u6
	u7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460]))) = u7
	g = n
	goto d
cW:
	uY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = uY
	uZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = uZ
	u0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = u0
	u1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = u1
	u2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = u2
	u3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = u3
	Fn9292(m, b+8272, b+1488, b+1472, b+1456)
	a = m.M
	lf = m.ExcPending
	if lf != 0 {
		goto a
	}
	u4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = u4
	u5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = u5
	goto K
cV:
	uN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332])))
	if uN != 1 {
		goto c5
	}
	zi = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[331])))
	J = zi
c6:
	af = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	if base.F64_gt(af, float64(-1)) == 0 {
		goto ar
	}
	if base.F64_lt(af, float64(4.294967296e+09)) == 0 {
		goto ar
	}
	ay = base.I32_trunc_sat_f64_u(af)
c7:
	if base.F64_ne(af, base.F64_convert_i32_u(ay)) != 0 {
		goto as
	}
	zk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[317])))
	dm = c + base.I32_trunc_sat_f64_u(zk)
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	if dn != -1 {
		du = dn
		goto c8
	}
	uS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = uS
	uT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315])))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = uT
	bk = b + 1568
	k9 = 0
	la = m.G0
	Z = la - 16
	m.G0 = Z
	do = *(*int32)(unsafe.Add(a, _consts[3]))
	zl = *(*float64)(unsafe.Add(a, uint32(bk)))
	dp = do + base.I32_trunc_sat_f64_u(zl)
	lb = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	lc = *(*int32)(unsafe.Add(a, uint32(dp)+8))
	ld = *(*int32)(unsafe.Add(a, uint32(lb-lc+do)))
	if ld&2147483647 == 2147483646 {
		dt = k9
		goto c9
	}
	uU = *(*int64)(unsafe.Add(a, uint32(bk)+8))
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = uU
	uV = *(*int64)(unsafe.Add(a, uint32(bk)))
	*(*int64)(unsafe.Add(a, uint32(Z))) = uV
	dq = Fn9061(m, Z)
	a = m.M
	dr = 0
	if dr < dq {
		goto da
	}
	ds = dr
db:
	dt = ds
c9:
	m.G0 = Z + 16
	du = dt
c8:
	if uint32(du) <= uint32(ay) {
		goto as
	}
	le = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	if base.F64_lt(base.F64_abs(J), float64(9.223372036854776e+18)) == 0 {
		goto dc
	}
	dw = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(J))
dd:
	*(*uint8)(unsafe.Add(a, uint32(c+le+ay)+4)) = uint8(dw)
as:
	uW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = uW
	uX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = uX
	goto K
cU:
	zh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[317])))
	ae = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	if base.F64_gt(ae, float64(-1)) == 0 {
		goto at
	}
	if base.F64_lt(ae, float64(4.294967296e+09)) == 0 {
		goto at
	}
	ax = base.I32_trunc_sat_f64_u(ae)
de:
	if 2147483646 < uint32(ax) {
		goto au
	}
	if base.F64_ne(ae, base.F64_convert_i32_u(ax)) != 0 {
		goto au
	}
	uz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = uz
	uA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = uA
	Fn10112(m, base.I32_trunc_sat_f64_u(zh), ax, b+1504)
	a = m.M
	uB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = uB
	uC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = uC
df:
	uL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = uL
	uM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = uM
	goto K
at:
	if base.F64_gt(ae, float64(0)) != 0 {
		goto dg
	}
	dk = 0
dh:
	ax = dk
	goto de
dg:
	dk = -1
	goto dh
au:
	uD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315])))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = uD
	uE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = uE
	uF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = uF
	uG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328])))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = uG
	uH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = uH
	uI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = uI
	Fn9292(m, b+8272, b+1552, b+1536, b+1520)
	a = m.M
	k6 = m.ExcPending
	if k6 != 0 {
		goto a
	}
	uJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[298]))) = uJ
	uK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[297]))) = uK
	goto df
c5:
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[332])))
	if k7 != 1 {
		goto di
	}
	uO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = uO
	uP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432]))) = uP
dj:
	zj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	J = zj
	goto c6
di:
	uQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332])))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = uQ
	uR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = uR
	Fn9062(m, b+8272, b+1584)
	a = m.M
	k8 = m.ExcPending
	if k8 != 0 {
		goto a
	}
	goto dj
ar:
	if base.F64_gt(af, float64(0)) != 0 {
		goto dk
	}
	dl = 0
dl:
	ay = dl
	goto c7
dk:
	dl = -1
	goto dl
da:
	ds = dq
	goto db
dc:
	if 9218868437227405311 < base.I64_reinterpret_f64(J)&9223372036854775807 {
		dv = 0
		goto dm
	}
	hl = float64(4.294967296e+09)
	bC = base.F64_copysign(base.F64_sub(J, base.F64_mul(base.F64_trunc(base.F64_mul(J, float64(2.3283064365386963e-10))), hl)), J)
	if base.F64_lt(bC, float64(0)) != 0 {
		goto dn
	}
	hm = bC
do:
	dv = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(hm))
dm:
	dw = dv
	goto dd
dn:
	hm = base.F64_add(bC, hl)
	goto do
c4:
	Fn10017(m, 42, 96824)
	a = m.M
	lh = m.ExcPending
	if lh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432]))) = gd
	goto o
m:
	vt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = vt
	vu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350])))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = vu
	vv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = vv
	vw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = vw
	Fn9878(m, b+8272, b+1360, b+1344)
	a = m.M
	lq = m.ExcPending
	if lq != 0 {
		goto a
	}
	vx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = vx
	vy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460]))) = vy
	goto p
aU:
	if dz&-129 != 67 {
		goto m
	}
	if G != 1 {
		goto m
	}
	vn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = vn
	vo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350])))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = vo
	vp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = vp
	vq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = vq
	Fn9060(m, b+8272, b+1392, b+1376)
	a = m.M
	lp = m.ExcPending
	if lp != 0 {
		goto a
	}
	vr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = vr
	vs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460]))) = vs
	goto p
T:
	if base.F64_gt(v, float64(0)) != 0 {
		goto dp
	}
	dA = 0
dq:
	x = dA
	goto aV
dp:
	dA = -1
	goto dq
U:
	vh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[349])))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = vh
	vi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[350])))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = vi
	vj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = vj
	vk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = vk
	Fn9878(m, b+8272, b+1328, b+1312)
	a = m.M
	lo = m.ExcPending
	if lo != 0 {
		goto a
	}
	vl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = vl
	vm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460]))) = vm
	goto p
aW:
	if H&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[432]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(H)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = int64(uint64(H)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[432]))) = base.F64_convert_i32_u(base.I32_wrap_i64(H))
	goto o
aY:
	*(*uint16)(unsafe.Add(a, uint32(R)+6)) = uint16(dE)
	goto aZ
a0:
	vY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = vY
	vZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = vZ
	lB = *(*int32)(unsafe.Add(a, _consts[620]))
	Fn9034(m, b+8272, b+1184, 32, lB)
	a = m.M
	lC = m.ExcPending
	if lC != 0 {
		goto a
	}
	goto a2
V:
	goto cL
a3:
	wI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = wI
	wJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = wJ
	Fn10157(m, b+8272, b+1136, 710344, 5611704)
	a = m.M
	lP = m.ExcPending
	if lP != 0 {
		goto a
	}
	gw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = gw
	wK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457]))) = wK
	if base.I32_wrap_i64(gw) != 72 {
		goto dr
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = 1
	zu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[457])))
	lQ = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(zu))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = base.F64_convert_i32_u(lQ)
ds:
	gx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314])))
	if 1 < uint64(gx+-1) {
		goto dt
	}
	hp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[313])))
	hq = float64(0)
	if base.F64_gt(hp, hq)|base.F64_lt(hp, hq) == 1 {
		goto av
	}
L:
	w9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = w9
	xa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = xa
	Fn10157(m, b+8272, b+928, 3152, 5611920)
	a = m.M
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458]))) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457]))) = gE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = gE
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = gD
	xb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = xb
	xc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = xc
	Fn10157(m, b+8272, b+912, 3152, 5611992)
	a = m.M
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = gG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317]))) = gG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = gF
	xd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = xd
	xe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = xe
	Fn10157(m, b+8272, b+896, 3152, 5612064)
	a = m.M
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
	xf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = xf
	xg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327]))) = xg
	gH = int64(*(*uint32)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))))
	l5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[318])))
	if l5 != 1 {
		goto du
	}
	bp = base.I32_wrap_i64(gH)
	if bp == 72 {
		goto dv
	}
	if bp == 81 {
		goto dw
	}
	if bp != 0 {
		goto dx
	}
	Fn10017(m, 42, 96824)
	a = m.M
	l6 = m.ExcPending
	if l6 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = aS
	wn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = wn
	if aS == 0 {
		goto al
	}
	if aS != 7 {
		goto dy
	}
	zt = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[315])))
	if base.I32_trunc_sat_f64_u(zt) == 0 {
		goto al
	}
dy:
	bo = Fn10114(m, i, 2)
	a = m.M
	aA = c + bo
	*(*uint8)(unsafe.Add(a, uint32(aA)+32)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint32(aA)+16)) = uint8(bg)
	*(*float64)(unsafe.Add(a, uint32(aA)+24)) = bB
	*(*float64)(unsafe.Add(a, uint32(aA)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[317]))) = base.F64_convert_i32_u(bo)
	lK = Fn10113(m, bd+6303, bo)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[327]))) = base.F64_convert_i32_u(lK)
	if base.I32_wrap_i64(aS) != 32 {
		goto dz
	}
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[509]))) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[510]))) = aT
	wo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = wo
	wp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = wp
	wq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = wq
	wr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = wr
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aT
	Fn8768(m, b+8272, b+448, b+432, b+416)
	a = m.M
	lL = m.ExcPending
	if lL != 0 {
		goto a
	}
	ws = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = ws
	wt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = wt
dA:
	aB = Fn10049(m, c3, 72)
	a = m.M
	aC = c + aB
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = aB + 16
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(aC))) = dF
	wA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = wA
	wB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = wB
	Fn10109(m, aB, dF, b+400)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[179]))) = base.F64_convert_i32_u(aB)
	gv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[180]))) = gv
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gv
	wC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = wC
	wD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[319])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = wD
	wE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = wE
	Fn9301(m, b+8272, b+384, b+368)
	a = m.M
	lO = m.ExcPending
	if lO != 0 {
		goto a
	}
	wF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = wF
	wG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = wG
	wH = int64(*(*uint32)(unsafe.Add(a, uint32(b)+uint32(_consts[340]))))
	fq = wH
	c4 = n
	goto aH
a6:
	gm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278]))) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[277]))) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = gm
	Fn10157(m, b+8272, b+672, 54560, 6307656)
	a = m.M
	lH = m.ExcPending
	if lH != 0 {
		goto a
	}
	gp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = gq
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = gq
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = gp
	v9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = v9
	wa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = wa
	wb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = wb
	wc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = wc
	Fn9870(m, b+8272, b+656, b+640, b+624)
	a = m.M
	lI = m.ExcPending
	if lI != 0 {
		goto a
	}
	wd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = wd
	we = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = we
	goto a7
dz:
	gr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278]))) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[277]))) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gr
	Fn10157(m, b+8272, b+512, 54560, 6307728)
	a = m.M
	lM = m.ExcPending
	if lM != 0 {
		goto a
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gt
	wu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = wu
	wv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = wv
	ww = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ww
	wx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = wx
	Fn9870(m, b+8272, b+496, b+480, b+464)
	a = m.M
	lN = m.ExcPending
	if lN != 0 {
		goto a
	}
	wy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = wy
	wz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = wz
	goto dA
dr:
	wL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = wL
	wM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = wM
	Fn9872(m, b+8272, b+1120)
	a = m.M
	lR = m.ExcPending
	if lR != 0 {
		goto a
	}
	wN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314]))) = wN
	wO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313]))) = wO
	goto ds
av:
	wR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = wR
	wS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = wS
	Fn10157(m, b+8272, b+1088, 710344, 5611776)
	a = m.M
	lT = m.ExcPending
	if lT != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316]))) = aU
	gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315]))) = gy
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[318]))) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[317]))) = gy
	if aU == 0 {
		goto ak
	}
	if aU != 7 {
		goto dB
	}
	zv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[317])))
	if base.I32_trunc_sat_f64_u(zv) == 0 {
		goto ak
	}
dB:
	dG = 0
	dH = Fn10106(m, dG, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+dH))) = dG
	gz = 37
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328]))) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = gz
	dI = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[327]))) = base.F64_convert_i32_u(dI)
	dJ = *(*int32)(unsafe.Add(a, uint32(c+dI)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = base.F64_convert_i32_u(dJ)
	dK = c + dJ
	wT = int64(*(*uint8)(unsafe.Add(a, uint32(dK)+uint32(_consts[621]))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332]))) = wT
	zw = *(*float64)(unsafe.Add(a, uint32(dK)+uint32(_consts[622])))
	wU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = wU
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = zw
	wV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460]))) = wV
	wW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = wW
	wX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = wX
	Fn10157(m, b+8272, b+1072, 710344, 5611848)
	a = m.M
	lU = m.ExcPending
	if lU != 0 {
		goto a
	}
	gA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[464]))) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[463]))) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = 72
	hr = base.F64_convert_i32_u(dH)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = hr
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aV
	wY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331])))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = wY
	wZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332])))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = wZ
	w0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = w0
	w1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[304])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = w1
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gA
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gB
	Fn9876(m, b+4928, b+1056, b+1040, b+1024, b+1008)
	a = m.M
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	w2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = w2
	w3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = w3
	w4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = w4
	w5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = w5
	Fn9212(m, b+8272, b+992, b+976)
	a = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = hr
	gC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = gC
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gC
	w6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = w6
	w7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = w7
	w8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189])))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = w8
	Fn9899(m, b+8272, b+960, b+944)
	a = m.M
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	goto L
dt:
	if gx == 0 {
		goto L
	}
	wP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[314])))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = wP
	wQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = wQ
	lS = Fn10003(m, b+1104)
	a = m.M
	if lS == 0 {
		goto L
	}
	goto av
du:
	if gH == 0 {
		goto cJ
	}
	xQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = xQ
	xR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458])))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = xR
	xS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = xS
	xT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = xT
	xU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = xU
	xV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = xV
	Fn9292(m, b+8272, b+880, b+864, b+848)
	a = m.M
	mh = m.ExcPending
	if mh != 0 {
		goto a
	}
	gI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278]))) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[277]))) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = gI
	g = n
	goto d
M:
	xO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[330]))) = xO
	xP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[329]))) = xP
	g = n
	goto d
dx:
	xG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = xG
	xH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = xH
	xI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = xI
	xJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = xJ
	xK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = xK
	xL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = xL
	Fn9292(m, b+8272, b+736, b+720, b+704)
	a = m.M
	mg = m.ExcPending
	if mg != 0 {
		goto a
	}
	xM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332]))) = xM
	xN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = xN
	goto M
dw:
	xv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328])))
	if xv != 1 {
		goto dC
	}
	zy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[327])))
	K = zy
dD:
	ah = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[317])))
	if base.F64_gt(ah, float64(-1)) == 0 {
		goto aw
	}
	if base.F64_lt(ah, float64(4.294967296e+09)) == 0 {
		goto aw
	}
	aE = base.I32_trunc_sat_f64_u(ah)
dE:
	if base.F64_ne(ah, base.F64_convert_i32_u(aE)) != 0 {
		goto ax
	}
	zA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[313])))
	dN = c + base.I32_trunc_sat_f64_u(zA)
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	if dO != -1 {
		dV = dO
		goto dF
	}
	xA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458])))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = xA
	xB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = xB
	bq = b + 816
	ma = 0
	mb = m.G0
	aa = mb - 16
	m.G0 = aa
	dP = *(*int32)(unsafe.Add(a, _consts[3]))
	zB = *(*float64)(unsafe.Add(a, uint32(bq)))
	dQ = dP + base.I32_trunc_sat_f64_u(zB)
	mc = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	md = *(*int32)(unsafe.Add(a, uint32(dQ)+8))
	me = *(*int32)(unsafe.Add(a, uint32(mc-md+dP)))
	if me&2147483647 == 2147483646 {
		dU = ma
		goto dG
	}
	xC = *(*int64)(unsafe.Add(a, uint32(bq)+8))
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = xC
	xD = *(*int64)(unsafe.Add(a, uint32(bq)))
	*(*int64)(unsafe.Add(a, uint32(aa))) = xD
	dR = Fn9061(m, aa)
	a = m.M
	dS = 0
	if dS < dR {
		goto dH
	}
	dT = dS
dI:
	dU = dT
dG:
	m.G0 = aa + 16
	dV = dU
dF:
	if uint32(dV) <= uint32(aE) {
		goto ax
	}
	mf = *(*int32)(unsafe.Add(a, uint32(dN)+4))
	if base.F64_lt(base.F64_abs(K), float64(9.223372036854776e+18)) == 0 {
		goto dJ
	}
	dX = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(K))
dK:
	*(*uint8)(unsafe.Add(a, uint32(c+mf+aE)+4)) = uint8(dX)
ax:
	xE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332]))) = xE
	xF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = xF
	goto M
dv:
	zx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[313])))
	ag = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[317])))
	if base.F64_gt(ag, float64(-1)) == 0 {
		goto ay
	}
	if base.F64_lt(ag, float64(4.294967296e+09)) == 0 {
		goto ay
	}
	aD = base.I32_trunc_sat_f64_u(ag)
dL:
	if 2147483646 < uint32(aD) {
		goto az
	}
	if base.F64_ne(ag, base.F64_convert_i32_u(aD)) != 0 {
		goto az
	}
	xh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = xh
	xi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = xi
	Fn10112(m, base.I32_trunc_sat_f64_u(zx), aD, b+752)
	a = m.M
	xj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = xj
	xk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460]))) = xk
dM:
	xt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[332]))) = xt
	xu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[331]))) = xu
	goto M
ay:
	if base.F64_gt(ag, float64(0)) != 0 {
		goto dN
	}
	dL = 0
dO:
	aD = dL
	goto dL
dN:
	dL = -1
	goto dO
az:
	xl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[457])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = xl
	xm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[458])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = xm
	xn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[315])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = xn
	xo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[316])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = xo
	xp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = xp
	xq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = xq
	Fn9292(m, b+8272, b+800, b+784, b+768)
	a = m.M
	l7 = m.ExcPending
	if l7 != 0 {
		goto a
	}
	xr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[461]))) = xr
	xs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[460]))) = xs
	goto dM
dC:
	l8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[328])))
	if l8 != 1 {
		goto dP
	}
	xw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429]))) = xw
	xx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432]))) = xx
dQ:
	zz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	K = zz
	goto dD
dP:
	xy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[328])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = xy
	xz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = xz
	Fn9062(m, b+8272, b+832)
	a = m.M
	l9 = m.ExcPending
	if l9 != 0 {
		goto a
	}
	goto dQ
aw:
	if base.F64_gt(ah, float64(0)) != 0 {
		goto dR
	}
	dM = 0
dS:
	aE = dM
	goto dE
dR:
	dM = -1
	goto dS
dH:
	dT = dR
	goto dI
dJ:
	if 9218868437227405311 < base.I64_reinterpret_f64(K)&9223372036854775807 {
		dW = 0
		goto dT
	}
	hs = float64(4.294967296e+09)
	bD = base.F64_copysign(base.F64_sub(K, base.F64_mul(base.F64_trunc(base.F64_mul(K, float64(2.3283064365386963e-10))), hs)), K)
	if base.F64_lt(bD, float64(0)) != 0 {
		goto dU
	}
	ht = bD
dV:
	dW = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(ht))
dT:
	dX = dW
	goto dK
dU:
	ht = base.F64_add(bD, hs)
	goto dV
W:
	mt = *(*int32)(unsafe.Add(a, _consts[12]))
	mu = Fn10113(m, mt+6304, i)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346]))) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[347]))) = base.F64_convert_i32_u(mu)
	if base.I32_wrap_i64(aW) != 32 {
		goto dW
	}
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194]))) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))) = aX
	x0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = x0
	x1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = x1
	x2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[347])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = x2
	x3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = x3
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = aX
	Fn8768(m, b+8272, b+2576, b+2560, b+2544)
	a = m.M
	mv = m.ExcPending
	if mv != 0 {
		goto a
	}
	x4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[449]))) = x4
	x5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[448]))) = x5
	y = b + 6160
	goto e
dW:
	gL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[278]))) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[277]))) = gM
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = gM
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = gL
	Fn10157(m, b+8272, b+2640, 54560, 6307800)
	a = m.M
	mw = m.ExcPending
	if mw != 0 {
		goto a
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[288]))) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[287]))) = gO
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = gO
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = gN
	x6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = x6
	x7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = x7
	x8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[347])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = x8
	x9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = x9
	Fn9870(m, b+8272, b+2624, b+2608, b+2592)
	a = m.M
	mx = m.ExcPending
	if mx != 0 {
		goto a
	}
	ya = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[429])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[449]))) = ya
	yb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[448]))) = yb
	y = b + 6160
	goto e
}
func Fn9840(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b int32
	_ = c
	c = 35128696
	b = *(*int32)(unsafe.Add(a, _consts[624]))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	}
	*(*int32)(unsafe.Add(a, _consts[624])) = l0
	return l0
}

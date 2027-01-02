package p120

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p119"
	"math"
	"unsafe"
)

func Fn1188(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c4, b, c5, c6, c, h, e, ai, k, c7, l, F, c8, aj, ak, al int32
	var c9, da, db, dc, dd, de, df, am, n, dg, o, G, dh, an, ao, ap int32
	var di, dj, dk, aq, p, dl, q, H, dm, ar, as, at, dn, do, dp, dq int32
	var dr, ds, dt, au, r, du, s, I, dv, av, aw, ax, dw, dx, dy, dz int32
	var dA, dB, J, dC, ay, az, aA, dD, aB, K, dE, dF, aC, aD, aE, dG int32
	var aF, L, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, aG int32
	var t, dU, u, N, dV, aH, aI, aJ, dW, dX, dY, O, v, dZ, w, P int32
	var d0, aK, aL, aM, d1, d2, d3, d4, d5, d6, aN, x, d7, y, Q, d8 int32
	var aO, aP, aQ, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, aR int32
	var z, el, A, R, em, aS, aT, aU, en, aV, eo, aW, ep, eq, er, es int32
	var et, eu, ev, ew, ex, aX, i, ey, B, S, ez, aY, aZ, a0, a1, eA int32
	var eB, eC, eD, eE, eF, a2, j, eG, C, T, eH, a3, a4, a5, a6, eI int32
	var eJ, eK, eL, eM, eN, eO, a7, a8, a9, eP, eQ, eR, eS, eT, eU, eV int32
	var ba, bb, eW, eX, eY, eZ int32
	var d, bc, bd, be, U, e0, e1, bf, e2, e3, e4, e5, V, W, bg, bh int64
	var e6, e7, bi, e8, e9, bj, bk, fa, fb, bl, fc, fd, bm, bn, fe, ff int64
	var bo, fg, fh, fi, fj, fk, fl, bp, bq, fm, fn, fo, fp, fq, fr, fs int64
	var ft, fu, fv, br, bs, bt, fw, fx, fy, fz, fA, fB, fC, fD, fE, bu int64
	var fF, fG, fH, fI, bv, bw, fJ, fK, fL, fM, X, fN, fO, fP, Y, bx int64
	var by, fQ, fR, Z, fS, bz, bA, fT, fU, fV, fW, fX, fY, fZ, f0, f1 int64
	var f2, bB, D, bC, f3, bD, bE, f4, f5, f6, f7, f8, f9, ga, gb, bF int64
	var bG, gc, bH, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq int64
	var gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, bI, gC, gD, bJ, gE int64
	var gF, bK, bL, gG, gH, bM, gI, gJ, aa, gK, gL, gM, gN, gO, gP, gQ int64
	var bN, bO, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4 int64
	var bP, bQ, bR, g5, g6, g7, g8, g9, ha, hb, hc, hd, ab, he, bS, hf int64
	var hg, hh, hi, hj, hk, hl, hm, bT, bU, hn, ho, bV, bW, hp, hq, hr int64
	var hs, ht, hu, hv, hw, hx, hy, bX, hz, hA, hB, hC, ac, hD, hE, hF int64
	var hG, hH, bY, bZ, ad, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, b0, b1 int64
	var b2, hR, b3, b4, b5, hS, hT, hU, hV, hW, hX, hY, b6, b7, hZ, h0 int64
	var b8, h1, f, b9, h2, h3, ae, h4, h5, h6, h7, h8, h9, ia, ib, ic int64
	var id, ca, ie, ig, ih, ii, ij, ik, il, im, cb, cc, in, io, ip, iq int64
	var ir, is, it, iu, iv, cd, iw, ix, iy, iz, ce, iA, iB, af, iC, iD int64
	var iE, iF, iG, ag, iH, iI, iJ, iK, iL, iM, iN, cf, cg, ch, ci, iO int64
	var cj, ck, cl, iP, iQ, iR, iS, iT, iU, iV, iW, iX, cm, cn, iY, iZ int64
	var co, cp, cq, i0, cr, cs, ct, cu, i1, i2, i3, i4, cv, cw, i5, i6 int64
	var i7, i8, i9, ja int64
	var jb, jc, jd, je, jf, cx, cy, cz, cA, cB, cC, jg, jh, ji, jj, cD float64
	var cE, jk, jl, jm, jn, jo, E, jp, cF, cG, jq, cH, jr, js, cI, cJ float64
	var cK, cL, cM, cN, jt, ju, jv, jw, ah, cO, cP, jx, jy, cQ, cR, cS float64
	var cT, cU, cV, jz, jA, jB, jC, jD, cW, g, jE, cX, cY, jF, jG, cZ float64
	var jH, jI, jJ, c0, c1, c2, c3, jK, jL, jM float64
	c4 = m.G0
	b = c4 - 4464
	m.G0 = b
	if 33030144 <= uint32(b+2400) {
		goto s
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(c5-(b+2400)) < 131073 {
		goto s
	}
	Fn8678(m, b+2400)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
s:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = d
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	h = Fn10114(m, l1, 4)
	a = m.M
	e = c + h
	jb = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = jb
	bc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+64)) = uint8(bc)
	if uint32(base.I32_wrap_i64(bc)) < 3 {
		goto Q
	}
	Fn10056(m, h)
	a = m.M
Q:
	jc = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = jc
	bd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(bd)
	if uint32(base.I32_wrap_i64(bd)) < 3 {
		goto R
	}
	Fn10056(m, h)
	a = m.M
R:
	jd = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = jd
	be = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(be)
	if uint32(base.I32_wrap_i64(be)) < 3 {
		goto S
	}
	Fn10056(m, h)
	a = m.M
S:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = U
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = e1
	bf = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bf
	ai = 0
	je = *(*float64)(unsafe.Add(a, uint32(l2)))
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if e2 == bf {
		goto T
	}
	k = ai
U:
	if k == 0 {
		l = ai
		goto V
	}
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = c7
V:
	if l == 0 {
		goto t
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[4])))
	if int32(uint32(F)>>16) != l {
		goto t
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	aj = c + c8
	ak = F & 65535
	al = ak << 3
	e3 = int64(*(*uint8)(unsafe.Add(a, uint32(aj+ak+al&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e3
	jf = *(*float64)(unsafe.Add(a, uint32(aj+al+F&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = jf
W:
	V = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = V
	bg = 4688570056194392064
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = bg
	bh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = V
	e6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	e7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = e6
	Fn9870(m, b+2112, b+1904, b+1888, b+1872)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	if 1 < uint64(bi+-1) {
		goto X
	}
	cx = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	cy = float64(0)
	if base.F64_gt(cx, cy)|base.F64_lt(cx, cy) == 1 {
		goto u
	}
b:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	if bI == 0 {
		goto e
	}
	if bI != 7 {
		goto Y
	}
	js = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	if base.I32_trunc_sat_f64_u(js) == 0 {
		goto e
	}
Y:
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = gD
	Fn10157(m, b+2352, b+1152, 268376, 3217200)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if 1 < uint64(bJ+-1) {
		goto Z
	}
	cI = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	cJ = float64(0)
	if base.F64_gt(cI, cJ)|base.F64_lt(cI, cJ) != 1 {
		goto e
	}
k:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aa
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = gK
	if 1 < uint64(aa+-1) {
		goto aa
	}
	cM = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	cN = float64(0)
	if base.F64_gt(cM, cN)|base.F64_lt(cM, cN) != 1 {
		goto l
	}
v:
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = gY
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(O)
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	gZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = g0
	jv = *(*float64)(unsafe.Add(a, uint32(l2)))
	g1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if g1 == 7 {
		goto ab
	}
	v = O
ac:
	if v == 0 {
		w = O
		goto ad
	}
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = dZ
ad:
	if w == 0 {
		goto w
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[5])))
	if int32(uint32(P)>>16) != w {
		goto w
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aK = c + d0
	aL = P & 65535
	aM = aL << 3
	g2 = int64(*(*uint8)(unsafe.Add(a, uint32(aK+aL+aM&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = g2
	jw = *(*float64)(unsafe.Add(a, uint32(aK+aM+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = jw
ae:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bP
	d2 = *(*int32)(unsafe.Add(a, _consts[6]))
	d3 = Fn10113(m, d2+1847, h)
	a = m.M
	bR = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bR
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = g5
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = base.F64_convert_i32_u(d3)
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	g8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ha
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bR
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = hb
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = g8
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = g7
	Fn9876(m, b+2144, b+976, b+960, b+944, b+928)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hd
	Fn10157(m, b+4448, b+912, 214592, 3218208)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ab
	he = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = he
	if 1 < uint64(ab+-1) {
		goto af
	}
	ah = float64(0)
	cO = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	if base.F64_gt(cO, ah)|base.F64_lt(cO, ah) == 1 {
		goto x
	}
	cW = ah
ag:
	f = 7
	g = cW
m:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	if b9 == 0 {
		goto h
	}
	if b9 != 7 {
		goto ah
	}
	jE = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	if base.I32_trunc_sat_f64_u(jE) == 0 {
		goto h
	}
ah:
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = h3
	Fn10157(m, b+4448, b+528, 214592, 3219072)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ae
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = h4
	if 1 < uint64(ae+-1) {
		goto ai
	}
	cX = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	cY = float64(0)
	if base.F64_gt(cX, cY)|base.F64_lt(cX, cY) == 1 {
		goto y
	}
h:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = f
	if 1 < uint64(f+-1) {
		goto aj
	}
	cZ = float64(0)
	if base.F64_gt(g, cZ)|base.F64_lt(g, cZ) == 1 {
		goto z
	}
A:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	if ce == 0 {
		goto f
	}
	if ce != 7 {
		goto ak
	}
	jJ = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	if base.I32_trunc_sat_f64_u(jJ) == 0 {
		goto f
	}
ak:
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = iB
	Fn10157(m, b+4448, b+368, 268392, 3219504)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = af
	iC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = iC
	if 1 < uint64(af+-1) {
		goto al
	}
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	c1 = float64(0)
	if base.F64_gt(c0, c1)|base.F64_lt(c0, c1) != 1 {
		goto f
	}
am:
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = iZ
	Fn10157(m, b+4448, b+336, 268376, 3219576)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = co
	Fn10015(m, b+320)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
T:
	k = base.I32_trunc_sat_f64_u(je)
	goto U
t:
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = e5
	Fn9162(m, b+4448, b+1920, 245184, 3216336)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto W
g:
	m.G0 = b + 4464
	return
n:
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 37
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(ba)
	bb = c + ba
	cq = int64(*(*uint8)(unsafe.Add(a, uint32(bb)+16)))
	jM = *(*float64)(unsafe.Add(a, uint32(bb)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = jM
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cq
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i0
	Fn10157(m, b+4448, b+128, 376, 3219936)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cr
	Fn8763(m, b+1952, b+112)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	ct = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = ct
	cu = 4688551914252533760
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ct
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i4
	Fn9218(m, b+4448, b+96, b+80, b+64)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cw
	i5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ja
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	goto g
i:
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = h0
	Fn10157(m, b+4448, b+704, 214592, 3219000)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = b8
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = h1
	jD = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	f = b8
	g = jD
	goto m
B:
	Fn10017(m, 42, 96968)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bj
	bk = 4639270566145032192
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = bk
	fa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bj
	Fn9906(m, b+2080, b+1840, b+1824)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	if 1 < uint64(bl+-1) {
		goto an
	}
	cz = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	cA = float64(0)
	if base.F64_gt(cz, cA)|base.F64_lt(cz, cA) != 1 {
		goto o
	}
p:
	am = 0
	jg = *(*float64)(unsafe.Add(a, uint32(l2)))
	fi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fi == 7 {
		goto ao
	}
	n = am
ap:
	if n == 0 {
		o = am
		goto aq
	}
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = dg
aq:
	if o == 0 {
		goto C
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[7])))
	if int32(uint32(G)>>16) != o {
		goto C
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	an = c + dh
	ao = G & 65535
	ap = ao << 3
	fj = int64(*(*uint8)(unsafe.Add(a, uint32(an+ao+ap&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = fj
	jh = *(*float64)(unsafe.Add(a, uint32(an+ap+G&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = jh
ar:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bp
	Fn10157(m, b+2288, b+1728, 216864, 3216480)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = fp
	Fn9881(m, b+2384, b+1712, b+1696)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	fq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = fr
	aq = 0
	ji = *(*float64)(unsafe.Add(a, uint32(l2)))
	fs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fs == 7 {
		goto as
	}
	p = aq
at:
	if p == 0 {
		q = aq
		goto au
	}
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = dl
au:
	if q == 0 {
		goto D
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[8])))
	if int32(uint32(H)>>16) != q {
		goto D
	}
	dm = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	ar = c + dm
	as = H & 65535
	at = as << 3
	ft = int64(*(*uint8)(unsafe.Add(a, uint32(ar+as+at&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ft
	jj = *(*float64)(unsafe.Add(a, uint32(ar+at+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = jj
av:
	br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = br
	do = *(*int32)(unsafe.Add(a, _consts[6]))
	dp = Fn10113(m, do+1846, h)
	a = m.M
	bt = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bt
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fw
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = base.F64_convert_i32_u(dp)
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fz = *(*int64)(unsafe.Add(a, uint32(l2)))
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bt
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = fz
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = fy
	Fn9876(m, b+2368, b+1664, b+1648, b+1632, b+1616)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fE
	Fn10157(m, b+2304, b+1600, 268376, 3216696)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	if 1 < uint64(bu+-1) {
		goto aw
	}
	cD = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	cE = float64(0)
	if base.F64_gt(cD, cE)|base.F64_lt(cD, cE) != 1 {
		goto q
	}
ax:
	au = 0
	jk = *(*float64)(unsafe.Add(a, uint32(l2)))
	fJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fJ == 7 {
		goto ay
	}
	r = au
az:
	if r == 0 {
		s = au
		goto aA
	}
	du = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = du
aA:
	if s == 0 {
		goto E
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[9])))
	if int32(uint32(I)>>16) != s {
		goto E
	}
	dv = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	av = c + dv
	aw = I & 65535
	ax = aw << 3
	fK = int64(*(*uint8)(unsafe.Add(a, uint32(av+aw+ax&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = fK
	jl = *(*float64)(unsafe.Add(a, uint32(av+ax+I&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = jl
aB:
	X = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = X
	fN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = fN
	if X == 0 {
		goto B
	}
	if X != 7 {
		goto aC
	}
	jm = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	if base.I32_trunc_sat_f64_u(jm) == 0 {
		goto B
	}
aC:
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fP
	Fn10157(m, b+4448, b+1552, 263232, 3216912)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = Y
	bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bx
	by = Y & 4294967295
	if by != 72 {
		goto aD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = 1
	jn = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	dy = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(jn))))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = base.F64_convert_i32_u(dy)
	J = b + 2304
F:
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 1
	jo = *(*float64)(unsafe.Add(a, uint32(J)))
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = base.F64_add(jo, float64(-1))
aE:
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = f2
	Fn9878(m, b+4448, b+1472, b+1456)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	bB = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bB
	D = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = D
	E = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = E
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = base.F64_convert_i32_u(ay)
	az = *(*int32)(unsafe.Add(a, uint32(c+ay)))
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = base.F64_convert_i32_u(az)
	aA = c + az
	bC = int64(*(*uint8)(unsafe.Add(a, uint32(aA)+320)))
	jp = *(*float64)(unsafe.Add(a, uint32(aA)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = jp
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bC
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = f3
	Fn10157(m, b+2224, b+1440, 245992, 3216984)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	cF = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	cG = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	if bE != 1 {
		goto aF
	}
	if bD != 1 {
		goto d
	}
	if base.F64_ne(cF, cG) != 0 {
		goto d
	}
c:
	if by != 72 {
		goto aG
	}
	jr = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	dJ = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(jr))+12))
	if dJ == 0 {
		goto aH
	}
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = gm
	Fn10157(m, b+2192, b+1232, 212544, 3217128)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = gr
	Fn9881(m, b+2208, b+1216, b+1200)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto b
X:
	if bi == 0 {
		goto b
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = e9
	db = Fn10003(m, b+1856)
	a = m.M
	if db == 0 {
		goto b
	}
	goto u
o:
	bm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bm
	bn = 4631811479262199808
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = bn
	fe = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ff
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bm
	Fn9906(m, b+2048, b+1792, b+1776)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	if 1 < uint64(bo+-1) {
		goto aI
	}
	cB = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	cC = float64(0)
	if base.F64_gt(cB, cC)|base.F64_lt(cB, cC) == 1 {
		goto p
	}
	goto b
an:
	if bl == 0 {
		goto o
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = fd
	dd = Fn10003(m, b+1808)
	a = m.M
	if dd != 0 {
		goto p
	}
	goto o
aI:
	if bo == 0 {
		goto b
	}
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = fh
	df = Fn10003(m, b+1760)
	a = m.M
	if df == 0 {
		goto b
	}
	goto p
ao:
	n = base.I32_trunc_sat_f64_u(jg)
	goto ap
C:
	fk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = fl
	Fn9162(m, b+4448, b+1744, 245536, 3216408)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto ar
as:
	p = base.I32_trunc_sat_f64_u(ji)
	goto at
D:
	fu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = fv
	Fn9162(m, b+4448, b+1680, 268336, 3216552)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto av
q:
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = fI
	Fn10157(m, b+4448, b+1168, 214592, 3216768)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bw
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bv
	*(*int64)(unsafe.Add(a, uint32(l0))) = bw
	goto g
aw:
	if bu == 0 {
		goto q
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = fG
	ds = Fn10003(m, b+1584)
	a = m.M
	if ds != 0 {
		goto ax
	}
	goto q
ay:
	r = base.I32_trunc_sat_f64_u(jk)
	goto az
E:
	fL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fM
	Fn9162(m, b+4448, b+1568, 245536, 3216840)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto aB
aD:
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fR
	Fn9872(m, b+4448, b+1536)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = Z
	fS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = fS
	if base.I32_wrap_i64(Z) != 4 {
		goto aJ
	}
	bz = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bz
	bA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bA
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = fU
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bA
	Fn9070(m, b+4448, 1, b+1504, b+1488)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	fV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = fW
	goto aE
aJ:
	if Z == 1 {
		J = b + 2304
		goto F
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = fY
	Fn9067(m, b+4448, b+1520)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	J = b + 4448
	goto F
d:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = base.F64_convert_i32_u(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(c+aC)))
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = base.F64_convert_i32_u(aD)
	bF = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bF
	aE = c + aD
	jq = *(*float64)(unsafe.Add(a, uint32(aE)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = jq
	bG = int64(*(*uint8)(unsafe.Add(a, uint32(aE)+320)))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = bG
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = gc
	Fn10157(m, b+2160, b+1360, 246024, 3217056)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = D
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	cH = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	if D != 1 {
		goto aK
	}
	if bH != 1 {
		goto b
	}
	if base.F64_eq(E, cH) != 0 {
		goto c
	}
	goto b
aF:
	aB = base.I32_wrap_i64(bD)
	K = base.I32_wrap_i64(bE)
	if K&-129 != 67 {
		goto aL
	}
	if aB&-129 == 67 {
		goto aM
	}
aL:
	if K != aB {
		goto d
	}
	if K != 4 {
		goto aN
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = f7
	dE = Fn10146(m, b+1424, b+1408)
	a = m.M
	if dE != 0 {
		goto d
	}
	goto c
aM:
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = gb
	dF = Fn10130(m, b+1392, b+1376)
	a = m.M
	if dF != 0 {
		goto c
	}
	goto d
aN:
	if base.I32_trunc_sat_f64_u(cF) != base.I32_trunc_sat_f64_u(cG) {
		goto d
	}
	goto c
aK:
	aF = base.I32_wrap_i64(bH)
	L = base.I32_wrap_i64(D)
	if L&-129 != 67 {
		goto aO
	}
	if aF&-129 == 67 {
		goto aP
	}
aO:
	if L != aF {
		goto b
	}
	if L != 4 {
		goto aQ
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = gg
	dH = Fn10146(m, b+1344, b+1328)
	a = m.M
	if dH == 0 {
		goto c
	}
	goto b
aP:
	gh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = gk
	dI = Fn10130(m, b+1312, b+1296)
	a = m.M
	if dI == 0 {
		goto b
	}
	goto c
aQ:
	if base.I32_trunc_sat_f64_u(E) == base.I32_trunc_sat_f64_u(cH) {
		goto c
	}
	goto b
aG:
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = gx
	Fn10157(m, b+2128, b+1280, 212544, 6202824)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = gB
	Fn9881(m, b+4448, b+1264, b+1248)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto b
aH:
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = gt
	Fn8734(m, b+4448, b+1184)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	gu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = gv
	goto b
e:
	bK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bK
	bL = 4631811479262199808
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = bL
	gG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = gH
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bK
	Fn9906(m, b+2000, b+1120, b+1104)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	if 1 < uint64(bM+-1) {
		goto aR
	}
	cK = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	cL = float64(0)
	if base.F64_gt(cK, cL)|base.F64_lt(cK, cL) == 1 {
		goto k
	}
	goto n
Z:
	if bJ == 0 {
		goto e
	}
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gF
	dQ = Fn10003(m, b+1136)
	a = m.M
	if dQ != 0 {
		goto k
	}
	goto e
aR:
	if bM == 0 {
		goto n
	}
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gJ
	dS = Fn10003(m, b+1088)
	a = m.M
	if dS == 0 {
		goto n
	}
	goto k
l:
	aG = 0
	jt = *(*float64)(unsafe.Add(a, uint32(l2)))
	gN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gN == 7 {
		goto aS
	}
	t = aG
aT:
	if t == 0 {
		u = aG
		goto aU
	}
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = dU
aU:
	if u == 0 {
		goto G
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[10])))
	if int32(uint32(N)>>16) != u {
		goto G
	}
	dV = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	aH = c + dV
	aI = N & 65535
	aJ = aI << 3
	gO = int64(*(*uint8)(unsafe.Add(a, uint32(aH+aI+aJ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = gO
	ju = *(*float64)(unsafe.Add(a, uint32(aH+aJ+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = ju
aV:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bN
	Fn10157(m, b+2320, b+1040, 216864, 3217344)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gU
	Fn9881(m, b+4448, b+1024, b+1008)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	gV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = gW
	goto v
aa:
	if aa == 0 {
		goto l
	}
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = gM
	dT = Fn10003(m, b+1072)
	a = m.M
	if dT != 0 {
		goto v
	}
	goto l
aS:
	t = base.I32_trunc_sat_f64_u(jt)
	goto aT
G:
	gP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = gQ
	Fn9162(m, b+4448, b+1056, 245536, 3217272)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	goto aV
ab:
	v = base.I32_trunc_sat_f64_u(jv)
	goto ac
w:
	g3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = g4
	Fn9162(m, b+4448, b+992, 268336, 3217416)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	goto ae
x:
	hh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = hi
	aN = 0
	jx = *(*float64)(unsafe.Add(a, uint32(l2)))
	hj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hj == 7 {
		goto aW
	}
	x = aN
aX:
	if x == 0 {
		y = aN
		goto aY
	}
	d7 = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = d7
aY:
	if y == 0 {
		goto H
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[11])))
	if int32(uint32(Q)>>16) != y {
		goto H
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	aO = c + d8
	aP = Q & 65535
	aQ = aP << 3
	hk = int64(*(*uint8)(unsafe.Add(a, uint32(aO+aP+aQ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = hk
	jy = *(*float64)(unsafe.Add(a, uint32(aO+aQ+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = jy
aZ:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bT
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ho
	Fn10157(m, b+4448, b+864, 214592, 3218352)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bW
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hs
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hr
	Fn9870(m, b+2272, b+848, b+832, b+816)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hu
	Fn10157(m, b+2256, b+800, 97528, 3218424)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hw
	ed = Fn10129(m, b+784, 97848, 23)
	a = m.M
	if ed != 0 {
		goto a0
	}
	cW = float64(0)
	goto ag
af:
	cP = float64(0)
	bS = 7
	if ab == 0 {
		f = bS
		g = cP
		goto m
	}
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hg
	d6 = Fn10003(m, b+896)
	a = m.M
	if d6 == 0 {
		f = bS
		g = cP
		goto m
	}
	goto x
aW:
	x = base.I32_trunc_sat_f64_u(jx)
	goto aX
H:
	hl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hm
	Fn9162(m, b+4448, b+880, 280944, 3218280)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	goto aZ
a0:
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = hy
	Fn10157(m, b+2336, b+768, 268376, 3218496)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	if 1 < uint64(bX+-1) {
		goto a1
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	cR = float64(0)
	if base.F64_gt(cQ, cR)|base.F64_lt(cQ, cR) == 1 {
		goto i
	}
I:
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = hC
	Fn10157(m, b+4448, b+736, 268408, 3218568)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = ac
	hD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = hD
	if 1 < uint64(ac+-1) {
		goto a2
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	cT = float64(0)
	if base.F64_gt(cS, cT)|base.F64_lt(cS, cT) == 1 {
		goto i
	}
J:
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hH
	Fn10157(m, b+4448, b+688, 214592, 3218640)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bY
	Fn10157(m, b+4448, b+672, 135208, 3218712)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = ad
	hI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = hI
	if 1 < uint64(ad+-1) {
		goto a3
	}
	cU = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	cV = float64(0)
	if base.F64_gt(cU, cV)|base.F64_lt(cU, cV) == 1 {
		goto K
	}
r:
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = hY
	Fn10157(m, b+4448, b+544, 214592, 3218928)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = b7
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b6
	*(*int64)(unsafe.Add(a, uint32(l0))) = b7
	goto g
a1:
	if bX == 0 {
		goto I
	}
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hA
	ef = Fn10003(m, b+752)
	a = m.M
	if ef != 0 {
		goto i
	}
	goto I
a2:
	if ac == 0 {
		goto J
	}
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hF
	eh = Fn10003(m, b+720)
	a = m.M
	if eh != 0 {
		goto i
	}
	goto J
K:
	hL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = hM
	aR = 0
	jz = *(*float64)(unsafe.Add(a, uint32(l2)))
	hN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hN == 7 {
		goto a4
	}
	z = aR
a5:
	if z == 0 {
		A = aR
		goto a6
	}
	el = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = el
a6:
	if A == 0 {
		goto L
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[12])))
	if int32(uint32(R)>>16) != A {
		goto L
	}
	em = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	aS = c + em
	aT = R & 65535
	aU = aT << 3
	hO = int64(*(*uint8)(unsafe.Add(a, uint32(aS+aT+aU&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = hO
	jA = *(*float64)(unsafe.Add(a, uint32(aS+aU+R&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = jA
a7:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = 37
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = base.F64_convert_i32_u(aV)
	eo = *(*int32)(unsafe.Add(a, uint32(c+aV)))
	aW = c + eo
	b2 = int64(*(*uint8)(unsafe.Add(a, uint32(aW)+944)))
	jB = *(*float64)(unsafe.Add(a, uint32(aW)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = jB
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = b2
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hR
	Fn10157(m, b+4448, b+624, 276216, 3218856)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = b4
	jC = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = jC
	b5 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = b5
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hW
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b3
	Fn9876(m, b+4448, b+608, b+592, b+576, b+560)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	goto r
a3:
	if ad == 0 {
		goto r
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hK
	ek = Fn10003(m, b+656)
	a = m.M
	if ek == 0 {
		goto r
	}
	goto K
a4:
	z = base.I32_trunc_sat_f64_u(jz)
	goto a5
L:
	hP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hQ
	Fn9162(m, b+4448, b+640, 245448, 3218784)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	goto a7
y:
	h7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ia
	Fn10157(m, b+4448, b+496, 268424, 3219144)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	ib = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = ic
	ex = *(*int32)(unsafe.Add(a, uint32(b)+2360))
	if ex == 0 {
		goto a8
	}
	aX = 0
	jF = *(*float64)(unsafe.Add(a, uint32(l2)))
	id = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if id == 7 {
		goto a9
	}
	i = aX
ba:
	if i == 0 {
		B = aX
		goto bb
	}
	ey = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	B = ey
bb:
	if B == 0 {
		goto M
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[13])))
	if int32(uint32(S)>>16) != B {
		goto M
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	ez = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	aY = c + ez
	aZ = S & 65535
	a0 = 3
	a1 = aZ << (uint(a0) % 32)
	jG = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	*(*float64)(unsafe.Add(a, uint32(aY+a1+S&65528)+8)) = jG
	*(*uint8)(unsafe.Add(a, uint32(aY+aZ+a1&524224))) = uint8(ca)
	if uint32(base.I32_wrap_i64(ca)) < uint32(a0) {
		goto N
	}
	Fn10056(m, i)
	a = m.M
N:
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = im
	Fn10157(m, b+4448, b+448, 214592, 3219288)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = cc
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cb
	*(*int64)(unsafe.Add(a, uint32(l0))) = cc
	goto g
ai:
	if ae == 0 {
		goto h
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = h6
	ev = Fn10003(m, b+512)
	a = m.M
	if ev == 0 {
		goto h
	}
	goto y
a8:
	Fn10017(m, 42, 96824)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	i = base.I32_trunc_sat_f64_u(jF)
	goto ba
M:
	ie = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ii
	Fn9166(m, b+4448, b+480, 245536, b+464, 3219216, 1)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	goto N
z:
	ip = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = is
	Fn10157(m, b+4448, b+416, 268424, 3219360)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	it = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = iu
	eF = *(*int32)(unsafe.Add(a, uint32(b)+2360))
	if eF == 0 {
		goto bc
	}
	a2 = 0
	jH = *(*float64)(unsafe.Add(a, uint32(l2)))
	iv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iv == 7 {
		goto bd
	}
	j = a2
be:
	if j == 0 {
		C = a2
		goto bf
	}
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	C = eG
bf:
	if C == 0 {
		goto O
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[14])))
	if int32(uint32(T)>>16) != C {
		goto O
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	eH = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	a3 = c + eH
	a4 = T & 65535
	a5 = 3
	a6 = a4 << (uint(a5) % 32)
	jI = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	*(*float64)(unsafe.Add(a, uint32(a3+a6+T&65528)+8)) = jI
	*(*uint8)(unsafe.Add(a, uint32(a3+a4+a6&524224))) = uint8(cd)
	if uint32(base.I32_wrap_i64(cd)) < uint32(a5) {
		goto P
	}
	Fn10056(m, j)
	a = m.M
P:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
	goto g
aj:
	if f == 0 {
		goto A
	}
	in = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = io
	eD = Fn10003(m, b+432)
	a = m.M
	if eD == 0 {
		goto A
	}
	goto z
bc:
	Fn10017(m, 42, 96824)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	j = base.I32_trunc_sat_f64_u(jH)
	goto be
O:
	iw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = iz
	Fn9166(m, b+4448, b+400, 245536, b+384, 3219432, 1)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	goto P
f:
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = iG
	Fn10157(m, b+4448, b+304, 268392, 3219648)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ag
	iH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = iH
	if 1 < uint64(ag+-1) {
		goto bg
	}
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	c3 = float64(0)
	if base.F64_gt(c2, c3)|base.F64_lt(c2, c3) != 1 {
		goto j
	}
bh:
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = iX
	Fn10157(m, b+4448, b+272, 268376, 3219720)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cm
	Fn10015(m, b+256)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	if af == 0 {
		goto f
	}
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = iE
	eL = Fn10003(m, b+352)
	a = m.M
	if eL != 0 {
		goto am
	}
	goto f
j:
	iK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = iN
	Fn10155(m, b+4448, b+240, 245448, 3219792, 1)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = cf
	ch = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = ch
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = base.F64_convert_i32_u(a7)
	a8 = *(*int32)(unsafe.Add(a, uint32(c+a7)))
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = base.F64_convert_i32_u(a8)
	a9 = c + a8
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(a9)+944)))
	jK = *(*float64)(unsafe.Add(a, uint32(a9)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = jK
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ci
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = iO
	Fn10157(m, b+4448, b+224, 276176, 3219864)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = ck
	jL = *(*float64)(unsafe.Add(a, uint32(e)+40))
	cl = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = iQ
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = cl
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = jL
	iR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = iS
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cl
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = iT
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cj
	Fn9876(m, b+1968, b+208, b+192, b+176, b+160)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	iU = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iV
	Fn10015(m, b+144)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	if ag == 0 {
		goto j
	}
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = iJ
	eN = Fn10003(m, b+288)
	a = m.M
	if eN != 0 {
		goto bh
	}
	goto j
	goto j
}
func Fn2967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var bW, a, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca int32
	var cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, Q, p int32
	var cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, e, h, cA, R, cB int32
	var cC, cD, cE, cF, cG, cH, i, cI, S, cJ, cK, cL, cM, cN, cO, cP int32
	var j, cQ, T, cR, cS, cT, cU, f, cV, cW, cX, cY, cZ, c0, c1, c2 int32
	var U, V, q, k, c3, c4, c5, c6, g, W, c7, l, c8, c9, da, db int32
	var dc, dd, de, df, dg, d, dh, di, dj, dk, dl, dm, dn, do, dp, dq int32
	var dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG int32
	var dH, dI, dJ, dK, dL, dM, dN, dO, dP int32
	var c, X, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3 int64
	var d4, d5, d6, d7, d8, d9, Y, Z, ea, eb, aa, ec, ed, ee, ef, ab int64
	var ac, eg, eh, ei, ej, ad, ae, r, s, ek, el, af, em, en, eo, ep int64
	var ag, eq, er, es, et, eu, ev, ah, ai, ew, ex, ey, ez, eA, aj, ak int64
	var al, am, an, eB, eC, eD, eE, eF, eG, eH, eI, t, u, v, w, eJ int64
	var eK, eL, eM, ao, ap, x, y, eN, eO, eP, eQ, aq, ar, eR, eS, eT int64
	var eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, as, at, n, e5, e6 int64
	var e7, e8, e9, fa, fb, fc, au, av, fd, fe, ff, fg, fh, fi, fj, fk int64
	var fl, fm, z, A, aw, ax, fn, fo, ay, fp, az, fq, fr, fs, ft, fu int64
	var fv, fw, fx, fy, aA, fz, fA, fB, fC, aB, aC, fD, fE, fF, fG, fH int64
	var fI, fJ, aD, fK, fL, fM, fN, fO, fP, fQ, fR, fS, aE, fT, fU, fV int64
	var fW, B, C, aF, aG, fX, fY, aH, aI, fZ, f0, f1, aJ, f2, f3, f4 int64
	var f5, f6, f7, f8, f9, ga, aK, gb, gc, aL, gd, D, E, F, G, ge int64
	var gf, gg, gh, aM, gi, gj, gk, gl, gm, gn, gp, gq, aN, gr, aO, aP int64
	var gs, gt, aQ, gu, aR, aS, aT, aU, aV, aW, gv, gw, gx, gy, gz, gA int64
	var aX, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, aY, aZ int64
	var gO, gP, a0, gQ, gR, a1, gS, a2, a3, a4, a5, gT, gU, gV, gW, a6 int64
	var gX, gY, a7, gZ, g0, g1, g2, g3, g4, a8, a9, g5, g6, H, g7, g8 int64
	var g9, ba, ha, I, J, bb, bc, hb, hc, hd, he, bd, hf, hg, hh, hi int64
	var hj, hk, be, bf, hl, hm, hn, ho, hp, bg, bh, bi, bj, bk, hq, hr int64
	var hs, ht, hu, hv, hw, hx, hy, hz, bl, bm, bn, hA, K, L, bo, hB int64
	var bp, bq, hC, hD, hE, hF, hG, hH, hI, hJ, br, hK, hL, hM, hN, hO int64
	var hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4 int64
	var h5, h6, h7, h8, h9, ia, ib, ic, N, O, id, ie, ig, ih, bs, bt int64
	var o, ii, ij, ik, il, bu, bv, im, in, bw int64
	var io, bx, by, bz, bA, bB, bC, bD, bE, ip, iq, bF, bG, ir, is, bH float64
	var bI, it, iu, bJ, bK, bL, iv, bM, bN, iw, ix, bO, bP, P, iy, bQ float64
	var bR, iz, bS, bT, iA, bU, bV, iB, iC, iD float64
	bW = m.G0
	a = bW - 5536
	m.G0 = a
	if 33030144 <= uint32(a+3472) {
		goto m
	}
	bX = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(bX-(a+3472)) < 131073 {
		goto m
	}
	Fn8678(m, a+3472)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
m:
	c = 0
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
	X = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if X == c {
		goto n
	}
	if X != 7 {
		goto u
	}
	io = *(*float64)(unsafe.Add(b, uint32(l2)))
	if base.I32_trunc_sat_f64_u(io) == 0 {
		goto n
	}
u:
	dQ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = dR
	Fn10157(m, a+3440, a+2448, 457640, 4269840)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = dV
	Fn10157(m, a+3408, a+2432, 471880, 4269912)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = dZ
	Fn10157(m, a+3376, a+2416, 268120, 4269984)
	b = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+3376))
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = d3
	Fn10157(m, a+3360, a+2400, 136616, 4270056)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	d4 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = d5
	Fn10157(m, a+3328, a+2384, 471752, 4270128)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+3336))
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+3328))
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = d9
	Fn10157(m, a+5520, a+2368, 214592, 4270200)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = Z
	ea = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = eb
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = Y
	Fn9886(m, a+2816, a+2352, a+2336)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	if 1 < uint64(aa+-1) {
		goto v
	}
	bx = *(*float64)(unsafe.Add(b, uint32(a)+2816))
	by = float64(0)
	if base.F64_gt(bx, by)|base.F64_lt(bx, by) != 1 {
		goto g
	}
b:
	bw = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = bw
	*(*int64)(unsafe.Add(b, uint32(l0))) = bw
	m.G0 = a + 5536
	return
a:
	return
h:
	eH = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = eI
	Fn10157(m, a+5520, a+2048, 268120, 4271280)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = t
	Fn10157(m, a+5520, a+2032, 433120, 4271352)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = v
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = eM
	Fn9870(m, a+3280, a+2016, a+2000, a+1984)
	b = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(b, uint32(a)+3400))
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+3392))
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = ao
	Fn10157(m, a+5520, a+1968, 433120, 4271424)
	b = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = x
	eN = *(*int64)(unsafe.Add(b, uint32(a)+3392))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+3400))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = eQ
	Fn9870(m, a+3264, a+1952, a+1936, a+1920)
	b = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	bD = *(*float64)(unsafe.Add(b, uint32(a)+3264))
	aq = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	bE = *(*float64)(unsafe.Add(b, uint32(a)+3280))
	ar = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	if ar != 1 {
		goto w
	}
	if aq != 1 {
		goto b
	}
	if base.F64_ne(bD, bE) != 0 {
		goto b
	}
i:
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+3296))
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = e1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = e4
	Fn10157(m, a+5520, a+1840, 214592, 4271496)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	as = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = at
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = n
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+3296))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = e8
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = as
	Fn9876(m, a+3248, a+1824, a+1808, a+1792, a+1776)
	b = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = fb
	fc = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = fc
	Fn10157(m, a+5520, a+1760, 214592, 4271568)
	b = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = au
	Fn10157(m, a+5520, a+1744, 128032, 4271640)
	b = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	fd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = fe
	cv = *(*int32)(unsafe.Add(b, uint32(a)+3448))
	if cv == 0 {
		goto x
	}
	ff = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+3376))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = fh
	fi = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = fi
	Fn9166(m, a+5520, a+1728, 128032, a+1712, 4271712, 1)
	b = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	fj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = fm
	Fn10157(m, a+5520, a+1696, 428544, 4271784)
	b = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = z
	Fn10157(m, a+5520, a+1680, 98880, 4271856)
	b = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = aw
	fn = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = fn
	fo = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = fo
	Fn10157(m, a+5520, a+1664, 214592, 4271928)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = ay
	fp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = fp
	ip = *(*float64)(unsafe.Add(b, uint32(a)+3328))
	Fn9120(m, a+3232, 2)
	b = m.M
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	iq = *(*float64)(unsafe.Add(b, uint32(a)+3232))
	h = e + base.I32_trunc_sat_f64_u(iq)
	*(*uint8)(unsafe.Add(b, uint32(h)+16)) = uint8(ay)
	*(*float64)(unsafe.Add(b, uint32(h)+24)) = ip
	cA = 1
	*(*uint16)(unsafe.Add(b, uint32(h))) = uint16(cA)
	R = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[17])))
	if R != 0 {
		goto y
	}
	cB = Fn10115(m, 472400)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2720)) = base.F64_convert_i32_u(cB)
	az = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = az
	fq = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = fs
	Fn9394(m, a+5520, a+1648, 2289696, a+1632)
	b = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
z:
	ft = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(a)+3376))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = fw
	fx = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = fx
	fy = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = fy
	Fn9870(m, a+2704, a+1616, a+1600, a+1584)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	if 1 < uint64(aA+-1) {
		goto A
	}
	bF = *(*float64)(unsafe.Add(b, uint32(a)+2704))
	bG = float64(0)
	if base.F64_gt(bF, bG)|base.F64_lt(bF, bG) != 1 {
		goto j
	}
d:
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = 37
	bL = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+3216)) = bL
	f = e + l1
	aL = int64(*(*uint8)(unsafe.Add(b, uint32(f)+32)))
	iv = *(*float64)(unsafe.Add(b, uint32(f)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+3200)) = iv
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = aL
	gd = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = gd
	Fn10157(m, a+5520, a+1264, 128816, 4272432)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = D
	Fn10157(m, a+5520, a+1248, 105616, 4272504)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = F
	ge = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = gg
	gh = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = gh
	Fn9870(m, a+2624, a+1232, a+1216, a+1200)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	if 1 < uint64(aM+-1) {
		goto B
	}
	bM = *(*float64)(unsafe.Add(b, uint32(a)+2624))
	bN = float64(0)
	if base.F64_gt(bM, bN)|base.F64_lt(bM, bN) != 1 {
		goto c
	}
C:
	gk = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = gk
	gl = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = gm
	gn = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = gn
	Fn10157(m, a+3200, a+1168, 435256, 4272576)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+3168)) = bL
	gp = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = gq
	aN = int64(*(*uint8)(unsafe.Add(b, uint32(f)+32)))
	iw = *(*float64)(unsafe.Add(b, uint32(f)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+3152)) = iw
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = aN
	gr = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = gr
	Fn10157(m, a+3136, a+1152, 128816, 4272648)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = aO
	Fn10157(m, a+3104, a+1136, 188448, 4272720)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	gs = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = gs
	gt = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = gt
	c2 = 2
	U = int32(*(*uint8)(unsafe.Add(b, _consts[18])))
	V = int32(*(*uint16)(unsafe.Add(b, uint32(U<<1)+uint32(_consts[19]))))
	q = U * 12
	k = *(*int32)(unsafe.Add(b, uint32(q)+uint32(_consts[20])))
	c3 = *(*int32)(unsafe.Add(b, uint32(q)+uint32(_consts[21])))
	if uint32(c3) <= uint32(k) {
		goto D
	}
	*(*int32)(unsafe.Add(b, uint32(q)+uint32(_consts[20]))) = k + V
	c4 = *(*int32)(unsafe.Add(b, _consts[22]))
	c5 = 72
	*(*uint8)(unsafe.Add(b, uint32(c4+int32(uint32(k)>>4)))) = uint8(c5)
	g = k
E:
	W = 0
	c7 = *(*int32)(unsafe.Add(b, _consts[0]))
	l = c7 + g
	*(*int32)(unsafe.Add(b, uint32(l)+12)) = W
	*(*int32)(unsafe.Add(b, uint32(l)+8)) = c2
	*(*int32)(unsafe.Add(b, uint32(l)+4)) = g + 16
	*(*int32)(unsafe.Add(b, uint32(l))) = W
	ix = *(*float64)(unsafe.Add(b, uint32(f)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+3072)) = ix
	aQ = int64(*(*uint8)(unsafe.Add(b, uint32(f)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = aQ
	gu = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = gu
	Fn10157(m, a+3056, a+1120, 128816, 4272792)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = aR
	Fn10157(m, a+3024, a+1104, 186552, 4272864)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	aT = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = aT
	aU = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = aU
	aV = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = aV
	gv = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = gv
	gw = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = gw
	Fn9870(m, a+2608, a+1088, a+1072, a+1056)
	b = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	gx = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = gx
	gy = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = gy
	Fn10112(m, g, 0, a+1040)
	b = m.M
	gz = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = gz
	gA = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = gA
	Fn10112(m, g, 1, a+1024)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2992)) = base.F64_convert_i32_u(g)
	aX = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = aX
	gB = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = gB
	gC = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = gC
	gD = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = gD
	gE = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = gE
	gF = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = gF
	Fn9870(m, a+2976, a+1008, a+992, a+976)
	b = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	gG = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = gG
	gH = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = gH
	gI = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	gJ = *(*int64)(unsafe.Add(b, uint32(l3)))
	gK = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = gK
	gL = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = gL
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = gJ
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = gI
	Fn9870(m, a+5520, a+960, a+944, a+928)
	b = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
o:
	bs = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = bt
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = o
	ii = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ii
	ij = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ij
	Fn9870(m, a+5520, a+80, a+64, a+48)
	b = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	ik = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ik
	il = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = il
	Fn10157(m, a+5520, a+32, 211104, 4274304)
	b = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = bu
	im = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = im
	in = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = in
	Fn9881(m, a+5520, a+16, a)
	b = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto b
n:
	Fn10017(m, 42, 96968)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ee = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = ef
	Fn10157(m, a+5520, a+2304, 214592, 4270272)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = ac
	eg = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = eh
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = ab
	Fn9887(m, a+5520, a+2288, a+2272)
	b = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = ej
	Fn10157(m, a+5520, a+2256, 214592, 4270344)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = ad
	Fn10157(m, a+5520, a+2240, 368, 4270416)
	b = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = r
	ek = *(*int64)(unsafe.Add(b, uint32(a)+3360))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+3368))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = el
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = r
	Fn9900(m, a+3296, a+2224, a+2208)
	b = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	if 1 < uint64(af+-1) {
		goto F
	}
	bz = *(*float64)(unsafe.Add(b, uint32(a)+3296))
	bA = float64(0)
	if base.F64_gt(bz, bA)|base.F64_lt(bz, bA) != 1 {
		goto b
	}
G:
	eo = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = ep
	Fn2966(m, a+5520, a+2176)
	b = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	if 1 < uint64(ag+-1) {
		goto H
	}
	bB = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	bC = float64(0)
	if base.F64_gt(bB, bC)|base.F64_lt(bB, bC) == 1 {
		goto p
	}
	goto h
v:
	if aa == 0 {
		goto g
	}
	ec = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = ed
	b6 = Fn10003(m, a+2320)
	b = m.M
	if b6 != 0 {
		goto b
	}
	goto g
F:
	if af == 0 {
		goto b
	}
	em = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+3296))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = en
	cc = Fn10003(m, a+2192)
	b = m.M
	if cc == 0 {
		goto b
	}
	goto G
p:
	es = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = es
	et = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = ev
	Fn10157(m, a+5520, a+2144, 454800, 4271208)
	b = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = ah
	ew = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	if ew&4294967167 != 67 {
		goto I
	}
	ex = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = ey
J:
	aj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = ak
	al = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = 4691856221571907584
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = 4691857046205628416
	Fn10143(m, a+5520, 3, a+2768)
	b = m.M
	am = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = an
	eB = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	eE = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = eE
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = eD
	Fn9870(m, a+2752, a+2112, a+2096, a+2080)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = eG
	Fn10015(m, a+2064)
	b = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	if ag == 0 {
		goto h
	}
	eq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = er
	ce = Fn10003(m, a+2160)
	b = m.M
	if ce == 0 {
		goto h
	}
	goto p
I:
	ez = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = eA
	Fn9072(m, a+5520, a+2128)
	b = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	goto J
w:
	Q = base.I32_wrap_i64(aq)
	p = base.I32_wrap_i64(ar)
	if p&-129 != 67 {
		goto K
	}
	if Q&-129 == 67 {
		goto L
	}
K:
	if p != Q {
		goto b
	}
	if p != 4 {
		goto M
	}
	eR = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = eU
	cp = Fn10146(m, a+1904, a+1888)
	b = m.M
	if cp != 0 {
		goto b
	}
	goto i
L:
	eV = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = eY
	cq = Fn10130(m, a+1872, a+1856)
	b = m.M
	if cq == 0 {
		goto b
	}
	goto i
M:
	if base.I32_trunc_sat_f64_u(bD) != base.I32_trunc_sat_f64_u(bE) {
		goto b
	}
	goto i
c:
	gM = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = gM
	gN = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = gN
	Fn10157(m, a+5520, a+912, 105264, 4272936)
	b = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = aY
	gO = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = gO
	gP = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = gP
	Fn9881(m, a+2576, a+896, a+880)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	if 1 < uint64(a0+-1) {
		goto N
	}
	bO = *(*float64)(unsafe.Add(b, uint32(a)+2576))
	bP = float64(0)
	if base.F64_gt(bO, bP)|base.F64_lt(bO, bP) == 1 {
		goto q
	}
e:
	h9 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = h9
	ia = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = ia
	ib = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ib
	ic = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ic
	Fn10157(m, a+5520, a+144, 435256, 4274232)
	b = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = N
	id = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = id
	ie = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ie
	ig = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ig
	ih = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ih
	Fn9870(m, a+5520, a+128, a+112, a+96)
	b = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto o
x:
	Fn10017(m, 42, 96824)
	b = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*uint16)(unsafe.Add(b, uint32(h)+6)) = uint16(R)
	goto z
j:
	fB = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = fB
	fC = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = fC
	Fn10157(m, a+3216, a+1552, 428544, 4272000)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = aB
	Fn10157(m, a+3184, a+1536, 106456, 4272072)
	b = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	fD = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = fF
	fG = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = fG
	Fn10157(m, a+3152, a+1520, 214592, 4272144)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	fH = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = fH
	fI = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = fI
	Fn9120(m, a+3120, 2)
	b = m.M
	ir = *(*float64)(unsafe.Add(b, uint32(a)+3120))
	i = e + base.I32_trunc_sat_f64_u(ir)
	is = *(*float64)(unsafe.Add(b, uint32(a)+3136))
	*(*float64)(unsafe.Add(b, uint32(i)+24)) = is
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*uint8)(unsafe.Add(b, uint32(i)+16)) = uint8(fJ)
	cI = 1
	*(*uint16)(unsafe.Add(b, uint32(i))) = uint16(cI)
	S = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[23])))
	if S != 0 {
		goto O
	}
	cJ = Fn10115(m, 472424)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2688)) = base.F64_convert_i32_u(cJ)
	aD = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = aD
	fK = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = fM
	Fn9394(m, a+5520, a+1504, 2289768, a+1488)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
P:
	fN = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = fP
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = fR
	fS = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = fS
	Fn9870(m, a+2672, a+1472, a+1456, a+1440)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	if 1 < uint64(aE+-1) {
		goto Q
	}
	bH = *(*float64)(unsafe.Add(b, uint32(a)+2672))
	bI = float64(0)
	if base.F64_gt(bH, bI)|base.F64_lt(bH, bI) != 1 {
		goto k
	}
	goto d
A:
	if aA == 0 {
		goto j
	}
	fz = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = fA
	cE = Fn10003(m, a+1568)
	b = m.M
	if cE != 0 {
		goto d
	}
	goto j
O:
	*(*uint16)(unsafe.Add(b, uint32(i)+6)) = uint16(S)
	goto P
k:
	fV = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = fV
	fW = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = fW
	Fn10157(m, a+5520, a+1408, 428544, 4272216)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = B
	Fn10157(m, a+5520, a+1392, 110696, 4272288)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = aF
	aG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = aF
	fX = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = fX
	fY = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = fY
	Fn10157(m, a+5520, a+1376, 214592, 4272360)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = aH
	aI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = aH
	Fn9120(m, a+5520, 2)
	b = m.M
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = fZ
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = f0
	it = *(*float64)(unsafe.Add(b, uint32(a)+3120))
	j = e + base.I32_trunc_sat_f64_u(it)
	iu = *(*float64)(unsafe.Add(b, uint32(a)+3136))
	*(*float64)(unsafe.Add(b, uint32(j)+24)) = iu
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*uint8)(unsafe.Add(b, uint32(j)+16)) = uint8(f1)
	cQ = 1
	*(*uint16)(unsafe.Add(b, uint32(j))) = uint16(cQ)
	T = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[24])))
	if T != 0 {
		goto R
	}
	cR = Fn10115(m, 472448)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2656)) = base.F64_convert_i32_u(cR)
	aJ = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = aJ
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = f3
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = f4
	Fn9394(m, a+5520, a+1360, 2289840, a+1344)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
S:
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = f5
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = f7
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = f8
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = f9
	ga = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = ga
	Fn9870(m, a+2640, a+1328, a+1312, a+1296)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	if 1 < uint64(aK+-1) {
		goto T
	}
	bJ = *(*float64)(unsafe.Add(b, uint32(a)+2640))
	bK = float64(0)
	if base.F64_gt(bJ, bK)|base.F64_lt(bJ, bK) == 1 {
		goto d
	}
	goto c
Q:
	if aE == 0 {
		goto k
	}
	fT = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = fU
	cM = Fn10003(m, a+1424)
	b = m.M
	if cM != 0 {
		goto d
	}
	goto k
R:
	*(*uint16)(unsafe.Add(b, uint32(j)+6)) = uint16(T)
	goto S
T:
	if aK == 0 {
		goto c
	}
	gb = *(*int64)(unsafe.Add(b, uint32(a)+2648))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = gb
	gc = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = gc
	cU = Fn10003(m, a+1280)
	b = m.M
	if cU == 0 {
		goto c
	}
	goto d
B:
	if aM == 0 {
		goto c
	}
	gi = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = gj
	cY = Fn10003(m, a+1184)
	b = m.M
	if cY == 0 {
		goto c
	}
	goto C
D:
	c6 = Fn10019(m, V, 72)
	b = m.M
	g = c6
	goto E
q:
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = 37
	P = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+3200)) = P
	d = e + l1
	a1 = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	iy = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+3184)) = iy
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = a1
	gS = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = gS
	Fn10157(m, a+3168, a+848, 128816, 4273008)
	b = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = a2
	Fn10157(m, a+3136, a+832, 105616, 4273080)
	b = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = a4
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = a4
	gT = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = gT
	gU = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = gU
	gV = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = gV
	gW = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = gW
	Fn9870(m, a+2560, a+816, a+800, a+784)
	b = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	if 1 < uint64(a6+-1) {
		goto U
	}
	bQ = *(*float64)(unsafe.Add(b, uint32(a)+2560))
	bR = float64(0)
	if base.F64_gt(bQ, bR)|base.F64_lt(bQ, bR) != 1 {
		goto e
	}
V:
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	if a7 == 0 {
		goto r
	}
	if a7 != 7 {
		goto W
	}
	iz = *(*float64)(unsafe.Add(b, uint32(a)+3248))
	if base.I32_trunc_sat_f64_u(iz) == 0 {
		goto r
	}
W:
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = gZ
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = g0
	Fn10157(m, a+3200, a+752, 111656, 4273152)
	b = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = g1
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = g2
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = g3
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = g4
	Fn10157(m, a+5520, a+736, 111688, 4273224)
	b = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = a8
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = g5
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = g6
	Fn10157(m, a+5520, a+720, 130528, 4273296)
	b = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = H
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = g7
	if 1 < uint64(H+-1) {
		goto X
	}
	bS = *(*float64)(unsafe.Add(b, uint32(a)+3200))
	bT = float64(0)
	if base.F64_gt(bS, bT)|base.F64_lt(bS, bT) != 1 {
		goto l
	}
f:
	hh = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = hh
	hi = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = hi
	hj = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = hj
	hk = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = hk
	Fn10157(m, a+5520, a+240, 454800, 4273512)
	b = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = be
	hl = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	if hl&4294967167 != 67 {
		goto Y
	}
	hm = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = hm
	hn = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = hn
s:
	bg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = bg
	bh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = bh
	bi = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = 4691856221571907584
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = 4691860619618418688
	Fn10143(m, a+5520, 3, a+2496)
	b = m.M
	bj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = bk
	hq = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = hq
	hr = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = hr
	hs = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	ht = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ht
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = hs
	Fn9870(m, a+2480, a+208, a+192, a+176)
	b = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	hu = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = hu
	hv = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = hv
	Fn10015(m, a+160)
	b = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	if a0 == 0 {
		goto e
	}
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = gQ
	gR = *(*int64)(unsafe.Add(b, uint32(a)+2576))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = gR
	dg = Fn10003(m, a+864)
	b = m.M
	if dg == 0 {
		goto e
	}
	goto q
U:
	if a6 == 0 {
		goto e
	}
	gX = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = gX
	gY = *(*int64)(unsafe.Add(b, uint32(a)+2560))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = gY
	dk = Fn10003(m, a+768)
	b = m.M
	if dk == 0 {
		goto e
	}
	goto V
t:
	hw = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = hw
	hx = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = hx
	hy = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = hy
	hz = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = hz
	Fn10157(m, a+5520, a+592, 435256, 4273584)
	b = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+3152)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = bm
	bn = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	iB = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+3136)) = iB
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bn
	hA = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = hA
	Fn10157(m, a+5520, a+576, 128816, 4273656)
	b = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = K
	Fn10157(m, a+3088, a+560, 185176, 4273728)
	b = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	bo = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	iC = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+3056)) = iC
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bo
	hB = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = hB
	Fn10157(m, a+3040, a+544, 128816, 4273800)
	b = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = bp
	bq = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bp
	Fn10157(m, a+3008, a+528, 185096, 4273872)
	b = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	hC = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = hC
	hD = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = hD
	Fn10157(m, a+2976, a+512, 368, 4273944)
	b = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	hE = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = hE
	hF = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = hF
	hG = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = hG
	hH = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = hH
	hI = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = hI
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = hJ
	Fn9870(m, a+2928, a+496, a+480, a+464)
	b = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	iD = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+2912)) = iD
	br = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = br
	hK = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = hK
	Fn10157(m, a+2896, a+448, 128816, 4274016)
	b = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	hL = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = hL
	hM = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = hM
	Fn10157(m, a+2880, a+432, 185096, 4274088)
	b = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	hN = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = hN
	hO = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = hO
	Fn10157(m, a+2864, a+416, 368, 4274160)
	b = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	hP = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = hP
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = hQ
	hR = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = hR
	hS = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = hS
	hT = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = hT
	hU = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = hU
	Fn9870(m, a+2848, a+400, a+384, a+368)
	b = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	hV = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = hV
	hW = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = hW
	hX = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = hX
	hY = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = hY
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = hZ
	h0 = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = h0
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = h1
	h2 = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = h2
	Fn9876(m, a+2832, a+352, a+336, a+320, a+304)
	b = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	h3 = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = h3
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = h4
	h5 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	h6 = *(*int64)(unsafe.Add(b, uint32(l3)))
	h7 = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = h7
	h8 = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = h8
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = h6
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = h5
	Fn9870(m, a+5520, a+288, a+272, a+256)
	b = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto o
r:
	Fn10017(m, 42, 96968)
	b = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+3184)) = P
	ba = int64(*(*uint8)(unsafe.Add(b, uint32(d)+32)))
	iA = *(*float64)(unsafe.Add(b, uint32(d)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+3168)) = iA
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = ba
	ha = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = ha
	Fn10157(m, a+5520, a+688, 128816, 4273368)
	b = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = I
	Fn10157(m, a+5520, a+672, 104176, 4273440)
	b = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bb
	hb = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = hb
	hc = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = hc
	hd = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = hd
	he = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = he
	Fn9870(m, a+2544, a+656, a+640, a+624)
	b = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	if 1 < uint64(bd+-1) {
		goto Z
	}
	bU = *(*float64)(unsafe.Add(b, uint32(a)+2544))
	bV = float64(0)
	if base.F64_gt(bU, bV)|base.F64_lt(bU, bV) != 1 {
		goto f
	}
	goto t
X:
	if H == 0 {
		goto l
	}
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = g8
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = g9
	do = Fn10003(m, a+704)
	b = m.M
	if do != 0 {
		goto f
	}
	goto l
Z:
	if bd == 0 {
		goto f
	}
	hf = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = hf
	hg = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = hg
	ds = Fn10003(m, a+608)
	b = m.M
	if ds != 0 {
		goto t
	}
	goto f
Y:
	ho = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ho
	hp = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = hp
	Fn9072(m, a+5520, a+224)
	b = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto s
	goto s
}
func Fn4692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var cK, b, cL, cM, cN, h, d, cO, cP, cQ, j, X, cR, cS, cT, Y int32
	var cU, cV, cW, cX, cY, cZ, c0, Z, c1, c2, c3, B, aa, ab, c4, C int32
	var c5, c6, D, c7, c8, ac, k, c9, da, ad, l, db, dc, dd, de, E int32
	var F, ae, n, df, af, dg, dh, di, dj, dk, ag, dl, dm, ah, ai, G int32
	var H, dn, aj, ak, o, do, dp, dq, dr, ds, dt, du, dv, dw, dx, al int32
	var dy, dz, am, dA, an, p, ao, dB, dC, ap, dD, dE, I, dF, dG, f int32
	var e, aq, ar, dH, dI, dJ, dK, dL, dM, dN, as, at, dO, dP, dQ, au int32
	var av, dR, dS, dT, dU, dV, dW, dX, aw, ax, dY, ay, dZ, d0, d1, d2 int32
	var J, d3, q, d4, d5, d6, d7, az, aA, d8, d9, ea, eb, K, ec, ed int32
	var c, aB, ee, ef, aC, eg, aD, eh, ei, ej, ek, aE, el, em, en, eo int64
	var ep, aF, aG, eq, er, es, et, aH, aI, eu, ev, ew, ex, aJ, ey, ez int64
	var eA, L, eB, eC, eD, aK, aL, eE, eF, aM, eG, eH, aN, eI, eJ, eK int64
	var eL, eM, aO, aP, eN, eO, aQ, eP, eQ, N, aR, aS, aT, eR, r, eS int64
	var eT, aU, aV, eU, eV, eW, eX, eY, eZ, aW, aX, e0, e1, aY, aZ, e2 int64
	var e3, e4, e5, e6, e7, a0, e8, e9, a1, s, fa, a2, a3, fb, t, fc int64
	var fd, fe, u, ff, fg, fh, fi, a4, v, fj, a5, a6, fk, fl, fm, fn int64
	var w, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, a7, fy, fz, O, fA int64
	var fB, fC, fD, fE, fF, a8, x, fG, fH, fI, fJ, fK, y, fL, fM, fN int64
	var fO, a9, ba, fP, fQ, bb, bc, fR, fS, fT, fU, bd, fV, be, bf, fW int64
	var fX, fY, fZ, f0, f1, f2, f3, bg, f4, f5, bh, bi, bj, bk, f6, f7 int64
	var f8, f9, bl, bm, bn, bo, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj int64
	var gk, gl, bp, gm, gn, bq, gp, gq, br, gr, gs, gt, gu, gv, gw, gx int64
	var bs, gy, P, gz, gA, gB, bt, bu, gC, gD, gE, gF, gG, gH, bv, bw int64
	var gI, gJ, gK, gL, bx, by, gM, gN, bz, gO, gP, bA, bB, Q, R, gQ int64
	var gR, gS, gT, gU, gV, bC, bD, S, T, gW, gX, gY, gZ, g0, g1, g2 int64
	var g3, g4, g5, g6, g7, g8, g9, bE, ha, hb, bF, bG, hc, hd, he, bH int64
	var hf, U, hg, hh, hi, bI, bJ, hj, hk, bK, hl, hm, bL, bM, bN, bO int64
	var hn, ho, hp, hq, bP, bQ, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA int64
	var hB, hC, hD, hE, hF, hG, bR, hH, hI, hJ, hK, hL, hM, hN, hO, hP int64
	var hQ, hR, bS, z, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, bT int64
	var h3, h4, h5, h6, h7, bU, bV, A, h8, h9, ia, bW, ib, ic, bX, id int64
	var ie, bY, bZ, ig, ih, b0, b1, b2, b3, b4, ii, b5, b6, ij, ik, il int64
	var im, in, io, b7, b8, ip, iq int64
	var b9, ca, ir, cb, cc, is, i, it, cd, ce, iu, iv, cf, cg, ch, iw float64
	var ix, iy, ci, cj, iz, iA, iB, iC, ck, iD, iE, iF, iG, iH, iI, iJ float64
	var iK, cl, cm, cn, iL, co, iM, iN, iO, V, cp, cq, iP, cr, cs, ct float64
	var cu, cv, cw, iQ, iR, cx, cy, iS, g, iT, cz, cA, cB, cC, iU, iV float64
	var cD, cE, iW, cF, cG, cH, cI, iX, iY, iZ, W, cJ, i0, i1, i2, i3 float64
	var i4 float64
	cK = m.G0
	b = cK - 5136
	m.G0 = b
	if 33030144 <= uint32(b+3072) {
		goto o
	}
	cL = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(cL-(b+3072)) < 131073 {
		goto o
	}
	Fn8678(m, b+3072)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
o:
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
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = c
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(aB+-1) {
		goto Q
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(l3)))
	ca = float64(0)
	if base.F64_gt(b9, ca)|base.F64_lt(b9, ca) == 1 {
		goto p
	}
q:
	a7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(a7+-1) {
		goto R
	}
	cl = *(*float64)(unsafe.Add(a, uint32(l4)))
	cm = float64(0)
	if base.F64_gt(cl, cm)|base.F64_lt(cl, cm) == 1 {
		goto r
	}
s:
	a9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = a9
	ba = 4691424800696958976
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = ba
	fP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fQ
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = a9
	ag = Fn10151(m, b+1360, b+1344)
	a = m.M
	if ag != 2 {
		ah = ag
		goto S
	}
	bb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bb
	bc = 4691424800696958976
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = bc
	fR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bb
	dl = Fn9093(m, b+1328, b+1312)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	ah = dl
S:
	if ah == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	G = ai + l1
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+144)))
	V = *(*float64)(unsafe.Add(a, uint32(G)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = base.I64_extend_i32_u(H) & 255
	if 1 < uint32((H+-1)&255) {
		goto T
	}
	cp = float64(0)
	if base.F64_gt(V, cp)|base.F64_lt(V, cp) != 1 {
		goto e
	}
c:
	bq = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(bq+-1) {
		goto U
	}
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	cv = *(*float64)(unsafe.Add(a, uint32(l5)))
	cw = float64(0)
	if base.F64_gt(cv, cw)|base.F64_lt(cv, cw) != 1 {
		f = al
		goto f
	}
	an = al
V:
	p = an + l1
	br = int64(*(*uint8)(unsafe.Add(a, uint32(p)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = br
	iQ = *(*float64)(unsafe.Add(a, uint32(p)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = iQ
	gr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gt
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = br
	ao = Fn10151(m, b+992, b+976)
	a = m.M
	if ao != 2 {
		ap = ao
		goto W
	}
	gu = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gx
	dB = Fn9093(m, b+960, b+944)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	ap = dB
W:
	if ap != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = base.F64_convert_i32_u(l1)
	bs = int64(*(*uint8)(unsafe.Add(a, uint32(p)+48)))
	iR = *(*float64)(unsafe.Add(a, uint32(p)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = iR
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bs
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gy
	Fn10157(m, b+5120, b+928, 446584, 3905088)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = P
	gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = gz
	if 1 < uint64(P+-1) {
		goto X
	}
	cx = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	cy = float64(0)
	if base.F64_gt(cx, cy)|base.F64_lt(cx, cy) == 1 {
		goto g
	}
t:
	gK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gL
b:
	m.G0 = b + 5136
	return
a:
	return
p:
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	d = h + l1
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	ir = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = ir
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aC
	eg = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = eg
	Fn10157(m, b+3024, b+2256, 290232, 3904872)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	if 1 < uint64(aD+-1) {
		goto Y
	}
	cb = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	cc = float64(0)
	if base.F64_gt(cb, cc)|base.F64_lt(cb, cc) == 1 {
		goto u
	}
v:
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = 0
	cQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cQ != 195 {
		goto Z
	}
	is = *(*float64)(unsafe.Add(a, uint32(l3)))
	j = h + base.I32_trunc_sat_f64_u(is)
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if X < 1 {
		goto aa
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = base.F64_convert_i32_u(cR)
	aE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = aE
	el = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = el
	Y = X
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = 4607182418800017408
	if Y < 2 {
		goto w
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(j)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = base.F64_convert_i32_u(cU)
ac:
	i = base.F64_convert_i32_u(l1)
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	ey = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	it = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = it
	ez = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aJ
	eA = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = eA
	Fn10157(m, b+5120, b+2128, 446656, 3904944)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = L
	eB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = eB
	if 1 < uint64(L+-1) {
		goto ad
	}
	cd = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	ce = float64(0)
	if base.F64_gt(cd, ce)|base.F64_lt(cd, ce) == 1 {
		goto x
	}
y:
	s = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = s
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	ck = base.F64_convert_i32_u(ac)
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = ck
	k = h + ac
	fa = int64(*(*uint8)(unsafe.Add(a, uint32(k)+304)))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = fa
	iD = *(*float64)(unsafe.Add(a, uint32(k)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = iD
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = ck
	a2 = int64(*(*uint8)(unsafe.Add(a, uint32(k)+288)))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = s
	iE = *(*float64)(unsafe.Add(a, uint32(k)+280))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = iE
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = i
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+128)))
	iF = *(*float64)(unsafe.Add(a, uint32(d)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = iF
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = a3
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = a2
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = t
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = a3
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = fe
	Fn9876(m, b+2880, b+1776, b+1760, b+1744, b+1728)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = u
	ff = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = fi
	Fn9870(m, b+2864, b+1712, b+1696, b+1680)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = i
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = base.F64_convert_i32_u(ad)
	a4 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = a4
	l = h + ad
	iG = *(*float64)(unsafe.Add(a, uint32(l)+280))
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = iG
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = v
	fj = int64(*(*uint8)(unsafe.Add(a, uint32(l)+304)))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = fj
	iH = *(*float64)(unsafe.Add(a, uint32(l)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = iH
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+128)))
	iI = *(*float64)(unsafe.Add(a, uint32(d)+120))
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(l)+288)))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = a6
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = iI
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = a5
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = v
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = a5
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fn
	Fn9876(m, b+2768, b+1664, b+1648, b+1632, b+1616)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = w
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fr
	Fn9870(m, b+2752, b+1600, b+1584, b+1568)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	if fs != 1 {
		goto z
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	if ft != 1 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	iJ = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	iK = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(iJ, iK)
	goto b
Q:
	if aB == 0 {
		goto q
	}
	ee = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = ef
	cN = Fn10003(m, b+2272)
	a = m.M
	if cN == 0 {
		goto q
	}
	goto p
u:
	ej = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ek
	goto b
Y:
	if aD == 0 {
		goto v
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = ei
	cP = Fn10003(m, b+2240)
	a = m.M
	if cP == 0 {
		goto v
	}
	goto u
w:
	eu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ex
	Fn9869(m, b+3040, b+2160, b+2144)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto ac
Z:
	eq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = et
	Fn9869(m, b+5120, b+2224, b+2208)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = aH
	goto w
aa:
	em = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ep
	Fn9869(m, b+5120, b+2192, b+2176)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = aF
	cT = *(*int32)(unsafe.Add(a, uint32(j)))
	Y = cT
	goto ab
x:
	aK = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	if base.I32_wrap_i64(aK) != 4 {
		goto ae
	}
	aL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = aL
	eE = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = eF
	aM = 4677832637954392064
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = aL
	Fn9070(m, b+2976, 1, b+2080, b+2064)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	iu = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	cg = iu
af:
	ch = base.F64_mul(cg, float64(1024))
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = ch
	aN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = aN
	eI = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	if eI != aN {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = 1
	iw = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = base.F64_add(ch, iw)
	B = b + 2944
A:
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 1
	iy = *(*float64)(unsafe.Add(a, uint32(B)))
	ci = base.F64_add(iy, float64(-56320))
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = ci
	cj = ci
ah:
	N = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = N
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = base.F64_convert_i32_u(aa)
	ab = h + aa
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(ab)+288)))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = aR
	aS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = N
	iz = *(*float64)(unsafe.Add(a, uint32(ab)+280))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = iz
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = base.F64_add(cj, float64(65536))
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = i
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(d)+128)))
	iA = *(*float64)(unsafe.Add(a, uint32(d)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = iA
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = aT
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aR
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = r
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aT
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = eT
	Fn9876(m, b+2912, b+1968, b+1952, b+1936, b+1920)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+2920))
	if C < 6 {
		goto h
	}
	iB = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	if base.B2i32(C == 7)&base.B2i32(base.I32_trunc_sat_f64_u(iB) == 0) != 0 {
		goto h
	}
	if C|128 == 195 {
		goto h
	}
	aU = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = aU
	aV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = aV
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = eV
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aV
	Fn9293(m, b+5120, b+1904, b+1888)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = eX
ai:
	aW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = aW
	aX = 4691424663258005504
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = aW
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = e1
	Fn9233(m, b+2960, b+1872, b+1856)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+2968))
	if D < 6 {
		goto i
	}
	iC = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	if base.B2i32(D == 7)&base.B2i32(base.I32_trunc_sat_f64_u(iC) == 0) != 0 {
		goto i
	}
	if D|128 == 195 {
		goto i
	}
	aY = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = aY
	aZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = aZ
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = aZ
	Fn9293(m, b+5120, b+1840, b+1824)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = e5
aj:
	a0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = a0
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = e9
	a1 = 4683344489744433152
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = a0
	Fn9233(m, l0, b+1808, b+1792)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto b
ad:
	if L == 0 {
		goto y
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = eD
	cY = Fn10003(m, b+2112)
	a = m.M
	if cY == 0 {
		goto y
	}
	goto x
ae:
	if aK == 1 {
		Z = b + 3008
		goto ak
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = eH
	Fn9067(m, b+5120, b+2096)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	Z = b + 5120
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = 1
	iv = *(*float64)(unsafe.Add(a, uint32(Z)))
	cf = base.F64_add(iv, float64(-55296))
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = cf
	cg = cf
	goto af
ag:
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = eM
	Fn9558(m, b+2944, b+2048, b+2032)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	if base.I32_wrap_i64(aO) != 4 {
		goto al
	}
	aP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = aP
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = eO
	aQ = 4677973375442747392
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aP
	Fn9070(m, b+2928, 1, b+2000, b+1984)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	ix = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	cj = ix
	goto ah
al:
	if aO == 1 {
		B = b + 2944
		goto A
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = eQ
	Fn9067(m, b+5120, b+2016)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	B = b + 5120
	goto A
h:
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = eZ
	goto ai
i:
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = e7
	goto aj
z:
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fx
	Fn9558(m, l0, b+1552, b+1536)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto b
r:
	O = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = O
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	F = E + l1
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	cn = base.F64_convert_i32_u(ae)
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = cn
	n = E + ae
	fA = int64(*(*uint8)(unsafe.Add(a, uint32(n)+304)))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = fA
	iL = *(*float64)(unsafe.Add(a, uint32(n)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = iL
	co = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = co
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = cn
	fB = int64(*(*uint8)(unsafe.Add(a, uint32(n)+288)))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = fB
	iM = *(*float64)(unsafe.Add(a, uint32(n)+280))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = iM
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 1
	df = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if df != 195 {
		goto B
	}
	iN = *(*float64)(unsafe.Add(a, uint32(l4)))
	af = E + base.I32_trunc_sat_f64_u(iN)
	dg = *(*int32)(unsafe.Add(a, uint32(af)))
	if dg < 1 {
		goto B
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(af)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = base.F64_convert_i32_u(dh)
am:
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = co
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(F)+128)))
	iO = *(*float64)(unsafe.Add(a, uint32(F)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = iO
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = a8
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fH
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = x
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = a8
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fK
	Fn9876(m, b+2848, b+1472, b+1456, b+1440, b+1424)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = y
	fL = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fO
	Fn9870(m, l0, b+1408, b+1392, b+1376)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto b
R:
	if a7 == 0 {
		goto s
	}
	fy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = fz
	de = Fn10003(m, b+1520)
	a = m.M
	if de == 0 {
		goto s
	}
	goto r
B:
	fC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fF
	Fn9869(m, b+2896, b+1504, b+1488)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	goto am
e:
	bd = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bd
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = bd
	aj = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = base.F64_convert_i32_u(aj)
	ak = ai + aj
	o = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+320)))
	cq = *(*float64)(unsafe.Add(a, uint32(ak)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = base.I64_extend_i32_u(o)
	if o == 0 {
		goto C
	}
	if o != 7 {
		goto an
	}
	if base.I32_trunc_sat_f64_u(cq) == 0 {
		goto C
	}
an:
	fV = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if fV != 1 {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = 1
	iP = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = base.F64_add(iP, float64(1))
ap:
	fY = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = f1
	Fn9916(m, b+2960, b+1248, b+1232)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	if o != 9 {
		goto aq
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = f3
	Fn8778(m, b+2464, b+1152)
	a = m.M
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	if 1 < uint64(bg+-1) {
		goto ar
	}
	cr = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	cs = float64(0)
	if base.F64_gt(cr, cs)|base.F64_lt(cr, cs) == 1 {
		goto D
	}
E:
	ge = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gh
	Fn8800(m, b+5120, b+1056, b+1040)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	gi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = gj
as:
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = gl
at:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	if 1 < uint64(bp+-1) {
		goto au
	}
	ct = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	cu = float64(0)
	if base.F64_gt(ct, cu)|base.F64_lt(ct, cu) == 1 {
		goto c
	}
F:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4691424938135912448
	goto b
T:
	if H&255 == 0 {
		goto e
	}
	fT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fU
	dn = Fn10003(m, b+1296)
	a = m.M
	if dn != 0 {
		goto c
	}
	goto e
C:
	Fn10017(m, 42, 97192)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	be = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = be
	bf = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bf
	fW = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = be
	Fn9558(m, b+2976, b+1280, b+1264)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	goto ap
aq:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bl
	Fn10157(m, b+2848, b+1216, 97168, 6223272)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bn
	ga = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = gd
	Fn9870(m, b+2944, b+1200, b+1184, b+1168)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto at
D:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bh
	Fn10157(m, b+2880, b+1120, 97168, 3905016)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bj
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = f9
	Fn9870(m, b+2928, b+1104, b+1088, b+1072)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	goto as
ar:
	if bg == 0 {
		goto E
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = f5
	dq = Fn10003(m, b+1136)
	a = m.M
	if dq == 0 {
		goto E
	}
	goto D
au:
	if bp == 0 {
		goto F
	}
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = gn
	dx = Fn10003(m, b+1024)
	a = m.M
	if dx != 0 {
		goto c
	}
	goto F
f:
	bx = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = bx
	g = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = g
	e = f + l1
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = base.F64_convert_i32_u(aq)
	ar = f + aq
	by = int64(*(*uint8)(unsafe.Add(a, uint32(ar)+336)))
	iT = *(*float64)(unsafe.Add(a, uint32(ar)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = iT
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = by
	if by != 9 {
		goto av
	}
	gM = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gN
	Fn8778(m, b+2416, b+768)
	a = m.M
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	if 1 < uint64(bz+-1) {
		goto aw
	}
	cz = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	cA = float64(0)
	if base.F64_gt(cz, cA)|base.F64_lt(cz, cA) == 1 {
		goto G
	}
H:
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = g5
	Fn8800(m, b+5120, b+672, b+656)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = g7
ax:
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = g9
ay:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	if 1 < uint64(bE+-1) {
		goto az
	}
	cB = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	cC = float64(0)
	if base.F64_gt(cB, cC)|base.F64_lt(cB, cC) == 1 {
		goto I
	}
J:
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = g
	bH = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	iV = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = iV
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bH
	hf = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hf
	Fn10157(m, b+5120, b+592, 290232, 3905232)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = U
	hg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = hg
	if 1 < uint64(U+-1) {
		goto aA
	}
	cD = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	cE = float64(0)
	if base.F64_gt(cD, cE)|base.F64_lt(cD, cE) == 1 {
		goto K
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = 37
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = base.F64_convert_i32_u(aw)
	ax = f + aw
	hL = int64(*(*uint8)(unsafe.Add(a, uint32(ax)+288)))
	iX = *(*float64)(unsafe.Add(a, uint32(ax)+280))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = iX
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = hL
	dY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dY != 195 {
		goto L
	}
	iY = *(*float64)(unsafe.Add(a, uint32(l2)))
	ay = f + base.I32_trunc_sat_f64_u(iY)
	dZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if dZ < 1 {
		goto L
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = base.F64_convert_i32_u(d0)
aB:
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = g
	bS = int64(*(*uint8)(unsafe.Add(a, uint32(e)+128)))
	iZ = *(*float64)(unsafe.Add(a, uint32(e)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = iZ
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = bS
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = hT
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = z
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hV
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bS
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hW
	Fn9876(m, b+2736, b+320, b+304, b+288, b+272)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = g
	J = int32(*(*uint8)(unsafe.Add(a, uint32(e)+144)))
	W = *(*float64)(unsafe.Add(a, uint32(e)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = base.I64_extend_i32_u(J) & 255
	if 1 < uint32((J+-1)&255) {
		goto aC
	}
	cJ = float64(0)
	if base.F64_gt(W, cJ)|base.F64_lt(W, cJ) != 1 {
		goto j
	}
k:
	bU = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = bU
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = bU
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = base.F64_convert_i32_u(az)
	aA = f + az
	bV = int64(*(*uint8)(unsafe.Add(a, uint32(aA)+304)))
	i2 = *(*float64)(unsafe.Add(a, uint32(aA)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = i2
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b))) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ia
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	goto b
U:
	if bq == 0 {
		dy = *(*int32)(unsafe.Add(a, _consts[0]))
		f = dy
		goto f
	}
	gp = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gq
	dz = 0
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	dA = Fn10003(m, b+1008)
	a = m.M
	if dA == dz {
		f = am
		goto f
	}
	an = am
	goto V
g:
	I = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if I < 6 {
		goto l
	}
	iS = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.B2i32(I == 7)&base.B2i32(base.I32_trunc_sat_f64_u(iS) == 0) != 0 {
		goto l
	}
	if I|128 == 195 {
		goto l
	}
	bt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bt
	bu = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = bu
	gC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	gD = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gD
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gC
	Fn9293(m, b+5120, b+896, b+880)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	gE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = gF
aD:
	bv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bv
	bw = 4691410094728937472
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bv
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gJ
	Fn9233(m, l0, b+864, b+848)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto b
X:
	if P == 0 {
		goto t
	}
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gB
	dE = Fn10003(m, b+912)
	a = m.M
	if dE == 0 {
		goto t
	}
	goto g
l:
	gG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = gH
	goto aD
av:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bC
	Fn10157(m, b+5120, b+832, 97168, 6223344)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = S
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gX
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = S
	gY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gZ
	Fn9870(m, b+5120, b+816, b+800, b+784)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = g1
	goto ay
G:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bA
	Fn10157(m, b+5120, b+736, 97168, 3905160)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = Q
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gR
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = Q
	gS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gT
	Fn9870(m, b+5120, b+720, b+704, b+688)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	gU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = gV
	goto ax
aw:
	if bz == 0 {
		goto H
	}
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gP
	dH = Fn10003(m, b+752)
	a = m.M
	if dH == 0 {
		goto H
	}
	goto G
I:
	bF = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bF
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = bF
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = base.F64_convert_i32_u(as)
	at = f + as
	bG = int64(*(*uint8)(unsafe.Add(a, uint32(at)+352)))
	iU = *(*float64)(unsafe.Add(a, uint32(at)+344))
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = iU
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bG
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = he
	Fn9878(m, l0, b+624, b+608)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto b
az:
	if bE == 0 {
		goto J
	}
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hb
	dN = Fn10003(m, b+640)
	a = m.M
	if dN == 0 {
		goto J
	}
	goto I
K:
	bI = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = bI
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = bI
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = base.F64_convert_i32_u(au)
	av = f + au
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(av)+368)))
	iW = *(*float64)(unsafe.Add(a, uint32(av)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = iW
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = bJ
	if bJ != 9 {
		goto aE
	}
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hk
	Fn8778(m, b+2400, b+496)
	a = m.M
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	if 1 < uint64(bK+-1) {
		goto aF
	}
	cF = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	cG = float64(0)
	if base.F64_gt(cF, cG)|base.F64_lt(cF, cG) == 1 {
		goto M
	}
N:
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = hC
	Fn8800(m, b+5120, b+400, b+384)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	hD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = hE
aG:
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = hG
aH:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	if 1 < uint64(bR+-1) {
		goto aI
	}
	cH = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	cI = float64(0)
	if base.F64_gt(cH, cI)|base.F64_lt(cH, cI) == 1 {
		goto d
	}
O:
	hJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hK
	goto b
aA:
	if U == 0 {
		goto d
	}
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hi
	dQ = Fn10003(m, b+576)
	a = m.M
	if dQ == 0 {
		goto d
	}
	goto K
aE:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bP
	Fn10157(m, b+2832, b+560, 97168, 6223416)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hw
	Fn9870(m, b+5120, b+544, b+528, b+512)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	hx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = hy
	goto aH
M:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bL
	Fn10157(m, b+2864, b+464, 97168, 3905304)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bO
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hq
	Fn9870(m, b+2896, b+448, b+432, b+416)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto aG
aF:
	if bK == 0 {
		goto N
	}
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hm
	dR = Fn10003(m, b+480)
	a = m.M
	if dR == 0 {
		goto N
	}
	goto M
aI:
	if bR == 0 {
		goto O
	}
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = hI
	dX = Fn10003(m, b+368)
	a = m.M
	if dX != 0 {
		goto d
	}
	goto O
L:
	hM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = hP
	Fn9869(m, b+5120, b+352, b+336)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = hR
	goto aB
P:
	if q < 6 {
		goto m
	}
	i3 = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	if base.B2i32(q == 7)&base.B2i32(base.I32_trunc_sat_f64_u(i3) == 0) != 0 {
		goto m
	}
	if q|128 == 195 {
		goto m
	}
	bW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bW
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ic
	bX = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bW
	Fn9293(m, b+3056, b+192, b+176)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
aJ:
	bY = 4691425213013819392
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = bY
	bZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bZ
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ih
	Fn9233(m, b+5120, b+160, b+144)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = b1
	b2 = -4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = b2
	b3 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b0
	Fn9877(m, b+5120, b+128, b+112)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = b4
	ii = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = ii
	K = base.I32_wrap_i64(b4)
	if K < 6 {
		goto n
	}
	i4 = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	if base.B2i32(K == 7)&base.B2i32(base.I32_trunc_sat_f64_u(i4) == 0) != 0 {
		goto n
	}
	if K|128 == 195 {
		goto n
	}
	b5 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = b5
	b6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = b6
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ik
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b6
	Fn9293(m, b+5120, b+96, b+80)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	il = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = im
aK:
	b7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = b7
	b8 = 4691425075574865920
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b7
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = iq
	Fn9233(m, l0, b+64, b+48)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	goto b
j:
	q = *(*int32)(unsafe.Add(a, uint32(b)+2744))
	if q != 72 {
		goto aL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = 1
	i0 = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	d4 = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(i0))))
	*(*float64)(unsafe.Add(a, uint32(b)+3040)) = base.F64_convert_i32_u(d4)
aM:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = 4611686018427387904
	bT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = bT
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	if h3 != bT {
		goto aN
	}
	i1 = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	if base.F64_gt(i1, float64(2)) != 0 {
		goto k
	}
	goto P
aC:
	if J&255 == 0 {
		goto j
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hY
	d3 = Fn10003(m, b+256)
	a = m.M
	if d3 != 0 {
		goto k
	}
	goto j
aL:
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h0
	Fn9872(m, b+5120, b+240)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = h2
	goto aM
aN:
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h7
	d6 = Fn10149(m, b+224, b+208)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	if d6 != 1 {
		goto P
	}
	goto k
m:
	id = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = ie
	goto aJ
n:
	in = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = io
	goto aK
}
func Fn6035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var cg, b, ch, ci, cj, W, ck, C, d, X, D, E, f, Y, cl, cm int32
	var Z, cn, co, cp, cq, aa, cr, cs, ct, cu, ab, F, g, ac, cv, cw int32
	var ad, cx, G, cy, cz, cA, ae, af, cB, cC, cD, cE, cF, cG, cH, cI int32
	var cJ, cK, cL, cM, cN, cO, cP, ag, cQ, cR, cS, H, cT, ah, h, cU int32
	var cV, ai, cW, cX, aj, l, cY, cZ, ak, c0, c1, c2, al, am, I, c3 int32
	var c4, an, J, c5, c6, e, ao, c7, c8, ap, c9, K, da, db, dc, aq int32
	var ar, dd, de, as, df, dg, dh, u, n, di, dj, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, dt, du, dv, at, dw, dx, au, dy, dz, dA, dB, av int32
	var i, dC, aw, dD, dE, dF, dG, dH, dI, ax, j, dJ, ay, dK, dL, dM int32
	var w, x, az, dN, dO, dP, dQ, dR, L, dS, dT, aA, k, aB, aC, dU int32
	var dV, dW, aD, dX, dY, dZ, d0, v, y, d1, d2, d3, d4, d5, d6, d7 int32
	var d8, d9, ea, z, eb, ec int32
	var c, ed, ee, aE, aF, ef, aG, eg, eh, ei, ej, o, ek, el, em, en int64
	var p, aH, aI, eo, ep, eq, er, es, et, eu, N, aJ, aK, aL, ev, ew int64
	var aM, aN, q, ex, ey, r, aO, aP, ez, eA, eB, eC, eD, eE, eF, O int64
	var P, aQ, aR, eG, eH, aS, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR int64
	var eS, eT, eU, eV, eW, eX, eY, eZ, aT, aU, e0, e1, e2, e3, e4, e5 int64
	var e6, e7, e8, e9, Q, aV, fa, fb, fc, fd, fe, ff, fg, R, S, fh int64
	var fi, fj, fk, aW, fl, fm, fn, fo, fp, aX, fq, fr, fs, ft, fu, aY int64
	var fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, T, aZ, a0 int64
	var a1, fI, fJ, a2, a3, s, fK, fL, t, a4, a5, fM, fN, fO, fP, fQ int64
	var a6, fR, a7, fS, fT, fU, fV, a8, a9, fW, ba, fX, fY, fZ, A, B int64
	var bb, bc, f0, f1, f2, f3, f4, f5, bd, be, f6, f7, f8, f9, bf, bg int64
	var ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq int64
	var bh, bi, gr, gs, bj, bk, gt, gu, gv, gw, bl, bm, bn, bo, bp, gx int64
	var gy, bq, br, gz, gA, bs, bt, bu, bv, bw, gB, gC, gD, gE, gF, gG int64
	var gH, gI, gJ, gK, bx, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV int64
	var gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5, by, bz, g6, g7, bA, g8 int64
	var g9, ha, hb, hc, hd, bB, he, hf, hg, hh, hi, hj, hk, hl, hm, hn int64
	var ho, bC, hp, hq, hr, hs, ht, hu, hv, bD, bE, hw, hx, U, hy, hz int64
	var hA, hB, hC, hD, hE, hF, hG, bF, bG, hH, hI, bH, bI, hJ, hK, hL int64
	var bJ, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0 int64
	var bK, bL, bM, h1, bN, h2, h3, h4, V, bO, h5, h6, bP, bQ, h7, h8 int64
	var bR, h9, ia, ib, ic, bS, bT, id, ie, ig, ih, ii, ij, ik, il, bU int64
	var bV, im, in, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA int64
	var iB, iC, iD, bW, bX, iE, bY, iF, bZ, b0, iG, iH, iI, iJ, b1, b2 int64
	var iK, iL, iM, iN int64
	var iO, iP, b3, b4, iQ, iR, b5, b6, iS, iT, b7, iU, iV, b8, iW, iX float64
	var b9, iY, ca, iZ, i0, cb, cc, i1, cd, i2, i3, i4, i5, i6, i7, ce float64
	var cf, i8, i9, ja float64
	cg = m.G0
	b = cg - 4848
	m.G0 = b
	if 33030144 <= uint32(b+2800) {
		goto x
	}
	ch = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(ch-(b+2800)) < 131073 {
		goto x
	}
	Fn8678(m, b+2800)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
x:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = c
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
	ed = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = ee
	Fn10157(m, b+2784, b+2112, 623648, 4855848)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = aF
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = ef
	W = 0
	aG = aF & 4294967295
	if aG == 72 {
		C = W
		goto A
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = eh
	Fn9115(m, b+2752, b+2096)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = ej
	Fn10116(m, b+2080)
	a = m.M
	iO = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	C = base.I32_trunc_sat_f64_u(iO)
A:
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	iP = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	X = base.I32_trunc_sat_f64_u(iP)
	D = d + X
	E = d + C
	f = W
B:
	if aG != 72 {
		goto C
	}
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if Y <= f {
		goto d
	}
	if uint32(Y) <= uint32(f) {
		goto e
	}
	cl = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(cl) <= uint32(f) {
		goto e
	}
	cm = *(*int32)(unsafe.Add(a, uint32(D)+4))
	o = *(*int64)(unsafe.Add(a, uint32(d+cm+f<<3)))
	if o == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(o) {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = o
f:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = bX
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = iE
	if base.I32_wrap_i64(bX) != 0 {
		goto E
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_convert_i32_u(X)
	bY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bY
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iF
	Fn9424(m, b+2704, b+64, f)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
E:
	z = f + 1
g:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = b0
	iG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = iJ
	Fn10157(m, b+2688, b+48, 646000, 4855920)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b1
	iK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	iL = *(*int64)(unsafe.Add(a, uint32(l3)))
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b))) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iN
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iL
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iK
	Fn9870(m, b+2384, b+32, b+16, b)
	a = m.M
	ec = m.ExcPending
	if ec == 0 {
		f = z
		goto B
	}
a:
	return
e:
	bW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = bW
	goto f
d:
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	if eq != 0 {
		goto F
	}
	if C == 0 {
		goto G
	}
F:
	Fn10117(m)
	a = m.M
	er = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = es
	Fn9116(m, b+2384, b+2032)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
G:
	et = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = eu
	Fn10157(m, b+2384, b+2016, 622176, 4855992)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = N
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = aJ
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = aJ
	aL = N & 4294967295
	if aL == 72 {
		goto H
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ew
	Fn9115(m, b+2384, b+2000)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = aM
	Fn10116(m, b+1984)
	a = m.M
H:
	iQ = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	ab = base.I32_trunc_sat_f64_u(iQ)
	F = d + ab
	g = 0
I:
	if aL != 72 {
		goto J
	}
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if ac <= g {
		goto h
	}
	if uint32(ac) <= uint32(g) {
		goto i
	}
	cv = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(cv) <= uint32(g) {
		goto i
	}
	cw = *(*int32)(unsafe.Add(a, uint32(F)+4))
	q = *(*int64)(unsafe.Add(a, uint32(d+cw+g<<3)))
	if q == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(q) {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = q
j:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = bM
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = h1
	if base.I32_wrap_i64(bM) != 0 {
		goto L
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = base.F64_convert_i32_u(ab)
	bN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bN
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h2
	Fn9424(m, b+2384, b+352, g)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = h4
L:
	v = b + 2704
	y = g + 1
k:
	V = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = V
	bO = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = V
	h5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = h6
	Fn10157(m, b+2384, b+336, 646016, 4856064)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bP
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h8
	Fn9900(m, b+2656, b+320, b+304)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	if bR == 0 {
		goto M
	}
	if bR != 7 {
		goto y
	}
	ja = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	if base.I32_trunc_sat_f64_u(ja) != 0 {
		goto y
	}
M:
	h9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ic
	Fn10157(m, b+2384, b+288, 316048, 4872624)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = bT
	id = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ie
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bS
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ih
	Fn7658(m, b+2384, l1, b+272, b+256, b+240)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = il
	Fn10157(m, b+2384, b+224, 646016, 4872696)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = bU
	im = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ip
	Fn9901(m, b+2384, b+208, b+192, b+176)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
y:
	iq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = is
	it = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ix
	Fn6037(m, b+2640, l1, b+160, b+144, b+128, b+112)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	if V&4294967295 == 0 {
		goto z
	}
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iB
	Fn9166(m, b+2384, b+96, 594648, b+80, 4918056, 1)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = iD
	g = y
	goto I
C:
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = el
	Fn9207(m, b+2384, b+2064)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	em = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = en
	co = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(co) < 3 {
		goto l
	}
	cp = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(cp) <= 2 {
		goto l
	}
	cq = *(*int32)(unsafe.Add(a, uint32(E)+4))
	p = *(*int64)(unsafe.Add(a, uint32(d+cq)+16))
	if p == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(p) {
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = p
m:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if 1 < uint64(aI+-1) {
		goto O
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	b4 = float64(0)
	if base.F64_gt(b3, b4)|base.F64_lt(b3, b4) != 1 {
		z = f
		goto g
	}
	goto d
D:
	if o&4398046511104 != 0 {
		Z = b + 2384
		*(*int64)(unsafe.Add(a, uint32(Z)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(Z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto f
l:
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = aH
	goto m
N:
	if p&4398046511104 != 0 {
		aa = b + 2352
		*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aa))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto m
O:
	if aI == 0 {
		z = f
		goto g
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = ep
	cr = Fn10003(m, b+2048)
	a = m.M
	if cr == 0 {
		z = f
		goto g
	}
	goto d
z:
	Fn10017(m, 42, 96824)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = bL
	goto j
h:
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	if eB != 0 {
		goto P
	}
	iS = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	if base.I32_trunc_sat_f64_u(iS) == 0 {
		goto Q
	}
P:
	Fn10117(m)
	a = m.M
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = eD
	Fn9116(m, b+2384, b+1936)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
Q:
	eE = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = eF
	Fn10157(m, b+2384, b+1920, 622144, 4918128)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = O
	Fn10157(m, b+2384, b+1904, 139696, 4918200)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = aQ
	cF = Fn10129(m, b+1888, 123768, 3)
	a = m.M
	if cF == 0 {
		goto n
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = eH
	Fn10157(m, b+2768, b+1872, 619704, 4918272)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	if aS == 0 {
		goto n
	}
	if aS != 7 {
		goto R
	}
	iT = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	if base.I32_trunc_sat_f64_u(iT) == 0 {
		goto n
	}
R:
	eI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = eJ
	Fn10157(m, b+2384, b+1856, 659832, 4918344)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = eN
	Fn10157(m, b+2384, b+1840, 142504, 4918416)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = eR
	Fn10157(m, b+2720, b+1824, 619704, 4918488)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = eX
	Fn9901(m, b+2384, b+1808, b+1792, b+1776)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
b:
	bK = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bK
	*(*int64)(unsafe.Add(a, uint32(l0))) = bK
	m.G0 = b + 4848
	return
J:
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ey
	Fn9207(m, b+2672, b+1968)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	iR = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	G = d + base.I32_trunc_sat_f64_u(iR)
	cy = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(cy) < 3 {
		goto o
	}
	cz = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if uint32(cz) <= 2 {
		goto o
	}
	cA = *(*int32)(unsafe.Add(a, uint32(G)+4))
	r = *(*int64)(unsafe.Add(a, uint32(d+cA)+16))
	if r == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(r) {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = r
p:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	if 1 < uint64(aP+-1) {
		goto T
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	b6 = float64(0)
	if base.F64_gt(b5, b6)|base.F64_lt(b5, b6) != 1 {
		v = b + 2672
		y = g
		goto k
	}
	goto h
K:
	if q&4398046511104 != 0 {
		ad = b + 2384
		*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ad))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto j
o:
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = aO
	goto p
S:
	if r&4398046511104 != 0 {
		ae = b + 2320
		*(*int64)(unsafe.Add(a, uint32(ae)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ae))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto p
T:
	af = b + 2672
	if aP == 0 {
		v = af
		y = g
		goto k
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = eA
	cB = Fn10003(m, b+1952)
	a = m.M
	if cB == 0 {
		v = af
		y = g
		goto k
	}
	goto h
U:
	Fn10017(m, 42, 96824)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = eZ
	Fn10157(m, b+2384, b+1760, 139696, 4918560)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aT
	cM = Fn10129(m, b+1744, 622160, 11)
	a = m.M
	if cM == 0 {
		goto V
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = e1
	Fn10157(m, b+2384, b+1728, 659832, 4918632)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = e5
	Fn10157(m, b+2736, b+1712, 142504, 4918704)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = e9
	Fn9900(m, b+2608, b+1696, b+1680)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	if Q == 0 {
		goto b
	}
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	if Q != 7 {
		goto W
	}
	if base.I32_trunc_sat_f64_u(b7) == 0 {
		goto b
	}
W:
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = base.F64_convert_i32_u(l1)
	ag = d + l1
	aV = int64(*(*uint8)(unsafe.Add(a, uint32(ag)+1120)))
	iU = *(*float64)(unsafe.Add(a, uint32(ag)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = iU
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aV
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fa
	Fn10157(m, b+2720, b+1664, 487464, 4918776)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = fg
	Fn10157(m, b+2384, b+1648, 139696, 4918848)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = S
	fh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fk
	Fn9870(m, b+2304, b+1632, b+1616, b+1600)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	if base.B2i32(aW == 0) == 0 {
		goto X
	}
	b8 = float64(0)
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = b8
	H = Fn10106(m, 0, 2)
	a = m.M
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = fm
	Fn10157(m, b+2560, b+1584, 128032, 4918920)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = fo
	ah = 3
	Fn9120(m, b+2528, ah)
	a = m.M
	iW = *(*float64)(unsafe.Add(a, uint32(b)+2528))
	h = d + base.I32_trunc_sat_f64_u(iW)
	cU = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(cU)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4688354277037441024
	iX = *(*float64)(unsafe.Add(a, uint32(b)+2544))
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = iX
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(fp)
	cV = 7
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(cV)
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	if ai != 0 {
		goto Z
	}
	cW = Fn10115(m, 659944)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = base.F64_convert_i32_u(cW)
	aX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = aX
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fs
	Fn9394(m, b+2384, b+1568, 2415264, b+1552)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
aa:
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fu
	Fn10112(m, H, 0, b+1536)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+H))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = 72
	b9 = base.F64_convert_i32_u(H)
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = b9
	aj = 3
	Fn9120(m, b+2496, aj)
	a = m.M
	iY = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	l = d + base.I32_trunc_sat_f64_u(iY)
	cY = 195
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(cY)
	cZ = 18439
	*(*uint16)(unsafe.Add(a, uint32(l)+17)) = uint16(cZ)
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4693915331972825088
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(l)+40)) = b9
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aj)
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	if ak != 0 {
		goto ab
	}
	c0 = Fn10115(m, 659984)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = base.F64_convert_i32_u(c0)
	aY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aY
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fx
	Fn9394(m, b+2384, b+1520, 2415336, b+1504)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
ac:
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fF
	Fn9876(m, b+2384, b+1488, b+1472, b+1456, b+1440)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	al = 0
	am = Fn10106(m, al, 2)
	a = m.M
	I = d + am
	*(*int32)(unsafe.Add(a, uint32(I))) = al
	fG = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = fH
	Fn10157(m, b+2384, b+1424, 622176, 4918992)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = T
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = aZ
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = aZ
	a1 = T & 4294967295
	if a1 == 72 {
		goto ad
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fJ
	Fn9115(m, b+2384, b+1408)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = a2
	Fn10116(m, b+1392)
	a = m.M
ad:
	ca = base.F64_convert_i32_u(am)
	iZ = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	an = base.I32_trunc_sat_f64_u(iZ)
	J = d + an
	c5 = base.I32_wrap_i64(Q)
	c6 = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	e = 0
c:
	if a1 != 72 {
		goto ae
	}
	ao = *(*int32)(unsafe.Add(a, uint32(J)))
	if ao <= e {
		goto q
	}
	if uint32(ao) <= uint32(e) {
		goto r
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if uint32(c7) <= uint32(e) {
		goto r
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	s = *(*int64)(unsafe.Add(a, uint32(d+c8+e<<3)))
	if s == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(s) {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = s
s:
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = a9
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = fW
	if base.I32_wrap_i64(a9) != 0 {
		goto ag
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = base.F64_convert_i32_u(an)
	ba = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ba
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fX
	Fn9424(m, b+2384, b+1296, e)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = fZ
ag:
	u = b + 2672
	n = e + 1
t:
	A = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = A
	B = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = A
	Fn10157(m, b+2384, b+1280, 3152, 4919064)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bb
	Fn10157(m, b+2592, b+1264, 139696, 4919136)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = f1
	dk = Fn10129(m, b+1248, 98904, 14)
	a = m.M
	if dk != 0 {
		goto ah
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = f3
	Fn10157(m, b+2576, b+1232, 3152, 4919208)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = f5
	Fn10157(m, b+2384, b+1216, 139696, 4919280)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bd
	dn = Fn10129(m, b+1200, 599464, 10)
	a = m.M
	if dn == 0 {
		e = n
		goto c
	}
ah:
	f6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = f9
	Fn10157(m, b+2384, b+1184, 660024, 4919352)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bf
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = gd
	Fn10157(m, b+2512, b+1168, 594632, 4919424)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	gh = *(*int64)(unsafe.Add(a, uint32(l3)))
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = gl
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gh
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = gg
	Fn9876(m, b+2384, b+1152, b+1136, b+1120, b+1104)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	gm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gq
	Fn10157(m, b+2384, b+1088, 139696, 4919496)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bh
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = gs
	Fn10157(m, b+2384, b+1072, 594632, 4919568)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = bk
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	gw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gw
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gv
	Fn9870(m, b+2384, b+1056, b+1040, b+1024)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bl
	Fn10157(m, b+2384, b+1008, 139696, 4919640)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bn
	dv = Fn10129(m, b+992, 645296, 7)
	a = m.M
	if dv != 0 {
		goto ai
	}
	bp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bp
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gy
	bq = 4688265903790358528
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bp
	at = Fn10151(m, b+976, b+960)
	a = m.M
	if at != 2 {
		au = at
		goto aj
	}
	br = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = br
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gA
	bs = 4688265903790358528
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = br
	dw = Fn9093(m, b+944, b+928)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	au = dw
aj:
	if au == 0 {
		e = n
		goto c
	}
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = ca
	dy = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if dy == 0 {
		goto ak
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bt
	Fn10157(m, b+2384, b+912, 111680, 4919712)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bv
	gB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gE
	Fn10157(m, b+2384, b+896, 653752, 4919784)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = gF
	i2 = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = i2
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gH
	Fn10157(m, b+2448, b+880, 594632, 4919856)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = gJ
	av = 3
	Fn9120(m, b+2416, av)
	a = m.M
	i3 = *(*float64)(unsafe.Add(a, uint32(b)+2416))
	i = d + base.I32_trunc_sat_f64_u(i3)
	dC = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(dC)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4693607743594954752
	i4 = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = i4
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(gK)
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(c5)
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = b7
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(av)
	aw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	if aw != 0 {
		goto al
	}
	dD = Fn10115(m, 660040)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = base.F64_convert_i32_u(dD)
	bx = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bx
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gN
	Fn9394(m, b+2384, b+864, 2415408, b+848)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
am:
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gR = *(*int64)(unsafe.Add(a, uint32(l2)))
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gT
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gR
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gQ
	Fn9870(m, b+2400, b+832, b+816, b+800)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gZ
	Fn9870(m, b+2384, b+784, b+768, b+752)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = g1
	e = n
	goto c
V:
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = hv
	Fn10157(m, b+2384, b+576, 139696, 4920144)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bD
	dP = Fn10129(m, b+560, 5712, 6)
	a = m.M
	if dP == 0 {
		goto b
	}
	hw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = hx
	Fn10157(m, b+2384, b+544, 660120, 4920216)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = U
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = hy
	if 1 < uint64(U+-1) {
		goto an
	}
	ce = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	cf = float64(0)
	if base.F64_gt(ce, cf)|base.F64_lt(ce, cf) != 1 {
		goto u
	}
	goto b
X:
	iV = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	b8 = base.F64_convert_i32_u(base.B2i32(aW != 7) | base.B2i32(base.I32_trunc_sat_f64_u(iV) != 0))
	goto Y
Z:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(ai)
	goto aa
ab:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(ak)
	goto ac
r:
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = a8
	goto s
q:
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	if fO != 0 {
		goto ao
	}
	i1 = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	if base.I32_trunc_sat_f64_u(i1) == 0 {
		goto ap
	}
ao:
	Fn10117(m)
	a = m.M
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fQ
	Fn9116(m, b+2384, b+1344)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
ap:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = a6
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = fR
	as = *(*int32)(unsafe.Add(a, uint32(I)))
	if as != 0 {
		goto aq
	}
	a7 = 7
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = a7
	if as != 0 {
		goto as
	}
	cd = float64(0)
at:
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = cd
	if base.I32_wrap_i64(a6) == 0 {
		goto au
	}
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fV
	Fn9166(m, b+2384, b+1328, 594648, b+1312, 4920072, 1)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto b
ae:
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fL
	Fn9207(m, b+2544, b+1376)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	i0 = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	K = d + base.I32_trunc_sat_f64_u(i0)
	da = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(da) < 3 {
		goto v
	}
	db = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if uint32(db) <= 2 {
		goto v
	}
	dc = *(*int32)(unsafe.Add(a, uint32(K)+4))
	t = *(*int64)(unsafe.Add(a, uint32(d+dc)+16))
	if t == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(t) {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = t
w:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	if 1 < uint64(a5+-1) {
		goto aw
	}
	cb = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	cc = float64(0)
	if base.F64_gt(cb, cc)|base.F64_lt(cb, cc) != 1 {
		u = b + 2544
		n = e
		goto t
	}
	goto q
af:
	if s&4398046511104 != 0 {
		ap = b + 2384
		*(*int64)(unsafe.Add(a, uint32(ap)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ap))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto s
v:
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = a4
	goto w
av:
	if t&4398046511104 != 0 {
		aq = b + 2240
		*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aq))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto w
aw:
	ar = b + 2544
	if a5 == 0 {
		u = ar
		n = e
		goto t
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fN
	dd = Fn10003(m, b+1360)
	a = m.M
	if dd == 0 {
		u = ar
		n = e
		goto t
	}
	goto q
aq:
	a7 = 72
	goto ar
as:
	cd = ca
	goto at
au:
	Fn10017(m, 42, 96824)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	g2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = g5
	Fn10157(m, b+2384, b+736, 653752, 4919928)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = by
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = g7
	Fn10157(m, b+2384, b+720, 594632, 4920000)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bA
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = ha
	i5 = *(*float64)(unsafe.Add(a, uint32(b)+2496))
	ax = 3
	Fn9120(m, b+2384, ax)
	a = m.M
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = hc
	i6 = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	j = d + base.I32_trunc_sat_f64_u(i6)
	dJ = 195
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(dJ)
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(bA)
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(hd)
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = i5
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4693607743594954752
	i7 = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = i7
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(ax)
	ay = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	if ay != 0 {
		goto ax
	}
	dK = Fn10115(m, 660080)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = base.F64_convert_i32_u(dK)
	bB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bB
	he = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = hg
	Fn9394(m, b+2384, b+704, 2415480, b+688)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
ay:
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hk = *(*int64)(unsafe.Add(a, uint32(l2)))
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = hm
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hk
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = hj
	Fn9870(m, b+2432, b+672, b+656, b+640)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	w = Fn10049(m, c6, 72)
	a = m.M
	x = d + w
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = w + 16
	az = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = az
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ho
	Fn10109(m, w, az, b+624)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_u(w)
	bC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bC
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hr
	Fn9301(m, b+2384, b+608, b+592)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = ht
	e = n
	goto c
al:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(aw)
	goto am
ax:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(ay)
	goto ay
u:
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = hC
	L = Fn10106(m, 0, 2)
	a = m.M
	hD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hG
	Fn10157(m, b+2384, b+512, 653752, 4920288)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = bF
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = hI
	Fn10157(m, b+2384, b+496, 3152, 4920360)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = bH
	aA = 3
	Fn9120(m, b+2384, aA)
	a = m.M
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = hK
	i8 = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	k = d + base.I32_trunc_sat_f64_u(i8)
	aB = 195
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(aB)
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4693607193839140864
	i9 = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = i9
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*uint8)(unsafe.Add(a, uint32(k)+17)) = uint8(hL)
	*(*uint8)(unsafe.Add(a, uint32(k)+18)) = uint8(aB)
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = 4693816925682139136
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(aA)
	aC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	if aC != 0 {
		goto az
	}
	dU = Fn10115(m, 660144)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_u(dU)
	bJ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bJ
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hO
	Fn9394(m, b+2384, b+480, 2415552, b+464)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
aA:
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hS = *(*int64)(unsafe.Add(a, uint32(l2)))
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hU
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hS
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hR
	Fn9870(m, b+2128, b+448, b+432, b+416)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hW
	aD = 0
	Fn10112(m, L, aD, b+400)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+L))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = base.F64_convert_i32_u(L)
	dX = *(*int32)(unsafe.Add(a, uint32(b)+2728))
	if dX == aD {
		goto U
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h0
	Fn9166(m, b+2384, b+384, 594648, b+368, 4920432, 1)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	goto b
an:
	if U == 0 {
		goto u
	}
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hA
	dR = Fn10003(m, b+528)
	a = m.M
	if dR != 0 {
		goto b
	}
	goto u
az:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(aC)
	goto aA
	goto z
}
func Fn8200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var A, cp, b, aP, D, G, L, ac, ad, ae, af, aQ, cq, cr, v, E int32
	var u, H, N, ag, ax, cs, aR, aS, ct, cu, aT, ay, az, O, aU, cv int32
	var cw, aV, cx, aW, cy, aX, aY, o, p, q, r, k, g, l, aZ, cz int32
	var cA, cB, cC, a0, a1, cD, cE, cF, cG, cH, a2, cI, cJ, P, ah, cK int32
	var w, a3, cL, cM, cN, cO, cP, cQ, cR, ai, aj, cS, cT, cU, a4, cV int32
	var cW, cX, cY, cZ, a5, a6, B, a7, c0, c1, c2, c3, c4, c5, aA, c6 int32
	var c7, c8, a8, a9, aB, ba, bb, c9, aC, da, db, dc, dd, de, df, dg int32
	var dh int32
	var x, e, c, h, d, f, i, j, n, s, t, bc, bd, be, bf, aD int64
	var di, dj, bg, dk, dl, dm, dn, do, dp, bh, bi, bj, bk, bl, bm, y int64
	var aE, bn, bo, bp, bq, br, C, aF, bs, bt, bu, bv, bw, F, aG, bx int64
	var by, bz, bA, bB, I, aH, bC, bD, bE, bF, bG, Q, aI, bH, bI, bJ int64
	var ak, aJ, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD int64
	var dE, dF, dG, dH, dI, dJ, dK, dL, bK, dM, dN, dO, dP, dQ, dR, dS int64
	var dT, dU, dV, bL, bM, bN, bO, dW, aK, dX, dY, bP, bQ, bR, bS, dZ int64
	var aL, bT, bU, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec int64
	var ed, ee, ef, eg, eh, ei, ej, ek, bV, el, em, en, bW, eo, ep, bX int64
	var bY, bZ, b0, b1, b2, b3, J, aM, b4, b5, b6, b7, b8, R, aN, b9 int64
	var ca, cb, cc, al, aO, eq, er, es, et, eu, ev, ew, am, an, ao, ap int64
	var aq, ar, as, at, au, cd, ex, S, ey, ce, cf, cg, ch, ci, K, ez int64
	var eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK int64
	var eL, eM, eN, eO, eP, cj, ck, T, U, V, W, X, Y, eQ, eR, eS float64
	var cl, cm, av, eT, cn, aw, eU, co, eV, eW, eX, Z, aa, ab, eY, eZ float64
	var e0, z float64
	_, _, _, _, _, _ = cs, cu, cv, cE, cG, c4
	A = 0
	x = 0
	cp = m.G0
	b = cp - 3360
	m.G0 = b
	aP = -1
	e = x
	c = x
	h = x
	d = x
	f = x
	i = x
	j = x
	n = x
	s = x
	D = A
	G = A
	L = A
	ac = A
	ad = A
	ae = A
	af = A
	aQ = A
I:
	if aP == 1 {
		o = D
		p = G
		q = L
		r = ac
		k = ad
		g = ae
		l = af
		aZ = aQ
		goto m
	}
	if 33030144 <= uint32(b+1184) {
		goto n
	}
	cq = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(cq-(b+1184)) < 131073 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = af
	Fn8678(m, b+1184)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
n:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = af
	v = Fn10114(m, l1, 4)
	a = m.M
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	u = E + v
	eL = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(u)+8)) = eL
	bc = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(u)+16)) = uint8(bc)
	H = l4 + 8
	if uint32(base.I32_wrap_i64(bc)) < 3 {
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = v
	Fn10056(m, v)
	a = m.M
J:
	eM = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(u)+24)) = eM
	bd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(u)+32)) = uint8(bd)
	N = l5 + 8
	if uint32(base.I32_wrap_i64(bd)) < 3 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = v
	Fn10056(m, v)
	a = m.M
K:
	eN = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(u)+40)) = eN
	be = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*uint8)(unsafe.Add(a, uint32(u)+48)) = uint8(be)
	ag = l6 + 8
	if uint32(base.I32_wrap_i64(be)) < 3 {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = v
	Fn10056(m, v)
	a = m.M
L:
	eO = *(*float64)(unsafe.Add(a, uint32(l7)))
	*(*float64)(unsafe.Add(a, uint32(u)+56)) = eO
	bf = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*uint8)(unsafe.Add(a, uint32(u)+64)) = uint8(bf)
	ax = l7 + 8
	if uint32(base.I32_wrap_i64(bf)) < 3 {
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = v
	Fn10056(m, v)
	a = m.M
M:
	cs = 0
	aR = *(*int32)(unsafe.Add(a, _consts[32]))
	aS = aR + 1
	*(*int32)(unsafe.Add(a, _consts[32])) = aS
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aD
	eP = *(*float64)(unsafe.Add(a, uint32(b)+1032))
	*(*float64)(unsafe.Add(a, uint32(b)+1176)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = aD
	ct = *(*int32)(unsafe.Add(a, _consts[33]))
	if aR < ct {
		aW = aS
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = v
	cu = 0
	aT = *(*int32)(unsafe.Add(a, _consts[32]))
	ay = *(*int32)(unsafe.Add(a, _consts[33]))
	if aT <= ay {
		aU = ay
		goto N
	}
	az = ay
O:
	if az != 0 {
		goto P
	}
	O = 8
Q:
	if O < aT {
		az = O
		goto O
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = O
	aU = O
N:
	cv = 0
	cw = *(*int32)(unsafe.Add(a, _consts[34]))
	aV = Fn8674(m, cw, aU*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[34])) = aV
	if aV != 0 {
		goto R
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	goto S
c:
	goto T
a:
	c8 = int32(m.ExcTag)
	eB = int64(m.ExcVals[0])
	m.ExcPending = 0
	if c8 == 0 {
		goto U
	}
	m.ExcPending = 1
V:
	return
m:
	if aZ != 0 {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = l
	di = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dj
	Fn8199(m, b+3240, b+320)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	if 1 < uint64(bg+-1) {
		goto X
	}
	cj = *(*float64)(unsafe.Add(a, uint32(b)+3240))
	ck = float64(0)
	if base.F64_gt(cj, ck)|base.F64_lt(cj, ck) == 1 {
		goto p
	}
q:
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = l
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d7
	Fn10157(m, b+928, b+224, 443768, 4538040)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = d9
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = n
	ea = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = l
	a4 = *(*int32)(unsafe.Add(a, _consts[6]))
	cV = Fn10113(m, a4+5158, l)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = l
	cW = Fn10113(m, a4+5159, l)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = l
	ec = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ed
	Fn10157(m, b+912, b+208, 585360, 4538184)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = k
	ee = *(*int64)(unsafe.Add(a, uint32(b)+920))
	eV = *(*float64)(unsafe.Add(a, uint32(b)+912))
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = l
	ef = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eg
	Fn10157(m, b+896, b+192, 56584, 4538256)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = k
	eh = *(*int64)(unsafe.Add(a, uint32(b)+904))
	eW = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = l
	ei = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ej
	Fn10157(m, b+880, b+176, 585376, 4538328)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = g
	ek = *(*int64)(unsafe.Add(a, uint32(b)+888))
	eX = *(*float64)(unsafe.Add(a, uint32(b)+880))
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = l
	a5 = 3
	Fn9120(m, b+1056, a5)
	a = m.M
	Z = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	a6 = base.I32_trunc_sat_f64_u(Z)
	B = g + a6
	*(*uint8)(unsafe.Add(a, uint32(B)+17)) = uint8(eh)
	*(*uint8)(unsafe.Add(a, uint32(B)+16)) = uint8(ee)
	*(*uint8)(unsafe.Add(a, uint32(B)+18)) = uint8(ek)
	*(*float64)(unsafe.Add(a, uint32(B)+24)) = eV
	*(*float64)(unsafe.Add(a, uint32(B)+32)) = eW
	*(*float64)(unsafe.Add(a, uint32(B)+40)) = eX
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(a5)
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[35])))
	if a7 != 0 {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = l
	c0 = Fn10115(m, 591720)
	a = m.M
	bV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bV
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(c0)
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = l
	el = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = en
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bV
	Fn9394(m, b+848, b+160, 2346000, b+144)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
Z:
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = l
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	eo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ep
	Fn10157(m, b+832, b+128, 587320, 4538400)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+840))
	aa = *(*float64)(unsafe.Add(a, uint32(b)+832))
	ab = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	b0 = bZ + -1
	if 3 < uint64(b0) {
		goto d
	}
	switch base.I32_wrap_i64(b0) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto aa
	}
	b1 = base.I64_reinterpret_f64(ab)
	if 18444492273895866367 < uint64(b1) {
		goto ab
	}
	b2 = b1
ac:
	J = h
	aM = b2
r:
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = aM
	b4 = -2199023255552000
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = base.I64_extend_i32_u(cW) | b4
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = base.I64_extend_i32_u(cV) | b4
	b5 = bW + -1
	if 3 < uint64(b5) {
		goto e
	}
	switch base.I32_wrap_i64(b5) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto ad
	}
	b6 = base.I64_reinterpret_f64(Z)
	if 18444492273895866367 < uint64(b6) {
		goto ae
	}
	b7 = b6
af:
	R = e
	aN = b7
s:
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aN
	b9 = bY + -1
	if 3 < uint64(b9) {
		goto f
	}
	switch base.I32_wrap_i64(b9) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto ag
	}
	ca = base.I64_reinterpret_f64(aa)
	if 18444492273895866367 < uint64(ca) {
		goto ah
	}
	cb = ca
ai:
	al = c
	aO = cb
t:
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = l
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	et = *(*int64)(unsafe.Add(a, uint32(l2)))
	eu = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = es
	Fn9895(m, b+816, b+112, b+96, b+80, 5, b+760)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	eY = *(*float64)(unsafe.Add(a, uint32(b)+816))
	*(*float64)(unsafe.Add(a, uint32(b)+1160)) = eY
	ew = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ew
	am = R
	an = al
	ao = J
	ap = d
	aq = f
	ar = i
	as = j
	at = n
	au = s
aj:
	c4 = 0
	c5 = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = c5 + -1
	eZ = *(*float64)(unsafe.Add(a, uint32(b)+1160))
	*(*float64)(unsafe.Add(a, uint32(b)+1176)) = eZ
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cd
	aA = base.I32_wrap_i64(cd)
	if aA&-129 == 67 {
		goto ak
	}
	switch aA {
	case 0:
		goto al
	case 1:
		z = float64(216)
		goto b
	case 2:
		goto am
	case 3:
		goto an
	case 4:
		goto ao
	case 5:
		goto ap
	case 6:
		goto aq
	default:
	}
	if aA == 195 {
		goto ar
	}
an:
	z = float64(111656)
b:
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = z
	S = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+1160)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 4693330391786848256
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = 4686025373970857984
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = ar
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = l
	Fn10143(m, b+664, 3, b+616)
	a = m.M
	ce = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cf
	cg = 6
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cg
	ch = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ch
	ci = 7
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ci
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	Fn9118(m, b+600, b+64, b+48, b+32, b+16)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = l
	ez = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b))) = eA
	Fn10015(m, b)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto c
o:
	cy = *(*int32)(unsafe.Add(a, _consts[34]))
	aX = cy + aW*164 + -164
	aY = b + 548
	if aY == 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY
	o = ax
	p = ag
	q = N
	r = H
	k = u
	g = E
	l = v
	aZ = 0
	goto m
R:
	cx = *(*int32)(unsafe.Add(a, _consts[32]))
	aW = cx
	goto o
P:
	O = az << 1
	goto Q
as:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	cE = 0
	cF = *(*int32)(unsafe.Add(a, _consts[32]))
	*(*int32)(unsafe.Add(a, _consts[32])) = cF + -1
	dx = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dx
	cG = 8
	dy = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = dy
	cH = *(*int32)(unsafe.Add(a, uint32(k)))
	a2 = g + cH
	dz = int64(*(*uint8)(unsafe.Add(a, uint32(a2)+192)))
	eR = *(*float64)(unsafe.Add(a, uint32(a2)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = l
	dA = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dA
	dB = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dB
	Fn10157(m, b+744, b+528, 392, 4538472)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = l
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dF
	Fn10157(m, b+1104, b+512, 97064, 4538544)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = l
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dH
	P = b + 728
	ah = b + 496
	cK = m.G0
	w = cK - 48
	m.G0 = w
	a3 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if a3 == 6 {
		goto at
	}
	if a3 != 33 {
		goto au
	}
	dI = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = dJ
	Fn8721(m, w+32, w+16)
	a = m.M
	dK = *(*int64)(unsafe.Add(a, uint32(w)+40))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(w)+32))
	*(*int64)(unsafe.Add(a, uint32(w))) = dL
	Fn8779(m, P, w)
	a = m.M
u:
	m.G0 = w + 48
	bK = *(*int64)(unsafe.Add(a, uint32(b)+736))
	if 1 < uint64(bK+-1) {
		goto av
	}
	cl = *(*float64)(unsafe.Add(a, uint32(b)+728))
	cm = float64(0)
	if base.F64_gt(cl, cm)|base.F64_lt(cl, cm) != 1 {
		goto g
	}
aw:
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = l
	Fn9120(m, b+1088, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = l
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dP
	Fn10157(m, b+1072, b+464, 376, 4538616)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = l
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dT
	Fn9306(m, b+712, b+448, b+432)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = l
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dV
	ai = b + 416
	bL = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	bM = bL + -1
	if 3 < uint64(bM) {
		goto v
	}
	switch base.I32_wrap_i64(bM) {
	default:
	case 1, 2:
		goto v
	case 3:
		goto ax
	}
	bN = *(*int64)(unsafe.Add(a, uint32(ai)))
	if 18444492273895866367 < uint64(bN) {
		goto ay
	}
	bO = bN
az:
	aK = bO
w:
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = l
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dY
	aj = b + 400
	bP = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	bQ = bP + -1
	if 3 < uint64(bQ) {
		goto x
	}
	switch base.I32_wrap_i64(bQ) {
	default:
	case 1, 2:
		goto x
	case 3:
		goto aA
	}
	bR = *(*int64)(unsafe.Add(a, uint32(aj)))
	if 18444492273895866367 < uint64(bR) {
		goto aB
	}
	bS = bR
aC:
	aL = bS
y:
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = l
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bU
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bT
	Fn9895(m, b+696, b+384, b+368, b+352, 2, b+680)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = l
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d3
	Fn10015(m, b+336)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto c
p:
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = k
	dm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = g
	do = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dp
	Fn10157(m, b+1120, b+288, 585576, 4536024)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(k)))
	a0 = g + cC
	T = *(*float64)(unsafe.Add(a, uint32(a0)+104))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+112)))
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bh
	U = *(*float64)(unsafe.Add(a, uint32(l3)))
	bi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bj = bi + -1
	if 3 < uint64(bj) {
		goto h
	}
	switch base.I32_wrap_i64(bj) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto aD
	}
	bk = base.I64_reinterpret_f64(U)
	if 18444492273895866367 < uint64(bk) {
		goto aE
	}
	bl = bk
aF:
	y = s
	aE = bl
z:
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aE
	V = *(*float64)(unsafe.Add(a, uint32(l4)))
	bn = *(*int64)(unsafe.Add(a, uint32(r)))
	bo = bn + -1
	if 3 < uint64(bo) {
		goto i
	}
	switch base.I32_wrap_i64(bo) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto aG
	}
	bp = base.I64_reinterpret_f64(V)
	if 18444492273895866367 < uint64(bp) {
		goto aH
	}
	bq = bp
aI:
	C = n
	aF = bq
A:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aF
	W = *(*float64)(unsafe.Add(a, uint32(l5)))
	bs = *(*int64)(unsafe.Add(a, uint32(q)))
	bt = bs + -1
	if 3 < uint64(bt) {
		goto j
	}
	switch base.I32_wrap_i64(bt) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto aJ
	}
	bu = base.I64_reinterpret_f64(W)
	if 18444492273895866367 < uint64(bu) {
		goto aK
	}
	bv = bu
aL:
	F = j
	aG = bv
B:
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aG
	X = *(*float64)(unsafe.Add(a, uint32(l6)))
	bx = *(*int64)(unsafe.Add(a, uint32(p)))
	by = bx + -1
	if 3 < uint64(by) {
		goto k
	}
	switch base.I32_wrap_i64(by) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto aM
	}
	bz = base.I64_reinterpret_f64(X)
	if 18444492273895866367 < uint64(bz) {
		goto aN
	}
	bA = bz
aO:
	I = i
	aH = bA
C:
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aH
	Y = *(*float64)(unsafe.Add(a, uint32(l7)))
	bC = *(*int64)(unsafe.Add(a, uint32(o)))
	bD = bC + -1
	if 3 < uint64(bD) {
		goto l
	}
	switch base.I32_wrap_i64(bD) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto aP
	}
	bE = base.I64_reinterpret_f64(Y)
	if 18444492273895866367 < uint64(bE) {
		goto aQ
	}
	bF = bE
aR:
	Q = f
	aI = bF
D:
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = aI
	switch a1 + -1 {
	case 0:
		goto aS
	default:
	case 3:
		goto aT
	}
aU:
	ak = d
	aJ = base.I64_extend_i32_u(a1)<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(T)) | -2251799813685248
E:
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = l
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dt = *(*int64)(unsafe.Add(a, uint32(l2)))
	du = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ds
	Fn9895(m, b+1008, b+272, b+256, b+240, 6, b+944)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	eQ = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	*(*float64)(unsafe.Add(a, uint32(b)+1160)) = eQ
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dw
	am = e
	an = c
	ao = h
	ap = ak
	aq = Q
	ar = I
	as = F
	at = C
	au = y
	goto aj
X:
	if bg == 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = l
	dk = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dl
	cA = Fn10003(m, b+304)
	a = m.M
	if cA == 0 {
		goto q
	}
	goto p
h:
	y = s
	aE = bi<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(U)) | -2251799813685248
	goto z
aD:
	if base.F64_ge(U, float64(0)) == 0 {
		goto aV
	}
	if base.F64_lt(U, float64(4.294967296e+09)) != 0 {
		goto h
	}
aV:
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = l
	bm = Fn9997(m, U)
	a = m.M
	y = bm
	aE = bm
	goto z
aE:
	bl = 9221120237041090560
	goto aF
i:
	C = n
	aF = bn<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(V)) | -2251799813685248
	goto A
aG:
	if base.F64_ge(V, float64(0)) == 0 {
		goto aW
	}
	if base.F64_lt(V, float64(4.294967296e+09)) != 0 {
		goto i
	}
aW:
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = l
	br = Fn9997(m, V)
	a = m.M
	C = br
	aF = br
	goto A
aH:
	bq = 9221120237041090560
	goto aI
j:
	F = j
	aG = bs<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(W)) | -2251799813685248
	goto B
aJ:
	if base.F64_ge(W, float64(0)) == 0 {
		goto aX
	}
	if base.F64_lt(W, float64(4.294967296e+09)) != 0 {
		goto j
	}
aX:
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = l
	bw = Fn9997(m, W)
	a = m.M
	F = bw
	aG = bw
	goto B
aK:
	bv = 9221120237041090560
	goto aL
k:
	I = i
	aH = bx<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(X)) | -2251799813685248
	goto C
aM:
	if base.F64_ge(X, float64(0)) == 0 {
		goto aY
	}
	if base.F64_lt(X, float64(4.294967296e+09)) != 0 {
		goto k
	}
aY:
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = l
	bB = Fn9997(m, X)
	a = m.M
	I = bB
	aH = bB
	goto C
aN:
	bA = 9221120237041090560
	goto aO
l:
	Q = f
	aI = bC<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(Y)) | -2251799813685248
	goto D
aP:
	if base.F64_ge(Y, float64(0)) == 0 {
		goto aZ
	}
	if base.F64_lt(Y, float64(4.294967296e+09)) != 0 {
		goto l
	}
aZ:
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = l
	bG = Fn9997(m, Y)
	a = m.M
	Q = bG
	aI = bG
	goto D
aQ:
	bF = 9221120237041090560
	goto aR
aT:
	if base.F64_ge(T, float64(0)) == 0 {
		goto a0
	}
	if base.F64_lt(T, float64(4.294967296e+09)) != 0 {
		goto aU
	}
a0:
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = l
	bJ = Fn9997(m, T)
	a = m.M
	ak = bJ
	aJ = bJ
	goto E
aS:
	bH = base.I64_reinterpret_f64(T)
	if 18444492273895866367 < uint64(bH) {
		goto a1
	}
	bI = bH
a2:
	ak = d
	aJ = bI
	goto E
a1:
	bI = 9221120237041090560
	goto a2
at:
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 2
	cL = *(*int32)(unsafe.Add(a, _consts[0]))
	eS = *(*float64)(unsafe.Add(a, uint32(ah)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL+base.I32_trunc_sat_f64_u(eS))))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+uint32(_consts[38]))))
	*(*float64)(unsafe.Add(a, uint32(P))) = base.F64_convert_i32_u(int32(uint32(cN)>>4) & 1)
	goto u
au:
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(P))) = 0
	goto u
g:
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = l
	Fn10017(m, 42, 243456)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto c
av:
	if bK == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = l
	dM = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dN
	cO = Fn10003(m, b+480)
	a = m.M
	if cO != 0 {
		goto aw
	}
	goto g
F:
	aK = bL<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(cn)) | -2251799813685248
	goto w
v:
	eT = *(*float64)(unsafe.Add(a, uint32(ai)))
	cn = eT
	goto F
ax:
	av = *(*float64)(unsafe.Add(a, uint32(ai)))
	if base.F64_ge(av, float64(0)) == 0 {
		goto a3
	}
	if base.F64_lt(av, float64(4.294967296e+09)) != 0 {
		cn = av
		goto F
	}
a3:
	dW = Fn9997(m, av)
	a = m.M
	aK = dW
	goto w
ay:
	bO = 9221120237041090560
	goto az
G:
	aL = bP<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(co)) | -2251799813685248
	goto y
x:
	eU = *(*float64)(unsafe.Add(a, uint32(aj)))
	co = eU
	goto G
aA:
	aw = *(*float64)(unsafe.Add(a, uint32(aj)))
	if base.F64_ge(aw, float64(0)) == 0 {
		goto a4
	}
	if base.F64_lt(aw, float64(4.294967296e+09)) != 0 {
		co = aw
		goto G
	}
a4:
	dZ = Fn9997(m, aw)
	a = m.M
	aL = dZ
	goto y
aB:
	bS = 9221120237041090560
	goto aC
Y:
	*(*uint16)(unsafe.Add(a, uint32(B)+6)) = uint16(a7)
	goto Z
d:
	J = h
	aM = bZ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ab)) | -2251799813685248
	goto r
aa:
	if base.F64_ge(ab, float64(0)) == 0 {
		goto a5
	}
	if base.F64_lt(ab, float64(4.294967296e+09)) != 0 {
		goto d
	}
a5:
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = l
	b3 = Fn9997(m, ab)
	a = m.M
	J = b3
	aM = b3
	goto r
ab:
	b2 = 9221120237041090560
	goto ac
e:
	R = e
	aN = bW<<43 | base.I64_extend_i32_u(a6) | -2251799813685248
	goto s
ad:
	if base.F64_ge(Z, float64(0)) == 0 {
		goto a6
	}
	if base.F64_lt(Z, float64(4.294967296e+09)) != 0 {
		goto e
	}
a6:
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = l
	b8 = Fn9997(m, Z)
	a = m.M
	R = b8
	aN = b8
	goto s
ae:
	b7 = 9221120237041090560
	goto af
f:
	al = c
	aO = bY<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aa)) | -2251799813685248
	goto t
ag:
	if base.F64_ge(aa, float64(0)) == 0 {
		goto a7
	}
	if base.F64_lt(aa, float64(4.294967296e+09)) != 0 {
		goto f
	}
a7:
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+3332)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+3336)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+3340)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+3344)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+3348)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+3352)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3356)) = l
	cc = Fn9997(m, aa)
	a = m.M
	al = cc
	aO = cc
	goto t
ah:
	cb = 9221120237041090560
	goto ai
ar:
	z = float64(2856)
	goto b
ak:
	e0 = *(*float64)(unsafe.Add(a, uint32(b)+1176))
	*(*float64)(unsafe.Add(a, uint32(l0))) = e0
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ex
	m.G0 = b + 3360
	return
ao:
	z = float64(96632)
	goto b
ap:
	z = float64(96616)
	goto b
aq:
	z = float64(96600)
	goto b
al:
	z = float64(536)
	goto b
am:
	z = float64(96584)
	goto b
U:
	a8 = int32(eB)
	m.G0 = b
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+4)))
	aB = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = b + 548
	bb = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if bb == 0 {
		goto H
	}
	if ba == 0 {
		goto H
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if c9 == ba {
		goto a8
	}
	aC = 0
a9:
	if aC != 0 {
		da = *(*int32)(unsafe.Add(a, uint32(b)+3356))
		db = *(*int32)(unsafe.Add(a, uint32(b)+3352))
		dc = *(*int32)(unsafe.Add(a, uint32(b)+3348))
		dd = *(*int32)(unsafe.Add(a, uint32(b)+3344))
		de = *(*int32)(unsafe.Add(a, uint32(b)+3340))
		df = *(*int32)(unsafe.Add(a, uint32(b)+3336))
		dg = *(*int32)(unsafe.Add(a, uint32(b)+3332))
		eC = *(*int64)(unsafe.Add(a, uint32(b)+3320))
		eD = *(*int64)(unsafe.Add(a, uint32(b)+3312))
		eE = *(*int64)(unsafe.Add(a, uint32(b)+3304))
		eF = *(*int64)(unsafe.Add(a, uint32(b)+3296))
		eG = *(*int64)(unsafe.Add(a, uint32(b)+3288))
		eH = *(*int64)(unsafe.Add(a, uint32(b)+3280))
		eI = *(*int64)(unsafe.Add(a, uint32(b)+3272))
		eJ = *(*int64)(unsafe.Add(a, uint32(b)+3264))
		eK = *(*int64)(unsafe.Add(a, uint32(b)+3256))
		aP = aC
		e = eJ
		c = eK
		h = eI
		d = eH
		f = eG
		i = eF
		j = eE
		n = eD
		s = eC
		D = dg
		G = df
		L = de
		ac = dd
		ad = dc
		ae = db
		af = da
		aQ = a9
		goto I
	}
	Fn66(m, aB, a9)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	aC = bb
	goto a9
}
func Fn9209(m *base.Module, l0 int32) int32 {
	a := m.M
	var R, z, aC, aD, aE, aF, aG, aH, aI, aJ, aK, A, aL, S, T, aM int64
	var aN, aO, U, aP, aQ, V, aR, aS, aT, W, aU, aV, aW, B, aX, aY int64
	var X, Y, aZ, a0, a1, Z, a2, a3, aa, a4, a5, a6, a7, a8 int64
	var a9, b, C, D, q, k, ab, ac, ba, ad, r, bb, s, t, ae, l int32
	var af, ag, n, E, bc, F, G, bd, ah, o, ai, aj, H, be, bf, ak int32
	var al, bg, bh, bi, bj, bk, bl, bm, bn, am, an, f, ao, I, J, u int32
	var K, bo, bp, bq, br, bs, bt, bu, bv, L, ap, aq, v, N, ar, d int32
	var bw, bx, by int32
	var bz, w, bA, x, e, c, as, O, at, bB, g, P, au, av, j, aw float64
	var ax, p, ay, bC, bD, bE, bF, Q, h, y, az, aA, bG, bH, bI, bJ float64
	var aB, i float64
	R = 0
	a9 = m.G0
	b = a9 - 288
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = R
	z = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if z&4294967167 != 67 {
		d = -1
		goto b
	}
	C = -1
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	bz = *(*float64)(unsafe.Add(a, uint32(l0)))
	q = base.I32_trunc_sat_f64_u(bz)
	k = D + q
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if ab != C {
		o = ab
		goto r
	}
	aC = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aD
	ac = b + 176
	w = float64(0)
	ba = 0
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	bA = *(*float64)(unsafe.Add(a, uint32(ac)))
	r = ad + base.I32_trunc_sat_f64_u(bA)
	bb = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	t = *(*int32)(unsafe.Add(a, uint32(ad+(bb-s)+-4)))
	if t < ba {
		e = w
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if -1 < ae {
		G = ae
		goto h
	}
	aE = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	l = base.I32_wrap_i64(aE)
	if 83 <= l {
		goto s
	}
	n = 1
d:
	E = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if -1 < E {
		goto t
	}
	if t < s {
		e = w
		goto c
	}
	x = base.F64_floor(base.F64_div(base.F64_convert_i32_s(t-s), base.F64_convert_i32_u(n)))
	if base.F64_gt(x, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(x, float64(2.147483648e+09)) == 0 {
		goto i
	}
	F = base.I32_trunc_sat_f64_s(x)
u:
	if F < 0 {
		e = w
		goto c
	}
	G = F
h:
	e = base.F64_convert_i32_u(G)
c:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto j
	}
	ah = base.I32_trunc_sat_f64_s(e)
v:
	o = ah
r:
	if o == 0 {
		d = C
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 0
	ai = base.I32_wrap_i64(z)
	aj = ai & 255
	if aj == 67 {
		goto w
	}
	if aj != 195 {
		goto x
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if H < 1 {
		goto y
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	p = base.F64_convert_i32_u(be)
e:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = p
	Q = p
k:
	h = base.F64_add(Q, float64(-48))
z:
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto l
	}
	f = base.I32_trunc_sat_f64_s(h)
A:
	if 9 < uint32(f) {
		d = C
		goto b
	}
	if f != 0 {
		goto B
	}
	ao = -1
C:
	if 1 < o {
		goto D
	}
	I = f
E:
	if f == 0 {
		d = I
		goto b
	}
	if o < 2 {
		d = I
		goto b
	}
	if (ai|128)&255 != 195 {
		goto F
	}
	J = 0
	u = f
G:
	K = J + 1
	y = base.F64_convert_i32_u(K)
	if z&195 != 195 {
		goto H
	}
	bo = *(*int32)(unsafe.Add(a, uint32(k)))
	az = base.F64_convert_i32_s(bo)
	if base.F64_lt(y, az) == 0 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 1
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(k+5+J))))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(bp)
	L = b + 224
m:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
	bJ = *(*float64)(unsafe.Add(a, uint32(L)))
	aB = base.F64_add(bJ, float64(-48))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = aB
	i = aB
J:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto n
	}
	v = base.I32_trunc_sat_f64_s(i)
K:
	N = -1
	if 9 < uint32(v) {
		d = N
		goto b
	}
	if 214748364 < u {
		d = N
		goto b
	}
	if base.B2i32(u == 214748364)&base.B2i32(6 < uint32(v)) != 0 {
		d = N
		goto b
	}
	ar = v + u*10
	if o+-1 != K {
		J = K
		u = ar
		goto G
	}
	d = ar
b:
	m.G0 = b + 288
	return d
F:
	Fn10017(m, 42, 232)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn10017(m, 42, 6552)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn10017(m, 42, 6552)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if !(85 <= uint32(l)) {
		n = 2
		goto d
	}
	if !(87 <= uint32(l)) {
		n = 4
		goto d
	}
	if l == 90 {
		goto L
	}
	af = 8
M:
	if l == 89 {
		goto N
	}
	ag = af
O:
	n = ag
	goto d
L:
	af = 4
	goto M
N:
	ag = 2
	goto O
i:
	bc = Fn10005(m, x)
	a = m.M
	F = bc
	goto u
t:
	if E*n+s <= t {
		G = E
		goto h
	}
	e = w
	goto c
j:
	bd = Fn10005(m, e)
	a = m.M
	ah = bd
	goto v
w:
	aH = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aK
	Fn8877(m, b+272, b+160, b+144)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = A
	ay = *(*float64)(unsafe.Add(a, uint32(b)+272))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ay
	if base.I32_wrap_i64(A) != 4 {
		goto P
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aL
	S = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = 4631952216750555136
	T = S & 4294967295
	if T == 4 {
		U = T
		goto Q
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aN
	Fn9067(m, b+240, b+112)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	aO = int64(*(*uint32)(unsafe.Add(a, uint32(b)+248)))
	U = aO
Q:
	aP = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aQ
	Fn9067(m, b+272, b+96)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = V
	aR = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aR
	if base.I32_wrap_i64(V) != 4 {
		goto p
	}
	if U != 4 {
		goto p
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+240))
	bD = *(*float64)(unsafe.Add(a, uint32(b)+256))
	Fn9010(m, b+272, 1, bC, bD)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	bE = *(*float64)(unsafe.Add(a, uint32(b)+272))
	h = bE
	goto z
x:
	Fn10017(m, 42, 232)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if bf != 1 {
		goto R
	}
	c = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.F64_ge(c, float64(0)) == 0 {
		g = c
		goto f
	}
	if base.F64_lt(c, base.F64_convert_i32_s(H)) == 0 {
		g = c
		goto f
	}
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto S
	}
	al = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
T:
	ax = base.F64_add(base.F64_convert_i32_u(q), base.F64_convert_i32_s(al))
U:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(D+base.I32_trunc_sat_f64_u(ax))+4)))
	p = base.F64_convert_i32_u(bh)
	goto e
f:
	P = float64(0)
	if base.F64_gt(g, P)|base.F64_lt(g, P) != 1 {
		j = P
		goto g
	}
	if base.F64_ne(base.F64_abs(g), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto V
	}
	j = g
g:
	aw = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_lt(j, float64(0)) != 0 {
		p = aw
		goto e
	}
	if base.F64_ge(j, base.F64_convert_i32_s(H)) != 0 {
		p = aw
		goto e
	}
	ax = base.F64_add(j, base.F64_convert_i32_u(q))
	goto U
R:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aG
	Fn9062(m, b+272, b+80)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	bB = *(*float64)(unsafe.Add(a, uint32(b)+272))
	g = bB
	goto f
S:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		ak = 0
		goto W
	}
	as = float64(4.294967296e+09)
	O = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), as)), c)
	if base.F64_lt(O, float64(0)) != 0 {
		goto X
	}
	at = O
Y:
	ak = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(at))
W:
	al = ak
	goto T
X:
	at = base.F64_add(O, as)
	goto Y
a:
	return 0
V:
	au = float64(0)
	av = base.F64_trunc(g)
	if base.F64_eq(av, au) != 0 {
		j = au
		goto g
	}
	j = av
	goto g
P:
	if A == 1 {
		Q = ay
		goto k
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aT
	Fn9067(m, b+272, b+128)
	a = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	bF = *(*float64)(unsafe.Add(a, uint32(b)+272))
	Q = bF
	goto k
l:
	if base.F64_lt(h, float64(0)) != 0 {
		goto Z
	}
	am = 2147483647
aa:
	if base.F64_ne(h, h) != 0 {
		goto ab
	}
	an = am
ac:
	f = an
	goto A
Z:
	am = -2147483648
	goto aa
ab:
	an = 0
	goto ac
B:
	ao = f
	goto C
D:
	I = ao
	goto E
q:
	B = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = B
	aX = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aX
	if base.I32_wrap_i64(B) != 4 {
		goto ad
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aY
	X = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = 4631952216750555136
	Y = X & 4294967295
	if Y == 4 {
		Z = Y
		goto ae
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a0
	Fn9067(m, b+240, b+16)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	a1 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+248)))
	Z = a1
ae:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a3
	Fn9067(m, b+272, b)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aa
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = a4
	if base.I32_wrap_i64(aa) != 4 {
		goto o
	}
	if Z != 4 {
		goto o
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+240))
	bH = *(*float64)(unsafe.Add(a, uint32(b)+256))
	Fn9010(m, b+272, 1, bG, bH)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a6
	bI = *(*float64)(unsafe.Add(a, uint32(b)+208))
	i = bI
	goto J
H:
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = y
	aU = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	Fn8877(m, b+208, b+64, b+48)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	goto q
I:
	if base.F64_ge(y, az) != 0 {
		aA = math.Float64frombits(uint64(0x7ff8000000000000))
		goto af
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(D+base.I32_trunc_sat_f64_u(base.F64_add(y, base.F64_convert_i32_u(q))))+4)))
	aA = base.F64_convert_i32_u(bq)
af:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = aA
	goto q
ad:
	if B == 1 {
		L = b + 224
		goto m
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a8
	Fn9067(m, b+272, b+32)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	L = b + 272
	goto m
n:
	if base.F64_lt(i, float64(0)) != 0 {
		goto ag
	}
	ap = 2147483647
ah:
	if base.F64_ne(i, i) != 0 {
		goto ai
	}
	aq = ap
aj:
	v = aq
	goto K
ag:
	ap = -2147483648
	goto ah
ai:
	aq = 0
	goto aj
}
func Fn9326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, bp, c3, c4, ik, il, im, X, in, io, ip, iq, c5, c6, ir, is int64
	var it, iu, iv, iw, ix, iy, bq, iz, br, c7, c8, iA, iB, iC, Y, iD int64
	var iE, iF, iG, c9, iH, da, iI, iJ, db, iK, iL, iM, iN, iO, iP, iQ int64
	var iR, dc, dd, iS, iT, iU, iV, iW, iX, de, iY, iZ, bs, bt, df, dg int64
	var i0, i1, i2, Z, i3, i4, i5, i6, i7, i8, bu, i9, dh, di, dj, ja int64
	var jb, dk, jc, jd, dl, dm, je, jf, aB, bv, r, dn, jg, jh, do, dp int64
	var dq, dr, ji, jj, jk, jl, jm, i, jn, jo, ds, jp, jq, jr, js, dt int64
	var du, jt, ju, dv, dw, jv, jw, jx, dx, dy, jy, jz, jA, jB, jC, jD int64
	var jE, jF, jG, jH, jI, jJ, jK, dz, jL, jM, dA, dB, jN, jO, jP, jQ int64
	var dC, dD, dE, dF, jR, bw, jS, jT, jU, jV, bx, l, dG, jW, jX, jY int64
	var jZ, dH, dI, j0, j1, dJ, j2, j3, dK, j4, j5, j6, j7, j8, dL, j9 int64
	var ka, kb, dM, kc, kd, ke, kf, kg, kh, ki, by, kj, kk, kl, km, kn int64
	var dN, dO, ko, kp, aC, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, dP int64
	var kA, kB, kC, kD, kE, kF, kG, kH, kI, bz, aa, kJ, kK, kL, kM, kN int64
	var kO, kP, kQ, kR, kS, kT, kU, kV, dQ, dR, s, dS, kW, kX, kY, kZ int64
	var dT, dU, k0, k1, dV, k2, k3, dW, k4, k5, k6, k7, k8, dX, k9, la int64
	var bA, lb, lc, ld, le, lf, lg, lh, li, lj, lk, ll, lm, bB, ln, bC int64
	var lo, lp, lq, lr, dY, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, dZ int64
	var lC, lD, d0, lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP, bD int64
	var lQ, lR, lS, lT int64
	var lU, b, t, lV, d1, lW, lX, lY, d2, lZ, l4, l5, l6, d3, l7, l8 int32
	var l9, d4, d5, d6, ma, aD, mb, d7, mc, bE, d8, d9, bF, md, me, mf int32
	var mg, mh, bG, ea, mi, eb, ec, ed, ee, mj, ab, z, bH, bI, ef, A int32
	var aE, eg, eh, ei, ej, bJ, ac, ek, bK, el, em, en, eo, aF, bL, ad int32
	var ep, eq, er, bM, bN, es, et, eu, ev, ew, bO, aG, ex, ey, mk, ez int32
	var aH, bP, ml, eA, y, eB, eC, ae, aI, mm, mn, f, p, u, n, mo int32
	var k, B, aJ, mp, bQ, af, eD, eE, eF, eG, aK, eH, mq, mr, eI, eJ int32
	var ag, bR, ms, eK, mt, eL, eM, mu, eN, aL, mv, bS, bT, aM, eO, eP int32
	var mw, aN, bU, aO, mx, eQ, ah, eR, eS, my, eT, eU, mz, eV, bV, mA int32
	var mB, eW, bW, eX, eY, ai, eZ, mC, mD, bX, bY, bZ, mE, e0, mF, C int32
	var mG, e1, e2, e3, mH, mI, aP, e4, mJ, mK, e5, e6, e7, e8, e9, fa int32
	var fb, fc, D, mL, b0, b1, mM, fd, E, b2, fe, ff, aQ, aR, b3, mN int32
	var fg, aS, b4, F, mO, mP, mQ, mR, mS, aj, fh, aT, b5, mT, fi, fj int32
	var fk, fl, mU, b6, fm, fn, fo, fp, fq, fr, fs, mV, ft, fu, fv, b7 int32
	var mW, fw, fx, mX, fy, fz, mY, G, mZ, v, aU, m0, m1, b8, m2, m3 int32
	var m4, m5, b9, m6, m7, m8, m9, fA, o, fB, fC, fD, fE, fF, na, fG int32
	var fH, nb, fI, nc, aV, nd, fJ, ne, fK, fL, nf, ng, nh, fM, ca, cb int32
	var c, ak, H, g, I, aW, ni, cc, al, fN, fO, fP, fQ, aX, fR, nj int32
	var nk, fS, fT, am, cd, nl, fU, nm, fV, fW, nn, fX, aY, no, ce, cf int32
	var aZ, fY, fZ, np, a0, cg, a1, nq, f0, an, f1, f2, nr, f3, f4, ns int32
	var f5, ch, nt, nu, f6, ci, f7, f8, ao, f9, nv, nw, cj, ck, cl, nx int32
	var ga, ny, J, nz, gb, nA, nB, nC, a2, cm, nD, nE, gc, gd, ge, gf int32
	var gg, K, nF, cn, co, nG, gh, L, cp, gi, gj, a3, a4, cq, nH, gk int32
	var a5, cr, N, nI, nJ, nK, nL, nM, ap, gl, a6, cs, nN, gm, gn, gp int32
	var gq, nO, ct, gr, gs, gt, gu, gv, gw, gx, nP, gy, gz, gA, cu, nQ int32
	var a7, gB, nR, gC, gD, nS, gE, gF, cv, gG, nT, nU, nV, nW, gH, nX int32
	var gI, nY, nZ, n0, n1, gJ, n2, n3, gK, gL, n4, a8, n5, gM, cw, gN int32
	var n6, aq, gO, gP, gQ, n7, n8, gR, gS, n9, gT, oa, ob, O, gU, gV int32
	var d, cx, P, a9, oc, cy, ar, gW, ba, gX, od, oe, gY, gZ, as, cz int32
	var of, g0, og, g1, g2, oh, g3, bb, oi, cA, cB, bc, g4, g5, oj, bd int32
	var cC, be, ok, g6, at, g7, g8, ol, g9, ha, om, hb, cD, on, oo, hc int32
	var cE, hd, he, au, hf, op, oq, cF, cG, cH, or, hg, os, Q, ot, hh int32
	var ou, ov, ow, bf, cI, ox, oy, hi, hj, hk, hl, hm, R, oz, cJ, cK int32
	var oA, hn, S, cL, ho, hp, bg, bh, cM, oB, hq, bi, cN, T, oC, oD int32
	var oE, oF, oG, av, hr, bj, cO, oH, hs, ht, hu, hv, oI, cP, hw, hx int32
	var hy, hz, hA, hB, hC, oJ, hD, hE, hF, cQ, oK, bk, hG, oL, hH, hI int32
	var oM, hJ, hK, cR, hL, oN, oO, oP, hM, oQ, hN, oR, oS, hO, hP, cS int32
	var aw, oT, hQ, cT, hR, oU, hS, hT, hU, oV, oW, hV, hW, oX, hX, oY int32
	var oZ, cU, o0, o1, o2, o3, o4, o5, ax, cV, w, hY, hZ, o6, h0, h1 int32
	var h2, o7, h3, o8, h4, h5, o9, pa, pb, h6 int32
	var cW, pc, bl, cX, pd, bm, pe, j, cY, cZ, pf, bn, h7, pg, ph, c0 float64
	var h8, x, pi, e, pj, ay, U, h9, pk, pl, pm, pn, bo, po, ia, c1 float64
	var h, pp, az, V, pq, pr, ps, ib, pt, pu, pv, ic, pw, id, c2, px float64
	var aA, W, py, ie, pz, pA, ig, ih, pB, ii, pC, ij float64
	_ = mZ
	q = 0
	lU = m.G0
	b = lU - 1664
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = q
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t != 33 {
		goto aC
	}
	cW = *(*float64)(unsafe.Add(a, uint32(l2)))
	bp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(bp) != 7 {
		bl = cW
		X = bp
		goto A
	}
	if base.I32_trunc_sat_f64_u(cW) == 0 {
		bl = cW
		X = bp
		goto A
	}
	c3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = c3
	c4 = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = c4
	ik = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = il
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c3
	Fn9293(m, b+1632, b+96, b+80)
	a = m.M
	lV = m.ExcPending
	if lV != 0 {
		goto a
	}
	pc = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	im = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	bl = pc
	X = im
A:
	d1 = base.I32_wrap_i64(X)
	if d1 != 5 {
		goto aD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = bl
B:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = c6
	ir = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = is
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c5
	it = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iw
	Fn9298(m, b+1648, b+48, b+32, b+16, b)
	a = m.M
	lX = m.ExcPending
	if lX != 0 {
		goto a
	}
	ix = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iy
b:
	m.G0 = b + 1664
	return
aC:
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bq
	iz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = iz
	if base.I32_wrap_i64(bq) == 7 {
		bs = bq
		goto C
	}
	if 11 < uint32(t+-80) {
		goto aE
	}
	cX = *(*float64)(unsafe.Add(a, uint32(l2)))
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(br) != 7 {
		bm = cX
		Y = br
		goto D
	}
	if base.I32_trunc_sat_f64_u(cX) == 0 {
		bm = cX
		Y = br
		goto D
	}
	c7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = c7
	c8 = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = c8
	iA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = iB
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = c7
	Fn9293(m, b+1632, b+1424, b+1408)
	a = m.M
	lY = m.ExcPending
	if lY != 0 {
		goto a
	}
	pd = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	iC = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	bm = pd
	Y = iC
D:
	d2 = base.I32_wrap_i64(Y)
	if d2 != 5 {
		goto aF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = bm
E:
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = c9
	iH = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(l2))) = iH
	if c9&4294967167 == 67 {
		goto aG
	}
	da = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = da
aH:
	db = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = db
	iK = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = iK
	if base.I32_wrap_i64(db) != 1 {
		goto e
	}
	iL = *(*int64)(unsafe.Add(a, uint32(l1)))
	iM = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	iN = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = iN
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = iM
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = iL
	iO = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = iQ
	Fn9584(m, l0, b+1344, b+1328, b+1312)
	a = m.M
	l5 = m.ExcPending
	if l5 == 0 {
		goto b
	}
a:
	return
aD:
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = bl
	if d1&-129 == 67 {
		in = *(*int64)(unsafe.Add(a, uint32(b)+1656))
		*(*int64)(unsafe.Add(a, uint32(b)+1640)) = in
		io = *(*int64)(unsafe.Add(a, uint32(b)+1648))
		*(*int64)(unsafe.Add(a, uint32(b)+1632)) = io
		goto B
	}
	ip = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iq
	Fn9072(m, b+1632, b+64)
	a = m.M
	lW = m.ExcPending
	if lW != 0 {
		goto a
	}
	goto B
C:
	cY = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	aD = base.I32_trunc_sat_f64_u(cY)
	if aD == 0 {
		goto aI
	}
	cZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(bt) != 7 {
		bn = cZ
		Z = bt
		goto F
	}
	if base.I32_trunc_sat_f64_u(cZ) == 0 {
		bn = cZ
		Z = bt
		goto F
	}
	df = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = df
	dg = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = dg
	i0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = i1
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = df
	Fn9293(m, b+1632, b+1296, b+1280)
	a = m.M
	mb = m.ExcPending
	if mb != 0 {
		goto a
	}
	pf = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	bn = pf
	Z = i2
F:
	d7 = base.I32_wrap_i64(Z)
	if d7 != 5 {
		goto aJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = bn
G:
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(l2))) = i8
	if t != 36 {
		goto aK
	}
	bu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	h7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bE = *(*int32)(unsafe.Add(a, _consts[0]))
	pg = *(*float64)(unsafe.Add(a, uint32(l1)))
	d8 = base.I32_trunc_sat_f64_u(pg)
	d9 = *(*int32)(unsafe.Add(a, uint32(bE+d8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bu
	i9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = i9
	bF = Fn9209(m, b+1248)
	a = m.M
	md = m.ExcPending
	if md != 0 {
		goto a
	}
	if bF == -1 {
		goto aL
	}
	if bF < d9 {
		goto aM
	}
	dh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dh
r:
	mh = *(*int32)(unsafe.Add(a, uint32(b)+1528))
	if mh != 0 {
		goto aN
	}
	ph = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	if base.I32_trunc_sat_f64_u(ph) == 0 {
		goto aO
	}
aN:
	je = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jf
	goto b
e:
	iW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = iX
	Fn9295(m, b+1568, b+1360)
	a = m.M
	ma = m.ExcPending
	if ma != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	if base.I32_wrap_i64(de) == 7 {
		bs = de
		goto C
	}
	iY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iZ
	goto b
aE:
	if t != 9 {
		goto e
	}
	l6 = *(*int32)(unsafe.Add(a, _consts[0]))
	pe = *(*float64)(unsafe.Add(a, uint32(l1)))
	d3 = l6 + base.I32_trunc_sat_f64_u(pe)
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(d3)+20)))
	if l7 != 0 {
		goto e
	}
	iR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iR&4294967167 != 67 {
		goto e
	}
	dc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dc
	dd = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = dd
	iS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = iT
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dc
	l8 = Fn10130(m, b+1456, b+1440)
	a = m.M
	if l8 == 0 {
		goto e
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l9 != 1 {
		goto e
	}
	j = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_ne(j, base.F64_trunc(j)) != 0 {
		goto e
	}
	if base.F64_gt(j, float64(2.147483647e+09)) != 0 {
		goto e
	}
	if base.F64_lt(j, float64(-2.147483648e+09)) != 0 {
		goto e
	}
	if base.F64_ne(j, float64(0)) != 0 {
		goto aP
	}
	if base.F64_lt(base.F64_div(float64(1), j), float64(0)) != 0 {
		goto e
	}
aP:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto H
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto H
	}
	d6 = base.I32_trunc_sat_f64_s(j)
aQ:
	*(*int32)(unsafe.Add(a, uint32(d3)+8)) = d6
	iU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iV
	goto b
aF:
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = bm
	if d2&-129 == 67 {
		iD = *(*int64)(unsafe.Add(a, uint32(b)+1656))
		*(*int64)(unsafe.Add(a, uint32(b)+1640)) = iD
		iE = *(*int64)(unsafe.Add(a, uint32(b)+1648))
		*(*int64)(unsafe.Add(a, uint32(b)+1632)) = iE
		goto E
	}
	iF = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = iG
	Fn9072(m, b+1632, b+1392)
	a = m.M
	lZ = m.ExcPending
	if lZ != 0 {
		goto a
	}
	goto E
aG:
	iI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = iJ
	Fn8938(m, b+1648, b+1376)
	a = m.M
	l4 = m.ExcPending
	if l4 != 0 {
		goto a
	}
	goto aH
H:
	if base.F64_lt(j, float64(0)) != 0 {
		goto aR
	}
	d4 = 2147483647
aS:
	if base.F64_ne(j, j) != 0 {
		goto aT
	}
	d5 = d4
aU:
	d6 = d5
	goto aQ
aR:
	d4 = -2147483648
	goto aS
aT:
	d5 = 0
	goto aU
i:
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	I = g + aD
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(I)+6)))
	if aW != 0 {
		goto aV
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bs
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = cY
	ni = *(*int32)(unsafe.Add(a, uint32(I)))
	cc = ni * 20
	al = *(*int32)(unsafe.Add(a, uint32(I)+12))
	fN = cc + al
	if H == 0 {
		goto aW
	}
	if cc < 1 {
		goto d
	}
	fO = base.I32_trunc_sat_f64_u(h)
	fP = 2147483647
	if uint32(fO) < uint32(fP) {
		goto aX
	}
	fQ = fP
aY:
	aX = al
aZ:
	fR = g + aX
	nj = *(*int32)(unsafe.Add(a, uint32(fR+4)))
	if nj != fQ {
		goto a0
	}
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(fR+18))))
	if nk&255 == 5 {
		J = aX
		goto j
	}
a0:
	fS = aX + 20
	if fS < fN {
		aX = fS
		goto aZ
	}
d:
	if t != 7 {
		goto a1
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dK
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = j4
	gG = base.I32_wrap_i64(dK)
	if gG == 7 {
		goto I
	}
	if gG != 33 {
		goto a2
	}
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = j6
	Fn9297(m, b+1632, b+624)
	a = m.M
	nT = m.ExcPending
	if nT != 0 {
		goto a
	}
J:
	ka = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = kb
a3:
	kl = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = km
	if c == 212292208 {
		goto a4
	}
	kn = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	bz = kn
a5:
	if bz == 0 {
		goto g
	}
	aa = bz
K:
	ic = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	if aa != 7 {
		goto a6
	}
	if base.I32_trunc_sat_f64_u(ic) == 0 {
		goto g
	}
a6:
	gT = base.I32_wrap_i64(aa)
	if gT == 7 {
		dQ = aa
		id = ic
		goto L
	}
	if gT != 33 {
		goto a7
	}
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = kQ
	Fn9298(m, b+1648, b+528, b+512, b+496, b+480)
	a = m.M
	oa = m.ExcPending
	if oa != 0 {
		goto a
	}
	kR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kS
	goto b
s:
	h = c1
	l = bx
	c = ca
	ak = cb
	H = 0
	goto i
h:
	if n == -1 {
		h = e
		l = i
		c = f
		ak = p
		H = u
		goto i
	}
	if G != 0 {
		h = e
		l = i
		c = f
		ak = p
		H = u
		goto i
	}
	mZ = 0
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	pk = *(*float64)(unsafe.Add(a, uint32(l1)))
	aU = base.I32_trunc_sat_f64_u(pk)
	m0 = *(*int32)(unsafe.Add(a, _consts[39]))
	if m0 != 0 {
		goto a8
	}
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(v+aD)+5)))
	if m1&255 == 0 {
		goto t
	}
a8:
	b8 = v + aU
	m2 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if uint32(m2) <= uint32(n) {
		goto M
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	if uint32(m3) <= uint32(n) {
		goto M
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	jx = *(*int64)(unsafe.Add(a, uint32(v+m4+n<<3)))
	if jx != 0 {
		goto t
	}
M:
	dx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = dx
	dy = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dy
	jy = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	jD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = jD
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = jC
	Fn9219(m, b+1648, b+960, b+944, f, b+928, b+912)
	a = m.M
	m5 = m.ExcPending
	if m5 != 0 {
		goto a
	}
	pl = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	if base.F64_eq(pl, float64(0)) != 0 {
		goto t
	}
	jE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jF
	goto b
f:
	G = 0
	goto h
a9:
	if aJ == 1 {
		goto f
	}
	e8 = 0
	e9 = *(*int32)(unsafe.Add(a, _consts[40]))
	fa = aJ * 24
	fb = e9 + fa
	fc = k + fb
	D = int32(*(*uint16)(unsafe.Add(a, uint32(fc)+6)))
	if 11 < uint32(D) {
		goto ba
	}
	if D == 0 {
		G = e8
		goto h
	}
	mL = *(*int32)(unsafe.Add(a, uint32(fc)+8))
	b0 = k + mL + 8
	b1 = 0
bb:
	mM = *(*int32)(unsafe.Add(a, uint32(b0)))
	if mM == f {
		goto bc
	}
	fd = b1 + 1
	if D == fd {
		goto f
	}
	b0 = b0 + 12
	b1 = fd
	goto bb
N:
	h = h9
	l = dv
	c = e6
	ak = e7
	H = 1
	goto i
k:
	jn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = jo
	n = Fn9209(m, b+1088)
	a = m.M
	mo = m.ExcPending
	if mo != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	B = k + aD
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(B)+6)))
	if aJ != 0 {
		goto bd
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bs
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = cY
	mp = *(*int32)(unsafe.Add(a, uint32(B)))
	bQ = mp * 20
	af = *(*int32)(unsafe.Add(a, uint32(B)+12))
	eD = bQ + af
	if u == 0 {
		goto be
	}
	if bQ < 1 {
		goto f
	}
	eE = base.I32_trunc_sat_f64_u(e)
	eF = 2147483647
	if uint32(eE) < uint32(eF) {
		goto bf
	}
	eG = eF
bg:
	aK = af
bh:
	eH = k + aK
	mq = *(*int32)(unsafe.Add(a, uint32(eH+4)))
	if mq != eG {
		goto bi
	}
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(eH+18))))
	if mr&255 == 5 {
		C = aK
		goto l
	}
bi:
	eI = aK + 20
	if eI < eD {
		aK = eI
		goto bh
	}
	goto f
O:
	bI = base.I32_trunc_sat_f64_u(x)
	ef = 2147483647
	if uint32(bI) < uint32(ef) {
		goto bj
	}
	A = ef
bk:
	aE = *(*int32)(unsafe.Add(a, uint32(ab+bI)))
	if bH != 67 {
		goto bl
	}
	eg = 1
	eh = aE << (uint(eg) % 32)
	if eg <= eh {
		goto bm
	}
	y = 374761393
m:
	eB = (int32(uint32(y)>>15) ^ y) * -2048144777
	eC = (int32(uint32(eB)>>13) ^ eB) * -1028477379
	ae = int32(uint32(eC)>>16) ^ eC
	if t != 72 {
		c1 = x
		bx = r
		ca = ae
		cb = z
		goto s
	}
	aI = 0
	if bH != 195 {
		e = x
		i = r
		f = ae
		p = z
		u = aI
		goto k
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = r
	if base.I32_wrap_i64(r) != 195 {
		e = x
		i = r
		f = ae
		p = z
		u = aI
		goto k
	}
	if aE != 6 {
		e = x
		i = r
		f = ae
		p = z
		u = aI
		goto k
	}
	dn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dn
	jg = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = jh
	do = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dn
	mm = Fn10130(m, b+1168, b+1152)
	a = m.M
	if mm == 0 {
		e = x
		i = r
		f = ae
		p = z
		u = aI
		goto k
	}
	pi = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(pi))
	dp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dp
	dq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = dq
	dr = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dp
	ji = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	jk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = jk
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = jj
	Fn9083(m, b+1648, b+1136, b+1120, b+1104)
	a = m.M
	mn = m.ExcPending
	if mn != 0 {
		goto a
	}
	jl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jm
	goto b
aI:
	Fn10017(m, 42, 6792)
	a = m.M
	mj = m.ExcPending
	if mj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = bn
	if d7&-129 == 67 {
		i3 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
		*(*int64)(unsafe.Add(a, uint32(b)+1640)) = i3
		i4 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
		*(*int64)(unsafe.Add(a, uint32(b)+1632)) = i4
		goto G
	}
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = i6
	Fn9072(m, b+1632, b+1264)
	a = m.M
	mc = m.ExcPending
	if mc != 0 {
		goto a
	}
	goto G
bn:
	ed = 0
	ee = 1
	if t == 72 {
		e = c0
		i = aB
		f = ed
		p = bG
		u = ee
		goto k
	}
	h = c0
	l = aB
	c = ed
	ak = bG
	H = ee
	goto i
aO:
	eb = l2 + 8
	h8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	bv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ec = base.I32_wrap_i64(bv)
	if ec != 5 {
		x = h8
		r = bv
		ab = bE
		z = eb
		bH = ec
		goto O
	}
	h9 = h8
	dv = bv
	e6 = 0
	e7 = eb
	goto N
aK:
	bG = l2 + 8
	c0 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ea = base.I32_wrap_i64(aB)
	if ea == 5 {
		goto bn
	}
	mi = *(*int32)(unsafe.Add(a, _consts[0]))
	x = c0
	r = aB
	ab = mi
	z = bG
	bH = ea
	goto O
aL:
	if base.I32_wrap_i64(bu) != 195 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bu
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = h7
	mf = *(*int32)(unsafe.Add(a, uint32(bE+base.I32_trunc_sat_f64_u(h7))))
	if mf != 6 {
		goto u
	}
	dk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dk
	jc = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = jd
	dl = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dk
	mg = Fn10130(m, b+1200, b+1184)
	a = m.M
	if mg == 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_s(d9)
	goto r
aM:
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(d8)
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_s(bF)
	di = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = di
	dj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dj
	ja = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = jb
	Fn9060(m, b+1520, b+1232, b+1216)
	a = m.M
	me = m.ExcPending
	if me != 0 {
		goto a
	}
	goto r
u:
	dm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = dm
	goto r
bj:
	A = bI
	goto bk
bl:
	bO = A + aE
	if aE < 4 {
		aH = A
		bP = 374761393
		goto bo
	}
	aG = A
	ex = 374761393
bp:
	ey = aG + 4
	mk = *(*int32)(unsafe.Add(a, uint32(ab+4+aG)))
	ez = base.I32_rotl(mk*-1028477379+ex, int32(17)) * 668265263
	if aG+8 <= bO {
		aG = ey
		ex = ez
		goto bp
	}
	aH = ey
	bP = ez
bo:
	if bO == aH {
		y = bP
		goto m
	}
	ml = *(*int32)(unsafe.Add(a, uint32(ab+aH)+4))
	eA = -1
	y = base.I32_rotl(ml&int32(int64(eA<<(uint((bO-aH)<<3)%32))^int64(eA))*-1028477379+bP, int32(17)) * 668265263
	goto m
bm:
	ei = eh + A
	ej = 0
	bJ = ej
	ac = A + 2
	ek = ej
	bK = 374761393
bq:
	el = int32(*(*uint16)(unsafe.Add(a, uint32(ab+ac+2))))
	em = int32(int64(el&255<<(uint(bJ)%32)) | int64(ek))
	en = bJ + 8
	if en != 32 {
		aF = en
		bL = em
		ad = bK
		goto br
	}
	eo = 0
	aF = eo
	bL = eo
	ad = base.I32_rotl(em*-1028477379+bK, int32(17)) * 668265263
br:
	ep = int32(uint32(el) >> 8)
	if ep == 0 {
		bM = aF
		bN = bL
		goto bs
	}
	eq = int32(int64(ep<<(uint(aF)%32)) | int64(bL))
	er = aF + 8
	if er == 32 {
		goto bt
	}
	bM = er
	bN = eq
bs:
	if ei <= ac {
		goto bu
	}
	eu = bM
	ev = bN
	ew = ad
bv:
	bJ = eu
	ac = ac + 2
	ek = ev
	bK = ew
	goto bq
bu:
	if bM == 0 {
		y = ad
		goto m
	}
	y = base.I32_rotl(bN*-1028477379+ad, int32(17)) * 668265263
	goto m
bt:
	es = base.I32_rotl(eq*-1028477379+ad, int32(17)) * 668265263
	et = 0
	if ac < ei {
		eu = et
		ev = et
		ew = es
		goto bv
	}
	y = es
	goto m
bd:
	if u == 0 {
		goto a9
	}
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if e3 == 0 {
		goto f
	}
	mH = *(*int32)(unsafe.Add(a, _consts[40]))
	mI = *(*int32)(unsafe.Add(a, uint32(k+mH+aJ*24)+8))
	aP = mI + k + 17
	e4 = e3
bw:
	mJ = *(*int32)(unsafe.Add(a, uint32(aP+-5)))
	if mJ != base.I32_trunc_sat_f64_u(e) {
		goto bx
	}
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if mK&255 == 5 {
		h9 = e
		dv = i
		e6 = f
		e7 = p
		goto N
	}
bx:
	e5 = e4 + -1
	if e5 == 0 {
		goto f
	}
	aP = aP + 12
	e4 = e5
	goto bw
l:
	if C == 0 {
		goto f
	}
	mG = *(*int32)(unsafe.Add(a, uint32(B)+12))
	U = base.F64_add(base.F64_div(base.F64_convert_i32_s(C-mG), float64(20)), float64(1))
	if base.F64_gt(U, float64(-2.147483649e+09)) == 0 {
		goto P
	}
	if base.F64_lt(U, float64(2.147483648e+09)) == 0 {
		goto P
	}
	G = base.I32_trunc_sat_f64_s(U)
	goto h
be:
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if eJ&8 != 0 {
		goto by
	}
	if bQ < 1 {
		goto f
	}
	ag = af
bz:
	bR = k + ag
	ms = *(*int32)(unsafe.Add(a, uint32(bR)))
	if ms != f {
		goto bA
	}
	eK = *(*int32)(unsafe.Add(a, uint32(bR+4)))
	if eK == base.I32_trunc_sat_f64_u(e) {
		C = ag
		goto l
	}
	ds = int64(*(*uint8)(unsafe.Add(a, uint32(bR+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_s(eK)
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ds
	jp = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = jq
	mt = Fn10130(m, b+992, b+976)
	a = m.M
	if mt != 0 {
		C = ag
		goto l
	}
bA:
	eL = ag + 20
	if eL < eD {
		ag = eL
		goto bz
	}
	goto f
bf:
	eG = eE
	goto bg
by:
	if eJ&32 == 0 {
		goto bB
	}
	jr = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = js
	eM = b + 1648
	mu = 0
	eN = *(*int32)(unsafe.Add(a, _consts[0]))
	pj = *(*float64)(unsafe.Add(a, uint32(b+1040)))
	aL = eN + base.I32_trunc_sat_f64_u(pj)
	mv = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	bS = eN + mv
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+19)))
	aM = bT & 31
	eO = *(*int32)(unsafe.Add(a, uint32(aL)))
	eP = int32(1) << (uint(bT) % 32)
	if eP < 16 {
		aN = mu
		goto Q
	}
	if 15 < uint32(aM) {
		goto bC
	}
	ay = base.F64_convert_i32_u(int32(5) << (uint(aM) % 32))
bD:
	if base.F64_gt(ay, float64(-2.147483649e+09)) == 0 {
		goto R
	}
	if base.F64_lt(ay, float64(2.147483648e+09)) == 0 {
		goto R
	}
	aN = base.I32_trunc_sat_f64_s(ay)
Q:
	bU = int32(int64(bS) + int64(int32(20)<<(uint(bT)%32)))
	if aN == 0 {
		goto bE
	}
	base.MemoryFill(m, bU, int32(0), aN)
bE:
	if eO < 1 {
		goto bF
	}
	aO = 0
bG:
	mx = *(*int32)(unsafe.Add(a, uint32(bS+aO*20)))
	eQ = mx
bH:
	ah = eQ & int32(int64(int32(2)<<(uint(aM)%32))+int64(int32(-1)))
	if eP < 32769 {
		goto bI
	}
	eR = 2
	eS = bU + int32(uint32(ah)>>(uint(eR)%32))*20 + ah<<(uint(eR)%32)&12
	my = *(*int32)(unsafe.Add(a, uint32(eS)))
	if my != 0 {
		goto S
	}
	eT = aO + 1
	*(*int32)(unsafe.Add(a, uint32(eS))) = eT
	bV = eT
bJ:
	if bV != eO {
		aO = bV
		goto bG
	}
bF:
	dt = 0
	*(*int64)(unsafe.Add(a, uint32(eM))) = dt
	*(*int64)(unsafe.Add(a, uint32(eM)+8)) = dt
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+4)))
	mB = mA & 223
	*(*uint8)(unsafe.Add(a, uint32(aL)+4)) = uint8(mB)
bB:
	eW = k + af
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(eW)+19)))
	eX = int32(int64(eW) + int64(int32(20)<<(uint(bW)%32)))
	eY = f
bK:
	ai = eY & int32(int64(int32(2)<<(uint(bW)%32))+int64(int32(-1)))
	if int32(1)<<(uint(bW)%32) < 32769 {
		goto bL
	}
	eZ = 2
	mC = *(*int32)(unsafe.Add(a, uint32(eX+int32(uint32(ai)>>(uint(eZ)%32))*20+ai<<(uint(eZ)%32)&12)))
	bX = mC
bM:
	if bX == 0 {
		goto f
	}
	bY = af + -20 + bX*20
	bZ = k + bY
	mE = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if mE != f {
		goto bN
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	if e0 == base.I32_trunc_sat_f64_u(e) {
		C = bY
		goto l
	}
	du = int64(*(*uint8)(unsafe.Add(a, uint32(bZ)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_s(e0)
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = du
	jt = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ju
	mF = Fn10130(m, b+1024, b+1008)
	a = m.M
	if mF != 0 {
		C = bY
		goto l
	}
bN:
	eY = ai + 1
	goto bK
R:
	mw = Fn10005(m, ay)
	a = m.M
	aN = mw
	goto Q
bC:
	ay = base.F64_convert_i32_s(int32(10) << (uint(aM) % 32))
	goto bD
bO:
	eV = aO + 1
	*(*uint16)(unsafe.Add(a, uint32(eU))) = uint16(eV)
	bV = eV
	goto bJ
S:
	eQ = ah + 1
	goto bH
bI:
	eU = bU + ah>>3*20 + ah<<1&14
	mz = int32(*(*uint16)(unsafe.Add(a, uint32(eU))))
	if mz == 0 {
		goto bO
	}
	goto S
bL:
	mD = int32(*(*uint16)(unsafe.Add(a, uint32(eX+ai>>3*20+ai<<1&14))))
	bX = mD
	goto bM
P:
	if base.F64_lt(U, float64(0)) != 0 {
		goto bP
	}
	e1 = 2147483647
bQ:
	if base.F64_ne(U, U) != 0 {
		goto bR
	}
	e2 = e1
bS:
	G = e2
	goto h
bP:
	e1 = -2147483648
	goto bQ
bR:
	e2 = 0
	goto bS
T:
	mX = *(*int32)(unsafe.Add(a, uint32(k+fx+fa)+8))
	fy = k + mX + fw*12
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	if fz == base.I32_trunc_sat_f64_u(e) {
		c1 = e
		bx = i
		ca = f
		cb = p
		goto s
	}
	dw = int64(*(*uint8)(unsafe.Add(a, uint32(fy+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_s(fz)
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dw
	jv = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = jw
	mY = Fn10130(m, b+1072, b+1056)
	a = m.M
	if mY != 0 {
		c1 = e
		bx = i
		ca = f
		cb = p
		goto s
	}
	G = 0
	goto h
bc:
	fw = b1 + 1
	fx = e9
	goto T
ba:
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	b2 = E + fb
	fe = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	ff = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	aQ = 32
bT:
	aR = aQ << 1
	if aQ < D<<1 {
		aQ = aR
		goto bT
	}
	b3 = aQ + -1
	if fe != 0 {
		fm = fe
		goto bU
	}
	if uint32(aR) < 8193 {
		goto bV
	}
	mN = Fn10019(m, aR, 0)
	a = m.M
	aj = mN
v:
	fh = 2147483647
	if uint32(aj) < uint32(fh) {
		goto bW
	}
	aT = fh
bX:
	if D < 1 {
		goto bY
	}
	b5 = 0
bZ:
	mT = *(*int32)(unsafe.Add(a, uint32(E+ff+8+b5*12)))
	fi = mT
b0:
	fj = fi & b3
	fk = 1
	fl = E + aT + fj<<(uint(fk)%32)
	mU = int32(*(*uint16)(unsafe.Add(a, uint32(fl))))
	if mU != 0 {
		fi = fj + fk
		goto b0
	}
	b6 = b5 + 1
	*(*uint16)(unsafe.Add(a, uint32(fl))) = uint16(b6)
	if b6 < D {
		b5 = b6
		goto bZ
	}
bY:
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = aT
	fm = aT
bU:
	fn = E + fm
	fo = f & b3
	fp = int32(*(*uint16)(unsafe.Add(a, uint32(fn+fo<<1))))
	if fp == 0 {
		goto U
	}
	fq = fp
	fr = fo
b1:
	fs = fq & 65535
	mV = *(*int32)(unsafe.Add(a, uint32(E+ff+-4+fs*12)))
	if mV == f {
		goto b2
	}
	ft = 1
	fu = (fr + ft) & b3
	fv = int32(*(*uint16)(unsafe.Add(a, uint32(fn+fu<<(uint(ft)%32)))))
	if fv == 0 {
		goto U
	}
	fq = fv
	fr = fu
	goto b1
V:
	if b7 == 0 {
		G = e8
		goto h
	}
	mW = *(*int32)(unsafe.Add(a, _consts[40]))
	fw = b7
	fx = mW
	goto T
bV:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aR)>>3))+uint32(_consts[41]))))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(fg<<1)+uint32(_consts[19]))))
	b4 = fg * 12
	F = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[20])))
	mO = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[21])))
	if uint32(mO) <= uint32(F) {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[20]))) = F + aS
	mP = 0
	mQ = *(*int32)(unsafe.Add(a, _consts[22]))
	mR = 254
	*(*uint8)(unsafe.Add(a, uint32(mQ+int32(uint32(F)>>4)))) = uint8(mR)
	if aS == mP {
		aj = F
		goto v
	}
	base.MemoryFill(m, E+F, int32(0), aS)
	aj = F
	goto v
b3:
	mS = Fn10019(m, aS, 0)
	a = m.M
	aj = mS
	goto v
bW:
	aT = aj
	goto bX
U:
	b7 = 0
	goto V
b2:
	b7 = fs
	goto V
t:
	b9 = v + aU
	m6 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if uint32(m6) <= uint32(n) {
		goto W
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	if uint32(m7) <= uint32(n) {
		goto W
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	jG = *(*int64)(unsafe.Add(a, uint32(v+m8+n<<3)))
	if jG != 0 {
		goto b4
	}
W:
	jH = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = jI
	Fn9344(m, b+1648, b+896)
	a = m.M
	m9 = m.ExcPending
	if m9 != 0 {
		goto a
	}
	pm = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	if base.F64_eq(pm, float64(0)) == 0 {
		jJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jJ
		jK = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = jK
		goto b
	}
b4:
	fA = 2147483647
	if uint32(aU) < uint32(fA) {
		goto b5
	}
	o = fA
b6:
	fB = n + 1
	fC = Fn10111(m, o, fB)
	a = m.M
	fD = 2147483647
	if uint32(fC) < uint32(fD) {
		goto b7
	}
	fE = fD
b8:
	fF = v + o
	na = *(*int32)(unsafe.Add(a, uint32(fF)))
	if n < na {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(fF))) = fB
b9:
	fG = fE + n<<3
	dz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	fH = base.I32_wrap_i64(dz)
	if fH != 1 {
		goto w
	}
	if dz == 1 {
		fI = l3
		goto ca
	}
	jL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = jM
	Fn9067(m, b+1648, b+880)
	a = m.M
	nb = m.ExcPending
	if nb != 0 {
		goto a
	}
	fI = b + 1648
ca:
	dA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dA
	dB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = dB
	pn = *(*float64)(unsafe.Add(a, uint32(fI)))
	jN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = jO
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dB
	nc = Fn10154(m, b+864, b+848)
	a = m.M
	if nc == 0 {
		goto w
	}
	if base.F64_ne(base.F64_div(float64(1), pn), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(v+fG))) = -2243003720663040
X:
	jU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jV
	goto b
b5:
	o = aU
	goto b6
b7:
	fE = fC
	goto b8
w:
	jP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = jQ
	aV = b + 832
	dC = *(*int64)(unsafe.Add(a, uint32(aV)+8))
	dD = dC + -1
	if 3 < uint64(dD) {
		goto Y
	}
	switch base.I32_wrap_i64(dD) {
	default:
	case 1, 2:
		goto Y
	case 3:
		goto cb
	}
	dE = *(*int64)(unsafe.Add(a, uint32(aV)))
	if 18444492273895866367 < uint64(dE) {
		goto cc
	}
	dF = dE
cd:
	bw = dF
Z:
	*(*int64)(unsafe.Add(a, uint32(v+fG))) = bw
	if uint32(fH) < 3 {
		goto X
	}
	if o == 0 {
		goto p
	}
	nd = 0
	fJ = *(*int32)(unsafe.Add(a, _consts[42]))
	if fJ == nd {
		goto p
	}
	if uint32(o) < uint32(fJ) {
		goto ce
	}
	ne = *(*int32)(unsafe.Add(a, _consts[43]))
	fK = int32(uint32(o) >> 5)
	fL = ne + fK&134217472 + fK&224
	jS = *(*int64)(unsafe.Add(a, uint32(fL)))
	jT = *(*int64)(unsafe.Add(a, uint32(fL)+16))
	if jS&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(o)>>4)))%64))&(jT^-1) == 0 {
		goto cf
	}
ce:
	nf = *(*int32)(unsafe.Add(a, _consts[44]))
	ng = 1
	*(*uint8)(unsafe.Add(a, uint32(nf+int32(uint32(o)>>9)))) = uint8(ng)
cf:
	nh = *(*int32)(unsafe.Add(a, _consts[22]))
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(nh+int32(uint32(o)>>4)))))
	if fM == 72 {
		goto p
	}
	if fM == 246 {
		goto p
	}
	Fn10053(m, o, 72)
	a = m.M
p:
	goto X
aa:
	bw = dC<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(ia)) | -2251799813685248
	goto Z
Y:
	po = *(*float64)(unsafe.Add(a, uint32(aV)))
	ia = po
	goto aa
cb:
	bo = *(*float64)(unsafe.Add(a, uint32(aV)))
	if base.F64_ge(bo, float64(0)) == 0 {
		goto cg
	}
	if base.F64_lt(bo, float64(4.294967296e+09)) != 0 {
		ia = bo
		goto aa
	}
cg:
	jR = Fn9997(m, bo)
	a = m.M
	bw = jR
	goto Z
cc:
	dF = 9221120237041090560
	goto cd
ab:
	lO = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = lO
	lP = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = lP
	cV = *(*int32)(unsafe.Add(a, _consts[0]))
	pC = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	w = base.I32_trunc_sat_f64_u(pC)
	hY = cV + w
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+12))
	bD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ij = *(*float64)(unsafe.Add(a, uint32(l3)))
	o6 = int32(*(*uint16)(unsafe.Add(a, uint32(hY)+6)))
	if o6 != 0 {
		goto ch
	}
	h0 = cV + hZ + ax*20
	*(*uint8)(unsafe.Add(a, uint32(h0)+17)) = uint8(bD)
	*(*float64)(unsafe.Add(a, uint32(h0)+8)) = ij
ci:
	if uint32(base.I32_wrap_i64(bD)) < 3 {
		goto n
	}
	if w == 0 {
		goto n
	}
	o7 = 0
	h3 = *(*int32)(unsafe.Add(a, _consts[42]))
	if h3 == o7 {
		goto n
	}
	if uint32(w) < uint32(h3) {
		goto cj
	}
	o8 = *(*int32)(unsafe.Add(a, _consts[43]))
	h4 = int32(uint32(w) >> 5)
	h5 = o8 + h4&134217472 + h4&224
	lQ = *(*int64)(unsafe.Add(a, uint32(h5)))
	lR = *(*int64)(unsafe.Add(a, uint32(h5)+16))
	if lQ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(w)>>4)))%64))&(lR^-1) == 0 {
		goto ck
	}
cj:
	o9 = *(*int32)(unsafe.Add(a, _consts[44]))
	pa = 1
	*(*uint8)(unsafe.Add(a, uint32(o9+int32(uint32(w)>>9)))) = uint8(pa)
ck:
	pb = *(*int32)(unsafe.Add(a, _consts[22]))
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(pb+int32(uint32(w)>>4)))))
	if h6 == 7 {
		goto n
	}
	if h6 == 246 {
		goto n
	}
	Fn10053(m, w, 7)
	a = m.M
n:
	lS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lT
	goto b
g:
	lB = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = lB
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dZ
	hX = base.I32_wrap_i64(dZ)
	if hX == 7 {
		goto ac
	}
	if hX != 33 {
		goto cl
	}
	lC = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = lC
	lD = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = lD
	Fn8776(m, b+1648, b+176)
	a = m.M
	oY = m.ExcPending
	if oY != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	if 1 < uint64(d0+-1) {
		goto cm
	}
	ig = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	ih = float64(0)
	cU = base.F64_gt(ig, ih) | base.F64_lt(ig, ih) ^ 1
ad:
	ii = base.F64_convert_i32_u(cU)
cn:
	if base.F64_eq(ii, float64(0)) != 0 {
		goto ae
	}
	lI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lI
	lJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lJ
	goto b
q:
	kw = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = kx
	n5 = *(*int32)(unsafe.Add(a, _consts[40]))
	pu = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	gM = g + base.I32_trunc_sat_f64_u(pu)
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(gM)+6)))
	if cw != 0 {
		goto co
	}
	gN = gM + 12
cp:
	n6 = *(*int32)(unsafe.Add(a, uint32(gN)))
	aq = a8 + -1
	if cw != 0 {
		goto cq
	}
	gO = 20
cr:
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(g+n6+aq*gO+16))))
	if gP&1 == 0 {
		goto cs
	}
	pv = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	gQ = g + base.I32_trunc_sat_f64_u(pv)
	n7 = *(*int32)(unsafe.Add(a, uint32(gQ)+12))
	n8 = int32(*(*uint16)(unsafe.Add(a, uint32(gQ)+6)))
	if n8 != 0 {
		goto ct
	}
	gR = aq*20 + 8
cu:
	gS = *(*int32)(unsafe.Add(a, uint32(g+gR+n7)+4))
	if gS != 0 {
		goto cv
	}
	ky = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kz
	goto b
cw:
	a8 = cm + 1
	goto q
af:
	if cv != 0 {
		a8 = cv
		goto q
	}
	goto d
ag:
	if base.F64_lt(V, float64(0)) != 0 {
		goto cx
	}
	gE = 2147483647
cy:
	if base.F64_ne(V, V) != 0 {
		goto cz
	}
	gF = gE
cA:
	cv = gF
	goto af
aV:
	if H == 0 {
		goto cB
	}
	gb = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	if gb == 0 {
		goto d
	}
	nA = 0
	nB = *(*int32)(unsafe.Add(a, _consts[40]))
	nC = *(*int32)(unsafe.Add(a, uint32(g+nB+aW*24)+8))
	a2 = nC + g + 17
	cm = nA
cC:
	nD = *(*int32)(unsafe.Add(a, uint32(a2+-5)))
	if nD != base.I32_trunc_sat_f64_u(h) {
		goto cD
	}
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if nE&255 == 5 {
		goto cw
	}
cD:
	gc = cm + 1
	if gb != gc {
		a2 = a2 + 12
		cm = gc
		goto cC
	}
	goto d
j:
	if J == 0 {
		goto d
	}
	nz = *(*int32)(unsafe.Add(a, uint32(I)+12))
	V = base.F64_add(base.F64_div(base.F64_convert_i32_s(J-nz), float64(20)), float64(1))
	if base.F64_gt(V, float64(-2.147483649e+09)) == 0 {
		goto ag
	}
	if base.F64_lt(V, float64(2.147483648e+09)) == 0 {
		goto ag
	}
	cv = base.I32_trunc_sat_f64_s(V)
	goto af
aW:
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if fT&8 != 0 {
		goto cE
	}
	if cc < 1 {
		goto d
	}
	am = al
cF:
	cd = g + am
	nl = *(*int32)(unsafe.Add(a, uint32(cd)))
	if nl != c {
		goto cG
	}
	fU = *(*int32)(unsafe.Add(a, uint32(cd+4)))
	if fU == base.I32_trunc_sat_f64_u(h) {
		J = am
		goto j
	}
	dG = int64(*(*uint8)(unsafe.Add(a, uint32(cd+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_s(fU)
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dG
	jW = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = jX
	nm = Fn10130(m, b+736, b+720)
	a = m.M
	if nm != 0 {
		J = am
		goto j
	}
cG:
	fV = am + 20
	if fV < fN {
		am = fV
		goto cF
	}
	goto d
aX:
	fQ = fO
	goto aY
cE:
	if fT&32 == 0 {
		goto cH
	}
	jY = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = jZ
	fW = b + 1648
	nn = 0
	fX = *(*int32)(unsafe.Add(a, _consts[0]))
	pp = *(*float64)(unsafe.Add(a, uint32(b+784)))
	aY = fX + base.I32_trunc_sat_f64_u(pp)
	no = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	ce = fX + no
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+19)))
	aZ = cf & 31
	fY = *(*int32)(unsafe.Add(a, uint32(aY)))
	fZ = int32(1) << (uint(cf) % 32)
	if fZ < 16 {
		a0 = nn
		goto ah
	}
	if 15 < uint32(aZ) {
		goto cI
	}
	az = base.F64_convert_i32_u(int32(5) << (uint(aZ) % 32))
cJ:
	if base.F64_gt(az, float64(-2.147483649e+09)) == 0 {
		goto ai
	}
	if base.F64_lt(az, float64(2.147483648e+09)) == 0 {
		goto ai
	}
	a0 = base.I32_trunc_sat_f64_s(az)
ah:
	cg = int32(int64(ce) + int64(int32(20)<<(uint(cf)%32)))
	if a0 == 0 {
		goto cK
	}
	base.MemoryFill(m, cg, int32(0), a0)
cK:
	if fY < 1 {
		goto cL
	}
	a1 = 0
cM:
	nq = *(*int32)(unsafe.Add(a, uint32(ce+a1*20)))
	f0 = nq
cN:
	an = f0 & int32(int64(int32(2)<<(uint(aZ)%32))+int64(int32(-1)))
	if fZ < 32769 {
		goto cO
	}
	f1 = 2
	f2 = cg + int32(uint32(an)>>(uint(f1)%32))*20 + an<<(uint(f1)%32)&12
	nr = *(*int32)(unsafe.Add(a, uint32(f2)))
	if nr != 0 {
		goto aj
	}
	f3 = a1 + 1
	*(*int32)(unsafe.Add(a, uint32(f2))) = f3
	ch = f3
cP:
	if ch != fY {
		a1 = ch
		goto cM
	}
cL:
	dH = 0
	*(*int64)(unsafe.Add(a, uint32(fW))) = dH
	*(*int64)(unsafe.Add(a, uint32(fW)+8)) = dH
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+4)))
	nu = nt & 223
	*(*uint8)(unsafe.Add(a, uint32(aY)+4)) = uint8(nu)
cH:
	f6 = g + al
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(f6)+19)))
	f7 = int32(int64(f6) + int64(int32(20)<<(uint(ci)%32)))
	f8 = c
cQ:
	ao = f8 & int32(int64(int32(2)<<(uint(ci)%32))+int64(int32(-1)))
	if int32(1)<<(uint(ci)%32) < 32769 {
		goto cR
	}
	f9 = 2
	nv = *(*int32)(unsafe.Add(a, uint32(f7+int32(uint32(ao)>>(uint(f9)%32))*20+ao<<(uint(f9)%32)&12)))
	cj = nv
cS:
	if cj == 0 {
		goto d
	}
	ck = al + -20 + cj*20
	cl = g + ck
	nx = *(*int32)(unsafe.Add(a, uint32(cl)))
	if nx != c {
		goto cT
	}
	ga = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	if ga == base.I32_trunc_sat_f64_u(h) {
		J = ck
		goto j
	}
	dI = int64(*(*uint8)(unsafe.Add(a, uint32(cl)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_s(ga)
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dI
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = j1
	ny = Fn10130(m, b+768, b+752)
	a = m.M
	if ny != 0 {
		J = ck
		goto j
	}
cT:
	f8 = ao + 1
	goto cQ
ai:
	np = Fn10005(m, az)
	a = m.M
	a0 = np
	goto ah
cI:
	az = base.F64_convert_i32_s(int32(10) << (uint(aZ) % 32))
	goto cJ
cU:
	f5 = a1 + 1
	*(*uint16)(unsafe.Add(a, uint32(f4))) = uint16(f5)
	ch = f5
	goto cP
aj:
	f0 = an + 1
	goto cN
cO:
	f4 = cg + an>>3*20 + an<<1&14
	ns = int32(*(*uint16)(unsafe.Add(a, uint32(f4))))
	if ns == 0 {
		goto cU
	}
	goto aj
cR:
	nw = int32(*(*uint16)(unsafe.Add(a, uint32(f7+ao>>3*20+ao<<1&14))))
	cj = nw
	goto cS
cB:
	if aW == 1 {
		goto d
	}
	gd = *(*int32)(unsafe.Add(a, _consts[40]))
	ge = aW * 24
	gf = gd + ge
	gg = g + gf
	K = int32(*(*uint16)(unsafe.Add(a, uint32(gg)+6)))
	if 11 < uint32(K) {
		goto cV
	}
	if K == 0 {
		goto d
	}
	nF = *(*int32)(unsafe.Add(a, uint32(gg)+8))
	cn = g + nF + 8
	co = 0
cW:
	nG = *(*int32)(unsafe.Add(a, uint32(cn)))
	if nG == c {
		goto cX
	}
	gh = co + 1
	if K != gh {
		cn = cn + 12
		co = gh
		goto cW
	}
	goto d
ak:
	nR = *(*int32)(unsafe.Add(a, uint32(g+gB+ge)+8))
	gC = g + nR + a7*12
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	if gD == base.I32_trunc_sat_f64_u(h) {
		a8 = a7
		goto q
	}
	dJ = int64(*(*uint8)(unsafe.Add(a, uint32(gC+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_s(gD)
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dJ
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = j3
	nS = Fn10130(m, b+816, b+800)
	a = m.M
	if nS == 0 {
		goto d
	}
	a8 = a7
	goto q
cX:
	a7 = co + 1
	gB = gd
	goto ak
cV:
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	cp = L + gf
	gi = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	gj = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	a3 = 32
cY:
	a4 = a3 << 1
	if a3 < K<<1 {
		a3 = a4
		goto cY
	}
	cq = a3 + -1
	if gi != 0 {
		gr = gi
		goto cZ
	}
	if uint32(a4) < 8193 {
		goto c0
	}
	nH = Fn10019(m, a4, 0)
	a = m.M
	ap = nH
x:
	gl = 2147483647
	if uint32(ap) < uint32(gl) {
		goto c1
	}
	a6 = gl
c2:
	if K < 1 {
		goto c3
	}
	cs = 0
c4:
	nN = *(*int32)(unsafe.Add(a, uint32(L+gj+8+cs*12)))
	gm = nN
c5:
	gn = gm & cq
	gp = 1
	gq = L + a6 + gn<<(uint(gp)%32)
	nO = int32(*(*uint16)(unsafe.Add(a, uint32(gq))))
	if nO != 0 {
		gm = gn + gp
		goto c5
	}
	ct = cs + 1
	*(*uint16)(unsafe.Add(a, uint32(gq))) = uint16(ct)
	if ct < K {
		cs = ct
		goto c4
	}
c3:
	*(*int32)(unsafe.Add(a, uint32(cp)+12)) = a6
	gr = a6
cZ:
	gs = L + gr
	gt = c & cq
	gu = int32(*(*uint16)(unsafe.Add(a, uint32(gs+gt<<1))))
	if gu == 0 {
		goto al
	}
	gv = gu
	gw = gt
c6:
	gx = gv & 65535
	nP = *(*int32)(unsafe.Add(a, uint32(L+gj+-4+gx*12)))
	if nP == c {
		goto c7
	}
	gy = 1
	gz = (gw + gy) & cq
	gA = int32(*(*uint16)(unsafe.Add(a, uint32(gs+gz<<(uint(gy)%32)))))
	if gA == 0 {
		goto al
	}
	gv = gA
	gw = gz
	goto c6
am:
	if cu == 0 {
		goto d
	}
	nQ = *(*int32)(unsafe.Add(a, _consts[40]))
	a7 = cu
	gB = nQ
	goto ak
c0:
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a4)>>3))+uint32(_consts[41]))))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(gk<<1)+uint32(_consts[19]))))
	cr = gk * 12
	N = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[20])))
	nI = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[21])))
	if uint32(nI) <= uint32(N) {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[20]))) = N + a5
	nJ = 0
	nK = *(*int32)(unsafe.Add(a, _consts[22]))
	nL = 254
	*(*uint8)(unsafe.Add(a, uint32(nK+int32(uint32(N)>>4)))) = uint8(nL)
	if a5 == nJ {
		ap = N
		goto x
	}
	base.MemoryFill(m, L+N, int32(0), a5)
	ap = N
	goto x
c8:
	nM = Fn10019(m, a5, 0)
	a = m.M
	ap = nM
	goto x
c1:
	a6 = ap
	goto c2
al:
	cu = 0
	goto am
c7:
	cu = gx
	goto am
cx:
	gE = -2147483648
	goto cy
cz:
	gF = 0
	goto cA
a1:
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dM
	kc = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = kc
	gI = base.I32_wrap_i64(dM)
	if gI == 7 {
		goto an
	}
	if gI != 33 {
		goto c9
	}
	kd = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ke
	Fn9297(m, b+1632, b+656)
	a = m.M
	nY = m.ExcPending
	if nY != 0 {
		goto a
	}
	kf = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	pr = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	by = kf
	ib = pr
da:
	if base.I32_wrap_i64(by) == 0 {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = by
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = ib
db:
	kj = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = kk
	goto a3
I:
	nW = *(*int32)(unsafe.Add(a, _consts[0]))
	pq = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	gH = nW + base.I32_trunc_sat_f64_u(pq)
	j9 = int64(*(*uint8)(unsafe.Add(a, uint32(gH)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = j9
	nX = *(*int32)(unsafe.Add(a, uint32(gH)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_s(nX)
	goto J
a2:
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = j8
	Fn9295(m, b+1648, b+608)
	a = m.M
	nU = m.ExcPending
	if nU != 0 {
		goto a
	}
	nV = *(*int32)(unsafe.Add(a, uint32(b)+1656))
	if nV == 7 {
		goto I
	}
	dL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dL
	goto J
ao:
	Fn9435(m, b+1648, t)
	a = m.M
	n3 = m.ExcPending
	if n3 != 0 {
		goto a
	}
	goto db
an:
	n1 = *(*int32)(unsafe.Add(a, _consts[0]))
	ps = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	gJ = n1 + base.I32_trunc_sat_f64_u(ps)
	ki = int64(*(*uint8)(unsafe.Add(a, uint32(gJ)+5)))
	n2 = *(*int32)(unsafe.Add(a, uint32(gJ)+8))
	by = ki
	ib = base.F64_convert_i32_s(n2)
	goto da
c9:
	kg = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = kh
	Fn9295(m, b+1648, b+640)
	a = m.M
	nZ = m.ExcPending
	if nZ != 0 {
		goto a
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(b)+1656))
	if n0 != 7 {
		goto ao
	}
	goto an
a4:
	dN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dN
	dO = 4658270127073001472
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = dO
	ko = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = kp
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dN
	gK = Fn10130(m, b+592, b+576)
	a = m.M
	aC = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	if base.I32_wrap_i64(aC) != 7 {
		goto dc
	}
	pt = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	if base.I32_trunc_sat_f64_u(pt) == 0 {
		aa = aC
		goto K
	}
	if gK == 0 {
		aa = aC
		goto K
	}
dd:
	gL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gL < 6 {
		goto ap
	}
	if gL&-129 == 67 {
		goto ap
	}
	kq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = kt
	Fn9299(m, b+1648, b+560, b+544)
	a = m.M
	n4 = m.ExcPending
	if n4 != 0 {
		goto a
	}
ap:
	ku = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kv
	goto b
dc:
	if gK == 0 {
		bz = aC
		goto a5
	}
	goto dd
cs:
	if gP&8 != 0 {
		ax = aq
		goto ab
	}
	kH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kI
	goto b
co:
	gN = g + n5 + cw*24 + 8
	goto cp
cq:
	gO = 12
	goto cr
ct:
	gR = aq<<3 + aq&-8 + 8
	goto cu
cv:
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(gS)
	dP = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dP
	kA = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = kE
	Fn9870(m, b+1648, b+704, b+688, b+672)
	a = m.M
	n9 = m.ExcPending
	if n9 != 0 {
		goto a
	}
	kF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kG
	goto b
L:
	O = base.I32_trunc_sat_f64_u(h)
	gU = 2147483647
	if uint32(O) < uint32(gU) {
		goto de
	}
	gV = gU
df:
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	dR = dQ
	c2 = id
dg:
	cx = base.I32_trunc_sat_f64_u(c2)
	if cx == 0 {
		goto c
	}
	s = *(*int64)(unsafe.Add(a, uint32(ak)))
	P = d + cx
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(P)+6)))
	if a9 != 0 {
		goto dh
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = dR
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = c2
	oc = *(*int32)(unsafe.Add(a, uint32(P)))
	cy = oc * 20
	ar = *(*int32)(unsafe.Add(a, uint32(P)+12))
	gW = cy + ar
	if base.I32_wrap_i64(s) != 5 {
		goto di
	}
	if cy < 1 {
		goto c
	}
	ba = ar
dj:
	gX = d + ba
	od = *(*int32)(unsafe.Add(a, uint32(gX+4)))
	if od != gV {
		goto dk
	}
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(gX+18))))
	if oe&255 == 5 {
		Q = ba
		goto o
	}
dk:
	gY = ba + 20
	if gY < gW {
		ba = gY
		goto dj
	}
c:
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dW
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = k4
	hL = base.I32_wrap_i64(dW)
	if hL == 7 {
		goto aq
	}
	if hL != 33 {
		goto dl
	}
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = k6
	Fn9297(m, b+1632, b+288)
	a = m.M
	oN = m.ExcPending
	if oN != 0 {
		goto a
	}
ar:
	la = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = la
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bA
	hN = base.I32_wrap_i64(bA)
	if hN == 7 {
		bC = bA
		goto as
	}
	if hN != 33 {
		goto dm
	}
	lb = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = li
	Fn9298(m, b+1648, b+256, b+240, b+224, b+208)
	a = m.M
	oR = m.ExcPending
	if oR != 0 {
		goto a
	}
	lj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lk
	goto b
a7:
	kT = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = kU
	Fn9295(m, b+1536, b+464)
	a = m.M
	ob = m.ExcPending
	if ob != 0 {
		goto a
	}
	kV = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	pw = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	dQ = kV
	id = pw
	goto L
de:
	gV = O
	goto df
at:
	lo = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = lo
	lp = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = lp
	oT = *(*int32)(unsafe.Add(a, _consts[40]))
	pz = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	hQ = d + base.I32_trunc_sat_f64_u(pz)
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(hQ)+6)))
	if cT != 0 {
		goto dn
	}
	hR = hQ + 12
do:
	oU = *(*int32)(unsafe.Add(a, uint32(hR)))
	if cT != 0 {
		goto dp
	}
	hS = 20
dq:
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(d+oU+aw*hS+16))))
	if hT&1 == 0 {
		goto dr
	}
	pA = *(*float64)(unsafe.Add(a, uint32(b)+1600))
	hU = d + base.I32_trunc_sat_f64_u(pA)
	oV = *(*int32)(unsafe.Add(a, uint32(hU)+12))
	oW = int32(*(*uint16)(unsafe.Add(a, uint32(hU)+6)))
	if oW != 0 {
		goto ds
	}
	hV = aw*20 + 8
dt:
	hW = *(*int32)(unsafe.Add(a, uint32(d+hV+oV)+4))
	if hW != 0 {
		goto du
	}
	lq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lq
	lr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lr
	goto b
y:
	aw = cS + -1
	goto at
au:
	if cR != 0 {
		cS = cR
		goto y
	}
	goto c
av:
	if base.F64_lt(W, float64(0)) != 0 {
		goto dv
	}
	hJ = 2147483647
dw:
	if base.F64_ne(W, W) != 0 {
		goto dx
	}
	hK = hJ
dy:
	cR = hK
	goto au
dh:
	if base.I32_wrap_i64(s) != 5 {
		goto dz
	}
	hh = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	if hh == 0 {
		goto c
	}
	ou = 0
	ov = *(*int32)(unsafe.Add(a, _consts[40]))
	ow = *(*int32)(unsafe.Add(a, uint32(d+ov+a9*24)+8))
	bf = d + 17 + ow
	cI = ou
dA:
	ox = *(*int32)(unsafe.Add(a, uint32(bf+-5)))
	if ox != O {
		goto dB
	}
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if oy&255 == 5 {
		aw = cI
		goto at
	}
dB:
	hi = cI + 1
	if hh != hi {
		bf = bf + 12
		cI = hi
		goto dA
	}
	goto c
o:
	if Q == 0 {
		goto c
	}
	ot = *(*int32)(unsafe.Add(a, uint32(P)+12))
	W = base.F64_add(base.F64_div(base.F64_convert_i32_s(Q-ot), float64(20)), float64(1))
	if base.F64_gt(W, float64(-2.147483649e+09)) == 0 {
		goto av
	}
	if base.F64_lt(W, float64(2.147483648e+09)) == 0 {
		goto av
	}
	cR = base.I32_trunc_sat_f64_s(W)
	goto au
di:
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	if gZ&8 != 0 {
		goto dC
	}
	if cy < 1 {
		goto c
	}
	as = ar
dD:
	cz = d + as
	of = *(*int32)(unsafe.Add(a, uint32(cz)))
	if of != c {
		goto dE
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(cz+4)))
	if g0 == O {
		Q = as
		goto o
	}
	dS = int64(*(*uint8)(unsafe.Add(a, uint32(cz+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_s(g0)
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dS
	kW = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = kX
	og = Fn10130(m, b+368, b+352)
	a = m.M
	if og != 0 {
		Q = as
		goto o
	}
dE:
	g1 = as + 20
	if g1 < gW {
		as = g1
		goto dD
	}
	goto c
dC:
	if gZ&32 == 0 {
		goto dF
	}
	kY = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = kZ
	g2 = b + 1648
	oh = 0
	g3 = *(*int32)(unsafe.Add(a, _consts[0]))
	px = *(*float64)(unsafe.Add(a, uint32(b+416)))
	bb = g3 + base.I32_trunc_sat_f64_u(px)
	oi = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	cA = g3 + oi
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+19)))
	bc = cB & 31
	g4 = *(*int32)(unsafe.Add(a, uint32(bb)))
	g5 = int32(1) << (uint(cB) % 32)
	if g5 < 16 {
		bd = oh
		goto aw
	}
	if 15 < uint32(bc) {
		goto dG
	}
	aA = base.F64_convert_i32_u(int32(5) << (uint(bc) % 32))
dH:
	if base.F64_gt(aA, float64(-2.147483649e+09)) == 0 {
		goto ax
	}
	if base.F64_lt(aA, float64(2.147483648e+09)) == 0 {
		goto ax
	}
	bd = base.I32_trunc_sat_f64_s(aA)
aw:
	cC = int32(int64(cA) + int64(int32(20)<<(uint(cB)%32)))
	if bd == 0 {
		goto dI
	}
	base.MemoryFill(m, cC, int32(0), bd)
dI:
	if g4 < 1 {
		goto dJ
	}
	be = 0
dK:
	ok = *(*int32)(unsafe.Add(a, uint32(cA+be*20)))
	g6 = ok
dL:
	at = g6 & int32(int64(int32(2)<<(uint(bc)%32))+int64(int32(-1)))
	if g5 < 32769 {
		goto dM
	}
	g7 = 2
	g8 = cC + int32(uint32(at)>>(uint(g7)%32))*20 + at<<(uint(g7)%32)&12
	ol = *(*int32)(unsafe.Add(a, uint32(g8)))
	if ol != 0 {
		goto ay
	}
	g9 = be + 1
	*(*int32)(unsafe.Add(a, uint32(g8))) = g9
	cD = g9
dN:
	if cD != g4 {
		be = cD
		goto dK
	}
dJ:
	dT = 0
	*(*int64)(unsafe.Add(a, uint32(g2))) = dT
	*(*int64)(unsafe.Add(a, uint32(g2)+8)) = dT
	on = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+4)))
	oo = on & 223
	*(*uint8)(unsafe.Add(a, uint32(bb)+4)) = uint8(oo)
dF:
	hc = d + ar
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(hc)+19)))
	hd = int32(int64(hc) + int64(int32(20)<<(uint(cE)%32)))
	he = c
dO:
	au = he & int32(int64(int32(2)<<(uint(cE)%32))+int64(int32(-1)))
	if int32(1)<<(uint(cE)%32) < 32769 {
		goto dP
	}
	hf = 2
	op = *(*int32)(unsafe.Add(a, uint32(hd+int32(uint32(au)>>(uint(hf)%32))*20+au<<(uint(hf)%32)&12)))
	cF = op
dQ:
	if cF == 0 {
		goto c
	}
	cG = ar + -20 + cF*20
	cH = d + cG
	or = *(*int32)(unsafe.Add(a, uint32(cH)))
	if or != c {
		goto dR
	}
	hg = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	if hg == O {
		Q = cG
		goto o
	}
	dU = int64(*(*uint8)(unsafe.Add(a, uint32(cH)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_s(hg)
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dU
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = k1
	os = Fn10130(m, b+400, b+384)
	a = m.M
	if os != 0 {
		Q = cG
		goto o
	}
dR:
	he = au + 1
	goto dO
ax:
	oj = Fn10005(m, aA)
	a = m.M
	bd = oj
	goto aw
dG:
	aA = base.F64_convert_i32_s(int32(10) << (uint(bc) % 32))
	goto dH
dS:
	hb = be + 1
	*(*uint16)(unsafe.Add(a, uint32(ha))) = uint16(hb)
	cD = hb
	goto dN
ay:
	g6 = at + 1
	goto dL
dM:
	ha = cC + at>>3*20 + at<<1&14
	om = int32(*(*uint16)(unsafe.Add(a, uint32(ha))))
	if om == 0 {
		goto dS
	}
	goto ay
dP:
	oq = int32(*(*uint16)(unsafe.Add(a, uint32(hd+au>>3*20+au<<1&14))))
	cF = oq
	goto dQ
dz:
	if a9 == 1 {
		goto c
	}
	hj = *(*int32)(unsafe.Add(a, _consts[40]))
	hk = a9 * 24
	hl = hj + hk
	hm = d + hl
	R = int32(*(*uint16)(unsafe.Add(a, uint32(hm)+6)))
	if 11 < uint32(R) {
		goto dT
	}
	if R == 0 {
		goto c
	}
	oz = *(*int32)(unsafe.Add(a, uint32(hm)+8))
	cJ = d + oz + 8
	cK = 0
dU:
	oA = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if oA == c {
		goto dV
	}
	hn = cK + 1
	if R != hn {
		cJ = cJ + 12
		cK = hn
		goto dU
	}
	goto c
az:
	oL = *(*int32)(unsafe.Add(a, uint32(d+hG+hk)+8))
	hH = d + oL + bk*12
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	if hI == O {
		cS = bk
		goto y
	}
	dV = int64(*(*uint8)(unsafe.Add(a, uint32(hH+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_s(hI)
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dV
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dV
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = k3
	oM = Fn10130(m, b+448, b+432)
	a = m.M
	if oM == 0 {
		goto c
	}
	cS = bk
	goto y
dV:
	bk = cK + 1
	hG = hj
	goto az
dT:
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	cL = S + hl
	ho = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	hp = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	bg = 32
dW:
	bh = bg << 1
	if bg < R<<1 {
		bg = bh
		goto dW
	}
	cM = bg + -1
	if ho != 0 {
		hw = ho
		goto dX
	}
	if uint32(bh) < 8193 {
		goto dY
	}
	oB = Fn10019(m, bh, 0)
	a = m.M
	av = oB
z:
	hr = 2147483647
	if uint32(av) < uint32(hr) {
		goto dZ
	}
	bj = hr
d0:
	if R < 1 {
		goto d1
	}
	cO = 0
d2:
	oH = *(*int32)(unsafe.Add(a, uint32(S+hp+8+cO*12)))
	hs = oH
d3:
	ht = hs & cM
	hu = 1
	hv = S + bj + ht<<(uint(hu)%32)
	oI = int32(*(*uint16)(unsafe.Add(a, uint32(hv))))
	if oI != 0 {
		hs = ht + hu
		goto d3
	}
	cP = cO + 1
	*(*uint16)(unsafe.Add(a, uint32(hv))) = uint16(cP)
	if cP < R {
		cO = cP
		goto d2
	}
d1:
	*(*int32)(unsafe.Add(a, uint32(cL)+12)) = bj
	hw = bj
dX:
	hx = S + hw
	hy = c & cM
	hz = int32(*(*uint16)(unsafe.Add(a, uint32(hx+hy<<1))))
	if hz == 0 {
		goto aA
	}
	hA = hz
	hB = hy
d4:
	hC = hA & 65535
	oJ = *(*int32)(unsafe.Add(a, uint32(S+hp+-4+hC*12)))
	if oJ == c {
		goto d5
	}
	hD = 1
	hE = (hB + hD) & cM
	hF = int32(*(*uint16)(unsafe.Add(a, uint32(hx+hE<<(uint(hD)%32)))))
	if hF == 0 {
		goto aA
	}
	hA = hF
	hB = hE
	goto d4
aB:
	if cQ == 0 {
		goto c
	}
	oK = *(*int32)(unsafe.Add(a, _consts[40]))
	bk = cQ
	hG = oK
	goto az
dY:
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bh)>>3))+uint32(_consts[41]))))
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(hq<<1)+uint32(_consts[19]))))
	cN = hq * 12
	T = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[20])))
	oC = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[21])))
	if uint32(oC) <= uint32(T) {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[20]))) = T + bi
	oD = 0
	oE = *(*int32)(unsafe.Add(a, _consts[22]))
	oF = 254
	*(*uint8)(unsafe.Add(a, uint32(oE+int32(uint32(T)>>4)))) = uint8(oF)
	if bi == oD {
		av = T
		goto z
	}
	base.MemoryFill(m, S+T, int32(0), bi)
	av = T
	goto z
d6:
	oG = Fn10019(m, bi, 0)
	a = m.M
	av = oG
	goto z
dZ:
	bj = av
	goto d0
aA:
	cQ = 0
	goto aB
d5:
	cQ = hC
	goto aB
dv:
	hJ = -2147483648
	goto dw
dx:
	hK = 0
	goto dy
aq:
	py = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	hM = d + base.I32_trunc_sat_f64_u(py)
	k9 = int64(*(*uint8)(unsafe.Add(a, uint32(hM)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = k9
	oQ = *(*int32)(unsafe.Add(a, uint32(hM)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_convert_i32_s(oQ)
	goto ar
dl:
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = k8
	Fn9295(m, b+1648, b+272)
	a = m.M
	oO = m.ExcPending
	if oO != 0 {
		goto a
	}
	oP = *(*int32)(unsafe.Add(a, uint32(b)+1656))
	if oP == 7 {
		goto aq
	}
	dX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = dX
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = dX
	goto ar
as:
	ie = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	hO = base.I32_trunc_sat_f64_u(ie)
	if hO == cx {
		goto g
	}
	hP = 0
	if base.B2i32(bC == 7)&base.B2i32(hO == hP) == hP {
		dR = bC
		c2 = ie
		goto dg
	}
	goto g
dm:
	ll = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = lm
	Fn9295(m, b+1648, b+192)
	a = m.M
	oS = m.ExcPending
	if oS != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bB
	ln = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ln
	if bB == 0 {
		goto g
	}
	bC = bB
	goto as
dr:
	if hT&8 != 0 {
		goto g
	}
	lz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = lA
	goto b
dn:
	hR = d + oT + cT*24 + 8
	goto do
dp:
	hS = 12
	goto dq
ds:
	hV = aw<<3 + aw&-8 + 8
	goto dt
du:
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(hW)
	dY = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dY
	ls = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ls
	lt = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = lu
	lv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = lw
	Fn9870(m, b+1648, b+336, b+320, b+304)
	a = m.M
	oX = m.ExcPending
	if oX != 0 {
		goto a
	}
	lx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = lx
	ly = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ly
	goto b
ae:
	lK = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = lM
	lN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = lN
	o4 = Fn9137(m, b+128, b+112, c, 14)
	a = m.M
	o5 = m.ExcPending
	if o5 != 0 {
		goto a
	}
	ax = o4
	goto ab
ac:
	o2 = *(*int32)(unsafe.Add(a, _consts[0]))
	pB = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(o2+base.I32_trunc_sat_f64_u(pB))+4)))
	ii = base.F64_convert_i32_u(o3 & 1)
	goto cn
cl:
	lG = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = lG
	lH = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = lH
	Fn9295(m, b+1632, b+144)
	a = m.M
	o0 = m.ExcPending
	if o0 != 0 {
		goto a
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(b)+1640))
	if o1 != 7 {
		goto ae
	}
	goto ac
cm:
	if base.B2i32(d0 == 0) != 0 {
		cU = 1
		goto ad
	}
	lE = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = lF
	oZ = Fn10003(m, b+160)
	a = m.M
	cU = base.B2i32(oZ == 0)
	goto ad
ch:
	h1 = cV + hZ
	h2 = ax << 3
	*(*float64)(unsafe.Add(a, uint32(h1+h2+ax&-8+8))) = ij
	*(*uint8)(unsafe.Add(a, uint32(h1+ax+h2&-64))) = uint8(bD)
	goto ci
}

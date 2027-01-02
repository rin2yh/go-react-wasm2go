package p119

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p118"
	"unsafe"
)

func Fn1013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, e, l, n, f, g, c, h, b, o, i, p, q, r int32
	var d, s float64
	var j, t, u, v, w, x, y, z, A, B int64
	k = m.G0
	e = k - 2160
	m.G0 = e
	if 33030144 <= uint32(e+112) {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(l-(e+112)) < 131073 {
		goto a
	}
	Fn8678(m, e+112)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	g = f + l1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	d = *(*float64)(unsafe.Add(a, uint32(g)+8))
	h = 42
	Fn9120(m, e+96, h)
	a = m.M
	s = *(*float64)(unsafe.Add(a, uint32(e)+96))
	b = f + base.I32_trunc_sat_f64_u(s)
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = d
	o = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+21)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+22)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+89)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+90)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+91)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+92)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+93)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+94)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+95)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+160)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+161)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+162)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(b)+163)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+164)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+165)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+166)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+167)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+232)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+233)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+234)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+235)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(b)+236)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+237)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+238)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+239)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+304)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+305)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+306)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*uint8)(unsafe.Add(a, uint32(b)+307)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(b)+308)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(b)+309)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(b)+310)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(b)+311)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(b)+376)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(b)+377)) = uint8(c)
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(h)
	i = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[1])))
	if i != 0 {
		goto c
	}
	p = Fn10115(m, 314328)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e)+80)) = base.F64_convert_i32_u(p)
	j = 72
	*(*int64)(unsafe.Add(a, uint32(e)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = j
	t = *(*int64)(unsafe.Add(a, uint32(e)+96))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(e)+104))
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = u
	v = *(*int64)(unsafe.Add(a, uint32(e)+80))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = v
	Fn9394(m, e+64, e+48, 2225472, e+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto e
	}
	w = *(*int64)(unsafe.Add(a, uint32(e)+104))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(e)+96))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(e))) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = z
	Fn10004(m, l0, e+16, e)
	a = m.M
f:
	m.G0 = e + 2160
	return
b:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(i)
	goto d
e:
	A = *(*int64)(unsafe.Add(a, uint32(e)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(e)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	goto f
}
func Fn2089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var dP, b, dQ, dR, c, e, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1 int32
	var d2, d3, aO, i, d4, j, ab, d5, aP, aQ, aR, d6, d7, d8, d9, ea int32
	var aS, k, eb, l, ac, ec, aT, aU, aV, ed, ee, aW, n, ef, o, ad int32
	var eg, aX, aY, aZ, eh, ei, ej, ek, a0, p, el, q, ae, em, a1, a2 int32
	var a3, en, eo, a4, r, ep, s, af, eq, a5, a6, a7, er, es, a8, t int32
	var et, u, ag, eu, a9, ba, bb, ev, ew, ex, ey, bc, v, ez, w, ah int32
	var eA, bd, be, bf, eB, eC, bg, x, eD, y, ai, eE, bh, bi, bj, eF int32
	var eG, eH, bk, z, eI, A, aj, eJ, bl, bm, bn, eK, eL, eM, eN, eO int32
	var bo, B, eP, C, ak, eQ, bp, bq, br, eR, eS, bs, D, eT, E, al int32
	var eU, bt, bu, bv, eV, eW, bw, F, eX, G, am, eY, bx, by, bz, eZ int32
	var e0, e1, e2, e3, e4, e5, e6, bA, bB, bC, e7, bD, bE, bF, bG, h int32
	var e8, H, an, e9, bH, bI, bJ, bK, fa, bL, I, fb, J, ao, fc, bM int32
	var bN, bO, fd, fe, ff, bP, K, fg, L, ap, fh, bQ, bR, bS, fi, fj int32
	var fk, fl, fm, bT, N, fn, O, aq, fo, bU, bV, bW, fp, fq, bX, P int32
	var fr, Q, ar, fs, bY, bZ, b0, ft, fu, b1, R, fv, S, as, fw, b2 int32
	var b3, b4, fx, fy, b5, T, fz, U, at, fA, b6, b7, b8, fB, fC, fD int32
	var b9, V, fE, W, au, fF, ca, cb, cc, fG, fH, cd, X, fI, Y, av int32
	var fJ, ce, cf, cg, fK, fL, fM, fN, fO int32
	var d, ch, fP, fQ, fR, ci, fS, fT, cj, Z, fU, fV, fW, fX, fY, ck int64
	var fZ, f0, cl, f1, cm, f2, f3, f4, cn, f5, f6, f7, f8, co, cp, f9 int64
	var ga, gb, gc, gd, ge, cq, cr, cs, gf, gg, gh, gi, gj, gk, gl, gm int64
	var gn, gp, gq, gr, gs, gt, gu, gv, gw, ct, gx, gy, gz, gA, gB, gC int64
	var gD, gE, cu, cv, gF, gG, cw, cx, gH, gI, gJ, gK, gL, gM, cy, gN int64
	var gO, gP, gQ, gR, gS, gT, gU, aw, ax, cz, cA, gV, gW, gX, gY, gZ int64
	var g0, cB, cC, g1, g2, g3, g4, ay, g5, g6, g7, g8, g9, ha, hb, hc int64
	var hd, az, aA, cD, cE, he, hf, hg, hh, hi, hj, cF, cG, hk, hl, hm int64
	var hn, ho, hp, hq, hr, aB, aC, cH, cI, hs, ht, hu, hv, aD, hw, hx int64
	var hy, hz, hA, hB, hC, cJ, cK, hD, hE, hF, hG, hH, hI, hJ, hK, cL int64
	var cM, hL, hM, cN, cO, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, cP int64
	var cQ, hX, hY, cR, cS, hZ, h0, h1, h2, h3, h4, aE, h5, h6, h7, h8 int64
	var h9, ia, ib, cT, cU, ic, id, ie, ig, ih, ii, ij, ik, aF, aG, cV int64
	var cW, il, im, in, io, ip, iq, cX, cY, ir, is, cZ, c0, it, iu, c1 int64
	var iv, iw, ix, c2, c3, iy, iz, iA, iB, iC, iD, iE, iF, iG, aa, iH int64
	var iI, iJ, iK, iL, iM, iN, iO, iP, c4, c5, iQ, iR, c6, c7, iS, iT int64
	var iU, iV, iW, iX, iY, iZ, i0, i1, c8, c9, i2, i3, da, db, i4, i5 int64
	var i6, i7, i8, i9, aH, ja, jb, jc, jd, je, jf, jg, dc, dd, jh, ji int64
	var jj, jk, jl, jm, jn, jo, aI, aJ, de, df, jp, jq, jr, js, jt, ju int64
	var dg, dh, jv, jw, jx, jy, jz, jA, jB, jC, di, dj, jD, jE, dk, dl int64
	var jF, jG, jH, jI, jJ, jK, jL, jM, dm, dn, jN, jO, jP, jQ, jR, jS int64
	var jT, jU, do, dp, jV, jW, dq, dr, jX, jY, jZ, j0, j1, j2, ds int64
	var aK, j3, dt, du, j4, dv, dw, j5, dx, dy, j6, dz, dA, j7, j8, dB float64
	var dC, j9, ka, kb, kc, dD, dE, kd, ke, kf, kg, kh, ki, dF, dG, kj float64
	var kk, kl, km, kn, ko, dH, dI, kp, kq, kr, ks, kt, ku, kv, kw, f float64
	var dJ, aL, dK, g, dL, aM, dM, aN, kx, ky, kz, kA, kB, dN, dO, kC float64
	var kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN float64
	dP = m.G0
	b = dP - 4368
	m.G0 = b
	if 33030144 <= uint32(b+2288) {
		goto i
	}
	dQ = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(dQ-(b+2288)) < 131073 {
		goto i
	}
	Fn8678(m, b+2288)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
i:
	d = 0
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
	aK = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = 37
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	e = c + l1
	ch = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	j3 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = j3
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = d
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = fP
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = d
	fQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = fR
	Fn9870(m, b+2240, b+1968, b+1952, b+1936)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	if 1 < uint64(ci+-1) {
		goto P
	}
	dt = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	du = float64(0)
	if base.F64_gt(dt, du)|base.F64_lt(dt, du) != 1 {
		goto c
	}
j:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	if 1 < uint64(ck+-1) {
		goto Q
	}
	dv = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	dw = float64(0)
	if base.F64_gt(dv, dw)|base.F64_lt(dv, dw) == 1 {
		goto k
	}
b:
	gz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = gA
	aO = 0
	j7 = *(*float64)(unsafe.Add(a, uint32(l3)))
	gB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gB == 7 {
		goto R
	}
	i = aO
S:
	if i == 0 {
		j = aO
		goto T
	}
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = d4
T:
	if j == 0 {
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[3])))
	if int32(uint32(ab)>>16) != j {
		goto l
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	aP = c + d5
	aQ = ab & 65535
	aR = aQ << 3
	gC = int64(*(*uint8)(unsafe.Add(a, uint32(aP+aQ+aR&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = gC
	j8 = *(*float64)(unsafe.Add(a, uint32(aP+aR+ab&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = j8
U:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = cu
	gF = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gG
	Fn10157(m, b+4352, b+1552, 136208, 3958008)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = cx
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	gK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = gK
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = gJ
	Fn9870(m, b+4352, b+1536, b+1520, b+1504)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
m:
	gL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = gM
	Fn10157(m, b+2272, b+1488, 135424, 3958080)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	if 1 < uint64(cy+-1) {
		goto V
	}
	dB = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	dC = float64(0)
	if base.F64_gt(dB, dC)|base.F64_lt(dB, dC) == 1 {
		goto n
	}
d:
	g3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = g4
	Fn10157(m, b+4352, b+1344, 146256, 3958296)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = ay
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = g5
	if 1 < uint64(ay+-1) {
		goto W
	}
	dD = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	dE = float64(0)
	if base.F64_gt(dD, dE)|base.F64_lt(dD, dE) == 1 {
		goto o
	}
e:
	hm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = hn
	a8 = 0
	kh = *(*float64)(unsafe.Add(a, uint32(l3)))
	ho = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ho == 7 {
		goto X
	}
	t = a8
Y:
	if t == 0 {
		u = a8
		goto Z
	}
	et = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	u = et
Z:
	if u == 0 {
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+u<<2&28)+uint32(_consts[6])))
	if int32(uint32(ag)>>16) != u {
		goto p
	}
	eu = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	a9 = c + eu
	ba = ag & 65535
	bb = ba << 3
	hp = int64(*(*uint8)(unsafe.Add(a, uint32(a9+ba+bb&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = hp
	ki = *(*float64)(unsafe.Add(a, uint32(a9+bb+ag&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ki
aa:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = aB
	cH = 4683246083453747200
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = cH
	cI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aC
	hs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ht
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cH
	Fn9870(m, b+4352, b+1184, b+1168, b+1152)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	hu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = hv
	Fn10157(m, b+4352, b+1136, 111736, 3958584)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aD
	hw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = hw
	if 1 < uint64(aD+-1) {
		goto ab
	}
	dF = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	dG = float64(0)
	if base.F64_gt(dF, dG)|base.F64_lt(dF, dG) == 1 {
		goto q
	}
f:
	hR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = hS
	bk = 0
	kn = *(*float64)(unsafe.Add(a, uint32(l3)))
	hT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if hT == 7 {
		goto ac
	}
	z = bk
ad:
	if z == 0 {
		A = bk
		goto ae
	}
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = eI
ae:
	if A == 0 {
		goto r
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[7])))
	if int32(uint32(aj)>>16) != A {
		goto r
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	bl = c + eJ
	bm = aj & 65535
	bn = bm << 3
	hU = int64(*(*uint8)(unsafe.Add(a, uint32(bl+bm+bn&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = hU
	ko = *(*float64)(unsafe.Add(a, uint32(bl+bn+aj&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ko
af:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = cP
	hX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = hY
	Fn10157(m, b+4352, b+960, 127936, 3958944)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = cS
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	h2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = h2
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = h1
	Fn9870(m, b+4352, b+944, b+928, b+912)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	h3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = h4
	Fn10157(m, b+4352, b+896, 145296, 3959016)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aE
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = h5
	if 1 < uint64(aE+-1) {
		goto ag
	}
	dH = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	dI = float64(0)
	if base.F64_gt(dH, dI)|base.F64_lt(dH, dI) == 1 {
		goto s
	}
g:
	i8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i9
	Fn10157(m, b+4352, b+384, 124256, 3959664)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aH
	ja = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = ja
	if 1 < uint64(aH+-1) {
		goto ah
	}
	dN = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	dO = float64(0)
	if base.F64_gt(dN, dO)|base.F64_lt(dN, dO) == 1 {
		goto t
	}
h:
	b9 = 0
	kK = *(*float64)(unsafe.Add(a, uint32(l3)))
	jJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if jJ == 7 {
		goto ai
	}
	V = b9
aj:
	if V == 0 {
		W = b9
		goto ak
	}
	fE = int32(*(*uint16)(unsafe.Add(a, uint32(c+V)+6)))
	W = fE
ak:
	if W == 0 {
		goto u
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+W<<2&28)+uint32(_consts[8])))
	if int32(uint32(au)>>16) != W {
		goto u
	}
	fF = *(*int32)(unsafe.Add(a, uint32(c+V)+12))
	ca = c + fF
	cb = au & 65535
	cc = cb << 3
	jK = int64(*(*uint8)(unsafe.Add(a, uint32(ca+cb+cc&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = jK
	kL = *(*float64)(unsafe.Add(a, uint32(ca+cc+au&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = kL
al:
	dm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dm
	jN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jO
	Fn9881(m, b+4352, b+96, b+80)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	jP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = jQ
	cd = 0
	kM = *(*float64)(unsafe.Add(a, uint32(l3)))
	jR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if jR == 7 {
		goto am
	}
	X = cd
an:
	if X == 0 {
		Y = cd
		goto ao
	}
	fI = int32(*(*uint16)(unsafe.Add(a, uint32(c+X)+6)))
	Y = fI
ao:
	if Y == 0 {
		goto v
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+Y<<2&28)+uint32(_consts[9])))
	if int32(uint32(av)>>16) != Y {
		goto v
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(c+X)+12))
	ce = c + fJ
	cf = av & 65535
	cg = cf << 3
	jS = int64(*(*uint8)(unsafe.Add(a, uint32(ce+cf+cg&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = jS
	kN = *(*float64)(unsafe.Add(a, uint32(ce+cg+av&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = kN
ap:
	do = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = do
	jV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jW
	Fn10157(m, b+4352, b+48, 127048, 3960240)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = dr
	jX = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	j0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jZ
	Fn9870(m, b+4352, b+32, b+16, b)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	fN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if fN == 0 {
		goto aq
	}
	j1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = j2
ar:
	m.G0 = b + 4368
	return
a:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = aK
	cj = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	j4 = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = j4
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = cj
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = Z
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = fW
	Fn9870(m, b+4352, b+1904, b+1888, b+1872)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = fY
	goto j
P:
	if ci == 0 {
		goto c
	}
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = fT
	dT = Fn10003(m, b+1920)
	a = m.M
	if dT != 0 {
		goto j
	}
	goto c
k:
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = 37
	j5 = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = j5
	cl = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cl
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = f1
	Fn10157(m, b+4352, b+1840, 444400, 3957792)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = cm
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = f2
	if base.I32_wrap_i64(cm) != 6 {
		goto as
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = f4
	Fn8778(m, b+2080, b+1744)
	a = m.M
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	if 1 < uint64(cn+-1) {
		goto at
	}
	dx = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	dy = float64(0)
	if base.F64_gt(dx, dy)|base.F64_lt(dx, dy) == 1 {
		goto w
	}
x:
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gs
	Fn9870(m, b+4352, b+1632, b+1616, b+1600)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = gu
au:
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = gw
av:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	if 1 < uint64(ct+-1) {
		goto aw
	}
	dz = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	dA = float64(0)
	if base.F64_gt(dz, dA)|base.F64_lt(dz, dA) != 1 {
		goto b
	}
	goto m
Q:
	if ck == 0 {
		goto b
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = f0
	dV = Fn10003(m, b+1856)
	a = m.M
	if dV == 0 {
		goto b
	}
	goto k
as:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cq
	Fn10157(m, b+4352, b+1824, 96720, 6224784)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	j6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = j6
	cs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = cs
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gl
	Fn9876(m, b+2224, b+1808, b+1792, b+1776, b+1760)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	goto av
w:
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = f8
	Fn10157(m, b+2192, b+1712, 96720, 3957864)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = co
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ge
	Fn9876(m, b+2208, b+1696, b+1680, b+1664, b+1648)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	goto au
at:
	if cn == 0 {
		goto x
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = f6
	dX = Fn10003(m, b+1728)
	a = m.M
	if dX == 0 {
		goto x
	}
	goto w
aw:
	if ct == 0 {
		goto b
	}
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = gy
	d3 = Fn10003(m, b+1584)
	a = m.M
	if d3 != 0 {
		goto m
	}
	goto b
R:
	i = base.I32_trunc_sat_f64_u(j7)
	goto S
l:
	gD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = gE
	Fn9162(m, b+4352, b+1568, 444960, 3957936)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto U
n:
	gP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = gQ
	aS = 0
	j9 = *(*float64)(unsafe.Add(a, uint32(l3)))
	gR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gR == 7 {
		goto ax
	}
	k = aS
ay:
	if k == 0 {
		l = aS
		goto az
	}
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = eb
az:
	if l == 0 {
		goto y
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[10])))
	if int32(uint32(ac)>>16) != l {
		goto y
	}
	ec = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	aT = c + ec
	aU = ac & 65535
	aV = aU << 3
	gS = int64(*(*uint8)(unsafe.Add(a, uint32(aT+aU+aV&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = gS
	ka = *(*float64)(unsafe.Add(a, uint32(aT+aV+ac&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ka
aA:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aw
	cz = 4683893146046693376
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = cz
	cA = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ax
	gV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = gW
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cz
	Fn9870(m, b+4352, b+1440, b+1424, b+1408)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	aW = 0
	kb = *(*float64)(unsafe.Add(a, uint32(l3)))
	gX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gX == 7 {
		goto aB
	}
	n = aW
aC:
	if n == 0 {
		o = aW
		goto aD
	}
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = ef
aD:
	if o == 0 {
		goto z
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[11])))
	if int32(uint32(ad)>>16) != o {
		goto z
	}
	eg = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	aX = c + eg
	aY = ad & 65535
	aZ = aY << 3
	gY = int64(*(*uint8)(unsafe.Add(a, uint32(aX+aY+aZ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = gY
	kc = *(*float64)(unsafe.Add(a, uint32(aX+aZ+ad&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = kc
aE:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = cB
	g1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = g2
	Fn9881(m, b+4352, b+1376, b+1360)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto d
V:
	if cy == 0 {
		goto d
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = gO
	ea = Fn10003(m, b+1472)
	a = m.M
	if ea == 0 {
		goto d
	}
	goto n
ax:
	k = base.I32_trunc_sat_f64_u(j9)
	goto ay
y:
	gT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = gU
	Fn9162(m, b+4352, b+1456, 444072, 3958152)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	goto aA
aB:
	n = base.I32_trunc_sat_f64_u(kb)
	goto aC
z:
	gZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = g0
	Fn9162(m, b+4352, b+1392, 444040, 3958224)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	goto aE
o:
	g8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = g9
	a0 = 0
	kd = *(*float64)(unsafe.Add(a, uint32(l3)))
	ha = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ha == 7 {
		goto aF
	}
	p = a0
aG:
	if p == 0 {
		q = a0
		goto aH
	}
	el = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = el
aH:
	if q == 0 {
		goto A
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[12])))
	if int32(uint32(ae)>>16) != q {
		goto A
	}
	em = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	a1 = c + em
	a2 = ae & 65535
	a3 = a2 << 3
	hb = int64(*(*uint8)(unsafe.Add(a, uint32(a1+a2+a3&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = hb
	ke = *(*float64)(unsafe.Add(a, uint32(a1+a3+ae&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ke
aI:
	az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = az
	cD = 4684265330732695552
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = cD
	cE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aA
	he = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = hf
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cD
	Fn9870(m, b+4352, b+1296, b+1280, b+1264)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	a4 = 0
	kf = *(*float64)(unsafe.Add(a, uint32(l3)))
	hg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if hg == 7 {
		goto aJ
	}
	r = a4
aK:
	if r == 0 {
		s = a4
		goto aL
	}
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = ep
aL:
	if s == 0 {
		goto B
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[13])))
	if int32(uint32(af)>>16) != s {
		goto B
	}
	eq = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	a5 = c + eq
	a6 = af & 65535
	a7 = a6 << 3
	hh = int64(*(*uint8)(unsafe.Add(a, uint32(a5+a6+a7&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = hh
	kg = *(*float64)(unsafe.Add(a, uint32(a5+a7+af&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = kg
aM:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cF
	hk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = hl
	Fn9881(m, b+4352, b+1232, b+1216)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	goto e
W:
	if ay == 0 {
		goto e
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = g7
	ek = Fn10003(m, b+1328)
	a = m.M
	if ek == 0 {
		goto e
	}
	goto o
aF:
	p = base.I32_trunc_sat_f64_u(kd)
	goto aG
A:
	hc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = hd
	Fn9162(m, b+4352, b+1312, 444072, 3958368)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	goto aI
aJ:
	r = base.I32_trunc_sat_f64_u(kf)
	goto aK
B:
	hi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = hj
	Fn9162(m, b+4352, b+1248, 444040, 3958440)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	goto aM
X:
	t = base.I32_trunc_sat_f64_u(kh)
	goto Y
p:
	hq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = hr
	Fn9162(m, b+4352, b+1200, 444072, 3958512)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	goto aa
q:
	bc = 0
	kj = *(*float64)(unsafe.Add(a, uint32(l3)))
	hz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if hz == 7 {
		goto aN
	}
	v = bc
aO:
	if v == 0 {
		w = bc
		goto aP
	}
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	w = ez
aP:
	if w == 0 {
		goto C
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+w<<2&28)+uint32(_consts[14])))
	if int32(uint32(ah)>>16) != w {
		goto C
	}
	eA = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	bd = c + eA
	be = ah & 65535
	bf = be << 3
	hA = int64(*(*uint8)(unsafe.Add(a, uint32(bd+be+bf&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = hA
	kk = *(*float64)(unsafe.Add(a, uint32(bd+bf+ah&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = kk
aQ:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cJ
	hD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = hE
	Fn9881(m, b+4352, b+1088, b+1072)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	hF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = hG
	bg = 0
	kl = *(*float64)(unsafe.Add(a, uint32(l3)))
	hH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if hH == 7 {
		goto aR
	}
	x = bg
aS:
	if x == 0 {
		y = bg
		goto aT
	}
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = eD
aT:
	if y == 0 {
		goto D
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[15])))
	if int32(uint32(ai)>>16) != y {
		goto D
	}
	eE = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	bh = c + eE
	bi = ai & 65535
	bj = bi << 3
	hI = int64(*(*uint8)(unsafe.Add(a, uint32(bh+bi+bj&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = hI
	km = *(*float64)(unsafe.Add(a, uint32(bh+bj+ai&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = km
aU:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = cL
	hL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = hM
	Fn10157(m, b+4352, b+1040, 111736, 3958800)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = cO
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	hQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = hQ
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = hP
	Fn9870(m, b+4352, b+1024, b+1008, b+992)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	goto f
ab:
	if aD == 0 {
		goto f
	}
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = hy
	ey = Fn10003(m, b+1120)
	a = m.M
	if ey == 0 {
		goto f
	}
	goto q
aN:
	v = base.I32_trunc_sat_f64_u(kj)
	goto aO
C:
	hB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = hC
	Fn9162(m, b+4352, b+1104, 444040, 3958656)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	goto aQ
aR:
	x = base.I32_trunc_sat_f64_u(kl)
	goto aS
D:
	hJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = hK
	Fn9162(m, b+4352, b+1056, 443768, 3958728)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	goto aU
ac:
	z = base.I32_trunc_sat_f64_u(kn)
	goto ad
r:
	hV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = hW
	Fn9162(m, b+4352, b+976, 443768, 3958872)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	goto af
aV:
	Fn10017(m, 42, 96824)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bo = 0
	kp = *(*float64)(unsafe.Add(a, uint32(l3)))
	h8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if h8 == 7 {
		goto aW
	}
	B = bo
aX:
	if B == 0 {
		C = bo
		goto aY
	}
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = eP
aY:
	if C == 0 {
		goto E
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[16])))
	if int32(uint32(ak)>>16) != C {
		goto E
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	bp = c + eQ
	bq = ak & 65535
	br = bq << 3
	h9 = int64(*(*uint8)(unsafe.Add(a, uint32(bp+bq+br&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = h9
	kq = *(*float64)(unsafe.Add(a, uint32(bp+br+ak&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = kq
aZ:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cT
	ic = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = id
	Fn9881(m, b+4352, b+848, b+832)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	ie = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = ig
	bs = 0
	kr = *(*float64)(unsafe.Add(a, uint32(l3)))
	ih = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ih == 7 {
		goto a0
	}
	D = bs
a1:
	if D == 0 {
		E = bs
		goto a2
	}
	eT = int32(*(*uint16)(unsafe.Add(a, uint32(c+D)+6)))
	E = eT
a2:
	if E == 0 {
		goto F
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[17])))
	if int32(uint32(al)>>16) != E {
		goto F
	}
	eU = *(*int32)(unsafe.Add(a, uint32(c+D)+12))
	bt = c + eU
	bu = al & 65535
	bv = bu << 3
	ii = int64(*(*uint8)(unsafe.Add(a, uint32(bt+bu+bv&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = ii
	ks = *(*float64)(unsafe.Add(a, uint32(bt+bv+al&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ks
a3:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aF
	cV = 4683247182965374976
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cV
	cW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aG
	il = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = il
	im = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = im
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cV
	Fn9870(m, b+4352, b+800, b+784, b+768)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	bw = 0
	kt = *(*float64)(unsafe.Add(a, uint32(l3)))
	in = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if in == 7 {
		goto a4
	}
	F = bw
a5:
	if F == 0 {
		G = bw
		goto a6
	}
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(c+F)+6)))
	G = eX
a6:
	if G == 0 {
		goto G
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+G<<2&28)+uint32(_consts[18])))
	if int32(uint32(am)>>16) != G {
		goto G
	}
	eY = *(*int32)(unsafe.Add(a, uint32(c+F)+12))
	bx = c + eY
	by = am & 65535
	bz = by << 3
	io = int64(*(*uint8)(unsafe.Add(a, uint32(bx+by+bz&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = io
	ku = *(*float64)(unsafe.Add(a, uint32(bx+bz+am&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = ku
a7:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cX
	ir = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = is
	Fn9881(m, b+4352, b+736, b+720)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if e1 == 0 {
		goto aV
	}
	cZ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = cZ
	c0 = 4691375460112662528
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = c0
	it = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = iu
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cZ
	Fn9303(m, b+2176, b+704, b+688, 1230706525)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	kv = *(*float64)(unsafe.Add(a, uint32(e)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = kv
	c1 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c1
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = iv
	Fn10157(m, b+2144, b+672, 442360, 6224856)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ix
	Fn10157(m, b+2128, b+656, 442592, 6224928)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	if base.I32_wrap_i64(c2) == 4 {
		goto a8
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	if c3&4294967295 != 4 {
		goto a9
	}
a8:
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = iB
	Fn9070(m, b+4352, 7, b+608, b+592)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	iC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	kw = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	aN = kw
	aa = iC
ba:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aN
	bG = 0
	kx = *(*float64)(unsafe.Add(a, uint32(l3)))
	iH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if iH == 7 {
		goto bb
	}
	h = bG
bc:
	if h == 0 {
		H = bG
		goto bd
	}
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	H = e8
bd:
	if H == 0 {
		goto H
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+H<<2&28)+uint32(_consts[21])))
	if int32(uint32(an)>>16) != H {
		goto H
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	bH = c + e9
	bI = an & 65535
	bJ = 3
	bK = bI << (uint(bJ) % 32)
	*(*float64)(unsafe.Add(a, uint32(bH+bK+an&65528)+8)) = aN
	*(*uint8)(unsafe.Add(a, uint32(bH+bI+bK&524224))) = uint8(aa)
	if uint32(base.I32_wrap_i64(aa)) < uint32(bJ) {
		goto I
	}
	Fn10056(m, h)
	a = m.M
I:
	bL = 0
	ky = *(*float64)(unsafe.Add(a, uint32(l3)))
	iM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if iM == 7 {
		goto be
	}
	I = bL
bf:
	if I == 0 {
		J = bL
		goto bg
	}
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(c+I)+6)))
	J = fb
bg:
	if J == 0 {
		goto J
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+J<<2&28)+uint32(_consts[22])))
	if int32(uint32(ao)>>16) != J {
		goto J
	}
	fc = *(*int32)(unsafe.Add(a, uint32(c+I)+12))
	bM = c + fc
	bN = ao & 65535
	bO = bN << 3
	iN = int64(*(*uint8)(unsafe.Add(a, uint32(bM+bN+bO&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = iN
	kz = *(*float64)(unsafe.Add(a, uint32(bM+bO+ao&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = kz
bh:
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = c4
	iQ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = iR
	Fn10157(m, b+4352, b+528, 145296, 3959448)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = c7
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	iV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = iV
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = iU
	Fn9870(m, b+4352, b+512, b+496, b+480)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	iW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = iX
	bP = 0
	kA = *(*float64)(unsafe.Add(a, uint32(l3)))
	iY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if iY == 7 {
		goto bi
	}
	K = bP
bj:
	if K == 0 {
		L = bP
		goto bk
	}
	fg = int32(*(*uint16)(unsafe.Add(a, uint32(c+K)+6)))
	L = fg
bk:
	if L == 0 {
		goto K
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+L<<2&28)+uint32(_consts[23])))
	if int32(uint32(ap)>>16) != L {
		goto K
	}
	fh = *(*int32)(unsafe.Add(a, uint32(c+K)+12))
	bQ = c + fh
	bR = ap & 65535
	bS = bR << 3
	iZ = int64(*(*uint8)(unsafe.Add(a, uint32(bQ+bR+bS&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = iZ
	kB = *(*float64)(unsafe.Add(a, uint32(bQ+bS+ap&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = kB
bl:
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = c8
	i2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i3
	Fn10157(m, b+4352, b+448, 145360, 3959592)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = db
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	i7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = i7
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = i6
	Fn9870(m, b+4352, b+432, b+416, b+400)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	goto g
ag:
	if aE == 0 {
		goto g
	}
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = h7
	eO = Fn10003(m, b+880)
	a = m.M
	if eO == 0 {
		goto g
	}
	goto s
aW:
	B = base.I32_trunc_sat_f64_u(kp)
	goto aX
E:
	ia = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ib
	Fn9162(m, b+4352, b+864, 444040, 3959088)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	goto aZ
a0:
	D = base.I32_trunc_sat_f64_u(kr)
	goto a1
F:
	ij = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ik
	Fn9162(m, b+4352, b+816, 444072, 3959160)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	goto a3
a4:
	F = base.I32_trunc_sat_f64_u(kt)
	goto a5
G:
	ip = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = iq
	Fn9162(m, b+4352, b+752, 444040, 3959232)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	goto a7
a9:
	if c2 == 1 {
		bA = b + 2176
		goto bm
	}
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = iE
	Fn9067(m, b+4352, b+640)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	bA = b + 4352
bm:
	f = *(*float64)(unsafe.Add(a, uint32(bA)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto bn
	}
	bC = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
bo:
	if c3 == 1 {
		bD = b + 2128
		goto bp
	}
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = iG
	Fn9067(m, b+4336, b+624)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	bD = b + 4336
bp:
	g = *(*float64)(unsafe.Add(a, uint32(bD)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto bq
	}
	bF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
br:
	aN = base.F64_convert_i32_s(bF | bC)
	aa = 1
	goto ba
bn:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		bB = 0
		goto bs
	}
	dJ = float64(4.294967296e+09)
	aL = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), dJ)), f)
	if base.F64_lt(aL, float64(0)) != 0 {
		goto bt
	}
	dK = aL
bu:
	bB = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dK))
bs:
	bC = bB
	goto bo
bt:
	dK = base.F64_add(aL, dJ)
	goto bu
bq:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		bE = 0
		goto bv
	}
	dL = float64(4.294967296e+09)
	aM = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), dL)), g)
	if base.F64_lt(aM, float64(0)) != 0 {
		goto bw
	}
	dM = aM
bx:
	bE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dM))
bv:
	bF = bE
	goto br
bw:
	dM = base.F64_add(aM, dL)
	goto bx
bb:
	h = base.I32_trunc_sat_f64_u(kx)
	goto bc
H:
	iI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = iL
	Fn9166(m, b+4352, b+576, 444232, b+560, 3959304, 1)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	goto I
be:
	I = base.I32_trunc_sat_f64_u(ky)
	goto bf
J:
	iO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = iP
	Fn9162(m, b+4352, b+544, 443768, 3959376)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	goto bh
bi:
	K = base.I32_trunc_sat_f64_u(kA)
	goto bj
K:
	i0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = i1
	Fn9162(m, b+4352, b+464, 443768, 3959520)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	goto bl
t:
	bT = 0
	kC = *(*float64)(unsafe.Add(a, uint32(l3)))
	jd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if jd == 7 {
		goto by
	}
	N = bT
bz:
	if N == 0 {
		O = bT
		goto bA
	}
	fn = int32(*(*uint16)(unsafe.Add(a, uint32(c+N)+6)))
	O = fn
bA:
	if O == 0 {
		goto L
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+O<<2&28)+uint32(_consts[24])))
	if int32(uint32(aq)>>16) != O {
		goto L
	}
	fo = *(*int32)(unsafe.Add(a, uint32(c+N)+12))
	bU = c + fo
	bV = aq & 65535
	bW = bV << 3
	je = int64(*(*uint8)(unsafe.Add(a, uint32(bU+bV+bW&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = je
	kD = *(*float64)(unsafe.Add(a, uint32(bU+bW+aq&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = kD
bB:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dc
	jh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ji
	Fn9881(m, b+4352, b+336, b+320)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	jj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = jk
	bX = 0
	kE = *(*float64)(unsafe.Add(a, uint32(l3)))
	jl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if jl == 7 {
		goto bC
	}
	P = bX
bD:
	if P == 0 {
		Q = bX
		goto bE
	}
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(c+P)+6)))
	Q = fr
bE:
	if Q == 0 {
		goto M
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+Q<<2&28)+uint32(_consts[25])))
	if int32(uint32(ar)>>16) != Q {
		goto M
	}
	fs = *(*int32)(unsafe.Add(a, uint32(c+P)+12))
	bY = c + fs
	bZ = ar & 65535
	b0 = bZ << 3
	jm = int64(*(*uint8)(unsafe.Add(a, uint32(bY+bZ+b0&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = jm
	kF = *(*float64)(unsafe.Add(a, uint32(bY+b0+ar&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = kF
bF:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aI
	de = 4683275220511883264
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = de
	df = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aJ
	jp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = jq
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = de
	Fn9870(m, b+4352, b+288, b+272, b+256)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	b1 = 0
	kG = *(*float64)(unsafe.Add(a, uint32(l3)))
	jr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if jr == 7 {
		goto bG
	}
	R = b1
bH:
	if R == 0 {
		S = b1
		goto bI
	}
	fv = int32(*(*uint16)(unsafe.Add(a, uint32(c+R)+6)))
	S = fv
bI:
	if S == 0 {
		goto N
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+S<<2&28)+uint32(_consts[26])))
	if int32(uint32(as)>>16) != S {
		goto N
	}
	fw = *(*int32)(unsafe.Add(a, uint32(c+R)+12))
	b2 = c + fw
	b3 = as & 65535
	b4 = b3 << 3
	js = int64(*(*uint8)(unsafe.Add(a, uint32(b2+b3+b4&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = js
	kH = *(*float64)(unsafe.Add(a, uint32(b2+b4+as&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = kH
bJ:
	dg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dg
	jv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = jw
	Fn9881(m, b+4352, b+224, b+208)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	jx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = jy
	b5 = 0
	kI = *(*float64)(unsafe.Add(a, uint32(l3)))
	jz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if jz == 7 {
		goto bK
	}
	T = b5
bL:
	if T == 0 {
		U = b5
		goto bM
	}
	fz = int32(*(*uint16)(unsafe.Add(a, uint32(c+T)+6)))
	U = fz
bM:
	if U == 0 {
		goto O
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+U<<2&28)+uint32(_consts[27])))
	if int32(uint32(at)>>16) != U {
		goto O
	}
	fA = *(*int32)(unsafe.Add(a, uint32(c+T)+12))
	b6 = c + fA
	b7 = at & 65535
	b8 = b7 << 3
	jA = int64(*(*uint8)(unsafe.Add(a, uint32(b6+b7+b8&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = jA
	kJ = *(*float64)(unsafe.Add(a, uint32(b6+b8+at&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = kJ
bN:
	di = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = di
	jD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = jE
	Fn10157(m, b+4352, b+176, 124256, 3960024)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = dl
	jF = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	jI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = jI
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = jH
	Fn9870(m, b+4352, b+160, b+144, b+128)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	goto h
ah:
	if aH == 0 {
		goto h
	}
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = jc
	fm = Fn10003(m, b+368)
	a = m.M
	if fm == 0 {
		goto h
	}
	goto t
by:
	N = base.I32_trunc_sat_f64_u(kC)
	goto bz
L:
	jf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = jg
	Fn9162(m, b+4352, b+352, 444040, 3959736)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	goto bB
bC:
	P = base.I32_trunc_sat_f64_u(kE)
	goto bD
M:
	jn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = jo
	Fn9162(m, b+4352, b+304, 444072, 3959808)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	goto bF
bG:
	R = base.I32_trunc_sat_f64_u(kG)
	goto bH
N:
	jt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ju
	Fn9162(m, b+4352, b+240, 444040, 3959880)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	goto bJ
bK:
	T = base.I32_trunc_sat_f64_u(kI)
	goto bL
O:
	jB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = jC
	Fn9162(m, b+4352, b+192, 444120, 3959952)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	goto bN
ai:
	V = base.I32_trunc_sat_f64_u(kK)
	goto aj
u:
	jL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jM
	Fn9162(m, b+4352, b+112, 444040, 3960096)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	goto al
am:
	X = base.I32_trunc_sat_f64_u(kM)
	goto an
v:
	jT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jU
	Fn9162(m, b+4352, b+64, 443768, 3960168)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	goto ap
aq:
	ds = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ds
	*(*int64)(unsafe.Add(a, uint32(l0))) = ds
	goto ar
}
func Fn5039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var cC, b, cD, cE, ai, c, t, cF, z, O, cG, aj, ak, al, am, cH int32
	var A, an, u, cI, B, P, cJ, ao, ap, aq, cK, cL, cM, q, C, cN int32
	var cO, cP, cQ, cR, ar, h, as, Q, cS, cT, cU, cV, cW, cX, cY, cZ int32
	var c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df int32
	var R, at, au, i, av, S, dg, dh, di, dj, dk, dl, dm, aw, T, dn int32
	var do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD int32
	var dE, dF, ax, D, dG, E, U, dH, ay, az, aA, dI, dJ, dK, dL, aB int32
	var F, dM, G, V, dN, aC, aD, aE, dO, aF, H, dP, I, W, dQ, aG int32
	var aH, aI, dR, dS, X, aJ, dT, aK, v, dU, J, Y, dV, aL, aM, aN int32
	var aO, dW, aP, w, dX, K, Z, dY, aQ, aR, aS, aT, dZ, d0, d1, d2 int32
	var d3, aU, aV, j, aW, aa, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed int32
	var ee, aX, aY, k, aZ, ab, ef, eg, eh, ei, ej, ek, el, em, a0, x int32
	var en, L, ac, eo, a1, a2, a3, ep, eq, er, es, et int32
	var d, N, eu, a4, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, a5, a6 int64
	var r, a7, eF, eG, a8, eH, eI, eJ, eK, eL, l, eM, eN, eO, eP, eQ int64
	var eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, a9, ba, e2, bb, e3 int64
	var e4, e5, bc, e6, e7, e8, bd, e9, fa, fb, be, fc, fd, bf, bg, bh int64
	var bi, fe, ff, fg, fh, bj, bk, bl, fi, fj, fk, fl, fm, fn, fo, fp int64
	var fq, fr, fs, ft, fu, fv, fw, fx, fy, ad, fz, fA, fB, fC, fD, fE int64
	var fF, bm, fG, fH, fI, ae, fJ, bn, fK, fL, bo, fM, fN, fO, n, fP int64
	var fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5 int64
	var f6, f7, bp, bq, f8, br, f9, ga, gb, bs, bt, gc, gd, ge, gf, gg int64
	var gh, gi, gj, bu, gk, bv, gl, gm, gn, bw, gp, gq, bx, by, bz, gr int64
	var gs, gt, gu, gv, gw, gx, gy, gz, bA, bB, gA, gB, gC, gD, gE, gF int64
	var gG, gH, gI, gJ, bC, bD, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT int64
	var bE, gU, bF, gV, gW, bG, bH, gX, gY, bI, gZ, g0, bJ, g1, g2, g3 int64
	var g4, g5, g6, g7, g8, bK, bL, g9, ha, bM, hb, hc, hd, he, hf, hg int64
	var bN, hh, hi, hj, hk, hl, bO, hm, hn, ho, hp, hq, hr, hs, ht, bP int64
	var bQ, hu, hv, hw, hx, bR, bS, hy, hz, hA, hB, hC, hD, hE, bT, hF int64
	var hG, hH, hI, hJ, hK, bU, hL, hM, hN, hO, hP, hQ, hR, bV, hS, hT int64
	var bW, hU, bX, hV, hW, hX, bY, hY, hZ, bZ, b0, b1, b2, o, h0, af int64
	var b3, h1, h2, ag, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie int64
	var ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is, it, b4, b5 int64
	var iu, iv, b6, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, p, iH int64
	var iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX int64
	var iY, b7, b8, iZ, b9, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja int64
	var jb, jc, jd, ca, cb, je, jf, jg, jh, ji int64
	var jj, jk, cc, cd, ce, e, jl, jm, jn, jo, cf, cg, jp, jq, ch, ci float64
	var cj, jr, js, y, jt, ck, cl, ju, cm, cn, jv, g, jw, jx, co, cp float64
	var cq, cr, cs, ct, jy, jz, jA, cu, cv, jB, jC, jD, jE, jF, jG, jH float64
	var jI, cw, cx, s, f, jJ, cy, cz, jK, jL, cA, jM, ah, jN, cB, jO float64
	_ = cN
	cC = m.G0
	b = cC - 4464
	m.G0 = b
	if 33030144 <= uint32(b+2384) {
		goto t
	}
	cD = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(cD-(b+2384)) < 131073 {
		goto t
	}
	Fn8678(m, b+2384)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
t:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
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
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(N) == 0 {
		goto ac
	}
	ai = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	jj = *(*float64)(unsafe.Add(a, uint32(l2)))
	eu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eu == 7 {
		goto ad
	}
	t = ai
ae:
	if t == 0 {
		z = ai
		goto af
	}
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(c+t)+6)))
	z = cF
af:
	if z == 0 {
		goto u
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[28])))
	if int32(uint32(O)>>16) != z {
		goto u
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(c+t)+12))
	aj = c + cG
	ak = O & 65535
	al = 3
	am = ak << (uint(al) % 32)
	jk = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(aj+am+O&65528)+8)) = jk
	*(*uint8)(unsafe.Add(a, uint32(aj+ak+am&524224))) = uint8(a4)
	if uint32(base.I32_wrap_i64(a4)) < uint32(al) {
		goto v
	}
	Fn10056(m, t)
	a = m.M
v:
	cc = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = 0
	an = Fn10106(m, A, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+an))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 72
	cd = base.F64_convert_i32_u(an)
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = cd
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = N
	if N == 7 {
		goto ag
	}
	u = A
ah:
	if u == 0 {
		B = A
		goto ai
	}
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	B = cI
ai:
	if B == 0 {
		goto w
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[31])))
	if int32(uint32(P)>>16) != B {
		goto w
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	ao = c + cJ
	ap = P & 65535
	aq = ap << 3
	*(*float64)(unsafe.Add(a, uint32(ao+aq+P&65528)+8)) = cd
	cK = 72
	*(*uint8)(unsafe.Add(a, uint32(ao+ap+aq&524224))) = uint8(cK)
	Fn10056(m, u)
	a = m.M
aj:
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = eE
	a5 = 4680779878872645632
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = a5
	a6 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = a6
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = r
	a7 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = r
	Fn8872(m, b+2336, b+1856, b+1840, b+1824)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	q = c + l1
	ce = base.F64_convert_i32_u(l1)
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	cN = base.B2i32(C != 72)
	e = float64(0)
b:
	if C != 72 {
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 1
	jl = *(*float64)(unsafe.Add(a, uint32(l3)))
	cO = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(jl))))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_convert_i32_u(cO)
al:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = e
	a8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = a8
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	if eH != a8 {
		goto am
	}
	jm = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	if base.F64_lt(e, jm) != 0 {
		goto x
	}
	s = e
e:
	if base.F64_gt(s, float64(0)) == 0 {
		ca = N
		goto an
	}
	f = float64(0)
ao:
	bW = int64(*(*uint8)(unsafe.Add(a, uint32(q)+64)))
	jJ = *(*float64)(unsafe.Add(a, uint32(q)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = jJ
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bW
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hU
	Fn10157(m, b+4448, b+480, 464152, 4185456)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bX
	hV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = hV
	if base.I32_wrap_i64(bX) != 6 {
		goto ap
	}
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = hX
	Fn8778(m, b+1968, b+368)
	a = m.M
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	if 1 < uint64(bY+-1) {
		goto aq
	}
	cy = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	cz = float64(0)
	if base.F64_gt(cy, cz)|base.F64_lt(cy, cz) == 1 {
		goto y
	}
z:
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = f
	aX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aX != 72 {
		goto ar
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto A
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto A
	}
	k = base.I32_trunc_sat_f64_u(f)
as:
	if 2147483646 < uint32(k) {
		goto B
	}
	if base.F64_ne(f, base.F64_convert_i32_u(k)) != 0 {
		goto B
	}
	jN = *(*float64)(unsafe.Add(a, uint32(l3)))
	aZ = base.I32_trunc_sat_f64_u(jN)
	ab = c + aZ
	ef = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(ef) <= uint32(k) {
		goto g
	}
	eg = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if uint32(eg) <= uint32(k) {
		goto g
	}
	eh = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	p = *(*int64)(unsafe.Add(a, uint32(c+eh+k<<3)))
	if p == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(p) {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = p
h:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = b8
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = iZ
	if base.I32_wrap_i64(b8) != 0 {
		goto au
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = base.F64_convert_i32_u(aZ)
	b9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b9
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i0
	Fn9424(m, b+4448, b+64, k)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = i2
au:
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = i4
i:
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i8
	Fn9881(m, b+4448, b+48, b+32)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = ja
av:
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = jc
aw:
	cB = base.F64_add(f, float64(1))
	if base.F64_lt(cB, s) != 0 {
		f = cB
		goto ao
	}
	jd = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	ca = jd
an:
	if base.I32_wrap_i64(ca) == 0 {
		goto ax
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = 0
	cb = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = cb
	a0 = 0
	jO = *(*float64)(unsafe.Add(a, uint32(l2)))
	je = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if je == cb {
		goto ay
	}
	x = a0
az:
	if x == 0 {
		L = a0
		goto aA
	}
	en = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	L = en
aA:
	if L == 0 {
		goto C
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+L<<2&28)+uint32(_consts[34])))
	if int32(uint32(ac)>>16) != L {
		goto C
	}
	eo = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	a1 = c + eo
	a2 = ac & 65535
	a3 = a2 << 3
	*(*int64)(unsafe.Add(a, uint32(a1+a3+ac&65528)+8)) = 0
	ep = 7
	*(*uint8)(unsafe.Add(a, uint32(a1+a2+a3&524224))) = uint8(ep)
	Fn10056(m, x)
	a = m.M
D:
	m.G0 = b + 4464
	return
a:
	return
ac:
	Fn10017(m, 42, 96824)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	t = base.I32_trunc_sat_f64_u(jj)
	goto ae
u:
	ev = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ey
	Fn9166(m, b+4448, b+1920, 441984, b+1904, 4184232, 1)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto v
ag:
	u = base.I32_trunc_sat_f64_u(cc)
	goto ah
w:
	ez = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = eC
	Fn9166(m, b+4448, b+1888, 464968, b+1872, 4184304, 1)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto aj
aB:
	Fn10017(m, 42, 96824)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	eF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = eG
	Fn9872(m, b+2368, b+1808)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto al
x:
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = e
	if C != 72 {
		goto aC
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto E
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto E
	}
	h = base.I32_trunc_sat_f64_u(e)
aD:
	if 2147483646 < uint32(h) {
		goto F
	}
	if base.F64_ne(e, base.F64_convert_i32_u(h)) != 0 {
		goto F
	}
	jn = *(*float64)(unsafe.Add(a, uint32(l3)))
	as = base.I32_trunc_sat_f64_u(jn)
	Q = c + as
	cS = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(cS) <= uint32(h) {
		goto j
	}
	cT = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if uint32(cT) <= uint32(h) {
		goto j
	}
	cU = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	l = *(*int64)(unsafe.Add(a, uint32(c+cU+h<<3)))
	if l == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(l) {
		goto aE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = l
k:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = ba
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = e2
	if base.I32_wrap_i64(ba) != 0 {
		goto aF
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_convert_i32_u(as)
	bb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bb
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = e3
	Fn9424(m, b+2288, b+1664, h)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
aF:
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = e5
l:
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = ce
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(q)+64)))
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	jo = *(*float64)(unsafe.Add(a, uint32(q)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = jo
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = e6
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bc
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = e8
	Fn10157(m, b+4448, b+1648, 455016, 4184376)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bd
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = e9
	if base.I32_wrap_i64(bd) != 6 {
		goto aG
	}
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fb
	Fn8778(m, b+2064, b+1568)
	a = m.M
	be = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	if 1 < uint64(be+-1) {
		goto aH
	}
	cf = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	cg = float64(0)
	if base.F64_gt(cf, cg)|base.F64_lt(cf, cg) == 1 {
		goto G
	}
H:
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fq
	Fn9881(m, b+4448, b+1472, b+1456)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = fs
aI:
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = fu
aJ:
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fw
	Fn10157(m, b+2352, b+1440, 463288, 4184520)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+2360))
	if c7 != 72 {
		goto aK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = 1
	jq = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	c8 = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(jq))))
	ch = base.F64_convert_i32_u(c8)
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = ch
	cj = ch
aL:
	if base.F64_ne(cj, float64(0)) != 0 {
		goto m
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = ce
	bu = int64(*(*uint8)(unsafe.Add(a, uint32(q)+64)))
	ju = *(*float64)(unsafe.Add(a, uint32(q)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = ju
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bu
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gk
	Fn10157(m, b+4448, b+1136, 455720, 4184736)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bv
	gl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = gl
	if base.I32_wrap_i64(bv) != 6 {
		goto aM
	}
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gn
	Fn8778(m, b+2016, b+1040)
	a = m.M
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	if 1 < uint64(bw+-1) {
		goto aN
	}
	cm = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	cn = float64(0)
	if base.F64_gt(cm, cn)|base.F64_lt(cm, cn) == 1 {
		goto I
	}
J:
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bC
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gN
	Fn9870(m, b+4448, b+928, b+912, b+896)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	gO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = gP
aO:
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = gR
d:
	g = base.F64_add(e, float64(1))
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gT
	Fn10157(m, b+4448, b+880, 130592, 4184880)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bE
	gU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = gU
	if base.I32_wrap_i64(bE) != 7 {
		goto aP
	}
	jw = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	if base.I32_trunc_sat_f64_u(jw) == 0 {
		e = g
		goto b
	}
aP:
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	if bF == 0 {
		goto K
	}
	if bF != 7 {
		goto aQ
	}
	jx = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	if base.I32_trunc_sat_f64_u(jx) == 0 {
		goto K
	}
aQ:
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gW
	Fn10157(m, b+4448, b+864, 214592, 4184952)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = bH
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gY
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bG
	Fn8813(m, b+2000, b+848, b+832)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	if 1 < uint64(bI+-1) {
		goto aR
	}
	co = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	cp = float64(0)
	if base.F64_gt(co, cp)|base.F64_lt(co, cp) == 1 {
		e = g
		goto b
	}
L:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	if 1 < uint64(bJ+-1) {
		goto aS
	}
	cq = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	cr = float64(0)
	if base.F64_gt(cq, cr)|base.F64_lt(cq, cr) == 1 {
		goto M
	}
n:
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = g8
	Fn10157(m, b+4448, b+752, 463512, 4185024)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bK
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ha
	Fn9881(m, b+1984, b+736, b+720)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	if 1 < uint64(bM+-1) {
		goto aT
	}
	cs = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	ct = float64(0)
	if base.F64_gt(cs, ct)|base.F64_lt(cs, ct) == 1 {
		goto N
	}
O:
	ax = 0
	jy = *(*float64)(unsafe.Add(a, uint32(l2)))
	hd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hd == 7 {
		goto aU
	}
	D = ax
aV:
	if D == 0 {
		E = ax
		goto aW
	}
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(c+D)+6)))
	E = dG
aW:
	if E == 0 {
		goto P
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+4185096+E<<2&28)))
	if int32(uint32(U)>>16) != E {
		goto P
	}
	dH = *(*int32)(unsafe.Add(a, uint32(c+D)+12))
	ay = c + dH
	az = U & 65535
	aA = az << 3
	he = int64(*(*uint8)(unsafe.Add(a, uint32(ay+az+aA&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = he
	jz = *(*float64)(unsafe.Add(a, uint32(ay+aA+U&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = jz
aX:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bN
	hh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = hh
	if base.I32_wrap_i64(bN) != 72 {
		goto aY
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = 1
	jA = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	dJ = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(jA))))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = base.F64_convert_i32_u(dJ)
aZ:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	if 1 < uint64(bO+-1) {
		goto a0
	}
	cu = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	cv = float64(0)
	if base.F64_gt(cu, cv)|base.F64_lt(cu, cv) != 1 {
		e = g
		goto b
	}
a1:
	ho = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = hp
	aB = 0
	jB = *(*float64)(unsafe.Add(a, uint32(l2)))
	hq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hq == 7 {
		goto a2
	}
	F = aB
a3:
	if F == 0 {
		G = aB
		goto a4
	}
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(c+F)+6)))
	G = dM
a4:
	if G == 0 {
		goto Q
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+4185168+G<<2&28)))
	if int32(uint32(V)>>16) != G {
		goto Q
	}
	dN = *(*int32)(unsafe.Add(a, uint32(c+F)+12))
	aC = c + dN
	aD = V & 65535
	aE = aD << 3
	hr = int64(*(*uint8)(unsafe.Add(a, uint32(aC+aD+aE&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = hr
	jC = *(*float64)(unsafe.Add(a, uint32(aC+aE+V&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = jC
a5:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bP
	aF = 0
	jD = *(*float64)(unsafe.Add(a, uint32(l2)))
	hu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hu == 7 {
		goto a6
	}
	H = aF
a7:
	if H == 0 {
		I = aF
		goto a8
	}
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(c+H)+6)))
	I = dP
a8:
	if I == 0 {
		goto R
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+4185240+I<<2&28)))
	if int32(uint32(W)>>16) != I {
		goto R
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(c+H)+12))
	aG = c + dQ
	aH = W & 65535
	aI = aH << 3
	hv = int64(*(*uint8)(unsafe.Add(a, uint32(aG+aH+aI&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = hv
	jE = *(*float64)(unsafe.Add(a, uint32(aG+aI+W&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = jE
a9:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bS
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hB
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hA
	Fn9870(m, l0, b+608, b+592, b+576)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	hC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = hD
	X = 0
	aJ = Fn10106(m, X, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+aJ))) = X
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = base.F64_convert_i32_u(aJ)
	dT = *(*int32)(unsafe.Add(a, uint32(b)+2296))
	if dT == X {
		goto aB
	}
	aK = 0
	jF = *(*float64)(unsafe.Add(a, uint32(l2)))
	hE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hE == 7 {
		goto ba
	}
	v = aK
bb:
	if v == 0 {
		J = aK
		goto bc
	}
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(c+v)+6)))
	J = dU
bc:
	if J == 0 {
		goto S
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+4185312+J<<2&28)))
	if int32(uint32(Y)>>16) != J {
		goto S
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	dV = *(*int32)(unsafe.Add(a, uint32(c+v)+12))
	aL = c + dV
	aM = Y & 65535
	aN = 3
	aO = aM << (uint(aN) % 32)
	jG = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	*(*float64)(unsafe.Add(a, uint32(aL+aO+Y&65528)+8)) = jG
	*(*uint8)(unsafe.Add(a, uint32(aL+aM+aO&524224))) = uint8(bT)
	if uint32(base.I32_wrap_i64(bT)) < uint32(aN) {
		goto T
	}
	Fn10056(m, v)
	a = m.M
T:
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = hK
	aP = 0
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	jH = *(*float64)(unsafe.Add(a, uint32(l3)))
	jI = *(*float64)(unsafe.Add(a, uint32(l2)))
	hL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hL == 7 {
		goto bd
	}
	w = aP
be:
	if w == 0 {
		K = aP
		goto bf
	}
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	K = dX
bf:
	if K == 0 {
		goto U
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+4185384+K<<2&28)))
	if int32(uint32(Z)>>16) != K {
		goto U
	}
	dY = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	aQ = c + dY
	aR = Z & 65535
	aS = 3
	aT = aR << (uint(aS) % 32)
	*(*float64)(unsafe.Add(a, uint32(aQ+aT+Z&65528)+8)) = jH
	*(*uint8)(unsafe.Add(a, uint32(aQ+aR+aT&524224))) = uint8(bU)
	if uint32(base.I32_wrap_i64(bU)) < uint32(aS) {
		goto V
	}
	Fn10056(m, w)
	a = m.M
V:
	hQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = hR
	bV = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(bV+-1) {
		goto bg
	}
	cw = *(*float64)(unsafe.Add(a, uint32(l0)))
	cx = float64(0)
	if base.F64_gt(cw, cx)|base.F64_lt(cw, cx) != 1 {
		e = g
		goto b
	}
	s = g
	goto e
am:
	eI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = eL
	cQ = Fn10149(m, b+1792, b+1776)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if cQ != -1 {
		s = e
		goto e
	}
	goto x
j:
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = a9
	goto k
aC:
	if C&-129 != 67 {
		goto bh
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = eT
	Fn9060(m, b+4448, b+1728, b+1712)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = eV
	goto l
E:
	if base.F64_gt(e, float64(0)) != 0 {
		goto bi
	}
	ar = 0
bj:
	h = ar
	goto aD
bi:
	ar = -1
	goto bj
F:
	eM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = eP
	Fn9878(m, b+2304, b+1696, b+1680)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto l
aE:
	if l&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto k
bh:
	eW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = eZ
	Fn9878(m, b+4448, b+1760, b+1744)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = e1
	goto l
aG:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bj
	Fn10157(m, b+4448, b+1632, 96720, 6236016)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	jp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = jp
	bl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = bl
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fm
	Fn9870(m, b+2272, b+1616, b+1600, b+1584)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto aJ
G:
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bf
	Fn10157(m, b+2224, b+1536, 96720, 4184448)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bh
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fh
	Fn9870(m, b+2256, b+1520, b+1504, b+1488)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	goto aI
aH:
	if be == 0 {
		goto H
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fd
	c0 = Fn10003(m, b+1552)
	a = m.M
	if c0 == 0 {
		goto H
	}
	goto G
m:
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fB
	Fn10157(m, b+4448, b+1408, 463288, 4184592)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fF
	Fn10157(m, b+4448, b+1392, 463288, 4184664)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bm
	fG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = fG
	if base.I32_wrap_i64(bm) != 72 {
		goto bk
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = 1
	jr = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	dc = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(jr))))
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = base.F64_convert_i32_u(dc)
	R = b + 2256
W:
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 1
	js = *(*float64)(unsafe.Add(a, uint32(R)))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_add(js, float64(-1))
bl:
	at = *(*int32)(unsafe.Add(a, uint32(b)+2296))
	if at != 72 {
		goto bm
	}
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	if fO != 1 {
		goto o
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	if base.F64_gt(y, float64(-1)) == 0 {
		goto X
	}
	if base.F64_lt(y, float64(4.294967296e+09)) == 0 {
		goto X
	}
	i = base.I32_trunc_sat_f64_u(y)
bn:
	if 2147483646 < uint32(i) {
		goto Y
	}
	if base.F64_ne(y, base.F64_convert_i32_u(i)) != 0 {
		goto Y
	}
	jt = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	av = base.I32_trunc_sat_f64_u(jt)
	S = c + av
	dg = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(dg) <= uint32(i) {
		goto p
	}
	dh = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if uint32(dh) <= uint32(i) {
		goto p
	}
	di = *(*int32)(unsafe.Add(a, uint32(S)+4))
	n = *(*int64)(unsafe.Add(a, uint32(c+di+i<<3)))
	if n == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(n) {
		goto bo
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = n
q:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bq
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = f8
	if base.I32_wrap_i64(bq) != 0 {
		goto bp
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_convert_i32_u(av)
	br = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = br
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = f9
	Fn9424(m, b+2208, b+1216, i)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
bp:
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = gb
r:
	bs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ck = *(*float64)(unsafe.Add(a, uint32(l2)))
	cl = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	if bt != 1 {
		goto bq
	}
	if bs != 1 {
		goto c
	}
	if base.F64_ne(cl, ck) != 0 {
		goto c
	}
	goto d
br:
	if base.I32_wrap_i64(ad) != 1 {
		goto m
	}
	if base.I32_trunc_sat_f64_u(ci) == 0 {
		goto c
	}
	goto m
aK:
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = fy
	Fn9872(m, b+4448, b+1424)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = ad
	fz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = fz
	ci = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	if ad != 1 {
		goto br
	}
	cj = ci
	goto aL
bk:
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fI
	Fn9872(m, b+4448, b+1376)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = ae
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = fJ
	if base.I32_wrap_i64(ae) != 4 {
		goto bs
	}
	bn = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bn
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fL
	bo = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bn
	Fn9070(m, b+2240, 1, b+1344, b+1328)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto bl
bs:
	if ae == 1 {
		R = b + 2256
		goto W
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fN
	Fn9067(m, b+4448, b+1360)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	R = b + 4448
	goto W
p:
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = bp
	goto q
o:
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = f5
	Fn9878(m, b+4448, b+1280, b+1264)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = f7
	goto r
bm:
	if at&-129 != 67 {
		goto o
	}
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	if fV != 1 {
		goto o
	}
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = fZ
	Fn9060(m, b+4448, b+1312, b+1296)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = f1
	goto r
X:
	if base.F64_gt(y, float64(0)) != 0 {
		goto bt
	}
	au = 0
bu:
	i = au
	goto bn
bt:
	au = -1
	goto bu
Y:
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = fS
	Fn9878(m, b+4448, b+1248, b+1232)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	fT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = fU
	goto r
bo:
	if n&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto q
bq:
	aw = base.I32_wrap_i64(bs)
	T = base.I32_wrap_i64(bt)
	if T&-129 != 67 {
		goto bv
	}
	if aw&-129 == 67 {
		goto bw
	}
bv:
	if T != aw {
		goto c
	}
	if T != 4 {
		goto bx
	}
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = gf
	dn = Fn10146(m, b+1200, b+1184)
	a = m.M
	if dn != 0 {
		goto c
	}
	goto d
bw:
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = gj
	do = Fn10130(m, b+1168, b+1152)
	a = m.M
	if do != 0 {
		goto d
	}
	goto c
bx:
	if base.I32_trunc_sat_f64_u(cl) != base.I32_trunc_sat_f64_u(ck) {
		goto c
	}
	goto d
aM:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bA
	Fn10157(m, b+2176, b+1120, 96720, 6236088)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = gH
	Fn9876(m, b+4448, b+1104, b+1088, b+1072, b+1056)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	gI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = gJ
	goto d
I:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bx
	Fn10157(m, b+4448, b+1008, 96720, 4184808)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	jv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = jv
	bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bz
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bz
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gx
	Fn9876(m, b+4448, b+992, b+976, b+960, b+944)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = gz
	goto aO
aN:
	if bw == 0 {
		goto J
	}
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = gq
	dq = Fn10003(m, b+1024)
	a = m.M
	if dq == 0 {
		goto J
	}
	goto I
K:
	Fn10017(m, 42, 96968)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	if bI == 0 {
		goto L
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = g0
	dz = Fn10003(m, b+816)
	a = m.M
	if dz != 0 {
		e = g
		goto b
	}
	goto L
M:
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = g6
	Fn8811(m, b+4448, b+784, b+768)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto n
aS:
	if bJ == 0 {
		goto n
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = g2
	dA = Fn10003(m, b+800)
	a = m.M
	if dA == 0 {
		goto n
	}
	goto M
N:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	s = g
	goto e
aT:
	if bM == 0 {
		goto O
	}
	hb = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hc
	dE = Fn10003(m, b+704)
	a = m.M
	if dE == 0 {
		goto O
	}
	goto N
aU:
	D = base.I32_trunc_sat_f64_u(jy)
	goto aV
P:
	hf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = hg
	Fn9162(m, b+4448, b+688, 464968, 4185096)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto aX
aY:
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hj
	Fn9872(m, b+4448, b+672)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = hl
	goto aZ
a0:
	if bO == 0 {
		e = g
		goto b
	}
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hn
	dL = Fn10003(m, b+656)
	a = m.M
	if dL == 0 {
		e = g
		goto b
	}
	goto a1
a2:
	F = base.I32_trunc_sat_f64_u(jB)
	goto a3
Q:
	hs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ht
	Fn9162(m, b+4448, b+640, 465112, 4185168)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto a5
a6:
	H = base.I32_trunc_sat_f64_u(jD)
	goto a7
R:
	hw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hx
	Fn9162(m, b+4448, b+624, 464968, 4185240)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto a9
ba:
	v = base.I32_trunc_sat_f64_u(jF)
	goto bb
S:
	hF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = hI
	Fn9166(m, b+4448, b+560, 464968, b+544, 4185312, 1)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	goto T
bd:
	w = base.I32_trunc_sat_f64_u(jI)
	goto be
U:
	hM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hP
	Fn9166(m, b+4448, b+528, 441984, b+512, 4185384, 1)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	goto V
bg:
	if bV == 0 {
		e = g
		goto b
	}
	hS = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hT
	d0 = Fn10003(m, b+496)
	a = m.M
	if d0 == 0 {
		e = g
		goto b
	}
	s = g
	goto e
ap:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b4
	Fn10157(m, b+4448, b+464, 96720, 6236160)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	iu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = iv
	b6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = b6
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = f
	iw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ix = *(*int64)(unsafe.Add(a, uint32(l3)))
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = iy
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ix
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = iw
	Fn9878(m, b+2144, b+448, b+432)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = iE
	Fn9870(m, b+4448, b+416, b+400, b+384)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	iF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = iG
	goto aw
y:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bZ
	Fn10157(m, b+4448, b+336, 96720, 4185528)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = b1
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aU != 72 {
		goto by
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto Z
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto Z
	}
	j = base.I32_trunc_sat_f64_u(f)
bz:
	if 2147483646 < uint32(j) {
		goto aa
	}
	if base.F64_ne(f, base.F64_convert_i32_u(j)) != 0 {
		goto aa
	}
	jK = *(*float64)(unsafe.Add(a, uint32(l3)))
	aW = base.I32_trunc_sat_f64_u(jK)
	aa = c + aW
	d4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(d4) <= uint32(j) {
		goto f
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if uint32(d5) <= uint32(j) {
		goto f
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	o = *(*int64)(unsafe.Add(a, uint32(c+d6+j<<3)))
	if o == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(o) {
		goto bA
	}
	ag = 1
	ah = base.F64_reinterpret_i64(o)
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = ag
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = ah
s:
	im = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ir
	Fn9870(m, b+4448, b+208, b+192, b+176)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	is = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = it
	goto av
aq:
	if bY == 0 {
		goto z
	}
	hY = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hZ
	d2 = Fn10003(m, b+352)
	a = m.M
	if d2 == 0 {
		goto z
	}
	goto y
by:
	if aU&-129 != 67 {
		goto bB
	}
	h9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ic
	Fn9060(m, b+4448, b+288, b+272)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	id = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = ie
	goto s
Z:
	if base.F64_gt(f, float64(0)) != 0 {
		goto bC
	}
	aV = 0
bD:
	j = aV
	goto bz
bC:
	aV = -1
	goto bD
aa:
	h3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h6
	Fn9878(m, b+4448, b+256, b+240)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = h8
	goto s
f:
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(aW)
	b3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b3
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h1
	Fn9424(m, b+4448, b+224, j)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	jM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	ag = h2
	ah = jM
	goto ab
bA:
	if o&4398046511104 == 0 {
		goto bE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	jL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	af = h0
	cA = jL
bF:
	if base.I32_wrap_i64(af) != 0 {
		ag = af
		ah = cA
		goto ab
	}
	goto f
bE:
	af = int64(uint64(o)>>43) & 255
	cA = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto bF
bB:
	ig = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ij
	Fn9878(m, b+4448, b+320, b+304)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	ik = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = il
	goto s
g:
	b7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = b7
	goto h
ar:
	if aX&-129 != 67 {
		goto bG
	}
	iN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = iQ
	Fn9060(m, b+4448, b+128, b+112)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	iR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = iS
	goto i
A:
	if base.F64_gt(f, float64(0)) != 0 {
		goto bH
	}
	aY = 0
bI:
	k = aY
	goto as
bH:
	aY = -1
	goto bI
B:
	iH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iK
	Fn9878(m, b+4448, b+96, b+80)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	iL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = iM
	goto i
at:
	if p&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto h
bG:
	iT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = iW
	Fn9878(m, b+4448, b+160, b+144)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	iX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = iY
	goto i
ax:
	Fn10017(m, 42, 96824)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	x = base.I32_trunc_sat_f64_u(jO)
	goto az
C:
	jf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b))) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ji
	Fn9166(m, b+4448, b+16, 441984, b, 4185600, 1)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	goto D
	goto D
}
func Fn5642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var cK, b, cL, cM, cN, cO, cP, d, r, cQ, A, G, cR, g, af, cS int32
	var cT, cU, cV, cW, cX, cY, cZ, c0, ag, L, h, ah, c1, c2, ai, c3 int32
	var N, c4, c5, c6, aj, c7, c8, c9, da, db, dc, dd, ak, s, al, de int32
	var df, dg, dh, di, dj, dk, am, e, dl, an, dm, dn, do, dp, dq, dr int32
	var ds, dt, du, dv, dw, dx, dy, O, dz, ao, i, dA, dB, ap, dC, dD int32
	var aq, l, dE, dF, ar, dG, dH, dI, dJ, as, dK, dL, dM, at, dN, dO int32
	var dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, au, P, f, av int32
	var d1, d2, aw, d3, Q, d4, d5, d6, ax, ay, d7, d8, d9, B, j, ea int32
	var eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, H, eo, ep int32
	var eq, er, az, t, aA, es, et, eu, ev int32
	var c, ew, ex, ey, ez, eA, eB, eC, eD, eE, aB, aC, u, aD, eF, eG int64
	var eH, eI, eJ, eK, eL, eM, aE, eN, eO, eP, eQ, eR, eS, eT, eU, aF int64
	var aG, aH, aI, eV, R, aJ, aK, aL, aM, eW, S, aN, aO, aP, aQ, eX int64
	var T, aR, aS, eY, eZ, e0, e1, U, aT, aU, aV, e2, e3, aW, aX, n int64
	var e4, e5, e6, e7, o, aY, aZ, e8, e9, fa, fb, fc, a0, a1, fd, fe int64
	var ff, fg, a2, a3, fh, fi, a4, fj, a5, a6, fk, fl, fm, fn, fo, fp int64
	var fq, fr, fs, ft, fu, fv, a7, fw, fx, fy, fz, fA, a8, a9, v, ba int64
	var fB, fC, bb, bc, w, bd, be, bf, x, bg, bh, bi, y, bj, fD, fE int64
	var fF, fG, fH, fI, bk, fJ, fK, fL, bl, bm, V, W, fM, fN, fO, fP int64
	var k, fQ, fR, fS, fT, fU, fV, fW, fX, bn, bo, X, Y, bp, bq, fY int64
	var fZ, f0, f1, f2, f3, br, bs, f4, f5, I, bt, f6, bu, bv, f7, f8 int64
	var bw, bx, f9, by, ga, gb, gc, gd, ge, gf, gg, bz, gh, gi, gj, gk int64
	var gl, gm, gn, gp, gq, gr, gs, gt, gu, C, bA, bB, bC, Z, aa, gv int64
	var gw, gx, gy, gz, gA, J, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK int64
	var bD, gL, gM, bE, bF, ab, ac, gN, gO, gP, gQ, gR, gS, bG, bH, bI int64
	var gT, gU, gV, gW, gX, gY, gZ, K, g0, g1, g2, g3, g4, g5, g6, g7 int64
	var bJ, bK, bL, bM, g8, g9, bN, z, bO, bP, bQ, bR, ha, hb, bS, bT int64
	var p, hc, hd, he, hf, q, bU, bV, hg, hh, hi, hj, hk, bW, bX, hl int64
	var bY, hm, hn, ho, bZ, b0, hp, hq, b1, hr, hs, b2, b3, b4, b5, ht int64
	var hu, hv, hw, b6, b7, b8, b9, hx, hy, hz, hA, hB, hC, hD, hE, ca int64
	var cb, cc, cd, hF, hG, hH, hI, ce, hJ, hK, hL, hM, cf, hN, hO, hP int64
	var hQ, cg, ch, hR, hS, ci, cj, hT, hU, hV, hW, hX, hY, hZ, h0, h1 int64
	var h2, h3, h4, ck, cl, h5, cm, h6, cn, co, cp, cq, h7, h8, h9, ia int64
	var ib, ic, cr, cs, id, ie, ct, ig, ih, ii, ij, ik, il, im, in, io int64
	var ip, iq int64
	var ad, ir, is, cu, cv, D, E, F, it, iu, cw, cx, iv, iw, ix, iy float64
	var iz, iA, iB, iC, iD, iE, iF, iG, iH, ae, iI, cy, iJ, iK, cz, iL float64
	var iM, cA, cB, iN, iO, cC, cD, iP, cE, cF, cG, cH, cI, cJ, iQ, iR float64
	var iS float64
	cK = m.G0
	b = cK - 5248
	m.G0 = b
	if 33030144 <= uint32(b+3200) {
		goto s
	}
	cL = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(cL-(b+3200)) < 131073 {
		goto s
	}
	Fn8678(m, b+3200)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
s:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = c
	ew = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ex
	Fn10157(m, b+3168, b+2184, 3152, 5229312)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = ez
	Fn10157(m, b+3152, b+2168, 597000, 5229384)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = eB
	Fn10157(m, b+3136, b+2152, 596928, 5229456)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = 37
	ad = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = ad
	eC = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = eD
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	r = d + l1
	eE = int64(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[35]))))
	ir = *(*float64)(unsafe.Add(a, uint32(r)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = ir
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = eE
	aB = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = aB
	aC = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = aC
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = u
	aD = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = u
	Fn8869(m, b+2912, b+2136, b+2120, b+2104)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = eI
	A = b + 2848
	G = b + 2088
	cR = m.G0
	g = cR - 48
	m.G0 = g
	af = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if af == 6 {
		goto H
	}
	if af != 33 {
		goto I
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = eK
	Fn8721(m, g+32, g+16)
	a = m.M
	eL = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g))) = eM
	Fn8779(m, A, g)
	a = m.M
t:
	m.G0 = g + 48
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	if 1 < uint64(aE+-1) {
		goto J
	}
	cu = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	cv = float64(0)
	if base.F64_gt(cu, cv)|base.F64_lt(cu, cv) == 1 {
		goto u
	}
v:
	Fn10017(m, 42, 243456)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
H:
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 2
	cS = *(*int32)(unsafe.Add(a, _consts[0]))
	is = *(*float64)(unsafe.Add(a, uint32(G)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS+base.I32_trunc_sat_f64_u(is))))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+uint32(_consts[37]))))
	*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_convert_i32_u(int32(uint32(cU)>>4) & 1)
	goto t
I:
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(A))) = 0
	goto t
u:
	Fn9120(m, b+3104, 4)
	a = m.M
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = eQ
	Fn10157(m, b+3088, b+2056, 376, 5229528)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = eU
	Fn9306(m, b+2912, b+2040, b+2024)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	aF = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	aG = aF + -1
	if 3 < uint64(aG) {
		goto c
	}
	switch base.I32_wrap_i64(aG) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto K
	}
	aH = base.I64_reinterpret_f64(D)
	if 18444492273895866367 < uint64(aH) {
		goto L
	}
	aI = aH
M:
	R = aI
w:
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = R
	E = *(*float64)(unsafe.Add(a, uint32(l3)))
	aJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aK = aJ + -1
	if 3 < uint64(aK) {
		goto d
	}
	switch base.I32_wrap_i64(aK) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto N
	}
	aL = base.I64_reinterpret_f64(E)
	if 18444492273895866367 < uint64(aL) {
		goto O
	}
	aM = aL
P:
	S = aM
x:
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = S
	F = *(*float64)(unsafe.Add(a, uint32(l4)))
	aN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aO = aN + -1
	if 3 < uint64(aO) {
		goto e
	}
	switch base.I32_wrap_i64(aO) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto Q
	}
	aP = base.I64_reinterpret_f64(F)
	if 18444492273895866367 < uint64(aP) {
		goto R
	}
	aQ = aP
S:
	T = aQ
y:
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = T
	aR = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = aS
	eY = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = aS
	Fn9895(m, b+3120, b+2008, b+1992, b+1976, 3, b+2824)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = e1
	Fn10157(m, b+2912, b+1960, 263232, 5229600)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = U
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = aT
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = aT
	aV = U & 4294967295
	if aV == 72 {
		goto T
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = e3
	Fn9115(m, b+2912, b+1944)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = aW
	Fn10116(m, b+1928)
	a = m.M
T:
	it = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	ag = base.I32_trunc_sat_f64_u(it)
	L = d + ag
	h = 0
U:
	if aV != 72 {
		goto V
	}
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	if ah <= h {
		goto f
	}
	if uint32(ah) <= uint32(h) {
		goto g
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if uint32(c1) <= uint32(h) {
		goto g
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	n = *(*int64)(unsafe.Add(a, uint32(d+c2+h<<3)))
	if n == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(n) {
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = n
h:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = cl
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = h5
	if base.I32_wrap_i64(cl) != 0 {
		goto X
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2808)) = base.F64_convert_i32_u(ag)
	cm = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cm
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h6
	Fn9424(m, b+3072, b+152, h)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
X:
	H = h + 1
i:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = cn
	cp = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cq
	Fn10157(m, b+3056, b+136, 135424, 5229672)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ia
	Fn10157(m, b+3024, b+120, 183536, 5229744)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = ic
	cr = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = cr
	cs = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cs
	Fn3499(m, b+2912, l1, b+104)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	iQ = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	id = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	Fn5625(m, b+2992, l1)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	az = 2
	Fn9120(m, b+2976, az)
	a = m.M
	iR = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	t = d + base.I32_trunc_sat_f64_u(iR)
	*(*uint8)(unsafe.Add(a, uint32(t)+16)) = uint8(id)
	*(*float64)(unsafe.Add(a, uint32(t)+24)) = iQ
	iS = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	*(*float64)(unsafe.Add(a, uint32(t)+32)) = iS
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*uint8)(unsafe.Add(a, uint32(t)+17)) = uint8(ie)
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(az)
	aA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38])))
	if aA != 0 {
		goto Y
	}
	es = Fn10115(m, 684472)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2760)) = base.F64_convert_i32_u(es)
	ct = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ct
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ii
	Fn9394(m, b+2912, b+88, 2441976, b+72)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
Z:
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iq
	Fn9876(m, b+2912, b+56, b+40, b+24, b+8)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	h = H
	goto U
J:
	if aE == 0 {
		goto v
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = eO
	cV = Fn10003(m, b+2072)
	a = m.M
	if cV == 0 {
		goto v
	}
	goto u
c:
	R = aF<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(D)) | -2251799813685248
	goto w
K:
	if base.F64_ge(D, float64(0)) == 0 {
		goto aa
	}
	if base.F64_lt(D, float64(4.294967296e+09)) != 0 {
		goto c
	}
aa:
	eV = Fn9997(m, D)
	a = m.M
	R = eV
	goto w
L:
	aI = 9221120237041090560
	goto M
d:
	S = aJ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(E)) | -2251799813685248
	goto x
N:
	if base.F64_ge(E, float64(0)) == 0 {
		goto ab
	}
	if base.F64_lt(E, float64(4.294967296e+09)) != 0 {
		goto d
	}
ab:
	eW = Fn9997(m, E)
	a = m.M
	S = eW
	goto x
O:
	aM = 9221120237041090560
	goto P
e:
	T = aN<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(F)) | -2251799813685248
	goto y
Q:
	if base.F64_ge(F, float64(0)) == 0 {
		goto ac
	}
	if base.F64_lt(F, float64(4.294967296e+09)) != 0 {
		goto e
	}
ac:
	eX = Fn9997(m, F)
	a = m.M
	T = eX
	goto y
R:
	aQ = 9221120237041090560
	goto S
g:
	ck = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = ck
	goto h
f:
	fa = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	if fa != 0 {
		goto ad
	}
	iv = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	if base.I32_trunc_sat_f64_u(iv) == 0 {
		goto ae
	}
ad:
	Fn10117(m)
	a = m.M
	fb = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = fc
	Fn9116(m, b+2912, b+1880)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
ae:
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = a0
	a1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = a1
	Fn392(m, b+2912, l1, b+1864)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fg
	Fn10157(m, b+2912, b+1848, 111736, 5229888)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = a2
	fh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fi
	Fn10157(m, b+2912, b+1832, 111736, 5229960)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = a4
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = fj
	if a4 != 1 {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 1
	iw = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = base.F64_add(iw, float64(1))
ag:
	fo = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = fp
	Fn3499(m, b+2912, l1, b+1784)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = fr
	ak = 2
	Fn9120(m, b+2912, ak)
	a = m.M
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = ft
	ix = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	s = d + base.I32_trunc_sat_f64_u(ix)
	iy = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	*(*float64)(unsafe.Add(a, uint32(s)+24)) = iy
	fu = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*uint8)(unsafe.Add(a, uint32(s)+16)) = uint8(fu)
	iz = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	*(*float64)(unsafe.Add(a, uint32(s)+32)) = iz
	fv = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*uint8)(unsafe.Add(a, uint32(s)+17)) = uint8(fv)
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(ak)
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39])))
	if al != 0 {
		goto ah
	}
	de = Fn10115(m, 684592)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2712)) = base.F64_convert_i32_u(de)
	a7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = a7
	fw = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fy
	Fn9394(m, b+2912, b+1768, 2442192, b+1752)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
ai:
	fz = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = fA
	a8 = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = a8
	a9 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = a9
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = v
	ba = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = v
	Fn8869(m, b+2912, b+1736, b+1720, b+1704)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = fC
	bb = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = bb
	bc = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = bc
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = w
	bd = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = w
	Fn8869(m, b+3008, b+1688, b+1672, b+1656)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	be = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = be
	bf = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = bf
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = x
	bg = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = x
	Fn9121(m, b+2912, b+1640, b+1624, b+1608)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	bh = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bh
	bi = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = bi
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = y
	bj = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = y
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	iA = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	Fn8869(m, b+2992, b+1592, b+1576, b+1560)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = 37
	iB = *(*float64)(unsafe.Add(a, uint32(r)+uint32(_consts[40])))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[41]))))
	am = 8
	Fn9120(m, b+2960, am)
	a = m.M
	iC = *(*float64)(unsafe.Add(a, uint32(b)+2960))
	e = d + base.I32_trunc_sat_f64_u(iC)
	iD = *(*float64)(unsafe.Add(a, uint32(b)+3168))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = iD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(fE)
	iE = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = iE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(fF)
	iF = *(*float64)(unsafe.Add(a, uint32(b)+3024))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = iF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(fG)
	iG = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = iG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = iA
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(fH)
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(fD)
	dl = 7
	*(*uint8)(unsafe.Add(a, uint32(e)+21)) = uint8(dl)
	iH = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	*(*float64)(unsafe.Add(a, uint32(e)+72)) = iH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*uint8)(unsafe.Add(a, uint32(e)+22)) = uint8(fI)
	*(*uint8)(unsafe.Add(a, uint32(e)+23)) = uint8(dk)
	*(*float64)(unsafe.Add(a, uint32(e)+80)) = iB
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(am)
	an = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	if an != 0 {
		goto aj
	}
	dm = Fn10115(m, 684624)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2504)) = base.F64_convert_i32_u(dm)
	bk = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bk
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = fL
	Fn9394(m, b+2912, b+1544, 2442264, b+1528)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
ak:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bl
	Fn10157(m, b+2912, b+1512, 683400, 5230032)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = V
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fP
	Fn9870(m, b+2912, b+1496, b+1480, b+1464)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(b)+2952))
	if dq == 6 {
		goto al
	}
	dr = *(*int32)(unsafe.Add(a, _consts[43]))
	ds = Fn10113(m, dr+8261, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = base.F64_convert_i32_u(ds)
al:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = k
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fR
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = k
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fX
	Fn2540(m, b+2912, b+1448, l1, b+1432, b+1416, b+1400, b+1384, b+1368)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = bo
	Fn10157(m, b+2912, b+1352, 683416, 5231616)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = Y
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = X
	bq = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = X
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bp
	Fn9876(m, b+2912, b+1336, b+1320, b+1304, b+1288)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = f3
	Fn10157(m, b+2912, b+1272, 626448, 5231688)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = br
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = f5
	Fn9900(m, b+2912, b+1256, b+1240)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = ad
	ae = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	I = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	bt = int64(*(*uint8)(unsafe.Add(a, uint32(r)+1120)))
	iI = *(*float64)(unsafe.Add(a, uint32(r)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = iI
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bt
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = f6
	Fn10157(m, b+2912, b+1224, 487464, 5231760)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = bu
	if base.B2i32(I == 0) == 0 {
		goto am
	}
	cy = float64(0)
an:
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = cy
	O = Fn10106(m, 0, 2)
	a = m.M
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = f8
	Fn10157(m, b+2912, b+1208, 128032, 5231832)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bw
	ao = 3
	Fn9120(m, b+3040, ao)
	a = m.M
	iJ = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	i = d + base.I32_trunc_sat_f64_u(iJ)
	dA = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(dA)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4688354277037441024
	iK = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = iK
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(f9)
	dB = 7
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(dB)
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	if ap != 0 {
		goto ao
	}
	dC = Fn10115(m, 684824)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2440)) = base.F64_convert_i32_u(dC)
	by = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = by
	ga = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = gc
	Fn9394(m, b+2912, b+1192, 2442408, b+1176)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
ap:
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ge
	Fn10112(m, O, 0, b+1160)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+O))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = 72
	cz = base.F64_convert_i32_u(O)
	*(*float64)(unsafe.Add(a, uint32(b)+3024)) = cz
	aq = 3
	Fn9120(m, b+2912, aq)
	a = m.M
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = gg
	iL = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	l = d + base.I32_trunc_sat_f64_u(iL)
	dE = 195
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(dE)
	dF = 18439
	*(*uint16)(unsafe.Add(a, uint32(l)+17)) = uint16(dF)
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4694129049545474048
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(l)+40)) = cz
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	if ar != 0 {
		goto aq
	}
	dG = Fn10115(m, 684864)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2424)) = base.F64_convert_i32_u(dG)
	bz = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bz
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = gj
	Fn9394(m, b+2912, b+1144, 2442480, b+1128)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
ar:
	gk = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = gs
	Fn9876(m, b+2912, b+1112, b+1096, b+1080, b+1064)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = gu
	Fn10157(m, b+2912, b+1048, 263232, 5231904)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = C
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = bA
	if C == 0 {
		goto z
	}
	iM = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	as = base.I32_trunc_sat_f64_u(iM)
	if C != 7 {
		goto as
	}
	if as == 0 {
		goto z
	}
as:
	dK = 0
	dL = *(*int32)(unsafe.Add(a, _consts[43]))
	dM = Fn10113(m, dL+8260, dK)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(dM)
	at = base.I32_wrap_i64(C)
	if at == 81 {
		goto at
	}
	if at != 72 {
		goto au
	}
	dN = *(*int32)(unsafe.Add(a, uint32(d+as)+12))
	if dN == 0 {
		goto av
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bB
	Fn10157(m, b+2912, b+888, 97256, 5232120)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = Z
	gv = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gy
	Fn9870(m, b+2912, b+872, b+856, b+840)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = gA
aw:
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = gI
A:
	bJ = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = bJ
	bK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bK
	bL = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = bL
	bM = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bL
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = g9
	Fn8869(m, b+2928, b+712, b+696, b+680)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	bN = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = bN
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = z
	bO = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = z
	bP = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = z
	Fn8869(m, l0, b+664, b+648, b+632)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = ae
	bQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = I
	bR = I & 4294967295
	if bR == 72 {
		goto ax
	}
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hb
	Fn9115(m, b+2912, b+616)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bS
	Fn10116(m, b+600)
	a = m.M
ax:
	au = base.I32_trunc_sat_f64_u(ae)
	P = d + au
	f = 0
b:
	if bR != 72 {
		goto ay
	}
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	if av <= f {
		goto j
	}
	if uint32(av) <= uint32(f) {
		goto k
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if uint32(d1) <= uint32(f) {
		goto k
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	p = *(*int64)(unsafe.Add(a, uint32(d+d2+f<<3)))
	if p == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(p) {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = p
l:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = bX
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = hl
	if base.I32_wrap_i64(bX) != 0 {
		goto aA
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2280)) = base.F64_convert_i32_u(au)
	bY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bY
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = hm
	Fn9424(m, b+2912, b+536, f)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = ho
aA:
	B = b + 3088
	j = f + 1
m:
	bZ = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = bZ
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hq
	Fn8778(m, b+2248, b+520)
	a = m.M
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	if 1 < uint64(b1+-1) {
		goto aB
	}
	cE = *(*float64)(unsafe.Add(a, uint32(b)+2248))
	cF = float64(0)
	if base.F64_gt(cE, cF)|base.F64_lt(cE, cF) == 1 {
		goto B
	}
C:
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = hE
	Fn10157(m, b+2912, b+376, 183536, 5232408)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ca
	Fn10157(m, b+2912, b+360, 111736, 5232480)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = cd
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hG
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cc
	Fn8803(m, b+2912, b+344, b+328)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = hI
aC:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	if 1 < uint64(ce+-1) {
		goto aD
	}
	cG = *(*float64)(unsafe.Add(a, uint32(b)+3088))
	cH = float64(0)
	if base.F64_gt(cG, cH)|base.F64_lt(cG, cH) != 1 {
		f = j
		goto b
	}
aE:
	hL = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hM
	Fn8778(m, b+2216, b+296)
	a = m.M
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	if 1 < uint64(cf+-1) {
		goto aF
	}
	cI = *(*float64)(unsafe.Add(a, uint32(b)+2216))
	cJ = float64(0)
	if base.F64_gt(cI, cJ)|base.F64_lt(cI, cJ) == 1 {
		goto D
	}
E:
	hZ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h2
	Fn8871(m, b+2912, b+184, b+168)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = h4
	f = j
	goto b
V:
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = e5
	Fn9207(m, b+2912, b+1912)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = e7
	iu = *(*float64)(unsafe.Add(a, uint32(b)+3136))
	N = d + base.I32_trunc_sat_f64_u(iu)
	c4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(c4) < 3 {
		goto n
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if uint32(c5) <= 2 {
		goto n
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	o = *(*int64)(unsafe.Add(a, uint32(d+c6)+16))
	if o == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(o) {
		goto aG
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = o
o:
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	if 1 < uint64(aZ+-1) {
		goto aH
	}
	cw = *(*float64)(unsafe.Add(a, uint32(b)+2792))
	cx = float64(0)
	if base.F64_gt(cw, cx)|base.F64_lt(cw, cx) != 1 {
		H = h
		goto i
	}
	goto f
W:
	if n&4398046511104 != 0 {
		ai = b + 2912
		*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ai))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto h
n:
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = aY
	goto o
aG:
	if o&4398046511104 != 0 {
		aj = b + 2792
		*(*int64)(unsafe.Add(a, uint32(aj)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aj))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto o
aH:
	if aZ == 0 {
		H = h
		goto i
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = e9
	c7 = Fn10003(m, b+1896)
	a = m.M
	if c7 == 0 {
		H = h
		goto i
	}
	goto f
af:
	a5 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = a5
	a6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = a6
	fk = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = fl
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = a6
	Fn9558(m, b+2912, b+1816, b+1800)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = fn
	goto ag
ah:
	*(*uint16)(unsafe.Add(a, uint32(s)+6)) = uint16(al)
	goto ai
aj:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(an)
	goto ak
am:
	cy = base.F64_convert_i32_u(base.B2i32(I != 7) | base.B2i32(base.I32_trunc_sat_f64_u(ae) != 0))
	goto an
ao:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(ap)
	goto ap
aq:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(ar)
	goto ar
F:
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = g7
	goto A
p:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = K
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = g3
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = K
	Fn9106(m, b+2912, b+936, b+920, b+904)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = g5
	goto F
z:
	Fn10017(m, 42, 97192)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
au:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bG
	Fn10157(m, b+2912, b+776, 97256, 6281880)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	iN = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = iN
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bI
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gX
	Fn9870(m, b+2912, b+760, b+744, b+728)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = gZ
	goto A
at:
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = gK
	Fn8778(m, b+2392, b+1032)
	a = m.M
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	if 1 < uint64(bD+-1) {
		goto aI
	}
	cA = *(*float64)(unsafe.Add(a, uint32(b)+2392))
	cB = float64(0)
	if base.F64_gt(cA, cB)|base.F64_lt(cA, cB) == 1 {
		goto G
	}
	goto p
av:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = J
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gE
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = J
	Fn8733(m, b+2912, b+824, b+808, b+792)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = gG
	goto aw
G:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bE
	Fn10157(m, b+2912, b+1000, 97256, 5232192)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ab
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gQ
	Fn9870(m, b+2912, b+984, b+968, b+952)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = gS
	goto F
aI:
	if bD == 0 {
		goto p
	}
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gM
	dR = Fn10003(m, b+1016)
	a = m.M
	if dR == 0 {
		goto p
	}
	goto G
k:
	bW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = bW
	goto l
j:
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	if hi != 0 {
		goto aJ
	}
	iP = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	if base.I32_trunc_sat_f64_u(iP) == 0 {
		goto aK
	}
aJ:
	Fn10117(m)
	a = m.M
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hk
	Fn9116(m, b+2912, b+552)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
aK:
	m.G0 = b + 5248
	return
ay:
	hc = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hd
	Fn9207(m, b+2912, b+584)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	he = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = hf
	iO = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	Q = d + base.I32_trunc_sat_f64_u(iO)
	d4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(d4) < 3 {
		goto q
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if uint32(d5) <= 2 {
		goto q
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	q = *(*int64)(unsafe.Add(a, uint32(d+d6)+16))
	if q == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(q) {
		goto aL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = q
r:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	if 1 < uint64(bV+-1) {
		goto aM
	}
	cC = *(*float64)(unsafe.Add(a, uint32(b)+2264))
	cD = float64(0)
	if base.F64_gt(cC, cD)|base.F64_lt(cC, cD) != 1 {
		B = b + 3008
		j = f
		goto m
	}
	goto j
az:
	if p&4398046511104 != 0 {
		aw = b + 2912
		*(*int64)(unsafe.Add(a, uint32(aw)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aw))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto l
q:
	bU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bU
	goto r
aL:
	if q&4398046511104 != 0 {
		ax = b + 2264
		*(*int64)(unsafe.Add(a, uint32(ax)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ax))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2264)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto r
aM:
	ay = b + 3008
	if bV == 0 {
		B = ay
		j = f
		goto m
	}
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hh
	d7 = Fn10003(m, b+568)
	a = m.M
	if d7 == 0 {
		B = ay
		j = f
		goto m
	}
	goto j
B:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = b3
	b4 = 4686342583075471360
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = b4
	b5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b5
	Fn9303(m, b+2912, b+488, b+472, -1535856657)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hw
	Fn10157(m, b+2912, b+456, 183536, 5232264)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b6
	Fn10157(m, b+2912, b+440, 111736, 5232336)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = b9
	hx = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = hA
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = b8
	Fn9870(m, b+2912, b+424, b+408, b+392)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = hC
	goto aC
aB:
	if b1 == 0 {
		goto C
	}
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = hs
	ea = Fn10003(m, b+504)
	a = m.M
	if ea == 0 {
		goto C
	}
	goto B
aD:
	if ce == 0 {
		f = j
		goto b
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hK
	ei = Fn10003(m, b+312)
	a = m.M
	if ei == 0 {
		f = j
		goto b
	}
	goto aE
D:
	hP = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = hQ
	cg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = cg
	ch = 4676515423024316416
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = ch
	hR = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	hS = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hS
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hR
	Fn9303(m, b+2912, b+264, b+248, -130334799)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ci
	hT = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	hU = *(*int64)(unsafe.Add(a, uint32(l0)))
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hW
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hU
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hT
	Fn9870(m, b+2912, b+232, b+216, b+200)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = hY
	f = j
	goto b
aF:
	if cf == 0 {
		goto E
	}
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = hO
	ej = Fn10003(m, b+280)
	a = m.M
	if ej == 0 {
		goto E
	}
	goto D
Y:
	*(*uint16)(unsafe.Add(a, uint32(t)+6)) = uint16(aA)
	goto Z
}
func Fn6256(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, t, df, dg, dh, di, dj, dk, I, aX, dl, dm, dn, do, dp, dq int64
	var dr, ds, dt, du, dv, dw, dx, dy, aY, dz, dA, u, J, aZ, dB, dC int64
	var dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, a0 int64
	var dS, dT, a1, a2, a3, a4, dU, dV, dW, a5, a6, dX, dY, dZ, d0, d1 int64
	var d2, d3, d4, d5, d6, d7, d8, d9, ea, a7, a8, eb, ec, ed, ee, ef int64
	var a9, eg, eh, ei, ej, ek, el, em, en, eo, ep, K, eq, er, es, et int64
	var eu, ev, ba, ew, ex, ey, ez, eA, eB, eC, eD, bb, bc, eE, eF, eG int64
	var eH, eI, eJ, bd, eK, eL, be, bf, bg, bh, eM, eN, eO, eP, eQ, eR int64
	var bi, bj, eS, eT, bk, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4 int64
	var e5, e6, e7, e8, bl, bm, e9, fa, fb, fc, bn, fd, fe, ff, fg, fh int64
	var bo, fi, fj, fk, fl, fm, fn, fo, bp, bq, ae, fp, fq, fr, af, fs int64
	var br, ft, fu, fv, fw, fx, bs, bt, ag, ah, fy, fz, fA, fB, L, fC int64
	var fD, fE, fF, fG, fH, bu, fI, fJ, fK, fL, fM, N, bv, fN, fO, fP int64
	var fQ, fR, fS, fT, fU, fV, v, l, bw, bx, by, bz, bA, ai, aj, ak int64
	var bB, O, n, bC, bD, fW, bE, fX, fY, fZ, al, f0, f1, f2, f3, f4 int64
	var f5, f6, bF, bG, f7, f8, bH, bI, f9, ga, gb, gc, r, gd, am, bJ int64
	var bK, bL, bM, ge, an, bN, gf, ao, bO, bP, bQ, bR, gg, ap, bS, gh int64
	var aq, bT, bU, bV, bW, gi, ar, gj, gk, gl, gm, gn, gp, gq, gr, bX int64
	var gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, bY int64
	var gH, gI, gJ, gK, bZ, b0, P, gL, gM, gN, gO, gP, gQ, Q, gR, as int64
	var b1, b2, b3, b4, gS, at, gT, gU, gV, gW, gX, gY, gZ, g0, b5, g1 int64
	var g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh int64
	var au, hi, hj, w, av, hk, hl, x, hm, aw, R, y, ax, hn, ho, b6 int64
	var b7, b8, b9, s, ca, hp, cb, S, ay, az, aA, aB, hq, hr, hs, ht int64
	var hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ int64
	var cc int64
	var hK, b, aC, hL, aD, hM, cd, hN, hO, hP, hQ, hR, aE, hS, d, z int32
	var g, ce, cf, aF, hT, cg, ch, hU, ci, hV, hW, hX, hY, hZ, h0, cj int32
	var o, h1, ck, h2, h3, h4, cl, p, h5, cm, h6, h7, h8, T, U, cn int32
	var h9, co, cp, ia, ib, ic, cq, id, ie, ig, ih, ii, ij, ik, cr, i int32
	var il, cs, im, in, io, ip, ct, j, iq, cu, ir, is, it, V, W, cv int32
	var iu, iv, iw, ix, cw, cx, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH int32
	var iI, iJ, iK, iL, iM, X, iN, iO, iP, cy, cz, iQ, A, cA, cB, cC int32
	var f, iR, cD, Y, aG, h, iS, cE, iT, iU, cF, iV, iW, iX, iY, cG int32
	var iZ, i0, cH, i1, i2, cI, cJ, i3, cK, cL, cM, i4, aH, i5, i6, i7 int32
	var aI, Z, i8, i9, ja, jb, jc, jd, je, jf, cN, jg, jh, cO, cP, ji int32
	var cQ, cR, cS, jj, aJ, jk, jl, aK, aL, jm, jn, jo, jp, jq, jr, B int32
	var js, cT, jt, C, ju, cU, jv, aM, jw, cV, jx, aa, ab, cW, jy, aN int32
	var aO, aP, D, jz, cX, jA, cY, cZ, jB, jC int32
	var q, ac, jD, jE, jF, ad, c0, jG, c1, c2, jH, jI, jJ, jK, jL, c3 float64
	var c4, c5, c6, jM, jN, jO, jP, jQ, jR, c7, c8, jS, jT, c9, da, jU float64
	var jV, jW, k, e, aQ, aR, jX, E, F, G, jY, db, dc, H, jZ, j0 float64
	var aS, j1, j2, j3, dd, de, aT, aU, aV, aW float64
	_, _ = iO, iR
	c = 0
	hK = m.G0
	b = hK - 2320
	m.G0 = b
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
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if aC != 0 {
		goto V
	}
	hL = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if 1 <= aD {
		goto W
	}
	au = -2251799813685248
X:
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = int64(uint64(au)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = base.F64_convert_i32_u(base.I32_wrap_i64(au))
	B = aD
s:
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = hj
	if B < 2 {
		av = -2251799813685248
		goto t
	}
	js = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	w = *(*int64)(unsafe.Add(a, uint32(l1+js)+176))
	if 18444492273895866367 < uint64(w) {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = w
	C = B
u:
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = hl
	if C < 3 {
		aw = -2251799813685248
		goto v
	}
	ju = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	x = *(*int64)(unsafe.Add(a, uint32(l1+ju)+184))
	if 18444492273895866367 < uint64(x) {
		goto Z
	}
	aM = C
	aS = base.F64_reinterpret_i64(x)
	R = 1
w:
	if aM < 4 {
		ax = -2251799813685248
		goto x
	}
	jw = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	y = *(*int64)(unsafe.Add(a, uint32(l1+jw)+192))
	if 18444492273895866367 < uint64(y) {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = y
d:
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = ho
	jx = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = Fn10114(m, hL, 4)
	a = m.M
	ab = jx + aa
	j1 = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	*(*float64)(unsafe.Add(a, uint32(ab)+8)) = j1
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*uint8)(unsafe.Add(a, uint32(ab)+16)) = uint8(b6)
	if uint32(base.I32_wrap_i64(b6)) <= 2 {
		goto ab
	}
	Fn10056(m, aa)
	a = m.M
ab:
	j2 = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	*(*float64)(unsafe.Add(a, uint32(ab)+40)) = j2
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*uint8)(unsafe.Add(a, uint32(ab)+48)) = uint8(b7)
	cW = base.I32_wrap_i64(b7)
	if uint32(cW) < 3 {
		goto ac
	}
	Fn10056(m, aa)
	a = m.M
ac:
	if base.I32_wrap_i64(R) != 0 {
		dd = aS
		cb = R
		goto ad
	}
	b8 = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = b8
	b9 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = b9
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = s
	ca = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ca
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	Fn8869(m, b+2304, b+32, b+16, b)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	j3 = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	dd = j3
	cb = hp
ad:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = S
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = S
	de = float64(0)
	aN = 1
	aT = dd
	ay = cb
	aU = base.F64_convert_i32_u(aa)
	az = 37
	aV = de
	aA = S
	aW = de
	aB = S
	aO = 0
	aP = cW
y:
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = aN
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(l1)+168)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(l1)+176)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(l1)+184)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(l1)+192)) = ht
	*(*int64)(unsafe.Add(a, uint32(l1)+208)) = ay
	*(*float64)(unsafe.Add(a, uint32(l1)+200)) = aT
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(l1)+216)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(l1)+224)) = hv
	*(*int64)(unsafe.Add(a, uint32(l1)+256)) = aA
	*(*float64)(unsafe.Add(a, uint32(l1)+248)) = aV
	*(*int64)(unsafe.Add(a, uint32(l1)+240)) = az
	*(*float64)(unsafe.Add(a, uint32(l1)+232)) = aU
	*(*float64)(unsafe.Add(a, uint32(l1)+296)) = aW
	*(*int64)(unsafe.Add(a, uint32(l1)+304)) = aB
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(l1)+272)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(l1)+264)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(l1)+280)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(l1)+288)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(l1)+312)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(l1)+320)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(l1)+328)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(l1)+336)) = hD
	*(*int32)(unsafe.Add(a, uint32(l1)+380)) = aO
	*(*int32)(unsafe.Add(a, uint32(l1)+376)) = aP
	hE = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(l1)+352)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(l1)+344)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(l1)+368)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(l1)+360)) = hH
	D = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if D == 0 {
		goto e
	}
	jz = 0
	cX = *(*int32)(unsafe.Add(a, _consts[46]))
	if cX == jz {
		goto e
	}
	if uint32(D) < uint32(cX) {
		goto ae
	}
	jA = *(*int32)(unsafe.Add(a, _consts[47]))
	cY = int32(uint32(D) >> 5)
	cZ = jA + cY&134217472 + cY&224
	hI = *(*int64)(unsafe.Add(a, uint32(cZ)))
	hJ = *(*int64)(unsafe.Add(a, uint32(cZ)+16))
	if hI&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(D)>>4)))%64))&(hJ^-1) == 0 {
		goto e
	}
ae:
	jB = *(*int32)(unsafe.Add(a, _consts[48]))
	jC = 1
	*(*uint8)(unsafe.Add(a, uint32(jB+int32(uint32(D)>>9)))) = uint8(jC)
e:
	cc = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cc
	*(*int64)(unsafe.Add(a, uint32(l0))) = cc
c:
	m.G0 = b + 2320
	return
V:
	df = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(l1)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l1)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l1)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l1)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l1)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = dk
	q = *(*float64)(unsafe.Add(a, uint32(l1)+200))
	I = *(*int64)(unsafe.Add(a, uint32(l1)+208))
	ac = *(*float64)(unsafe.Add(a, uint32(l1)+232))
	aX = *(*int64)(unsafe.Add(a, uint32(l1)+240))
	jD = *(*float64)(unsafe.Add(a, uint32(l1)+248))
	dl = *(*int64)(unsafe.Add(a, uint32(l1)+256))
	dm = *(*int64)(unsafe.Add(a, uint32(l1)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l1)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l1)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l1)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l1)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l1)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l1)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l1)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = dt
	jE = *(*float64)(unsafe.Add(a, uint32(l1)+296))
	du = *(*int64)(unsafe.Add(a, uint32(l1)+304))
	dv = *(*int64)(unsafe.Add(a, uint32(l1)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l1)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l1)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l1)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = dy
	if 2 <= uint32(aC+-2) {
		goto af
	}
	hO = *(*int32)(unsafe.Add(a, uint32(l1)+380))
	hP = *(*int32)(unsafe.Add(a, uint32(l1)+376))
	k = jD
	v = dl
	e = jE
	l = du
	A = hO
	cA = hP
ag:
	aQ = float64(0)
	aR = float64(4.294967296e+09)
	cB = base.F64_ge(e, aQ) & base.F64_lt(e, aR)
	bw = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(bw) {
		goto ah
	}
	bx = bw
ai:
	by = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(by) {
		goto aj
	}
	bz = by
ak:
	bA = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(bA) {
		goto al
	}
	ai = bA
am:
	cC = l1 + 48
	f = l1 + 64
	iR = 0
	cD = *(*int32)(unsafe.Add(a, _consts[43]))
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	aG = Y + A
	aj = 43
	ak = -2251799813685248
	bB = l<<(uint(aj)%64) | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | ak
	O = l + -1
	h = cA
an:
	iS = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	switch iS + -2 {
	case 0:
		cI = h
		goto z
	case 1:
		cO = h
		goto f
	default:
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aG)))
	if cE <= h {
		goto ao
	}
	if uint32(cE) <= uint32(h) {
		goto g
	}
	iT = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if uint32(iT) <= uint32(h) {
		goto g
	}
	iU = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	n = *(*int64)(unsafe.Add(a, uint32(Y+iU+h<<3)))
	if n == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(n) {
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = n
h:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bD
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = fW
	if base.I32_wrap_i64(bD) != 0 {
		goto aq
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = base.F64_convert_i32_u(A)
	bE = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bE
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fX
	Fn9424(m, b+2304, b+432, h)
	a = m.M
	iV = m.ExcPending
	if iV != 0 {
		goto a
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = fZ
aq:
	al = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = al
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = f0
	if al == 0 {
		goto A
	}
	if al != 7 {
		goto ar
	}
	jX = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	if base.I32_trunc_sat_f64_u(jX) == 0 {
		goto A
	}
ar:
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = f2
	Fn10157(m, b+2160, b+416, 482320, 4415568)
	a = m.M
	iW = m.ExcPending
	if iW != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f6
	Fn10157(m, b+2304, b+400, 45288, 4415640)
	a = m.M
	iX = m.ExcPending
	if iX != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bF
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f8
	Fn10157(m, b+2304, b+384, 511240, 4415712)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bH
	cG = *(*int32)(unsafe.Add(a, uint32(Y+base.I32_trunc_sat_f64_u(ac))))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = base.F64_convert_i32_u(cG)
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = l
	Fn10157(m, b+2304, b+368, 149184, 4416432)
	a = m.M
	iZ = m.ExcPending
	if iZ != 0 {
		goto a
	}
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = gc
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = r
	i0 = *(*int32)(unsafe.Add(a, uint32(Y+cG)))
	if 3 < uint64(O) {
		goto i
	}
	switch base.I32_wrap_i64(O) {
	default:
		am = ai
	case 1, 2:
		goto i
	case 3:
		goto as
	}
B:
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = am
	E = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	bK = bJ + -1
	if 3 < uint64(bK) {
		goto j
	}
	switch base.I32_wrap_i64(bK) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto at
	}
	bL = base.I64_reinterpret_f64(E)
	if 18444492273895866367 < uint64(bL) {
		goto au
	}
	bM = bL
av:
	an = bM
C:
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = an
	bN = v + -1
	if 3 < uint64(bN) {
		goto k
	}
	switch base.I32_wrap_i64(bN) {
	default:
		ao = bz
	case 1, 2:
		goto k
	case 3:
		goto aw
	}
D:
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = ao
	F = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	bP = bO + -1
	if 3 < uint64(bP) {
		goto l
	}
	switch base.I32_wrap_i64(bP) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto ax
	}
	bQ = base.I64_reinterpret_f64(F)
	if 18444492273895866367 < uint64(bQ) {
		goto ay
	}
	bR = bQ
az:
	ap = bR
E:
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ap
	bS = I + -1
	if 3 < uint64(bS) {
		goto m
	}
	switch base.I32_wrap_i64(bS) {
	default:
		aq = bx
	case 1, 2:
		goto m
	case 3:
		goto aA
	}
F:
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = aq
	G = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	bU = bT + -1
	if 3 < uint64(bU) {
		goto n
	}
	switch base.I32_wrap_i64(bU) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto aB
	}
	bV = base.I64_reinterpret_f64(G)
	if 18444492273895866367 < uint64(bV) {
		goto aC
	}
	bW = bV
aD:
	ar = bW
G:
	cH = h + 1
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = ar
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gp
	Fn9927(m, b+2304, 2, cD+4524, b+352, i0, b+336, b+320, 6, b+1600)
	a = m.M
	i1 = m.ExcPending
	if i1 != 0 {
		goto a
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = gr
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bX
	i2 = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if i2 != 2 {
		aI = 0
		Z = cH
		goto H
	}
	cI = cH
z:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = cJ
	i3 = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if i3 == cJ {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	gs = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if gs == 38 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = 1
aG:
	aH = f
aH:
	gt = *(*int64)(unsafe.Add(a, uint32(aH)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(aH)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gu
	i5 = *(*int32)(unsafe.Add(a, _consts[49]))
	i6 = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if i6 != 2 {
		aI = i5
		Z = cI
		goto H
	}
	goto z
W:
	hM = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	t = *(*int64)(unsafe.Add(a, uint32(l1+hM)+168))
	if !(18444492273895866367 < uint64(t)) {
		*(*int64)(unsafe.Add(a, uint32(b)+2312)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+2304)) = t
		B = aD
		goto s
	}
	if t&4398046511104 == 0 {
		au = t
		goto X
	}
	cd = b + 2304
	*(*int64)(unsafe.Add(a, uint32(cd)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(cd))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
	hN = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	B = hN
	goto s
af:
	if aC != 1 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = 0
	hQ = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if hQ != 0 {
		goto aJ
	}
	hR = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = hR
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	if aY == 0 {
		goto I
	}
	aE = l1 + 168
	if aY != 7 {
		goto aK
	}
	jF = *(*float64)(unsafe.Add(a, uint32(aE)))
	if base.I32_trunc_sat_f64_u(jF) == 0 {
		goto I
	}
aK:
	dz = *(*int64)(unsafe.Add(a, uint32(aE)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(aE)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = dA
	Fn10157(m, b+2240, b+1488, 504008, 4413480)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	z = base.I32_trunc_sat_f64_u(ac)
	g = d + z
	u = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = ad
	if uint32(base.I32_wrap_i64(u)) < 3 {
		goto aL
	}
	Fn10056(m, z)
	a = m.M
aL:
	ce = 0
	cf = Fn10106(m, ce, 2)
	a = m.M
	aF = d + cf
	*(*int32)(unsafe.Add(a, uint32(aF))) = ce
	c0 = base.F64_convert_i32_u(cf)
	*(*float64)(unsafe.Add(a, uint32(g)+56)) = c0
	hT = 72
	*(*uint8)(unsafe.Add(a, uint32(g)+64)) = uint8(hT)
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = c0
	Fn10056(m, z)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_convert_i32_u(cg)
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 37
	ch = d + cg
	jG = *(*float64)(unsafe.Add(a, uint32(ch)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = jG
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = J
	aZ = int64(*(*uint8)(unsafe.Add(a, uint32(ch)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = J
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dD
	Fn9870(m, b+2208, b+1472, b+1456, b+1440)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = ad
	dE = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = dF
	ci = *(*int32)(unsafe.Add(a, uint32(g)))
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dJ
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_convert_i32_u(ci)
	Fn10157(m, b+2144, b+1424, 482192, 4414056)
	a = m.M
	hV = m.ExcPending
	if hV != 0 {
		goto a
	}
	hW = *(*int32)(unsafe.Add(a, uint32(d+ci)))
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dR
	Fn6257(m, b+2304, hW, b+1408, b+1392, b+1376, b+1360)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	if 1 < uint64(a0+-1) {
		goto aM
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	c2 = float64(0)
	if base.F64_gt(c1, c2)|base.F64_lt(c1, c2) == 1 {
		goto J
	}
o:
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = fx
	iB = 0
	iC = *(*int32)(unsafe.Add(a, _consts[43]))
	iD = Fn10113(m, iC+4523, z)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = base.F64_convert_i32_u(iD)
	jT = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	iE = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(jT))+12))
	if iE == iB {
		goto aN
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bs
	Fn10157(m, b+2304, b+640, 266656, 4415496)
	a = m.M
	iF = m.ExcPending
	if iF != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ag
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fB
	Fn9870(m, b+2176, b+624, b+608, b+592)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
aO:
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	if 1 < uint64(bu+-1) {
		goto aP
	}
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	da = float64(0)
	if base.F64_gt(c9, da)|base.F64_lt(c9, da) == 1 {
		goto K
	}
L:
	Fn6250(m, b+2304)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	jU = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	cy = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_convert_i32_u(cy)
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 37
	cz = d + cy
	jV = *(*float64)(unsafe.Add(a, uint32(cz)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = jV
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = N
	bv = int64(*(*uint8)(unsafe.Add(a, uint32(cz)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = N
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fT
	Fn9933(m, b+2000, b+512, b+496, b+480, b+464, b+448)
	a = m.M
	iQ = m.ExcPending
	if iQ != 0 {
		goto a
	}
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = fV
	jW = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	k = ad
	v = u
	e = jU
	l = fM
	A = base.I32_trunc_sat_f64_u(jW)
	cA = 0
	goto ag
aI:
	iM = m.G0
	X = iM - 16
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(X))) = 33554836
	iN = *(*int32)(unsafe.Add(a, _consts[50]))
	iO = Fn9991(m, iN, 33554854, X)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Fn10017(m, 42, 97192)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	Fn10017(m, 42, 96968)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	fK = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fL
	Fn10015(m, b+1504)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
J:
	hZ = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	if hZ == 0 {
		goto aQ
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = a2
	a3 = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = a3
	a4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = a4
	Fn9303(m, b+2096, b+1328, b+1312, -378767545)
	a = m.M
	h0 = m.ExcPending
	if h0 != 0 {
		goto a
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = dV
	cj = 3
	Fn9120(m, b+2064, cj)
	a = m.M
	jH = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	o = d + base.I32_trunc_sat_f64_u(jH)
	jI = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	*(*float64)(unsafe.Add(a, uint32(o)+24)) = jI
	dW = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = a5
	h1 = 0
	*(*uint16)(unsafe.Add(a, uint32(o)+17)) = uint16(h1)
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(dW)
	*(*int64)(unsafe.Add(a, uint32(o)+40)) = a5
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(cj)
	ck = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	if ck != 0 {
		goto aR
	}
	h2 = Fn10115(m, 514624)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1856)) = base.F64_convert_i32_u(h2)
	a6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = a6
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dZ
	Fn9394(m, b+2304, b+1296, 2311728, b+1280)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
aS:
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = d5
	Fn9870(m, b+2128, b+1264, b+1248, b+1232)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
aT:
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 37
	co = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = base.F64_convert_i32_u(co)
	cp = d + co
	el = int64(*(*uint8)(unsafe.Add(a, uint32(cp)+32)))
	jL = *(*float64)(unsafe.Add(a, uint32(cp)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = jL
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ep
	Fn10157(m, b+2080, b+1136, 511240, 4414128)
	a = m.M
	ia = m.ExcPending
	if ia != 0 {
		goto a
	}
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = K
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ev
	Fn9876(m, b+2048, b+1120, b+1104, b+1088, b+1072)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	if 1 < uint64(ba+-1) {
		goto aU
	}
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	c4 = float64(0)
	if base.F64_gt(c3, c4)|base.F64_lt(c3, c4) == 1 {
		goto N
	}
b:
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fo
	Fn10157(m, b+2304, b+720, 149184, 4414416)
	a = m.M
	iv = m.ExcPending
	if iv != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bp
	Fn10157(m, b+2112, b+704, 507416, 4414488)
	a = m.M
	iw = m.ExcPending
	if iw != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = ae
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = fp
	if 1 < uint64(ae+-1) {
		goto aV
	}
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	c8 = float64(0)
	if base.F64_gt(c7, c8)|base.F64_lt(c7, c8) != 1 {
		goto p
	}
O:
	af = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = af
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = fs
	if af == 0 {
		goto M
	}
	if af != 7 {
		goto aW
	}
	jS = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	if base.I32_trunc_sat_f64_u(jS) == 0 {
		goto M
	}
aW:
	iy = *(*int32)(unsafe.Add(a, _consts[43]))
	iz = Fn10113(m, iy+4522, z)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(iz)
	br = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = br
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fv
	Fn9892(m, b+2304, b+672, b+656)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	goto o
aM:
	if a0 == 0 {
		goto o
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dT
	hY = Fn10003(m, b+1344)
	a = m.M
	if hY == 0 {
		goto o
	}
	goto J
aQ:
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = d7
	cl = 3
	Fn9120(m, b+2304, cl)
	a = m.M
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = d9
	jJ = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	p = d + base.I32_trunc_sat_f64_u(jJ)
	jK = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	*(*float64)(unsafe.Add(a, uint32(p)+24)) = jK
	ea = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = a7
	h5 = 0
	*(*uint16)(unsafe.Add(a, uint32(p)+17)) = uint16(h5)
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(ea)
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = a7
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(cl)
	cm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	if cm != 0 {
		goto aX
	}
	h6 = Fn10115(m, 514664)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = base.F64_convert_i32_u(h6)
	a8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = a8
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ed
	Fn9394(m, b+2304, b+1216, 2311800, b+1200)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
aY:
	h8 = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	T = Fn10049(m, h8, 72)
	a = m.M
	U = d + T
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = T + 16
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(U))) = cn
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ef
	Fn10109(m, T, cn, b+1184)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = base.F64_convert_i32_u(T)
	a9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = a9
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ei
	Fn9301(m, b+2304, b+1168, b+1152)
	a = m.M
	h9 = m.ExcPending
	if h9 != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = ek
	goto aT
aR:
	*(*uint16)(unsafe.Add(a, uint32(o)+6)) = uint16(ck)
	goto aS
aX:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(cm)
	goto aY
N:
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = ad
	cq = *(*int32)(unsafe.Add(a, uint32(g)))
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = eB
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = base.F64_convert_i32_u(cq)
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = eD
	Fn10157(m, b+2304, b+1040, 482192, 4414200)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = bc
	ie = *(*int32)(unsafe.Add(a, uint32(d+cq)))
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bb
	Fn6257(m, b+2304, ie, b+1024, b+1008, b+992, b+976)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	if 1 < uint64(bd+-1) {
		goto aZ
	}
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	c6 = float64(0)
	if base.F64_gt(c5, c6)|base.F64_lt(c5, c6) == 1 {
		goto P
	}
	goto b
aU:
	if ba == 0 {
		goto b
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ex
	ic = Fn10003(m, b+1056)
	a = m.M
	if ic == 0 {
		goto b
	}
	goto N
P:
	ii = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	if ii == 0 {
		goto a0
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = bf
	bg = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = bg
	bh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bh
	Fn9303(m, b+2304, b+944, b+928, -378767545)
	a = m.M
	ij = m.ExcPending
	if ij != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = eR
	Fn10157(m, b+2304, b+912, 511240, 4414272)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bi
	cr = 3
	Fn9120(m, b+2016, cr)
	a = m.M
	jM = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	i = d + base.I32_trunc_sat_f64_u(jM)
	jN = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = jN
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(eT)
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(eS)
	il = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(il)
	jO = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = jO
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(cr)
	cs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	if cs != 0 {
		goto a1
	}
	im = Fn10115(m, 514704)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_convert_i32_u(im)
	bk = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bk
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = eW
	Fn9394(m, b+2304, b+896, 2311872, b+880)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
a2:
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = e2
	Fn9870(m, b+2304, b+864, b+848, b+832)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = e4
	goto b
aZ:
	if bd == 0 {
		goto b
	}
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = eL
	ih = Fn10003(m, b+960)
	a = m.M
	if ih == 0 {
		goto b
	}
	goto P
a0:
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = e8
	Fn10157(m, b+2304, b+816, 511240, 4414344)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bl
	ct = 3
	Fn9120(m, b+2304, ct)
	a = m.M
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = fa
	jP = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	j = d + base.I32_trunc_sat_f64_u(jP)
	jQ = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = jQ
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(fb)
	jR = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	*(*float64)(unsafe.Add(a, uint32(j)+32)) = jR
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(fc)
	iq = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(iq)
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(ct)
	cu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	if cu != 0 {
		goto a3
	}
	ir = Fn10115(m, 514744)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_u(ir)
	bn = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bn
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ff
	Fn9394(m, b+2304, b+800, 2311944, b+784)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
a4:
	it = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	V = Fn10049(m, it, 72)
	a = m.M
	W = d + V
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = V + 16
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(W))) = cv
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fh
	Fn10109(m, V, cv, b+768)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1744)) = base.F64_convert_i32_u(V)
	bo = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bo
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fk
	Fn9301(m, b+2304, b+752, b+736)
	a = m.M
	iu = m.ExcPending
	if iu != 0 {
		goto a
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = fm
	goto b
a1:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(cs)
	goto a2
a3:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(cu)
	goto a4
p:
	cw = 0
	cx = Fn10106(m, cw, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+cx))) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_convert_i32_u(cx)
	goto O
aV:
	if ae == 0 {
		goto p
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fr
	ix = Fn10003(m, b+688)
	a = m.M
	if ix != 0 {
		goto O
	}
	goto p
aN:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = L
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = L
	Fn9195(m, b+2304, b+576, b+560, b+544)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = fH
	goto aO
K:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
aP:
	if bu == 0 {
		goto L
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fJ
	iI = Fn10003(m, b+528)
	a = m.M
	if iI == 0 {
		goto L
	}
	goto K
ah:
	bx = 9221120237041090560
	goto ai
aj:
	bz = 9221120237041090560
	goto ak
al:
	ai = 9221120237041090560
	goto am
a5:
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(f))) = hh
	aN = 3
	aT = q
	ay = I
	aU = ac
	az = aX
	aV = k
	aA = v
	aW = e
	aB = l
	aO = A
	aP = aL
	goto y
a6:
	he = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hf
	goto c
Q:
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g7
	jm = Fn9956(m, b+96, b+80, aK)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g9
	jo = Fn9958(m, b+64)
	a = m.M
	jp = m.ExcPending
	if jp != 0 {
		goto a
	}
	jq = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(jq)+148)) = jo
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hb
	Fn9957(m, b+2304, b+48)
	a = m.M
	jr = m.ExcPending
	if jr != 0 {
		goto a
	}
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = hd
	if jm == 0 {
		goto a5
	}
	if aK != 2 {
		h = aL
		goto an
	}
	goto a6
f:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = cP
	ji = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if ji == cP {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	g1 = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if g1 == 38 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = 1
a9:
	aJ = f
ba:
	g2 = *(*int64)(unsafe.Add(a, uint32(aJ)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(aJ)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = g3
	jk = *(*int32)(unsafe.Add(a, _consts[49]))
	jl = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if jl == 3 {
		goto f
	}
	aK = jk
	aL = cO
	goto Q
H:
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gy
	i8 = Fn9956(m, b+304, b+288, aI)
	a = m.M
	i9 = m.ExcPending
	if i9 != 0 {
		goto a
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gA
	ja = Fn9958(m, b+272)
	a = m.M
	jb = m.ExcPending
	if jb != 0 {
		goto a
	}
	jc = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(jc)+148)) = ja
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gC
	Fn9957(m, b+2304, b+256)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = gE
	if i8 == 0 {
		goto bb
	}
	if aI != 2 {
		goto bc
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gG
	goto c
A:
	Fn10017(m, 42, 96968)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = bC
	goto h
ao:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	goto c
ap:
	if n&4398046511104 != 0 {
		cF = b + 2304
		*(*int64)(unsafe.Add(a, uint32(cF)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto h
i:
	am = bB
	goto B
as:
	if cB != 0 {
		goto i
	}
	gd = Fn9997(m, e)
	a = m.M
	am = gd
	goto B
j:
	an = bJ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(E)) | -2251799813685248
	goto C
at:
	if base.F64_ge(E, float64(0)) == 0 {
		goto bd
	}
	if base.F64_lt(E, float64(4.294967296e+09)) != 0 {
		goto j
	}
bd:
	ge = Fn9997(m, E)
	a = m.M
	an = ge
	goto C
au:
	bM = 9221120237041090560
	goto av
k:
	ao = v<<(uint(aj)%64) | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | ak
	goto D
aw:
	if base.F64_ge(k, aQ)&base.F64_lt(k, aR) != 0 {
		goto k
	}
	gf = Fn9997(m, k)
	a = m.M
	ao = gf
	goto D
l:
	ap = bO<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(F)) | -2251799813685248
	goto E
ax:
	if base.F64_ge(F, float64(0)) == 0 {
		goto be
	}
	if base.F64_lt(F, float64(4.294967296e+09)) != 0 {
		goto l
	}
be:
	gg = Fn9997(m, F)
	a = m.M
	ap = gg
	goto E
ay:
	bR = 9221120237041090560
	goto az
m:
	aq = I<<(uint(aj)%64) | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | ak
	goto F
aA:
	if base.F64_ge(q, aQ)&base.F64_lt(q, aR) != 0 {
		goto m
	}
	gh = Fn9997(m, q)
	a = m.M
	aq = gh
	goto F
n:
	ar = bT<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(G)) | -2251799813685248
	goto G
aB:
	if base.F64_ge(G, float64(0)) == 0 {
		goto bf
	}
	if base.F64_lt(G, float64(4.294967296e+09)) != 0 {
		goto n
	}
bf:
	gi = Fn9997(m, G)
	a = m.M
	ar = gi
	goto G
aC:
	bW = 9221120237041090560
	goto aD
aE:
	i4 = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = i4
	goto aG
aF:
	jY = *(*float64)(unsafe.Add(a, uint32(f)))
	cK = base.I32_trunc_sat_f64_u(jY)
	if cK != 0 {
		goto bg
	}
	cL = 2
bh:
	*(*int32)(unsafe.Add(a, _consts[49])) = cL
	if cK != 0 {
		goto bi
	}
	cM = cC
bj:
	aH = cM
	goto aH
bg:
	cL = 1
	goto bh
bi:
	cM = f
	goto bj
R:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = b0
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = P
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gQ
	Fn9933(m, b+2304, b+224, b+208, b+192, b+176, b+160)
	a = m.M
	jf = m.ExcPending
	if jf != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = 4696384972527763456
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = Q
	if 3 < uint64(O) {
		goto q
	}
	switch base.I32_wrap_i64(O) {
	default:
		as = ai
	case 1, 2:
		goto q
	case 3:
		goto bk
	}
S:
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = as
	H = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	b2 = b1 + -1
	if 3 < uint64(b2) {
		goto r
	}
	switch base.I32_wrap_i64(b2) {
	default:
	case 1, 2:
		goto r
	case 3:
		goto bl
	}
	b3 = base.I64_reinterpret_f64(H)
	if 18444492273895866367 < uint64(b3) {
		goto bm
	}
	b4 = b3
bn:
	at = b4
T:
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = at
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gY
	cN = 0
	Fn9927(m, b+2304, 34, cD+4527, b+144, cN, b+128, b+112, 2, b+1520)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = g0
	b5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = b5
	jh = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if jh != 3 {
		aK = cN
		aL = Z
		goto Q
	}
	cO = Z
	goto f
bb:
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(f))) = gK
	aN = 2
	aT = q
	ay = I
	aU = ac
	az = aX
	aV = k
	aA = v
	aW = e
	aB = l
	aO = A
	aP = Z
	goto y
bc:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	if 1 < uint64(bY+-1) {
		goto bo
	}
	db = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	dc = float64(0)
	if base.F64_gt(db, dc)|base.F64_lt(db, dc) == 1 {
		goto R
	}
U:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
bo:
	if bY == 0 {
		goto U
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gI
	je = Fn10003(m, b+240)
	a = m.M
	if je != 0 {
		goto R
	}
	goto U
q:
	as = bB
	goto S
bk:
	if cB != 0 {
		goto q
	}
	gR = Fn9997(m, e)
	a = m.M
	as = gR
	goto S
r:
	at = b1<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(H)) | -2251799813685248
	goto T
bl:
	if base.F64_ge(H, float64(0)) == 0 {
		goto bp
	}
	if base.F64_lt(H, float64(4.294967296e+09)) != 0 {
		goto r
	}
bp:
	gS = Fn9997(m, H)
	a = m.M
	at = gS
	goto T
bm:
	b4 = 9221120237041090560
	goto bn
a7:
	jj = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = jj
	goto a9
a8:
	jZ = *(*float64)(unsafe.Add(a, uint32(f)))
	cQ = base.I32_trunc_sat_f64_u(jZ)
	if cQ != 0 {
		goto bq
	}
	cR = 2
br:
	*(*int32)(unsafe.Add(a, _consts[49])) = cR
	if cQ != 0 {
		goto bs
	}
	cS = cC
bt:
	aJ = cS
	goto ba
bq:
	cR = 1
	goto br
bs:
	cS = f
	goto bt
t:
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = int64(uint64(av)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = base.F64_convert_i32_u(base.I32_wrap_i64(av))
	C = B
	goto u
Y:
	if w&4398046511104 == 0 {
		av = w
		goto t
	}
	cT = b + 2304
	*(*int64)(unsafe.Add(a, uint32(cT)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(cT))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
	jt = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	C = jt
	goto u
v:
	aM = C
	aS = base.F64_convert_i32_u(base.I32_wrap_i64(aw))
	R = int64(uint64(aw)>>43) & 255
	goto w
Z:
	if x&4398046511104 == 0 {
		aw = x
		goto v
	}
	cU = b + 2304
	*(*int64)(unsafe.Add(a, uint32(cU)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(cU))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
	jv = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	j0 = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	aM = jv
	aS = j0
	R = hm
	goto w
x:
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = int64(uint64(ax)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = base.F64_convert_i32_u(base.I32_wrap_i64(ax))
	goto d
aa:
	if y&4398046511104 == 0 {
		ax = y
		goto x
	}
	cV = b + 2304
	*(*int64)(unsafe.Add(a, uint32(cV)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(cV))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
	goto d
	goto d
}
func Fn7725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var df, b, dg, dh, di, dj, as, dk, dl, dm, dn, do, e, at, c, f int32
	var dp, g, P, dq, au, av, aw, dr, ds, dt, ax, h, du, i, Q, dv int32
	var ay, az, aA, dw, dx, dy, aB, j, dz, k, R, dA, aC, aD, aE, dB int32
	var dC, aF, l, dD, n, S, dE, aG, aH, aI, dF, dG, dH, dI, dJ, dK int32
	var dL, aJ, o, dM, p, T, dN, aK, aL, aM, dO, dP, dQ, aN, dR, dS int32
	var dT, dU, dV, dW, aO, q, dX, r, U, dY, aP, aQ, aR, dZ, d0, d1 int32
	var aS, d2, d3, d4, aT, s, d5, t, V, d6, aU, aV, aW, d7, d8, d9 int32
	var ea, aX, u, eb, v, W, ec, aY, aZ, a0, ed, ee, ef, eg, eh, ei int32
	var ej, ek, el, em, a1, a2, en, eo, w, ep, a3, eq, er, es, et, eu int32
	var ev, ew, a4, x, ex, y, X, ey, a5, a6, a7, ez, eA, eB, a8, z int32
	var eC, A, Y, eD, a9, ba, bb, eE, eF, eG, bc, eH, eI, eJ, bd, B int32
	var eK, C, Z, eL, be, bf, bg, eM, eN, eO, eP, eQ, D, eR, eS, eT int32
	var bh, E, eU, F, aa, eV, bi, bj, bk, eW, bl, bm, eX, eY, eZ, e0 int32
	var bn, G, e1, H, ab, e2, bo, bp, bq, e3, e4, e5, e6, e7, e8, e9 int32
	var fa, fb, br, I, fc, J, ac, fd, bs, bt, bu, fe, ff, fg, fh, fi int32
	var fj, bv, K, fk, L, ad, fl, bw, bx, by, fm, fn, fo int32
	var d, fp, fq, bz, bA, bB, bC, fr, fs, ft, fu, fv, fw, fx, fy, fz int64
	var fA, fB, fC, fD, fE, ae, af, bD, bE, fF, fG, bF, fH, fI, fJ, fK int64
	var fL, fM, fN, fO, ag, ah, bG, bH, fP, fQ, bI, fR, fS, fT, fU, fV int64
	var fW, fX, fY, ai, aj, bJ, bK, fZ, f0, f1, f2, f3, f4, bL, bM, f5 int64
	var f6, bN, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk int64
	var gl, gm, gn, gp, ak, al, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz int64
	var gA, gB, gC, gD, bO, bP, gE, gF, gG, gH, gI, gJ, gK, gL, bQ, bR int64
	var gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, bS, bT, bU, bV, bW, gW int64
	var gX, gY, gZ, g0, g1, g2, g3, g4, g5, am, an, bX, bY, g6, g7, g8 int64
	var g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, bZ, hk, hl, hm, hn int64
	var ho, hp, b0, b1, b2, b3, hq, hr, hs, ht, hu, hv, hw, hx, b4, hy int64
	var hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO int64
	var hP, hQ, hR, hS, b5, b6, hT, hU, hV, hW, hX, hY, hZ, h0, ao, ap int64
	var b7, b8, h1, h2, b9, h3, h4, h5, h6, h7, h8, h9, ia, ca, cb, ib int64
	var ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir, cc int64
	var cd, is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, ce int64
	var iG, iH, cf, iI, iJ, iK, iL, iM, iN, iO, iP, cg, ch, ci, cj, iQ int64
	var ck, cl, iR, iS, iT, iU, iV, iW, cm, iX, iY, cn, iZ, i0, i1, i2 int64
	var i3, i4, i5, i6, co, cp, i7, i8, cq, cr, cs, ct, i9, ja, cu, cv int64
	var cw, cx, cy, cz, cA, cB, jb, jc, jd, je, jf, jg, cC, jh, ji, cD int64
	var jj, jk, jl, jm, jn, jo, jp, jq, cE, cF, jr, js, cG, cH, cI, cJ int64
	var jt, ju, cK, cL, cM, cN, N, O, jv, jw, jx, jy, jz, jA, jB, jC int64
	var jD, jE, jF, jG, aq, ar, cO, cP, jH, jI, jJ, jK int64
	var cQ, jL, jM, cR, cS, jN, jO, cT, cU, jP, jQ, jR, jS, cV, cW, jT float64
	var jU, jV, jW, jX, jY, cX, cY, jZ, j0, cZ, c0, j1, j2, j3, j4, j5 float64
	var c1, c2, j6, j7, j8, j9, c3, c4, c5, c6, ka, kb, kc, c7, c8, c9 float64
	var da, kd, ke, db, dc, dd, de, kf, kg, kh, ki float64
	df = m.G0
	b = df - 4656
	m.G0 = b
	if 33030144 <= uint32(b+2592) {
		goto m
	}
	dg = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(dg-(b+2592)) < 131073 {
		goto m
	}
	Fn8678(m, b+2592)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
m:
	d = 0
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
	fp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = fq
	Fn10157(m, b+2560, b+2048, 136616, 3211152)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = 0
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bz
	Fn10157(m, b+4640, b+2032, 97528, 3211224)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bB
	as = 1
	dk = Fn10129(m, b+2016, 102208, 10)
	a = m.M
	if dk == 0 {
		e = as
		goto n
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = fs
	Fn10157(m, b+2528, b+2000, 368, 3211296)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = fu
	dm = Fn10129(m, b+1984, 97528, 4)
	a = m.M
	if dm == 0 {
		goto O
	}
	cQ = float64(97528)
P:
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = 195
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = cQ
	e = 0
n:
	fz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = fA
	at = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	jL = *(*float64)(unsafe.Add(a, uint32(l2)))
	fB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fB == 7 {
		goto Q
	}
	f = at
R:
	if f == 0 {
		g = at
		goto S
	}
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = dp
S:
	if g == 0 {
		goto o
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[59])))
	if int32(uint32(P)>>16) != g {
		goto o
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	au = c + dq
	av = P & 65535
	aw = av << 3
	fC = int64(*(*uint8)(unsafe.Add(a, uint32(au+av+aw&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = fC
	jM = *(*float64)(unsafe.Add(a, uint32(au+aw+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = jM
T:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = ae
	bD = 4636315078889570304
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bD
	bE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = ae
	fF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = fF
	Fn9870(m, b+2304, b+1920, b+1904, b+1888)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	if 1 < uint64(bF+-1) {
		goto U
	}
	cR = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	cS = float64(0)
	if base.F64_gt(cR, cS)|base.F64_lt(cR, cS) == 1 {
		goto p
	}
d:
	if e != 0 {
		goto e
	}
	aT = 0
	jX = *(*float64)(unsafe.Add(a, uint32(l2)))
	gS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gS == 7 {
		goto V
	}
	s = aT
W:
	if s == 0 {
		t = aT
		goto X
	}
	d5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = d5
X:
	if t == 0 {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[60])))
	if int32(uint32(V)>>16) != t {
		goto q
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	aU = c + d6
	aV = V & 65535
	aW = aV << 3
	gT = int64(*(*uint8)(unsafe.Add(a, uint32(aU+aV+aW&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = gT
	jY = *(*float64)(unsafe.Add(a, uint32(aU+aW+V&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = jY
Y:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = bS
	Fn10157(m, b+4640, b+1328, 97528, 3212448)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bU
	Fn7716(m, b+4640, b+1312)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	if 1 < uint64(bW+-1) {
		goto Z
	}
	cX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	cY = float64(0)
	if base.F64_gt(cX, cY)|base.F64_lt(cX, cY) == 1 {
		goto r
	}
e:
	bZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(bZ+-1) {
		goto aa
	}
	cZ = *(*float64)(unsafe.Add(a, uint32(l4)))
	c0 = float64(0)
	if base.F64_gt(cZ, c0)|base.F64_lt(cZ, c0) == 1 {
		goto s
	}
t:
	eu = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if eu == 0 {
		goto ab
	}
	hN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = hQ
	Fn9166(m, b+4640, b+960, 136616, b+944, 3212952, 1)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	hR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = hS
	b5 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = b5
	b6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = b6
	hT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	hU = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = hU
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = hT
	Fn9166(m, b+4640, b+928, 148536, b+912, 3213024, 1)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
ac:
	hV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = hW
	a4 = 0
	j4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	hX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hX == 7 {
		goto ad
	}
	x = a4
ae:
	if x == 0 {
		y = a4
		goto af
	}
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(c+x)+6)))
	y = ex
af:
	if y == 0 {
		goto u
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+y<<2&28)+uint32(_consts[61])))
	if int32(uint32(X)>>16) != y {
		goto u
	}
	ey = *(*int32)(unsafe.Add(a, uint32(c+x)+12))
	a5 = c + ey
	a6 = X & 65535
	a7 = a6 << 3
	hY = int64(*(*uint8)(unsafe.Add(a, uint32(a5+a6+a7&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = hY
	j5 = *(*float64)(unsafe.Add(a, uint32(a5+a7+X&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = j5
ag:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = ao
	b7 = 4636315078889570304
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = b7
	b8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = ao
	h1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	h2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = h2
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = h1
	Fn9870(m, b+2144, b+880, b+864, b+848)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	if 1 < uint64(b9+-1) {
		goto ah
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	c2 = float64(0)
	if base.F64_gt(c1, c2)|base.F64_lt(c1, c2) == 1 {
		goto v
	}
w:
	ik = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = il
	im = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = im
	in = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = in
	bd = 0
	j8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	io = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if io == 7 {
		goto ai
	}
	B = bd
aj:
	if B == 0 {
		C = bd
		goto ak
	}
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(c+B)+6)))
	C = eK
ak:
	if C == 0 {
		goto x
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+C<<2&28)+uint32(_consts[62])))
	if int32(uint32(Z)>>16) != C {
		goto x
	}
	eL = *(*int32)(unsafe.Add(a, uint32(c+B)+12))
	be = c + eL
	bf = Z & 65535
	bg = bf << 3
	ip = int64(*(*uint8)(unsafe.Add(a, uint32(be+bf+bg&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = ip
	j9 = *(*float64)(unsafe.Add(a, uint32(be+bg+Z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = j9
al:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = cc
	is = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = is
	it = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = it
	Fn10157(m, b+2368, b+720, 136616, 3213384)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ix = *(*int64)(unsafe.Add(a, uint32(l2)))
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = iz
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ix
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = iw
	Fn9870(m, b+2352, b+704, b+688, b+672)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	eP = *(*int32)(unsafe.Add(a, uint32(b)+2440))
	if eP == 0 {
		goto am
	}
	iA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = iD
	Fn9166(m, b+4640, b+656, 147544, b+640, 3213456, 1)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	D = 0
f:
	iE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = iF
	Fn7720(m, b+2320, b+624)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(ce+-1) {
		goto an
	}
	c3 = *(*float64)(unsafe.Add(a, uint32(l5)))
	c4 = float64(0)
	if base.F64_gt(c3, c4)|base.F64_lt(c3, c4) == 1 {
		goto y
	}
b:
	cm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(cm+-1) {
		goto ao
	}
	c7 = *(*float64)(unsafe.Add(a, uint32(l5)))
	c8 = float64(0)
	if base.F64_gt(c7, c8)|base.F64_lt(c7, c8) != 1 {
		goto g
	}
h:
	i1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = i2
	bn = 0
	kd = *(*float64)(unsafe.Add(a, uint32(l2)))
	i3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if i3 == 7 {
		goto ap
	}
	G = bn
aq:
	if G == 0 {
		H = bn
		goto ar
	}
	e1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+G)+6)))
	H = e1
ar:
	if H == 0 {
		goto z
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+H<<2&28)+uint32(_consts[63])))
	if int32(uint32(ab)>>16) != H {
		goto z
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(c+G)+12))
	bo = c + e2
	bp = ab & 65535
	bq = bp << 3
	i4 = int64(*(*uint8)(unsafe.Add(a, uint32(bo+bp+bq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = i4
	ke = *(*float64)(unsafe.Add(a, uint32(bo+bq+ab&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = ke
as:
	co = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = co
	i7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = i8
	Fn10157(m, b+4640, b+432, 147544, 3213744)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cq
	Fn10157(m, b+4640, b+416, 368, 3213816)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = cs
	i9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ja
	Fn10157(m, b+4640, b+400, 147544, 3213888)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cu
	Fn10157(m, b+4640, b+384, 128032, 3213960)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cw
	Fn10157(m, b+4640, b+368, 128016, 3214032)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = cz
	cA = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = cA
	cB = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = cB
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	je = *(*int64)(unsafe.Add(a, uint32(l2)))
	jf = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = jg
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = je
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = jd
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cB
	Fn9933(m, b+4640, b+352, b+336, b+320, b+304, b+288)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
i:
	if D != 0 {
		goto c
	}
	cC = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(cC+-1) {
		goto at
	}
	db = *(*float64)(unsafe.Add(a, uint32(l5)))
	dc = float64(0)
	if base.F64_gt(db, dc)|base.F64_lt(db, dc) != 1 {
		goto j
	}
c:
	jB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = jC
	bv = 0
	kh = *(*float64)(unsafe.Add(a, uint32(l2)))
	jD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jD == 7 {
		goto au
	}
	K = bv
av:
	if K == 0 {
		L = bv
		goto aw
	}
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(c+K)+6)))
	L = fk
aw:
	if L == 0 {
		goto A
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+L<<2&28)+uint32(_consts[64])))
	if int32(uint32(ad)>>16) != L {
		goto A
	}
	fl = *(*int32)(unsafe.Add(a, uint32(c+K)+12))
	bw = c + fl
	bx = ad & 65535
	by = bx << 3
	jE = int64(*(*uint8)(unsafe.Add(a, uint32(bw+bx+by&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = jE
	ki = *(*float64)(unsafe.Add(a, uint32(bw+by+ad&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = ki
B:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = ar
	cO = 4681932167058554880
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = cO
	cP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ar
	jH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jK
	*(*int64)(unsafe.Add(a, uint32(b))) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cP
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	fn = m.ExcPending
	if fn == 0 {
		m.G0 = b + 4656
		return
	}
a:
	return
O:
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = fw
	Fn10157(m, b+2512, b+1968, 368, 3211368)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = fy
	do = Fn10129(m, b+1952, 123920, 6)
	a = m.M
	if do == 0 {
		e = as
		goto n
	}
	cQ = float64(123920)
	goto P
Q:
	f = base.I32_trunc_sat_f64_u(jL)
	goto R
o:
	fD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = fE
	Fn9162(m, b+4640, b+1936, 267832, 3211440)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto T
am:
	Fn10017(m, 42, 96824)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = fK
	ax = 0
	jN = *(*float64)(unsafe.Add(a, uint32(l2)))
	fL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fL == 7 {
		goto ax
	}
	h = ax
ay:
	if h == 0 {
		i = ax
		goto az
	}
	du = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = du
az:
	if i == 0 {
		goto C
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[65])))
	if int32(uint32(Q)>>16) != i {
		goto C
	}
	dv = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	ay = c + dv
	az = Q & 65535
	aA = az << 3
	fM = int64(*(*uint8)(unsafe.Add(a, uint32(ay+az+aA&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = fM
	jO = *(*float64)(unsafe.Add(a, uint32(ay+aA+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = jO
aA:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = ag
	bG = 4687769474290417664
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = bG
	bH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ag
	fP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = fQ
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = fP
	Fn9870(m, b+2272, b+1840, b+1824, b+1808)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	if 1 < uint64(bI+-1) {
		goto aB
	}
	cT = *(*float64)(unsafe.Add(a, uint32(b)+2272))
	cU = float64(0)
	if base.F64_gt(cT, cU)|base.F64_lt(cT, cU) == 1 {
		goto d
	}
D:
	fT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = fU
	aB = 0
	jP = *(*float64)(unsafe.Add(a, uint32(l2)))
	fV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fV == 7 {
		goto aC
	}
	j = aB
aD:
	if j == 0 {
		k = aB
		goto aE
	}
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = dz
aE:
	if k == 0 {
		goto E
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[66])))
	if int32(uint32(R)>>16) != k {
		goto E
	}
	dA = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	aC = c + dA
	aD = R & 65535
	aE = aD << 3
	fW = int64(*(*uint8)(unsafe.Add(a, uint32(aC+aD+aE&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = fW
	jQ = *(*float64)(unsafe.Add(a, uint32(aC+aE+R&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = jQ
aF:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = ai
	bJ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bJ
	bK = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ai
	fZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	f0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = f0
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fZ
	Fn9870(m, b+2448, b+1760, b+1744, b+1728)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	if e != 0 {
		goto F
	}
	aF = 0
	jR = *(*float64)(unsafe.Add(a, uint32(l2)))
	f1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if f1 == 7 {
		goto aG
	}
	l = aF
aH:
	if l == 0 {
		n = aF
		goto aI
	}
	dD = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = dD
aI:
	if n == 0 {
		goto G
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[67])))
	if int32(uint32(S)>>16) != n {
		goto G
	}
	dE = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	aG = c + dE
	aH = S & 65535
	aI = aH << 3
	f2 = int64(*(*uint8)(unsafe.Add(a, uint32(aG+aH+aI&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = f2
	jS = *(*float64)(unsafe.Add(a, uint32(aG+aI+S&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = jS
aJ:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bL
	Fn10157(m, b+2480, b+1696, 97528, 3211728)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = f6
	Fn7716(m, b+4640, b+1680)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	if 1 < uint64(bN+-1) {
		goto aK
	}
	cV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	cW = float64(0)
	if base.F64_gt(cV, cW)|base.F64_lt(cV, cW) != 1 {
		goto k
	}
F:
	dU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dU == 0 {
		goto aL
	}
	gy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = gB
	Fn9166(m, b+4640, b+1488, 136616, b+1472, 3212088, 1)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = gD
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = bO
	bP = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bP
	gE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = gF
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bP
	Fn9166(m, b+4640, b+1456, 148536, b+1440, 3212160, 1)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	gG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = gH
	aO = 0
	jV = *(*float64)(unsafe.Add(a, uint32(l2)))
	gI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gI == 7 {
		goto aM
	}
	q = aO
aN:
	if q == 0 {
		r = aO
		goto aO
	}
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = dX
aO:
	if r == 0 {
		goto H
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[68])))
	if int32(uint32(U)>>16) != r {
		goto H
	}
	dY = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	aP = c + dY
	aQ = U & 65535
	aR = aQ << 3
	gJ = int64(*(*uint8)(unsafe.Add(a, uint32(aP+aQ+aR&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = gJ
	jW = *(*float64)(unsafe.Add(a, uint32(aP+aR+U&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = jW
aP:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bQ
	gM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = gN
	Fn9881(m, b+2464, b+1408, b+1392)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+2504))
	if d1 == 0 {
		goto aQ
	}
	gO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = gR
	aS = 1
	Fn9166(m, b+2432, b+1376, 147544, b+1360, 3212304, aS)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	D = aS
	goto f
U:
	if bF == 0 {
		goto d
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = fI
	dt = Fn10003(m, b+1872)
	a = m.M
	if dt == 0 {
		goto d
	}
	goto p
ax:
	h = base.I32_trunc_sat_f64_u(jN)
	goto ay
C:
	fN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = fO
	Fn9162(m, b+4640, b+1856, 267872, 3211512)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto aA
aB:
	if bI == 0 {
		goto D
	}
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = fS
	dy = Fn10003(m, b+1792)
	a = m.M
	if dy != 0 {
		goto d
	}
	goto D
aC:
	j = base.I32_trunc_sat_f64_u(jP)
	goto aD
E:
	fX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = fY
	Fn9162(m, b+4640, b+1776, 269720, 3211584)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	goto aF
aG:
	l = base.I32_trunc_sat_f64_u(jR)
	goto aH
G:
	f3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = f4
	Fn9162(m, b+4640, b+1712, 245536, 3211656)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto aJ
k:
	dJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dJ == 0 {
		goto aR
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = gc
	Fn9166(m, b+2496, b+1648, 136616, b+1632, 3211800, 1)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	gd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gg
	Fn9166(m, b+4640, b+1616, 148536, b+1600, 3211872, 1)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	gh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = gk
	aJ = 0
	jT = *(*float64)(unsafe.Add(a, uint32(l2)))
	gl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gl == 7 {
		goto aS
	}
	o = aJ
aT:
	if o == 0 {
		p = aJ
		goto aU
	}
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = dM
aU:
	if p == 0 {
		goto I
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[69])))
	if int32(uint32(T)>>16) != p {
		goto I
	}
	dN = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	aK = c + dN
	aL = T & 65535
	aM = aL << 3
	gm = int64(*(*uint8)(unsafe.Add(a, uint32(aK+aL+aM&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = gm
	jU = *(*float64)(unsafe.Add(a, uint32(aK+aM+T&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = jU
aV:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ak
	gq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = gt
	Fn9870(m, b+2416, b+1568, b+1552, b+1536)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+2504))
	if dQ == 0 {
		goto aW
	}
	gu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = gx
	aN = 1
	Fn9166(m, b+2400, b+1520, 147544, b+1504, 3212016, aN)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	D = aN
	goto f
aK:
	if bN == 0 {
		goto k
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = f8
	dI = Fn10003(m, b+1664)
	a = m.M
	if dI != 0 {
		goto F
	}
	goto k
aW:
	Fn10017(m, 42, 96824)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	Fn10017(m, 42, 96824)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	o = base.I32_trunc_sat_f64_u(jT)
	goto aT
I:
	gn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = gp
	Fn9162(m, b+4640, b+1584, 245696, 3211944)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto aV
aQ:
	Fn10017(m, 42, 96824)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	Fn10017(m, 42, 96824)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	q = base.I32_trunc_sat_f64_u(jV)
	goto aN
H:
	gK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = gL
	Fn9162(m, b+4640, b+1424, 269720, 3212232)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	goto aP
aX:
	Fn10017(m, 42, 96824)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	Fn10017(m, 42, 96824)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	s = base.I32_trunc_sat_f64_u(jX)
	goto W
q:
	gU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = gV
	Fn9162(m, b+4640, b+1344, 245536, 3212376)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	goto Y
r:
	gY = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = g1
	aX = 0
	jZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	g2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if g2 == 7 {
		goto aY
	}
	u = aX
aZ:
	if u == 0 {
		v = aX
		goto a0
	}
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = eb
a0:
	if v == 0 {
		goto J
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[70])))
	if int32(uint32(W)>>16) != v {
		goto J
	}
	ec = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	aY = c + ec
	aZ = W & 65535
	a0 = aZ << 3
	g3 = int64(*(*uint8)(unsafe.Add(a, uint32(aY+aZ+a0&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = g3
	j0 = *(*float64)(unsafe.Add(a, uint32(aY+a0+W&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = j0
a1:
	am = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = am
	bX = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bX
	bY = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = an
	g6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	g7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = g7
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = g6
	Fn9870(m, b+4640, b+1264, b+1248, b+1232)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = g9
	ef = *(*int32)(unsafe.Add(a, uint32(b)+2504))
	if ef == 0 {
		goto a2
	}
	ha = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = hd
	Fn9166(m, b+4640, b+1216, 136616, b+1200, 3212592, 1)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	he = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = hf
	eh = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if eh == 0 {
		goto a3
	}
	hg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = hj
	Fn9166(m, b+4640, b+1184, 148536, b+1168, 3212664, 1)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto ac
Z:
	if bW == 0 {
		goto e
	}
	gW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = gX
	ea = Fn10003(m, b+1296)
	a = m.M
	if ea == 0 {
		goto e
	}
	goto r
aY:
	u = base.I32_trunc_sat_f64_u(jZ)
	goto aZ
J:
	g4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = g5
	Fn9162(m, b+4640, b+1280, 269720, 3212520)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	goto a1
a3:
	Fn10017(m, 42, 96824)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	Fn10017(m, 42, 96824)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	hm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = hp
	Fn10155(m, b+4640, b+1136, 245448, 3212736, 1)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = b1
	b2 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = b2
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = b2
	a1 = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = base.F64_convert_i32_u(a1)
	a2 = c + a1
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(a2)+144)))
	j1 = *(*float64)(unsafe.Add(a, uint32(a2)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = j1
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = b3
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = hq
	Fn10157(m, b+2384, b+1120, 235184, 3212808)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = hw
	Fn10157(m, b+4640, b+1104, 3152, 3212880)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	j2 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	hx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	Fn9120(m, b+2336, 2)
	a = m.M
	j3 = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	w = c + base.I32_trunc_sat_f64_u(j3)
	*(*uint8)(unsafe.Add(a, uint32(w)+16)) = uint8(hx)
	*(*float64)(unsafe.Add(a, uint32(w)+24)) = j2
	ep = 1
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(ep)
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	if a3 != 0 {
		goto a4
	}
	eq = Fn10115(m, 280784)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = base.F64_convert_i32_u(eq)
	b4 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = b4
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = hA
	Fn9394(m, b+4640, b+1088, 2216400, b+1072)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
a5:
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hE = *(*int64)(unsafe.Add(a, uint32(l2)))
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = hG
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = hE
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = hD
	hH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = hK
	Fn9933(m, b+2176, b+1056, b+1040, b+1024, b+1008, b+992)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = hM
	Fn10015(m, b+976)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	if bZ == 0 {
		goto t
	}
	hk = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = hl
	el = Fn10003(m, b+1152)
	a = m.M
	if el == 0 {
		goto t
	}
	goto s
a4:
	*(*uint16)(unsafe.Add(a, uint32(w)+6)) = uint16(a3)
	goto a5
ad:
	x = base.I32_trunc_sat_f64_u(j4)
	goto ae
u:
	hZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = h0
	Fn9162(m, b+4640, b+896, 267904, 3213096)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	goto ag
v:
	h5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = h6
	a8 = 0
	j6 = *(*float64)(unsafe.Add(a, uint32(l2)))
	h7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if h7 == 7 {
		goto a6
	}
	z = a8
a7:
	if z == 0 {
		A = a8
		goto a8
	}
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(c+z)+6)))
	A = eC
a8:
	if A == 0 {
		goto K
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+A<<2&28)+uint32(_consts[72])))
	if int32(uint32(Y)>>16) != A {
		goto K
	}
	eD = *(*int32)(unsafe.Add(a, uint32(c+z)+12))
	a9 = c + eD
	ba = Y & 65535
	bb = ba << 3
	h8 = int64(*(*uint8)(unsafe.Add(a, uint32(a9+ba+bb&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = h8
	j7 = *(*float64)(unsafe.Add(a, uint32(a9+bb+Y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = j7
a9:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ca
	ib = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ic
	Fn9881(m, b+4640, b+800, b+784)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	id = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = ie
	eG = *(*int32)(unsafe.Add(a, uint32(b)+2440))
	if eG == 0 {
		goto aX
	}
	ig = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ij
	bc = 1
	Fn9166(m, b+2384, b+768, 147544, b+752, 3213240, bc)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	D = bc
	goto f
ah:
	if b9 == 0 {
		goto w
	}
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = h4
	eB = Fn10003(m, b+832)
	a = m.M
	if eB == 0 {
		goto w
	}
	goto v
a6:
	z = base.I32_trunc_sat_f64_u(j6)
	goto a7
K:
	h9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ia
	Fn9162(m, b+4640, b+816, 269720, 3213168)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	goto a9
ai:
	B = base.I32_trunc_sat_f64_u(j8)
	goto aj
x:
	iq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ir
	Fn9162(m, b+4640, b+736, 245696, 3213312)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	goto al
y:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	if 1 < uint64(cf+-1) {
		goto ba
	}
	c5 = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	c6 = float64(0)
	if base.F64_gt(c5, c6)|base.F64_lt(c5, c6) == 1 {
		goto L
	}
	goto b
an:
	if ce == 0 {
		goto b
	}
	iG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = iH
	eS = Fn10003(m, b+608)
	a = m.M
	if eS == 0 {
		goto b
	}
	goto y
L:
	iK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = iL
	bh = 0
	ka = *(*float64)(unsafe.Add(a, uint32(l2)))
	iM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iM == 7 {
		goto bb
	}
	E = bh
bc:
	if E == 0 {
		F = bh
		goto bd
	}
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(c+E)+6)))
	F = eU
bd:
	if F == 0 {
		goto M
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+F<<2&28)+uint32(_consts[73])))
	if int32(uint32(aa)>>16) != F {
		goto M
	}
	eV = *(*int32)(unsafe.Add(a, uint32(c+E)+12))
	bi = c + eV
	bj = aa & 65535
	bk = bj << 3
	iN = int64(*(*uint8)(unsafe.Add(a, uint32(bi+bj+bk&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = iN
	kb = *(*float64)(unsafe.Add(a, uint32(bi+bk+aa&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = kb
be:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = ch
	ci = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = ci
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = base.F64_convert_i32_u(l1)
	bl = *(*int32)(unsafe.Add(a, uint32(c+l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = base.F64_convert_i32_u(bl)
	bm = c + bl
	cj = int64(*(*uint8)(unsafe.Add(a, uint32(bm)+944)))
	kc = *(*float64)(unsafe.Add(a, uint32(bm)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = kc
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cj
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = iQ
	Fn10157(m, b+4640, b+560, 275456, 3213600)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = cl
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	iU = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = iU
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = iT
	iV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = iW
	Fn9876(m, b+4640, b+544, b+528, b+512, b+496)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	goto b
ba:
	if cf == 0 {
		goto b
	}
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = iJ
	eT = Fn10003(m, b+592)
	a = m.M
	if eT == 0 {
		goto b
	}
	goto L
bb:
	E = base.I32_trunc_sat_f64_u(ka)
	goto bc
M:
	iO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = iP
	Fn9162(m, b+4640, b+576, 245448, 3213528)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	goto be
g:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	if 1 < uint64(cn+-1) {
		goto bf
	}
	c9 = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	da = float64(0)
	if base.F64_gt(c9, da)|base.F64_lt(c9, da) == 1 {
		goto h
	}
	goto i
ao:
	if cm == 0 {
		goto g
	}
	iX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = iY
	eZ = Fn10003(m, b+480)
	a = m.M
	if eZ != 0 {
		goto h
	}
	goto g
bf:
	if cn == 0 {
		goto i
	}
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = i0
	e0 = Fn10003(m, b+464)
	a = m.M
	if e0 == 0 {
		goto i
	}
	goto h
ap:
	G = base.I32_trunc_sat_f64_u(kd)
	goto aq
z:
	i5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = i6
	Fn9162(m, b+4640, b+448, 278144, 3213672)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	goto as
j:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	if 1 < uint64(cD+-1) {
		goto bg
	}
	dd = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	de = float64(0)
	if base.F64_gt(dd, de)|base.F64_lt(dd, de) != 1 {
		goto l
	}
	goto c
at:
	if cC == 0 {
		goto j
	}
	jh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ji
	fa = Fn10003(m, b+272)
	a = m.M
	if fa != 0 {
		goto c
	}
	goto j
l:
	jl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = jm
	br = 0
	kf = *(*float64)(unsafe.Add(a, uint32(l2)))
	jn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jn == 7 {
		goto bh
	}
	I = br
bi:
	if I == 0 {
		J = br
		goto bj
	}
	fc = int32(*(*uint16)(unsafe.Add(a, uint32(c+I)+6)))
	J = fc
bj:
	if J == 0 {
		goto N
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+J<<2&28)+uint32(_consts[74])))
	if int32(uint32(ac)>>16) != J {
		goto N
	}
	fd = *(*int32)(unsafe.Add(a, uint32(c+I)+12))
	bs = c + fd
	bt = ac & 65535
	bu = bt << 3
	jo = int64(*(*uint8)(unsafe.Add(a, uint32(bs+bt+bu&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57]))) = jo
	kg = *(*float64)(unsafe.Add(a, uint32(bs+bu+ac&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[58]))) = kg
bk:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = cE
	jr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = js
	Fn10157(m, b+4640, b+224, 147544, 3214176)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cG
	Fn10157(m, b+4640, b+208, 368, 3214248)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = cI
	jt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ju
	Fn10157(m, b+4640, b+192, 128032, 3214320)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cK
	Fn10157(m, b+4640, b+176, 128016, 3214392)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = cN
	N = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = N
	O = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = O
	jv = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jA
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	Fn9924(m, b+4640, b+160, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	goto c
bg:
	if cD == 0 {
		goto l
	}
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = jk
	fb = Fn10003(m, b+256)
	a = m.M
	if fb != 0 {
		goto c
	}
	goto l
bh:
	I = base.I32_trunc_sat_f64_u(kf)
	goto bi
N:
	jp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = jq
	Fn9162(m, b+4640, b+240, 280808, 3214104)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	goto bk
au:
	K = base.I32_trunc_sat_f64_u(kh)
	goto av
A:
	jF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jG
	Fn9162(m, b+4640, b+64, 280672, 3214464)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	goto B
	goto B
}
func Fn7959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var de, b, df, dg, aA, c, p, dh, q, V, di, aB, aC, aD, dj, dk int32
	var dl, aE, W, aF, e, aG, dm, dn, do, X, dp, dq, dr, aH, ds, dt int32
	var f, du, Y, dv, dw, aI, r, dx, s, Z, dy, aJ, aK, aL, dz, aM int32
	var dA, t, dB, aN, dC, dD, dE, dF, aO, u, dG, v, aa, dH, aP, aQ int32
	var aR, dI, dJ, dK, dL, dM, dN, aS, w, dO, x, ab, dP, aT, aU, aV int32
	var dQ, dR, dS, dT, dU, dV, ac, aW, y, dW, z, ad, dX, aX, aY, aZ int32
	var dY, dZ, a0, a1, i, a2, ae, d0, d1, d2, d3, d4, d5, d6, d7, d8 int32
	var a3, af, d9, ea, a4, A, eb, B, ag, ec, a5, a6, a7, ed, a8, C int32
	var ee, D, ah, ef, a9, ba, bb, eg, eh, ei, ej, ek, el, em, bc, E int32
	var en, F, ai, eo, bd, be, bf, ep, eq, bg, bh, G, er, H, aj, es int32
	var bi, bj, bk, et, bl, I, eu, J, ak, ev, bm, bn, bo, ew, ex, ey int32
	var bp, g, bq, ez, eA, eB, eC, eD, eE, K, L, br, eF, eG, eH, eI int32
	var eJ, bs, bt, bu, bv, N, eK, O, al, eL, bw, bx, by, eM, eN, bz int32
	var P, eO, Q, am, eP, bA, bB, bC, eQ, eR, eS, eT, bD, R, eU, S int32
	var an, eV, bE, bF, bG, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, bH int32
	var T, e6, U, ao, e7, bI, bJ, bK, e8, e9, fa, fb, fc, fd, fe int32
	var d, ff, fg, fh, fi, bL, bM, bN, bO, fj, bP, fk, fl, fm, fn, bQ int64
	var j, fo, fp, fq, fr, k, bR, bS, fs, ft, bT, bU, fu, bV, fv, ap int64
	var aq, ar, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ int64
	var fK, bW, bX, bY, fL, fM, fN, fO, bZ, fP, fQ, fR, fS, fT, fU, fV int64
	var fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, b0, b1, b2 int64
	var b3, b4, f9, ga, as, b5, gb, gc, b6, gd, ge, b7, at, gf, gg, gh int64
	var gi, gj, gk, gl, b8, b9, ca, gm, gn, gp, cb, cc, cd, gq, gr, gs int64
	var gt, gu, gv, gw, gx, gy, gz, ce, cf, cg, gA, l, gB, gC, gD, gE int64
	var gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, ch, ci int64
	var gT, cj, gU, gV, gW, ck, cl, gX, gY, gZ, g0, au, g1, cm, g2, g3 int64
	var g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, cn, co, hg, hh int64
	var hi, hj, cp, cq, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv int64
	var hw, hx, hy, hz, hA, hB, hC, hD, cr, cs, o, ct, hE, hF, hG, hH int64
	var hI, hJ, hK, hL, hM, hN, cu, cv, hO, hP, hQ, hR, cw, cx, cy, cz int64
	var hS, hT, hU, hV, hW, hX, hY, cA, hZ, h0, h1, h2, h3, cB, h4, h5 int64
	var h6, h7, h8, h9, ia, cC, ib, ic, id, ie, ig, ih, ii, cD, cE, ij int64
	var ik, il, im, in, io, ip, iq, ir, is, cF, cG, cH, it, iu, iv, iw int64
	var ix, iy, iz, iA, iB, iC, iD, iE, cI, cJ, cK, cL, iF, iG, iH, iI int64
	var iJ, iK, iL, iM, cM, cN, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW int64
	var iX, iY, iZ, i0, cO, cP, cQ, i1, i2, i3, cR, cS, i4, i5, i6, i7 int64
	var i8, i9, ja, jb, jc, jd, je, jf, cT, cU, jg, jh, ji, jj, jk, jl int64
	var jm, jn, jo, jp, jq, jr, js, jt, av, aw, cV, cW, ju, jv, jw, jx int64
	var jy, jz, jA, cX, jB, cY, cZ, c0, jC, jD, jE, jF, jG, jH, jI, jJ float64
	var c1, c2, c3, c4, c5, jK, jL, jM, jN, jO, c6, ax, h, jP, jQ, jR float64
	var c7, c8, jS, jT, jU, jV, c9, jW, jX, jY, jZ, j0, j1, j2, j3, j4 float64
	var j5, j6, j7, j8, n, da, ay, db, dc, az, dd, j9, ka, kb, kc, kd float64
	var ke, kf, kg, kh float64
	de = m.G0
	b = de - 4272
	m.G0 = b
	if 33030144 <= uint32(b+2208) {
		goto p
	}
	df = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(df-(b+2208)) < 131073 {
		goto p
	}
	Fn8678(m, b+2208)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
p:
	d = 0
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
	aA = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	jy = *(*float64)(unsafe.Add(a, uint32(l2)))
	ff = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ff == 7 {
		goto L
	}
	p = aA
M:
	if p == 0 {
		q = aA
		goto N
	}
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = dh
N:
	if q == 0 {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[75])))
	if int32(uint32(V)>>16) != q {
		goto q
	}
	di = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	aB = c + di
	aC = V & 65535
	aD = aC << 3
	fg = int64(*(*uint8)(unsafe.Add(a, uint32(aB+aC+aD&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = fg
	jz = *(*float64)(unsafe.Add(a, uint32(aB+aD+V&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = jz
O:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bL
	Fn10157(m, b+2176, b+1712, 263216, 3412176)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bO
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = fj
	bP = bO & 4294967295
	if bP == 72 {
		goto P
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = fl
	Fn9115(m, b+2144, b+1696)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = fn
	Fn10116(m, b+1680)
	a = m.M
P:
	jA = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	aE = base.I32_trunc_sat_f64_u(jA)
	W = c + aE
	cX = *(*float64)(unsafe.Add(a, uint32(l4)))
	bQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aF = base.I32_wrap_i64(bQ)
	e = 0
c:
	if bP != 72 {
		goto Q
	}
	aG = *(*int32)(unsafe.Add(a, uint32(W)))
	if aG <= e {
		goto e
	}
	if uint32(aG) <= uint32(e) {
		goto f
	}
	dm = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if uint32(dm) <= uint32(e) {
		goto f
	}
	dn = *(*int32)(unsafe.Add(a, uint32(W)+4))
	j = *(*int64)(unsafe.Add(a, uint32(c+dn+e<<3)))
	if j == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(j) {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = j
g:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bU
	fu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = fu
	if base.I32_wrap_i64(bU) != 0 {
		goto S
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = base.F64_convert_i32_u(aE)
	bV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bV
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fv
	Fn9424(m, b+2096, b+1632, e)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
S:
	f = e + 1
h:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ap
	Fn10157(m, b+4256, b+1616, 368, 3412248)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = ar
	fw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = fw
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	if ar != 1 {
		goto T
	}
	if bQ != 1 {
		e = f
		goto c
	}
	if base.F64_ne(c0, cX) != 0 {
		e = f
		goto c
	}
i:
	fF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = fG
	aI = 0
	jC = *(*float64)(unsafe.Add(a, uint32(l2)))
	fH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fH == 7 {
		goto U
	}
	r = aI
V:
	if r == 0 {
		s = aI
		goto W
	}
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = dx
W:
	if s == 0 {
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[78])))
	if int32(uint32(Z)>>16) != s {
		goto r
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	aJ = c + dy
	aK = Z & 65535
	aL = aK << 3
	fI = int64(*(*uint8)(unsafe.Add(a, uint32(aJ+aK+aL&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = fI
	jD = *(*float64)(unsafe.Add(a, uint32(aJ+aL+Z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = jD
X:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bW
	aM = c + l1
	bY = int64(*(*uint8)(unsafe.Add(a, uint32(aM)+144)))
	jE = *(*float64)(unsafe.Add(a, uint32(aM)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = jE
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bY
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = fL
	Fn10157(m, b+2016, b+1520, 236032, 3412392)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = fN
	jF = *(*float64)(unsafe.Add(a, uint32(l4)))
	fO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Fn9120(m, b+1984, 2)
	a = m.M
	jG = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	t = c + base.I32_trunc_sat_f64_u(jG)
	*(*uint8)(unsafe.Add(a, uint32(t)+16)) = uint8(fO)
	*(*float64)(unsafe.Add(a, uint32(t)+24)) = jF
	dB = 1
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(dB)
	aN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79])))
	if aN != 0 {
		goto Y
	}
	dC = Fn10115(m, 294736)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1888)) = base.F64_convert_i32_u(dC)
	bZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bZ
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fR
	Fn9394(m, b+4256, b+1504, 2221368, b+1488)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
Z:
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	fV = *(*int64)(unsafe.Add(a, uint32(l2)))
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fV
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fU
	fY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = f1
	Fn9933(m, b+4256, b+1472, b+1456, b+1440, b+1424, b+1408)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
e:
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	if f2 != 0 {
		goto aa
	}
	jH = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.I32_trunc_sat_f64_u(jH) == 0 {
		goto ab
	}
aa:
	Fn10117(m)
	a = m.M
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = f4
	Fn9116(m, b+4256, b+1392)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
ab:
	aO = 0
	jI = *(*float64)(unsafe.Add(a, uint32(l2)))
	f5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if f5 == 7 {
		goto ac
	}
	u = aO
ad:
	if u == 0 {
		v = aO
		goto ae
	}
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = dG
ae:
	if v == 0 {
		goto s
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[80])))
	if int32(uint32(aa)>>16) != v {
		goto s
	}
	dH = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	aP = c + dH
	aQ = aa & 65535
	aR = aQ << 3
	f6 = int64(*(*uint8)(unsafe.Add(a, uint32(aP+aQ+aR&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = f6
	jJ = *(*float64)(unsafe.Add(a, uint32(aP+aR+aa&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = jJ
af:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = b0
	Fn10157(m, b+4256, b+1360, 97528, 3412536)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = b2
	Fn7957(m, b+4256, b+1344)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	if 1 < uint64(b4+-1) {
		goto ag
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	c2 = float64(0)
	if base.F64_gt(c1, c2)|base.F64_lt(c1, c2) == 1 {
		goto t
	}
u:
	as = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = as
	b5 = 4634696597773484032
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = b5
	gb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = as
	Fn9906(m, b+1872, b+1312, b+1296)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	if 1 < uint64(b6+-1) {
		goto ah
	}
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	c4 = float64(0)
	if base.F64_gt(c3, c4)|base.F64_lt(c3, c4) != 1 {
		goto j
	}
	b7 = as
ai:
	at = b7
	c5 = float64(2)
aj:
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = at
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = gf
ak:
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = gh
	aS = 0
	jK = *(*float64)(unsafe.Add(a, uint32(l2)))
	gi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gi == 7 {
		goto al
	}
	w = aS
am:
	if w == 0 {
		x = aS
		goto an
	}
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = dO
an:
	if x == 0 {
		goto v
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[81])))
	if int32(uint32(ab)>>16) != x {
		goto v
	}
	dP = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	aT = c + dP
	aU = ab & 65535
	aV = aU << 3
	gj = int64(*(*uint8)(unsafe.Add(a, uint32(aT+aU+aV&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = gj
	jL = *(*float64)(unsafe.Add(a, uint32(aT+aV+ab&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = jL
ao:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = b8
	Fn10157(m, b+4256, b+1248, 263216, 3412680)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ca
	gm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = gm
	if base.I32_wrap_i64(ca) != 72 {
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 1
	jM = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	dS = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(jM))))
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_u(dS)
	ac = b + 2160
w:
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 1
	jO = *(*float64)(unsafe.Add(a, uint32(ac)))
	c6 = base.F64_add(jO, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = c6
	ax = c6
aq:
	if base.F64_ge(ax, float64(0)) == 0 {
		goto b
	}
	h = ax
ar:
	aW = 0
	jP = *(*float64)(unsafe.Add(a, uint32(l2)))
	gw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gw == 7 {
		goto as
	}
	y = aW
at:
	if y == 0 {
		z = aW
		goto au
	}
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = dW
au:
	if z == 0 {
		goto x
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+3412752+z<<2&28)))
	if int32(uint32(ad)>>16) != z {
		goto x
	}
	dX = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	aX = c + dX
	aY = ad & 65535
	aZ = aY << 3
	gx = int64(*(*uint8)(unsafe.Add(a, uint32(aX+aY+aZ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = gx
	jQ = *(*float64)(unsafe.Add(a, uint32(aX+aZ+ad&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = jQ
av:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ce
	Fn10157(m, b+4256, b+1152, 263216, 3412824)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = cg
	gA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = gA
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = h
	a0 = base.I32_wrap_i64(cg)
	if a0 != 72 {
		goto aw
	}
	if base.F64_gt(h, float64(-1)) == 0 {
		goto y
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto y
	}
	i = base.I32_trunc_sat_f64_u(h)
ax:
	if 2147483646 < uint32(i) {
		goto z
	}
	if base.F64_ne(h, base.F64_convert_i32_u(i)) != 0 {
		goto z
	}
	jR = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	a2 = base.I32_trunc_sat_f64_u(jR)
	ae = c + a2
	d0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(d0) <= uint32(i) {
		goto k
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if uint32(d1) <= uint32(i) {
		goto k
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	l = *(*int64)(unsafe.Add(a, uint32(c+d2+i<<3)))
	if l == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(l) {
		goto ay
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = l
l:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ci
	gT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = gT
	if base.I32_wrap_i64(ci) != 0 {
		goto az
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1824)) = base.F64_convert_i32_u(a2)
	cj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cj
	gU = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gU
	Fn9424(m, b+2128, b+1040, i)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
az:
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = gW
m:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ck
	Fn10157(m, b+2192, b+1024, 294760, 3412896)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = g0
	Fn10157(m, b+4256, b+1008, 128016, 3412968)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = au
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = g1
	c7 = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	if cm != 1 {
		goto aA
	}
	if au != 1 {
		goto b
	}
	if base.F64_eq(c7, c8) != 0 {
		goto d
	}
b:
	bc = 0
	jW = *(*float64)(unsafe.Add(a, uint32(l2)))
	hA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hA == 7 {
		goto aB
	}
	E = bc
aC:
	if E == 0 {
		F = bc
		goto aD
	}
	en = int32(*(*uint16)(unsafe.Add(a, uint32(c+E)+6)))
	F = en
aD:
	if F == 0 {
		goto A
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+F<<2&28)+uint32(_consts[82])))
	if int32(uint32(ai)>>16) != F {
		goto A
	}
	eo = *(*int32)(unsafe.Add(a, uint32(c+E)+12))
	bd = c + eo
	be = ai & 65535
	bf = be << 3
	hB = int64(*(*uint8)(unsafe.Add(a, uint32(bd+be+bf&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = hB
	jX = *(*float64)(unsafe.Add(a, uint32(bd+bf+ai&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = jX
aE:
	cr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cr
	Fn10157(m, b+4256, b+752, 263216, 3413472)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = o
	ct = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = ct
	if o == 0 {
		goto B
	}
	jY = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	bg = base.I32_trunc_sat_f64_u(jY)
	if o != 7 {
		goto aF
	}
	if bg == 0 {
		goto B
	}
aF:
	hE = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = hJ
	bh = 0
	jZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	hK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hK == 7 {
		goto aG
	}
	G = bh
aH:
	if G == 0 {
		H = bh
		goto aI
	}
	er = int32(*(*uint16)(unsafe.Add(a, uint32(c+G)+6)))
	H = er
aI:
	if H == 0 {
		goto C
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+H<<2&28)+uint32(_consts[83])))
	if int32(uint32(aj)>>16) != H {
		goto C
	}
	es = *(*int32)(unsafe.Add(a, uint32(c+G)+12))
	bi = c + es
	bj = aj & 65535
	bk = bj << 3
	hL = int64(*(*uint8)(unsafe.Add(a, uint32(bi+bj+bk&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = hL
	j0 = *(*float64)(unsafe.Add(a, uint32(bi+bk+aj&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = j0
aJ:
	cu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = cu
	bl = 0
	j1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	hO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hO == 7 {
		goto aK
	}
	I = bl
aL:
	if I == 0 {
		J = bl
		goto aM
	}
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(c+I)+6)))
	J = eu
aM:
	if J == 0 {
		goto D
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+J<<2&28)+uint32(_consts[84])))
	if int32(uint32(ak)>>16) != J {
		goto D
	}
	ev = *(*int32)(unsafe.Add(a, uint32(c+I)+12))
	bm = c + ev
	bn = ak & 65535
	bo = bn << 3
	hP = int64(*(*uint8)(unsafe.Add(a, uint32(bm+bn+bo&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = hP
	j2 = *(*float64)(unsafe.Add(a, uint32(bm+bo+ak&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = j2
aN:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cw
	Fn10157(m, b+4256, b+704, 128016, 3413688)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = cz
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hV
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hU
	Fn9870(m, b+4256, b+688, b+672, b+656)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	j3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	hW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	bp = 3
	Fn9120(m, b+2032, bp)
	a = m.M
	j4 = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	g = c + base.I32_trunc_sat_f64_u(j4)
	j5 = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = j5
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(hX)
	j6 = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = j6
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(hY)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(hW)
	*(*float64)(unsafe.Add(a, uint32(g)+40)) = j3
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(bp)
	bq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
	if bq != 0 {
		goto aO
	}
	ez = Fn10115(m, 294784)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_convert_i32_u(ez)
	cA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cA
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = h1
	Fn9394(m, b+4256, b+640, 2221440, b+624)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
aP:
	if base.I32_wrap_i64(o) != 72 {
		goto aQ
	}
	eB = *(*int32)(unsafe.Add(a, uint32(c+bg)+12))
	if eB == 0 {
		goto aR
	}
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = h3
	Fn10157(m, b+4256, b+544, 111680, 3413760)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	j7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = j7
	cB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cB
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = h8
	Fn9870(m, b+2000, b+528, b+512, b+496)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
aS:
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ii
aT:
	ir = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = is
	cF = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if base.I32_wrap_i64(cF) != 4 {
		goto aU
	}
	cG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = cG
	cH = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = cH
	it = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	iu = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = iu
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = it
	Fn9070(m, b+4256, 6, b+416, b+400)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	iv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = iw
	j8 = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	az = j8
aV:
	dd = float64(0)
	if base.F64_gt(az, dd)|base.F64_lt(az, dd) != 1 {
		goto aW
	}
	iz = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = iA
	bv = 0
	j9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	iB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iB == 7 {
		goto aX
	}
	N = bv
aY:
	if N == 0 {
		O = bv
		goto aZ
	}
	eK = int32(*(*uint16)(unsafe.Add(a, uint32(c+N)+6)))
	O = eK
aZ:
	if O == 0 {
		goto E
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+O<<2&28)+uint32(_consts[86])))
	if int32(uint32(al)>>16) != O {
		goto E
	}
	eL = *(*int32)(unsafe.Add(a, uint32(c+N)+12))
	bw = c + eL
	bx = al & 65535
	by = bx << 3
	iC = int64(*(*uint8)(unsafe.Add(a, uint32(bw+bx+by&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = iC
	ka = *(*float64)(unsafe.Add(a, uint32(bw+by+al&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = ka
a0:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = cJ
	cK = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = cK
	cL = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cI
	iF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	iG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = iG
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = iF
	Fn9870(m, b+4256, b+368, b+352, b+336)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	iH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = iI
a1:
	eS = *(*int32)(unsafe.Add(a, uint32(b)+2200))
	if eS == 0 {
		goto a2
	}
	iR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = iU
	Fn9166(m, b+4256, b+272, 127048, b+256, 3413976, 1)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	iV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = iW
	bD = 0
	kd = *(*float64)(unsafe.Add(a, uint32(l2)))
	iX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iX == 7 {
		goto a3
	}
	R = bD
a4:
	if R == 0 {
		S = bD
		goto a5
	}
	eU = int32(*(*uint16)(unsafe.Add(a, uint32(c+R)+6)))
	S = eU
a5:
	if S == 0 {
		goto F
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+S<<2&28)+uint32(_consts[87])))
	if int32(uint32(an)>>16) != S {
		goto F
	}
	eV = *(*int32)(unsafe.Add(a, uint32(c+R)+12))
	bE = c + eV
	bF = an & 65535
	bG = bF << 3
	iY = int64(*(*uint8)(unsafe.Add(a, uint32(bE+bF+bG&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = iY
	ke = *(*float64)(unsafe.Add(a, uint32(bE+bG+an&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = ke
a6:
	cO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cO
	Fn10157(m, b+4256, b+224, 263216, 3414120)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = cQ
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = i1
	if base.I32_wrap_i64(cQ) != 72 {
		goto a7
	}
	kf = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	eY = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(kf))+12))
	if eY == 0 {
		goto a8
	}
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i3
	Fn10157(m, b+4256, b+160, 212544, 3414192)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cR
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i5
	Fn9881(m, b+4256, b+144, b+128)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = i7
a9:
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = jd
ba:
	e4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if e4 == 0 {
		goto bb
	}
	jk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jn
	Fn9166(m, b+4256, b+96, 132312, b+80, 3414264, 1)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	jo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = jp
	bH = 0
	kg = *(*float64)(unsafe.Add(a, uint32(l2)))
	jq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jq == 7 {
		goto bc
	}
	T = bH
bd:
	if T == 0 {
		U = bH
		goto be
	}
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+T)+6)))
	U = e6
be:
	if U == 0 {
		goto G
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+U<<2&28)+uint32(_consts[88])))
	if int32(uint32(ao)>>16) != U {
		goto G
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(c+T)+12))
	bI = c + e7
	bJ = ao & 65535
	bK = bJ << 3
	jr = int64(*(*uint8)(unsafe.Add(a, uint32(bI+bJ+bK&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = jr
	kh = *(*float64)(unsafe.Add(a, uint32(bI+bK+ao&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = kh
H:
	av = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = aw
	cV = 4681988791907385344
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = cV
	cW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aw
	ju = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jx
	*(*int64)(unsafe.Add(a, uint32(b))) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cW
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	e9 = m.ExcPending
	if e9 == 0 {
		m.G0 = b + 4272
		return
	}
a:
	return
L:
	p = base.I32_trunc_sat_f64_u(jy)
	goto M
q:
	fh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = fi
	Fn9162(m, b+4256, b+1728, 245536, 3412104)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto O
f:
	bT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = bT
	goto g
Q:
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = fp
	Fn9207(m, b+4256, b+1664)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = fr
	jB = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	X = c + base.I32_trunc_sat_f64_u(jB)
	dp = *(*int32)(unsafe.Add(a, uint32(X)))
	if uint32(dp) < 3 {
		goto n
	}
	dq = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if uint32(dq) <= 2 {
		goto n
	}
	dr = *(*int32)(unsafe.Add(a, uint32(X)+4))
	k = *(*int64)(unsafe.Add(a, uint32(c+dr)+16))
	if k == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(k) {
		goto bf
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = k
o:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	if 1 < uint64(bS+-1) {
		goto bg
	}
	cY = *(*float64)(unsafe.Add(a, uint32(b)+1904))
	cZ = float64(0)
	if base.F64_gt(cY, cZ)|base.F64_lt(cY, cZ) != 1 {
		f = e
		goto h
	}
	goto e
R:
	if j&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto g
n:
	bR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = bR
	goto o
bf:
	if k&4398046511104 != 0 {
		aH = b + 1904
		*(*int64)(unsafe.Add(a, uint32(aH)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aH))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto o
bg:
	if bS == 0 {
		f = e
		goto h
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ft
	ds = Fn10003(m, b+1648)
	a = m.M
	if ds != 0 {
		goto e
	}
	f = e
	goto h
T:
	Y = base.I32_wrap_i64(ar)
	if Y&-129 != 67 {
		goto bh
	}
	if aF&-129 == 67 {
		goto bi
	}
bh:
	if Y != aF {
		e = f
		goto c
	}
	if Y != 4 {
		goto bj
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = fA
	dv = Fn10146(m, b+1600, b+1584)
	a = m.M
	if dv != 0 {
		e = f
		goto c
	}
	goto i
bi:
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fE
	dw = Fn10130(m, b+1568, b+1552)
	a = m.M
	if dw == 0 {
		e = f
		goto c
	}
	goto i
bj:
	if base.I32_trunc_sat_f64_u(c0) != base.I32_trunc_sat_f64_u(cX) {
		e = f
		goto c
	}
	goto i
U:
	r = base.I32_trunc_sat_f64_u(jC)
	goto V
r:
	fJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fK
	Fn9162(m, b+4256, b+1536, 245448, 3412320)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto X
Y:
	*(*uint16)(unsafe.Add(a, uint32(t)+6)) = uint16(aN)
	goto Z
ac:
	u = base.I32_trunc_sat_f64_u(jI)
	goto ad
s:
	f7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = f8
	Fn9162(m, b+4256, b+1376, 245536, 3412464)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto af
t:
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = 4607182418800017408
	goto ak
ag:
	if b4 == 0 {
		goto u
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ga
	dL = Fn10003(m, b+1328)
	a = m.M
	if dL == 0 {
		goto u
	}
	goto t
j:
	at = 7
	c5 = float64(0)
	goto aj
ah:
	if b6 == 0 {
		goto j
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ge
	dN = Fn10003(m, b+1280)
	a = m.M
	if dN == 0 {
		goto j
	}
	b7 = 1
	goto ai
al:
	w = base.I32_trunc_sat_f64_u(jK)
	goto am
v:
	gk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = gl
	Fn9162(m, b+4256, b+1264, 245536, 3412608)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto ao
ap:
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = gp
	Fn9872(m, b+2160, b+1232)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	if base.I32_wrap_i64(cb) != 4 {
		goto bk
	}
	cc = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = cc
	cd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = cd
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cd
	Fn9070(m, b+4256, 1, b+1200, b+1184)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = gt
	jN = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	ax = jN
	goto aq
bk:
	if cb == 1 {
		ac = b + 2160
		goto w
	}
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = gv
	Fn9067(m, b+4256, b+1216)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	ac = b + 4256
	goto w
bb:
	Fn10017(m, 42, 96824)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	Fn10017(m, 42, 96824)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn10017(m, 42, 97192)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	Fn10017(m, 42, 96824)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	Fn10017(m, 42, 96824)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	goto b
as:
	y = base.I32_trunc_sat_f64_u(jP)
	goto at
x:
	gy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = gz
	Fn9162(m, b+4256, b+1168, 245536, 3412752)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	goto av
k:
	ch = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = ch
	goto l
aw:
	if a0&-129 != 67 {
		goto bo
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gK
	Fn9060(m, b+4256, b+1104, b+1088)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	gL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = gM
	goto m
y:
	if base.F64_gt(h, float64(0)) != 0 {
		goto bp
	}
	a1 = 0
bq:
	i = a1
	goto ax
bp:
	a1 = -1
	goto bq
z:
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = gE
	Fn9878(m, b+4256, b+1072, b+1056)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = gG
	goto m
ay:
	if l&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto l
bo:
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = gQ
	Fn9878(m, b+4256, b+1136, b+1120)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	gR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = gS
	goto m
d:
	ha = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = hb
	a4 = 0
	jS = *(*float64)(unsafe.Add(a, uint32(l2)))
	hc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hc == 7 {
		goto br
	}
	A = a4
bs:
	if A == 0 {
		B = a4
		goto bt
	}
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = eb
bt:
	if B == 0 {
		goto I
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+3413040+B<<2&28)))
	if int32(uint32(ag)>>16) != B {
		goto I
	}
	ec = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	a5 = c + ec
	a6 = ag & 65535
	a7 = a6 << 3
	hd = int64(*(*uint8)(unsafe.Add(a, uint32(a5+a6+a7&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = hd
	jT = *(*float64)(unsafe.Add(a, uint32(a5+a7+ag&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = jT
bu:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = cn
	a8 = 0
	jU = *(*float64)(unsafe.Add(a, uint32(l2)))
	hg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hg == 7 {
		goto bv
	}
	C = a8
bw:
	if C == 0 {
		D = a8
		goto bx
	}
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(c+C)+6)))
	D = ee
bx:
	if D == 0 {
		goto J
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+3413112+D<<2&28)))
	if int32(uint32(ah)>>16) != D {
		goto J
	}
	ef = *(*int32)(unsafe.Add(a, uint32(c+C)+12))
	a9 = c + ef
	ba = ah & 65535
	bb = ba << 3
	hh = int64(*(*uint8)(unsafe.Add(a, uint32(a9+ba+bb&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = hh
	jV = *(*float64)(unsafe.Add(a, uint32(a9+bb+ah&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = jV
by:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cp
	Fn10157(m, b+2064, b+896, 128016, 3413184)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hn = *(*int64)(unsafe.Add(a, uint32(l2)))
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hp
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hn
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hm
	Fn9870(m, b+2048, b+880, b+864, b+848)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(b)+2152))
	if ej == 0 {
		goto bm
	}
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ht
	Fn9166(m, b+4256, b+832, 294760, b+816, 3413256, 1)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	el = *(*int32)(unsafe.Add(a, uint32(b)+1960))
	if el == 0 {
		goto bl
	}
	hu = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hx
	Fn9166(m, b+4256, b+800, 139696, b+784, 3413328, 1)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	hy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = hz
	c9 = base.F64_add(h, float64(-1))
	if base.F64_ge(c9, float64(0)) != 0 {
		h = c9
		goto ar
	}
	goto bn
aA:
	a3 = base.I32_wrap_i64(au)
	af = base.I32_wrap_i64(cm)
	if af&-129 != 67 {
		goto bz
	}
	if a3&-129 == 67 {
		goto bA
	}
bz:
	if af != a3 {
		goto b
	}
	if af != 4 {
		goto bB
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = g5
	d9 = Fn10146(m, b+992, b+976)
	a = m.M
	if d9 == 0 {
		goto d
	}
	goto b
bA:
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = g9
	ea = Fn10130(m, b+960, b+944)
	a = m.M
	if ea == 0 {
		goto b
	}
	goto d
bB:
	if base.I32_trunc_sat_f64_u(c7) == base.I32_trunc_sat_f64_u(c8) {
		goto d
	}
	goto b
br:
	A = base.I32_trunc_sat_f64_u(jS)
	goto bs
I:
	he = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = hf
	Fn9162(m, b+4256, b+928, 262288, 3413040)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	goto bu
bv:
	C = base.I32_trunc_sat_f64_u(jU)
	goto bw
J:
	hi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hj
	Fn9162(m, b+4256, b+912, 245536, 3413112)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	goto by
aB:
	E = base.I32_trunc_sat_f64_u(jW)
	goto aC
A:
	hC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = hD
	Fn9162(m, b+4256, b+768, 245536, 3413400)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	goto aE
aG:
	G = base.I32_trunc_sat_f64_u(jZ)
	goto aH
C:
	hM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = hN
	Fn9162(m, b+4256, b+736, 262288, 3413544)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	goto aJ
aK:
	I = base.I32_trunc_sat_f64_u(j1)
	goto aL
D:
	hQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hR
	Fn9162(m, b+4256, b+720, 245536, 3413616)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	goto aN
aO:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(bq)
	goto aP
aQ:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cD
	Fn10157(m, b+1936, b+608, 111680, 6205128)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	ij = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = io
	Fn9870(m, b+4256, b+592, b+576, b+560)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	ip = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = iq
	goto aT
aR:
	eE = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	K = Fn10049(m, eE, 72)
	a = m.M
	L = c + K
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = K + 16
	br = 0
	*(*int32)(unsafe.Add(a, uint32(L))) = br
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ia
	Fn10109(m, K, br, b+480)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = base.F64_convert_i32_u(K)
	cC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cC
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = id
	Fn9301(m, b+4256, b+464, b+448)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	ie = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = ig
	goto aS
aU:
	if cF == 1 {
		bs = l6
		goto bC
	}
	ix = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = iy
	Fn9067(m, b+4256, b+432)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	bs = b + 4256
bC:
	n = *(*float64)(unsafe.Add(a, uint32(bs)))
	if base.F64_lt(base.F64_abs(n), float64(9.223372036854776e+18)) == 0 {
		goto bD
	}
	bu = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(n))
bE:
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 1
	dc = base.F64_convert_i32_u(bu & 8)
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = dc
	az = dc
	goto aV
bD:
	if 9218868437227405311 < base.I64_reinterpret_f64(n)&9223372036854775807 {
		bt = 0
		goto bF
	}
	da = float64(4.294967296e+09)
	ay = base.F64_copysign(base.F64_sub(n, base.F64_mul(base.F64_trunc(base.F64_mul(n, float64(2.3283064365386963e-10))), da)), n)
	if base.F64_lt(ay, float64(0)) != 0 {
		goto bG
	}
	db = ay
bH:
	bt = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(db))
bF:
	bu = bt
	goto bE
bG:
	db = base.F64_add(ay, da)
	goto bH
aW:
	bz = 0
	kb = *(*float64)(unsafe.Add(a, uint32(l2)))
	iJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iJ == 7 {
		goto bI
	}
	P = bz
bJ:
	if P == 0 {
		Q = bz
		goto bK
	}
	eO = int32(*(*uint16)(unsafe.Add(a, uint32(c+P)+6)))
	Q = eO
bK:
	if Q == 0 {
		goto K
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+Q<<2&28)+uint32(_consts[89])))
	if int32(uint32(am)>>16) != Q {
		goto K
	}
	eP = *(*int32)(unsafe.Add(a, uint32(c+P)+12))
	bA = c + eP
	bB = am & 65535
	bC = bB << 3
	iK = int64(*(*uint8)(unsafe.Add(a, uint32(bA+bB+bC&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76]))) = iK
	kc = *(*float64)(unsafe.Add(a, uint32(bA+bC+am&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[77]))) = kc
bL:
	cM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cM
	iN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = iO
	Fn9881(m, b+4256, b+304, b+288)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	iP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = iQ
	goto a1
aX:
	N = base.I32_trunc_sat_f64_u(j9)
	goto aY
E:
	iD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = iE
	Fn9162(m, b+4256, b+384, 293768, 3413832)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	goto a0
bI:
	P = base.I32_trunc_sat_f64_u(kb)
	goto bJ
K:
	iL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = iM
	Fn9162(m, b+4256, b+320, 293824, 3413904)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	goto bL
a3:
	R = base.I32_trunc_sat_f64_u(kd)
	goto a4
F:
	iZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = i0
	Fn9162(m, b+4256, b+240, 245536, 3414048)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	goto a6
a7:
	je = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = jf
	Fn10157(m, b+4256, b+208, 212544, 6205200)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cT
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = jh
	Fn9881(m, b+4256, b+192, b+176)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	ji = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = jj
	goto ba
a8:
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i9
	Fn8734(m, b+4256, b+112)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	ja = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = jb
	goto a9
bc:
	T = base.I32_trunc_sat_f64_u(kg)
	goto bd
G:
	js = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jt
	Fn9162(m, b+4256, b+64, 245008, 3414336)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	goto H
	goto H
}

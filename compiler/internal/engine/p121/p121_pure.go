package p121

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p120"
	"unsafe"
)

func Fn193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, cu, b, k, an, l, j, t, u, ao, cv, cw, X, i, d, v int32
	var cx, w, Y, cy, ap, aq, ar, cz, as, x, cA, y, Z, cB, at, au int32
	var av, cC, cD, aw, cE, cF, ax, z, cG, A, aa, cH, ay, az, aA, cI int32
	var cJ, cK, cL, aB, B, cM, C, ab, cN, aC, aD, aE, cO, cP, cQ, cR int32
	var aF, D, cS, E, ac, cT, aG, aH, aI, cU, cV, cW, F, G, aJ, cX int32
	var aK, H, cY, I, ad, cZ, aL, aM, aN, c0, aO, c1, aP, aQ, aR, c2 int32
	var c3, aS, ae, af, q, aT, c4, c5, aU, c6, aV, c7, aW, aX, e, f int32
	var c, g, aY, aZ, J, c8, K, ag, c9, a0, a1, a2, da, db, dc, dd int32
	var de, df, L, dg, dh, di, dj, ah, N, dk, dl, dm, dn, do, dp, dq int32
	var dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG int32
	var O, P, a3, dH, dI, dJ, dK, dL, Q, R, a4, dM, dN, dO, dP, dQ int32
	var ai, S, dR, r, s, n, o, dS, dT, dU, dV, dW, a5, a6, aj, a7 int32
	var a8, dX, ak, dY, dZ, d0, d1, d2 int32
	var h, d3, d4, d5, d6, d7, a9, d8, d9, ea, eb, ec, ba, bb, ed, ee int64
	var ef, eg, T, eh, ei, ej, ek, el, em, en, eo, bc, bd, be, bf, bg int64
	var ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, bh, bi, bj int64
	var eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR int64
	var eS, eT, eU, bk, bl, bm, eV, eW, eX, eY, bn, eZ, e0, e1, e2, e3 int64
	var e4, e5, e6, e7, e8, bo, U, al, e9, fa, fb, fc, fd, fe, ff, fg int64
	var bp, bq, fh, fi, fj, fk, fl, fm, br, bs, bt, bu, bv, bw, bx, by int64
	var bz, fn, fo, fp, fq, bA, fr, fs, ft, fu, fv, fw, fx, fy, fz, bB int64
	var fA, fB, bC, bD, bE, bF, fC, fD, am, fE, fF, fG, fH, fI, bG, bH int64
	var bI, fJ, bJ, bK, fK, fL, fM, fN, fO, fP, bL, bM, bN, bO, fQ, fR int64
	var bP, bQ, bR, bS, fS, fT, fU, fV, bT, fW, fX, fY, fZ, f0, f1, f2 int64
	var f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, bU, bV, V, gf int64
	var gg, bW, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, bX, gu int64
	var gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK int64
	var gL, gM, bY, bZ, W, gN, gO, b0, gP, gQ, gR, gS, gT, gU, b1, gV int64
	var gW, gX, gY, gZ, b2, b3, b4, b5, b6, b7, g0, g1, g2, g3, g4, g5 int64
	var g6, g7, b8, g8, g9, ha, hb, hc, b9, ca, cb, cc, cd, ce, cf, cg int64
	var hd, he, hf, hg, ch, hh, hi, hj, hk, hl, ci, cj, ck, cl, cm, cn int64
	var co, cp, hm, hn, ho, hp, cq, cr, hq, hr, hs, ht, hu int64
	var hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK float64
	var hL, hM, hN, cs, ct, hO float64
	_, _, _, _, _, _ = cE, c1, c3, c4, dc, de
	p = 0
	cu = m.G0
	b = cu - 4928
	m.G0 = b
	k = l0 + 8
	an = -1
	l = p
	j = p
	t = p
	u = p
	ao = p
u:
	if an == 1 {
		e = l
		f = j
		c = t
		g = u
		aY = ao
		goto f
	}
	if 33030144 <= uint32(b+2864) {
		goto g
	}
	cv = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cv-(b+2864)) < 131073 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	Fn8678(m, b+2864)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
g:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = u
	X = 0
	i = Fn10106(m, X, 2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[5]))
	hv = *(*float64)(unsafe.Add(a, uint32(l2)))
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d3 == 7 {
		goto v
	}
	v = X
w:
	if v == 0 {
		w = X
		goto x
	}
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(d+v)+6)))
	w = cx
x:
	if w == 0 {
		goto h
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d+w<<2&28)+uint32(_consts[6])))
	if int32(uint32(Y)>>16) != w {
		goto h
	}
	cy = *(*int32)(unsafe.Add(a, uint32(d+v)+12))
	ap = d + cy
	aq = Y & 65535
	ar = aq << 3
	d4 = int64(*(*uint8)(unsafe.Add(a, uint32(ap+aq+ar&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = d4
	hw = *(*float64)(unsafe.Add(a, uint32(ap+ar+Y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = hw
y:
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d7
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = a9
	d8 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = d8
	as = 0
	hx = *(*float64)(unsafe.Add(a, uint32(l2)))
	d9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d9 == 7 {
		goto z
	}
	x = as
A:
	if x == 0 {
		y = as
		goto B
	}
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(d+x)+6)))
	y = cA
B:
	if y == 0 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d+y<<2&28)+uint32(_consts[7])))
	if int32(uint32(Z)>>16) != y {
		goto i
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d+x)+12))
	at = d + cB
	au = Z & 65535
	av = au << 3
	ea = int64(*(*uint8)(unsafe.Add(a, uint32(at+au+av&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = ea
	hy = *(*float64)(unsafe.Add(a, uint32(at+av+Z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = hy
C:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = i
	ed = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ba
	Fn190(m, b+2608, b, b+1272, b+1256)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = i
	ef = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eg
	Fn10112(m, i, 0, b+1240)
	a = m.M
	aw = d + i
	*(*int32)(unsafe.Add(a, uint32(aw))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = base.F64_convert_i32_u(i)
	T = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	cE = base.B2i32(T != 5)
	if T != 5 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = i
	eh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ei
	Fn9238(m, l0, b+1208)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
E:
	bc = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if bc == 0 {
		goto b
	}
	if bc != 7 {
		goto F
	}
	hB = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(hB) == 0 {
		goto b
	}
F:
	cJ = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if cJ == 0 {
		goto G
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = be
	bf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = bf
	bg = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bf
	Fn9303(m, b+2800, b+1192, b+1176, -378767545)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	if T != 5 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = i
	ep = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eq
	Fn9238(m, b+2784, b+1144)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
I:
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	if ex&4294967167 != 67 {
		goto J
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = ez
K:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = bi
	bj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = 4692566780961357824
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = 4682408805349195776
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = i
	Fn10143(m, b+2752, 3, b+2496)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = i
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = eH
	Fn9870(m, b+2832, b+1112, b+1096, b+1080)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
b:
	aK = 0
	hG = *(*float64)(unsafe.Add(a, uint32(l2)))
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if e4 == 7 {
		goto L
	}
	H = aK
M:
	if H == 0 {
		I = aK
		goto N
	}
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(d+H)+6)))
	I = cY
N:
	if I == 0 {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+I<<2&28)+uint32(_consts[8])))
	if int32(uint32(ad)>>16) != I {
		goto j
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(d+H)+12))
	aL = d + cZ
	aM = ad & 65535
	aN = aM << 3
	e5 = int64(*(*uint8)(unsafe.Add(a, uint32(aL+aM+aN&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = e5
	hH = *(*float64)(unsafe.Add(a, uint32(aL+aN+ad&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = hH
O:
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e8
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = bo
	U = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = U
	if U == 0 {
		goto c
	}
	if base.I32_wrap_i64(U) == 5 {
		goto c
	}
	hI = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	aO = 0
	if base.B2i32(U != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hI) != aO) == aO {
		goto c
	}
	c1 = 0
	aP = *(*int32)(unsafe.Add(a, _consts[9]))
	aQ = aP + 1
	*(*int32)(unsafe.Add(a, _consts[9])) = aQ
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = al
	hJ = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = hJ
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = al
	aR = b + 2728
	c2 = *(*int32)(unsafe.Add(a, _consts[10]))
	if aP < c2 {
		aV = aQ
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = i
	c3 = 0
	aS = *(*int32)(unsafe.Add(a, _consts[9]))
	ae = *(*int32)(unsafe.Add(a, _consts[10]))
	if aS <= ae {
		aT = ae
		goto P
	}
	af = ae
Q:
	if af != 0 {
		goto R
	}
	q = 8
S:
	if q < aS {
		af = q
		goto Q
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = q
	aT = q
P:
	c4 = 0
	c5 = *(*int32)(unsafe.Add(a, _consts[11]))
	aU = Fn8674(m, c5, aT*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[11])) = aU
	if aU != 0 {
		goto T
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = b + 4928
	return
U:
	ht = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hu
	goto l
a:
	dW = int32(m.ExcTag)
	hs = int64(m.ExcVals[0])
	m.ExcPending = 0
	if dW == 0 {
		goto V
	}
	m.ExcPending = 1
W:
	return
d:
	dS = *(*int32)(unsafe.Add(a, uint32(n+o)+12))
	if dS == 0 {
		goto X
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = cj
	ck = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ck
	cl = 4681420344395825152
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ck
	Fn9303(m, b+1408, b+104, b+88, -2121884290)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = cn
	co = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = co
	cp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cn
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hn
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = co
	Fn9870(m, b+1376, b+72, b+56, b+40)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	ho = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hp
	goto l
c:
	r = k
	s = j
	n = d
	o = i
	goto d
f:
	if aY != 0 {
		goto Y
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = fc
	aZ = 0
	hK = *(*float64)(unsafe.Add(a, uint32(l2)))
	fd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fd == 7 {
		goto Z
	}
	J = aZ
aa:
	if J == 0 {
		K = aZ
		goto ab
	}
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+J)+6)))
	K = c8
ab:
	if K == 0 {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+K<<2&28)+uint32(_consts[12])))
	if int32(uint32(ag)>>16) != K {
		goto m
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c+J)+12))
	a0 = c + c9
	a1 = ag & 65535
	a2 = a1 << 3
	fe = int64(*(*uint8)(unsafe.Add(a, uint32(a0+a1+a2&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = fe
	hL = *(*float64)(unsafe.Add(a, uint32(a0+a2+ag&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = hL
ac:
	bp = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	fh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bp
	Fn191(m, b+2320, l1, b+936, b+920, b+904)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	dc = 0
	dd = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = dd + -1
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = fm
ad:
	L = c + g
	dg = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if dg == 0 {
		goto ae
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bt
	bu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bu
	bv = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bu
	Fn9303(m, b+2288, b+888, b+872, -378767545)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = bx
	by = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = by
	bz = 4692566780961357824
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bx
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = by
	Fn9870(m, b+2256, b+856, b+840, b+824)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fq
af:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fx
	Fn10157(m, b+2192, b+776, 222304, 5473104)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fz
	bB = *(*int64)(unsafe.Add(a, uint32(e)))
	if bB == 0 {
		goto e
	}
	if bB != 7 {
		goto ag
	}
	hN = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(hN) == 0 {
		goto e
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fB
	Fn10157(m, b+2176, b+760, 128016, 5473176)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bD
	Fn10157(m, b+2160, b+744, 222232, 5473248)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	fC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = fD
	Fn10157(m, b+2144, b+728, 713760, 5473320)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = am
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = fE
	if 1 < uint64(am+-1) {
		goto ah
	}
	cs = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	ct = float64(0)
	if base.F64_gt(cs, ct)|base.F64_lt(cs, ct) == 1 {
		goto n
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fP
	Fn10157(m, b+2064, b+632, 128016, 5473536)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bM
	Fn10157(m, b+2048, b+616, 222240, 5473608)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bN
p:
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = fR
	dv = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if dv == 0 {
		goto ai
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = bQ
	bR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bR
	bS = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bR
	Fn9303(m, b+2032, b+600, b+584, -378767545)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = fT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fV
	Fn10157(m, b+2000, b+568, 222304, 5473680)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = bT
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = fW
	if bT&4294967167 != 67 {
		goto aj
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = fY
ak:
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	if f3&4294967167 != 67 {
		goto al
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = f5
am:
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	if ga&4294967167 != 67 {
		goto an
	}
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = gc
ao:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = bV
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = 0
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = gg
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = V
	bW = 4687607021447413760
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = bW
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = gi
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = 4681420894151639040
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	Fn10143(m, b+2656, 7, b+1840)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gp
	Fn9870(m, b+1824, b+504, b+488, b+472)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = gr
e:
	dI = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if dI == 0 {
		goto ap
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = b3
	b4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = b4
	b5 = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b4
	Fn9303(m, b+1584, b+344, b+328, -378767545)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b7
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g3
	Fn9870(m, b+1552, b+312, b+296, b+280)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(l0))) = g5
aq:
	dN = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if dN == 0 {
		goto ar
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = ca
	cb = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = cb
	cc = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cb
	Fn9303(m, b+1504, b+216, b+200, -378767545)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = ce
	cf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = cf
	cg = 4692566780961357824
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ce
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = he
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cf
	Fn9870(m, b+1472, b+184, b+168, b+152)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	hf = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hg
	r = e
	s = f
	n = c
	o = g
	goto d
v:
	v = base.I32_trunc_sat_f64_u(hv)
	goto w
h:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = i
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = d6
	Fn9162(m, b+2640, b+1304, 593440, 5472600)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	goto y
z:
	x = base.I32_trunc_sat_f64_u(hx)
	goto A
i:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = i
	eb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ec
	Fn9162(m, b+2624, b+1288, 592328, 5472672)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	goto C
D:
	ax = 0
	hz = *(*float64)(unsafe.Add(a, uint32(l2)))
	ej = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ej == 7 {
		goto as
	}
	z = ax
at:
	if z == 0 {
		A = ax
		goto au
	}
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(d+z)+6)))
	A = cG
au:
	if A == 0 {
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d+A<<2&28)+uint32(_consts[13])))
	if int32(uint32(aa)>>16) != A {
		goto q
	}
	cH = *(*int32)(unsafe.Add(a, uint32(d+z)+12))
	ay = d + cH
	az = aa & 65535
	aA = az << 3
	ek = int64(*(*uint8)(unsafe.Add(a, uint32(ay+az+aA&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = ek
	hA = *(*float64)(unsafe.Add(a, uint32(ay+aA+aa&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = hA
av:
	en = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eo
	goto E
as:
	z = base.I32_trunc_sat_f64_u(hz)
	goto at
q:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = i
	el = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = em
	Fn9162(m, b+2592, b+1224, 592344, 5472744)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto av
G:
	if T != 5 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = i
	eI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = eJ
	Fn9238(m, b+2816, b+1048)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
ax:
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	if eQ&4294967167 != 67 {
		goto ay
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = eS
az:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = bl
	bm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = 4692566780961357824
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = 4682408805349195776
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = i
	Fn10143(m, b+2448, 3, b+2400)
	a = m.M
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = eW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = i
	cW = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	F = Fn10049(m, cW, 72)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	G = d + F
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = F + 16
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = i
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = eY
	Fn10109(m, F, aJ, b+1016)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G))) = 1
	bn = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_convert_i32_u(F)
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bn
	Fn9301(m, b+2384, b+1000, b+984)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = e3
	goto b
H:
	aB = 0
	hC = *(*float64)(unsafe.Add(a, uint32(l2)))
	er = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if er == 7 {
		goto aA
	}
	B = aB
aB:
	if B == 0 {
		C = aB
		goto aC
	}
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(d+B)+6)))
	C = cM
aC:
	if C == 0 {
		goto r
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+C<<2&28)+uint32(_consts[15])))
	if int32(uint32(ab)>>16) != C {
		goto r
	}
	cN = *(*int32)(unsafe.Add(a, uint32(d+B)+12))
	aC = d + cN
	aD = ab & 65535
	aE = aD << 3
	es = int64(*(*uint8)(unsafe.Add(a, uint32(aC+aD+aE&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = es
	hD = *(*float64)(unsafe.Add(a, uint32(aC+aE+ab&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = hD
aD:
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = ew
	goto I
aA:
	B = base.I32_trunc_sat_f64_u(hC)
	goto aB
r:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = i
	et = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = eu
	Fn9162(m, b+2560, b+1160, 592344, 5472816)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto aD
J:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = i
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = eB
	Fn9072(m, b+2544, b+1128)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto K
aw:
	aF = 0
	hE = *(*float64)(unsafe.Add(a, uint32(l2)))
	eK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eK == 7 {
		goto aE
	}
	D = aF
aF:
	if D == 0 {
		E = aF
		goto aG
	}
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(d+D)+6)))
	E = cS
aG:
	if E == 0 {
		goto s
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d+E<<2&28)+uint32(_consts[16])))
	if int32(uint32(ac)>>16) != E {
		goto s
	}
	cT = *(*int32)(unsafe.Add(a, uint32(d+D)+12))
	aG = d + cT
	aH = ac & 65535
	aI = aH << 3
	eL = int64(*(*uint8)(unsafe.Add(a, uint32(aG+aH+aI&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = eL
	hF = *(*float64)(unsafe.Add(a, uint32(aG+aI+ac&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = hF
aH:
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = eP
	goto ax
aE:
	D = base.I32_trunc_sat_f64_u(hE)
	goto aF
s:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = i
	eM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = eN
	Fn9162(m, b+2480, b+1064, 592344, 5472888)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto aH
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = i
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = eU
	Fn9072(m, b+2464, b+1032)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto az
L:
	H = base.I32_trunc_sat_f64_u(hG)
	goto M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = i
	e6 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = e7
	Fn9162(m, b+2352, b+968, 128032, 5472960)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto O
k:
	c7 = *(*int32)(unsafe.Add(a, _consts[11]))
	aW = c7 + aV*164 + -164
	aX = b + 1324
	if aX == 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX
	e = k
	f = aR
	c = d
	g = i
	aY = 0
	goto f
T:
	c6 = *(*int32)(unsafe.Add(a, _consts[9]))
	aV = c6
	goto k
R:
	q = af << 1
	goto S
aI:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	de = 0
	df = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = df + -1
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = 0
	br = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = br
	hM = *(*float64)(unsafe.Add(a, uint32(b)+2312))
	*(*float64)(unsafe.Add(a, uint32(b)+2720)) = hM
	*(*int64)(unsafe.Add(a, uint32(f))) = br
	goto ad
Z:
	J = base.I32_trunc_sat_f64_u(hK)
	goto aa
m:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	ff = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fg
	Fn9162(m, b+2336, b+952, 592328, 5473032)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto ac
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	dj = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	ah = Fn10049(m, dj, 72)
	a = m.M
	N = c + ah
	*(*int32)(unsafe.Add(a, uint32(N))) = 1
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ah + 16
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = -536561673841112
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = base.F64_convert_i32_u(ah)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	bA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bA
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ft
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bA
	Fn9301(m, b+2224, b+808, b+792)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fv
	goto af
n:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fI
	Fn10157(m, b+2128, b+696, 128016, 5473392)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bH
	Fn10157(m, b+2112, b+680, 222240, 5473464)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = bI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = fJ
	if bI != 1 {
		goto aJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 1
	hO = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = base.F64_add(hO, float64(1))
	goto p
ah:
	if am == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fG
	dp = Fn10003(m, b+712)
	a = m.M
	if dp == 0 {
		goto o
	}
	goto n
aJ:
	bJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bJ
	bK = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fL
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bJ
	Fn9558(m, b+2096, b+664, b+648)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = fN
	goto p
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gt
	Fn10157(m, b+1808, b+456, 222304, 5473752)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bX
	gu = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = gu
	if bX&4294967167 != 67 {
		goto aK
	}
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = gw
aL:
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	if gB&4294967167 != 67 {
		goto aM
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = gD
aN:
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	if gI&4294967167 != 67 {
		goto aO
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gK
aP:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = bZ
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = 0
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gO
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = W
	b0 = 4687607021447413760
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = b0
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gQ
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = 4681420894151639040
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	Fn10143(m, b+1744, 7, b+1632)
	a = m.M
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = gS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	dG = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	O = Fn10049(m, dG, 72)
	a = m.M
	P = c + O
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = O + 16
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(P))) = a3
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gU
	Fn10109(m, O, a3, b+392)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P))) = 1
	b1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = b1
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = base.F64_convert_i32_u(O)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gX
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = b1
	Fn9301(m, b+1616, b+376, b+360)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = gZ
	goto e
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = f0
	Fn9072(m, b+1984, b+552)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = f7
	Fn9072(m, b+1968, b+536)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ge
	Fn9072(m, b+1952, b+520)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto ao
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gy
	Fn9072(m, b+1792, b+440)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gF
	Fn9072(m, b+1776, b+424)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gM
	Fn9072(m, b+1760, b+408)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	goto aP
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	dL = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	Q = Fn10049(m, dL, 72)
	a = m.M
	R = c + Q
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = Q + 16
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = a4
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g7
	Fn10109(m, Q, a4, b+264)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R))) = 1
	b8 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = b8
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(Q)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ha
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b8
	Fn9301(m, b+1536, b+248, b+232)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	hb = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hc
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	dQ = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	ai = Fn10049(m, dQ, 72)
	a = m.M
	S = c + ai
	*(*int32)(unsafe.Add(a, uint32(S))) = 1
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = ai + 16
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = -536561673841112
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(ai)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	ch = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = ch
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hj
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ch
	Fn9301(m, b+1440, b+136, b+120)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hl
	r = e
	s = f
	n = c
	o = g
	goto d
X:
	cq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cq
	cr = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = o
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hr
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cq
	Fn9192(m, b+1344, b+24, b+8)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	goto U
V:
	a5 = int32(hs)
	m.G0 = b
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+4)))
	aj = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = b + 1324
	a8 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if a8 == 0 {
		goto t
	}
	if a7 == 0 {
		goto t
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aj)))
	if dX == a7 {
		goto aQ
	}
	ak = 0
aR:
	if ak != 0 {
		dY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
		dZ = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
		d0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
		d1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
		an = ak
		l = d0
		j = d1
		t = dZ
		u = dY
		ao = a6
		goto u
	}
	Fn66(m, aj, a6)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	ak = a8
	goto aR
}
func Fn1978(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var bG, a, bH, bI, bJ, f, e, d, bK, bL, bM, t, bN, bO, bP, bQ int32
	var u, bR, bS, bT, bU, v, bV, bW, bX, bY, w, bZ, b0, b1, b2, x int32
	var b3, b4, b5, b6, b7, b8, y, z, b9, ca, cb, cc, A, cd, ce, cf int32
	var cg, ch, B, ci, cj, C, ck, cl, cm, cn, co, cp, cq, D, E, cr int32
	var cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH int32
	var cI, cJ, F, cK, cL, cM, cN, cO, cP, cQ, cR, cS, G, H, cT, cU int32
	var cV, I, J, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 int32
	var c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, dt, du int32
	var c, dv, dw, K, dx, dy, L, dz, dA, dB, dC, dD, N, dE, dF, O int64
	var P, dG, dH, Q, R, dI, dJ, S, dK, dL, T, U, dM, dN, V, dO int64
	var dP, n, dQ, W, dR, dS, X, dT, dU, Y, Z, dV, dW, dX, dY, dZ int64
	var aa, d0, d1, ab, d2, d3, ac, d4, d5, d6, ad, d7, d8, ae, d9, ea int64
	var af, eb, ag, ec, ed, ah, ee, ef, eg, eh, ei, ej, ek, i, el, em int64
	var en, eo, ep, eq, er, es, et, ai, aj, o, eu, ev, ew, ex, ey, ez int64
	var ak, al, eA, eB, eC, am, an, eD, eE, j, eF, eG, eH, eI, eJ, eK int64
	var eL, eM, eN, ao, ap, aq, eO, eP, eQ, eR, eS, eT, ar, as, at, eU int64
	var eV, au, av, eW, eX, eY, eZ, e0, e1, e2, aw, ax, ay, e3, e4, az int64
	var aA, e5, e6, e7, e8, e9, fa, fb, aB, aC, aD, fc, fd, aE, aF, fe int64
	var ff, fg, fh, fi, fj, fk, aG, aH, aI, fl, fm, fn, fo, fp, fq, fr int64
	var p, fs, ft, fu, fv, fw, fx, fy, fz, fA, aJ, aK, aL, fB, fC, aM int64
	var aN, aO, fD, fE, aP, fF, fG, fH, fI, fJ, aQ, fK, fL, aR, aS, fM int64
	var aT, fN, fO, fP, k, aU, aV, fQ, fR, fS, fT, fU, fV, fW, fX, fY int64
	var aW, aX, q, aY, fZ, f0, aZ, f1, f2, f3, l, a0, a1, f4, f5, f6 int64
	var f7, f8, f9, ga, gb, gc, a2, a3, a4, a5, gd, ge, gf, a6, a7, a8 int64
	var gg, gh, gi, gj, a9, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv int64
	var gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL int64
	var gM, gN, gO, gP, gQ, ba, bb, g, gR, gS, gT, gU, bc, gV, gW, gX int64
	var gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd int64
	var he, bd, be, r, hf, hg, bf, bg, hh, hi, hj, bh, bi, bj, hk, hl int64
	var hm, hn, bk, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA int64
	var hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ int64
	var hR, hS, hT, bl, bm, h, hU, hV, hW, hX, bn, hY, hZ, h0, h1, h2 int64
	var h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, bo int64
	var bp, s, ij, ik, bq int64
	var il, br, bs, bt, bu, im, in, io, bv, bw, bx, ip, iq, by, ir, bz float64
	var is, it, bA, bB, bC, bD, bE, bF float64
	bG = m.G0
	a = bG - 5376
	m.G0 = a
	if 33030144 <= uint32(a+3312) {
		goto g
	}
	bH = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(bH-(a+3312)) < 131073 {
		goto g
	}
	Fn8678(m, a+3312)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
g:
	c = 0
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
	dv = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = dw
	Fn10157(m, a+3296, a+1776, 125304, 5683704)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(a)+3304))
	if f|128 != 195 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, _consts[5]))
	il = *(*float64)(unsafe.Add(b, uint32(a)+3296))
	d = e + base.I32_trunc_sat_f64_u(il)
	bK = *(*int32)(unsafe.Add(b, uint32(d)))
	switch bK + -7 {
	case 0:
		goto z
	default:
	case 2:
		goto A
	case 4:
		goto B
	case 5:
		goto C
	case 6:
		goto D
	case 7:
		goto E
	case 8:
		goto F
	case 10:
		goto G
	}
b:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(b, uint32(l0))) = 4694953545827352576
c:
	m.G0 = a + 5376
	return
a:
	return
h:
	*(*float64)(unsafe.Add(b, uint32(a)+3264)) = bD
	bg = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = bg
	hh = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = hh
	hi = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = hi
	hj = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = hj
	Fn10157(m, a+5360, a+688, 747848, 5684208)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = bh
	Fn1977(m, a+3120, l1, a+672)
	b = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	if 1 < uint64(bj+-1) {
		goto H
	}
	bE = *(*float64)(unsafe.Add(b, uint32(a)+3120))
	bF = float64(0)
	if base.F64_gt(bE, bF)|base.F64_lt(bE, bF) == 1 {
		goto i
	}
j:
	h2 = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	if h2&4294967167 != 67 {
		goto I
	}
	h3 = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = h3
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = h4
J:
	h7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = h7
	h8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = h8
	h9 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = h9
	ia = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = ia
	Fn10157(m, a+3264, a+480, 724936, 5684496)
	b = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	ib = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = ib
	ic = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = ic
	Fn9896(m, a+3248, a+464)
	b = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	id = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	if id&4294967167 != 67 {
		goto K
	}
	ie = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = ie
	ig = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = ig
k:
	bo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = bp
	s = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = 4694948941622411264
	ij = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = ij
	ik = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = ik
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = s
	bq = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = s
	Fn10143(m, l0, 5, a+2432)
	b = m.M
	goto c
l:
	bD = float64(127456)
	goto h
m:
	*(*float64)(unsafe.Add(b, uint32(a)+3264)) = bA
	a5 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = a5
	gd = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = gf
	Fn10157(m, a+5360, a+1008, 747848, 5684640)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = a6
	Fn1977(m, a+3088, l1, a+992)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	if 1 < uint64(a8+-1) {
		goto L
	}
	bB = *(*float64)(unsafe.Add(b, uint32(a)+3088))
	bC = float64(0)
	if base.F64_gt(bB, bC)|base.F64_lt(bB, bC) == 1 {
		goto n
	}
o:
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	if gZ&4294967167 != 67 {
		goto M
	}
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = g0
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = g1
N:
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = g4
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = g5
	g6 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = g6
	g7 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = g7
	Fn10157(m, a+3264, a+800, 725136, 5684928)
	b = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = g8
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = g9
	Fn9896(m, a+3248, a+784)
	b = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	ha = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	if ha&4294967167 != 67 {
		goto O
	}
	hb = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = hb
	hc = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = hc
P:
	bd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = bd
	be = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = be
	r = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = 4694949491378225152
	hf = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = hf
	hg = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = hg
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = r
	bf = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = r
	Fn10143(m, l0, 5, a+2208)
	b = m.M
	goto c
p:
	bA = float64(127448)
	goto m
d:
	aZ = 37
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = aZ
	*(*float64)(unsafe.Add(b, uint32(a)+3280)) = base.F64_convert_i32_u(l1)
	I = *(*int32)(unsafe.Add(b, uint32(e+l1)))
	*(*float64)(unsafe.Add(b, uint32(a)+3264)) = base.F64_convert_i32_u(I)
	J = e + I
	f1 = int64(*(*uint8)(unsafe.Add(b, uint32(J)+uint32(_consts[19]))))
	it = *(*float64)(unsafe.Add(b, uint32(J)+uint32(_consts[20])))
	*(*float64)(unsafe.Add(b, uint32(a)+3248)) = it
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = f1
	f2 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = f3
	Fn10157(m, a+3232, a+368, 473728, 5684064)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = l
	a0 = 4683507217465344000
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = a0
	a1 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = a0
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = f5
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = f7
	Fn9876(m, a+3216, a+352, a+336, a+320, a+304)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	if f8&4294967167 != 67 {
		goto Q
	}
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = f9
	ga = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = ga
R:
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = a3
	a4 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = 4694948048269213696
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = 0
	Fn10143(m, l0, 3, a+2656)
	b = m.M
	goto c
q:
	*(*float64)(unsafe.Add(b, uint32(a)+3248)) = bz
	aS = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = aS
	fM = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = fM
	aT = 37
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = aT
	*(*float64)(unsafe.Add(b, uint32(a)+3216)) = base.F64_convert_i32_u(l1)
	G = *(*int32)(unsafe.Add(b, uint32(e+l1)))
	*(*float64)(unsafe.Add(b, uint32(a)+3200)) = base.F64_convert_i32_u(G)
	H = e + G
	fN = int64(*(*uint8)(unsafe.Add(b, uint32(H)+uint32(_consts[19]))))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = fN
	is = *(*float64)(unsafe.Add(b, uint32(H)+uint32(_consts[20])))
	*(*float64)(unsafe.Add(b, uint32(a)+3184)) = is
	fO = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = fP
	Fn10157(m, a+3168, a+1632, 212688, 5685864)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = k
	aU = 4687098222441660416
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = aU
	aV = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = aU
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = fR
	fS = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = fT
	Fn9876(m, a+3152, a+1616, a+1600, a+1584, a+1568)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	fU = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	if fU&4294967167 != 67 {
		goto S
	}
	fV = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = fV
	fW = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = fW
T:
	aW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = aX
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = q
	aY = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = aY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = fZ
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = f0
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = 4691705451039948800
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = q
	Fn10143(m, l0, 5, a+1792)
	b = m.M
	goto c
r:
	bz = float64(780568)
	goto q
U:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(b, uint32(l0))) = 4694953270949445632
	goto c
V:
	aQ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = aQ
	fK = *(*int64)(unsafe.Add(b, uint32(a)+3296))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = fL
	aR = 4694458215839039488
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = aQ
	cS = Fn10130(m, a+1536, a+1520)
	b = m.M
	if cS != 0 {
		goto U
	}
	goto b
s:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = 4607182418800017408
	aP = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = aP
	fF = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	if fF != aP {
		goto W
	}
	ir = *(*float64)(unsafe.Add(b, uint32(a)+3264))
	if base.F64_gt(ir, float64(1)) == 0 {
		goto t
	}
	goto r
X:
	fD = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = fE
	Fn9872(m, a+3264, a+1680)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto s
u:
	aM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = aN
	aO = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = 4694951690401480704
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = 4694952102718341120
	Fn10143(m, l0, 3, a+1920)
	b = m.M
	goto c
Y:
	fB = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = fB
	fC = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = fC
	Fn9072(m, a+5360, a+1456)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto u
Z:
	eU = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = eU
	eV = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = eV
	Fn10157(m, a+5360, a+1344, 444352, 5685144)
	b = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = au
	cz = Fn10129(m, a+1328, 722592, 9)
	b = m.M
	if cz == 0 {
		goto aa
	}
	eW = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = eX
	Fn10157(m, a+3264, a+1312, 722640, 5685216)
	b = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	eY = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	if eY&4294967167 != 67 {
		goto ab
	}
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = e0
ac:
	aw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = ax
	ay = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = 4694950178572992512
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = 4683926956029247488
	Fn10143(m, l0, 3, a+2112)
	b = m.M
	goto c
v:
	ar = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = as
	at = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = 4694949834975608832
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = 4683926956029247488
	Fn10143(m, l0, 3, a+2160)
	b = m.M
	goto c
ad:
	eS = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = eT
	Fn9072(m, a+5360, a+1360)
	b = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto v
e:
	bA = float64(127432)
	goto m
ae:
	if n == 0 {
		goto e
	}
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = eR
	cw = Fn10003(m, a+1024)
	b = m.M
	if cw != 0 {
		goto p
	}
	goto e
f:
	bD = float64(127440)
	goto h
af:
	if T == 0 {
		goto f
	}
	eO = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = eP
	cv = Fn10003(m, a+704)
	b = m.M
	if cv != 0 {
		goto l
	}
	goto f
ag:
	ew = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = ex
	Fn10157(m, a+3280, a+400, 473728, 5683920)
	b = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	co = *(*int32)(unsafe.Add(b, uint32(a)+3288))
	if co != 72 {
		goto ah
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = 1
	io = *(*float64)(unsafe.Add(b, uint32(a)+3280))
	cp = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(io))))
	bv = base.F64_convert_i32_u(cp)
	*(*float64)(unsafe.Add(b, uint32(a)+3264)) = bv
	bx = bv
ai:
	if base.F64_eq(bx, float64(1)) != 0 {
		goto w
	}
	goto d
x:
	eg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = eh
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+3248)) = base.F64_convert_i32_u(l1)
	C = e + l1
	ei = int64(*(*uint8)(unsafe.Add(b, uint32(C)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = ei
	in = *(*float64)(unsafe.Add(b, uint32(C)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+3232)) = in
	ej = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ek
	Fn10157(m, a+3216, a+64, 45304, 5683848)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = i
	el = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = eo
	Fn9870(m, a+3200, a+48, a+32, a+16)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	if ep&4294967167 != 67 {
		goto aj
	}
	eq = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = er
ak:
	ai = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = aj
	o = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = 4694947223635492864
	eu = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = ev
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = 4694947567232876544
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = o
	Fn10143(m, l0, 5, a+2816)
	b = m.M
	goto c
al:
	ee = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ef
	Fn9072(m, a+5360, a+80)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto x
B:
	if f != 195 {
		goto am
	}
	cg = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	B = cg
an:
	if B != 105 {
		goto b
	}
	ag = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = ag
	ec = *(*int64)(unsafe.Add(b, uint32(a)+3296))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = ed
	ah = 4694457872241655808
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = ag
	ci = Fn10130(m, a+1760, a+1744)
	b = m.M
	if ci == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(b, uint32(l0))) = 4694952721193631744
	goto c
G:
	if f != 195 {
		goto ao
	}
	cb = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	A = cb
ap:
	if A != 117 {
		goto b
	}
	ad = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = ad
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+3296))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = d8
	ae = 4694725259725635584
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = ad
	cd = Fn10130(m, a+1728, a+1712)
	b = m.M
	if cd == 0 {
		goto b
	}
	d9 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = ea
	Fn10157(m, a+5360, a+1696, 212688, 5685792)
	b = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = af
	eb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = eb
	if base.I32_wrap_i64(af) != 72 {
		goto X
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = 1
	im = *(*float64)(unsafe.Add(b, uint32(a)+3280))
	cf = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(im))))
	*(*float64)(unsafe.Add(b, uint32(a)+3264)) = base.F64_convert_i32_u(cf)
	goto s
F:
	if f != 195 {
		goto aq
	}
	b7 = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	y = b7
ar:
	z = y & 65535
	if z == 105 {
		goto V
	}
	if z != 110 {
		goto b
	}
	aa = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = aa
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+3296))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = d1
	ab = 4694674613471281152
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = aa
	b9 = Fn10130(m, a+1504, a+1488)
	b = m.M
	if b9 == 0 {
		goto b
	}
	d2 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = d3
	Fn10157(m, a+5360, a+1472, 748272, 5685720)
	b = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = ac
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = d4
	if ac&4294967167 != 67 {
		goto Y
	}
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = d6
	goto u
E:
	if f != 195 {
		goto as
	}
	b1 = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	x = b1
at:
	if x != 105 {
		goto b
	}
	W = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = W
	dR = *(*int64)(unsafe.Add(b, uint32(a)+3296))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = dS
	X = 4694691106145697792
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = W
	b3 = Fn10130(m, a+1440, a+1424)
	b = m.M
	if b3 == 0 {
		goto b
	}
	dT = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = dU
	Fn10157(m, a+5360, a+1408, 444352, 5685000)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = Y
	b5 = Fn10129(m, a+1392, 726216, 11)
	b = m.M
	if b5 == 0 {
		goto Z
	}
	dV = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = dW
	Fn10157(m, a+3264, a+1376, 142880, 5685072)
	b = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	if dX&4294967167 != 67 {
		goto ad
	}
	dY = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = dZ
	goto v
A:
	if f != 195 {
		goto au
	}
	bX = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	w = bX
av:
	if w != 116 {
		goto b
	}
	U = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = U
	dM = *(*int64)(unsafe.Add(b, uint32(a)+3296))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = dN
	V = 4694672758045409280
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = U
	bZ = Fn10130(m, a+1072, a+1056)
	b = m.M
	if bZ == 0 {
		goto b
	}
	dO = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = dP
	Fn10157(m, a+5360, a+1040, 723208, 5684568)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = n
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = dQ
	if 1 < uint64(n+-1) {
		goto ae
	}
	bt = *(*float64)(unsafe.Add(b, uint32(a)+3280))
	bu = float64(0)
	if base.F64_gt(bt, bu)|base.F64_lt(bt, bu) != 1 {
		goto e
	}
	goto p
z:
	if f != 195 {
		goto aw
	}
	bT = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	v = bT
ax:
	if v != 116 {
		goto b
	}
	R = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = R
	dI = *(*int64)(unsafe.Add(b, uint32(a)+3296))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = dJ
	S = 4694671040058490880
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = R
	bV = Fn10130(m, a+752, a+736)
	b = m.M
	if bV == 0 {
		goto b
	}
	dK = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = dL
	Fn10157(m, a+3280, a+720, 723208, 5684136)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	if 1 < uint64(T+-1) {
		goto af
	}
	br = *(*float64)(unsafe.Add(b, uint32(a)+3280))
	bs = float64(0)
	if base.F64_gt(br, bs)|base.F64_lt(br, bs) != 1 {
		goto f
	}
	goto l
D:
	if f != 195 {
		goto ay
	}
	bP = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	u = bP
az:
	if u != 105 {
		goto b
	}
	N = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = N
	dE = *(*int64)(unsafe.Add(b, uint32(a)+3296))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = dF
	O = 4694544596221296640
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = N
	bR = Fn10130(m, a+432, a+416)
	b = m.M
	if bR != 0 {
		goto ag
	}
	P = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = P
	dG = *(*int64)(unsafe.Add(b, uint32(a)+3296))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = dH
	Q = 4694350532418994176
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = P
	bS = Fn10130(m, a+160, a+144)
	b = m.M
	if bS == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(b, uint32(l0))) = 4694953064791015424
	goto c
C:
	if f != 195 {
		goto aA
	}
	bL = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	t = bL
aB:
	if t != 105 {
		goto b
	}
	K = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = K
	dx = *(*int64)(unsafe.Add(b, uint32(a)+3296))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = dy
	L = 4694676056580292608
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = K
	bN = Fn10130(m, a+128, a+112)
	b = m.M
	if bN == 0 {
		goto b
	}
	dz = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = dA
	Fn10157(m, a+3280, a+96, 232304, 5683776)
	b = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	dB = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	if dB&4294967167 != 67 {
		goto al
	}
	dC = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = dD
	goto x
aA:
	bM = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	t = bM
	goto aB
ay:
	bQ = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	u = bQ
	goto az
aw:
	bU = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	v = bU
	goto ax
au:
	bY = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	w = bY
	goto av
as:
	b2 = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	x = b2
	goto at
aq:
	b8 = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	y = b8
	goto ar
ao:
	cc = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	A = cc
	goto ap
am:
	ch = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	B = ch
	goto an
aj:
	es = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a))) = et
	Fn9072(m, a+5360, a)
	b = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	goto ak
w:
	al = 37
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = al
	*(*float64)(unsafe.Add(b, uint32(a)+3248)) = base.F64_convert_i32_u(l1)
	D = *(*int32)(unsafe.Add(b, uint32(e+l1)))
	*(*float64)(unsafe.Add(b, uint32(a)+3232)) = base.F64_convert_i32_u(D)
	E = e + D
	eA = int64(*(*uint8)(unsafe.Add(b, uint32(E)+uint32(_consts[21]))))
	ip = *(*float64)(unsafe.Add(b, uint32(E)+uint32(_consts[22])))
	*(*float64)(unsafe.Add(b, uint32(a)+3216)) = ip
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = eC
	Fn10157(m, a+3200, a+272, 473728, 5683992)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	am = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = am
	an = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = am
	eD = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = eE
	Fn9878(m, a+3184, a+256, a+240)
	b = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = j
	eF = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = eI
	Fn9870(m, a+3168, a+224, a+208, a+192)
	b = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	if eJ&4294967167 != 67 {
		goto aC
	}
	eK = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = eL
aD:
	ao = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = ap
	aq = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = 4694947704671830016
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = 0
	Fn10143(m, l0, 3, a+2736)
	b = m.M
	goto c
aE:
	if base.I32_wrap_i64(ak) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(bw) != 1 {
		goto d
	}
	goto w
ah:
	ey = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ez
	Fn9872(m, a+3264, a+384)
	b = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	bw = *(*float64)(unsafe.Add(b, uint32(a)+3264))
	ak = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	if ak != 1 {
		goto aE
	}
	bx = bw
	goto ai
aC:
	eM = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = eN
	Fn9072(m, a+5360, a+176)
	b = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto aD
aa:
	e3 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = e4
	Fn10157(m, a+5360, a+1280, 444352, 5685288)
	b = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = az
	aA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = az
	cD = Fn10129(m, a+1264, 206696, 8)
	b = m.M
	if cD == 0 {
		goto aF
	}
	e5 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = e6
	Fn10157(m, a+3264, a+1248, 206696, 5685360)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	if e7&4294967167 != 67 {
		goto aG
	}
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = e9
aH:
	aB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = aC
	aD = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = 4694950522170376192
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = 4683926956029247488
	Fn10143(m, l0, 3, a+2064)
	b = m.M
	goto c
ab:
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = e1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = e2
	Fn9072(m, a+5360, a+1296)
	b = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	goto ac
aF:
	fc = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = fd
	Fn10157(m, a+5360, a+1216, 444352, 5685432)
	b = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = aE
	cH = Fn10129(m, a+1200, 244120, 5)
	b = m.M
	if cH == 0 {
		goto aI
	}
	fe = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = ff
	Fn10157(m, a+3264, a+1184, 137896, 5685504)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	fg = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	if fg&4294967167 != 67 {
		goto aJ
	}
	fh = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = fh
	fi = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = fi
aK:
	aG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = aH
	aI = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = 4694950934487236608
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = 0
	Fn10143(m, l0, 3, a+2016)
	b = m.M
	goto c
aG:
	fa = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = fb
	Fn9072(m, a+5360, a+1232)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto aH
aI:
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+3280)) = base.F64_convert_i32_u(l1)
	F = e + l1
	fl = int64(*(*uint8)(unsafe.Add(b, uint32(F)+48)))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = fl
	iq = *(*float64)(unsafe.Add(b, uint32(F)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+3264)) = iq
	fm = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = fn
	Fn10157(m, a+3248, a+1152, 444352, 5685576)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	fo = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = fo
	fp = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = fq
	fr = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = fr
	Fn9878(m, a+5360, a+1136, a+1120)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	if p == 0 {
		goto y
	}
	by = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	if p != 7 {
		goto aL
	}
	if base.I32_trunc_sat_f64_u(by) == 0 {
		goto y
	}
aL:
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = p
	*(*float64)(unsafe.Add(b, uint32(a)+3232)) = by
aM:
	fw = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	if fw&4294967167 != 67 {
		goto aN
	}
	fx = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = fx
	fy = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = fy
aO:
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = aK
	aL = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = 4694951484243050496
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = 0
	Fn10143(m, l0, 3, a+1968)
	b = m.M
	goto c
aJ:
	fj = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = fk
	Fn9072(m, a+5360, a+1168)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	goto aK
y:
	fs = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = fs
	ft = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = ft
	Fn10157(m, a+3216, a+1104, 444352, 5685648)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	fu = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = fv
	goto aM
aN:
	fz = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = fA
	Fn9072(m, a+5360, a+1088)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	goto aO
t:
	bz = float64(780600)
	goto q
W:
	fG = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = fH
	fI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = fJ
	cQ = Fn10149(m, a+1664, a+1648)
	b = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if cQ == 1 {
		goto r
	}
	goto t
S:
	fX = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = fX
	fY = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = fY
	Fn9072(m, a+5360, a+1552)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto T
Q:
	gb = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = gb
	gc = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = gc
	Fn9072(m, a+5360, a+288)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	goto R
n:
	gi = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = gj
	Fn10157(m, a+5360, a+960, 778888, 5684712)
	b = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = a9
	gk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = gk
	if a9&4294967167 != 67 {
		goto aP
	}
	gl = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = gm
aQ:
	gq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = gq
	gr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = gr
	gs = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	if gs&4294967167 != 67 {
		goto aR
	}
	gt = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = gt
	gu = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = gu
aS:
	gx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = gx
	gy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = gy
	gz = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = gz
	gA = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = gA
	Fn10157(m, a+3232, a+912, 725136, 5684784)
	b = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	gB = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = gB
	gC = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = gC
	Fn9896(m, a+3216, a+896)
	b = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	gD = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	if gD&4294967167 != 67 {
		goto aT
	}
	gE = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = gE
	gF = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = gF
aU:
	gI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = gI
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = gJ
	gK = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = gK
	gL = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = gL
	Fn10157(m, a+3184, a+864, 760424, 5684856)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	gM = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	if gM&4294967167 != 67 {
		goto aV
	}
	gN = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = gN
	gO = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = gO
aW:
	ba = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = bb
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = 4694949285219794944
	gR = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = gR
	gS = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = gS
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = 4694948735463981056
	gT = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = gT
	gU = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = gU
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = g
	bc = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = bc
	gV = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = gV
	gW = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = gW
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = bc
	Fn10143(m, a+3152, 9, a+2288)
	b = m.M
	gX = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = gX
	gY = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = gY
	Fn9918(m, l0, a+832)
	b = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto c
L:
	if a8 == 0 {
		goto o
	}
	gg = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = gg
	gh = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = gh
	c1 = Fn10003(m, a+976)
	b = m.M
	if c1 == 0 {
		goto o
	}
	goto n
aP:
	gn = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = gp
	Fn9072(m, a+5360, a+944)
	b = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	goto aQ
aR:
	gv = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = gv
	gw = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = gw
	Fn9072(m, a+5360, a+928)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto aS
aT:
	gG = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = gG
	gH = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = gH
	Fn9072(m, a+5360, a+880)
	b = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	goto aU
aV:
	gP = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = gP
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = gQ
	Fn9072(m, a+5360, a+848)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto aW
M:
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = g2
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = g3
	Fn9072(m, a+5360, a+816)
	b = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto N
O:
	hd = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = hd
	he = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = he
	Fn9072(m, a+5360, a+768)
	b = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto P
i:
	hm = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = hm
	hn = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = hn
	Fn10157(m, a+5360, a+640, 778888, 5684280)
	b = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = bk
	ho = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = ho
	if bk&4294967167 != 67 {
		goto aX
	}
	hp = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = hp
	hq = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = hq
aY:
	ht = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = ht
	hu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = hu
	hv = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	if hv&4294967167 != 67 {
		goto aZ
	}
	hw = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = hw
	hx = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = hx
a0:
	hA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = hA
	hB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = hB
	hC = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = hC
	hD = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = hD
	Fn10157(m, a+3232, a+592, 724936, 5684352)
	b = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	hE = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = hE
	hF = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = hF
	Fn9896(m, a+3216, a+576)
	b = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	hG = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	if hG&4294967167 != 67 {
		goto a1
	}
	hH = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = hH
	hI = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = hI
a2:
	hL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = hL
	hM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = hM
	hN = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = hN
	hO = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = hO
	Fn10157(m, a+3184, a+544, 760424, 5684424)
	b = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	hP = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	if hP&4294967167 != 67 {
		goto a3
	}
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = hQ
	hR = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = hR
a4:
	bl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = bm
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = 4694948529305550848
	hU = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = hU
	hV = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = hV
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = 4694948735463981056
	hW = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = hW
	hX = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = hX
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = h
	bn = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = bn
	hY = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = hY
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = hZ
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = bn
	Fn10143(m, a+3152, 9, a+2512)
	b = m.M
	h0 = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = h0
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = h1
	Fn9918(m, l0, a+512)
	b = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	goto c
H:
	if bj == 0 {
		goto j
	}
	hk = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = hk
	hl = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = hl
	dh = Fn10003(m, a+656)
	b = m.M
	if dh == 0 {
		goto j
	}
	goto i
aX:
	hr = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = hr
	hs = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = hs
	Fn9072(m, a+5360, a+624)
	b = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	goto aY
aZ:
	hy = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = hy
	hz = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = hz
	Fn9072(m, a+5360, a+608)
	b = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto a0
a1:
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = hJ
	hK = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = hK
	Fn9072(m, a+5360, a+560)
	b = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto a2
a3:
	hS = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = hS
	hT = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = hT
	Fn9072(m, a+5360, a+528)
	b = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto a4
I:
	h5 = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = h5
	h6 = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = h6
	Fn9072(m, a+5360, a+496)
	b = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto J
K:
	ih = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = ih
	ii = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = ii
	Fn9072(m, a+5360, a+448)
	b = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto k
	goto k
}
func Fn3585(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ax, b, ay, az, z, c, f, aA, g, s, aB, A, B, C, aC, aD int32
	var aE, D, h, aF, i, t, aG, E, F, G, aH, aI, H, j, aJ, k int32
	var u, aK, I, J, K, aL, aM, aN, L, l, aO, n, v, aP, N, O int32
	var P, aQ, aR, aS, Q, o, aT, p, w, aU, R, S, T, aV, aW, U int32
	var q, aX, r, x, aY, V, W, X, aZ, a0, a1 int32
	var d, a2, a3, a4, a5, a6, a7, Y, Z, aa, ab, a8, a9, ac, ba, bb int64
	var bc, bd, be, bf, ad, ae, bg, bh, bi, bj, bk, bl, af, ag, ah, ai int64
	var bm, bn, bo, bp, aj, bq, br, bs, bt, bu, bv, bw, bx, by, ak, bz int64
	var bA, al, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, am, an int64
	var bN, bO, bP, bQ, bR, bS, bT, bU, ao, ap, bV, bW, bX, bY, bZ, b0 int64
	var aq, b1, b2 int64
	var b3, b4, y, ar, as, b5, b6, b7, b8, at, au, b9, ca, cb, cc, cd float64
	var ce, cf, av, aw, e float64
	ax = m.G0
	b = ax - 2736
	m.G0 = b
	if 33030144 <= uint32(b+688) {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ay-(b+688)) < 131073 {
		goto d
	}
	Fn8678(m, b+688)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = a3
	z = 0
	c = *(*int32)(unsafe.Add(a, _consts[5]))
	b3 = *(*float64)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a4 == 7 {
		goto n
	}
	f = z
o:
	if f == 0 {
		g = z
		goto p
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = aA
p:
	if g == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[23])))
	if int32(uint32(s)>>16) != g {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	A = c + aB
	B = s & 65535
	C = B << 3
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(A+B+C&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = a5
	b4 = *(*float64)(unsafe.Add(a, uint32(A+C+s&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = b4
q:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = Z
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aa
	ab = 4636526185122103296
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Y
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = a8
	Fn9870(m, b+560, b+448, b+432, b+416)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if 1 < uint64(ac+-1) {
		goto r
	}
	y = float64(0)
	ar = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.F64_gt(ar, y)|base.F64_lt(ar, y) == 1 {
		goto f
	}
	e = y
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 2736
	return
a:
	return
n:
	f = base.I32_trunc_sat_f64_u(b3)
	goto o
e:
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = a7
	Fn9162(m, b+576, b+464, 267832, 3380784)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto q
f:
	D = 0
	b5 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bc == 7 {
		goto s
	}
	h = D
t:
	if h == 0 {
		i = D
		goto u
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aF
u:
	if i == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[24])))
	if int32(uint32(t)>>16) != i {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	E = c + aG
	F = t & 65535
	G = F << 3
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(E+F+G&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bd
	b6 = *(*float64)(unsafe.Add(a, uint32(E+G+t&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = b6
v:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ad
	bg = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bh
	Fn9881(m, b+640, b+368, b+352)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	H = 0
	b7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bi == 7 {
		goto w
	}
	j = H
x:
	if j == 0 {
		k = H
		goto y
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = aJ
y:
	if k == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[25])))
	if int32(uint32(u)>>16) != k {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	I = c + aK
	J = u & 65535
	K = J << 3
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(I+J+K&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bj
	b8 = *(*float64)(unsafe.Add(a, uint32(I+K+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = b8
z:
	af = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ag
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ah
	ai = 4684172422000148480
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = af
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bn = *(*int64)(unsafe.Add(a, uint32(l1)))
	bo = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bm
	Fn9876(m, b+528, b+320, b+304, b+288, b+272)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+536))
	if 1 < uint64(aj+-1) {
		goto A
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+528))
	au = float64(0)
	if base.F64_gt(at, au)|base.F64_lt(at, au) == 1 {
		goto i
	}
b:
	e = float64(0)
	goto c
r:
	as = float64(0)
	if ac == 0 {
		e = as
		goto c
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bb
	aE = Fn10003(m, b+400)
	a = m.M
	if aE == 0 {
		e = as
		goto c
	}
	goto f
s:
	h = base.I32_trunc_sat_f64_u(b5)
	goto t
g:
	be = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bf
	Fn9162(m, b+576, b+384, 264848, 3380856)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	goto v
w:
	j = base.I32_trunc_sat_f64_u(b7)
	goto x
h:
	bk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bl
	Fn9162(m, b+576, b+336, 267848, 3380928)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	goto z
j:
	e = float64(1)
	goto c
i:
	L = 0
	b9 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bs = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bs == 7 {
		goto B
	}
	l = L
C:
	if l == 0 {
		n = L
		goto D
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = aO
D:
	if n == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[26])))
	if int32(uint32(v)>>16) != n {
		goto k
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	N = c + aP
	O = v & 65535
	P = O << 3
	bt = int64(*(*uint8)(unsafe.Add(a, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bt
	ca = *(*float64)(unsafe.Add(a, uint32(N+P+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = ca
E:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if by != 1 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	cb = *(*float64)(unsafe.Add(a, uint32(b)+640))
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_add(cb, float64(5))
G:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bE = *(*int64)(unsafe.Add(a, uint32(l1)))
	bF = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bD
	Fn9870(m, b+576, b+192, b+176, b+160)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bI
	Q = 0
	cc = *(*float64)(unsafe.Add(a, uint32(l1)))
	bJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bJ == 7 {
		goto H
	}
	o = Q
I:
	if o == 0 {
		p = Q
		goto J
	}
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = aT
J:
	if p == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[27])))
	if int32(uint32(w)>>16) != p {
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	R = c + aU
	S = w & 65535
	T = S << 3
	bK = int64(*(*uint8)(unsafe.Add(a, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bK
	cd = *(*float64)(unsafe.Add(a, uint32(R+T+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = cd
K:
	am = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = am
	bN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bO = *(*int64)(unsafe.Add(a, uint32(l1)))
	bP = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bN
	Fn9870(m, b+592, b+128, b+112, b+96)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	U = 0
	ce = *(*float64)(unsafe.Add(a, uint32(l1)))
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bR == 7 {
		goto L
	}
	q = U
M:
	if q == 0 {
		r = U
		goto N
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = aX
N:
	if r == 0 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[28])))
	if int32(uint32(x)>>16) != r {
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	V = c + aY
	W = x & 65535
	X = W << 3
	bS = int64(*(*uint8)(unsafe.Add(a, uint32(V+W+X&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bS
	cf = *(*float64)(unsafe.Add(a, uint32(V+X+x&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = cf
O:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ao
	bV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bW = *(*int64)(unsafe.Add(a, uint32(l1)))
	bX = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bV
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b0
	Fn9876(m, b+480, b+64, b+48, b+32, b+16)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+488))
	if 1 < uint64(aq+-1) {
		goto P
	}
	av = *(*float64)(unsafe.Add(a, uint32(b)+480))
	aw = float64(0)
	if base.F64_gt(av, aw)|base.F64_lt(av, aw) != 1 {
		goto b
	}
	goto j
A:
	if aj == 0 {
		goto b
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = br
	aN = Fn10003(m, b+256)
	a = m.M
	if aN == 0 {
		goto b
	}
	goto i
B:
	l = base.I32_trunc_sat_f64_u(b9)
	goto C
k:
	bu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bv
	Fn9162(m, b+576, b+240, 264872, 3381000)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	goto E
F:
	ak = 1
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ak
	bz = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bA
	al = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ak
	Fn9558(m, b+608, b+224, b+208)
	a = m.M
	aR = m.ExcPending
	if aR != 0 {
		goto a
	}
	goto G
H:
	o = base.I32_trunc_sat_f64_u(cc)
	goto I
l:
	bL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bM
	Fn9162(m, b+576, b+144, 264936, 3381072)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	goto K
L:
	q = base.I32_trunc_sat_f64_u(ce)
	goto M
m:
	bT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bU
	Fn9162(m, b+576, b+80, 293528, 3381144)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	goto O
P:
	if aq == 0 {
		goto b
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b))) = b2
	a1 = Fn10003(m, b)
	a = m.M
	if a1 != 0 {
		goto j
	}
	goto b
	goto b
}
func Fn4515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var cj, b, ck, cl, cm, cn, t, co, d, f, cp, cq, cr, ak, cs, ct int32
	var cu, cv, cw, cx, cy, E, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI int32
	var cJ, cK, al, cL, cM, am, cN, S, T, cO, cP, an, U, g, ao, ap int32
	var cQ, cR, cS, cT, cU, cV, aq, cW, cX, cY, u, cZ, c0, c1, c2, c3 int32
	var c4, c5, ar, c6, c7, c8, as, c9, da, db, dc, dd, de, df, at, dg int32
	var dh, di, dj, dk, dl, dm, au, dn, do, dp, k, av, dq, aw, ax, V int32
	var h, W, ay, dr, ds, dt, X, du, dv, dw, az, dx, dy, dz, A, dA int32
	var dB, dC, dD, dE, dF, dG, dH, dI, Y, dJ, dK, aA, l, dL, dM, aB int32
	var dN, dO, aC, j, dP, dQ, aD, dR, dS, dT, dU, dV, dW, dX, dY, Z int32
	var dZ, d0, aE, n, d1, d2, aF, d3, d4, aG, v, aH, d5, d6, d7, d8 int32
	var d9, e, F, ea, eb, ec, ed, aI, i, aJ, aK, ee, ef, eg, eh int32
	var c, ei, ej, aL, aM, aN, ek, aO, el, em, aP, en, eo, ep, eq, er int64
	var es, et, eu, aa, ab, ev, ew, ex, ey, ez, eA, aQ, eB, eC, eD, eE int64
	var aR, aS, eF, aT, G, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ int64
	var aU, aV, eR, eS, eT, eU, aW, eV, eW, aX, aY, ac, ad, eX, eY, eZ int64
	var e0, e1, e2, e3, e4, e5, e6, aZ, a0, e7, e8, a1, e9, fa, a2, a3 int64
	var a4, fb, fc, a5, a6, fd, fe, ff, fg, w, fh, fi, fj, fk, x, a7 int64
	var a8, fl, fm, fn, fo, fp, a9, ba, fq, bb, fr, ae, af, bc, fs, ft int64
	var o, fu, fv, fw, fx, fy, fz, fA, fB, bd, fC, fD, be, bf, fE, fF int64
	var bg, bh, bi, fG, fH, fI, fJ, fK, fL, p, fM, fN, fO, fP, fQ, fR int64
	var fS, fT, bj, fU, fV, bk, bl, bm, fW, fX, q, fY, fZ, f0, f1, f2 int64
	var f3, f4, f5, bn, f6, f7, bo, bp, bq, f8, f9, br, ga, bs, bt, gb int64
	var gc, bu, bv, gd, H, B, y, ge, gf, gg, gh, z, bw, bx, gi, gj int64
	var gk, gl, gm, by, bz, gn, bA, gp, gq, gr, I, J, bB, bC, gs, gt int64
	var bD, gu, gv, bE, gw, gx, bF, bG, gy, gz, gA, gB, gC, gD, gE, gF int64
	var gG, gH, gI, gJ, gK, gL, gM, gN, bH, gO, gP, gQ, gR, gS, gT, K int64
	var gU, L, bI, gV, gW, gX, gY, gZ, bJ, bK, g0, g1, g2, g3, g4, g5 int64
	var g6, g7, g8, g9, ha, bL, bM, bN, r, hb, hc, hd, he, hf, hg, hh int64
	var hi, bO, hj, bP, bQ, hk, hl, bR, bS, hm, hn, ho, hp, hq, hr, bT int64
	var bU, N, hs, O, ht, hu, bV, hv, hw, hx, hy, hz, bW, bX, hA, hB int64
	var hC, hD, hE, hF, hG, hH, hI, hJ, hK, bY, s, hL, hM, hN, hO, hP int64
	var hQ, hR, hS, bZ, hT, hU, hV, b0, hW, hX, hY, hZ, h0, b1, b2, b3 int64
	var h1, h2, C, h3, h4, P, h5, h6, h7, h8, b4, h9, b5, ia, ib, ic int64
	var id, ie, ig, ih, ii, ij, ik, il, b6 int64
	var im, in, io, ip, iq, ir, is, b7, b8, b9, ca, it, cb, iu, D, iv float64
	var cc, cd, iw, ce, cf, ix, iy, iz, ag, iA, Q, iB, iC, cg, iD, ah float64
	var iE, R, iF, iG, ch, ci, iH, ai, iI, aj, iJ, iK, iL float64
	_, _, _ = c1, dc, dj
	cj = m.G0
	b = cj - 5376
	m.G0 = b
	if 33030144 <= uint32(b+3312) {
		goto q
	}
	ck = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(ck-(b+3312)) < 131073 {
		goto q
	}
	Fn8678(m, b+3312)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
q:
	c = 0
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
	ei = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = ej
	Fn10157(m, b+3280, b+2224, 214592, 4539480)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aL
	Fn10157(m, b+5360, b+2208, 97528, 4539552)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = aN
	ek = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = ek
	t = base.I32_wrap_i64(aN)
	if t|128 == 195 {
		goto x
	}
	co = *(*int32)(unsafe.Add(a, _consts[5]))
	e = co
b:
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = 37
	ci = base.F64_convert_i32_u(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = ci
	F = e + l2
	bZ = int64(*(*uint8)(unsafe.Add(a, uint32(F)+1120)))
	iH = *(*float64)(unsafe.Add(a, uint32(F)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+3232)) = iH
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bZ
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hT
	Fn10157(m, b+3200, b+128, 592584, 4541136)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hV
	Fn10157(m, b+5360, b+112, 97528, 4541208)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = b0
	hW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = hW
	if b0&4294967167 != 67 {
		goto y
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = hY
z:
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = b2
	b3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = 4693337607331905536
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = 0
	Fn10143(m, b+3120, 3, b+2256)
	a = m.M
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h2
	Fn10157(m, b+5360, b+80, 128032, 4541280)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = C
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = h3
	if C == 0 {
		goto A
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	if C != 7 {
		P = C
		aj = ai
		goto r
	}
	if base.I32_trunc_sat_f64_u(ai) != 0 {
		P = C
		aj = ai
		goto r
	}
A:
	*(*float64)(unsafe.Add(a, uint32(b)+3008)) = ci
	h4 = int64(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[29]))))
	iI = *(*float64)(unsafe.Add(a, uint32(F)+uint32(_consts[30])))
	P = h4
	aj = iI
r:
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = P
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = h5
	aI = 4
	Fn9120(m, b+5360, aI)
	a = m.M
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = h7
	iJ = *(*float64)(unsafe.Add(a, uint32(b)+2992))
	i = e + base.I32_trunc_sat_f64_u(iJ)
	iK = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = iK
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	b4 = 0
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = b4
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(h8)
	aJ = 7
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(aJ)
	iL = *(*float64)(unsafe.Add(a, uint32(b)+3008))
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = iL
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(h9)
	*(*uint8)(unsafe.Add(a, uint32(i)+19)) = uint8(aJ)
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = b4
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(aI)
	aK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31])))
	if aK != 0 {
		goto B
	}
	ee = Fn10115(m, 592688)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_convert_i32_u(ee)
	b5 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b5
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ic
	Fn9394(m, b+5360, b+64, 2346576, b+48)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
C:
	id = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b))) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ij
	Fn9870(m, b+5360, b+32, b+16, b)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
c:
	eh = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if eh == 0 {
		goto D
	}
	ik = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = il
E:
	m.G0 = b + 5376
	return
a:
	return
x:
	d = *(*int32)(unsafe.Add(a, _consts[5]))
	im = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	f = d + base.I32_trunc_sat_f64_u(im)
	cp = *(*int32)(unsafe.Add(a, uint32(f)))
	switch cp + -10 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		goto H
	case 3:
	default:
		e = d
		goto b
	case 6:
		goto I
	case 7:
		goto J
	}
	if t != 195 {
		goto K
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	au = dl
L:
	if au != 79 {
		e = d
		goto b
	}
	bn = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = bn
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = f7
	bo = 4681885987570188288
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bn
	dn = Fn10130(m, b+1840, b+1824)
	a = m.M
	if dn == 0 {
		e = d
		goto b
	}
	bp = 4683712826139738112
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = bp
	bq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = bq
	f8 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = f9
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bq
	Fn9900(m, b+5360, b+1808, b+1792)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = br
	ga = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = ga
	bs = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = bs
	bt = br & 4294967295
	if bt == 72 {
		goto M
	}
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = gc
	Fn9115(m, b+5360, b+1776)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bu
	Fn10116(m, b+1760)
	a = m.M
M:
	k = d + l2
	av = 0
	dq = *(*int32)(unsafe.Add(a, _consts[32]))
	aw = dq + 7701
	it = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	ax = base.I32_trunc_sat_f64_u(it)
	V = d + ax
	cb = base.F64_convert_i32_u(l2)
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	iu = *(*float64)(unsafe.Add(a, uint32(b)+3056))
	h = av
	W = av
	H = 0
	B = gd
	D = iu
s:
	if bt != 72 {
		goto N
	}
	ay = *(*int32)(unsafe.Add(a, uint32(V)))
	if ay <= h {
		goto e
	}
	if uint32(ay) <= uint32(h) {
		goto f
	}
	dr = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if uint32(dr) <= uint32(h) {
		goto f
	}
	ds = *(*int32)(unsafe.Add(a, uint32(V)+4))
	y = *(*int64)(unsafe.Add(a, uint32(d+ds+h<<3)))
	if y == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(y) {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = y
g:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = bz
	gn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = gn
	if base.I32_wrap_i64(bz) != 0 {
		goto P
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = base.F64_convert_i32_u(ax)
	bA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bA
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gp
	Fn9424(m, b+5360, b+1696, h)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = gr
P:
	A = h + 1
h:
	I = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = I
	Fn10157(m, b+5360, b+1680, 106240, 4540416)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bB
	gs = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gt
	Fn9881(m, b+2592, b+1664, b+1648)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	if 1 < uint64(bD+-1) {
		goto Q
	}
	ce = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	cf = float64(0)
	if base.F64_gt(ce, cf)|base.F64_lt(ce, cf) == 1 {
		goto t
	}
u:
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = cb
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(k)+1120)))
	iD = *(*float64)(unsafe.Add(a, uint32(k)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = iD
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bO
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = hj
	Fn10157(m, b+5360, b+1216, 487464, 4540848)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = bP
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = hl
	Fn10157(m, b+5360, b+1200, 106976, 4540920)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bR
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = hn
	Fn9881(m, b+5360, b+1184, b+1168)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	ho = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = hp
	Z = Fn10106(m, 0, 2)
	a = m.M
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = hr
	Fn10157(m, b+5360, b+1152, 214592, 4540992)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	bT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bT
	Fn10157(m, b+5360, b+1136, 128032, 4541064)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if N == 0 {
		goto R
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	if N != 7 {
		O = N
		R = ah
		goto v
	}
	if base.I32_trunc_sat_f64_u(ah) != 0 {
		O = N
		R = ah
		goto v
	}
R:
	hs = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[29]))))
	iE = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[30])))
	O = hs
	R = iE
v:
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = R
	aE = 3
	Fn9120(m, b+5360, aE)
	a = m.M
	ht = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = hu
	iF = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	n = d + base.I32_trunc_sat_f64_u(iF)
	*(*uint8)(unsafe.Add(a, uint32(n)+17)) = uint8(O)
	d1 = 195
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(d1)
	d2 = 7
	*(*uint8)(unsafe.Add(a, uint32(n)+18)) = uint8(d2)
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = R
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(aE)
	aF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33])))
	if aF != 0 {
		goto S
	}
	d3 = Fn10115(m, 592496)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = base.F64_convert_i32_u(d3)
	bV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = bV
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = hx
	Fn9394(m, b+5360, b+1120, 2346432, b+1104)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
T:
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = hz
	Fn10112(m, Z, 0, b+1088)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+Z))) = 1
	aG = 4
	Fn9120(m, b+2928, aG)
	a = m.M
	iG = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	v = d + base.I32_trunc_sat_f64_u(iG)
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 122161091
	bW = 0
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = bW
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = 4693336095503417344
	*(*float64)(unsafe.Add(a, uint32(v)+40)) = base.F64_convert_i32_u(Z)
	*(*int64)(unsafe.Add(a, uint32(v)+48)) = bW
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(aG)
	aH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[34])))
	if aH != 0 {
		goto U
	}
	d5 = Fn10115(m, 592536)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = base.F64_convert_i32_u(d5)
	bX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bX
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = hC
	Fn9394(m, b+5360, b+1072, 2346504, b+1056)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
V:
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = hK
	Fn9876(m, b+5360, b+1040, b+1024, b+1008, b+992)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	if H == 6 {
		bY = B
		ch = D
		goto W
	}
	d8 = Fn10113(m, aw, l2)
	a = m.M
	bY = 6
	ch = base.F64_convert_i32_u(d8)
W:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = s
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = hM
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = s
	hN = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hS
	Fn4515(m, b+5360, b+976, l2, b+960, b+944, b+928, b+912, b+896)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	h = A
	W = 1
	H = 6
	B = bY
	D = ch
	goto s
J:
	if t != 195 {
		goto X
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	at = de
Y:
	if at != 65 {
		e = d
		goto b
	}
	bj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bj
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = fV
	bk = 4681468173151633408
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bj
	dg = Fn10130(m, b+2000, b+1984)
	a = m.M
	if dg == 0 {
		e = d
		goto b
	}
	bl = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bl
	bm = 4683474781872324608
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = bm
	fW = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bl
	Fn9900(m, b+2880, b+1968, b+1952)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	di = *(*int32)(unsafe.Add(a, _consts[32]))
	dj = Fn10113(m, di+7701, l2)
	a = m.M
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = q
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = f5
	Fn4515(m, b+5360, b+1936, l2, b+1920, b+1904, b+1888, b+1872, b+1856)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto c
G:
	if t != 195 {
		goto Z
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	as = c7
aa:
	if as != 82 {
		e = d
		goto b
	}
	bf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = bf
	fE = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = fF
	bg = 4681883788546932736
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bf
	c9 = Fn10130(m, b+2160, b+2144)
	a = m.M
	if c9 == 0 {
		e = d
		goto b
	}
	bh = 4684092157651320832
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = bh
	bi = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bi
	fG = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = fL
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bi
	Fn9900(m, b+3200, b+2128, b+2112)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	db = *(*int32)(unsafe.Add(a, _consts[32]))
	dc = Fn10113(m, db+7701, l2)
	a = m.M
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = p
	fM = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = fT
	Fn4515(m, b+5360, b+2096, l2, b+2080, b+2064, b+2048, b+2032, b+2016)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto c
I:
	if t != 195 {
		goto ab
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	ar = c4
ac:
	if ar != 77 {
		e = d
		goto b
	}
	bd = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = bd
	fC = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = fD
	be = 4681738103256252416
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bd
	c6 = Fn10130(m, b+2192, b+2176)
	a = m.M
	if c6 != 0 {
		goto c
	}
	e = d
	goto b
ad:
	Fn10017(m, 42, 96824)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	if t != 195 {
		goto ae
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	al = cJ
af:
	if al != 65 {
		e = d
		goto b
	}
	a1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = a1
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fa
	a2 = 4681453329744658432
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = a1
	cL = Fn10130(m, b+880, b+864)
	a = m.M
	if cL == 0 {
		e = d
		goto b
	}
	a3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = a3
	a4 = 4683735366128107520
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = a4
	fb = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fc
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = a3
	Fn9900(m, b+3248, b+848, b+832)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = a5
	am = 0
	a6 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+3256)))
	if a6 == 72 {
		S = am
		goto ag
	}
	fd = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fe
	Fn9115(m, b+3232, b+816)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = fg
	Fn10116(m, b+800)
	a = m.M
	ir = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	S = base.I32_trunc_sat_f64_u(ir)
ag:
	T = d + S
	cO = 0
	cP = *(*int32)(unsafe.Add(a, _consts[32]))
	is = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	an = base.I32_trunc_sat_f64_u(is)
	U = d + an
	g = am
	ao = cO
d:
	if a6 != 72 {
		goto ah
	}
	ap = *(*int32)(unsafe.Add(a, uint32(U)))
	if ap <= g {
		goto i
	}
	if uint32(ap) <= uint32(g) {
		goto j
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if uint32(cQ) <= uint32(g) {
		goto j
	}
	cR = *(*int32)(unsafe.Add(a, uint32(U)+4))
	w = *(*int64)(unsafe.Add(a, uint32(d+cR+g<<3)))
	if w == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(w) {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = w
k:
	ba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = ba
	fq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = fq
	if base.I32_wrap_i64(ba) != 0 {
		goto aj
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2704)) = base.F64_convert_i32_u(an)
	bb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bb
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fr
	Fn9424(m, b+3152, b+736, g)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
aj:
	u = g + 1
l:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ae
	Fn4516(m, b+5360, b+720)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if 1 < uint64(bc+-1) {
		goto ak
	}
	b9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	ca = float64(0)
	if base.F64_gt(b9, ca)|base.F64_lt(b9, ca) != 1 {
		g = u
		goto d
	}
al:
	if ao&1 != 0 {
		goto am
	}
	c1 = Fn10113(m, cP+7701, l2)
	a = m.M
am:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = o
	fu = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fv
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = o
	fw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fB
	Fn4515(m, b+5360, b+688, l2, b+672, b+656, b+640, b+624, b+608)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	g = u
	ao = 1
	goto d
F:
	if t != 195 {
		goto an
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	ak = cq
ao:
	if ak != 73 {
		e = d
		goto b
	}
	aO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = aO
	el = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = em
	aP = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aO
	cs = Fn10130(m, b+592, b+576)
	a = m.M
	if cs == 0 {
		e = d
		goto b
	}
	en = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eo
	Fn10157(m, b+3248, b+560, 214592, 4539624)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eq
	Fn10157(m, b+3232, b+544, 368, 4539696)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eu
	Fn10157(m, b+5360, b+528, 268120, 4539768)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aa
	Fn10157(m, b+3200, b+512, 433120, 4539840)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eA
	Fn9870(m, b+3216, b+496, b+480, b+464)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	if aQ == 0 {
		goto c
	}
	if aQ != 7 {
		goto ap
	}
	in = *(*float64)(unsafe.Add(a, uint32(b)+3216))
	if base.I32_trunc_sat_f64_u(in) == 0 {
		goto c
	}
ap:
	eB = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eE
	Fn10157(m, b+5360, b+448, 183536, 4539912)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = base.F64_convert_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = aS
	E = d + l2
	eF = int64(*(*uint8)(unsafe.Add(a, uint32(E)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = eF
	io = *(*float64)(unsafe.Add(a, uint32(E)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = io
	Fn9120(m, b+3136, 2)
	a = m.M
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[35]))))
	ip = *(*float64)(unsafe.Add(a, uint32(E)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = ip
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = aT
	eG = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = G
	eI = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aT
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eK
	Fn9876(m, b+3088, b+432, b+416, b+400, b+384)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	eL = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eQ
	Fn4509(m, b+3168, b+368, b+352, b+336)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)+3176))
	if cB == 0 {
		goto ad
	}
	aU = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = aU
	aV = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = aV
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aV
	Fn9166(m, b+5360, b+320, 592168, b+304, 4539984, 1)
	a = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = eU
	aW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if aW == 0 {
		goto c
	}
	if aW != 7 {
		goto aq
	}
	iq = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(iq) == 0 {
		goto c
	}
aq:
	eV = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = eW
	Fn10157(m, b+5360, b+288, 268120, 4540056)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aX
	Fn10157(m, b+5360, b+272, 317016, 4540128)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ac
	Fn10157(m, b+3184, b+256, 433120, 4540200)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	eX = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e2
	Fn9870(m, b+3072, b+240, b+224, b+208)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+3216))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e6
	cH = Fn10154(m, b+192, b+176)
	a = m.M
	if cH == 0 {
		goto c
	}
	aZ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = aZ
	a0 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = a0
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a0
	Fn9166(m, b+5360, b+160, 592184, b+144, 4540272, 1)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto c
an:
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	ak = cr
	goto ao
ae:
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	al = cK
	goto af
j:
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = a9
	goto k
i:
	fn = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	if fn != 0 {
		goto ar
	}
	if S == 0 {
		goto c
	}
ar:
	Fn10117(m)
	a = m.M
	fo = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fp
	Fn9116(m, b+5360, b+752)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto c
ah:
	fh = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fi
	Fn9207(m, b+5360, b+784)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	fj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = fk
	cT = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(cT) < 3 {
		goto m
	}
	cU = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if uint32(cU) <= 2 {
		goto m
	}
	cV = *(*int32)(unsafe.Add(a, uint32(T)+4))
	x = *(*int64)(unsafe.Add(a, uint32(d+cV)+16))
	if x == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(x) {
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = x
n:
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	if 1 < uint64(a8+-1) {
		goto at
	}
	b7 = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	b8 = float64(0)
	if base.F64_gt(b7, b8)|base.F64_lt(b7, b8) != 1 {
		u = g
		goto l
	}
	goto i
ai:
	if w&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto k
m:
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = a7
	goto n
as:
	if x&4398046511104 != 0 {
		aq = b + 2688
		*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aq))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto n
at:
	if a8 == 0 {
		u = g
		goto l
	}
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fm
	cW = Fn10003(m, b+768)
	a = m.M
	if cW == 0 {
		u = g
		goto l
	}
	goto i
ak:
	if bc == 0 {
		g = u
		goto d
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ft
	c0 = Fn10003(m, b+704)
	a = m.M
	if c0 == 0 {
		g = u
		goto d
	}
	goto al
ab:
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	ar = c5
	goto ac
Z:
	c8 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	as = c8
	goto aa
X:
	df = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	at = df
	goto Y
K:
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	au = dm
	goto L
f:
	by = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = by
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = by
	goto g
e:
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+3056)) = D
	gk = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	if gk != 0 {
		goto au
	}
	iw = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	if base.I32_trunc_sat_f64_u(iw) == 0 {
		goto c
	}
au:
	Fn10117(m)
	a = m.M
	gl = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gm
	Fn9116(m, b+5360, b+1712)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto c
N:
	ge = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = gf
	Fn9207(m, b+5360, b+1744)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	gg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = gh
	iv = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	X = d + base.I32_trunc_sat_f64_u(iv)
	du = *(*int32)(unsafe.Add(a, uint32(X)))
	if uint32(du) < 3 {
		goto o
	}
	dv = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if uint32(dv) <= 2 {
		goto o
	}
	dw = *(*int32)(unsafe.Add(a, uint32(X)+4))
	z = *(*int64)(unsafe.Add(a, uint32(d+dw)+16))
	if z == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(z) {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = z
p:
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	if 1 < uint64(bx+-1) {
		goto aw
	}
	cc = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	cd = float64(0)
	if base.F64_gt(cc, cd)|base.F64_lt(cc, cd) != 1 {
		A = h
		goto h
	}
	goto e
O:
	if y&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto g
o:
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = bw
	goto p
av:
	if z&4398046511104 != 0 {
		az = b + 2608
		*(*int64)(unsafe.Add(a, uint32(az)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(az))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto p
aw:
	if bx == 0 {
		A = h
		goto h
	}
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = gj
	dx = Fn10003(m, b+1728)
	a = m.M
	if dx == 0 {
		A = h
		goto h
	}
	goto e
t:
	bE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = bE
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gx
	bF = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bE
	Fn9900(m, b+3024, b+1616, b+1600)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = cb
	bG = int64(*(*uint8)(unsafe.Add(a, uint32(k)+1120)))
	ix = *(*float64)(unsafe.Add(a, uint32(k)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+3120)) = ix
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bG
	gy = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = gy
	Fn10157(m, b+3104, b+1584, 487464, 4540488)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = gC
	Fn10157(m, b+3008, b+1568, 105456, 4540560)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = gG
	Fn9881(m, b+2992, b+1552, b+1536)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = gI
	Fn10157(m, b+2976, b+1520, 97528, 4540632)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	if gJ&4294967167 != 67 {
		goto ax
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = gL
ay:
	bH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = 0
	gO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = gO
	iy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = iy
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = 4693334240077545472
	Fn10143(m, b+5360, 3, b+2528)
	a = m.M
	gP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	iz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	Y = Fn10106(m, 0, 2)
	a = m.M
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = gR
	Fn10157(m, b+2960, b+1488, 214592, 4540704)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = gT
	Fn10157(m, b+2944, b+1472, 128032, 4540776)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	if K == 0 {
		goto az
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+2944))
	if K != 7 {
		L = K
		Q = ag
		goto w
	}
	if base.I32_trunc_sat_f64_u(ag) != 0 {
		L = K
		Q = ag
		goto w
	}
az:
	gU = int64(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[29]))))
	iA = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[30])))
	L = gU
	Q = iA
w:
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = Q
	aA = 3
	Fn9120(m, b+2912, aA)
	a = m.M
	iB = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	l = d + base.I32_trunc_sat_f64_u(iB)
	*(*uint8)(unsafe.Add(a, uint32(l)+17)) = uint8(L)
	dL = 195
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(dL)
	dM = 7
	*(*uint8)(unsafe.Add(a, uint32(l)+18)) = uint8(dM)
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = 4688354277037441024
	*(*float64)(unsafe.Add(a, uint32(l)+32)) = Q
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aA)
	aB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
	if aB != 0 {
		goto aA
	}
	dN = Fn10115(m, 592288)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = base.F64_convert_i32_u(dN)
	bI = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bI
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = gX
	Fn9394(m, b+5360, b+1456, 2346288, b+1440)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
aB:
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = gZ
	Fn10112(m, Y, 0, b+1424)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+Y))) = 1
	aC = 4
	Fn9120(m, b+2896, aC)
	a = m.M
	iC = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	j = d + base.I32_trunc_sat_f64_u(iC)
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(gP)
	dP = 7
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(dP)
	dQ = 1864
	*(*uint16)(unsafe.Add(a, uint32(j)+18)) = uint16(dQ)
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = bJ
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = iz
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = base.F64_convert_i32_u(Y)
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = bJ
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38])))
	if aD != 0 {
		goto aC
	}
	dR = Fn10115(m, 592376)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = base.F64_convert_i32_u(dR)
	bK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = bK
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = g2
	Fn9394(m, b+5360, b+1408, 2346360, b+1392)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
aD:
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ha
	Fn9876(m, b+5360, b+1376, b+1360, b+1344, b+1328)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	if W&1 != 0 {
		bM = H
		bN = B
		cg = D
		goto aE
	}
	dU = Fn10113(m, aw, l2)
	a = m.M
	bL = 6
	bM = bL
	bN = bL
	cg = base.F64_convert_i32_u(dU)
aE:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = r
	hb = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = hc
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = r
	hd = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = hi
	Fn4515(m, b+5360, b+1312, l2, b+1296, b+1280, b+1264, b+1248, b+1232)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	h = A
	W = 1
	H = bM
	B = bN
	D = cg
	goto s
Q:
	if bD == 0 {
		goto u
	}
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = gv
	dC = Fn10003(m, b+1632)
	a = m.M
	if dC == 0 {
		goto u
	}
	goto t
ax:
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = gN
	Fn9072(m, b+5360, b+1504)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto ay
aA:
	*(*uint16)(unsafe.Add(a, uint32(l)+6)) = uint16(aB)
	goto aB
aC:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(aD)
	goto aD
S:
	*(*uint16)(unsafe.Add(a, uint32(n)+6)) = uint16(aF)
	goto T
U:
	*(*uint16)(unsafe.Add(a, uint32(v)+6)) = uint16(aH)
	goto V
y:
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h0
	Fn9072(m, b+5360, b+96)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	goto z
B:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(aK)
	goto C
D:
	b6 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b6
	*(*int64)(unsafe.Add(a, uint32(l0))) = b6
	goto E
}
func Fn4555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var dx, b, dy, dz, aL, c, k, dA, l, N, dB, aM, aN, aO, dC, dD int32
	var dE, dF, dG, dH, dI, O, dJ, dK, dL, P, dM, dN, dO, Q, dP, dQ int32
	var dR, R, dS, dT, dU, dV, dW, aP, dX, dY, dZ, aQ, n, d0, o, S int32
	var d1, aR, aS, aT, d2, d3, d4, aU, p, d5, q, T, d6, aV, aW, aX int32
	var d7, d8, aY, r, d9, s, U, ea, aZ, a0, a1, eb, ec, ed, ee, e int32
	var ef, eg, eh, ei, a2, a3, a4, ej, a5, a6, a7, ek, el, a8, a9, ba int32
	var em, bb, bc, bd, be, j, en, t, V, eo, bf, bg, bh, bi, ep, bj int32
	var u, eq, v, W, er, bk, bl, bm, es, et, eu, ev, ew, bn, w, ex int32
	var x, X, ey, bo, bp, bq, ez, eA, eB, eC, eD, br, y, eE, z, Y int32
	var eF, bs, bt, bu, eG, eH, eI, bv, A, eJ, B, Z, eK, bw, bx, by int32
	var eL, eM, eN, eO, eP, bz, C, eQ, D, aa, eR, bA, bB, bC, eS, eT int32
	var eU, eV, eW, bD, E, eX, F, ab, eY, bE, bF, bG, eZ, e0, bH, G int32
	var e1, H, ac, e2, bI, bJ, bK, e3, e4, e5, e6, e7, e8, e9, fa, fb int32
	var fc, fd, fe, ff, fg, fh, fi, fj, fk int32
	var d, fl, fm, fn, fo, bL, bM, ad, fp, fq, fr, fs, ft, fu, fv, bN int64
	var ae, fw, fx, fy, fz, fA, af, fB, fC, fD, ag, fE, fF, fG, fH, fI int64
	var bO, fJ, fK, ah, fL, fM, fN, fO, fP, bP, fQ, fR, ai, fS, fT, fU int64
	var fV, fW, fX, fY, fZ, f0, I, bQ, f1, f2, bR, f3, aj, ak, J, f4 int64
	var f5, f6, f7, al, f8, f9, ga, gb, gc, gd, ge, gf, gg, am, an, bS int64
	var bT, gh, gi, bU, gj, gk, bV, bW, gl, gm, gn, gp, gq, gr, ao, ap int64
	var bX, bY, gs, gt, gu, gv, gw, gx, bZ, b0, gy, gz, b1, b2, gA, gB int64
	var gC, gD, b3, gE, gF, gG, b4, b5, gH, gI, gJ, gK, gL, gM, gN, gO int64
	var gP, b6, aq, b7, gQ, gR, gS, gT, gU, gV, gW, gX, gY, K, gZ, g0 int64
	var g1, g2, g3, g4, g5, g6, g7, g8, g9, b8, b9, ha, hb, ca, cb, hc int64
	var hd, he, hf, cc, hg, hh, cd, hi, hj, hk, hl, hm, hn, ho, hp, ce int64
	var cf, cg, ch, hq, hr, hs, ht, ci, hu, hv, hw, hx, hy, hz, hA, hB int64
	var hC, hD, cj, ck, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, cl, cm int64
	var hO, hP, cn, co, hQ, hR, hS, hT, hU, hV, ar, hW, hX, hY, hZ, h0 int64
	var h1, h2, h3, h4, as, at, cp, cq, h5, h6, h7, h8, cr, h9, ia, ib int64
	var au, ic, id, ie, ig, ih, av, ii, ij, ik, il, im, in, io, aw, ax int64
	var ay, az, cs, ct, ip, iq, ir, is, cu, it, iu, cv, iv, aA, aB, L int64
	var iw, ix, iy, iz, cw, iA, iB, iC, iD, aC, iE, iF, iG, aD, iH, iI int64
	var iJ, iK, iL, cx, cy, iM, iN, cz, iO, iP, cA, cB, aE, aF, iQ, iR int64
	var iS, iT, iU, iV, iW, iX, cC, cD, iY, iZ, i0, i1, i2, i3, i4, i5 int64
	var cE, cF, i6, i7, i8, i9, ja, jb, jc, jd, cG int64
	var je, jf, cH, cI, jg, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT float64
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, jh, c3, c4, ji, jj, jk, jl float64
	var jm, jn, jo, jp, f, c5, aG, c6, g, c7, aH, c8, jq, h, c9, aI float64
	var da, i, db, aJ, dc, aK, jr, js, jt, dd, de, df, dg, ju, jv, jw float64
	var jx, jy, jz, dh, di, jA, jB, dj, jC, dk, dl, dm, jD, jE, dn, do float64
	var jF, jG, dp, dq, jH, dr, ds, jI, dt, du, jJ, dv, dw float64
	dx = m.G0
	b = dx - 4352
	m.G0 = b
	if 33030144 <= uint32(b+2272) {
		goto n
	}
	dy = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dy-(b+2272)) < 131073 {
		goto n
	}
	Fn8678(m, b+2272)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
n:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = d
	aL = 0
	c = *(*int32)(unsafe.Add(a, _consts[5]))
	je = *(*float64)(unsafe.Add(a, uint32(l3)))
	fl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fl == 7 {
		goto X
	}
	k = aL
Y:
	if k == 0 {
		l = aL
		goto Z
	}
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	l = dA
Z:
	if l == 0 {
		goto o
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+l<<2&28)+uint32(_consts[41])))
	if int32(uint32(N)>>16) != l {
		goto o
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	aM = c + dB
	aN = N & 65535
	aO = aN << 3
	fm = int64(*(*uint8)(unsafe.Add(a, uint32(aM+aN+aO&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = fm
	jf = *(*float64)(unsafe.Add(a, uint32(aM+aO+N&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = jf
aa:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bL
	Fn10157(m, b+2224, b+1776, 444368, 3808104)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = ad
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = fp
	if 1 < uint64(ad+-1) {
		goto ab
	}
	cH = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	cI = float64(0)
	if base.F64_gt(cH, cI)|base.F64_lt(cH, cI) == 1 {
		goto p
	}
e:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = ae
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = fw
	if 1 < uint64(ae+-1) {
		goto ac
	}
	cM = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	cN = float64(0)
	if base.F64_gt(cM, cN)|base.F64_lt(cM, cN) == 1 {
		goto q
	}
f:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ag
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = fE
	if 1 < uint64(ag+-1) {
		goto ad
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	cR = float64(0)
	if base.F64_gt(cQ, cR)|base.F64_lt(cQ, cR) == 1 {
		goto r
	}
g:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = ah
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = fL
	if 1 < uint64(ah+-1) {
		goto ae
	}
	cU = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	cV = float64(0)
	if base.F64_gt(cU, cV)|base.F64_lt(cU, cV) == 1 {
		goto s
	}
h:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = ai
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = fS
	if 1 < uint64(ai+-1) {
		goto af
	}
	cY = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	cZ = float64(0)
	if base.F64_gt(cY, cZ)|base.F64_lt(cY, cZ) == 1 {
		goto t
	}
i:
	I = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = I
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = I
	if 1 < uint64(I+-1) {
		goto ag
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	c2 = float64(0)
	if base.F64_gt(c1, c2)|base.F64_lt(c1, c2) == 1 {
		goto u
	}
j:
	al = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = al
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = f8
	if 1 < uint64(al+-1) {
		goto ah
	}
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	c4 = float64(0)
	if base.F64_gt(c3, c4)|base.F64_lt(c3, c4) == 1 {
		goto v
	}
k:
	bU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if bU == 0 {
		goto w
	}
	if bU != 7 {
		goto ai
	}
	jk = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(jk) == 0 {
		goto w
	}
ai:
	gj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = gk
	Fn10157(m, b+4336, b+1328, 444232, 3808752)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bV
	gl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = gm
	aU = 0
	jl = *(*float64)(unsafe.Add(a, uint32(l3)))
	gn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gn == 7 {
		goto aj
	}
	p = aU
ak:
	if p == 0 {
		q = aU
		goto al
	}
	d5 = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	q = d5
al:
	if q == 0 {
		goto x
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+q<<2&28)+uint32(_consts[42])))
	if int32(uint32(T)>>16) != q {
		goto x
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	aV = c + d6
	aW = T & 65535
	aX = aW << 3
	gp = int64(*(*uint8)(unsafe.Add(a, uint32(aV+aW+aX&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = gp
	jm = *(*float64)(unsafe.Add(a, uint32(aV+aX+T&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = jm
am:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = ao
	bX = 4683245533697933312
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = bX
	bY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ap
	gs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = gt
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bX
	Fn9870(m, b+4336, b+1296, b+1280, b+1264)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	aY = 0
	jn = *(*float64)(unsafe.Add(a, uint32(l3)))
	gu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gu == 7 {
		goto an
	}
	r = aY
ao:
	if r == 0 {
		s = aY
		goto ap
	}
	d9 = int32(*(*uint16)(unsafe.Add(a, uint32(c+r)+6)))
	s = d9
ap:
	if s == 0 {
		goto y
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+s<<2&28)+uint32(_consts[43])))
	if int32(uint32(U)>>16) != s {
		goto y
	}
	ea = *(*int32)(unsafe.Add(a, uint32(c+r)+12))
	aZ = c + ea
	a0 = U & 65535
	a1 = a0 << 3
	gv = int64(*(*uint8)(unsafe.Add(a, uint32(aZ+a0+a1&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = gv
	jo = *(*float64)(unsafe.Add(a, uint32(aZ+a1+U&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = jo
aq:
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bZ
	gy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = gz
	Fn9881(m, b+4336, b+1232, b+1216)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ed == 0 {
		goto ar
	}
	b1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = b1
	b2 = 4691375460112662528
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = b2
	gA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = b1
	Fn9303(m, b+2064, b+1200, b+1184, 1230706525)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = gD
	e = c + l1
	jp = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = jp
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = b3
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = gE
	Fn10157(m, b+2016, b+1168, 442360, 6217656)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = gG
	Fn10157(m, b+2000, b+1152, 442592, 6217728)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	if base.I32_wrap_i64(b4) == 4 {
		goto as
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	if b5&4294967295 != 4 {
		goto at
	}
as:
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gK
	Fn9070(m, b+1984, 6, b+1104, b+1088)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	aq = gL
au:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	if base.I32_wrap_i64(b7) == 4 {
		goto av
	}
	if aq&4294967295 != 4 {
		goto aw
	}
av:
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = gT
	Fn9070(m, b+4336, 7, b+1040, b+1024)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	gU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	jq = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	K = gU
	aK = jq
ax:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = K
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = aK
	be = 0
	jr = *(*float64)(unsafe.Add(a, uint32(l3)))
	gZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gZ == 7 {
		goto ay
	}
	j = be
az:
	if j == 0 {
		t = be
		goto aA
	}
	en = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	t = en
aA:
	if t == 0 {
		goto z
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[46])))
	if int32(uint32(V)>>16) != t {
		goto z
	}
	eo = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	bf = c + eo
	bg = V & 65535
	bh = 3
	bi = bg << (uint(bh) % 32)
	*(*float64)(unsafe.Add(a, uint32(bf+bi+V&65528)+8)) = aK
	*(*uint8)(unsafe.Add(a, uint32(bf+bg+bi&524224))) = uint8(K)
	if uint32(base.I32_wrap_i64(K)) < uint32(bh) {
		goto A
	}
	Fn10056(m, j)
	a = m.M
A:
	g4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = g5
	bj = 0
	js = *(*float64)(unsafe.Add(a, uint32(l3)))
	g6 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if g6 == 7 {
		goto aB
	}
	u = bj
aC:
	if u == 0 {
		v = bj
		goto aD
	}
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = eq
aD:
	if v == 0 {
		goto B
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[47])))
	if int32(uint32(W)>>16) != v {
		goto B
	}
	er = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	bk = c + er
	bl = W & 65535
	bm = bl << 3
	g7 = int64(*(*uint8)(unsafe.Add(a, uint32(bk+bl+bm&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = g7
	jt = *(*float64)(unsafe.Add(a, uint32(bk+bm+W&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = jt
aE:
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = b8
	ha = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = hb
	Fn10157(m, b+4336, b+960, 129200, 3809112)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = cb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	hf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = hf
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = he
	Fn9870(m, b+4336, b+944, b+928, b+912)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	if 1 < uint64(cc+-1) {
		goto aF
	}
	dd = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	de = float64(0)
	if base.F64_gt(dd, de)|base.F64_lt(dd, de) == 1 {
		goto C
	}
D:
	hu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = hv
	br = 0
	jw = *(*float64)(unsafe.Add(a, uint32(l3)))
	hw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if hw == 7 {
		goto aG
	}
	y = br
aH:
	if y == 0 {
		z = br
		goto aI
	}
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = eE
aI:
	if z == 0 {
		goto E
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[48])))
	if int32(uint32(Y)>>16) != z {
		goto E
	}
	eF = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	bs = c + eF
	bt = Y & 65535
	bu = bt << 3
	hx = int64(*(*uint8)(unsafe.Add(a, uint32(bs+bt+bu&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = hx
	jx = *(*float64)(unsafe.Add(a, uint32(bs+bu+Y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = jx
aJ:
	hA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hD
	Fn10157(m, b+4336, b+784, 132536, 3809328)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = ck
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	hH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hH
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = hG
	Fn9870(m, b+4336, b+768, b+752, b+736)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	hI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = hJ
	bv = 0
	jy = *(*float64)(unsafe.Add(a, uint32(l3)))
	hK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if hK == 7 {
		goto aK
	}
	A = bv
aL:
	if A == 0 {
		B = bv
		goto aM
	}
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = eJ
aM:
	if B == 0 {
		goto F
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[49])))
	if int32(uint32(Z)>>16) != B {
		goto F
	}
	eK = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	bw = c + eK
	bx = Z & 65535
	by = bx << 3
	hL = int64(*(*uint8)(unsafe.Add(a, uint32(bw+bx+by&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = hL
	jz = *(*float64)(unsafe.Add(a, uint32(bw+by+Z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = jz
aN:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = cl
	hO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hP
	Fn10157(m, b+4336, b+704, 127936, 3809472)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = co
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	hT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hT
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hS
	Fn9870(m, b+4336, b+688, b+672, b+656)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	hU = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = hV
	Fn10157(m, b+4336, b+640, 128088, 3809544)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = ar
	hW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = hW
	if 1 < uint64(ar+-1) {
		goto aO
	}
	dh = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	di = float64(0)
	if base.F64_gt(dh, di)|base.F64_lt(dh, di) == 1 {
		goto G
	}
l:
	dj = base.F64_convert_i32_u(l1)
	h7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = h8
	Fn10157(m, b+4336, b+544, 124488, 3809688)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = cr
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = h9
	if base.I32_wrap_i64(cr) != 72 {
		goto aP
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = 1
	jC = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	eV = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(jC))))
	dk = base.F64_convert_i32_u(eV)
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = dk
	dm = dk
aQ:
	if base.F64_eq(dm, float64(0)) != 0 {
		goto H
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = dj
	cy = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = cy
	jJ = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = jJ
	if cy != 6 {
		goto aR
	}
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iN
	Fn8778(m, b+1808, b+144)
	a = m.M
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	if 1 < uint64(cz+-1) {
		goto aS
	}
	dv = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	dw = float64(0)
	if base.F64_gt(dv, dw)|base.F64_lt(dv, dw) == 1 {
		goto I
	}
J:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cE
	i6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i9
	Fn9870(m, b+4336, b+32, b+16, b)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	ja = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = jb
K:
	fk = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if fk == 0 {
		goto aT
	}
	jc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jd
c:
	m.G0 = b + 4352
	return
a:
	return
X:
	k = base.I32_trunc_sat_f64_u(je)
	goto Y
o:
	fn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = fo
	Fn9162(m, b+4336, b+1792, 444352, 3808032)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto aa
p:
	fs = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ft
	Fn10157(m, b+2192, b+1744, 124488, 3808176)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	dG = *(*int32)(unsafe.Add(a, uint32(b)+2200))
	if dG != 72 {
		goto aU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 1
	jg = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	dH = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(jg))))
	cJ = base.F64_convert_i32_u(dH)
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = cJ
	cL = cJ
aV:
	O = base.F64_eq(cL, float64(0))
L:
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = base.F64_convert_i32_u(O)
	goto e
ab:
	if ad == 0 {
		goto e
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = fr
	dE = Fn10003(m, b+1760)
	a = m.M
	if dE == 0 {
		goto e
	}
	goto p
aW:
	if base.I32_wrap_i64(bN) != 1 {
		O = 0
		goto L
	}
	O = base.B2i32(base.I32_trunc_sat_f64_u(cK) == 0)
	goto L
aU:
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = fv
	Fn9872(m, b+2176, b+1728)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	cK = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	if bN != 1 {
		goto aW
	}
	cL = cK
	goto aV
q:
	fz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = fA
	Fn10157(m, b+4336, b+1696, 132536, 3808248)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = af
	fB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = fB
	if 1 < uint64(af+-1) {
		goto aX
	}
	cO = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	cP = float64(0)
	P = base.F64_gt(cO, cP) | base.F64_lt(cO, cP) ^ 1
M:
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = base.F64_convert_i32_u(P)
	goto f
ac:
	if ae == 0 {
		goto f
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = fy
	dJ = Fn10003(m, b+1712)
	a = m.M
	if dJ == 0 {
		goto f
	}
	goto q
aX:
	if base.B2i32(af == 0) != 0 {
		P = 1
		goto M
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = fD
	dL = Fn10003(m, b+1680)
	a = m.M
	P = base.B2i32(dL == 0)
	goto M
r:
	fH = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = fI
	Fn10157(m, b+2160, b+1648, 127936, 3808320)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	if 1 < uint64(bO+-1) {
		goto aY
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	cT = float64(0)
	Q = base.F64_gt(cS, cT) | base.F64_lt(cS, cT) ^ 1
N:
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = base.F64_convert_i32_u(Q)
	goto g
ad:
	if ag == 0 {
		goto g
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = fG
	dM = Fn10003(m, b+1664)
	a = m.M
	if dM == 0 {
		goto g
	}
	goto r
aY:
	if base.B2i32(bO == 0) != 0 {
		Q = 1
		goto N
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fK
	dO = Fn10003(m, b+1632)
	a = m.M
	Q = base.B2i32(dO == 0)
	goto N
s:
	fO = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = fP
	Fn10157(m, b+2144, b+1600, 128088, 3808392)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	if 1 < uint64(bP+-1) {
		goto aZ
	}
	cW = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	cX = float64(0)
	R = base.F64_gt(cW, cX) | base.F64_lt(cW, cX) ^ 1
O:
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_u(R)
	goto h
ae:
	if ah == 0 {
		goto h
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fN
	dP = Fn10003(m, b+1616)
	a = m.M
	if dP == 0 {
		goto h
	}
	goto s
aZ:
	if base.B2i32(bP == 0) != 0 {
		R = 1
		goto O
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = fR
	dR = Fn10003(m, b+1584)
	a = m.M
	R = base.B2i32(dR == 0)
	goto O
t:
	fV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fW
	Fn10157(m, b+2128, b+1552, 129200, 3808464)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fY
	Fn10157(m, b+2112, b+1536, 97528, 3808536)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = f0
	dV = Fn10129(m, b+1520, 102592, 25)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 2
	if dV != 0 {
		goto a0
	}
	c0 = float64(1)
a1:
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = c0
	goto i
af:
	if ai == 0 {
		goto i
	}
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fU
	dS = Fn10003(m, b+1568)
	a = m.M
	if dS == 0 {
		goto i
	}
	goto t
a0:
	c0 = float64(0)
	goto a1
u:
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = base.F64_convert_i32_u(l1)
	aP = c + l1
	bR = int64(*(*uint8)(unsafe.Add(a, uint32(aP)+16)))
	jh = *(*float64)(unsafe.Add(a, uint32(aP)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = jh
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bR
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = f3
	Fn10157(m, b+4336, b+1488, 442616, 3808608)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = ak
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aj
	f4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = f7
	Fn9876(m, b+2240, b+1472, b+1456, b+1440, b+1424)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	goto j
ag:
	if I == 0 {
		goto j
	}
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = f2
	dW = Fn10003(m, b+1504)
	a = m.M
	if dW == 0 {
		goto j
	}
	goto u
v:
	gb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = gc
	aQ = 0
	ji = *(*float64)(unsafe.Add(a, uint32(l3)))
	gd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if gd == 7 {
		goto a2
	}
	n = aQ
a3:
	if n == 0 {
		o = aQ
		goto a4
	}
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+n)+6)))
	o = d0
a4:
	if o == 0 {
		goto P
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+o<<2&28)+uint32(_consts[50])))
	if int32(uint32(S)>>16) != o {
		goto P
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(c+n)+12))
	aR = c + d1
	aS = S & 65535
	aT = aS << 3
	ge = int64(*(*uint8)(unsafe.Add(a, uint32(aR+aS+aT&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ge
	jj = *(*float64)(unsafe.Add(a, uint32(aR+aT+S&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = jj
a5:
	am = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = am
	bS = 4630826316843712512
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = bS
	bT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = an
	gh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = gi
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bS
	Fn9870(m, b+4336, b+1376, b+1360, b+1344)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	goto k
ah:
	if al == 0 {
		goto k
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ga
	dZ = Fn10003(m, b+1408)
	a = m.M
	if dZ == 0 {
		goto k
	}
	goto v
a2:
	n = base.I32_trunc_sat_f64_u(ji)
	goto a3
P:
	gf = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = gg
	Fn9162(m, b+4336, b+1392, 444056, 3808680)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	goto a5
ar:
	Fn10017(m, 42, 96824)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn10017(m, 42, 96968)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	p = base.I32_trunc_sat_f64_u(jl)
	goto ak
x:
	gq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = gr
	Fn9162(m, b+4336, b+1312, 444072, 3808824)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	goto am
an:
	r = base.I32_trunc_sat_f64_u(jn)
	goto ao
y:
	gw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = gx
	Fn9162(m, b+4336, b+1248, 444040, 3808896)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	goto aq
at:
	if b4 == 1 {
		a2 = b + 2048
		goto a6
	}
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gN
	Fn9067(m, b+4336, b+1136)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	a2 = b + 4336
a6:
	f = *(*float64)(unsafe.Add(a, uint32(a2)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto a7
	}
	a4 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
a8:
	if b5 == 1 {
		a5 = b + 2000
		goto a9
	}
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gP
	Fn9067(m, b+4320, b+1120)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	a5 = b + 4320
a9:
	g = *(*float64)(unsafe.Add(a, uint32(a5)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto ba
	}
	a7 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
bb:
	b6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = b6
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_s(a7 & a4)
	aq = b6
	goto au
a7:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		a3 = 0
		goto bc
	}
	c5 = float64(4.294967296e+09)
	aG = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), c5)), f)
	if base.F64_lt(aG, float64(0)) != 0 {
		goto bd
	}
	c6 = aG
be:
	a3 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c6))
bc:
	a4 = a3
	goto a8
bd:
	c6 = base.F64_add(aG, c5)
	goto be
ba:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		a6 = 0
		goto bf
	}
	c7 = float64(4.294967296e+09)
	aH = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), c7)), g)
	if base.F64_lt(aH, float64(0)) != 0 {
		goto bg
	}
	c8 = aH
bh:
	a6 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c8))
bf:
	a7 = a6
	goto bb
bg:
	c8 = base.F64_add(aH, c7)
	goto bh
aw:
	if b7 == 1 {
		a8 = b + 2064
		goto bi
	}
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = gW
	Fn9067(m, b+4336, b+1072)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	a8 = b + 4336
bi:
	h = *(*float64)(unsafe.Add(a, uint32(a8)))
	if base.F64_lt(base.F64_abs(h), float64(9.223372036854776e+18)) == 0 {
		goto bj
	}
	ba = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
bk:
	if aq == 1 {
		bb = b + 1984
		goto bl
	}
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = gY
	Fn9067(m, b+4320, b+1056)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	bb = b + 4320
bl:
	i = *(*float64)(unsafe.Add(a, uint32(bb)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto bm
	}
	bd = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
bn:
	K = 1
	aK = base.F64_convert_i32_s(bd | ba)
	goto ax
bj:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		a9 = 0
		goto bo
	}
	c9 = float64(4.294967296e+09)
	aI = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), c9)), h)
	if base.F64_lt(aI, float64(0)) != 0 {
		goto bp
	}
	da = aI
bq:
	a9 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(da))
bo:
	ba = a9
	goto bk
bp:
	da = base.F64_add(aI, c9)
	goto bq
bm:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		bc = 0
		goto br
	}
	db = float64(4.294967296e+09)
	aJ = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), db)), i)
	if base.F64_lt(aJ, float64(0)) != 0 {
		goto bs
	}
	dc = aJ
bt:
	bc = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dc))
br:
	bd = bc
	goto bn
bs:
	dc = base.F64_add(aJ, db)
	goto bt
ay:
	j = base.I32_trunc_sat_f64_u(jr)
	goto az
z:
	g0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = g3
	Fn9166(m, b+4336, b+1008, 444232, b+992, 3808968, 1)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	goto A
aB:
	u = base.I32_trunc_sat_f64_u(js)
	goto aC
B:
	g8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = g9
	Fn9162(m, b+4336, b+976, 443768, 3809040)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	goto aE
C:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	if 1 < uint64(cd+-1) {
		goto bu
	}
	df = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	dg = float64(0)
	if base.F64_gt(df, dg)|base.F64_lt(df, dg) == 1 {
		goto Q
	}
m:
	eB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if eB == 0 {
		goto bv
	}
	hs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ht
	goto c
aF:
	if cc == 0 {
		goto D
	}
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hh
	ev = Fn10003(m, b+896)
	a = m.M
	if ev == 0 {
		goto D
	}
	goto C
Q:
	hk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = hl
	bn = 0
	ju = *(*float64)(unsafe.Add(a, uint32(l3)))
	hm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if hm == 7 {
		goto bw
	}
	w = bn
bx:
	if w == 0 {
		x = bn
		goto by
	}
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = ex
by:
	if x == 0 {
		goto R
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[51])))
	if int32(uint32(X)>>16) != x {
		goto R
	}
	ey = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	bo = c + ey
	bp = X & 65535
	bq = bp << 3
	hn = int64(*(*uint8)(unsafe.Add(a, uint32(bo+bp+bq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = hn
	jv = *(*float64)(unsafe.Add(a, uint32(bo+bq+X&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = jv
bz:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = cf
	cg = 4630967054332067840
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = cg
	ch = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ce
	hq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	hr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hr
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hq
	Fn9870(m, b+4336, b+848, b+832, b+816)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	goto m
bu:
	if cd == 0 {
		goto m
	}
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hj
	ew = Fn10003(m, b+880)
	a = m.M
	if ew == 0 {
		goto m
	}
	goto Q
bw:
	w = base.I32_trunc_sat_f64_u(ju)
	goto bx
R:
	ho = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hp
	Fn9162(m, b+4336, b+864, 444056, 3809184)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	goto bz
bv:
	ci = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ci
	*(*int64)(unsafe.Add(a, uint32(l0))) = ci
	goto c
aG:
	y = base.I32_trunc_sat_f64_u(jw)
	goto aH
E:
	hy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hz
	Fn9162(m, b+4336, b+800, 443768, 3809256)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto aJ
aK:
	A = base.I32_trunc_sat_f64_u(jy)
	goto aL
F:
	hM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hN
	Fn9162(m, b+4336, b+720, 443768, 3809400)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	goto aN
G:
	hZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = h0
	bz = 0
	jA = *(*float64)(unsafe.Add(a, uint32(l3)))
	h1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if h1 == 7 {
		goto bA
	}
	C = bz
bB:
	if C == 0 {
		D = bz
		goto bC
	}
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+C)+6)))
	D = eQ
bC:
	if D == 0 {
		goto S
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[52])))
	if int32(uint32(aa)>>16) != D {
		goto S
	}
	eR = *(*int32)(unsafe.Add(a, uint32(c+C)+12))
	bA = c + eR
	bB = aa & 65535
	bC = bB << 3
	h2 = int64(*(*uint8)(unsafe.Add(a, uint32(bA+bB+bC&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = h2
	jB = *(*float64)(unsafe.Add(a, uint32(bA+bC+aa&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = jB
bD:
	as = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = as
	cp = 4687716422854377472
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = cp
	cq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = at
	h5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = h6
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cp
	Fn9870(m, b+4336, b+592, b+576, b+560)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	goto l
aO:
	if ar == 0 {
		goto l
	}
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hY
	eP = Fn10003(m, b+624)
	a = m.M
	if eP == 0 {
		goto l
	}
	goto G
bA:
	C = base.I32_trunc_sat_f64_u(jA)
	goto bB
S:
	h3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = h4
	Fn9162(m, b+4336, b+608, 241168, 3809616)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	goto bD
H:
	bD = 0
	jD = *(*float64)(unsafe.Add(a, uint32(l3)))
	id = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if id == 7 {
		goto bE
	}
	E = bD
bF:
	if E == 0 {
		F = bD
		goto bG
	}
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(c+E)+6)))
	F = eX
bG:
	if F == 0 {
		goto T
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+F<<2&28)+uint32(_consts[53])))
	if int32(uint32(ab)>>16) != F {
		goto T
	}
	eY = *(*int32)(unsafe.Add(a, uint32(c+E)+12))
	bE = c + eY
	bF = ab & 65535
	bG = bF << 3
	ie = int64(*(*uint8)(unsafe.Add(a, uint32(bE+bF+bG&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = ie
	jE = *(*float64)(unsafe.Add(a, uint32(bE+bG+ab&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = jE
bH:
	av = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = av
	ii = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = ii
	if 1 < uint64(av+-1) {
		goto bI
	}
	dn = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	do = float64(0)
	if base.F64_gt(dn, do)|base.F64_lt(dn, do) != 1 {
		goto b
	}
bJ:
	bH = 0
	jF = *(*float64)(unsafe.Add(a, uint32(l3)))
	il = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if il == 7 {
		goto bK
	}
	G = bH
bL:
	if G == 0 {
		H = bH
		goto bM
	}
	e1 = int32(*(*uint16)(unsafe.Add(a, uint32(c+G)+6)))
	H = e1
bM:
	if H == 0 {
		goto U
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+H<<2&28)+uint32(_consts[54])))
	if int32(uint32(ac)>>16) != H {
		goto U
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(c+G)+12))
	bI = c + e2
	bJ = ac & 65535
	bK = bJ << 3
	im = int64(*(*uint8)(unsafe.Add(a, uint32(bI+bJ+bK&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = im
	jG = *(*float64)(unsafe.Add(a, uint32(bI+bK+ac&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = jG
bN:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aw
	Fn10157(m, b+4336, b+464, 444384, 3809904)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = az
	cs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = cs
	ct = 4662254757212061696
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = ct
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = iq
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ay
	ir = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = is
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ct
	Fn9876(m, b+1872, b+448, b+432, b+416, b+400)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	if 1 < uint64(cu+-1) {
		goto bO
	}
	dp = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	dq = float64(0)
	if base.F64_gt(dp, dq)|base.F64_lt(dp, dq) == 1 {
		goto b
	}
V:
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = dj
	cv = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	jH = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = jH
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cv
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = iv
	Fn10157(m, b+4336, b+368, 442616, 3809976)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = aB
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aA
	iw = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = iz
	Fn9876(m, b+1840, b+352, b+336, b+320, b+304)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	if 1 < uint64(cw+-1) {
		goto bP
	}
	dr = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	ds = float64(0)
	if base.F64_gt(dr, ds)|base.F64_lt(dr, ds) == 1 {
		goto W
	}
d:
	fd = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if fd == 0 {
		goto bQ
	}
	iK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iL
	goto c
bR:
	if base.I32_wrap_i64(au) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(dl) != 0 {
		goto b
	}
	goto H
aP:
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ib
	Fn9872(m, b+4336, b+528)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = au
	ic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = ic
	dl = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	if au != 1 {
		goto bR
	}
	dm = dl
	goto aQ
bE:
	E = base.I32_trunc_sat_f64_u(jD)
	goto bF
T:
	ig = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ih
	Fn9162(m, b+4336, b+512, 443848, 3809760)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	goto bH
bI:
	if av == 0 {
		goto b
	}
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ik
	e0 = Fn10003(m, b+496)
	a = m.M
	if e0 == 0 {
		goto b
	}
	goto bJ
bK:
	G = base.I32_trunc_sat_f64_u(jF)
	goto bL
U:
	in = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = in
	io = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = io
	Fn9162(m, b+4336, b+480, 443848, 3809832)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	goto bN
bO:
	if cu == 0 {
		goto V
	}
	it = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = iu
	e6 = Fn10003(m, b+384)
	a = m.M
	if e6 != 0 {
		goto b
	}
	goto V
W:
	iC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = iD
	Fn10157(m, b+4336, b+272, 207456, 3810048)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = aC
	iE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = iE
	if aC == 0 {
		goto b
	}
	if aC != 7 {
		goto bS
	}
	jI = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.I32_trunc_sat_f64_u(jI) == 0 {
		goto b
	}
bS:
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = iG
	Fn10157(m, b+4336, b+256, 244688, 3810120)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aD
	iH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = iH
	if 1 < uint64(aD+-1) {
		goto bT
	}
	dt = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	du = float64(0)
	if base.F64_gt(dt, du)|base.F64_lt(dt, du) != 1 {
		goto b
	}
	goto d
bP:
	if cw == 0 {
		goto d
	}
	iA = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = iB
	e9 = Fn10003(m, b+288)
	a = m.M
	if e9 == 0 {
		goto d
	}
	goto W
bT:
	if aD == 0 {
		goto b
	}
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = iJ
	fc = Fn10003(m, b+240)
	a = m.M
	if fc == 0 {
		goto b
	}
	goto d
bQ:
	cx = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cx
	*(*int64)(unsafe.Add(a, uint32(l0))) = cx
	goto c
aR:
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cC
	Fn10157(m, b+2048, b+224, 96720, 6217800)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i5
	Fn9876(m, b+2208, b+208, b+192, b+176, b+160)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	goto K
I:
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cA
	Fn10157(m, b+4336, b+112, 96720, 3810192)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = aE
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iR
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aE
	iS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iV
	Fn9876(m, b+4336, b+96, b+80, b+64, b+48)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	iW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = iX
	goto K
aS:
	if cz == 0 {
		goto J
	}
	iO = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iP
	fe = Fn10003(m, b+128)
	a = m.M
	if fe == 0 {
		goto J
	}
	goto I
aT:
	cG = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cG
	*(*int64)(unsafe.Add(a, uint32(l0))) = cG
	goto c
}
func Fn6986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var cY, b, cZ, c0, g, ak, f, c, c1, O, c2, c3, c4, al, c5, c6 int32
	var am, c7, c8, an, c9, da, ao, db, dc, dd, l, h, de, df, dg, dh int32
	var di, dj, dk, dl, dm, dn, do, dp, n, dq, ap, dr, ds, dt, du, o int32
	var dv, aq, dw, dx, p, q, ar, as, dy, at, r, dz, au, dA, av, dB int32
	var dC, dD, dE, dF, dG, dH, aw, ax, dI, P, dJ, s, t, dK, ay, dL int32
	var dM, az, dN, dO, dP, dQ, dR, dS, aA, u, dT, aB, aC, dU, dV, dW int32
	var dX, dY, dZ, d0, aD, v, d1, aE, aF, d2, d3, d4, aG, w, d5, aH int32
	var d6, d7, d8, d9, ea, eb, ec, aI, ed, ee, ef, eg, eh, Q, aJ, aK int32
	var ei, aL, ej, x, y, ek, aM, R, el, aN, em, en, eo, ep, eq, er int32
	var es, et, eu, ev, z, A, aO, ew, ex, B, C, aP, ey, D, ez, aQ int32
	var eA, eB, eC, eD, eE, E, eF, aR, eG, eH, F, G, aS, eI, e, eJ int32
	var d, aT, aU, aV, aW, eK, eL, aX, eM, eN, eO, aY, aZ, eP, eQ, eR int64
	var eS, eT, eU, a0, H, eV, a1, eW, S, eX, a2, a3, a4, eY, eZ, e0 int64
	var e1, e2, e3, a5, e4, e5, e6, e7, e8, e9, T, fa, a6, fb, fc, a7 int64
	var a8, fd, fe, a9, ba, ff, fg, bb, bc, fh, fi, bd, be, fj, fk, bf int64
	var bg, fl, fm, bh, bi, fn, fo, bj, bk, fp, fq, bl, bm, fr, fs, bn int64
	var bo, ft, fu, bp, bq, U, br, bs, bt, bu, bv, bw, fv, fw, fx, fy int64
	var fz, fA, fB, fC, fD, bx, fE, fF, by, bz, fG, fH, fI, fJ, V, fK int64
	var fL, bA, fM, fN, fO, bB, fP, fQ, fR, fS, fT, fU, bC, fV, fW, bD int64
	var bE, fX, fY, fZ, bF, bG, bH, f0, f1, bI, f2, f3, f4, f5, bJ, bK int64
	var f6, W, bL, bM, bN, bO, f7, f8, f9, ga, gb, gc, X, gd, ge, gf int64
	var gg, gh, gi, gj, bP, bQ, bR, bS, bT, gk, gl, gm, gn, gp, gq, bU int64
	var bV, gr, gs, gt, gu, gv, gw, gx, gy, bW, gz, gA, gB, gC, gD, bX int64
	var gE, gF, gG, gH, gI, bY, bZ, b0, gJ, gK, gL, gM, gN, gO, b1, I int64
	var b2, gP, gQ, b3, b4, b5, b6, gR, gS, gT, gU, gV, gW, gX, gY, gZ int64
	var g0, b7, b8, g1, g2, b9, ca, g3, g4, cb, cc, g5, g6, cd, J, ce int64
	var g7, g8, cf, cg, ch, ci, g9, ha, Y, hb, cj, hc, hd, ck, he, hf int64
	var hg, cl, hh, hi, hj, hk, Z, hl, cm, cn, aa, hm, hn, ho, hp, hq int64
	var hr, hs, ht, co, hu, hv, cp, cq, hw, hx, cr, cs, hy, hz, hA, hB int64
	var hC, hD, ab, ac, ct, cu, cv, hE, hF, hG, hH, hI, hJ, hK, cw, hL int64
	var hM, hN, hO, hP, cx, hQ, hR, hS, ad, cy, cz, hT, hU, hV, hW, hX int64
	var hY, hZ, h0, h1, cA, h2, h3, cB, cC, h4, h5, h6, h7, ae, h8, h9 int64
	var cD, ia, ib, ic, id, ie int64
	var ig, ih, ii, cE, cF, ij, ik, il, cG, im, in, io, ip, iq, cH, ir float64
	var af, j, cI, cJ, cK, is, it, iu, cL, iv, k, iw, ix, iy, iz, K float64
	var iA, ag, iB, iC, iD, cM, iE, ah, iF, cN, iG, iH, iI, iJ, ai, iK float64
	var iL, cO, cP, cQ, L, cR, iM, cS, iN, iO, iP, aj, cT, iQ, N, i float64
	var iR, cU, cV, iS, iT, cW, iU, iV, iW, cX, iX float64
	_, _ = de, df
	cY = m.G0
	b = cY - 5008
	m.G0 = b
	if 33030144 <= uint32(b+2944) {
		goto l
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cZ-(b+2944)) < 131073 {
		goto l
	}
	Fn8678(m, b+2944)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
l:
	d = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = d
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
	g = *(*int32)(unsafe.Add(a, _consts[5]))
	ak = 3
	f = Fn10114(m, l1, ak)
	a = m.M
	c = g + f
	ig = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = ig
	aT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aT)
	if uint32(base.I32_wrap_i64(aT)) < uint32(ak) {
		goto K
	}
	Fn10056(m, f)
	a = m.M
K:
	ih = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ih
	aU = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(aU)
	if uint32(base.I32_wrap_i64(aU)) < 3 {
		goto L
	}
	Fn10056(m, f)
	a = m.M
L:
	ii = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = ii
	aV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(aV)
	if uint32(base.I32_wrap_i64(aV)) < 3 {
		goto M
	}
	Fn10056(m, f)
	a = m.M
M:
	aW = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(aW+-1) {
		goto N
	}
	cE = *(*float64)(unsafe.Add(a, uint32(l6)))
	cF = float64(0)
	O = base.F64_gt(cE, cF) | base.F64_lt(cE, cF) ^ 1
m:
	aX = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	ij = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = ij
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2928)) = base.F64_convert_i32_u(O)
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = aX
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = eM
	Fn9067(m, b+2912, b+1968)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = eO
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+2920))
	if c3 != 4 {
		goto O
	}
	aY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = aY
	aZ = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aY
	Fn9085(m, b+2864, b+1952)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	al = base.B2i32(eP == 1)
P:
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	if eQ != 1 {
		goto n
	}
	if al == 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = 1
	ik = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	il = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	cG = base.F64_add(ik, il)
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = cG
	c5 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(c5)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = cG
o:
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = H
	eV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = eV
	if H == 0 {
		goto p
	}
	in = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	am = base.I32_trunc_sat_f64_u(in)
	if H != 7 {
		goto Q
	}
	if am == 0 {
		goto p
	}
Q:
	a1 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	io = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = io
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = a1
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = eW
	Fn9067(m, b+2896, b+1904)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = S
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = eX
	if base.I32_wrap_i64(S) != 4 {
		goto R
	}
	a2 = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = a2
	a3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = a3
	Fn9085(m, b+4992, b+1888)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = a4
	eY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = eY
	an = base.B2i32(a4 == 1)
S:
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	if eZ != 1 {
		goto q
	}
	if an == 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 1
	ip = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	iq = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	cH = base.F64_add(ip, iq)
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = cH
	c9 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(c9)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = cH
r:
	if base.I32_wrap_i64(H) != 195 {
		goto d
	}
	if S != 1 {
		goto d
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	if base.F64_ge(af, float64(0)) == 0 {
		goto d
	}
	ao = g + am
	db = *(*int32)(unsafe.Add(a, uint32(ao)))
	if base.F64_lt(af, base.F64_convert_i32_s(db)) == 0 {
		goto d
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(ao+base.I32_trunc_sat_f64_u(af))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = base.F64_convert_i32_u(dc)
T:
	T = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = T
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = fa
	j = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	if T != 1 {
		goto U
	}
	if base.F64_eq(j, float64(110)) != 0 {
		goto s
	}
	if base.F64_eq(j, float64(114)) != 0 {
		goto t
	}
	if base.F64_eq(j, float64(120)) != 0 {
		goto u
	}
	if base.F64_ne(j, float64(117)) != 0 {
		goto g
	}
V:
	cW = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if ad&127 != 67 {
		goto W
	}
	D = -32
X:
	ez = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[57])))
	if ez != base.I32_trunc_sat_f64_u(cW) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[58]))) = 0
Y:
	aQ = D + 4
	if aQ != 0 {
		D = aQ
		goto X
	}
W:
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = cW
	cy = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = cy
	iU = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = iU
	cz = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = cz
	iV = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = iV
	eA = *(*int32)(unsafe.Add(a, uint32(c)))
	hT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hV
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ad
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hW
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = hU
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h1
	Fn6988(m, b+2752, eA, b+352, b+336, b+320, b+304, b+288, b+272)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	if cA == 0 {
		goto Z
	}
	if cA != 7 {
		goto v
	}
	iW = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	if base.I32_trunc_sat_f64_u(iW) != 0 {
		goto v
	}
Z:
	Fn10017(m, 42, 96968)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
N:
	if base.B2i32(aW == 0) != 0 {
		O = 1
		goto m
	}
	eK = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = eL
	c1 = Fn10003(m, b+1984)
	a = m.M
	O = base.B2i32(c1 == 0)
	goto m
O:
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = 4607182418800017408
	al = 1
	goto P
n:
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = eU
	Fn9558(m, b+2848, b+1936, b+1920)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	im = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(a0)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = im
	if uint32(base.I32_wrap_i64(a0)) < 3 {
		goto o
	}
	Fn10056(m, f)
	a = m.M
	goto o
b:
	id = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ie
	Fn6989(m, l0, f, b)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	m.G0 = b + 5008
	return
w:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 4631952216750555136
	bW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = bW
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	if gz != bW {
		goto aa
	}
	iI = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	if base.F64_ge(iI, float64(48)) != 0 {
		goto x
	}
h:
	ex = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	B = Fn10049(m, ex, 72)
	a = m.M
	C = g + B
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = B + 16
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = aP
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = hP
	Fn10109(m, B, aP, b+384)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(B)
	cx = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cx
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = hQ
	Fn9495(m, b+4992, b+368)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	hR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = hS
	e = b + 2912
	goto b
i:
	gg = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = gj
	Fn10157(m, b+4992, b+1280, 126000, 3059808)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = bQ
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	bR = base.I64_extend_i32_u(aA)
	ah = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if bR&127 != 67 {
		goto ab
	}
	u = -32
ac:
	dT = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[57])))
	if dT != base.I32_trunc_sat_f64_u(ah) {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[58]))) = 0
ad:
	aB = u + 4
	if aB != 0 {
		u = aB
		goto ac
	}
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bR & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = ah
	aC = aA & 255
	if aC != 4 {
		goto ae
	}
	bS = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bS
	bT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bT
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = gl
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bT
	Fn9070(m, b+4992, 1, b+1248, b+1232)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	gm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = gn
af:
	bU = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bU
	iG = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = iG
	bV = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = bV
	iH = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = iH
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = gw
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bU
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = gx
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = bV
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = gy
	Fn9933(m, b+4992, b+1216, b+1200, b+1184, b+1168, b+1152)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	goto w
y:
	Fn10017(m, 42, 96968)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn10017(m, 42, 97192)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = 4607182418800017408
	an = 1
	goto S
q:
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = e3
	Fn9558(m, b+2816, b+1872, b+1856)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	ir = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(a5)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = ir
	if uint32(base.I32_wrap_i64(a5)) < 3 {
		goto r
	}
	Fn10056(m, f)
	a = m.M
	goto r
d:
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = e7
	Fn9869(m, b+4992, b+1840, b+1824)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = e9
	goto T
z:
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = 0
	e = b + 2256
	goto b
ag:
	if bq == 0 {
		goto i
	}
	ge = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = gf
	dP = Fn10003(m, b+1296)
	a = m.M
	if dP == 0 {
		goto i
	}
	goto z
c:
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = 0
	e = b + 2272
	goto b
j:
	bK = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	iB = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = iB
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bK
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = f6
	Fn9067(m, b+4992, b+1488)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = W
	bL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = W
	if base.I32_wrap_i64(W) != 4 {
		goto ah
	}
	bM = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = bM
	bN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bN
	Fn9085(m, b+4992, b+1472)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bO
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = f7
	az = base.B2i32(bO == 1)
ai:
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	if f8 != 1 {
		goto A
	}
	if az == 0 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = 1
	iC = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	iD = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	cM = base.F64_add(iC, iD)
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = cM
	dN = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(dN)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = cM
	goto c
B:
	bJ = base.I64_extend_i32_u(s)
	ag = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if bJ&127 != 67 {
		goto aj
	}
	t = -32
ak:
	dK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[57])))
	if dK != base.I32_trunc_sat_f64_u(ag) {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[58]))) = 0
al:
	ay = t + 4
	if ay != 0 {
		t = ay
		goto ak
	}
aj:
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = bJ & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = ag
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(s)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ag
	if uint32(s&255) < 3 {
		goto j
	}
	Fn10056(m, f)
	a = m.M
	goto j
k:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	s = dJ
	goto B
am:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	bB = base.I64_extend_i32_u(at)
	k = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if bB&127 != 67 {
		goto an
	}
	r = -32
ao:
	dz = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[57])))
	if dz != base.I32_trunc_sat_f64_u(k) {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[58]))) = 0
ap:
	au = r + 4
	if au != 0 {
		r = au
		goto ao
	}
an:
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = bB & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = k
	dA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dA != 195 {
		goto e
	}
	if at&255 != 1 {
		goto e
	}
	if base.F64_ge(k, float64(0)) == 0 {
		goto e
	}
	iw = *(*float64)(unsafe.Add(a, uint32(l2)))
	av = g + base.I32_trunc_sat_f64_u(iw)
	dB = *(*int32)(unsafe.Add(a, uint32(av)))
	if base.F64_lt(k, base.F64_convert_i32_s(dB)) == 0 {
		goto e
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(av+base.I32_trunc_sat_f64_u(k))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = base.F64_convert_i32_u(dC)
aq:
	bC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bC
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = fW
	bD = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bC
	dE = Fn10154(m, b+1616, b+1600)
	a = m.M
	if dE == 0 {
		goto k
	}
	bE = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	ix = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = ix
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bE
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = fX
	Fn9067(m, b+2880, b+1584)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = fZ
	dG = *(*int32)(unsafe.Add(a, uint32(b)+2888))
	if dG != 4 {
		goto ar
	}
	bF = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = bF
	bG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bG
	Fn9085(m, b+4992, b+1568)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bH
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = f0
	aw = base.B2i32(bH == 1)
as:
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	if f1 != 1 {
		goto C
	}
	if aw == 0 {
		goto C
	}
	bI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = bI
	iy = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	iz = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	K = base.F64_add(iy, iz)
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = K
	ax = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ax)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = bI
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = K
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(ax)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = K
	goto j
at:
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = 4683394517523496960
	e = b + 2336
	goto b
au:
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = 4683393967767683072
	e = b + 2352
	goto b
av:
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = 4683393418011869184
	e = b + 2368
	goto b
aw:
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = 4683392868256055296
	e = b + 2384
	goto b
u:
	cK = *(*float64)(unsafe.Add(a, uint32(c)+8))
	U = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if U&127 != 67 {
		goto ax
	}
	n = -32
ay:
	dq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[57])))
	if dq != base.I32_trunc_sat_f64_u(cK) {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[58]))) = 0
az:
	ap = n + 4
	if ap != 0 {
		n = ap
		goto ay
	}
ax:
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = cK
	br = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = br
	is = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = is
	bs = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bs
	bt = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = bt
	bu = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bu
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = bv
	bw = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	it = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = it
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = bw
	dr = *(*int32)(unsafe.Add(a, uint32(c)))
	fv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = U
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fx
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = br
	fy = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fy
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bw
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fz
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bv
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fD
	Fn6987(m, b+2784, dr, b+192, b+176, b+160, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	if bx == 0 {
		goto y
	}
	if bx != 7 {
		goto aA
	}
	iu = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	if base.I32_trunc_sat_f64_u(iu) == 0 {
		goto y
	}
aA:
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fF
	Fn10157(m, b+4992, b+64, 125304, 3059520)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = by
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fH
	Fn10157(m, b+4992, b+48, 125312, 3059592)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = fJ
	cL = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = cL
	V = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(V)
	if uint32(base.I32_wrap_i64(V)) < 3 {
		goto aB
	}
	Fn10056(m, f)
	a = m.M
aB:
	if V&-129 != 67 {
		goto aC
	}
	o = -32
aD:
	dv = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[57])))
	if dv != base.I32_trunc_sat_f64_u(cL) {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[58]))) = 0
aE:
	aq = o + 4
	if aq != 0 {
		o = aq
		goto aD
	}
aC:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+2808))
	if dw != 7 {
		goto D
	}
	iv = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	if base.I32_trunc_sat_f64_u(iv) != 0 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = 0
	e = b + 2912
	goto b
t:
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = 4683392318500241408
	e = b + 2464
	goto b
s:
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = 4681420894151639040
	e = b + 2480
	goto b
g:
	a6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = a6
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = fc
	a7 = 4637863191261478912
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = a6
	dg = Fn10154(m, b+1808, b+1792)
	a = m.M
	if dg != 0 {
		goto aw
	}
	a8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = a8
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = fe
	a9 = 4636596553866280960
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = a8
	dh = Fn10154(m, b+1776, b+1760)
	a = m.M
	if dh != 0 {
		goto av
	}
	ba = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = ba
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = fg
	bb = 4638003928749834240
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = ba
	di = Fn10154(m, b+1744, b+1728)
	a = m.M
	if di != 0 {
		goto au
	}
	bc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bc
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = fi
	bd = 4636878028842991616
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bc
	dj = Fn10154(m, b+1712, b+1696)
	a = m.M
	if dj != 0 {
		goto at
	}
	be = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = be
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = fk
	bf = 4623507967449235456
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = be
	dk = Fn10154(m, b+1680, b+1664)
	a = m.M
	if dk != 0 {
		goto am
	}
	bg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bg
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = fm
	bh = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bg
	dl = Fn10154(m, b+1520, b+1504)
	a = m.M
	if dl != 0 {
		goto k
	}
	bi = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bi
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = fo
	bj = 4665751204188389376
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bi
	dm = Fn10154(m, b+1424, b+1408)
	a = m.M
	if dm != 0 {
		goto c
	}
	bk = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bk
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fq
	bl = 4665751753944203264
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bk
	dn = Fn10154(m, b+1392, b+1376)
	a = m.M
	if dn != 0 {
		goto c
	}
	bm = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bm
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fs
	bn = 4633078116657397760
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bm
	do = Fn10154(m, b+1360, b+1344)
	a = m.M
	if do != 0 {
		goto aF
	}
	bo = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bo
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fu
	bp = 4633218854145753088
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = bo
	dp = Fn10154(m, b+1328, b+1312)
	a = m.M
	if dp == 0 {
		goto w
	}
aF:
	bq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(bq+-1) {
		goto ag
	}
	cI = *(*float64)(unsafe.Add(a, uint32(l6)))
	cJ = float64(0)
	if base.F64_gt(cI, cJ)|base.F64_lt(cI, cJ) == 1 {
		goto z
	}
	goto i
U:
	l = base.I32_trunc_sat_f64_u(j)
	h = base.I32_wrap_i64(T)
	de = base.B2i32(h != 1)
	if h != 1 {
		goto aG
	}
	if l == 110 {
		goto s
	}
aG:
	if h != 1 {
		goto aH
	}
	if l == 114 {
		goto t
	}
aH:
	df = base.B2i32(h != 1)
	if h != 1 {
		goto aI
	}
	if l == 120 {
		goto u
	}
aI:
	if h != 1 {
		goto g
	}
	if l == 117 {
		goto V
	}
	goto g
D:
	dx = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	p = Fn10049(m, dx, 72)
	a = m.M
	q = g + p
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 2
	ar = 16
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = p + ar
	as = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fL
	Fn10109(m, p, as, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = base.F64_convert_i32_u(p)
	bA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bA
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fM
	Fn9495(m, b+4992, b+ar)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = fO
	e = b + 2912
	goto b
e:
	fP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = fS
	Fn9869(m, b+4992, b+1648, b+1632)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	fT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = fU
	goto aq
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = 4607182418800017408
	aw = 1
	goto as
C:
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = f5
	Fn9558(m, b+2736, b+1552, b+1536)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	iA = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	P = *(*int32)(unsafe.Add(a, uint32(b)+2744))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(P)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = iA
	if uint32(P) < 3 {
		s = P
		goto B
	}
	Fn10056(m, f)
	a = m.M
	goto k
ah:
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = 4607182418800017408
	az = 1
	goto ai
A:
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = gc
	Fn9558(m, b+4992, b+1456, b+1440)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = X
	gd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = gd
	iE = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(X)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = iE
	if uint32(base.I32_wrap_i64(X)) < 3 {
		goto c
	}
	Fn10056(m, f)
	a = m.M
	goto c
ae:
	if aC == 1 {
		cN = ah
		goto aJ
	}
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = gq
	Fn9067(m, b+4992, b+1264)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	iF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	cN = iF
aJ:
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = base.F64_add(cN, float64(-1))
	goto af
x:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))) = 4632937379169042432
	bX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55]))) = bX
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	if gE != bX {
		goto aK
	}
	iJ = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	if base.F64_le(iJ, float64(55)) == 0 {
		goto h
	}
aL:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	bY = base.I64_extend_i32_u(aD)
	ai = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if bY&127 != 67 {
		goto aM
	}
	v = -32
aN:
	d1 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[57])))
	if d1 != base.I32_trunc_sat_f64_u(ai) {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[58]))) = 0
aO:
	aE = v + 4
	if aE != 0 {
		v = aE
		goto aN
	}
aM:
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = bY & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = ai
	aF = aD & 255
	if aF != 4 {
		goto aP
	}
	bZ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = bZ
	b0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = b0
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = gK
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = b0
	Fn9070(m, b+4992, 1, b+1056, b+1040)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	gL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = gM
	iK = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	cQ = iK
aQ:
	b1 = 4683396716546752512
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = b1
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = I
	b2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = I
	Fn9329(m, b+4992, b+1024, b+1008)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	gP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = gQ
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = 1
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	b3 = base.I64_extend_i32_u(aG)
	b4 = b3 & 255
	L = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if b3&127 != 67 {
		goto aR
	}
	w = -32
aS:
	d5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[57])))
	if d5 != base.I32_trunc_sat_f64_u(L) {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[58]))) = 0
aT:
	aH = w + 4
	if aH != 0 {
		w = aH
		goto aS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = b4
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = L
aU:
	b5 = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = b5
	b6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = b6
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gS
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = b6
	Fn9558(m, b+4992, b+992, b+976)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	gT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = gU
aV:
	gV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = g0
	Fn9874(m, b+4992, b+960, b+944, b+928)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = b8
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = g2
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = b7
	Fn9603(m, b+2720, b+912, b+896)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	b9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = b9
	ca = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = b9
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = g4
	Fn9878(m, b+2704, b+880, b+864)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	cb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = cb
	cc = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cb
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = g6
	cR = Fn9549(m, b+848, b+832)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = cR
	if base.F64_gt(cR, float64(255)) == 0 {
		goto aW
	}
	cd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = cd
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = J
	ce = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = J
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = g8
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = J
	Fn9874(m, b+4992, b+816, b+800, b+784)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = cg
	ch = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = ch
	ci = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cf
	iM = Fn9549(m, b+768, b+752)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = iM
aW:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	cS = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = base.I64_extend_i32_u(aI) & 255
	ed = *(*int32)(unsafe.Add(a, uint32(b)+2712))
	if ed != 72 {
		goto aX
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = 1
	iN = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	ee = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(iN))))
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = base.F64_convert_i32_u(ee)
	Q = b + 2896
E:
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = 1
	iO = *(*float64)(unsafe.Add(a, uint32(Q)))
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = base.F64_add(iO, float64(-1))
	aJ = 1
aY:
	if aI&255 != 1 {
		goto F
	}
	if aJ == 0 {
		goto F
	}
	cl = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = cl
	iP = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	aj = base.F64_add(cS, iP)
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = aj
	aK = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aK)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = aj
	R = aK
	aa = cl
	i = aj
G:
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = i
	el = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if el != 195 {
		goto f
	}
	if R&255 != 1 {
		goto f
	}
	if base.F64_ge(i, float64(0)) == 0 {
		goto f
	}
	iR = *(*float64)(unsafe.Add(a, uint32(l2)))
	aN = g + base.I32_trunc_sat_f64_u(iR)
	em = *(*int32)(unsafe.Add(a, uint32(aN)))
	if base.F64_lt(i, base.F64_convert_i32_s(em)) == 0 {
		goto f
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(aN+base.I32_trunc_sat_f64_u(i))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = base.F64_convert_i32_u(en)
aZ:
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ht
	ep = Fn10129(m, b+608, 3016, 1)
	a = m.M
	if ep == 0 {
		goto H
	}
	co = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = co
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hv
	cp = 4633078116657397760
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = co
	eq = Fn10154(m, b+592, b+576)
	a = m.M
	if eq != 0 {
		goto H
	}
	cq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = cq
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hx
	cr = 4633218854145753088
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cq
	er = Fn10154(m, b+560, b+544)
	a = m.M
	if er == 0 {
		goto a0
	}
H:
	cs = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	if 1 < uint64(cs+-1) {
		goto a1
	}
	cU = *(*float64)(unsafe.Add(a, uint32(l6)))
	cV = float64(0)
	if base.F64_gt(cU, cV)|base.F64_lt(cU, cV) == 1 {
		goto I
	}
J:
	hA = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hD
	Fn10157(m, b+4992, b+512, 126000, 3059880)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = ac
	ct = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = ct
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = ac
	cu = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = cu
	iS = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = iS
	cv = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	iT = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = iT
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ac
	hE = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hF
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ct
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hG
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cu
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hH
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cv
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hI
	Fn9933(m, b+4992, b+496, b+480, b+464, b+448, b+432)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
a0:
	ev = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	z = Fn10049(m, ev, 72)
	a = m.M
	A = g + z
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = z + 16
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = hK
	Fn10109(m, z, aO, b+416)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(z)
	cw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cw
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hL
	Fn9495(m, b+4992, b+400)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	hM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = hN
	e = b + 2912
	goto b
aa:
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = gD
	dX = Fn10149(m, b+1136, b+1120)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	if 1 < uint32(dX) {
		goto h
	}
	goto x
aK:
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gI
	dZ = Fn10149(m, b+1104, b+1088)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	if 0 < dZ {
		goto h
	}
	goto aL
aP:
	if aF == 1 {
		cO = ai
		goto a2
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = gO
	Fn9067(m, b+4992, b+1072)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	iL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	cO = iL
a2:
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = 1
	cP = base.F64_add(cO, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = cP
	cQ = cP
	goto aQ
aR:
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = b4
	*(*float64)(unsafe.Add(a, uint32(b)+2880)) = L
	if aG&255 != 1 {
		goto aU
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2864)) = base.F64_add(L, float64(2))
	goto aV
aX:
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ha
	Fn9872(m, b+4992, b+736)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = Y
	hb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = hb
	if base.I32_wrap_i64(Y) != 4 {
		goto a3
	}
	cj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = cj
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hd
	ck = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cj
	Fn9070(m, b+2880, 1, b+704, b+688)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	he = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	aJ = base.B2i32(he == 1)
	goto aY
a3:
	if Y == 1 {
		Q = b + 2896
		goto E
	}
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hg
	Fn9067(m, b+4992, b+720)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	Q = b + 4992
	goto E
F:
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = hk
	Fn9559(m, b+4992, b+672, b+656)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = Z
	hl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = hl
	cT = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(Z)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = cT
	aL = base.I32_wrap_i64(Z)
	if uint32(aL) < 3 {
		x = aL
		N = cT
		goto a4
	}
	Fn10056(m, f)
	a = m.M
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	iQ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	x = ej
	N = iQ
a4:
	cm = base.I64_extend_i32_u(x)
	cn = cm & 255
	if cm&127 != 67 {
		R = x
		aa = cn
		i = N
		goto G
	}
	y = -32
a5:
	ek = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[57])))
	if ek != base.I32_trunc_sat_f64_u(N) {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[58]))) = 0
a6:
	aM = y + 4
	if aM != 0 {
		y = aM
		goto a5
	}
	R = x
	aa = cn
	i = N
	goto G
f:
	hm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = hp
	Fn9869(m, b+4992, b+640, b+624)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	hq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = hr
	goto aZ
I:
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = 0
	e = b + 2032
	goto b
a1:
	if cs == 0 {
		goto J
	}
	hy = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hz
	es = Fn10003(m, b+528)
	a = m.M
	if es == 0 {
		goto J
	}
	goto I
v:
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h3
	Fn10157(m, b+4992, b+256, 125304, 3059664)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = cB
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h5
	Fn10157(m, b+4992, b+240, 125312, 3059736)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = h7
	cX = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = cX
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ae)
	if uint32(base.I32_wrap_i64(ae)) < 3 {
		goto a7
	}
	Fn10056(m, f)
	a = m.M
a7:
	if ae&-129 != 67 {
		goto a8
	}
	E = -32
a9:
	eF = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[57])))
	if eF != base.I32_trunc_sat_f64_u(cX) {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[58]))) = 0
ba:
	aR = E + 4
	if aR != 0 {
		E = aR
		goto a9
	}
a8:
	eG = *(*int32)(unsafe.Add(a, uint32(b)+2776))
	if eG != 7 {
		goto bb
	}
	iX = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	if base.I32_trunc_sat_f64_u(iX) == 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+2920)) = 7
		*(*int64)(unsafe.Add(a, uint32(b)+2912)) = 0
		e = b + 2912
		goto b
	}
bb:
	eH = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	F = Fn10049(m, eH, 72)
	a = m.M
	G = g + F
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = F + 16
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = aS
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h9
	Fn10109(m, F, aS, b+224)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = base.F64_convert_i32_u(F)
	cD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cD
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ia
	Fn9100(m, b+4992, b+208)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	ib = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = ic
	e = b + 2912
	goto b
}
func Fn9792(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var co, b, cp, cq, aR, cr, cs, ct, c, aS, cu, cv, cw, cx, cy, cz int32
	var cA, cB, k, cC, cD, ad, aT, aU, aV, cE, cF, aW, l, aX, ae, cG int32
	var cH, cI, cJ, cK, cL, aY, cM, cN, cO, aZ, a0, n, a1, af, cP, cQ int32
	var cR, cS, cT, cU, a2, cV, cW, cX, a3, cY, a4, o, a5, ag, cZ, c0 int32
	var c1, c2, c3, c4, c5, c6, c7, c8, c9, da, e, db, a6, p, a7, ah int32
	var dc, dd, de, df, dg, dh, a8, di, dj, dk, a9, ba, q, bb, ai, dl int32
	var dm, dn, do, dp, dq, bc, dr, ds, dt, bd, be, r, bf, aj, du, dv int32
	var dw, dx, dy, dz, dA, dB, dC, dD, bg, s, bh, ak, dE, dF, dG, dH int32
	var dI, dJ, dK, bi, t, bj, al, dL, dM, dN, dO, dP, dQ, dR, dS, dT int32
	var dU, dV, bk, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8 int32
	var bl, am, d9, ea, bm, eb, ec, bn, ed, ee, ef, eg, eh, ei, ej, d int32
	var h, bo, ek, el, em, en, i, eo, ep, eq, er, es, et, an, bp, eu int64
	var ev, ew, ex, ey, bq, br, ez, eA, eB, eC, eD, bs, bt, bu, eE, eF int64
	var eG, eH, eI, eJ, eK, eL, g, bv, eM, eN, bw, eO, eP, eQ, eR, eS int64
	var eT, ao, u, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6 int64
	var e7, e8, e9, bx, by, bz, bA, fa, bB, fb, fc, fd, D, fe, ff, T int64
	var v, fg, ap, bC, fh, fi, aq, fj, fk, fl, fm, fn, fo, fp, fq, fr int64
	var fs, bD, bE, ar, ft, fu, fv, fw, fx, fy, G, fz, fA, U, fB, fC int64
	var fD, fE, fF, fG, w, fH, as, bF, fI, fJ, at, fK, fL, fM, fN, fO int64
	var fP, au, fQ, fR, fS, fT, fU, fV, V, fW, fX, W, fY, fZ, f0, f1 int64
	var f2, bG, bH, bI, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, bJ, gd int64
	var ge, gf, gg, bK, X, bL, x, gh, gi, gj, gk, gl, gm, av, aw, gn int64
	var gp, gq, gr, gs, gt, gu, gv, gw, gx, bM, bN, bO, bP, gy, bQ, gz int64
	var gA, gB, gC, gD, E, gE, gF, Y, y, gG, ax, bR, gH, gI, ay, gJ int64
	var gK, gL, gM, gN, gO, gP, gQ, gR, gS, bS, bT, az, gT, gU, gV, gW int64
	var gX, gY, H, gZ, g0, Z, z, g1, aA, bU, g2, g3, aB, g4, g5, g6 int64
	var g7, g8, g9, ha, hb, hc, hd, bV, bW, aC, he, hf, hg, hh, hi, hj int64
	var I, hk, hl, aa, hm, hn, ho, hp, hq, hr, A, hs, aD, bX, ht, hu int64
	var aE, hv, hw, hx, hy, hz, hA, aF, hB, hC, hD, hE, hF, hG, B, hH int64
	var bY, hI, hJ, hK, hL, C, hM, aG, bZ, hN, hO, aH, hP, hQ, hR, hS int64
	var hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, ab, h7 int64
	var b0, h8, h9, ia, ib, F, ic, id, ie, ig, ih, b1, b2, b3, ii, ij int64
	var ik, il, im, in, io, ip, f, iq, ir, is, it, iu, iv, iw, ix, iy int64
	var iz, iA, iB, iC, iD, iE, iF, iG, b4, iH, iI, b5, iJ, iK, b6, iL int64
	var b7, b8, b9, iM, iN, iO, iP, iQ, iR, iS, iT, J, iU, iV, iW, iX int64
	var iY, iZ, ca, cb, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb int64
	var jc, jd, je, jf, jg, jh, ji, jj, jk, cc, jl, jm, jn, jo, jp, cd int64
	var jq, jr, js, jt, ju, jv, jw int64
	var jx, jy, jz, jA, aI, jB, j, jC, jD, K, jE, L, jF, jG, ce, jH float64
	var aJ, N, jI, jJ, cf, jK, aK, jL, jM, jN, O, jO, P, jP, jQ, cg float64
	var jR, aL, Q, jS, jT, ch, jU, aM, R, jV, jW, ci, jX, aN, S, jY float64
	var jZ, cj, j0, aO, j1, j2, j3, j4, aP, ck, cl, j5, ac, j6, j7, cm float64
	var cn, j8, j9, aQ, ka, kb, kc float64
	_, _, _ = cC, db, d6
	co = m.G0
	b = co - 4304
	m.G0 = b
	if 33030144 <= uint32(b+2240) {
		goto I
	}
	cp = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cp-(b+2240)) < 131073 {
		goto I
	}
	Fn8678(m, b+2240)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
I:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = h
	bo = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if bo != 72 {
		goto aC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = 1
	aR = *(*int32)(unsafe.Add(a, _consts[5]))
	jx = *(*float64)(unsafe.Add(a, uint32(l1)))
	cr = *(*int32)(unsafe.Add(a, uint32(aR+base.I32_trunc_sat_f64_u(jx))))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = base.F64_convert_i32_u(cr)
	c = aR
aD:
	em = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = en
	i = bo
e:
	jy = *(*float64)(unsafe.Add(a, uint32(l1)))
	aS = c + base.I32_trunc_sat_f64_u(jy)
	jz = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2232))
aE:
	ep = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ep != 1 {
		goto J
	}
	if eo != 1 {
		goto J
	}
	jA = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_lt(jA, jz) != 0 {
		goto K
	}
	d = b + 2224
c:
	jv = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jw
	m.G0 = b + 4304
	return
a:
	return
aC:
	ek = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = el
	Fn9872(m, b+2208, b+1872)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, _consts[5]))
	c = ct
	goto aD
L:
	d = b + 2160
	goto c
aF:
	ad = base.I32_wrap_i64(i)
	aT = ad & -129
	aU = base.B2i32(aT == 67)
	aV = base.B2i32(ad != 72)
aG:
	eO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eO != 1 {
		goto M
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	if eP != 1 {
		goto M
	}
	jC = *(*float64)(unsafe.Add(a, uint32(l2)))
	jD = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	if base.F64_lt(jC, jD) != 0 {
		goto N
	}
r:
	gb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gb != 1 {
		goto O
	}
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	if gc != 1 {
		goto O
	}
	bJ = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	jM = *(*float64)(unsafe.Add(a, uint32(l2)))
	jN = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	if base.F64_lt(jM, jN) != 0 {
		X = bJ
		goto P
	}
	f = bJ
s:
	iq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = ir
	j2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	bk = c + base.I32_trunc_sat_f64_u(j2)
	j3 = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	is = *(*int64)(unsafe.Add(a, uint32(b)+2232))
aH:
	it = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	if it != 1 {
		goto Q
	}
	if is != 1 {
		goto Q
	}
	j4 = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	if base.F64_lt(j4, j3) != 0 {
		goto R
	}
f:
	ac = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	J = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	d6 = base.B2i32(J != 1)
	if J != 1 {
		goto aI
	}
	if base.F64_eq(ac, float64(46)) != 0 {
		goto S
	}
aJ:
	if base.F64_eq(ac, float64(46)) != 0 {
		goto T
	}
	d = b + 2160
	goto c
K:
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if i&4294967295 != 195 {
		goto g
	}
	if an != 1 {
		goto g
	}
	aI = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_ge(aI, float64(0)) == 0 {
		goto g
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aS)))
	if base.F64_lt(aI, base.F64_convert_i32_s(cw)) == 0 {
		goto g
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(aS+base.I32_trunc_sat_f64_u(aI))+4)))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = base.F64_convert_i32_u(cx)
	bp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bp
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = eu
aK:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 1
	jB = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(l2))) = base.F64_add(jB, float64(1))
aL:
	eK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = eL
	j = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	g = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	if g != 1 {
		goto aM
	}
	if base.F64_eq(j, float64(46)) != 0 {
		goto b
	}
	if base.F64_eq(j, float64(33)) != 0 {
		goto b
	}
	if base.F64_eq(j, float64(63)) != 0 {
		goto b
	}
	if base.F64_eq(j, float64(12290)) != 0 {
		goto b
	}
	if base.F64_eq(j, float64(65281)) != 0 {
		goto b
	}
	if base.F64_eq(j, float64(65311)) != 0 {
		goto b
	}
	if base.F64_ne(j, float64(10)) != 0 {
		goto t
	}
b:
	goto aF
J:
	eq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = et
	cu = Fn10149(m, b+1856, b+1840)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	if cu == -1 {
		goto K
	}
	d = b + 2224
	goto c
g:
	ev = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = ey
	Fn9869(m, b+4288, b+1824, b+1808)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = bq
	if base.I32_wrap_i64(an) == 1 {
		bs = an
		goto aN
	}
	ez = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = eA
	Fn9067(m, b+4288, b+1792)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	eB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(l2))) = eC
	eD = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	bs = eD
aN:
	if base.I32_wrap_i64(bs) != 4 {
		goto aK
	}
	bt = 4697520802398994432
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bt
	bu = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bu
	Fn9085(m, b+2144, b+1776)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	eE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = eH
	Fn9070(m, b+4288, 0, b+1760, b+1744)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(l2))) = eJ
	goto aL
t:
	bv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = bv
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = eN
	bw = 4665751753944203264
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bv
	cD = Fn10154(m, b+1728, b+1712)
	a = m.M
	if cD == 0 {
		goto aE
	}
	goto b
aM:
	k = base.I32_trunc_sat_f64_u(j)
	cC = base.B2i32(base.I32_wrap_i64(g) != 1)
	if base.I32_wrap_i64(g) != 1 {
		goto aO
	}
	if k == 46 {
		goto b
	}
aO:
	if base.I32_wrap_i64(g) != 1 {
		goto aP
	}
	if k == 33 {
		goto b
	}
aP:
	if base.I32_wrap_i64(g) != 1 {
		goto aQ
	}
	if k == 63 {
		goto b
	}
aQ:
	if base.I32_wrap_i64(g) != 1 {
		goto aR
	}
	if k == 12290 {
		goto b
	}
aR:
	if base.I32_wrap_i64(g) != 1 {
		goto aS
	}
	if k == 65281 {
		goto b
	}
aS:
	if base.I32_wrap_i64(g) != 1 {
		goto aT
	}
	if k == 65311 {
		goto b
	}
aT:
	if base.I32_wrap_i64(g) != 1 {
		goto t
	}
	if k == 10 {
		goto b
	}
	goto t
N:
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ad != 72 {
		goto aU
	}
	if ao != 1 {
		goto u
	}
	K = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(K, float64(-1)) == 0 {
		goto U
	}
	if base.F64_lt(K, float64(4.294967296e+09)) == 0 {
		goto U
	}
	l = base.I32_trunc_sat_f64_u(K)
aV:
	if 2147483646 < uint32(l) {
		goto V
	}
	if base.F64_ne(K, base.F64_convert_i32_u(l)) != 0 {
		goto V
	}
	jE = *(*float64)(unsafe.Add(a, uint32(l1)))
	aX = base.I32_trunc_sat_f64_u(jE)
	ae = c + aX
	cG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(cG) <= uint32(l) {
		goto v
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if uint32(cH) <= uint32(l) {
		goto v
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	u = *(*int64)(unsafe.Add(a, uint32(c+cI+l<<3)))
	if u == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(u) {
		goto aW
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = u
w:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bA
	fa = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = fa
	if base.I32_wrap_i64(bA) != 0 {
		goto aX
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_convert_i32_u(aX)
	bB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bB
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fb
	Fn9424(m, b+2176, b+1552, l)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
aX:
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = fd
	D = 1
W:
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ff
	cO = Fn10129(m, b+1536, 1234024, 1)
	a = m.M
	if cO != 0 {
		W = D
		goto X
	}
	if aV == 0 {
		goto aY
	}
	T = D
	aZ = aU
aZ:
	if aZ == 0 {
		ar = T
		goto Y
	}
	if T == 1 {
		goto a0
	}
	ar = T
Y:
	ft = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fw
	Fn9878(m, b+4288, b+1472, b+1456)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	fx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = fy
	G = ar
a1:
	fz = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fA
	cX = Fn10129(m, b+1392, 1112224, 1)
	a = m.M
	if cX != 0 {
		W = G
		goto X
	}
	if aV == 0 {
		goto a2
	}
	U = G
	a3 = aU
a3:
	if a3 == 0 {
		au = U
		goto x
	}
	if U != 1 {
		au = U
		goto x
	}
	fB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fE
	Fn9060(m, b+4288, b+1376, b+1360)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	fF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = fG
	V = 1
y:
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fX
	c5 = Fn10129(m, b+1264, 1234032, 1)
	a = m.M
	if c5 == 0 {
		goto r
	}
	W = V
X:
	if base.I32_wrap_i64(W) == 1 {
		bG = W
		goto a4
	}
	fY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fZ
	Fn9067(m, b+4288, b+1248)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(l2))) = f1
	f2 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	bG = f2
a4:
	if base.I32_wrap_i64(bG) != 4 {
		goto z
	}
	bH = 4697520802398994432
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = bH
	bI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bI
	Fn9085(m, b+2048, b+1232)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = f6
	Fn9070(m, b+4288, 0, b+1216, b+1200)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(l2))) = f8
a5:
	f9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = ga
	goto aG
M:
	eQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = eT
	cE = Fn10149(m, b+1696, b+1680)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	if cE != -1 {
		goto r
	}
	goto N
z:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 1
	jL = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(l2))) = base.F64_add(jL, float64(1))
	goto a5
x:
	fQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fT
	Fn9878(m, b+4288, b+1344, b+1328)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	fU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = fV
	V = au
	goto y
a2:
	if G != 1 {
		au = G
		goto x
	}
	N = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(N, float64(-1)) == 0 {
		goto Z
	}
	if base.F64_lt(N, float64(4.294967296e+09)) == 0 {
		goto Z
	}
	o = base.I32_trunc_sat_f64_u(N)
a6:
	if 2147483646 < uint32(o) {
		goto aa
	}
	if base.F64_ne(N, base.F64_convert_i32_u(o)) != 0 {
		goto aa
	}
	jI = *(*float64)(unsafe.Add(a, uint32(l1)))
	a5 = base.I32_trunc_sat_f64_u(jI)
	ag = c + a5
	cZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(cZ) <= uint32(o) {
		goto h
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if uint32(c0) <= uint32(o) {
		goto h
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	w = *(*int64)(unsafe.Add(a, uint32(c+c1+o<<3)))
	if w == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(w) {
		goto a7
	}
	at = 1
	aK = base.F64_reinterpret_i64(w)
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = at
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = aK
	V = 1
	goto y
a0:
	fp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = fs
	Fn9060(m, b+4288, b+1520, b+1504)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bD
	a2 = 1
	cV = Fn10129(m, b+1488, 1112224, a2)
	a = m.M
	if cV != 0 {
		goto z
	}
	U = 1
	a3 = a2
	goto a3
aY:
	if D != 1 {
		ar = D
		goto Y
	}
	L = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(L, float64(-1)) == 0 {
		goto ac
	}
	if base.F64_lt(L, float64(4.294967296e+09)) == 0 {
		goto ac
	}
	n = base.I32_trunc_sat_f64_u(L)
a8:
	if 2147483646 < uint32(n) {
		goto ad
	}
	if base.F64_ne(L, base.F64_convert_i32_u(n)) != 0 {
		goto ad
	}
	jF = *(*float64)(unsafe.Add(a, uint32(l1)))
	a1 = base.I32_trunc_sat_f64_u(jF)
	af = c + a1
	cP = *(*int32)(unsafe.Add(a, uint32(af)))
	if uint32(cP) <= uint32(n) {
		goto i
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if uint32(cQ) <= uint32(n) {
		goto i
	}
	cR = *(*int32)(unsafe.Add(a, uint32(af)+4))
	v = *(*int64)(unsafe.Add(a, uint32(c+cR+n<<3)))
	if v == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(v) {
		goto a9
	}
	aq = 1
	aJ = base.F64_reinterpret_i64(v)
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = aJ
ba:
	G = 1
	goto a1
v:
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = bz
	goto w
bb:
	e6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = e9
	Fn9060(m, b+4288, b+1664, b+1648)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bx
	aY = 1
	cM = Fn10129(m, b+1632, 1234024, aY)
	a = m.M
	if cM != 0 {
		goto z
	}
	T = 1
	aZ = aY
	goto aZ
u:
	e0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = e3
	Fn9878(m, b+4288, b+1616, b+1600)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = e5
	D = ao
	goto W
aU:
	if aT != 67 {
		goto u
	}
	if ao == 1 {
		goto bb
	}
	goto u
U:
	if base.F64_gt(K, float64(0)) != 0 {
		goto bc
	}
	aW = 0
bd:
	l = aW
	goto aV
bc:
	aW = -1
	goto bd
V:
	eU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = eX
	Fn9878(m, b+4288, b+1584, b+1568)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = eZ
	D = 1
	goto W
aW:
	if u&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto w
ac:
	if base.F64_gt(L, float64(0)) != 0 {
		goto be
	}
	a0 = 0
bf:
	n = a0
	goto a8
be:
	a0 = -1
	goto bf
ad:
	fj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = fm
	Fn9878(m, b+4288, b+1440, b+1424)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	fn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = fo
	goto ba
i:
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_convert_i32_u(a1)
	bC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bC
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fh
	Fn9424(m, b+4288, b+1408, n)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	jH = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	aq = fi
	aJ = jH
	goto ae
a9:
	if v&4398046511104 == 0 {
		goto bg
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
	fg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	jG = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	ap = fg
	ce = jG
bh:
	if base.I32_wrap_i64(ap) != 0 {
		aq = ap
		aJ = ce
		goto ae
	}
	goto i
bg:
	ap = int64(uint64(v)>>43) & 255
	ce = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto bh
Z:
	if base.F64_gt(N, float64(0)) != 0 {
		goto bi
	}
	a4 = 0
bj:
	o = a4
	goto a6
bi:
	a4 = -1
	goto bj
aa:
	fK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = fN
	Fn9878(m, b+4288, b+1312, b+1296)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	fO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = fP
	V = 1
	goto y
h:
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(a5)
	bF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = bF
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fI
	Fn9424(m, b+4288, b+1280, o)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	jK = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	at = fJ
	aK = jK
	goto ab
a7:
	if w&4398046511104 == 0 {
		goto bk
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
	fH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	jJ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	as = fH
	cf = jJ
bl:
	if base.I32_wrap_i64(as) != 0 {
		at = as
		aK = cf
		goto ab
	}
	goto h
bk:
	as = int64(uint64(w)>>43) & 255
	cf = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto bl
P:
	e = base.I32_wrap_i64(X)
	db = base.B2i32(e != 72)
	if e != 72 {
		goto bm
	}
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bL != 1 {
		aw = bL
		goto A
	}
	O = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(O, float64(-1)) == 0 {
		goto af
	}
	if base.F64_lt(O, float64(4.294967296e+09)) == 0 {
		goto af
	}
	p = base.I32_trunc_sat_f64_u(O)
bn:
	if 2147483646 < uint32(p) {
		goto ag
	}
	if base.F64_ne(O, base.F64_convert_i32_u(p)) != 0 {
		goto ag
	}
	jO = *(*float64)(unsafe.Add(a, uint32(l1)))
	a7 = base.I32_trunc_sat_f64_u(jO)
	ah = c + a7
	dc = *(*int32)(unsafe.Add(a, uint32(ah)))
	if uint32(dc) <= uint32(p) {
		goto B
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if uint32(dd) <= uint32(p) {
		goto B
	}
	de = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	x = *(*int64)(unsafe.Add(a, uint32(c+de+p<<3)))
	if x == 0 {
		goto B
	}
	if 18444492273895866367 < uint64(x) {
		goto bo
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = x
C:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bP
	gy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = gy
	if base.I32_wrap_i64(bP) != 0 {
		goto bp
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = base.F64_convert_i32_u(a7)
	bQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bQ
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gz
	Fn9424(m, b+4288, b+1040, p)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	gA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = gB
bp:
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = gD
	E = 1
ah:
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = gF
	dk = Fn10129(m, b+1024, 1234040, 1)
	a = m.M
	if dk != 0 {
		F = E
		goto j
	}
	if e == 72 {
		goto bq
	}
	a9 = base.B2i32(e&-129 == 67)
	Y = E
br:
	if a9 == 0 {
		az = Y
		goto ai
	}
	if Y == 1 {
		goto bs
	}
	az = Y
ai:
	gT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gW
	Fn9878(m, b+4288, b+960, b+944)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	gX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = gY
	H = az
bt:
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = g0
	dt = Fn10129(m, b+880, 1234048, 1)
	a = m.M
	if dt != 0 {
		F = H
		goto j
	}
	if e == 72 {
		goto bu
	}
	bd = base.B2i32(e&-129 == 67)
	Z = H
bv:
	if bd == 0 {
		aC = Z
		goto aj
	}
	if Z == 1 {
		goto bw
	}
	aC = Z
aj:
	he = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hh
	Fn9878(m, b+4288, b+816, b+800)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	hi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = hj
	I = aC
bx:
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = hl
	dC = Fn10129(m, b+736, 5032, 1)
	a = m.M
	if dC != 0 {
		F = I
		goto j
	}
	if e != 72 {
		aa = I
		goto ak
	}
	if I != 1 {
		aF = I
		goto D
	}
	R = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(R, float64(-1)) == 0 {
		goto al
	}
	if base.F64_lt(R, float64(4.294967296e+09)) == 0 {
		goto al
	}
	s = base.I32_trunc_sat_f64_u(R)
by:
	if 2147483646 < uint32(s) {
		goto am
	}
	if base.F64_ne(R, base.F64_convert_i32_u(s)) != 0 {
		goto am
	}
	jV = *(*float64)(unsafe.Add(a, uint32(l1)))
	bh = base.I32_trunc_sat_f64_u(jV)
	ak = c + bh
	dE = *(*int32)(unsafe.Add(a, uint32(ak)))
	if uint32(dE) <= uint32(s) {
		goto k
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if uint32(dF) <= uint32(s) {
		goto k
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	A = *(*int64)(unsafe.Add(a, uint32(c+dG+s<<3)))
	if A == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(A) {
		goto bz
	}
	aE = 1
	aN = base.F64_reinterpret_i64(A)
an:
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aE
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = aN
	B = 1
E:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = 4698051041881489408
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	bY = 67
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = bY
	if hH&4294967167 != bY {
		goto bA
	}
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hL
	dK = Fn10130(m, b+608, b+592)
	a = m.M
	if dK != 0 {
		F = B
		goto j
	}
bA:
	if e != 72 {
		goto bB
	}
	if B != 1 {
		goto F
	}
	S = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(S, float64(-1)) == 0 {
		goto ao
	}
	if base.F64_lt(S, float64(4.294967296e+09)) == 0 {
		goto ao
	}
	t = base.I32_trunc_sat_f64_u(S)
bC:
	if 2147483646 < uint32(t) {
		goto ap
	}
	if base.F64_ne(S, base.F64_convert_i32_u(t)) != 0 {
		goto ap
	}
	jY = *(*float64)(unsafe.Add(a, uint32(l1)))
	bj = base.I32_trunc_sat_f64_u(jY)
	al = c + bj
	dL = *(*int32)(unsafe.Add(a, uint32(al)))
	if uint32(dL) <= uint32(t) {
		goto l
	}
	dM = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if uint32(dM) <= uint32(t) {
		goto l
	}
	dN = *(*int32)(unsafe.Add(a, uint32(al)+4))
	C = *(*int64)(unsafe.Add(a, uint32(c+dN+t<<3)))
	if C == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(C) {
		goto bD
	}
	aH = 1
	aO = base.F64_reinterpret_i64(C)
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aH
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = aO
	ab = 1
G:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = 4698051076241227776
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	b0 = 67
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = b0
	if h7&4294967167 != b0 {
		f = X
		goto s
	}
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ib
	dS = Fn10130(m, b+464, b+448)
	a = m.M
	if dS == 0 {
		f = X
		goto s
	}
	F = ab
j:
	if base.I32_wrap_i64(F) == 1 {
		b1 = F
		goto bE
	}
	ic = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = id
	Fn9067(m, b+4288, b+432)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	ie = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ig
	ih = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	b1 = ih
bE:
	if base.I32_wrap_i64(b1) != 4 {
		goto m
	}
	b2 = 4697520802398994432
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = b2
	b3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b3
	Fn9085(m, b+1936, b+416)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	ii = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = il
	Fn9070(m, b+4288, 0, b+400, b+384)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	im = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(l2))) = in
bF:
	io = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = ip
	goto r
O:
	gd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = gg
	c9 = Fn10149(m, b+1184, b+1168)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	bK = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if c9 != -1 {
		f = bK
		goto s
	}
	X = bK
	goto P
m:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 1
	j1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(l2))) = base.F64_add(j1, float64(1))
	goto bF
D:
	hB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hE
	Fn9878(m, b+4288, b+688, b+672)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	hF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = hG
	B = aF
	goto E
al:
	if base.F64_gt(R, float64(0)) != 0 {
		goto bG
	}
	bg = 0
bH:
	s = bg
	goto by
ak:
	if e&-129 != 67 {
		aF = aa
		goto D
	}
	if aa != 1 {
		aF = aa
		goto D
	}
	hm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hp
	Fn9060(m, b+4288, b+720, b+704)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	hq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = hr
	B = 1
	goto E
bw:
	ha = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hd
	Fn9060(m, b+4288, b+864, b+848)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bV
	dA = Fn10129(m, b+832, 5032, 1)
	a = m.M
	if dA != 0 {
		goto m
	}
	aa = 1
	goto ak
bu:
	if H != 1 {
		aC = H
		goto aj
	}
	Q = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(Q, float64(-1)) == 0 {
		goto ar
	}
	if base.F64_lt(Q, float64(4.294967296e+09)) == 0 {
		goto ar
	}
	r = base.I32_trunc_sat_f64_u(Q)
bI:
	if 2147483646 < uint32(r) {
		goto as
	}
	if base.F64_ne(Q, base.F64_convert_i32_u(r)) != 0 {
		goto as
	}
	jS = *(*float64)(unsafe.Add(a, uint32(l1)))
	bf = base.I32_trunc_sat_f64_u(jS)
	aj = c + bf
	du = *(*int32)(unsafe.Add(a, uint32(aj)))
	if uint32(du) <= uint32(r) {
		goto n
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if uint32(dv) <= uint32(r) {
		goto n
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	z = *(*int64)(unsafe.Add(a, uint32(c+dw+r<<3)))
	if z == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(z) {
		goto bJ
	}
	aB = 1
	aM = base.F64_reinterpret_i64(z)
at:
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aB
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = aM
bK:
	I = 1
	goto bx
bs:
	gP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gS
	Fn9060(m, b+4288, b+1008, b+992)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bS
	bc = 1
	dr = Fn10129(m, b+976, 1234048, bc)
	a = m.M
	if dr != 0 {
		goto m
	}
	bd = bc
	Z = 1
	goto bv
bq:
	if E != 1 {
		az = E
		goto ai
	}
	P = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(P, float64(-1)) == 0 {
		goto au
	}
	if base.F64_lt(P, float64(4.294967296e+09)) == 0 {
		goto au
	}
	q = base.I32_trunc_sat_f64_u(P)
bL:
	if 2147483646 < uint32(q) {
		goto av
	}
	if base.F64_ne(P, base.F64_convert_i32_u(q)) != 0 {
		goto av
	}
	jP = *(*float64)(unsafe.Add(a, uint32(l1)))
	bb = base.I32_trunc_sat_f64_u(jP)
	ai = c + bb
	dl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if uint32(dl) <= uint32(q) {
		goto o
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if uint32(dm) <= uint32(q) {
		goto o
	}
	dn = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	y = *(*int64)(unsafe.Add(a, uint32(c+dn+q<<3)))
	if y == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(y) {
		goto bM
	}
	ay = 1
	aL = base.F64_reinterpret_i64(y)
aw:
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ay
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = aL
bN:
	H = 1
	goto bt
B:
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = bO
	goto C
bO:
	gu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = gx
	Fn9060(m, b+4288, b+1152, b+1136)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bM
	a8 = 1
	di = Fn10129(m, b+1120, 1234040, a8)
	a = m.M
	if di != 0 {
		goto m
	}
	a9 = a8
	Y = 1
	goto br
A:
	gn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gr
	Fn9878(m, b+4288, b+1104, b+1088)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = gt
	E = aw
	goto ah
bm:
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if e&-129 != 67 {
		aw = av
		goto A
	}
	if av == 1 {
		goto bO
	}
	aw = av
	goto A
af:
	if base.F64_gt(O, float64(0)) != 0 {
		goto bP
	}
	a6 = 0
bQ:
	p = a6
	goto bn
bP:
	a6 = -1
	goto bQ
ag:
	gh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = gk
	Fn9878(m, b+4288, b+1072, b+1056)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	gl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = gm
	E = 1
	goto ah
bo:
	if x&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto C
au:
	if base.F64_gt(P, float64(0)) != 0 {
		goto bR
	}
	ba = 0
bS:
	q = ba
	goto bL
bR:
	ba = -1
	goto bS
av:
	gJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gM
	Fn9878(m, b+4288, b+928, b+912)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = gO
	goto bN
o:
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(bb)
	bR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bR
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gH
	Fn9424(m, b+4288, b+896, q)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	gI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	jR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	ay = gI
	aL = jR
	goto aw
bM:
	if y&4398046511104 == 0 {
		goto bT
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
	gG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	jQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	ax = gG
	cg = jQ
bU:
	if base.I32_wrap_i64(ax) != 0 {
		ay = ax
		aL = cg
		goto aw
	}
	goto o
bT:
	ax = int64(uint64(y)>>43) & 255
	cg = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto bU
ar:
	if base.F64_gt(Q, float64(0)) != 0 {
		goto bV
	}
	be = 0
bW:
	r = be
	goto bI
bV:
	be = -1
	goto bW
as:
	g4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = g7
	Fn9878(m, b+4288, b+784, b+768)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = g9
	goto bK
n:
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(bf)
	bU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bU
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = g2
	Fn9424(m, b+4288, b+752, r)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	jU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	aB = g3
	aM = jU
	goto at
bJ:
	if z&4398046511104 == 0 {
		goto bX
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	jT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	aA = g1
	ch = jT
bY:
	if base.I32_wrap_i64(aA) != 0 {
		aB = aA
		aM = ch
		goto at
	}
	goto n
bX:
	aA = int64(uint64(z)>>43) & 255
	ch = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto bY
bG:
	bg = -1
	goto bH
am:
	hv = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = hy
	Fn9878(m, b+4288, b+656, b+640)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	hz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = hA
	B = 1
	goto E
k:
	*(*float64)(unsafe.Add(a, uint32(b)+1968)) = base.F64_convert_i32_u(bh)
	bX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bX
	ht = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ht
	Fn9424(m, b+4288, b+624, s)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	hu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	jX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	aE = hu
	aN = jX
	goto an
bz:
	if A&4398046511104 == 0 {
		goto bZ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(A)), float64(2.251799813685248e+15))
	hs = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	jW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	aD = hs
	ci = jW
b0:
	if base.I32_wrap_i64(aD) != 0 {
		aE = aD
		aN = ci
		goto an
	}
	goto k
bZ:
	aD = int64(uint64(A)>>43) & 255
	ci = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto b0
F:
	h1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = h4
	Fn9878(m, b+4288, b+544, b+528)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = h6
	ab = B
	goto G
bB:
	if e&-129 != 67 {
		goto F
	}
	if B != 1 {
		goto F
	}
	hV = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hY
	Fn9060(m, b+4288, b+576, b+560)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = h0
	ab = 1
	goto G
ao:
	if base.F64_gt(S, float64(0)) != 0 {
		goto b1
	}
	bi = 0
b2:
	t = bi
	goto bC
b1:
	bi = -1
	goto b2
ap:
	hP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = hS
	Fn9878(m, b+4288, b+512, b+496)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	hT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = hU
	ab = 1
	goto G
l:
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = base.F64_convert_i32_u(bj)
	bZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bZ
	hN = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hN
	Fn9424(m, b+4288, b+480, t)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	hO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	j0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	aH = hO
	aO = j0
	goto aq
bD:
	if C&4398046511104 == 0 {
		goto b3
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = 4
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(C)), float64(2.251799813685248e+15))
	hM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	jZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	aG = hM
	cj = jZ
b4:
	if base.I32_wrap_i64(aG) != 0 {
		aH = aG
		aO = cj
		goto aq
	}
	goto l
b3:
	aG = int64(uint64(C)>>43) & 255
	cj = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto b4
R:
	if f != 195 {
		goto p
	}
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	if iy != 1 {
		goto p
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	if base.F64_ge(aP, float64(0)) == 0 {
		goto p
	}
	dY = *(*int32)(unsafe.Add(a, uint32(bk)))
	if base.F64_lt(aP, base.F64_convert_i32_s(dY)) == 0 {
		goto p
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(bk+base.I32_trunc_sat_f64_u(aP))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = base.F64_convert_i32_u(dZ)
b5:
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = iG
	Fn9773(m, b+4288, b+304)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	if 1 < uint64(b4+-1) {
		goto b6
	}
	ck = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	cl = float64(0)
	if base.F64_gt(ck, cl)|base.F64_lt(ck, cl) != 1 {
		goto f
	}
b7:
	b5 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2168)))
	if b5 == 1 {
		b7 = b5
		goto b8
	}
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = iK
	Fn9067(m, b+4288, b+272)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = b6
	iL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = iL
	b7 = b6 & 4294967295
b8:
	if base.I32_wrap_i64(b7) != 4 {
		goto b9
	}
	b8 = 4697520802398994432
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = b8
	b9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b9
	Fn9085(m, b+1904, b+256)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = iP
	Fn9070(m, b+4288, 0, b+240, b+224)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = iR
ca:
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = iT
	goto aH
Q:
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ix
	dW = Fn10149(m, b+368, b+352)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	if dW != -1 {
		goto f
	}
	goto R
p:
	iz = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = iC
	Fn9869(m, b+4288, b+336, b+320)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	iD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = iE
	goto b5
b6:
	if b4 == 0 {
		goto f
	}
	iH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = iI
	d2 = Fn10003(m, b+288)
	a = m.M
	if d2 == 0 {
		goto f
	}
	goto b7
b9:
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 1
	j5 = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_add(j5, float64(1))
	goto ca
T:
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	if i8 != 1 {
		goto ax
	}
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	if i9 != 1 {
		goto ax
	}
	j8 = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	j9 = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	if base.F64_lt(j8, j9) != 0 {
		goto ay
	}
	d = b + 2160
	goto c
H:
	bm = b + 2160
	if base.I32_wrap_i64(J) != 1 {
		d = bm
		goto c
	}
	if base.I32_trunc_sat_f64_u(ac) != 46 {
		d = bm
		goto c
	}
	goto T
S:
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	if iU != 1 {
		goto az
	}
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	if iV != 1 {
		goto az
	}
	j6 = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	j7 = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	if base.F64_lt(j6, j7) != 0 {
		goto aA
	}
d:
	if J != 1 {
		goto H
	}
	goto aJ
aI:
	if base.I32_wrap_i64(J) != 1 {
		goto H
	}
	if base.I32_trunc_sat_f64_u(ac) != 46 {
		goto H
	}
	goto S
aA:
	ca = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cm = *(*float64)(unsafe.Add(a, uint32(l2)))
	cn = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	if cb != 1 {
		goto cb
	}
	if ca != 1 {
		goto d
	}
	if base.F64_eq(cn, cm) != 0 {
		i = f
		goto e
	}
	goto d
az:
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = iZ
	d7 = Fn10149(m, b+208, b+192)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	if d7 != -1 {
		goto d
	}
	goto aA
cb:
	bl = base.I32_wrap_i64(ca)
	am = base.I32_wrap_i64(cb)
	if am&-129 != 67 {
		goto cc
	}
	if bl&-129 == 67 {
		goto cd
	}
cc:
	if am != bl {
		goto d
	}
	if am != 4 {
		goto ce
	}
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i3
	d9 = Fn10146(m, b+176, b+160)
	a = m.M
	if d9 == 0 {
		i = f
		goto e
	}
	goto d
cd:
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i7
	ea = Fn10130(m, b+144, b+128)
	a = m.M
	if ea != 0 {
		i = f
		goto e
	}
	goto d
ce:
	if base.I32_trunc_sat_f64_u(cn) == base.I32_trunc_sat_f64_u(cm) {
		i = f
		goto e
	}
	goto d
ay:
	if f != 195 {
		goto q
	}
	je = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	if je != 1 {
		goto q
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	if base.F64_ge(aQ, float64(0)) == 0 {
		goto q
	}
	ka = *(*float64)(unsafe.Add(a, uint32(l1)))
	bn = c + base.I32_trunc_sat_f64_u(ka)
	ed = *(*int32)(unsafe.Add(a, uint32(bn)))
	if base.F64_lt(aQ, base.F64_convert_i32_s(ed)) == 0 {
		goto q
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(bn+base.I32_trunc_sat_f64_u(aQ))+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = base.F64_convert_i32_u(ee)
cf:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = 4636526185122103296
	cc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = cc
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	if jl != cc {
		goto cg
	}
	kb = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	if base.F64_ge(kb, float64(97)) != 0 {
		goto aB
	}
	d = b + 2160
	goto c
ax:
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jd
	eb = Fn10149(m, b+112, b+96)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	if eb == -1 {
		goto ay
	}
	d = b + 2160
	goto c
q:
	jf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ji
	Fn9869(m, b+4288, b+80, b+64)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	jj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = jk
	goto cf
aB:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = 4638285403726544896
	cd = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = cd
	jq = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	if jq != cd {
		goto ch
	}
	kc = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	if base.F64_le(kc, float64(122)) != 0 {
		i = f
		goto e
	}
	d = b + 2160
	goto c
cg:
	jm = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = jp
	eg = Fn10149(m, b+48, b+32)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	if uint32(eg) <= 1 {
		goto aB
	}
	d = b + 2160
	goto c
ch:
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b))) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ju
	ei = Fn10149(m, b+16, b)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	if ei < 1 {
		i = f
		goto e
	}
	goto L
	goto L
}

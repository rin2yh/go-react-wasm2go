package p21

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/enginedev/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/enginedev/p20"
	"unsafe"
)

func Fn666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) {
	a := m.M
	var I, eE, b, ch, ci, e, d, h, g, i, l, n, o, t, u, x int32
	var y, z, C, D, E, G, H, K, aw, as, az, aO, aP, aQ, aC, bd int32
	var bc, bu, cj, eF, eG, eH, eI, k, eJ, ck, bE, p, cl, q, eK, cm int32
	var bF, cn, r, co, s, c, eL, v, eM, bG, cp, w, eN, eO, A, cq int32
	var eP, cr, bH, B, cs, eQ, eR, eS, eT, eU, ct, eV, cu, bI, eW, eX int32
	var eY, cv, bJ, cw, aB, eZ, e0, e1, e2, cx, bK, cy, bk, aR, aS, e3 int32
	var e4, e5, e6, e7, e8, cz, e9, cA, fa, fb, fc, fd, fe, N, O, ff int32
	var fg, ao, fh, cB, fi, fj, ap, aq, fk, fl, fm, fn, cC, bL, ar, cD int32
	var cE, fo, fp, cF, bM, cG, au, ax, ay, fq, fr, fs, aT, aU, ft, fu int32
	var fv, cH, bl, be, bf, fw, bN, cI, bv, fx, bO, cJ, bP, cK, fy, cL int32
	var cM, cN, fz, fA, cO, bQ, bR, bw, cP, fB, fC, cQ, fD, cR, fE, cS int32
	var cT, aD, aV, aW, aE, aF, aG, aH, aI, aJ, aK, aX, aY, aZ, a0, aL int32
	var a1, a2, a3, a4, a5, a6, a7, a8, a9, aM, ba, aN, bS, fF, fG, fH int32
	var fI, fJ, fK, fL, fM, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, S, T, P, ai, aj, U, ak, al, j, Q, R, am, L, an, V int32
	var bT, bU, fN, fO, bV, cU, at, cV, fP, cW, bW, av, cX, fQ, fR, fS int32
	var fT, fU, fV, fW, fX, cY, cZ, c0, bX, bz, fY, fZ, f0, bx, bA, c1 int32
	var f1, f2, c2, f3, f4, f5, f6, c3, c4, bY, c5, c6, f7, bZ, f8, f9 int32
	var ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq int32
	var gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC int32
	var bb, bm, c7, b0, c8, bn, c9, b1, da, db, f, dc, gD, bg, dd, b2 float64
	var de, bo, df, b3, dg, gE, gF, dh, di, dj, gG, bp, dk, b4, dl, bq float64
	var dm, b5, dn, gH, gI, gJ, gK, do, gL, gM, br, dp, b6, dq, dr, bs float64
	var ds, b7, dt, gN, gO, gP, gQ, gR, b8, du, gS, bh, dv, b9, dw, gT float64
	var bi, dx, ca, dy, dz, aA, gU, gV, gW, J, dA, cb, dB, dC, gX, bj float64
	var dD, cc, dE, bt, dF, cd, dG, dH, gY, gZ, g0, g1, g2, g3, g4, g5 float64
	var g6, dI, dJ, g7, g8, dK, g9, ha, hb, hc, hd float64
	var F, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, dL, dM, hq int64
	var hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, dN, hC, hD, hE, hF int64
	var hG, hH, hI, dO, dP, hJ, hK, hL, hM, dQ, dR, hN, hO, hP, dS, hQ int64
	var hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6 int64
	var dT, dU, h7, h8, h9, ia, dV, dW, ib, ic, id, dX, ie, ig, ih, dY int64
	var dZ, ii, ij, ik, il, d0, d1, im, in, d2, d3, ce, by, d4, io, ip int64
	var iq, d5, d6, d7, d8, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB int64
	var iC, iD, iE, iF, iG, iH, iI, iJ, d9, iK, iL, iM, ea, iN, eb, ec int64
	var ed, ee, ef, iO, iP, iQ, iR, eg, iS, eh, ei, ej, ek, iT, iU, iV int64
	var iW, iX, cf, cg, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9 int64
	var el, em, ja, jb, jc, jd, en, je, jf, jg, jh, ji, jj, eo, jk, jl int64
	var ep, jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA int64
	var jB, jC, jD, jE, eq, jF, jG, er, jH, jI, jJ, jK, es, et, jL, jM int64
	var jN, jO, jP, jQ, jR, jS, jT, eu, ev, jU, jV, jW, jX, jY, jZ, j0 int64
	var j1, ew, ex, ey, j2, j3, j4, j5, ez, j6, j7, j8, j9, ka, kb, kc int64
	var kd, ke, kf, kg, kh, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, eA int64
	var ks, bB, kt, ku, bC, eB, kv, eC, bD, kw, kx, eD int64
	_, _, _, _ = fy, fA, fB, fG
	I = 0
	eE = m.G0
	b = eE - 6960
	m.G0 = b
	ch = 33030144
	ci = -1
	e = I
	d = I
	h = I
	g = I
	i = I
	l = I
	n = I
	o = I
	t = I
	u = I
	x = I
	y = I
	z = I
	C = I
	D = I
	E = I
	G = I
	H = I
	K = I
	aw = I
	as = I
	az = I
	aO = I
	aP = I
	aQ = I
	bb = float64(0)
	aC = I
	bd = I
	bc = I
	bu = I
	cj = I
s:
	if ci == 1 {
		aD = h
		aV = g
		aW = i
		aE = l
		aF = n
		aG = o
		aH = t
		aI = u
		aJ = x
		aK = y
		aX = z
		aY = C
		aZ = D
		a0 = E
		aL = G
		a1 = H
		a2 = K
		a3 = aw
		a4 = as
		a5 = az
		a6 = aO
		a7 = aP
		a8 = aQ
		aA = bb
		a9 = aC
		aM = bd
		ba = bc
		aN = bu
		bS = cj
		goto e
	}
	if uint32(ch) <= uint32(b+2672) {
		goto f
	}
	eF = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(eF-(b+2672)) < 131073 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aQ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bu
	Fn1427(m, b+2672)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
f:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aQ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bu
	he = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = hf
	Fn3806(m, b+2656, b+1496, 148216, 1475576)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = hh
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aQ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = bu
	hi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = hj
	Fn3806(m, b+2624, b+1480, 148232, 1475648)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	k = b + 2648
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	if hk != 1 {
		goto t
	}
	ck = b + 2640
u:
	bm = *(*float64)(unsafe.Add(a, uint32(ck)))
	if base.F64_lt(base.F64_abs(bm), float64(9.223372036854776e+18)) == 0 {
		goto v
	}
	p = bc
	cl = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bm))
w:
	q = b + 2632
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	if hn != 1 {
		goto x
	}
	cm = b + 2624
y:
	bn = *(*float64)(unsafe.Add(a, uint32(cm)))
	if base.F64_lt(base.F64_abs(bn), float64(9.223372036854776e+18)) == 0 {
		goto z
	}
	cn = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bn))
	r = aC
A:
	co = cn | cl
	db = base.F64_convert_i32_s(co)
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = db
	dL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = dL
	s = *(*int32)(unsafe.Add(a, _consts[31]))
	c = s + l1
	eL = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))) = uint8(eL)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))) = db
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 37
	f = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = f
	dM = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3168)))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = dM
	dc = *(*float64)(unsafe.Add(a, uint32(c)+3160))
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = dc
	v = b + 2664
	if dM == dL {
		bg = dc
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = hr
	Fn1523(m, b+2256, b+1432)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	gD = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	bg = gD
B:
	if base.F64_lt(base.F64_abs(bg), float64(9.223372036854776e+18)) == 0 {
		goto C
	}
	cp = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bg))
	w = az
D:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	hs = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = hB
	Fn650(m, b+2240, l1, b+1416, b+1400, base.F64_convert_i32_s(cp|co), b+1384, b+1368, b+1352)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = f
	eO = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = uint8(eO)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	Fn3723(m, l1)
	a = m.M
	A = l4 + 8
	dN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if dN == 1 {
		cr = l4
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	cq = b + 2224
	hC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = hD
	Fn1523(m, cq, b+1336)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	cr = cq
E:
	bo = *(*float64)(unsafe.Add(a, uint32(cr)))
	if base.F64_lt(base.F64_abs(bo), float64(9.223372036854776e+18)) == 0 {
		goto F
	}
	B = as
	cs = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bo))
G:
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = f
	if dN != 1 {
		goto g
	}
	gE = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.F64_ne(gE, base.F64_convert_i32_u(cs&335544064)) != 0 {
		goto g
	}
	hE = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if uint32(ch) <= uint32(b+4768) {
		goto h
	}
	eQ = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(eQ-(b+4768)) < 131073 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	Fn1427(m, b+4768)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	hF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = hG
	Fn3806(m, b+4752, b+1320, 141624, 1476800)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	hH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = hI
	if hE != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	Fn3694(m, 42, 85048)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	eD = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eD
	*(*int64)(unsafe.Add(a, uint32(l0))) = eD
	m.G0 = b + 6960
	return
c:
	goto I
a:
	f6 = int32(m.ExcTag)
	kx = int64(m.ExcVals[0])
	m.ExcPending = 0
	if f6 == 0 {
		goto J
	}
	m.ExcPending = 1
K:
	return
i:
	eo = 37
	*(*int64)(unsafe.Add(a, uint32(R))) = eo
	*(*int64)(unsafe.Add(a, uint32(V))) = eo
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[38]))))
	*(*int64)(unsafe.Add(a, uint32(L))) = base.I64_extend_i32_u(bT)
	dA = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[39])))
	*(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[40]))) = dA
	*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[41]))) = uint8(bT)
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = dA
	if uint32(bT) < 3 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = V
	Fn3723(m, l1)
	a = m.M
L:
	*(*int64)(unsafe.Add(a, uint32(R))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = J
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	cb = *(*float64)(unsafe.Add(a, uint32(T)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = base.I64_extend_i32_u(bU) & 255
	if 1 < uint32((bU+-1)&255) {
		goto M
	}
	dB = float64(0)
	if base.F64_gt(cb, dB)|base.F64_lt(cb, dB) == 1 {
		goto j
	}
k:
	*(*int64)(unsafe.Add(a, uint32(L))) = 37
	ks = int64(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[44]))))
	*(*int64)(unsafe.Add(a, uint32(P))) = ks
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = J
	ha = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[45])))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = ha
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = V
	kt = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ku
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bB
	Fn2475(m, b+1584, b+88, b+72)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = J
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bC
	eB = int64(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[46]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = eB
	hb = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[47])))
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = hb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eB
	kv = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = kv
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bC
	Fn2475(m, b+1552, b+56, b+40)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	eC = int64(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[48]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = eC
	hc = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = hc
	bD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eC
	kw = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = kw
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bD
	Fn2475(m, b+1536, b+24, b+8)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	goto c
e:
	if bS != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = a8
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aN
	i2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = i7
	Fn1309(m, b+1776, l1, b+712, b+696, b+680)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
O:
	fG = 0
	fH = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(aN))) = 37
	*(*int32)(unsafe.Add(a, _consts[50])) = fH + -1
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = aA
	gU = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(aG))) = gU
	el = *(*int64)(unsafe.Add(a, uint32(aE)))
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(el)
	if uint32(base.I32_wrap_i64(el)) < 3 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = a8
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aN
	Fn3723(m, l1)
	a = m.M
P:
	*(*int64)(unsafe.Add(a, uint32(aM))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = aA
	em = int64(*(*uint8)(unsafe.Add(a, uint32(aH))))
	*(*int64)(unsafe.Add(a, uint32(aL))) = em
	gV = *(*float64)(unsafe.Add(a, uint32(aI)))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = gV
	if em != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = a8
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aN
	Fn3694(m, 42, 85048)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aQ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = hm
	Fn1523(m, b+2288, b+1464)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	ck = b + 2288
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aQ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	if 9218868437227405311 < base.I64_reinterpret_f64(bm)&9223372036854775807 {
		bE = 0
		goto R
	}
	c7 = float64(4.294967296e+09)
	b0 = base.F64_copysign(base.F64_sub(bm, base.F64_mul(base.F64_trunc(base.F64_mul(bm, float64(2.3283064365386963e-10))), c7)), bm)
	if base.F64_lt(b0, float64(0)) != 0 {
		goto S
	}
	c8 = b0
T:
	bE = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c8))
R:
	p = bE
	cl = bE
	goto w
S:
	c8 = base.F64_add(b0, c7)
	goto T
x:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aQ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = hp
	Fn1523(m, b+2272, b+1448)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	cm = b + 2272
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = aQ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	if 9218868437227405311 < base.I64_reinterpret_f64(bn)&9223372036854775807 {
		bF = 0
		goto U
	}
	c9 = float64(4.294967296e+09)
	b1 = base.F64_copysign(base.F64_sub(bn, base.F64_mul(base.F64_trunc(base.F64_mul(bn, float64(2.3283064365386963e-10))), c9)), bn)
	if base.F64_lt(b1, float64(0)) != 0 {
		goto V
	}
	da = b1
W:
	bF = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(da))
U:
	cn = bF
	r = bF
	goto A
V:
	da = base.F64_add(b1, c9)
	goto W
C:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	if 9218868437227405311 < base.I64_reinterpret_f64(bg)&9223372036854775807 {
		bG = 0
		goto X
	}
	dd = float64(4.294967296e+09)
	b2 = base.F64_copysign(base.F64_sub(bg, base.F64_mul(base.F64_trunc(base.F64_mul(bg, float64(2.3283064365386963e-10))), dd)), bg)
	if base.F64_lt(b2, float64(0)) != 0 {
		goto Y
	}
	de = b2
Z:
	bG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(de))
X:
	cp = bG
	w = bG
	goto D
Y:
	de = base.F64_add(b2, dd)
	goto Z
F:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	if 9218868437227405311 < base.I64_reinterpret_f64(bo)&9223372036854775807 {
		bH = 0
		goto aa
	}
	df = float64(4.294967296e+09)
	b3 = base.F64_copysign(base.F64_sub(bo, base.F64_mul(base.F64_trunc(base.F64_mul(bo, float64(2.3283064365386963e-10))), df)), bo)
	if base.F64_lt(b3, float64(0)) != 0 {
		goto ab
	}
	dg = b3
ac:
	bH = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dg))
aa:
	B = bH
	cs = bH
	goto G
ab:
	dg = base.F64_add(b3, df)
	goto ac
l:
	*(*float64)(unsafe.Add(a, uint32(l5))) = dj
	dR = 1
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = dR
	hN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = hN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	hO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = hP
	Fn3806(m, b+2192, b+1272, 159568, 1476944)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = dS
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = hQ
	if dS != 1 {
		aR = H
		aS = K
		goto d
	}
	gG = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	if base.F64_ne(gG, float64(0)) != 0 {
		aR = H
		aS = K
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	hR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = hS
	Fn3806(m, b+2640, b+1256, 148856, 1477016)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	if hT != 1 {
		goto ad
	}
	cv = b + 2640
ae:
	bp = *(*float64)(unsafe.Add(a, uint32(cv)))
	if base.F64_lt(base.F64_abs(bp), float64(9.223372036854776e+18)) == 0 {
		goto af
	}
	cw = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bp))
	aB = K
ag:
	if bI&cw != 0 {
		aR = H
		aS = aB
		goto d
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if eZ != 9 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	hW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = hX
	Fn1996(m, b+2160, b+1208)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = hZ
ai:
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	if h4 != 1 {
		goto aj
	}
	cx = b + 2640
ak:
	bq = *(*float64)(unsafe.Add(a, uint32(cx)))
	if base.F64_lt(base.F64_abs(bq), float64(9.223372036854776e+18)) == 0 {
		goto al
	}
	cy = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bq))
	bk = H
am:
	if bI&cy == 0 {
		goto an
	}
	aR = bk
	aS = aB
d:
	e3 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e3 != 0 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	Fn3694(m, 42, 85048)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	Fn3723(m, l1)
	a = m.M
	bI = cu
	dj = di
	goto l
g:
	eV = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2800)) = uint8(eV)
	*(*int64)(unsafe.Add(a, uint32(c)+2792)) = 0
	cu = 10256
	di = float64(10256)
	goto m
H:
	dO = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = dO
	dP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = dP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	hJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = hK
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dO
	Fn1559(m, b+4736, b+1304, 141624, b+1288, 1476872, 1)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = hM
	gF = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	*(*float64)(unsafe.Add(a, uint32(c)+2792)) = gF
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*uint8)(unsafe.Add(a, uint32(c)+2800)) = uint8(dQ)
	ct = 10262
	dh = float64(10262)
	if 2 < uint32(base.I32_wrap_i64(dQ)) {
		cu = ct
		di = dh
		goto m
	}
	bI = ct
	dj = dh
	goto l
n:
	ce = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = ce
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = f
	ff = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))) = uint8(ff)
	by = 0
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))) = by
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	Fn3723(m, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = ce
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = f
	d4 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3984)))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = d4
	gI = *(*float64)(unsafe.Add(a, uint32(c)+3976))
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = gI
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d4
	io = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = io
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = by
	Fn2475(m, b+2000, b+1016, b+1000)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = iq
	gJ = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[55]))) = gJ
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[56]))) = uint8(d5)
	ao = b + 2616
	if uint32(base.I32_wrap_i64(d5)) < 3 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	Fn3723(m, l1)
	a = m.M
ap:
	fh = *(*int32)(unsafe.Add(a, uint32(l9)+8))
	if fh == 7 {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = 4607182418800017408
ar:
	d6 = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = d6
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = f
	d7 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[56]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = d7
	gL = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[55])))
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = gL
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = f
	d8 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = d8
	gM = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = gM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	ir = *(*int64)(unsafe.Add(a, uint32(l10)))
	is = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	it = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = it
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = is
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = ir
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = d7
	iu = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	iv = *(*int64)(unsafe.Add(a, uint32(l9)))
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = iw
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = iv
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = iu
	Fn656(m, b+1968, l1, b+984, b+968, b+952, b+936)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
as:
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = f
	fj = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[59]))) = uint8(fj)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[60]))) = 0
	ap = c + 7344
	aq = c + 7336
	fk = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fk != 9 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	ix = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = iy
	Fn1996(m, b+1952, b+904)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	iz = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = iA
au:
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	if iF != 1 {
		goto av
	}
	cC = b + 2656
aw:
	br = *(*float64)(unsafe.Add(a, uint32(cC)))
	if base.F64_lt(base.F64_abs(br), float64(9.223372036854776e+18)) == 0 {
		goto ax
	}
	ar = C
	cD = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(br))
ay:
	*(*int64)(unsafe.Add(a, uint32(l9)+8)) = 2
	cE = cD & 13878
	if cE != 0 {
		goto az
	}
	dr = float64(0)
aA:
	*(*float64)(unsafe.Add(a, uint32(l9))) = dr
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	iI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = iJ
	Fn3806(m, b+1904, b+872, 148856, 1478312)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = d9
	iK = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = iK
	if d9 != 1 {
		goto aB
	}
	cF = b + 2656
aC:
	bs = *(*float64)(unsafe.Add(a, uint32(cF)))
	if base.F64_lt(base.F64_abs(bs), float64(9.223372036854776e+18)) == 0 {
		goto aD
	}
	cG = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bs))
	au = z
aE:
	if cG&13878|cE == 0 {
		W = h
		X = g
		Y = i
		Z = l
		aa = n
		ab = o
		ac = t
		ad = u
		ae = x
		af = y
		ag = au
		ah = ar
		S = ap
		T = aq
		P = ao
		ai = N
		aj = O
		U = A
		ak = B
		al = w
		j = c
		Q = s
		R = v
		J = f
		am = r
		L = q
		an = p
		V = k
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = f
	ea = int64(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = ea
	gN = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = gN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	ax = c + 912
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ax
	ay = c + 904
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ea
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = iN
	Fn3806(m, b+1872, b+840, 85752, 1478384)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = ec
	*(*int64)(unsafe.Add(a, uint32(l9)+8)) = eb
	*(*int64)(unsafe.Add(a, uint32(l9))) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = f
	ed = int64(*(*uint8)(unsafe.Add(a, uint32(ax))))
	gO = *(*float64)(unsafe.Add(a, uint32(ay)))
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = gO
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = ed
	if ed != 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	Fn3694(m, 42, 85048)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	goto b
an:
	fb = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if fb != 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	Fn3694(m, 42, 85048)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	goto b
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = hV
	Fn1523(m, b+2176, b+1240)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	cv = b + 2176
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	if 9218868437227405311 < base.I64_reinterpret_f64(bp)&9223372036854775807 {
		bJ = 0
		goto aH
	}
	dk = float64(4.294967296e+09)
	b4 = base.F64_copysign(base.F64_sub(bp, base.F64_mul(base.F64_trunc(base.F64_mul(bp, float64(2.3283064365386963e-10))), dk)), bp)
	if base.F64_lt(b4, float64(0)) != 0 {
		goto aI
	}
	dl = b4
aJ:
	bJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dl))
aH:
	cw = bJ
	aB = bJ
	goto ag
aI:
	dl = base.F64_add(b4, dk)
	goto aJ
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	h0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = h1
	Fn3806(m, b+2144, b+1224, 48512, 1477088)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = h3
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = h6
	Fn1523(m, b+2128, b+1192)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	cx = b + 2128
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	if 9218868437227405311 < base.I64_reinterpret_f64(bq)&9223372036854775807 {
		bK = 0
		goto aK
	}
	dm = float64(4.294967296e+09)
	b5 = base.F64_copysign(base.F64_sub(bq, base.F64_mul(base.F64_trunc(base.F64_mul(bq, float64(2.3283064365386963e-10))), dm)), bq)
	if base.F64_lt(b5, float64(0)) != 0 {
		goto aL
	}
	dn = b5
aM:
	bK = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dn))
aK:
	cy = bK
	bk = bK
	goto am
aL:
	dn = base.F64_add(b5, dm)
	goto aM
ao:
	dT = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = dT
	dU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = dU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	h7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = h8
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dT
	Fn1559(m, b+2112, b+1112, 148512, b+1096, 1477160, 1)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = ia
	dV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = dV
	dW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = dW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	ib = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ic
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dV
	Fn1559(m, b+2608, b+1080, 148528, b+1064, 1477232, 1)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = y
	id = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[61]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = id
	gH = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = gH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	e7 = 0
	e8 = *(*int32)(unsafe.Add(a, _consts[63]))
	cz = Fn3674(m, e7, 6)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, _consts[31]))
	cA = cz + e9
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(cA))) = e8 + 874
	dX = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = base.F64_convert_i32_u(cz)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ih
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = dX
	Fn667(m, b+2640, l1, b+1048, b+1032)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	N = aR
	O = aS
	goto n
aG:
	dY = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = dY
	dZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = dZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	ii = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ij
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dY
	Fn1559(m, b+2064, b+1176, 148512, b+1160, 1477520, 1)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = il
	d0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = d0
	d1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	im = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = im
	in = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = in
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = d0
	Fn1559(m, b+2032, b+1144, 148528, b+1128, 1477592, 1)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = d3
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = d2
	N = bk
	O = aB
	goto n
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = 2
	gK = *(*float64)(unsafe.Add(a, uint32(l9)))
	cB = base.I32_trunc_sat_f64_u(gK)
	if cB != 0 {
		goto aN
	}
	do = float64(0)
aO:
	*(*float64)(unsafe.Add(a, uint32(b)+2656)) = do
	if cB == 0 {
		goto as
	}
	goto ar
aN:
	do = float64(1)
	goto aO
at:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	iB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = iC
	Fn3806(m, b+1936, b+920, 48512, 1478240)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	iD = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = iE
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = iH
	Fn1523(m, b+1920, b+888)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	cC = b + 1920
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	if 9218868437227405311 < base.I64_reinterpret_f64(br)&9223372036854775807 {
		bL = 0
		goto aP
	}
	dp = float64(4.294967296e+09)
	b6 = base.F64_copysign(base.F64_sub(br, base.F64_mul(base.F64_trunc(base.F64_mul(br, float64(2.3283064365386963e-10))), dp)), br)
	if base.F64_lt(b6, float64(0)) != 0 {
		goto aQ
	}
	dq = b6
aR:
	bL = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dq))
aP:
	ar = bL
	cD = bL
	goto ay
aQ:
	dq = base.F64_add(b6, dp)
	goto aR
az:
	dr = float64(1)
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = iM
	Fn1523(m, b+1888, b+856)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	cF = b + 1888
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	if 9218868437227405311 < base.I64_reinterpret_f64(bs)&9223372036854775807 {
		bM = 0
		goto aS
	}
	ds = float64(4.294967296e+09)
	b7 = base.F64_copysign(base.F64_sub(bs, base.F64_mul(base.F64_trunc(base.F64_mul(bs, float64(2.3283064365386963e-10))), ds)), bs)
	if base.F64_lt(b7, float64(0)) != 0 {
		goto aT
	}
	dt = b7
aU:
	bM = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dt))
aS:
	cG = bM
	au = bM
	goto aE
aT:
	dt = base.F64_add(b7, ds)
	goto aU
aF:
	ee = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ee
	ef = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = iP
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ee
	Fn1559(m, b+1856, b+824, 85752, b+808, 1478456, 1)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = iR
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = f
	eg = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1200)))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = eg
	gP = *(*float64)(unsafe.Add(a, uint32(c)+1192))
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = gP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	aT = c + 1200
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aT
	aU = c + 1192
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = eg
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = iS
	Fn3806(m, b+1824, b+792, 96528, 1478528)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = ei
	*(*int64)(unsafe.Add(a, uint32(l10)+8)) = eh
	*(*int64)(unsafe.Add(a, uint32(l10))) = ei
	ej = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = ej
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = f
	ek = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1200)))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = ek
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = ej
	gQ = *(*float64)(unsafe.Add(a, uint32(c)+1192))
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = gQ
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = f
	iT = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1136)))
	gR = *(*float64)(unsafe.Add(a, uint32(c)+1128))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = gR
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = iT
	if ek != 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	Fn3694(m, 42, 85048)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	goto b
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = iX
	Fn1559(m, b+2576, b+776, 96528, b+760, 1478600, 1)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	cf = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = cf
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = f
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(c)+4064)))
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = cg
	b8 = *(*float64)(unsafe.Add(a, uint32(c)+4056))
	*(*float64)(unsafe.Add(a, uint32(l5))) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = cf
	*(*float64)(unsafe.Add(a, uint32(b)+2640)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = cg
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = b8
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = f
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))))
	du = *(*float64)(unsafe.Add(a, uint32(c)+4088))
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = base.I64_extend_i32_u(cH) & 255
	bl = l5 + 8
	be = c + 4064
	bf = c + 4056
	if cg == 1 {
		bh = b8
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = iZ
	Fn1523(m, b+1808, b+744)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	gS = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	bh = gS
aW:
	if base.F64_lt(base.F64_abs(bh), float64(9.223372036854776e+18)) == 0 {
		goto aX
	}
	cI = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bh))
	bv = i
aY:
	if cH&255 == 1 {
		bi = du
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = i1
	Fn1523(m, b+1792, b+728)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	gT = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	bi = gT
aZ:
	if base.F64_lt(base.F64_abs(bi), float64(9.223372036854776e+18)) == 0 {
		goto a0
	}
	cJ = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bi))
	bP = g
a1:
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 1
	dz = base.F64_convert_i32_s(cJ | cI)
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = dz
	cK = 1
	*(*uint8)(unsafe.Add(a, uint32(be))) = uint8(cK)
	*(*float64)(unsafe.Add(a, uint32(bf))) = dz
	fy = 0
	cL = *(*int32)(unsafe.Add(a, _consts[50]))
	cM = cL + cK
	*(*int32)(unsafe.Add(a, _consts[50])) = cM
	cN = b + 2584
	fz = *(*int32)(unsafe.Add(a, _consts[65]))
	if cL < fz {
		cR = cM
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	fA = 0
	cO = *(*int32)(unsafe.Add(a, _consts[50]))
	bQ = *(*int32)(unsafe.Add(a, _consts[65]))
	if cO <= bQ {
		cP = bQ
		goto a2
	}
	bR = bQ
a3:
	if bR != 0 {
		goto a4
	}
	bw = 8
a5:
	if bw < cO {
		bR = bw
		goto a3
	}
	*(*int32)(unsafe.Add(a, _consts[65])) = bw
	cP = bw
a2:
	fB = 0
	fC = *(*int32)(unsafe.Add(a, _consts[66]))
	cQ = Fn1423(m, fC, cP*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[66])) = cQ
	if cQ != 0 {
		goto a6
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	if 9218868437227405311 < base.I64_reinterpret_f64(bh)&9223372036854775807 {
		bN = 0
		goto a7
	}
	dv = float64(4.294967296e+09)
	b9 = base.F64_copysign(base.F64_sub(bh, base.F64_mul(base.F64_trunc(base.F64_mul(bh, float64(2.3283064365386963e-10))), dv)), bh)
	if base.F64_lt(b9, float64(0)) != 0 {
		goto a8
	}
	dw = b9
a9:
	bN = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dw))
a7:
	cI = bN
	bv = bN
	goto aY
a8:
	dw = base.F64_add(b9, dv)
	goto a9
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = v
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = k
	if 9218868437227405311 < base.I64_reinterpret_f64(bi)&9223372036854775807 {
		bO = 0
		goto ba
	}
	dx = float64(4.294967296e+09)
	ca = base.F64_copysign(base.F64_sub(bi, base.F64_mul(base.F64_trunc(base.F64_mul(bi, float64(2.3283064365386963e-10))), dx)), bi)
	if base.F64_lt(ca, float64(0)) != 0 {
		goto bb
	}
	dy = ca
bc:
	bO = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dy))
ba:
	cJ = bO
	bP = bO
	goto a1
bb:
	dy = base.F64_add(ca, dx)
	goto bc
o:
	fE = *(*int32)(unsafe.Add(a, _consts[66]))
	cS = fE + cR*164 + -164
	cT = b + 1516
	if cT == 0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(cS)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(cS))) = cT
	aD = cN
	aV = bP
	aW = bv
	aE = bl
	aF = be
	aG = bf
	aH = aT
	aI = aU
	aJ = ax
	aK = ay
	aX = au
	aY = ar
	aZ = ap
	a0 = aq
	aL = ao
	a1 = N
	a2 = O
	a3 = A
	a4 = B
	a5 = w
	a6 = c
	a7 = s
	a8 = v
	aA = f
	a9 = r
	aM = q
	ba = p
	aN = k
	bS = 0
	goto e
a6:
	fD = *(*int32)(unsafe.Add(a, _consts[50]))
	cR = fD
	goto o
a4:
	bw = bR << 1
	goto a5
bd:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	i8 = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = i8
	i9 = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = i9
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = a8
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aN
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(l10)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(l10)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = jd
	Fn1559(m, b+2592, b+664, 96528, b+648, 1492352, 1)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(aD))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = aA
	en = int64(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = en
	gW = *(*float64)(unsafe.Add(a, uint32(aK)))
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = gW
	if en != 0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = a8
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aN
	Fn3694(m, 42, 85048)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	goto b
be:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = a8
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aN
	je = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = jh
	Fn1559(m, b+2528, b+632, 85752, b+616, 1492424, 1)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	if bS == 0 {
		W = aD
		X = aV
		Y = aW
		Z = aE
		aa = aF
		ab = aG
		ac = aH
		ad = aI
		ae = aJ
		af = aK
		ag = aX
		ah = aY
		S = aZ
		T = a0
		P = aL
		ai = a1
		aj = a2
		U = a3
		ak = a4
		al = a5
		j = a6
		Q = a7
		R = a8
		J = aA
		am = a9
		L = aM
		an = ba
		V = aN
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = a8
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = aN
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = jj
	Fn3692(m, b+600)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	goto b
j:
	*(*int64)(unsafe.Add(a, uint32(L))) = 37
	ep = int64(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[69]))))
	*(*int64)(unsafe.Add(a, uint32(P))) = ep
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = J
	dC = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[70])))
	*(*float64)(unsafe.Add(a, uint32(b)+2608)) = dC
	if ep == 1 {
		bj = dC
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = V
	jm = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = jn
	Fn1523(m, b+1760, b+568)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	gX = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	bj = gX
bf:
	if base.F64_lt(base.F64_abs(bj), float64(9.223372036854776e+18)) == 0 {
		goto bg
	}
	cU = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bj))
	at = e
bh:
	jo = *(*int64)(unsafe.Add(a, uint32(U)))
	if jo == 1 {
		cW = l4
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = V
	cV = b + 1744
	jp = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = jq
	Fn1523(m, cV, b+552)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	cW = cV
bi:
	bt = *(*float64)(unsafe.Add(a, uint32(cW)))
	if base.F64_lt(base.F64_abs(bt), float64(9.223372036854776e+18)) == 0 {
		goto bj
	}
	av = d
	cX = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(bt))
bk:
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 1
	dH = base.F64_convert_i32_s(cX | cU)
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = dH
	fQ = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[69]))) = uint8(fQ)
	*(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[70]))) = dH
	fR = 7
	*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[71]))) = uint8(fR)
	*(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[72]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = V
	Fn3723(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ah
	jr = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = js
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = V
	jt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ju
	Fn3806(m, b+2512, b+536, 96992, 1497392)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	jv = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = jw
	jx = int64(*(*uint8)(unsafe.Add(a, uint32(j)+2800)))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = jx
	gY = *(*float64)(unsafe.Add(a, uint32(j)+2792))
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = gY
	jy = int64(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[44]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = jy
	gZ = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[45])))
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = gZ
	jz = int64(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[46]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = jz
	g0 = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[47])))
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = g0
	g1 = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[73])))
	jA = int64(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[74]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = jA
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = g1
	g2 = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = g2
	jB = int64(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[48]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = jB
	g3 = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[75])))
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = g3
	jC = int64(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[76]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = jC
	g4 = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[77])))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = g4
	jD = int64(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[78]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = jD
	jE = int64(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[79]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = jE
	g5 = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[80])))
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = g5
	eq = int64(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[81]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = eq
	g6 = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[82])))
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = g6
	if eq != 6 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = V
	jF = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = jG
	Fn1927(m, b+1728, b+440)
	a = m.M
	er = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	if 1 < uint64(er+-1) {
		goto bm
	}
	dI = *(*float64)(unsafe.Add(a, uint32(b)+1728))
	dJ = float64(0)
	if base.F64_gt(dI, dJ)|base.F64_lt(dI, dJ) == 1 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = V
	cY = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	cZ = 72
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(cY<<1)+uint32(_consts[84]))))
	bX = cY * 12
	bz = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[85])))
	fY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[86])))
	if uint32(fY) <= uint32(bz) {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[85]))) = bz + c0
	fZ = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*uint8)(unsafe.Add(a, uint32(fZ+int32(uint32(bz)>>4)))) = uint8(cZ)
	bx = bz
bo:
	bA = Q + bx
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = bx + 16
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(bA))) = c1
	*(*int64)(unsafe.Add(a, uint32(bA)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = V
	j0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = j1
	Fn3768(m, bx, c1, b+328)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bA))) = 1
	ew = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = ew
	ex = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ex
	ey = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ey
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(bx)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = V
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j3
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ew
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j4
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ey
	Fn1776(m, b+1680, b+312, b+296, b+280)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	g8 = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	dK = g8
	ez = j5
bp:
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = ez
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = dK
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = V
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = kb
	kc = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = kr
	Fn668(m, b+1616, l1, b+264, b+248, b+232, b+216, b+200, b+184, b+168, b+152, b+136, b+120, b+104)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	g9 = *(*float64)(unsafe.Add(a, uint32(b)+1616))
	c2 = Q + l1
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*uint8)(unsafe.Add(a, uint32(c2)+uint32(_consts[88]))) = uint8(eA)
	*(*float64)(unsafe.Add(a, uint32(c2)+uint32(_consts[89]))) = g9
	if uint32(base.I32_wrap_i64(eA)) < 3 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = V
	Fn3723(m, l1)
	a = m.M
	goto c
M:
	if bU&255 == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = V
	jk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = jl
	fN = Fn3680(m, b+584)
	a = m.M
	if fN == 0 {
		goto k
	}
	goto j
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = V
	if 9218868437227405311 < base.I64_reinterpret_f64(bj)&9223372036854775807 {
		bV = 0
		goto br
	}
	dD = float64(4.294967296e+09)
	cc = base.F64_copysign(base.F64_sub(bj, base.F64_mul(base.F64_trunc(base.F64_mul(bj, float64(2.3283064365386963e-10))), dD)), bj)
	if base.F64_lt(cc, float64(0)) != 0 {
		goto bs
	}
	dE = cc
bt:
	bV = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dE))
br:
	cU = bV
	at = bV
	goto bh
bs:
	dE = base.F64_add(cc, dD)
	goto bt
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = V
	if 9218868437227405311 < base.I64_reinterpret_f64(bt)&9223372036854775807 {
		bW = 0
		goto bu
	}
	dF = float64(4.294967296e+09)
	cd = base.F64_copysign(base.F64_sub(bt, base.F64_mul(base.F64_trunc(base.F64_mul(bt, float64(2.3283064365386963e-10))), dF)), bt)
	if base.F64_lt(cd, float64(0)) != 0 {
		goto bv
	}
	dG = cd
bw:
	bW = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(dG))
bu:
	av = bW
	cX = bW
	goto bk
bv:
	dG = base.F64_add(cd, dF)
	goto bw
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = V
	jS = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = jT
	Fn3806(m, b+2304, b+520, 86128, 1694960)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	eu = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = eu
	ev = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = V
	jU = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = jX
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eu
	jY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = jZ
	Fn2469(m, b+2336, b+504, b+488, b+472, b+456)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	goto bq
p:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = V
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = jK
	Fn3806(m, b+2320, b+408, 86128, 1506536)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	es = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = es
	et = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = V
	jL = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = jO
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = es
	jP = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = jQ
	Fn2469(m, b+1712, b+392, b+376, b+360, b+344)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	jR = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	g7 = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	dK = g7
	ez = jR
	goto bp
bm:
	if er == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = at
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = av
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = R
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = V
	jH = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = jI
	fT = Fn3680(m, b+424)
	a = m.M
	if fT == 0 {
		goto q
	}
	goto p
bn:
	f0 = Fn3696(m, c0, cZ)
	a = m.M
	bx = f0
	goto bo
J:
	c3 = int32(kx)
	m.G0 = b
	c4 = *(*int32)(unsafe.Add(a, uint32(c3+4)))
	bY = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = b + 1516
	c6 = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	if c6 == 0 {
		goto r
	}
	if c5 == 0 {
		goto r
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if f7 == c5 {
		goto bx
	}
	bZ = 0
by:
	if bZ != 0 {
		f8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
		f9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
		ga = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
		gb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
		hd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
		gc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
		gd = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
		ge = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
		gf = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
		gg = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
		gh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
		gi = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
		gj = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
		gk = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
		gl = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
		gm = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
		gn = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
		gp = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
		gq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
		gr = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
		gs = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
		gt = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
		gu = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
		gv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
		gw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
		gx = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
		gy = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
		gz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
		gA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
		gB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
		ci = bZ
		e = gA
		d = gB
		h = gz
		g = gy
		i = gx
		l = gw
		n = gv
		o = gu
		t = gt
		u = gs
		x = gr
		y = gq
		z = gp
		C = gn
		D = gm
		E = gl
		G = gk
		H = gj
		K = gi
		aw = gg
		as = gh
		az = gf
		aO = ge
		aP = gd
		aQ = gc
		bb = hd
		aC = gb
		bd = ga
		bc = f9
		bu = f8
		cj = c4
		goto s
	}
	Fn21(m, bY, c4)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	bZ = c6
	goto by
}
func Fn780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var S, fT, b, bZ, j, i, k, n, o, q, r, u, w, ar, au, a6 int32
	var a7, a8, a9, b0, fU, fV, b1, b2, bj, ba, fW, fX, fY, fZ, D, f0 int32
	var bb, b3, b4, f1, b5, f2, b6, b7, f3, E, z, U, f4, bk, b8, bl int32
	var ag, f5, b9, ca, cb, aj, f6, f7, cc, cd, f8, f9, ga, gb, gc, gd int32
	var ge, gf, gg, ce, cf, gh, cg, ch, gi, gj, gk, gl, gm, ci, cj, gn int32
	var gp, ck, bm, bn, a2, cl, gq, gr, cm, gs, cn, gt, co, cp, d, f int32
	var g, e, c, h, cq, gu, gv, cr, gw, cs, bc, gx, gy, ct, gz, gA int32
	var gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, bd, gL, gM, cu, gN, gO int32
	var gP, gQ, gR, gS, gT, gU, gV, gW, gX, ak, gY, gZ, g0, g1, g2, cv int32
	var bo, aS, av, cw, bp, g3, g4, g5, g6, g7, g8, g9, as, ha, hb, hc int32
	var hd, l, aw, bq, cx, ah, al, he, hf, hg, hh, hi, br, ax, aT, hj int32
	var hk, hl, hm, hn, ho, hp, be, ao, hq, hr, hs, p, ht, hu, hv, cy int32
	var cz, hw, hx, hy, hz, hA, hB, hC, hD, bs, hE, hF, hG, bt, ae, ay int32
	var cA, bu, az, aU, cB, bv, hH, hI, hJ, hK, hL, hM, hN, V, bw, aA int32
	var aV, hO, hP, hQ, cC, hR, hS, hT, hU, ap, cD, cE, hV, s, t, F int32
	var af, hW, hX, hY, hZ, cF, bx, aB, aW, cG, by, h0, h1, h2, cH, h3 int32
	var h4, h5, h6, h7, v, bz, aC, aX, h8, h9, ia, cI, ib, ic, id, ie int32
	var a3, x, cJ, cK, ig, ih, ii, ij, bA, G, am, bB, ik, il, cL, bC int32
	var aY, aD, cM, cN, bD, im, in, io, ip, iq, ir, is, it, C, cO, bE int32
	var aZ, aE, cP, cQ, bF, iu, iv, iw, ix, iy, iz, iA, iB, H, cR, cS int32
	var iC, A, B, cT, bG, a0, aF, aq, cU, cV, bH, iD, iE, iF, iG, iH int32
	var iI, iJ, T, iK, bI, iL, iM, iN, iO, iP, iQ, iR, iS, cW, iT, cX int32
	var cY, iU, iV, iW, iX, iY, cZ, iZ, i0, bJ, i1, i2, i3, W, X, Y int32
	var Z, aa, ab, ac, ad, i4, i5, I, J, K, L, N, O, P, Q, R int32
	var c0, c1, i6, c2, c3, i7, i8, i9, ja, jb, jc, jd, je, jf, jg, jh int32
	var ji, jj, jk, jl, jm, jn, jo, c4, jp, c5, c6, jq, jr, c7, c8, bK int32
	var c9, da, js, bL, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE int32
	var jF, jG, jH, jI int32
	var y, db, dc, dd, de, jJ, jK, jL, jM, df, jN, jO, jP, jQ, jR, dg int64
	var dh, di, jS, jT, jU, dj, dk, dl, bf, jV, dm, jW, jX, jY, dn, do int64
	var dp, jZ, j0, j1, j2, dq, j3, j4, j5, dr, ds, dt, du, j6, j7, j8 int64
	var j9, ka, kb, dv, dw, dx, dy, bM, kc, kd, ke, kf, kg, dz, dA, bN int64
	var kh, ki, kj, kk, kl, km, kn, dB, ko, kp, kq, dC, dD, kr, ks, kt int64
	var ku, kv, kw, dE, dF, kx, ky, dG, dH, kz, kA, dI, dJ, kB, kC, dK int64
	var kD, kE, dL, kF, kG, dM, dN, kH, kI, kJ, kK, dO, dP, kL, kM, dQ int64
	var dR, kN, kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, aG, kZ, k0 int64
	var k1, k2, k3, k4, k5, k6, k7, k8, k9, la, lb, lc, ld, le, lf, lg int64
	var dS, dT, lh, dU, li, lj, lk, ll, lm, dV, dW, ln, lo, dX, lp, lq int64
	var dY, dZ, d0, lr, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC, bO int64
	var aH, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR int64
	var lS, lT, lU, d1, d2, lV, d3, lW, lX, lY, lZ, l4, d4, d5, l5, l6 int64
	var d6, l7, l8, l9, ma, mb, mc, md, me, mf, mg, mh, mi, d7, d8, mj int64
	var mk, ml, mm, mn, mo, mp, mq, mr, ms, mt, mu, mv, mw, mx, my, d9 int64
	var mz, mA, mB, mC, mD, ea, mE, mF, mG, aI, mH, mI, mJ, mK, mL, mM int64
	var mN, mO, mP, mQ, mR, mS, mT, mU, mV, mW, mX, mY, eb, ec, mZ, ed int64
	var m0, m1, m2, m3, m4, m5, m6, aJ, m7, bP, ee, m8, m9, bQ, na, nb int64
	var nc, nd, ne, nf, ng, nh, ni, nj, nk, nl, nm, nn, no, np, ef, eg int64
	var nq, nr, ns, nt, eh, nu, nv, nw, nx, ny, ei, nz, nA, nB, nC, nD int64
	var aK, nE, nF, nG, nH, nI, nJ, nK, nL, nM, nN, nO, nP, nQ, nR, nS int64
	var nT, nU, nV, ej, nW, nX, ek, nY, nZ, n0, n1, n2, n3, n4, bR, aL int64
	var n5, n6, n7, n8, n9, oa, ob, oc, od, oe, of, og, oh, oi, oj, ok int64
	var ol, om, el, em, on, en, oo, op, oq, or, os, eo, ep, ot, ou, ov int64
	var ow, eq, er, ox, oy, es, et, oz, oA, oB, oC, oD, oE, oF, oG, oH int64
	var oI, oJ, oK, oL, oM, eu, aM, ev, ew, oN, oO, oP, oQ, oR, oS, oT int64
	var oU, oV, oW, oX, oY, oZ, o0, o1, o2, o3, o4, o5, o6, o7, o8, o9 int64
	var ex, aN, ey, ez, pa, pb, pc, pd, pe, pf, pg, ph, pi, pj, pk, pl int64
	var pm, pn, po, pp, pq, pr, ps, pt, pu, eA, eB, pv, pw, px, py, eC int64
	var aO, eD, eE, pz, eF, pA, pB, pC, pD, pE, pF, pG, pH, pI, pJ, pK int64
	var pL, pM, pN, pO, pP, pQ, pR, pS, pT, pU, pV, pW, bg, eG, eH, pX int64
	var pY, eI, pZ, eJ, eK, p0, p1, p2, p3, p4, p5, eL, eM, p6, p7, p8 int64
	var p9, qa, qb, bh, eN, qc, qd, eO, eP, qe, qf, qg, qh, bS, qi, qj int64
	var qk, ql, qm, eQ, eR, eS, eT, qn, qo, qp, qq, qr, qs, qt, qu, qv int64
	var eU, eV, qw, qx, qy, qz, qA, qB, qC, eW, qD, qE, qF, qG, qH, eX int64
	var qI, qJ, qK, qL, qM, qN, qO, qP, qQ, qR, qS, qT, qU, qV, qW, qX int64
	var qY, eY, eZ, e0, qZ, q0, q1, q2, q3, q4, e1, e2, e3, q5, q6, q7 int64
	var q8, q9, ra, rb, e4, rc, rd, re, rf, bi, e5, rg, rh, ri, rj, e6 int64
	var e7, rk, rl, bT, rm, rn, ro, rp, rq, rr, rs, rt, ru, rv, rw, rx int64
	var ry, rz, rA, e8, rB, rC, rD, rE, rF, rG, rH, rI int64
	var rJ, rK, e9, fa, fb, bU, fc, fd, rL, rM, fe, ff, rN, rO, fg, rP float64
	var fh, fi, fj, fk, rQ, fl, fm, fn, fo, at, rR, rS, rT, rU, fp, fq float64
	var fr, rV, bV, rW, rX, a4, fs, ft, rY, rZ, fu, fv, r0, r1, ai, r2 float64
	var bW, aP, r3, r4, fw, r5, bX, fx, fy, bY, aQ, a1, r6, r7, r8, a5 float64
	var fz, fA, r9, an, sa, aR, sb, sc, fB, fC, sd, se, fD, fE, fF, fG float64
	var fH, fI, sf, sg, sh, si, sj, fJ, sk, sl, fK, fL, fM, fN, fO, fP float64
	var fQ, fR, fS, sm, sn float64
	_, _, _, _, _, _ = gp, gq, hc, he, iV, i4
	S = 0
	fT = m.G0
	b = fT - 7440
	m.G0 = b
	bZ = -1
	j = S
	i = S
	k = S
	n = S
	o = S
	q = S
	r = S
	u = S
	w = S
	ar = S
	au = S
	a6 = S
	a7 = S
	a8 = S
	a9 = S
	b0 = S
aP:
	if bZ == 1 {
		d = ar
		f = au
		g = a6
		e = a7
		c = a8
		h = a9
		cq = b0
		goto V
	}
	if 33030144 <= uint32(b+5248) {
		goto W
	}
	fU = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(fU-(b+5248)) < 131073 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = a9
	Fn1427(m, b+5248)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
W:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = a9
	b1 = int32(*(*uint8)(unsafe.Add(a, _consts[144])))
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(b1<<1)+uint32(_consts[84]))))
	bj = b1 * 12
	ba = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[85])))
	fW = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[86])))
	if uint32(fW) <= uint32(ba) {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[85]))) = ba + b2
	fX = *(*int32)(unsafe.Add(a, _consts[87]))
	fY = 37
	*(*uint8)(unsafe.Add(a, uint32(fX+int32(uint32(ba)>>4)))) = uint8(fY)
	D = ba
aR:
	f0 = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(f0+D))) = l1
	bb = D + 32
	b3 = 0
aS:
	b4 = 0
	f1 = *(*int32)(unsafe.Add(a, _consts[31]))
	b5 = f1 + bb
	*(*uint8)(unsafe.Add(a, uint32(b5+-16))) = uint8(b4)
	db = 0
	*(*int64)(unsafe.Add(a, uint32(b5+-24))) = db
	f2 = *(*int32)(unsafe.Add(a, _consts[31]))
	b6 = f2 + bb
	*(*uint8)(unsafe.Add(a, uint32(b6))) = uint8(b4)
	*(*int64)(unsafe.Add(a, uint32(b6+-8))) = db
	b7 = b3 + 2
	if 2 != b7 {
		bb = bb + 32
		b3 = b7
		goto aS
	}
	f3 = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, uint32(f3+D)+4)) = 2
	E = *(*int32)(unsafe.Add(a, _consts[31]))
	z = E + D
	rJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(z)+24)) = rJ
	dc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(z)+32)) = uint8(dc)
	U = l2 + 8
	if uint32(base.I32_wrap_i64(dc)) < 3 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = D
	Fn3723(m, D)
	a = m.M
aT:
	rK = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(z)+8)) = rK
	dd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(z)+16)) = uint8(dd)
	if uint32(base.I32_wrap_i64(dd)) < 3 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = D
	Fn3723(m, D)
	a = m.M
aU:
	de = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(de+-1) {
		goto aV
	}
	e9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	fa = float64(0)
	if base.F64_gt(e9, fa)|base.F64_lt(e9, fa) == 1 {
		goto X
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
o:
	m.G0 = b + 7440
	return
h:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	rH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = rH
	rI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = rI
	goto o
Y:
	goto aW
a:
	jr = int32(m.ExcTag)
	rG = int64(m.ExcVals[0])
	m.ExcPending = 0
	if jr == 0 {
		goto aX
	}
	m.ExcPending = 1
aY:
	return
V:
	if cq != 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	gu = 0
	gv = *(*int32)(unsafe.Add(a, _consts[63]))
	cr = Fn3674(m, gu, 6)
	a = m.M
	gw = *(*int32)(unsafe.Add(a, _consts[31]))
	cs = cr + gw
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(cs))) = gv + 249
	*(*int64)(unsafe.Add(a, uint32(f))) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	fg = base.F64_convert_i32_u(cr)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = fg
	Fn1511(m, b+5200, 2)
	a = m.M
	rP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	bc = c + base.I32_trunc_sat_f64_u(rP)
	gx = 6
	*(*uint8)(unsafe.Add(a, uint32(bc)+16)) = uint8(gx)
	*(*float64)(unsafe.Add(a, uint32(bc)+24)) = fg
	gy = 1
	*(*uint16)(unsafe.Add(a, uint32(bc))) = uint16(gy)
	ct = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[145])))
	if ct != 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	gz = Fn3774(m, 146448)
	a = m.M
	dq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[146]))) = dq
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[147]))) = base.F64_convert_i32_u(gz)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = j5
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = dq
	Fn2020(m, b+4760, b+2800, 1063520, b+2784)
	a = m.M
	gA = m.ExcPending
	if gA != 0 {
		goto a
	}
a1:
	dr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116]))) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117]))) = ds
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = ds
	Fn3806(m, b+5232, b+2768, 146416, 1063592)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
	gC = *(*int32)(unsafe.Add(a, uint32(f)))
	if gC != 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	Fn3694(m, 42, 85048)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	goto h
aQ:
	fZ = Fn3696(m, b2, 37)
	a = m.M
	D = fZ
	goto aR
X:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = 37
	bk = *(*int32)(unsafe.Add(a, uint32(z)))
	fb = base.F64_convert_i32_u(bk)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = fb
	b8 = E + bk
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+880)))
	bU = *(*float64)(unsafe.Add(a, uint32(b8)+872))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[148]))) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149]))) = base.I64_extend_i32_u(bl) & 255
	ag = b + 5240
	if 1 < uint32((bl+-1)&255) {
		goto a3
	}
	fc = float64(0)
	if base.F64_gt(bU, fc)|base.F64_lt(bU, fc) == 1 {
		goto g
	}
a4:
	b9 = *(*int32)(unsafe.Add(a, uint32(z)))
	fd = base.F64_convert_i32_u(b9)
	ca = b9
a5:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = fd
	cb = E + ca
	df = int64(*(*uint8)(unsafe.Add(a, uint32(cb)+896)))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = df
	rL = *(*float64)(unsafe.Add(a, uint32(cb)+888))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = rL
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	aj = b + 5208
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = df
	jN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+2960)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = jP
	Fn2481(m, b+5216, b+2960, b+2944)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	if f7 != 0 {
		goto a6
	}
	rM = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	if base.I32_trunc_sat_f64_u(rM) == 0 {
		goto a7
	}
a6:
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jR
	goto o
aV:
	if de == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = D
	jJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = jK
	f4 = Fn3680(m, b+2992)
	a = m.M
	if f4 == 0 {
		goto g
	}
	goto X
a3:
	if bl&255 == 0 {
		fd = fb
		ca = bk
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = D
	jL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = jM
	f5 = Fn3680(m, b+2976)
	a = m.M
	if f5 != 0 {
		goto g
	}
	goto a4
a7:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = 37
	cc = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = base.F64_convert_i32_u(cc)
	cd = E + cc
	f8 = 2
	*(*uint8)(unsafe.Add(a, uint32(cd)+880)) = uint8(f8)
	*(*int64)(unsafe.Add(a, uint32(cd)+872)) = 4607182418800017408
	f9 = *(*int32)(unsafe.Add(a, _consts[150]))
	if f9 != 0 {
		fe = float64(73720)
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = D
	ga = Fn1810(m)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	fe = base.F64_convert_i32_u(ga)
a8:
	dg = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = dg
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = fe
	dh = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[151]))) = dh
	di = 4684239767087349760
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[152]))) = di
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = dg
	jS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = jS
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = dh
	Fn1777(m, b+4904, b+2928, b+2912, 597382131)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	jT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = jU
	gd = *(*int32)(unsafe.Add(a, _consts[150]))
	if gd != 0 {
		ff = float64(73720)
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = D
	ge = Fn1810(m)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	ff = base.F64_convert_i32_u(ge)
a9:
	dj = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = dj
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = ff
	dk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[155]))) = dk
	dl = 4684239767087349760
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[156]))) = dl
	bf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[157]))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = dj
	jV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = jV
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bf
	Fn1780(m, b+4840, b+2896, b+2880, b+2864, 597382131)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = 37
	ce = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = base.F64_convert_i32_u(ce)
	cf = E + ce
	dm = int64(*(*uint8)(unsafe.Add(a, uint32(cf)+912)))
	rN = *(*float64)(unsafe.Add(a, uint32(cf)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = rN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = dm
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = dm
	jW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = jW
	Fn3806(m, b+5168, b+2848, 85736, 1160072)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = 37
	cg = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = base.F64_convert_i32_u(cg)
	jX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = jY
	ch = E + cg
	dn = int64(*(*uint8)(unsafe.Add(a, uint32(ch)+912)))
	rO = *(*float64)(unsafe.Add(a, uint32(ch)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = rO
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = dn
	if dn != 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = D
	Fn3694(m, 42, 85048)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	goto h
ba:
	do = 7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = do
	dp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = D
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = j0
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = do
	Fn1559(m, b+4824, b+2832, 85736, b+2816, 1160144, 1)
	a = m.M
	gj = m.ExcPending
	if gj != 0 {
		goto a
	}
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = j2
	gk = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = D
	Fn776(m, b+4792, gk)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	gm = 0
	ci = *(*int32)(unsafe.Add(a, _consts[50]))
	cj = ci + 1
	*(*int32)(unsafe.Add(a, _consts[50])) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = gm
	gn = *(*int32)(unsafe.Add(a, _consts[65]))
	if ci < gn {
		cn = cj
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = D
	gp = 0
	ck = *(*int32)(unsafe.Add(a, _consts[50]))
	bm = *(*int32)(unsafe.Add(a, _consts[65]))
	if ck <= bm {
		cl = bm
		goto bb
	}
	bn = bm
bc:
	if bn != 0 {
		goto bd
	}
	a2 = 8
be:
	if a2 < ck {
		bn = a2
		goto bc
	}
	*(*int32)(unsafe.Add(a, _consts[65])) = a2
	cl = a2
bb:
	gq = 0
	gr = *(*int32)(unsafe.Add(a, _consts[66]))
	cm = Fn1423(m, gr, cl*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[66])) = cm
	if cm != 0 {
		goto bf
	}
	Fn2089(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	gt = *(*int32)(unsafe.Add(a, _consts[66]))
	co = gt + cn*164 + -164
	cp = b + 3012
	if cp == 0 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(co))) = cp
	d = aj
	f = ag
	g = U
	e = z
	c = E
	h = D
	cq = 0
	goto V
bf:
	gs = *(*int32)(unsafe.Add(a, _consts[50]))
	cn = gs
	goto Z
bd:
	a2 = bn << 1
	goto be
bg:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	eY = 37
	*(*int64)(unsafe.Add(a, uint32(f))) = eY
	c0 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = base.F64_convert_i32_u(c0)
	c1 = c + c0
	i6 = 2
	*(*uint8)(unsafe.Add(a, uint32(c1)+880)) = uint8(i6)
	eZ = 0
	*(*int64)(unsafe.Add(a, uint32(c1)+872)) = eZ
	*(*int64)(unsafe.Add(a, uint32(d))) = eY
	c2 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = base.F64_convert_i32_u(c2)
	c3 = c + c2
	e0 = int64(*(*uint8)(unsafe.Add(a, uint32(c3)+912)))
	sl = *(*float64)(unsafe.Add(a, uint32(c3)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = sl
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = e0
	if e0 != eZ {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	Fn3694(m, 42, 85048)
	a = m.M
	i7 = m.ExcPending
	if i7 != 0 {
		goto a
	}
	goto h
b:
	i4 = 0
	i5 = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = i5 + -1
	I = W
	J = i
	K = X
	L = Y
	N = Z
	O = aa
	P = ab
	Q = ac
	R = ad
	goto p
i:
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	aw = base.I32_wrap_i64(d0)
	bq = aw & -129
	rV = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	cx = base.I32_trunc_sat_f64_u(rV)
	ah = c + cx
	bV = base.F64_convert_i32_u(cx)
	al = u
bi:
	lr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = lr
	ls = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = ls
	he = base.B2i32(aw != 72)
	if aw != 72 {
		goto bj
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 1
	hf = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = base.F64_convert_i32_u(hf)
bk:
	lx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	if lx != 1 {
		goto aa
	}
	ly = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	if ly != 1 {
		goto aa
	}
	rW = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	rX = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	if base.F64_lt(rW, rX) != 0 {
		goto ab
	}
	p = al
q:
	md = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = md
	me = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = me
	ht = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	if ht != 72 {
		goto bl
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 1
	rZ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	hu = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(rZ))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = base.F64_convert_i32_u(hu)
bm:
	fu = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	fv = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	if d8 != 1 {
		goto bn
	}
	if d7 != 1 {
		goto d
	}
	if base.F64_ne(fu, fv) != 0 {
		goto d
	}
r:
	hA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	if hA != 72 {
		goto bo
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = 1
	r0 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	hB = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(r0))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = base.F64_convert_i32_u(hB)
	bs = b + 5168
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = 1
	r1 = *(*float64)(unsafe.Add(a, uint32(bs)))
	ai = base.F64_add(r1, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = ai
	if d0&4294967295 != 72 {
		goto bp
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = 1
	hE = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = base.F64_convert_i32_u(hE)
	bt = b + 5096
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = 1
	r2 = *(*float64)(unsafe.Add(a, uint32(bt)))
	bW = base.F64_add(r2, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = bW
	if base.F64_ge(ai, float64(1)) == 0 {
		s = q
		t = r
		aQ = ai
		goto c
	}
	if base.F64_ge(bW, float64(0)) == 0 {
		s = q
		t = r
		aQ = ai
		goto c
	}
	ae = q
	ay = r
	aP = bW
bq:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	if cA != 72 {
		goto br
	}
	if base.F64_lt(ai, float64(4.294967296e+09)) == 0 {
		goto bs
	}
	az = base.I32_trunc_sat_f64_u(ai)
	aU = ay
bt:
	if 2147483646 < uint32(az) {
		goto ae
	}
	if base.F64_ne(ai, base.F64_convert_i32_u(az)) != 0 {
		goto ae
	}
	r3 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	cB = base.I32_trunc_sat_f64_u(r3)
	bv = c + cB
	hH = *(*int32)(unsafe.Add(a, uint32(bv)))
	if uint32(hH) <= uint32(az) {
		goto s
	}
	hI = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	if uint32(hI) <= uint32(az) {
		goto s
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	aI = *(*int64)(unsafe.Add(a, uint32(c+hJ+az<<3)))
	if aI == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(aI) {
		goto bu
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = aI
t:
	ec = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = ec
	mZ = *(*int64)(unsafe.Add(a, uint32(b)+4088))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = mZ
	if base.I32_wrap_i64(ec) != 0 {
		goto bv
	}
	ed = 72
	*(*int64)(unsafe.Add(a, uint32(b)+4064)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+4056)) = base.F64_convert_i32_u(cB)
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ed
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = m0
	Fn2157(m, b+4072, b+1648, az)
	a = m.M
	hN = m.ExcPending
	if hN != 0 {
		goto a
	}
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+4080))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = m1
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+4072))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = m2
bv:
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = m4
	V = aU
u:
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = m6
	if aw != 72 {
		goto bw
	}
	if base.F64_gt(aP, float64(-1)) == 0 {
		goto af
	}
	if base.F64_lt(aP, float64(4.294967296e+09)) == 0 {
		goto af
	}
	aA = base.I32_trunc_sat_f64_u(aP)
	aV = ae
bx:
	if 2147483646 < uint32(aA) {
		goto ag
	}
	if base.F64_ne(aP, base.F64_convert_i32_u(aA)) != 0 {
		goto ag
	}
	hO = *(*int32)(unsafe.Add(a, uint32(ah)))
	if uint32(hO) <= uint32(aA) {
		goto j
	}
	hP = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if uint32(hP) <= uint32(aA) {
		goto j
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	aJ = *(*int64)(unsafe.Add(a, uint32(c+hQ+aA<<3)))
	if aJ == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(aJ) {
		goto by
	}
	bQ = 1
	bX = base.F64_reinterpret_i64(aJ)
ah:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = bQ
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = bX
	ap = aV
v:
	fx = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	ef = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	fy = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	eg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	if eg != 1 {
		goto bz
	}
	if ef != 1 {
		goto e
	}
	if base.F64_ne(fx, fy) != 0 {
		goto e
	}
	s = ap
	t = V
	aQ = ai
c:
	F = n
	af = o
	a1 = aQ
bA:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = 4607182418800017408
	eh = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = eh
	nu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	if nu != eh {
		goto bB
	}
	r6 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	if base.F64_ge(r6, float64(1)) != 0 {
		goto ai
	}
	W = j
	X = k
	Y = F
	Z = af
	aa = s
	ab = t
	ac = p
	ad = l
	goto b
aZ:
	hc = 0
	hd = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = hd + -1
	dY = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = dY
	dZ = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = dZ
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = dZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = 1
	I = j
	J = i
	K = k
	L = n
	N = o
	O = q
	P = r
	Q = u
	R = w
	goto p
a0:
	*(*uint16)(unsafe.Add(a, uint32(bc)+6)) = uint16(ct)
	goto a1
a2:
	dt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = dt
	du = 4684270828290834432
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = du
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = j7
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = dt
	Fn1559(m, b+4744, b+2752, 84520, b+2736, 1161944, 1)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = j9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	ka = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = kb
	Fn3806(m, b+4712, b+2720, 146416, 1063664)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = dw
	dx = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = dx
	dy = 4645181540655955968
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = dx
	Fn1779(m, b+5112, b+2704, b+2688)
	a = m.M
	gG = m.ExcPending
	if gG != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = bM
	kc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = kc
	if 1 < uint64(bM+-1) {
		goto bC
	}
	fh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	fi = float64(0)
	if base.F64_gt(fh, fi)|base.F64_lt(fh, fi) == 1 {
		goto aj
	}
w:
	bN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = bN
	kh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = kh
	if 1 < uint64(bN+-1) {
		goto bD
	}
	fj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	fk = float64(0)
	if base.F64_gt(fj, fk)|base.F64_lt(fj, fk) == 1 {
		goto ak
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	kv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = kw
	Fn3806(m, b+4584, b+2528, 146416, 1063880)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = dF
	kx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = ky
	Fn2475(m, b+5080, b+2512, b+2496)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	dG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = dG
	dH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[173]))) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	kz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = kA
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = dG
	Fn2471(m, b+5064, b+2480, b+2464)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	dI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[174]))) = dI
	dJ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[175]))) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	kB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = kC
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = dI
	Fn2471(m, b+5048, b+2448, b+2432)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	if 1 < uint64(dK+-1) {
		goto bE
	}
	fl = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	fm = float64(0)
	if base.F64_gt(fl, fm)|base.F64_lt(fl, fm) == 1 {
		goto al
	}
	W = j
	X = k
	Y = n
	Z = o
	aa = q
	ab = r
	ac = u
	ad = w
	goto b
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	kf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = kg
	Fn3806(m, b+4680, b+2656, 3048, 1162016)
	a = m.M
	gI = m.ExcPending
	if gI != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[177])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = dz
	goto w
bC:
	if bM == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	kd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = ke
	gH = Fn3680(m, b+2672)
	a = m.M
	if gH == 0 {
		goto w
	}
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	kk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = kl
	Fn3806(m, b+4664, b+2624, 146416, 1063736)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	km = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = kn
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	Fn1511(m, b+5096, 2)
	a = m.M
	rQ = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	bd = c + base.I32_trunc_sat_f64_u(rQ)
	gL = 195
	*(*uint8)(unsafe.Add(a, uint32(bd)+16)) = uint8(gL)
	*(*int64)(unsafe.Add(a, uint32(bd)+24)) = 4684270828290834432
	gM = 1
	*(*uint16)(unsafe.Add(a, uint32(bd))) = uint16(gM)
	cu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180])))
	if cu != 0 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	gN = Fn3774(m, 146472)
	a = m.M
	dB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[181]))) = dB
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[182]))) = base.F64_convert_i32_u(gN)
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	ko = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = kq
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = dB
	Fn2020(m, b+4632, b+2608, 1063808, b+2592)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
bG:
	dC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[183]))) = dC
	dD = 4645181540655955968
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[184]))) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	kr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = ks
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = dC
	kt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = ku
	Fn1778(m, b+4600, b+2576, b+2560, b+2544)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	goto x
bD:
	if bN == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	ki = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = kj
	gJ = Fn3680(m, b+2640)
	a = m.M
	if gJ == 0 {
		goto x
	}
	goto ak
bF:
	*(*uint16)(unsafe.Add(a, uint32(bd)+6)) = uint16(cu)
	goto bG
al:
	dL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	if 1 < uint64(dL+-1) {
		goto bH
	}
	fn = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	fo = float64(0)
	if base.F64_gt(fn, fo)|base.F64_lt(fn, fo) == 1 {
		goto am
	}
	W = j
	X = k
	Y = n
	Z = o
	aa = q
	ab = r
	ac = u
	ad = w
	goto b
bE:
	if dK == 0 {
		W = j
		X = k
		Y = n
		Z = o
		aa = q
		ab = r
		ac = u
		ad = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	kD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = kE
	gU = Fn3680(m, b+2416)
	a = m.M
	if gU == 0 {
		W = j
		X = k
		Y = n
		Z = o
		aa = q
		ab = r
		ac = u
		ad = w
		goto b
	}
	goto al
am:
	dM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[185]))) = dM
	dN = 4684238942453628928
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[186]))) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	kH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = kI
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = dM
	Fn2496(m, b+4536, b+2384, b+2368)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = kK
	dO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))) = dO
	dP = 4684238942453628928
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[190]))) = dP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	kL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = kM
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = dO
	Fn2496(m, b+5016, b+2352, b+2336)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	dQ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = dQ
	dR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = dR
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = dQ
	ak = w
	at = float64(0)
bI:
	kN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = kO
	gY = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	if gY != 72 {
		goto bJ
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 1
	rR = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	gZ = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(rR))))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = base.F64_convert_i32_u(gZ)
bK:
	kT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	if kT != 1 {
		goto an
	}
	kU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	if kU != 1 {
		goto an
	}
	rS = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	rT = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	if base.F64_lt(rS, rT) == 0 {
		l = ak
		goto i
	}
bL:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	if cv != 72 {
		goto bM
	}
	if base.F64_gt(at, float64(-1)) == 0 {
		goto ao
	}
	if base.F64_lt(at, float64(4.294967296e+09)) == 0 {
		goto ao
	}
	aS = ak
	av = base.I32_trunc_sat_f64_u(at)
bN:
	if 2147483646 < uint32(av) {
		goto ap
	}
	if base.F64_ne(at, base.F64_convert_i32_u(av)) != 0 {
		goto ap
	}
	rU = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	cw = base.I32_trunc_sat_f64_u(rU)
	bp = c + cw
	g3 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if uint32(g3) <= uint32(av) {
		goto y
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	if uint32(g4) <= uint32(av) {
		goto y
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	aG = *(*int64)(unsafe.Add(a, uint32(c+g5+av<<3)))
	if aG == 0 {
		goto y
	}
	if 18444492273895866367 < uint64(aG) {
		goto bO
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = aG
z:
	dT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = dT
	lh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = lh
	if base.I32_wrap_i64(dT) != 0 {
		goto bP
	}
	dU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = dU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = base.F64_convert_i32_u(cw)
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = dU
	li = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = li
	Fn2157(m, b+4456, b+2176, av)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	lj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[194])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = lk
bP:
	ll = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = lm
	as = aS
A:
	dV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[195]))) = dV
	dW = 4684270828290834432
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[196]))) = dW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	ln = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = lo
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = dV
	Fn2497(m, b+4376, b+2160, b+2144)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197])))
	if 1 < uint64(dX+-1) {
		goto bQ
	}
	fp = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[198])))
	fq = float64(0)
	if base.F64_gt(fp, fq)|base.F64_lt(fp, fq) == 1 {
		l = as
		goto i
	}
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = 1
	fr = base.F64_add(at, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = fr
	ak = as
	at = fr
	goto bI
bH:
	if dL == 0 {
		W = j
		X = k
		Y = n
		Z = o
		aa = q
		ab = r
		ac = u
		ad = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	kF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = kG
	gV = Fn3680(m, b+2400)
	a = m.M
	if gV == 0 {
		W = j
		X = k
		Y = n
		Z = o
		aa = q
		ab = r
		ac = u
		ad = w
		goto b
	}
	goto am
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	kP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = kQ
	Fn2465(m, b+4488, b+2320)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	kR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[200])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = kS
	goto bK
an:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	kV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = kY
	g1 = Fn3800(m, b+2304, b+2288)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	if g1 != -1 {
		l = ak
		goto i
	}
	goto bL
y:
	dS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = dS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = dS
	goto z
bM:
	if cv&-129 != 67 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = k8
	Fn1679(m, b+4408, b+2240, b+2224)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = k9
	la = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = la
	as = ak
	goto A
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	if base.F64_gt(at, float64(0)) != 0 {
		goto bS
	}
	bo = 0
bT:
	aS = bo
	av = bo
	goto bN
bS:
	bo = -1
	goto bT
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = k2
	Fn2471(m, b+4424, b+2208, b+2192)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = k4
	as = aS
	goto A
bO:
	if aG&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = u
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = aS
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aG)), float64(2.251799813685248e+15))
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[191]))) = int64(uint64(aG)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aG))
	goto z
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	lb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = le
	Fn2471(m, b+4392, b+2272, b+2256)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	lf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = lg
	as = ak
	goto A
bQ:
	if dX == 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = as
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	lp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = lp
	lq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = lq
	hb = Fn3680(m, b+2128)
	a = m.M
	if hb != 0 {
		l = as
		goto i
	}
	goto aq
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	lt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = lt
	lu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = lu
	Fn2465(m, b+4344, b+2112)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	lv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = lv
	lw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = lw
	goto bk
ab:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	if aw != 72 {
		goto bU
	}
	if bO != 1 {
		goto B
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	if base.F64_gt(a4, float64(-1)) == 0 {
		goto ar
	}
	if base.F64_lt(a4, float64(4.294967296e+09)) == 0 {
		goto ar
	}
	ax = base.I32_trunc_sat_f64_u(a4)
	aT = al
bV:
	if 2147483646 < uint32(ax) {
		goto as
	}
	if base.F64_ne(a4, base.F64_convert_i32_u(ax)) != 0 {
		goto as
	}
	hj = *(*int32)(unsafe.Add(a, uint32(ah)))
	if uint32(hj) <= uint32(ax) {
		goto C
	}
	hk = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if uint32(hk) <= uint32(ax) {
		goto C
	}
	hl = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	aH = *(*int64)(unsafe.Add(a, uint32(c+hl+ax<<3)))
	if aH == 0 {
		goto C
	}
	if 18444492273895866367 < uint64(aH) {
		goto bW
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = aH
D:
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = d2
	lV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = lV
	if base.I32_wrap_i64(d2) != 0 {
		goto bX
	}
	d3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[211]))) = d3
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[212]))) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = d3
	lW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[212])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = lW
	Fn2157(m, b+4312, b+1968, ax)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	lX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = lX
	lY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = lY
bX:
	lZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = lZ
	l4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = l4
	be = 1
	ao = aT
E:
	d4 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[215]))) = d4
	d5 = 4684270828290834432
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[216]))) = d5
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	l5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = l5
	l6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = l6
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = d5
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = d4
	Fn2497(m, b+4232, b+1952, b+1936)
	a = m.M
	hq = m.ExcPending
	if hq != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217])))
	if 1 < uint64(d6+-1) {
		goto bY
	}
	fs = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[218])))
	ft = float64(0)
	if base.F64_gt(fs, ft)|base.F64_lt(fs, ft) == 1 {
		p = ao
		goto q
	}
at:
	if be != 0 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	l9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ma
	Fn1523(m, b+4200, b+272)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	mb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = mb
	mc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = mc
bZ:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = 1
	rY = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = base.F64_add(rY, float64(1))
	al = ao
	goto bi
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	lz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = lz
	lA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = lA
	lB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = lB
	lC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = lC
	hh = Fn3800(m, b+2096, b+2080)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	if hh != -1 {
		p = al
		goto q
	}
	goto ab
C:
	d1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = d1
	goto D
B:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	lP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = lS
	Fn2471(m, b+4248, b+2032, b+2016)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto a
	}
	lT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = lT
	lU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = lU
	be = base.B2i32(base.I32_wrap_i64(bO) == 1)
	ao = al
	goto E
bU:
	if bq != 67 {
		goto B
	}
	if bO != 1 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	lJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = lJ
	lK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = lK
	lL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = lL
	lM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = lM
	Fn1679(m, b+4264, b+2064, b+2048)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto a
	}
	lN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[223])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = lN
	lO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = lO
	be = 1
	ao = al
	goto E
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	if base.F64_gt(a4, float64(0)) != 0 {
		goto b0
	}
	br = 0
b1:
	ax = br
	aT = br
	goto bV
b0:
	br = -1
	goto b1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	lD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = lD
	lE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = lE
	lF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = lF
	lG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = lG
	Fn2471(m, b+4280, b+2000, b+1984)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	lH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = lH
	lI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = lI
	be = 1
	ao = aT
	goto E
bW:
	if aH&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = aT
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aH)), float64(2.251799813685248e+15))
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[209]))) = int64(uint64(aH)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aH))
	goto D
bY:
	if d6 == 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = l8
	hr = Fn3680(m, b+1920)
	a = m.M
	if hr != 0 {
		p = ao
		goto q
	}
	goto at
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	mf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = mg
	Fn2465(m, b+4184, b+1904)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto a
	}
	mh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = mi
	goto bm
d:
	mn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = mo
	if aw != 72 {
		goto b2
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = 1
	hx = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = base.F64_convert_i32_u(hx)
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	mt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = mw
	hz = Fn3804(m, b+1840, b+1824)
	a = m.M
	if hz == 0 {
		s = q
		t = r
		aQ = at
		goto c
	}
	goto r
bn:
	cy = base.I32_wrap_i64(d7)
	cz = base.I32_wrap_i64(d8)
	if cz&-129 != 67 {
		goto b4
	}
	if cy&-129 == 67 {
		goto b5
	}
b4:
	if cz != cy {
		goto d
	}
	if base.I32_trunc_sat_f64_u(fu) != base.I32_trunc_sat_f64_u(fv) {
		goto d
	}
	goto r
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	mj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = mm
	hw = Fn3787(m, b+1888, b+1872)
	a = m.M
	if hw != 0 {
		goto r
	}
	goto d
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	mp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = mq
	Fn2465(m, b+4168, b+1856)
	a = m.M
	hy = m.ExcPending
	if hy != 0 {
		goto a
	}
	mr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = ms
	goto b3
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	mx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = mx
	my = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = my
	Fn2465(m, b+4152, b+1808)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = d9
	mz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = mz
	if d9 == 1 {
		bs = b + 5168
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	mA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = mB
	Fn1523(m, b+4136, b+1792)
	a = m.M
	hD = m.ExcPending
	if hD != 0 {
		goto a
	}
	bs = b + 4136
	goto ac
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	mC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = mD
	Fn2465(m, b+4120, b+1776)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = ea
	mE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = mE
	if ea == 1 {
		bt = b + 5096
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	mF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = mG
	Fn1523(m, b+4104, b+1760)
	a = m.M
	hG = m.ExcPending
	if hG != 0 {
		goto a
	}
	bt = b + 4104
	goto ad
b6:
	s = ap
	t = V
	aQ = ai
	goto c
s:
	eb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+4088)) = eb
	goto t
br:
	if cA&-129 != 67 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	mN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = mO
	mP = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = mQ
	Fn1679(m, b+4024, b+1712, b+1696)
	a = m.M
	hL = m.ExcPending
	if hL != 0 {
		goto a
	}
	mR = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = mS
	V = ay
	goto u
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	if base.F64_gt(ai, float64(0)) != 0 {
		goto b8
	}
	bu = 0
b9:
	az = bu
	aU = bu
	goto bt
b8:
	bu = -1
	goto b9
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	mH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = mH
	mI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = mK
	Fn2471(m, b+4040, b+1680, b+1664)
	a = m.M
	hK = m.ExcPending
	if hK != 0 {
		goto a
	}
	mL = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = mM
	V = aU
	goto u
bu:
	if aI&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = ae
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = aU
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = 4
		*(*float64)(unsafe.Add(a, uint32(b+4088))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aI)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = int64(uint64(aI)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+4088)) = base.F64_convert_i32_u(base.I32_wrap_i64(aI))
	goto t
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	mT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = mT
	mU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = mU
	mV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = mV
	mW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = mW
	Fn2471(m, b+4008, b+1744, b+1728)
	a = m.M
	hM = m.ExcPending
	if hM != 0 {
		goto a
	}
	mX = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = mY
	V = ay
	goto u
bw:
	if bq != 67 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	ne = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = nh
	Fn1679(m, b+3944, b+1600, b+1584)
	a = m.M
	hT = m.ExcPending
	if hT != 0 {
		goto a
	}
	ni = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = nj
	ap = ae
	goto v
af:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	if base.F64_gt(aP, float64(0)) != 0 {
		goto cb
	}
	bw = 0
cc:
	aA = bw
	aV = bw
	goto bx
cb:
	bw = -1
	goto cc
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	na = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = nd
	Fn2471(m, b+5000, b+1568, b+1552)
	a = m.M
	hS = m.ExcPending
	if hS != 0 {
		goto a
	}
	ap = aV
	goto v
j:
	ee = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = ee
	*(*float64)(unsafe.Add(a, uint32(b)+3960)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ee
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = m8
	Fn2157(m, b+3976, b+1536, aA)
	a = m.M
	hR = m.ExcPending
	if hR != 0 {
		goto a
	}
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	r5 = *(*float64)(unsafe.Add(a, uint32(b)+3976))
	bQ = m9
	bX = r5
	goto ah
by:
	if aJ&4398046511104 == 0 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	cC = b + 3992
	*(*int64)(unsafe.Add(a, uint32(cC)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(cC))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aJ)), float64(2.251799813685248e+15))
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	r4 = *(*float64)(unsafe.Add(a, uint32(b)+3992))
	bP = m7
	fw = r4
ce:
	if base.I32_wrap_i64(bP) != 0 {
		bQ = bP
		bX = fw
		goto ah
	}
	goto j
cd:
	bP = int64(uint64(aJ)>>43) & 255
	fw = base.F64_convert_i32_u(base.I32_wrap_i64(aJ))
	goto ce
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	nk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = nn
	Fn2471(m, b+3928, b+1632, b+1616)
	a = m.M
	hU = m.ExcPending
	if hU != 0 {
		goto a
	}
	no = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = no
	np = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = np
	ap = ae
	goto v
e:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = 1
	bY = base.F64_add(aP, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = bY
	if base.F64_ge(bY, float64(0)) != 0 {
		ae = ap
		ay = V
		aP = bY
		goto bq
	}
	goto b6
bz:
	cD = base.I32_wrap_i64(ef)
	cE = base.I32_wrap_i64(eg)
	if cE&-129 != 67 {
		goto cf
	}
	if cD&-129 == 67 {
		goto cg
	}
cf:
	if cE != cD {
		goto e
	}
	if base.I32_trunc_sat_f64_u(fx) != base.I32_trunc_sat_f64_u(fy) {
		goto e
	}
	s = ap
	t = V
	aQ = ai
	goto c
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = V
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	nq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = nq
	nr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = nr
	ns = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = nt
	hV = Fn3787(m, b+1520, b+1504)
	a = m.M
	if hV != 0 {
		s = ap
		t = V
		aQ = ai
		goto c
	}
	goto e
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235]))) = 0
	ei = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = ei
	nz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	if nz != ei {
		goto ch
	}
	r7 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	if base.F64_ge(r7, float64(0)) != 0 {
		goto au
	}
	W = j
	X = k
	Y = F
	Z = af
	aa = s
	ab = t
	ac = p
	ad = l
	goto b
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	nv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = nv
	nw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = nw
	nx = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ny
	hW = Fn3800(m, b+1488, b+1472)
	a = m.M
	hX = m.ExcPending
	if hX != 0 {
		goto a
	}
	if 0 < hW {
		W = j
		X = k
		Y = F
		Z = af
		aa = s
		ab = t
		ac = p
		ad = l
		goto b
	}
	goto ai
au:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	if cF != 72 {
		goto ci
	}
	if base.F64_gt(a1, float64(-1)) == 0 {
		goto av
	}
	if base.F64_lt(a1, float64(4.294967296e+09)) == 0 {
		goto av
	}
	aB = base.I32_trunc_sat_f64_u(a1)
	aW = af
cj:
	if 2147483646 < uint32(aB) {
		goto aw
	}
	if base.F64_ne(a1, base.F64_convert_i32_u(aB)) != 0 {
		goto aw
	}
	r8 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	cG = base.I32_trunc_sat_f64_u(r8)
	by = c + cG
	h0 = *(*int32)(unsafe.Add(a, uint32(by)))
	if uint32(h0) <= uint32(aB) {
		goto F
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(by)+8))
	if uint32(h1) <= uint32(aB) {
		goto F
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(by)+4))
	aK = *(*int64)(unsafe.Add(a, uint32(c+h2+aB<<3)))
	if aK == 0 {
		goto F
	}
	if 18444492273895866367 < uint64(aK) {
		goto ck
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = aK
G:
	nW = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = nW
	nX = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = nX
	h6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if h6 != 0 {
		goto cl
	}
	ek = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+3880)) = base.F64_convert_i32_u(cG)
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ek
	nY = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = nY
	Fn2157(m, b+3896, b+1328, aB)
	a = m.M
	h7 = m.ExcPending
	if h7 != 0 {
		goto a
	}
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = n0
cl:
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = n1
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = n2
	v = aW
H:
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = n4
	bR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	if aw != 72 {
		goto cm
	}
	if bR != 1 {
		goto I
	}
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	if base.F64_gt(a5, float64(-1)) == 0 {
		goto ax
	}
	if base.F64_lt(a5, float64(4.294967296e+09)) == 0 {
		goto ax
	}
	aC = base.I32_trunc_sat_f64_u(a5)
	aX = F
cn:
	if 2147483646 < uint32(aC) {
		goto ay
	}
	if base.F64_ne(a5, base.F64_convert_i32_u(aC)) != 0 {
		goto ay
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if uint32(h8) <= uint32(aC) {
		goto J
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if uint32(h9) <= uint32(aC) {
		goto J
	}
	ia = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	aL = *(*int64)(unsafe.Add(a, uint32(c+ia+aC<<3)))
	if aL == 0 {
		goto J
	}
	if 18444492273895866367 < uint64(aL) {
		goto co
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = aL
K:
	em = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = em
	on = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = on
	if base.I32_wrap_i64(em) != 0 {
		goto cp
	}
	en = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = en
	*(*float64)(unsafe.Add(a, uint32(b)+3784)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = en
	oo = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = oo
	Fn2157(m, b+3800, b+1216, aC)
	a = m.M
	ie = m.ExcPending
	if ie != 0 {
		goto a
	}
	op = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = op
	oq = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = oq
cp:
	or = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = or
	os = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = os
	a3 = 1
	x = aX
L:
	fz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	eo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	fA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	ep = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	if ep != 1 {
		goto cq
	}
	if eo != 1 {
		goto k
	}
	if base.F64_eq(fz, fA) != 0 {
		goto M
	}
k:
	eq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = eq
	er = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = er
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = er
	ox = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = oy
	ih = Fn3804(m, b+1136, b+1120)
	a = m.M
	if ih == 0 {
		goto cr
	}
	es = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = es
	et = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = et
	oz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = oz
	oA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = oA
	ii = Fn3804(m, b+1104, b+1088)
	a = m.M
	if ii != 0 {
		W = j
		X = k
		Y = x
		Z = v
		aa = s
		ab = t
		ac = p
		ad = l
		goto b
	}
cr:
	ij = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	bA = a3
	G = j
	am = k
	bB = base.B2i32(ij == 1)
az:
	if bB&1 != 0 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	oB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = oC
	Fn1523(m, b+3688, b+1072)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	oD = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = oD
	oE = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = oE
cs:
	oF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = oF
	oG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = oG
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = 1
	r9 = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	an = base.F64_add(r9, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = an
	if bA&1 != 0 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	oH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = oI
	Fn1523(m, b+3672, b+1056)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = oK
ct:
	oL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = oM
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = 1
	sa = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	aR = base.F64_add(sa, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = aR
	if base.F64_lt(aR, float64(0)) != 0 {
		A = G
		B = am
		goto f
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	if cL != 72 {
		goto cu
	}
	if base.F64_gt(an, float64(-1)) == 0 {
		goto aA
	}
	if base.F64_lt(an, float64(4.294967296e+09)) == 0 {
		goto aA
	}
	aY = am
	aD = base.I32_trunc_sat_f64_u(an)
cv:
	if 2147483646 < uint32(aD) {
		goto aB
	}
	if base.F64_ne(an, base.F64_convert_i32_u(aD)) != 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	sb = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	cM = base.I32_trunc_sat_f64_u(sb)
	cN = *(*int32)(unsafe.Add(a, _consts[31]))
	bD = cN + cM
	im = *(*int32)(unsafe.Add(a, uint32(bD)))
	if uint32(im) <= uint32(aD) {
		goto cw
	}
	in = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	if uint32(aD) < uint32(in) {
		goto cx
	}
cw:
	eu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = eu
l:
	ip = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	if ip != 0 {
		goto cy
	}
	ew = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+3640)) = base.F64_convert_i32_u(cM)
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ew
	oN = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = oN
	Fn2157(m, b+3656, b+944, aD)
	a = m.M
	iq = m.ExcPending
	if iq != 0 {
		goto a
	}
	oO = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = oO
	oP = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = oP
cy:
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = oQ
	oR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = oR
	C = aY
N:
	o8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = o8
	o9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = o9
	cO = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	if cO != 72 {
		goto cz
	}
	if base.F64_gt(aR, float64(-1)) == 0 {
		goto aC
	}
	if base.F64_lt(aR, float64(4.294967296e+09)) == 0 {
		goto aC
	}
	aZ = G
	aE = base.I32_trunc_sat_f64_u(aR)
cA:
	if 2147483646 < uint32(aE) {
		goto aD
	}
	if base.F64_ne(aR, base.F64_convert_i32_u(aE)) != 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	sc = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	cP = base.I32_trunc_sat_f64_u(sc)
	cQ = *(*int32)(unsafe.Add(a, _consts[31]))
	bF = cQ + cP
	iu = *(*int32)(unsafe.Add(a, uint32(bF)))
	if uint32(iu) <= uint32(aE) {
		goto cB
	}
	iv = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	if uint32(aE) < uint32(iv) {
		goto cC
	}
cB:
	ex = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = ex
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = ex
m:
	ix = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	if ix != 0 {
		goto cD
	}
	ez = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+3576)) = base.F64_convert_i32_u(cP)
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ez
	pa = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = pa
	Fn2157(m, b+3592, b+832, aE)
	a = m.M
	iy = m.ExcPending
	if iy != 0 {
		goto a
	}
	pb = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = pb
	pc = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = pc
cD:
	pd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = pd
	pe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = pe
	H = aZ
O:
	fB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	eA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	fC = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	eB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	if eB != 1 {
		goto cE
	}
	if eA != 1 {
		A = H
		B = C
		goto f
	}
	if base.F64_eq(fB, fC) != 0 {
		goto P
	}
	A = H
	B = C
f:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	if cT != 72 {
		goto cF
	}
	if base.F64_gt(an, float64(-1)) == 0 {
		goto aE
	}
	if base.F64_lt(an, float64(4.294967296e+09)) == 0 {
		goto aE
	}
	a0 = i
	aF = base.I32_trunc_sat_f64_u(an)
cG:
	if 2147483646 < uint32(aF) {
		goto aF
	}
	if base.F64_ne(an, base.F64_convert_i32_u(aF)) != 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	aq = b + 3528
	sd = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	cU = base.I32_trunc_sat_f64_u(sd)
	cV = *(*int32)(unsafe.Add(a, _consts[31]))
	bH = cV + cU
	iD = *(*int32)(unsafe.Add(a, uint32(bH)))
	if uint32(iD) <= uint32(aF) {
		goto cH
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	if uint32(aF) < uint32(iE) {
		goto cI
	}
cH:
	eC = 0
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = eC
	*(*int64)(unsafe.Add(a, uint32(aq))) = eC
n:
	eE = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = eE
	pz = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = pz
	if base.I32_wrap_i64(eE) != 0 {
		goto cJ
	}
	eF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	*(*float64)(unsafe.Add(a, uint32(b)+3496)) = base.F64_convert_i32_u(cU)
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = eF
	pA = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = pA
	Fn2157(m, b+3512, b+624, aF)
	a = m.M
	iG = m.ExcPending
	if iG != 0 {
		goto a
	}
	pB = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = pC
cJ:
	pD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = pE
	T = a0
Q:
	bg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = bg
	eG = 4684273577069903872
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = bg
	eH = 4684274126825717760
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = eH
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	pX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = pX
	pY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = pY
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eG
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eH
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bg
	Fn2486(m, b+3432, b+608, b+592, b+576)
	a = m.M
	iK = m.ExcPending
	if iK != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = eI
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = pZ
	bI = base.I32_wrap_i64(eI)
	if bI < 6 {
		goto R
	}
	se = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	if base.B2i32(bI == 7)&base.B2i32(base.I32_trunc_sat_f64_u(se) == 0) != 0 {
		goto R
	}
	if bI|128 == 195 {
		goto R
	}
	eJ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = eJ
	eK = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = eK
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = p0
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = p1
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eK
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eJ
	Fn1765(m, b+3384, b+560, b+544)
	a = m.M
	iL = m.ExcPending
	if iL != 0 {
		goto a
	}
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = p2
	p3 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = p3
cK:
	eL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = eL
	eM = 4684238942453628928
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = eM
	p6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = p6
	p7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = p7
	Fn1710(m, b+3352, b+528, b+512)
	a = m.M
	iM = m.ExcPending
	if iM != 0 {
		goto a
	}
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = p8
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = p9
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	qa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = qa
	qb = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = qb
	Fn3806(m, b+3320, b+496, 84520, 1162088)
	a = m.M
	iN = m.ExcPending
	if iN != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = bh
	eN = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = bh
	if 1 < uint64(bh+-1) {
		goto cL
	}
	fD = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	fE = float64(0)
	if base.F64_gt(fD, fE)|base.F64_lt(fD, fE) == 1 {
		goto aG
	}
S:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = bS
	qi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = qi
	if 1 < uint64(bS+-1) {
		goto cM
	}
	fF = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	fG = float64(0)
	if base.F64_gt(fF, fG)|base.F64_lt(fF, fG) == 1 {
		goto aH
	}
T:
	cW = *(*int32)(unsafe.Add(a, uint32(g)))
	if cW != 33 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	qr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = qr
	qs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = qs
	Fn1896(m, b+3224, b+352)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	qt = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = qt
	qu = *(*int64)(unsafe.Add(a, uint32(b)+3224))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = qu
	iT = Fn3786(m, b+336, 26696, 8)
	a = m.M
	fI = base.F64_convert_i32_s(iT)
cO:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = fI
	qv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = qv
	eU = 2
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = eU
	sf = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	if base.F64_eq(sf, float64(0)) != 0 {
		goto cP
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = 37
	cX = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = base.F64_convert_i32_u(cX)
	cY = c + cX
	eV = int64(*(*uint8)(unsafe.Add(a, uint32(cY)+896)))
	sg = *(*float64)(unsafe.Add(a, uint32(cY)+888))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = sg
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = eV
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = eV
	qw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = qw
	qx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	qy = *(*int64)(unsafe.Add(a, uint32(l2)))
	qz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = qz
	qA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = qA
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = qy
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = qx
	Fn2484(m, b+3208, b+320, b+304, b+288)
	a = m.M
	iU = m.ExcPending
	if iU != 0 {
		goto a
	}
cP:
	iV = 0
	iW = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = iW + -1
	qB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = qB
	qC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = qC
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = 2
	I = A
	J = T
	K = B
	L = x
	N = v
	O = s
	P = t
	Q = p
	R = l
	goto p
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	nA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = nC
	nD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = nD
	hY = Fn3800(m, b+1456, b+1440)
	a = m.M
	hZ = m.ExcPending
	if hZ != 0 {
		goto a
	}
	if 0 < hY {
		W = j
		X = k
		Y = F
		Z = af
		aa = s
		ab = t
		ac = p
		ad = l
		goto b
	}
	goto au
F:
	ej = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = ej
	goto G
ci:
	if cF&-129 != 67 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	nK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = nL
	nM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = nN
	Fn1679(m, b+3848, b+1392, b+1376)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	nO = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = nP
	v = af
	goto H
av:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	if base.F64_gt(a1, float64(0)) != 0 {
		goto cR
	}
	bx = 0
cS:
	aB = bx
	aW = bx
	goto cj
cR:
	bx = -1
	goto cS
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	nE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = nF
	nG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = nG
	nH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = nH
	Fn2471(m, b+3864, b+1360, b+1344)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	nI = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = nI
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = nJ
	v = aW
	goto H
ck:
	if aK&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = F
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = aW
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = s
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = t
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
		cH = b + 3912
		*(*int64)(unsafe.Add(a, uint32(cH)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cH))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aK)), float64(2.251799813685248e+15))
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = int64(uint64(aK)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3912)) = base.F64_convert_i32_u(base.I32_wrap_i64(aK))
	goto G
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = af
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = nQ
	nR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = nT
	Fn2471(m, b+3832, b+1424, b+1408)
	a = m.M
	h5 = m.ExcPending
	if h5 != 0 {
		goto a
	}
	nU = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = nV
	v = af
	goto H
J:
	el = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = el
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = el
	goto K
I:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	oh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = oh
	oi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ok
	Fn2471(m, b+3736, b+1280, b+1264)
	a = m.M
	id = m.ExcPending
	if id != 0 {
		goto a
	}
	ol = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = ol
	om = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = om
	a3 = base.B2i32(base.I32_wrap_i64(bR) == 1)
	x = F
	goto L
cm:
	if bq != 67 {
		goto I
	}
	if bR != 1 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	ob = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = oe
	Fn1679(m, b+3752, b+1312, b+1296)
	a = m.M
	ic = m.ExcPending
	if ic != 0 {
		goto a
	}
	of = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = of
	og = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = og
	a3 = 1
	x = F
	goto L
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	if base.F64_gt(a5, float64(0)) != 0 {
		goto cT
	}
	bz = 0
cU:
	aC = bz
	aX = bz
	goto cn
cT:
	bz = -1
	goto cU
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = n5
	n6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = n8
	Fn2471(m, b+3768, b+1248, b+1232)
	a = m.M
	ib = m.ExcPending
	if ib != 0 {
		goto a
	}
	n9 = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = n9
	oa = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = oa
	a3 = 1
	x = aX
	goto L
co:
	if aL&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = aX
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = v
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = s
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = t
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
		cI = b + 3816
		*(*int64)(unsafe.Add(a, uint32(cI)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(cI))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aL)), float64(2.251799813685248e+15))
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = int64(uint64(aL)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3816)) = base.F64_convert_i32_u(base.I32_wrap_i64(aL))
	goto K
M:
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	if i1 == 1 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	qN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = qN
	qO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = qO
	Fn1523(m, b+3192, b+1168)
	a = m.M
	i2 = m.ExcPending
	if i2 != 0 {
		goto a
	}
	qP = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = qP
	qQ = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = qQ
cV:
	qR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = qR
	qS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = qS
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118]))) = 1
	sj = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	fJ = base.F64_add(sj, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119]))) = fJ
	if a3 != 0 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	qT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = qT
	qU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = qU
	Fn1523(m, b+3176, b+1152)
	a = m.M
	i3 = m.ExcPending
	if i3 != 0 {
		goto a
	}
	qV = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = qV
	qW = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = qW
cW:
	qX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = qX
	qY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = qY
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122]))) = 1
	sk = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123]))) = base.F64_add(sk, float64(-1))
	F = x
	af = v
	a1 = fJ
	goto bA
cq:
	cJ = base.I32_wrap_i64(eo)
	cK = base.I32_wrap_i64(ep)
	if cK&-129 != 67 {
		goto cX
	}
	if cJ&-129 == 67 {
		goto cY
	}
cX:
	if cK != cJ {
		goto k
	}
	if base.I32_trunc_sat_f64_u(fz) != base.I32_trunc_sat_f64_u(fA) {
		goto k
	}
	goto M
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	ot = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ot
	ou = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ou
	ov = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ov
	ow = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ow
	ig = Fn3787(m, b+1200, b+1184)
	a = m.M
	if ig != 0 {
		goto M
	}
	goto k
P:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59]))) = 4607182418800017408
	eW = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236]))) = eW
	qD = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	if qD != eW {
		goto cZ
	}
	sh = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	if base.F64_ge(sh, float64(1)) != 0 {
		goto aI
	}
	W = H
	X = C
	Y = x
	Z = v
	aa = s
	ab = t
	ac = p
	ad = l
	goto b
cu:
	if cL&-129 != 67 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	oW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = oW
	oX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = oX
	oY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = oY
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = oZ
	Fn1679(m, b+3624, b+1008, b+992)
	a = m.M
	is = m.ExcPending
	if is != 0 {
		goto a
	}
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = o0
	o1 = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = o1
	C = am
	goto N
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	if base.F64_gt(an, float64(0)) != 0 {
		goto c1
	}
	bC = 0
c2:
	aY = bC
	aD = bC
	goto cv
c1:
	bC = -1
	goto c2
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	oS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = oV
	Fn2471(m, b+4984, b+976, b+960)
	a = m.M
	ir = m.ExcPending
	if ir != 0 {
		goto a
	}
	C = aY
	goto N
cx:
	io = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	aM = *(*int64)(unsafe.Add(a, uint32(cN+io+aD<<3)))
	if aM == 0 {
		ev = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = ev
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = ev
		goto l
	}
	if !(18444492273895866367 < uint64(aM)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = aM
		goto l
	}
	if aM&4398046511104 != 0 {
		Fn3675(m, b+4968, aM)
		a = m.M
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = int64(uint64(aM)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aM))
	goto l
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	o2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = o2
	o3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = o3
	o4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = o4
	o5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = o5
	Fn2471(m, b+3608, b+1040, b+1024)
	a = m.M
	it = m.ExcPending
	if it != 0 {
		goto a
	}
	o6 = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = o6
	o7 = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = o7
	C = am
	goto N
cz:
	if cO&-129 != 67 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	pj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = pj
	pk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = pk
	pl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = pl
	pm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = pm
	Fn1679(m, b+3560, b+896, b+880)
	a = m.M
	iA = m.ExcPending
	if iA != 0 {
		goto a
	}
	pn = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = pn
	po = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = po
	H = G
	goto O
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	if base.F64_gt(aR, float64(0)) != 0 {
		goto c4
	}
	bE = 0
c5:
	aZ = bE
	aE = bE
	goto cA
c4:
	bE = -1
	goto c5
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	pf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = pf
	pg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = pg
	ph = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ph
	pi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = pi
	Fn2471(m, b+4952, b+864, b+848)
	a = m.M
	iz = m.ExcPending
	if iz != 0 {
		goto a
	}
	H = aZ
	goto O
cC:
	iw = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	aN = *(*int64)(unsafe.Add(a, uint32(cQ+iw+aE<<3)))
	if aN == 0 {
		ey = 0
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = ey
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = ey
		goto m
	}
	if !(18444492273895866367 < uint64(aN)) {
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = aN
		goto m
	}
	if aN&4398046511104 != 0 {
		Fn3675(m, b+4936, aN)
		a = m.M
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = int64(uint64(aN)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = base.F64_convert_i32_u(base.I32_wrap_i64(aN))
	goto m
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	pp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = pp
	pq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = pq
	pr = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = pr
	ps = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ps
	Fn2471(m, b+3544, b+928, b+912)
	a = m.M
	iB = m.ExcPending
	if iB != 0 {
		goto a
	}
	pt = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = pu
	H = G
	goto O
cE:
	cR = base.I32_wrap_i64(eA)
	cS = base.I32_wrap_i64(eB)
	if cS&-129 != 67 {
		goto c6
	}
	if cR&-129 == 67 {
		goto c7
	}
c6:
	if cS != cR {
		A = H
		B = C
		goto f
	}
	if base.I32_trunc_sat_f64_u(fB) != base.I32_trunc_sat_f64_u(fC) {
		A = H
		B = C
		goto f
	}
	goto P
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	pv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = pw
	px = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = px
	py = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = py
	iC = Fn3787(m, b+816, b+800)
	a = m.M
	if iC != 0 {
		goto P
	}
	A = H
	B = C
	goto f
cF:
	if cT&-129 != 67 {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	pL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = pL
	pM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = pM
	pN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = pN
	pO = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = pO
	Fn1679(m, b+3464, b+688, b+672)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	pP = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = pQ
	T = i
	goto Q
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	if base.F64_gt(an, float64(0)) != 0 {
		goto c9
	}
	bG = 0
da:
	a0 = bG
	aF = bG
	goto cG
c9:
	bG = -1
	goto da
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	pF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = pF
	pG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = pG
	pH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = pH
	pI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = pI
	Fn2471(m, b+3480, b+656, b+640)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto a
	}
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = pJ
	pK = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = pK
	T = a0
	goto Q
cI:
	iF = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	aO = *(*int64)(unsafe.Add(a, uint32(cV+iF+aF<<3)))
	if aO == 0 {
		eD = 0
		*(*int64)(unsafe.Add(a, uint32(aq)+8)) = eD
		*(*int64)(unsafe.Add(a, uint32(aq))) = eD
		goto n
	}
	if !(18444492273895866367 < uint64(aO)) {
		*(*int64)(unsafe.Add(a, uint32(aq)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(aq))) = aO
		goto n
	}
	if aO&4398046511104 != 0 {
		Fn3675(m, aq, aO)
		a = m.M
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = int64(uint64(aO)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(aq))) = base.F64_convert_i32_u(base.I32_wrap_i64(aO))
	goto n
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	pR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = pR
	pS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = pS
	pT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = pT
	pU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = pU
	Fn2471(m, b+3448, b+720, b+704)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto a
	}
	pV = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134]))) = pV
	pW = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = pW
	T = i
	goto Q
R:
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[138]))) = p4
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[139]))) = p5
	goto cK
aG:
	eO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = eO
	eP = 4684274401703624704
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = eP
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	qe = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = qe
	qf = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = qf
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = eO
	Fn2497(m, b+3304, b+464, b+448)
	a = m.M
	iP = m.ExcPending
	if iP != 0 {
		goto a
	}
	qg = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136]))) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137]))) = qh
	goto S
cL:
	if bh == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	qc = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = qc
	qd = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = qd
	iO = Fn3680(m, b+480)
	a = m.M
	if iO == 0 {
		goto S
	}
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	ql = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ql
	qm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = qm
	Fn3806(m, b+3272, b+416, 84520, 1162160)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[140]))) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = eR
	eS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = eS
	eT = 4684274401703624704
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = eT
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	qn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = qn
	qo = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = qo
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = eS
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eQ
	Fn2486(m, b+3256, b+400, b+384, b+368)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	qp = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[142]))) = qp
	qq = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[143]))) = qq
	goto T
cM:
	if bS == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	qj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = qj
	qk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = qk
	iQ = Fn3680(m, b+432)
	a = m.M
	if iQ == 0 {
		goto T
	}
	goto aH
cN:
	if cW == 6 {
		goto db
	}
	fH = float64(0)
dc:
	fI = fH
	goto cO
db:
	fH = float64(1)
	goto dc
aI:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237]))) = 0
	eX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238]))) = eX
	qI = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	if qI != eX {
		goto dd
	}
	cZ = 1
	si = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	if base.F64_ge(si, float64(0)) != 0 {
		bA = cZ
		G = H
		am = C
		bB = cZ
		goto az
	}
	W = H
	X = C
	Y = x
	Z = v
	aa = s
	ab = t
	ac = p
	ad = l
	goto b
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	qE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[236])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = qF
	qG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = qG
	qH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = qH
	iX = Fn3800(m, b+784, b+768)
	a = m.M
	iY = m.ExcPending
	if iY != 0 {
		goto a
	}
	if 0 < iX {
		W = H
		X = C
		Y = x
		Z = v
		aa = s
		ab = t
		ac = p
		ad = l
		goto b
	}
	goto aI
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	qJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = qJ
	qK = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = qK
	qL = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = qL
	qM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = qM
	iZ = Fn3800(m, b+752, b+736)
	a = m.M
	i0 = m.ExcPending
	if i0 != 0 {
		goto a
	}
	bJ = 1
	if iZ < bJ {
		bA = bJ
		G = H
		am = C
		bB = bJ
		goto az
	}
	W = H
	X = C
	Y = x
	Z = v
	aa = s
	ab = t
	ac = p
	ad = l
	goto b
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	qZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = qZ
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = q0
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = q1
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q2
	Fn1559(m, b+3144, b+256, 85736, b+240, 1162232, 1)
	a = m.M
	i8 = m.ExcPending
	if i8 != 0 {
		goto a
	}
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = q3
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = q4
	i9 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	Fn777(m, b+3128, i9)
	a = m.M
	ja = m.ExcPending
	if ja != 0 {
		goto a
	}
	jb = *(*int32)(unsafe.Add(a, _consts[150]))
	if jb != 0 {
		fK = float64(73720)
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	jc = Fn1810(m)
	a = m.M
	jd = m.ExcPending
	if jd != 0 {
		goto a
	}
	fK = base.F64_convert_i32_u(jc)
de:
	e1 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[132]))) = e1
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[133]))) = fK
	e2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = e2
	e3 = 4684239767087349760
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = e3
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e1
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = q5
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e2
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = q6
	q7 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q7
	Fn1780(m, b+3096, b+224, b+208, b+192, 597382131)
	a = m.M
	je = m.ExcPending
	if je != 0 {
		goto a
	}
	jf = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	if jf != 1 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	q8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q8
	q9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b))) = q9
	Fn3692(m, b)
	a = m.M
	jg = m.ExcPending
	if jg != 0 {
		goto a
	}
	goto h
df:
	jh = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[113])))
	if jh == 2 {
		ra = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[114])))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ra
		rb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
		*(*int64)(unsafe.Add(a, uint32(l0))) = rb
		goto o
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(e4+-1) {
		goto dg
	}
	fL = *(*float64)(unsafe.Add(a, uint32(l2)))
	fM = float64(0)
	if base.F64_gt(fL, fM)|base.F64_lt(fL, fM) == 1 {
		goto aJ
	}
aK:
	*(*int64)(unsafe.Add(a, uint32(f))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = 0
dh:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = bT
	rm = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = rm
	if 1 < uint64(bT+-1) {
		goto di
	}
	fP = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	fQ = float64(0)
	if base.F64_gt(fP, fQ)|base.F64_lt(fP, fQ) == 1 {
		goto aL
	}
aM:
	*(*int64)(unsafe.Add(a, uint32(d))) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = 0
dj:
	rt = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128]))) = rt
	ru = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129]))) = ru
	c4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if c4 != 33 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	rv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = rv
	rw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = rw
	Fn1896(m, b+3032, b+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	rx = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = rx
	ry = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ry
	jp = Fn3786(m, b+64, 26696, 8)
	a = m.M
	fS = base.F64_convert_i32_s(jp)
dl:
	*(*int64)(unsafe.Add(a, uint32(f))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = fS
	rz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = rz
	rA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = rA
	sm = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	if base.F64_eq(sm, float64(0)) != 0 {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = 37
	c5 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = base.F64_convert_i32_u(c5)
	c6 = c + c5
	e8 = int64(*(*uint8)(unsafe.Add(a, uint32(c6)+896)))
	sn = *(*float64)(unsafe.Add(a, uint32(c6)+888))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = sn
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = e8
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e8
	rB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = rB
	rC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	rD = *(*int64)(unsafe.Add(a, uint32(l2)))
	rE = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = rE
	rF = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = rF
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = rD
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = rC
	Fn2484(m, b+3016, b+48, b+32, b+16)
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	goto Y
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	re = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = re
	rf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = rf
	Fn3806(m, b+3080, b+160, 84520, 1162520)
	a = m.M
	jj = m.ExcPending
	if jj != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = bi
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = bi
	if 1 < uint64(bi+-1) {
		goto dm
	}
	fN = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	fO = float64(0)
	if base.F64_gt(fN, fO)|base.F64_lt(fN, fO) != 1 {
		goto U
	}
aN:
	rk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = rk
	rl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))) = rl
	goto dh
dg:
	if e4 == 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	rc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = rc
	rd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = rd
	ji = Fn3680(m, b+176)
	a = m.M
	if ji == 0 {
		goto aK
	}
	goto aJ
U:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	ri = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ri
	rj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = rj
	Fn3806(m, b+3064, b+128, 368, 1162592)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[120]))) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = e7
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = e6
	goto aN
dm:
	if bi == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	rg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = rg
	rh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = rh
	jk = Fn3680(m, b+144)
	a = m.M
	if jk != 0 {
		goto aN
	}
	goto U
aL:
	jn = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	rp = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = rp
	rq = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = rq
	Fn779(m, b+3048, jn, b+96)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	rr = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = rr
	rs = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = rs
	goto dj
di:
	if bT == 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93]))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94]))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72]))) = O
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71]))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = h
	rn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = rn
	ro = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ro
	jm = Fn3680(m, b+112)
	a = m.M
	if jm == 0 {
		goto aM
	}
	goto aL
dk:
	if c4 == 6 {
		goto dn
	}
	fR = float64(0)
do:
	fS = fR
	goto dl
dn:
	fR = float64(1)
	goto do
aX:
	c7 = int32(rG)
	m.G0 = b
	c8 = *(*int32)(unsafe.Add(a, uint32(c7+4)))
	bK = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = b + 3012
	da = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	if da == 0 {
		goto aO
	}
	if c9 == 0 {
		goto aO
	}
	js = *(*int32)(unsafe.Add(a, uint32(bK)))
	if js == c9 {
		goto dp
	}
	bL = 0
dq:
	if bL != 0 {
		jt = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
		ju = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
		jv = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
		jw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99])))
		jx = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98])))
		jy = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97])))
		jz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
		jA = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
		jB = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[95])))
		jC = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
		jD = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[94])))
		jE = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[93])))
		jF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92])))
		jG = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
		jH = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[91])))
		bZ = bL
		j = jG
		i = jH
		k = jF
		n = jE
		o = jD
		q = jC
		r = jB
		u = jA
		w = jz
		ar = jy
		au = jx
		a6 = jw
		a7 = jv
		a8 = ju
		a9 = jt
		b0 = c8
		goto aP
	}
	Fn21(m, bK, c8)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	base.Wasm_trap_unreachable()
	for {
	}
dp:
	bL = da
	goto dq
}
func Fn1734(m *base.Module, l0 int32) int32 {
	a := m.M
	var a3, r, c, s, a4, U, a5, a6, a7, V, W, D, E, a8, t, d int32
	var u, a9, X, ba, bb, bc, Y, Z, F, G, aa, v, ab, bd, ac, H int32
	var ad, be, ae, af, I, ag, ah, ai, bf, bg, aj, ak, al, j, b, w int32
	var am, an, ao, ap, J, aq, bh, x, e, y, bi, ar, bj, bk, bl, as int32
	var at, K, L, au, z, av, bm, aw, N, ax, bn, ay, az, O, aA, aB int32
	var aC, bo, bp, aD, aE, aF, k, f, aG, aH, P, aI, aJ, aK, bq, br int32
	var A, g, B, bs, aL, bt, bu, bv, aM, aN, Q, R, aO, C, aP, bw int32
	var aQ, S, aR, bx, aS, aT, T, aU, aV, aW, by, bz, aX, aY, aZ, l int32
	var h, a0, a1, a2, n int32
	var bA, bB, bC, bD, bE, o, bF, bG, i, bH, bI, bJ, p, bK, bL, bM float64
	var bN, bO, q, bP float64
	_, _, _, _ = a3, a8, bh, br
	a3 = 0
	r = *(*int32)(unsafe.Add(a, _consts[31]))
	bA = *(*float64)(unsafe.Add(a, _consts[239]))
	c = r + l0*24 + base.I32_trunc_sat_f64_u(bA)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch s + -1 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		n = 1
		goto d
	default:
	}
	if s&251 != 0 {
		goto r
	}
	return 0
d:
	return n
q:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a5 != 0 {
		goto s
	}
	return 65535
p:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 65535 < a4 {
		goto t
	}
	U = 1
u:
	return U
t:
	U = 2
	goto u
s:
	bB = *(*float64)(unsafe.Add(a, _consts[240]))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(r+base.I32_trunc_sat_f64_u(bB)+a6<<3)))
	if 65535 < a7 {
		goto v
	}
	V = 1
w:
	return V
v:
	V = 2
	goto w
r:
	if s&253 == 5 {
		return 0
	}
	switch s + -6 {
	case 0, 3:
		goto x
	default:
		n = 0
		goto d
	case 2:
		goto y
	case 4:
	}
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aK == aJ {
		n = aJ
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	br = 0
	A = *(*int32)(unsafe.Add(a, _consts[31]))
	bM = *(*float64)(unsafe.Add(a, _consts[239]))
	g = A + bq*24 + base.I32_trunc_sat_f64_u(bM)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch B + -1 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		l = 1
		goto e
	default:
	}
	if B&251 != 0 {
		goto B
	}
	h = 0
a:
	a0 = h * aK
	a1 = 65535
	if a0 < a1 {
		goto C
	}
	a2 = a1
D:
	n = a2
	goto d
x:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ap == -1 {
		n = 0
		goto d
	}
	J = ap
	aq = 0
E:
	bh = 0
	x = *(*int32)(unsafe.Add(a, _consts[31]))
	bH = *(*float64)(unsafe.Add(a, _consts[239]))
	e = x + J*24 + base.I32_trunc_sat_f64_u(bH)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch y + -1 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		k = 1
		goto f
	default:
	}
	if y&251 != 0 {
		goto H
	}
	f = 0
b:
	aG = f + aq
	aH = 65535
	if aG < aH {
		goto I
	}
	P = aH
J:
	bL = *(*float64)(unsafe.Add(a, _consts[239]))
	aI = *(*int32)(unsafe.Add(a, uint32(r+J*24+base.I32_trunc_sat_f64_u(bL))+16))
	if aI != -1 {
		J = aI
		aq = P
		goto E
	}
	n = P
	goto d
y:
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if W == -1 {
		goto h
	}
	D = W
	E = 65535
K:
	a8 = 0
	t = *(*int32)(unsafe.Add(a, _consts[31]))
	bC = *(*float64)(unsafe.Add(a, _consts[239]))
	d = t + D*24 + base.I32_trunc_sat_f64_u(bC)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch u + -1 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		j = 1
		goto g
	default:
	}
	if u&251 != 0 {
		goto N
	}
	b = 0
c:
	if b < E {
		goto O
	}
	w = E
P:
	bG = *(*float64)(unsafe.Add(a, _consts[239]))
	am = *(*int32)(unsafe.Add(a, uint32(r+D*24+base.I32_trunc_sat_f64_u(bG))+16))
	if am != -1 {
		D = am
		E = w
		goto K
	}
	if w == 65535 {
		goto h
	}
	i = base.F64_convert_i32_s(w)
Q:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto i
	}
	return base.I32_trunc_sat_f64_s(i)
h:
	i = float64(0)
	goto Q
g:
	b = j
	goto c
M:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ba != 0 {
		goto R
	}
	b = 65535
	goto c
L:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 65535 < a9 {
		goto S
	}
	X = 1
T:
	b = X
	goto c
S:
	X = 2
	goto T
R:
	bD = *(*float64)(unsafe.Add(a, _consts[240]))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(t+base.I32_trunc_sat_f64_u(bD)+bb<<3)))
	if 65535 < bc {
		goto U
	}
	Y = 1
V:
	b = Y
	goto c
U:
	Y = 2
	goto V
N:
	if u&253 == 5 {
		b = 0
		goto c
	}
	switch u + -6 {
	case 0, 3:
		goto W
	default:
		j = 0
		goto g
	case 2:
		goto X
	case 4:
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ai == ah {
		j = ah
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bg = Fn1734(m, bf)
	a = m.M
	aj = bg * ai
	ak = 65535
	if aj < ak {
		goto Y
	}
	al = ak
Z:
	j = al
	goto g
W:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ac == -1 {
		j = 0
		goto g
	}
	H = ac
	ad = 0
aa:
	be = Fn1734(m, H)
	a = m.M
	ae = be + ad
	af = 65535
	if ae < af {
		goto ab
	}
	I = af
ac:
	bF = *(*float64)(unsafe.Add(a, _consts[239]))
	ag = *(*int32)(unsafe.Add(a, uint32(t+H*24+base.I32_trunc_sat_f64_u(bF))+16))
	if ag != -1 {
		H = ag
		ad = I
		goto aa
	}
	j = I
	goto g
X:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Z == -1 {
		goto j
	}
	F = Z
	G = 65535
ad:
	aa = Fn1734(m, F)
	a = m.M
	if aa < G {
		goto ae
	}
	v = G
af:
	bE = *(*float64)(unsafe.Add(a, _consts[239]))
	ab = *(*int32)(unsafe.Add(a, uint32(t+F*24+base.I32_trunc_sat_f64_u(bE))+16))
	if ab != -1 {
		F = ab
		G = v
		goto ad
	}
	if v == 65535 {
		goto j
	}
	o = base.F64_convert_i32_s(v)
ag:
	if base.F64_gt(o, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(o, float64(2.147483648e+09)) == 0 {
		goto k
	}
	b = base.I32_trunc_sat_f64_s(o)
	goto c
j:
	o = float64(0)
	goto ag
ae:
	v = aa
	goto af
k:
	bd = Fn3683(m, o)
	a = m.M
	b = bd
	goto c
ab:
	I = ae
	goto ac
Y:
	al = aj
	goto Z
O:
	w = b
	goto P
i:
	if base.F64_lt(i, float64(0)) != 0 {
		goto ah
	}
	an = 2147483647
ai:
	if base.F64_ne(i, i) != 0 {
		goto aj
	}
	ao = an
ak:
	return ao
ah:
	an = -2147483648
	goto ai
aj:
	ao = 0
	goto ak
f:
	f = k
	goto b
G:
	bj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bj != 0 {
		goto al
	}
	f = 65535
	goto b
F:
	bi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 65535 < bi {
		goto am
	}
	ar = 1
an:
	f = ar
	goto b
am:
	ar = 2
	goto an
al:
	bI = *(*float64)(unsafe.Add(a, _consts[240]))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(x+base.I32_trunc_sat_f64_u(bI)+bk<<3)))
	if 65535 < bl {
		goto ao
	}
	as = 1
ap:
	f = as
	goto b
ao:
	as = 2
	goto ap
H:
	if y&253 == 5 {
		f = 0
		goto b
	}
	switch y + -6 {
	case 0, 3:
		goto aq
	default:
		k = 0
		goto f
	case 2:
		goto ar
	case 4:
	}
	aB = 0
	aC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aC == aB {
		k = aB
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bp = Fn1734(m, bo)
	a = m.M
	aD = bp * aC
	aE = 65535
	if aD < aE {
		goto as
	}
	aF = aE
at:
	k = aF
	goto f
aq:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aw == -1 {
		k = 0
		goto f
	}
	N = aw
	ax = 0
au:
	bn = Fn1734(m, N)
	a = m.M
	ay = bn + ax
	az = 65535
	if ay < az {
		goto av
	}
	O = az
aw:
	bK = *(*float64)(unsafe.Add(a, _consts[239]))
	aA = *(*int32)(unsafe.Add(a, uint32(x+N*24+base.I32_trunc_sat_f64_u(bK))+16))
	if aA != -1 {
		N = aA
		ax = O
		goto au
	}
	k = O
	goto f
ar:
	at = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if at == -1 {
		goto l
	}
	K = at
	L = 65535
ax:
	au = Fn1734(m, K)
	a = m.M
	if au < L {
		goto ay
	}
	z = L
az:
	bJ = *(*float64)(unsafe.Add(a, _consts[239]))
	av = *(*int32)(unsafe.Add(a, uint32(x+K*24+base.I32_trunc_sat_f64_u(bJ))+16))
	if av != -1 {
		K = av
		L = z
		goto ax
	}
	if z == 65535 {
		goto l
	}
	p = base.F64_convert_i32_s(z)
aA:
	if base.F64_gt(p, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(p, float64(2.147483648e+09)) == 0 {
		goto m
	}
	f = base.I32_trunc_sat_f64_s(p)
	goto b
l:
	p = float64(0)
	goto aA
ay:
	z = au
	goto az
m:
	bm = Fn3683(m, p)
	a = m.M
	f = bm
	goto b
av:
	O = ay
	goto aw
as:
	aF = aD
	goto at
I:
	P = aG
	goto J
e:
	h = l
	goto a
A:
	bt = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bt != 0 {
		goto aB
	}
	h = 65535
	goto a
z:
	bs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if 65535 < bs {
		goto aC
	}
	aL = 1
aD:
	h = aL
	goto a
aC:
	aL = 2
	goto aD
aB:
	bN = *(*float64)(unsafe.Add(a, _consts[240]))
	bu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(A+base.I32_trunc_sat_f64_u(bN)+bu<<3)))
	if 65535 < bv {
		goto aE
	}
	aM = 1
aF:
	h = aM
	goto a
aE:
	aM = 2
	goto aF
B:
	if B&253 == 5 {
		h = 0
		goto a
	}
	switch B + -6 {
	case 0, 3:
		goto aG
	default:
		l = 0
		goto e
	case 2:
		goto aH
	case 4:
	}
	aV = 0
	aW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aW == aV {
		l = aV
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bz = Fn1734(m, by)
	a = m.M
	aX = bz * aW
	aY = 65535
	if aX < aY {
		goto aI
	}
	aZ = aY
aJ:
	l = aZ
	goto e
aG:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aQ == -1 {
		l = 0
		goto e
	}
	S = aQ
	aR = 0
aK:
	bx = Fn1734(m, S)
	a = m.M
	aS = bx + aR
	aT = 65535
	if aS < aT {
		goto aL
	}
	T = aT
aM:
	bP = *(*float64)(unsafe.Add(a, _consts[239]))
	aU = *(*int32)(unsafe.Add(a, uint32(A+S*24+base.I32_trunc_sat_f64_u(bP))+16))
	if aU != -1 {
		S = aU
		aR = T
		goto aK
	}
	l = T
	goto e
aH:
	aN = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aN == -1 {
		goto n
	}
	Q = aN
	R = 65535
aN:
	aO = Fn1734(m, Q)
	a = m.M
	if aO < R {
		goto aO
	}
	C = R
aP:
	bO = *(*float64)(unsafe.Add(a, _consts[239]))
	aP = *(*int32)(unsafe.Add(a, uint32(A+Q*24+base.I32_trunc_sat_f64_u(bO))+16))
	if aP != -1 {
		Q = aP
		R = C
		goto aN
	}
	if C == 65535 {
		goto n
	}
	q = base.F64_convert_i32_s(C)
aQ:
	if base.F64_gt(q, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(q, float64(2.147483648e+09)) == 0 {
		goto o
	}
	h = base.I32_trunc_sat_f64_s(q)
	goto a
n:
	q = float64(0)
	goto aQ
aO:
	C = aO
	goto aP
o:
	bw = Fn3683(m, q)
	a = m.M
	h = bw
	goto a
aL:
	T = aS
	goto aM
aI:
	aZ = aX
	goto aJ
C:
	a2 = a0
	goto D
}

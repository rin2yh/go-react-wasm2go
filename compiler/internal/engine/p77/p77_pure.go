package p77

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p76"
	"unsafe"
)

func Fn282(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var as, ec, a9, h, c, b, o, n, g, bB, ba, i, j, k, u, x int32
	var y, A, B, z, bC, al, bb, ed, bD, ee, ef, eg, aS, eh, ei, aD int32
	var ej, bE, ek, aE, el, bF, em, bc, en, bG, eo, ep, eq, er, es, aT int32
	var bd, bH, bI, bJ, bK, et, eu, ev, ew, ex, ey, ez, eA, bL, eB, eC int32
	var eD, bM, eE, eF, eG, eH, bN, bO, bP, eI, bQ, bR, bS, eJ, be, bf int32
	var eK, bg, bh, aF, eL, bT, bi, eM, eN, eO, bU, eP, D, Q, eQ, eR int32
	var bV, bW, at, au, eS, bX, eT, eU, eV, eW, eX, eY, ay, eZ, e0, e1 int32
	var bY, bZ, e2, e3, b0, bj, bk, aG, b1, e4, e5, b2, e6, b3, e7, b4 int32
	var b5, b6, ab, am, an, av, aw, ax, e8, e9, bl, fa, fb, fc, fd, fe int32
	var ff, fg, fh, fi, aH, b7, b8, b9, ca, cb, cc, X, R, S, Y, P int32
	var Z, fj, fk, T, ap, aq, fl, fm, fn, fo, cd, ce, fp, fq, cf, bm int32
	var bn, aI, cg, fr, fs, ch, ft, ci, fu, cj, ck, cl, ac, ad, U, ae int32
	var V, af, ag, ah, ai, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF int32
	var fG, fH, fI, fJ, fK, F, G, H, I, J, K, E, C, L, bo, cm int32
	var fL, cn, co, az, cp, fM, fN, aJ, aU, fO, ar, cq, fP, fQ, fR, fS int32
	var fT, fU, fV, fW, p, q, f, r, s, t, fX, cr, cs, bp, ct, cu int32
	var fY, bq, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, aK, f9, cv, ga int32
	var cw, cx, gb, gc int32
	var cy, e, d, w, aL, gd, ge, gf, gg, gh, gi, gj, gk, br, gl, gm int64
	var aM, bs, gn, gp, aN, bt, gq, gr, aO, bu, gs, gt, gu, bv, gv, gw int64
	var gx, gy, gz, gA, gB, cz, cA, cB, cC, cD, gC, gD, gE, gF, gG, gH int64
	var gI, gJ, gK, bw, aV, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV int64
	var gW, gX, cE, cF, cG, aC, cH, cI, gY, gZ, g0, g1, bx, g2, g3, g4 int64
	var cJ, g5, cK, cL, aW, g6, g7, g8, g9, cM, ha, cN, cO, aX, hb, hc int64
	var hd, he, hf, hg, hh, hi, cP, hj, hk, hl, hm, hn, ho, hp, aB, cQ int64
	var cR, hq, hr, hs, ht, hu, hv, cS, hw, hx, cT, hy, hz, hA, cU, hB int64
	var aY, cV, hC, hD, hE, cW, cX, hF, hG, hH, hI, hJ, hK, hL, hM, cY int64
	var hN, aZ, hO, hP, cZ, hQ, hR, hS, c0, hT, hU, hV, a0, hW, hX, c1 int64
	var c2, c3, c4, c5, c6, hY, hZ, h0, h1, h2, h3, c7, c8, h4, h5, h6 int64
	var h7, h8, h9, ia, ib, c9, ic, id, ie, ig, da, db, a1, ih, ii, ij int64
	var a2, ik, il, im, in, io, ip, iq, ir, is, it, iu, iv, dc, iw, ix int64
	var dd, iy, iz, iA, iB, iC, iD, de, df, iE, iF, iG, iH, iI, iJ, iK int64
	var iL, dg, dh, iM, iN, di, iO, dj, dk, iP, iQ, dl, dm, iR, iS, dn int64
	var do, a3, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, dp, dq, a4, dr int64
	var i3, i4, i5, ds, i6, i7, dt, du, a5, dv, i8, dw, i9, dx, dy, ja int64
	var jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl, dz, jm, jn, jo, jp int64
	var jq, jr, js, jt, ju, dA, jv, jw, jx, jy, dB, dC, jz, jA, dD, dE int64
	var dF, dG, dH, by, a6, dI, dJ, dK, dL, dM, bz, bA, dN, dO, jB, jC int64
	var jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, dP int64
	var dQ, l, v, dR, dS, dT, dU, jS, dV, dW, jT, jU, jV, jW, dX, dY float64
	var jX, jY, jZ, dZ, j0, a7, d0, aA, j1, d1, d2, ao, j2, j3, d3, j4 float64
	var j5, aP, d4, j6, aa, a8, d5, aj, j7, d6, d7, W, ak, j8, j9, ka float64
	var kb, kc, d8, d9, kd, N, O, ke, kf, aQ, kg, kh, ki, kj, ea, eb float64
	var aR, kk, kl float64
	_, _, _, _, _, _, _, _, _, _, _ = ei, e1, e3, e4, fd, ff, fo, fq, fr, fD, fF
	as = 0
	cy = 0
	dQ = float64(0)
	ec = m.G0
	a9 = ec - 3008
	m.G0 = a9
	h = l0
	c = l1
	b = a9
	o = l1 + 48
	n = l1 + 64
	g = a9 + 2824
	bB = -1
	ba = as
	e = cy
	d = cy
	i = as
	j = as
	k = as
	l = dQ
	u = as
	v = dQ
	x = as
	y = as
	A = as
	B = as
	z = as
T:
	switch bB + -1 {
	case 0:
		b6 = ba
		ab = u
		ao = v
		am = x
		an = y
		av = A
		aw = B
		ax = z
		goto q
	case 1:
		cl = ba
		ac = i
		ad = j
		U = k
		W = l
		ae = u
		ak = v
		V = x
		af = y
		ag = A
		ah = B
		ai = z
		goto r
	default:
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = w
	bC = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if bC != 0 {
		goto U
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+124))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if 1 <= bb {
		goto V
	}
	br = -2251799813685248
W:
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = int64(uint64(br)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = base.F64_convert_i32_u(base.I32_wrap_i64(br))
	aD = bb
s:
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = gm
	if aD < 2 {
		bs = -2251799813685248
		goto t
	}
	ej = *(*int32)(unsafe.Add(a, uint32(c)+128))
	aM = *(*int64)(unsafe.Add(a, uint32(c+ej)+176))
	if 18444492273895866367 < uint64(aM) {
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = aM
	aE = aD
u:
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = gp
	if aE < 3 {
		bt = -2251799813685248
		goto v
	}
	el = *(*int32)(unsafe.Add(a, uint32(c)+128))
	aN = *(*int64)(unsafe.Add(a, uint32(c+el)+184))
	if 18444492273895866367 < uint64(aN) {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = aN
	bc = aE
w:
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = gr
	if bc < 4 {
		bu = -2251799813685248
		goto x
	}
	en = *(*int32)(unsafe.Add(a, uint32(c)+128))
	aO = *(*int64)(unsafe.Add(a, uint32(c+en)+192))
	if 18444492273895866367 < uint64(aO) {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = aO
y:
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = gu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bv
	if 1 < uint64(bv+-1) {
		goto aa
	}
	dR = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	dS = float64(0)
	if base.F64_gt(dR, dS)|base.F64_lt(dR, dS) != 1 {
		goto g
	}
z:
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	if gx&4294967167 != 67 {
		goto ab
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = gz
ac:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = cA
	cB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = cB
	cC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = z
	Fn10143(m, b+2848, 3, b+2464)
	a = m.M
	cD = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	if 1 < uint64(cD+-1) {
		goto ad
	}
	dT = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	dU = float64(0)
	if base.F64_gt(dT, dU)|base.F64_lt(dT, dU) == 1 {
		goto A
	}
B:
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = base.F64_convert_i32_u(al)
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = B
	eD = *(*int32)(unsafe.Add(a, _consts[0]))
	bM = eD + al
	cM = int64(*(*uint8)(unsafe.Add(a, uint32(bM)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = cM
	jU = *(*float64)(unsafe.Add(a, uint32(bM)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = jU
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cM
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ha
	Fn10157(m, b+2784, b+1240, 6328, 4456752)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		p = h
		q = c
		f = b
		r = o
		s = n
		t = g
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = cO
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = aX
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = hg
	Fn9933(m, b+2288, b+1224, b+1208, b+1192, b+1176, b+1160)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		p = h
		q = c
		f = b
		r = o
		s = n
		t = g
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = z
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = hi
	Fn9115(m, b+2752, b+1144)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		p = h
		q = c
		f = b
		r = o
		s = n
		t = g
		goto a
	}
	cP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = cP
	eH = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if eH != 1 {
		bg = 0
		bh = al
		aF = z
		goto ae
	}
	bN = al
af:
	bO = z
ag:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = bP
	eI = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if eI == bP {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 0
	hj = *(*int64)(unsafe.Add(a, uint32(c)+72))
	if hj == 38 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 1
aj:
	be = n
ak:
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = bO
	hk = *(*int64)(unsafe.Add(a, uint32(be)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(be)))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = hl
	bf = *(*int32)(unsafe.Add(a, _consts[1]))
	eK = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if eK == 1 {
		bO = bf
		goto ag
	}
	bg = bf
	bh = bN
	aF = bf
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = aF
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = hp
	Fn9150(m, b+2720, b+1128, b+1112, bg)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		p = h
		q = c
		f = b
		r = o
		s = n
		t = g
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, _consts[0]))
	jW = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	bi = bT + base.I32_trunc_sat_f64_u(jW)
	eM = *(*int32)(unsafe.Add(a, uint32(bi)))
	if uint32(eM) < 3 {
		goto h
	}
	eN = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	if uint32(eN) <= 2 {
		goto h
	}
	eO = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	aB = *(*int64)(unsafe.Add(a, uint32(bT+eO)+16))
	if aB == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(aB) {
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = aB
i:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	if 1 < uint64(cR+-1) {
		goto am
	}
	dX = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	dY = float64(0)
	if base.F64_gt(dX, dY)|base.F64_lt(dX, dY) == 1 {
		goto C
	}
D:
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = jH
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 1
	jI = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = jN
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = bh
	jO = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(c)+216)) = jP
	aK = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if aK == 0 {
		goto j
	}
	f9 = 0
	cv = *(*int32)(unsafe.Add(a, _consts[2]))
	if cv == f9 {
		goto j
	}
	if uint32(aK) < uint32(cv) {
		goto an
	}
	ga = *(*int32)(unsafe.Add(a, _consts[3]))
	cw = int32(uint32(aK) >> 5)
	cx = ga + cw&134217472 + cw&224
	jQ = *(*int64)(unsafe.Add(a, uint32(cx)))
	jR = *(*int64)(unsafe.Add(a, uint32(cx)+16))
	if jQ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(aK)>>4)))%64))&(jR^-1) == 0 {
		goto j
	}
an:
	gb = *(*int32)(unsafe.Add(a, _consts[4]))
	gc = 1
	*(*uint8)(unsafe.Add(a, uint32(gb+int32(uint32(aK)>>9)))) = uint8(gc)
j:
	dP = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = dP
	*(*int64)(unsafe.Add(a, uint32(h))) = dP
E:
	m.G0 = b + 3008
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	fX = int32(m.ExcTag)
	jD = int64(m.ExcVals[0])
	m.ExcPending = 0
	if fX == 0 {
		goto ao
	}
	m.ExcPending = 1
ap:
	return
b:
	*(*int64)(unsafe.Add(a, uint32(E))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = base.F64_convert_i32_u(C)
	bo = *(*int32)(unsafe.Add(a, _consts[0]))
	cm = bo + C
	dw = int64(*(*uint8)(unsafe.Add(a, uint32(cm)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = dw
	ke = *(*float64)(unsafe.Add(a, uint32(cm)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = ke
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dw
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i9
	Fn10157(m, b+1744, b+168, 6328, 4458192)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		p = h
		q = c
		f = b
		r = o
		s = n
		t = g
		goto a
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = dx
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = jf
	kf = *(*float64)(unsafe.Add(a, uint32(b)+2712))
	*(*float64)(unsafe.Add(a, uint32(b)+2688)) = kf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = jg
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = L
	cn = 3
	Fn9120(m, b+1728, cn)
	a = m.M
	jh = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = ji
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	co = base.I32_trunc_sat_f64_u(aQ)
	az = bo + co
	kg = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	*(*float64)(unsafe.Add(a, uint32(az)+24)) = kg
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*uint8)(unsafe.Add(a, uint32(az)+16)) = uint8(jj)
	kh = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	*(*float64)(unsafe.Add(a, uint32(az)+32)) = kh
	jk = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*uint8)(unsafe.Add(a, uint32(az)+17)) = uint8(jk)
	ki = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	*(*float64)(unsafe.Add(a, uint32(az)+40)) = ki
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*uint8)(unsafe.Add(a, uint32(az)+18)) = uint8(jl)
	*(*uint16)(unsafe.Add(a, uint32(az))) = uint16(cn)
	cp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[5])))
	if cp != 0 {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = L
	fM = Fn10115(m, 535688)
	a = m.M
	dz = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = dz
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(fM)
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = L
	jm = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jo
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dz
	Fn9394(m, b+1696, b+152, 2325336, b+136)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		p = h
		q = c
		f = b
		r = o
		s = n
		t = g
		goto a
	}
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = L
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = jq
	aJ = b + 1680
	aU = b + 120
	fO = m.G0
	ar = fO - 48
	m.G0 = ar
	cq = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if cq == 6 {
		goto as
	}
	if cq != 33 {
		goto at
	}
	jr = *(*int64)(unsafe.Add(a, uint32(aU)+8))
	*(*int64)(unsafe.Add(a, uint32(ar)+24)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(aU)))
	*(*int64)(unsafe.Add(a, uint32(ar)+16)) = js
	Fn8721(m, ar+32, ar+16)
	a = m.M
	jt = *(*int64)(unsafe.Add(a, uint32(ar)+40))
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(ar)+32))
	*(*int64)(unsafe.Add(a, uint32(ar))) = ju
	Fn8779(m, aJ, ar)
	a = m.M
F:
	m.G0 = ar + 48
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	if 1 < uint64(dA+-1) {
		goto au
	}
	ea = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	eb = float64(0)
	if base.F64_gt(ea, eb)|base.F64_lt(ea, eb) != 1 {
		goto k
	}
av:
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = L
	Fn9120(m, b+2608, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = L
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = jy
	Fn10157(m, b+1664, b+88, 376, 4458264)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		p = h
		q = c
		f = b
		r = o
		s = n
		t = g
		goto a
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = L
	jz = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jA
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dB
	Fn9306(m, b+1648, b+72, b+56)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		p = h
		q = c
		f = b
		r = o
		s = n
		t = g
		goto a
	}
	aR = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	dE = dD + -1
	if 3 < uint64(dE) {
		goto l
	}
	switch base.I32_wrap_i64(dE) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto aw
	}
	dF = base.I64_reinterpret_f64(aR)
	if 18444492273895866367 < uint64(dF) {
		goto ax
	}
	dG = dF
ay:
	by = dG
	a6 = e
G:
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = by
	dI = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	dJ = dI + -1
	if 3 < uint64(dJ) {
		goto m
	}
	switch base.I32_wrap_i64(dJ) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto az
	}
	dK = base.I64_reinterpret_f64(aQ)
	if 18444492273895866367 < uint64(dK) {
		goto aA
	}
	dL = dK
aB:
	bz = dL
	bA = d
H:
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = L
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dO
	jB = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = jC
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dO
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dN
	Fn9895(m, h, b+40, b+24, b+8, 2, b+1632)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		p = h
		q = c
		f = b
		r = o
		s = n
		t = g
		goto a
	}
	goto E
f:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	if 1 < uint64(ds+-1) {
		goto aC
	}
	d8 = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	d9 = float64(0)
	if base.F64_gt(d8, d9)|base.F64_lt(d8, d9) == 1 {
		goto I
	}
	F = ap
	G = aq
	H = T
	N = aj
	I = X
	O = aa
	J = R
	K = S
	E = Y
	C = P
	L = Z
	goto b
r:
	if cl != 0 {
		goto aD
	}
	*(*int64)(unsafe.Add(a, uint32(V))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = W
	dd = int64(*(*uint8)(unsafe.Add(a, uint32(ac))))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = dd
	j8 = *(*float64)(unsafe.Add(a, uint32(ad)))
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = j8
	if dd != 9 {
		goto aE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = ai
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = iB
	Fn9603(m, b+1968, b+424, b+408)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		p = h
		q = c
		f = b
		r = o
		s = n
		t = g
		goto a
	}
	iC = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = iD
aF:
	dg = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = dg
	dh = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = ai
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = iN
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dg
	Fn9878(m, b+2624, b+392, b+376)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		p = h
		q = c
		f = b
		r = o
		s = n
		t = g
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(V))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = U
	di = int64(*(*uint8)(unsafe.Add(a, uint32(U)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = di
	j9 = *(*float64)(unsafe.Add(a, uint32(U)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = j9
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = ag
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = di
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = iO
	Fn10157(m, b+1920, b+360, 6328, 4457976)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		p = h
		q = c
		f = b
		r = o
		s = n
		t = g
		goto a
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = ai
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = iQ
	Fn10157(m, b+1904, b+344, 222304, 4458048)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		p = h
		q = c
		f = b
		r = o
		s = n
		t = g
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = ai
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = iS
	Fn10157(m, b+1888, b+328, 481304, 4458120)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		p = h
		q = c
		f = b
		r = o
		s = n
		t = g
		goto a
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = do
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = ai
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = iU
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = a3
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = iW
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dn
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = iY
	Fn9933(m, b+1872, b+312, b+296, b+280, b+264, b+248)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		p = h
		q = c
		f = b
		r = o
		s = n
		t = g
		goto a
	}
	fD = 0
	fE = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = fE + -1
	ka = *(*float64)(unsafe.Add(a, uint32(b)+1872))
	*(*float64)(unsafe.Add(a, uint32(b)+2712)) = ka
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = iZ
	F = ac
	G = ad
	H = U
	N = W
	I = ae
	O = ak
	J = V
	K = af
	E = ag
	C = ah
	L = ai
	goto b
J:
	*(*float64)(unsafe.Add(a, uint32(b)+2912)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = a2
	if 1 < uint64(a2+-1) {
		goto aG
	}
	d5 = float64(0)
	if base.F64_gt(a8, d5)|base.F64_lt(a8, d5) != 1 {
		goto n
	}
	F = i
	G = j
	H = k
	N = l
	I = X
	O = aa
	J = R
	K = S
	E = Y
	C = P
	L = Z
	goto b
K:
	j6 = *(*float64)(unsafe.Add(a, uint32(b)+2712))
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	a2 = ij
	X = b7
	aa = d4
	R = b8
	S = b9
	Y = ca
	P = cb
	Z = cc
	a8 = j6
	goto J
c:
	b7 = aH
	d4 = aP
	b8 = at
	b9 = au
	ca = g
	cb = D
	cc = Q
	goto K
q:
	if b6 != 0 {
		goto aH
	}
	*(*int64)(unsafe.Add(a, uint32(an))) = 37
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = ab
	hV = int64(*(*uint8)(unsafe.Add(a, uint32(ab)+48)))
	*(*int64)(unsafe.Add(a, uint32(am))) = hV
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = ao
	j2 = *(*float64)(unsafe.Add(a, uint32(ab)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = j2
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = k
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = ax
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hX
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = a0
	Fn9881(m, b+2144, b+808, b+792)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		p = h
		q = c
		f = b
		r = o
		s = n
		t = g
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c2
	Fn10157(m, b+2112, b+776, 522024, 4457832)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		p = h
		q = c
		f = b
		r = o
		s = n
		t = g
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = c3
	bl = *(*int32)(unsafe.Add(a, uint32(b)+2664))
	if bl < 6 {
		goto o
	}
	j3 = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	if base.B2i32(bl == 7)&base.B2i32(base.I32_trunc_sat_f64_u(j3) == 0) != 0 {
		goto o
	}
	if bl|128 == 195 {
		goto o
	}
	c5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = c5
	c6 = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = ax
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = hZ
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c5
	Fn9293(m, b+2096, b+760, b+744)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		p = h
		q = c
		f = b
		r = o
		s = n
		t = g
		goto a
	}
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = h1
aI:
	c7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = c7
	c8 = 4691251765054537728
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c8
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = h5
	Fn9233(m, b+2688, b+728, b+712)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		p = h
		q = c
		f = b
		r = o
		s = n
		t = g
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = ax
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ib
	Fn9870(m, b+2048, b+696, b+680, b+664)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		p = h
		q = c
		f = b
		r = o
		s = n
		t = g
		goto a
	}
	fd = 0
	fe = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = fe + -1
	d3 = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	*(*float64)(unsafe.Add(a, uint32(b)+2712)) = d3
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = c9
	a2 = c9
	X = ab
	aa = ao
	R = am
	S = an
	Y = av
	P = aw
	Z = ax
	a8 = d3
	goto J
d:
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 0
	cS = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = cS
	jX = *(*float64)(unsafe.Add(a, uint32(b)+2248))
	*(*float64)(unsafe.Add(a, uint32(b)+2712)) = jX
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = Q
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = hx
	Fn10157(m, b+2224, b+1080, 440944, 4456824)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		p = h
		q = c
		f = b
		r = o
		s = n
		t = g
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = cT
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = hy
	if base.I32_wrap_i64(cT) != 2 {
		goto L
	}
	jY = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	if base.I32_trunc_sat_f64_u(jY) != 0 {
		goto L
	}
	F = i
	G = j
	H = k
	N = l
	I = u
	O = v
	J = x
	K = y
	E = g
	C = D
	L = Q
	goto b
U:
	gd = *(*int64)(unsafe.Add(a, uint32(c)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(c)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(c)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(c)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(c)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(c)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(c)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = gk
	if bC != 1 {
		goto aJ
	}
	ef = *(*int32)(unsafe.Add(a, uint32(c)+232))
	bN = ef
	goto af
V:
	ed = *(*int32)(unsafe.Add(a, uint32(c)+128))
	aL = *(*int64)(unsafe.Add(a, uint32(c+ed)+168))
	if !(18444492273895866367 < uint64(aL)) {
		*(*int64)(unsafe.Add(a, uint32(b)+2584)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+2576)) = aL
		aD = bb
		goto s
	}
	if aL&4398046511104 == 0 {
		br = aL
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = z
	bD = b + 2576
	*(*int64)(unsafe.Add(a, uint32(bD)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(bD))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aL)), float64(2.251799813685248e+15))
	ee = *(*int32)(unsafe.Add(a, uint32(c)+132))
	aD = ee
	goto s
aJ:
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = z
	eg = m.G0
	aS = eg - 16
	m.G0 = aS
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(aS))) = 33554836
	eh = *(*int32)(unsafe.Add(a, _consts[7]))
	ei = Fn9991(m, eh, 33554854, aS)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = int64(uint64(bs)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = base.F64_convert_i32_u(base.I32_wrap_i64(bs))
	aE = aD
	goto u
X:
	if aM&4398046511104 == 0 {
		bs = aM
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = z
	bE = b + 2560
	*(*int64)(unsafe.Add(a, uint32(bE)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(bE))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aM)), float64(2.251799813685248e+15))
	ek = *(*int32)(unsafe.Add(a, uint32(c)+132))
	aE = ek
	goto u
v:
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = int64(uint64(bt)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = base.F64_convert_i32_u(base.I32_wrap_i64(bt))
	bc = aE
	goto w
Y:
	if aN&4398046511104 == 0 {
		bt = aN
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = z
	bF = b + 2544
	*(*int64)(unsafe.Add(a, uint32(bF)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(bF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aN)), float64(2.251799813685248e+15))
	em = *(*int32)(unsafe.Add(a, uint32(c)+132))
	bc = em
	goto w
x:
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = int64(uint64(bu)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = base.F64_convert_i32_u(base.I32_wrap_i64(bu))
	goto y
Z:
	if aO&4398046511104 == 0 {
		bu = aO
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = z
	bG = b + 2528
	*(*int64)(unsafe.Add(a, uint32(bG)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(bG))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aO)), float64(2.251799813685248e+15))
	goto y
g:
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = 0
	goto z
aa:
	if bv == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = z
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = gw
	eo = Fn10003(m, b+1608)
	a = m.M
	if eo != 0 {
		goto z
	}
	goto g
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = z
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = gB
	Fn9072(m, b+2512, b+1592)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		p = h
		q = c
		f = b
		r = o
		s = n
		t = g
		goto a
	}
	goto ac
A:
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = z
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gF
	Fn10157(m, b+2816, b+1560, 97528, 4456464)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		p = h
		q = c
		f = b
		r = o
		s = n
		t = g
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = z
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = gH
	es = Fn10129(m, b+1544, 98256, 7)
	a = m.M
	if es == 0 {
		goto aK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = base.F64_convert_i32_u(al)
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = u
	aT = 0
	bd = *(*int32)(unsafe.Add(a, _consts[0]))
	bH = bd + al
	gI = int64(*(*uint8)(unsafe.Add(a, uint32(bH)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = gI
	jS = *(*float64)(unsafe.Add(a, uint32(bH)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = jS
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = gK
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = z
	bI = 2
	bJ = Fn10106(m, aT, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd+bJ))) = aT
	bw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = base.F64_convert_i32_u(bJ)
	bK = Fn10106(m, aT, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd+bK))) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = bw
	*(*float64)(unsafe.Add(a, uint32(b)+2736)) = base.F64_convert_i32_u(bK)
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = z
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = gM
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = aV
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = gQ
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bw
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = gR
	Fn9933(m, b+2448, b+1528, b+1512, b+1496, b+1480, b+1464)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		p = h
		q = c
		f = b
		r = o
		s = n
		t = g
		goto a
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = gT
aL:
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = z
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = g1
	Fn10157(m, b+2336, b+1416, 511216, 4456608)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		p = h
		q = c
		f = b
		r = o
		s = n
		t = g
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = bx
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = g2
	if 1 < uint64(bx+-1) {
		goto aM
	}
	dV = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	dW = float64(0)
	if base.F64_gt(dV, dW)|base.F64_lt(dV, dW) == 1 {
		goto M
	}
	D = al
	Q = z
	goto d
ad:
	if cD == 0 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = z
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = gD
	eq = Fn10003(m, b+1576)
	a = m.M
	if eq == 0 {
		goto B
	}
	goto A
aK:
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = z
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = gV
	Fn10157(m, b+2800, b+1448, 97528, 4456536)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		p = h
		q = c
		f = b
		r = o
		s = n
		t = g
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = z
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = gX
	ev = Fn10129(m, b+1432, 102760, 4)
	a = m.M
	if ev != 0 {
		goto aL
	}
	cE = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = cE
	cF = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = cF
	cG = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = cG
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = aC
	cH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = cH
	cI = 4692847087706963968
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aC
	Fn9118(m, b+2416, b+1320, b+1304, b+1288, b+1272)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		p = h
		q = c
		f = b
		r = o
		s = n
		t = g
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = z
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = gZ
	Fn10015(m, b+1256)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		p = h
		q = c
		f = b
		r = o
		s = n
		t = g
		goto a
	}
	goto e
M:
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = base.F64_convert_i32_u(al)
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = B
	eA = *(*int32)(unsafe.Add(a, _consts[0]))
	bL = eA + al
	cJ = int64(*(*uint8)(unsafe.Add(a, uint32(bL)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = cJ
	jT = *(*float64)(unsafe.Add(a, uint32(bL)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = jT
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cJ
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = g5
	Fn10157(m, b+2768, b+1384, 6328, 4456680)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		p = h
		q = c
		f = b
		r = o
		s = n
		t = g
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = cL
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aW
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = g7
	Fn9870(m, b+2320, b+1368, b+1352, b+1336)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		p = h
		q = c
		f = b
		r = o
		s = n
		t = g
		goto a
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = g9
	D = al
	Q = z
	goto d
aM:
	if bx == 0 {
		D = al
		Q = z
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = z
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = g4
	ez = Fn10003(m, b+1400)
	a = m.M
	if ez == 0 {
		D = al
		Q = z
		goto d
	}
	goto M
ah:
	eJ = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = eJ
	goto aj
ai:
	jV = *(*float64)(unsafe.Add(a, uint32(n)))
	bQ = base.I32_trunc_sat_f64_u(jV)
	if bQ != 0 {
		goto aN
	}
	bR = 2
aO:
	*(*int32)(unsafe.Add(a, _consts[1])) = bR
	if bQ != 0 {
		goto aP
	}
	bS = o
aQ:
	be = bS
	goto ak
aN:
	bR = 1
	goto aO
aP:
	bS = n
	goto aQ
h:
	cQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = cQ
	goto i
al:
	if aB&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
		*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+2948)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+2952)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+2956)) = k
		*(*float64)(unsafe.Add(a, uint32(b)+2960)) = l
		*(*int32)(unsafe.Add(a, uint32(b)+2972)) = u
		*(*float64)(unsafe.Add(a, uint32(b)+2976)) = v
		*(*int32)(unsafe.Add(a, uint32(b)+2988)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+2992)) = y
		*(*int32)(unsafe.Add(a, uint32(b)+2996)) = A
		*(*int32)(unsafe.Add(a, uint32(b)+3000)) = B
		*(*int32)(unsafe.Add(a, uint32(b)+3004)) = aF
		bU = b + 2256
		*(*int64)(unsafe.Add(a, uint32(bU)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bU))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(aB)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = int64(uint64(aB)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = base.F64_convert_i32_u(base.I32_wrap_i64(aB))
	goto i
C:
	if bg != 2 {
		goto aR
	}
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(h))) = ht
	goto E
am:
	if cR == 0 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = aF
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = hr
	eP = Fn10003(m, b+1096)
	a = m.M
	if eP == 0 {
		goto D
	}
	goto C
aR:
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = hv
	D = bh
	Q = aF
	goto d
L:
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = Q
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = hA
	Fn10157(m, b+2208, b+1064, 440944, 4456896)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		p = h
		q = c
		f = b
		r = o
		s = n
		t = g
		goto a
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = cU
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = hB
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = 2
	bV = base.I32_wrap_i64(cU)
	bW = base.B2i32(2 < uint32(bV&-5)) & base.B2i32(bV&-129 != 67)
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = base.F64_convert_i32_u(bW)
	at = b + 2792
	au = b + 2808
	if bW == 0 {
		goto aS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = base.F64_convert_i32_u(D)
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = at
	eS = *(*int32)(unsafe.Add(a, _consts[0]))
	bX = eS + D
	cV = int64(*(*uint8)(unsafe.Add(a, uint32(bX)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = cV
	jZ = *(*float64)(unsafe.Add(a, uint32(bX)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2752)) = jZ
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cV
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = hC
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = aY
	Fn9881(m, b+2736, b+1048, b+1032)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		p = h
		q = c
		f = b
		r = o
		s = n
		t = g
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = Q
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = hE
	Fn10157(m, b+2176, b+1016, 521888, 4456968)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		p = h
		q = c
		f = b
		r = o
		s = n
		t = g
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = Q
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = hG
	Fn10157(m, b+2672, b+1000, 440944, 4457040)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		p = h
		q = c
		f = b
		r = o
		s = n
		t = g
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = Q
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = hM
	Fn9870(m, b+2160, b+984, b+968, b+952)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		p = h
		q = c
		f = b
		r = o
		s = n
		t = g
		goto a
	}
	dZ = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	*(*float64)(unsafe.Add(a, uint32(b)+2712)) = dZ
	cY = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = cY
	aZ = cY
	a7 = dZ
aT:
	*(*float64)(unsafe.Add(a, uint32(b)+2896)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = aZ
	if 1 < uint64(aZ+-1) {
		goto aU
	}
	d0 = float64(0)
	if base.F64_gt(a7, d0)|base.F64_lt(a7, d0) != 1 {
		goto p
	}
	aH = u
	aP = v
	goto c
aS:
	j0 = *(*float64)(unsafe.Add(a, uint32(b)+2712))
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	aZ = hN
	a7 = j0
	goto aT
p:
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = 37
	aA = base.F64_convert_i32_u(D)
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = aA
	eY = *(*int32)(unsafe.Add(a, _consts[0]))
	ay = eY + D
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = ay
	cZ = int64(*(*uint8)(unsafe.Add(a, uint32(ay)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = cZ
	j1 = *(*float64)(unsafe.Add(a, uint32(ay)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = j1
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cZ
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hS
	Fn283(m, b+2656, D, b+920, b+904)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		p = h
		q = c
		f = b
		r = o
		s = n
		t = g
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	if 1 < uint64(c0+-1) {
		goto aV
	}
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	d2 = float64(0)
	if base.F64_gt(d1, d2)|base.F64_lt(d1, d2) != 1 {
		aH = ay
		aP = aA
		goto c
	}
aW:
	e1 = 0
	bY = *(*int32)(unsafe.Add(a, _consts[6]))
	bZ = bY + 1
	*(*int32)(unsafe.Add(a, _consts[6])) = bZ
	e2 = *(*int32)(unsafe.Add(a, _consts[8]))
	if bY < e2 {
		b3 = bZ
		goto N
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = ay
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = Q
	e3 = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[6]))
	bj = *(*int32)(unsafe.Add(a, _consts[8]))
	if b0 <= bj {
		b1 = bj
		goto aX
	}
	bk = bj
aY:
	if bk != 0 {
		goto aZ
	}
	aG = 8
a0:
	if aG < b0 {
		bk = aG
		goto aY
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = aG
	b1 = aG
aX:
	e4 = 0
	e5 = *(*int32)(unsafe.Add(a, _consts[9]))
	b2 = Fn8674(m, e5, b1*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[9])) = b2
	if b2 != 0 {
		goto a1
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	if aZ == 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = Q
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = hP
	eX = Fn10003(m, b+936)
	a = m.M
	if eX != 0 {
		aH = u
		aP = v
		goto c
	}
	goto p
aV:
	if c0 == 0 {
		aH = ay
		aP = aA
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = ay
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = Q
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hU
	e0 = Fn10003(m, b+888)
	a = m.M
	if e0 == 0 {
		aH = ay
		aP = aA
		goto c
	}
	goto aW
N:
	e7 = *(*int32)(unsafe.Add(a, _consts[9]))
	b4 = e7 + b3*164 + -164
	b5 = b + 1628
	if b5 == 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(b4))) = b5
	b6 = 0
	ab = ay
	ao = aA
	am = at
	an = au
	av = g
	aw = D
	ax = Q
	goto q
a1:
	e6 = *(*int32)(unsafe.Add(a, _consts[6]))
	b3 = e6
	goto N
aZ:
	aG = bk << 1
	goto a0
a2:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	ff = 0
	fg = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = fg + -1
	ic = *(*int64)(unsafe.Add(a, _consts[10]))
	if ic != 38 {
		goto O
	}
	j4 = *(*float64)(unsafe.Add(a, _consts[11]))
	if base.I32_trunc_sat_f64_u(j4) != 0 {
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = ax
	id = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = id
	ie = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ie
	Fn10015(m, b+824)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		p = h
		q = c
		f = b
		r = o
		s = n
		t = g
		goto a
	}
	goto e
o:
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = h3
	goto aI
O:
	*(*int64)(unsafe.Add(a, uint32(an))) = 37
	ig = int64(*(*uint8)(unsafe.Add(a, uint32(ab)+128)))
	*(*int64)(unsafe.Add(a, uint32(am))) = ig
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = ao
	da = 4692847500023824384
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = da
	j5 = *(*float64)(unsafe.Add(a, uint32(ab)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = j5
	db = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = db
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = ax
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ii
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = db
	Fn9870(m, b+2000, b+872, b+856, b+840)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		p = h
		q = c
		f = b
		r = o
		s = n
		t = g
		goto a
	}
	b7 = ab
	d4 = ao
	b8 = am
	b9 = an
	ca = av
	cb = aw
	cc = ax
	goto K
n:
	*(*int64)(unsafe.Add(a, uint32(S))) = 37
	aj = base.F64_convert_i32_u(P)
	*(*float64)(unsafe.Add(a, uint32(b)+2800)) = aj
	fk = *(*int32)(unsafe.Add(a, _consts[0]))
	T = fk + P
	im = int64(*(*uint8)(unsafe.Add(a, uint32(T)+144)))
	*(*int64)(unsafe.Add(a, uint32(R))) = im
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = T
	j7 = *(*float64)(unsafe.Add(a, uint32(T)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = j7
	ap = T + 144
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = ap
	aq = T + 136
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = Z
	in = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = iq
	Fn283(m, b+2640, P, b+632, b+616)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		p = h
		q = c
		f = b
		r = o
		s = n
		t = g
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = Z
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = is
	Fn10157(m, b+1984, b+600, 222304, 4457904)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		p = h
		q = c
		f = b
		r = o
		s = n
		t = g
		goto a
	}
	it = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(S)))
	if iv&4294967167 != 67 {
		goto f
	}
	dc = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	if 1 < uint64(dc+-1) {
		goto a3
	}
	d6 = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	d7 = float64(0)
	if base.F64_gt(d6, d7)|base.F64_lt(d6, d7) == 1 {
		goto P
	}
	goto f
aG:
	if a2 == 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = Z
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = il
	fj = Fn10003(m, b+648)
	a = m.M
	if fj != 0 {
		F = i
		G = j
		H = k
		N = l
		I = X
		O = aa
		J = R
		K = S
		E = Y
		C = P
		L = Z
		goto b
	}
	goto n
P:
	fo = 0
	cd = *(*int32)(unsafe.Add(a, _consts[6]))
	ce = cd + 1
	*(*int32)(unsafe.Add(a, _consts[6])) = ce
	fp = *(*int32)(unsafe.Add(a, _consts[8]))
	if cd < fp {
		ci = ce
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = Z
	fq = 0
	cf = *(*int32)(unsafe.Add(a, _consts[6]))
	bm = *(*int32)(unsafe.Add(a, _consts[8]))
	if cf <= bm {
		cg = bm
		goto a4
	}
	bn = bm
a5:
	if bn != 0 {
		goto a6
	}
	aI = 8
a7:
	if aI < cf {
		bn = aI
		goto a5
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = aI
	cg = aI
a4:
	fr = 0
	fs = *(*int32)(unsafe.Add(a, _consts[9]))
	ch = Fn8674(m, fs, cg*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[9])) = ch
	if ch != 0 {
		goto a8
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	if dc == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = Z
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ix
	fn = Fn10003(m, b+584)
	a = m.M
	if fn == 0 {
		goto f
	}
	goto P
Q:
	fu = *(*int32)(unsafe.Add(a, _consts[9]))
	cj = fu + ci*164 + -164
	ck = b + 1628
	if ck == 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(cj))) = ck
	cl = 0
	ac = ap
	ad = aq
	U = T
	W = aj
	ae = X
	ak = aa
	V = R
	af = S
	ag = Y
	ah = P
	ai = Z
	goto r
a8:
	ft = *(*int32)(unsafe.Add(a, _consts[6]))
	ci = ft
	goto Q
a6:
	aI = bn << 1
	goto a7
a9:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	fF = 0
	fG = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = fG + -1
	i0 = *(*int64)(unsafe.Add(a, _consts[10]))
	if i0 != 38 {
		goto R
	}
	kb = *(*float64)(unsafe.Add(a, _consts[11]))
	if base.I32_trunc_sat_f64_u(kb) != 0 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = ai
	i1 = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = i1
	i2 = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = i2
	Fn10015(m, b+504)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		p = h
		q = c
		f = b
		r = o
		s = n
		t = g
		goto a
	}
	goto e
aE:
	de = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = df
	Fn10157(m, b+2592, b+488, 45176, 6252792)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		p = h
		q = c
		f = b
		r = o
		s = n
		t = g
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = ai
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = iJ
	Fn9870(m, b+1952, b+472, b+456, b+440)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		p = h
		q = c
		f = b
		r = o
		s = n
		t = g
		goto a
	}
	iK = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = iL
	goto aF
R:
	*(*int64)(unsafe.Add(a, uint32(V))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = W
	dp = 4692847912340684800
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = dp
	dq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = dq
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = U
	dr = int64(*(*uint8)(unsafe.Add(a, uint32(U)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = dr
	kc = *(*float64)(unsafe.Add(a, uint32(U)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = kc
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = ad
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dr
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = i3
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dq
	i4 = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = i4
	i5 = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = i5
	Fn9876(m, b+1808, b+568, b+552, b+536, b+520)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		p = h
		q = c
		f = b
		r = o
		s = n
		t = g
		goto a
	}
	F = ac
	G = ad
	H = U
	N = W
	I = ae
	O = ak
	J = V
	K = af
	E = ag
	C = ah
	L = ai
	goto b
I:
	*(*int64)(unsafe.Add(a, uint32(R))) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2784)) = aj
	dt = 4692848324657545216
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = dt
	du = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = du
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = T
	dv = int64(*(*uint8)(unsafe.Add(a, uint32(T)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = dv
	kd = *(*float64)(unsafe.Add(a, uint32(T)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+2768)) = kd
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = aq
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dv
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i8
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = du
	Fn9870(m, b+1760, b+216, b+200, b+184)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		p = h
		q = c
		f = b
		r = o
		s = n
		t = g
		goto a
	}
	F = ap
	G = aq
	H = T
	N = aj
	I = X
	O = aa
	J = R
	K = S
	E = Y
	C = P
	L = Z
	goto b
aC:
	if ds == 0 {
		F = ap
		G = aq
		H = T
		N = aj
		I = X
		O = aa
		J = R
		K = S
		E = Y
		C = P
		L = Z
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = T
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = Z
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i7
	fJ = Fn10003(m, b+232)
	a = m.M
	if fJ == 0 {
		F = ap
		G = aq
		H = T
		N = aj
		I = X
		O = aa
		J = R
		K = S
		E = Y
		C = P
		L = Z
		goto b
	}
	goto I
aq:
	*(*uint16)(unsafe.Add(a, uint32(az)+6)) = uint16(cp)
	goto ar
as:
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = 2
	fP = *(*int32)(unsafe.Add(a, _consts[0]))
	kj = *(*float64)(unsafe.Add(a, uint32(aU)))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP+base.I32_trunc_sat_f64_u(kj))))
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(fQ)+uint32(_consts[12]))))
	*(*float64)(unsafe.Add(a, uint32(aJ))) = base.F64_convert_i32_u(int32(uint32(fR)>>4) & 1)
	goto F
at:
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(aJ))) = 0
	goto F
k:
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = L
	Fn10017(m, 42, 243456)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		p = h
		q = c
		f = b
		r = o
		s = n
		t = g
		goto a
	}
	goto e
au:
	if dA == 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = L
	jv = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jw
	fS = Fn10003(m, b+104)
	a = m.M
	if fS != 0 {
		goto av
	}
	goto k
l:
	by = dD<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aR)) | -2251799813685248
	a6 = e
	goto G
aw:
	if base.F64_ge(aR, float64(0)) == 0 {
		goto ba
	}
	if base.F64_lt(aR, float64(4.294967296e+09)) != 0 {
		goto l
	}
ba:
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = L
	dH = Fn9997(m, aR)
	a = m.M
	by = dH
	a6 = dH
	goto G
ax:
	dG = 9221120237041090560
	goto ay
m:
	bz = dI<<43 | base.I64_extend_i32_u(co) | -2251799813685248
	bA = d
	goto H
az:
	if base.F64_ge(aQ, float64(0)) == 0 {
		goto bb
	}
	if base.F64_lt(aQ, float64(4.294967296e+09)) != 0 {
		goto m
	}
bb:
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+2948)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+2952)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+2956)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+2972)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+2988)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+2992)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+2996)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+3000)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+3004)) = L
	dM = Fn9997(m, aQ)
	a = m.M
	bz = dM
	bA = dM
	goto H
aA:
	dL = 9221120237041090560
	goto aB
ao:
	cr = int32(jD)
	m.G0 = f
	cs = *(*int32)(unsafe.Add(a, uint32(cr+4)))
	bp = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = f + 1628
	cu = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if cu == 0 {
		goto S
	}
	if ct == 0 {
		goto S
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bp)))
	if fY == ct {
		goto bc
	}
	bq = 0
bd:
	if bq != 0 {
		fZ = *(*int32)(unsafe.Add(a, uint32(f)+3004))
		f0 = *(*int32)(unsafe.Add(a, uint32(f)+3000))
		f1 = *(*int32)(unsafe.Add(a, uint32(f)+2996))
		f2 = *(*int32)(unsafe.Add(a, uint32(f)+2992))
		f3 = *(*int32)(unsafe.Add(a, uint32(f)+2988))
		kk = *(*float64)(unsafe.Add(a, uint32(f)+2976))
		f4 = *(*int32)(unsafe.Add(a, uint32(f)+2972))
		kl = *(*float64)(unsafe.Add(a, uint32(f)+2960))
		f5 = *(*int32)(unsafe.Add(a, uint32(f)+2956))
		f6 = *(*int32)(unsafe.Add(a, uint32(f)+2952))
		f7 = *(*int32)(unsafe.Add(a, uint32(f)+2948))
		jE = *(*int64)(unsafe.Add(a, uint32(f)+2936))
		jF = *(*int64)(unsafe.Add(a, uint32(f)+2928))
		h = p
		c = q
		b = f
		o = r
		n = s
		g = t
		bB = bq
		ba = cs
		e = jE
		d = jF
		i = f7
		j = f6
		k = f5
		l = kl
		u = f4
		v = kk
		x = f3
		y = f2
		A = f1
		B = f0
		z = fZ
		goto T
	}
	Fn66(m, bp, cs)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	bq = cu
	goto bd
}
func Fn5429(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var O, dD, b, ak, k, aM, aN, aO, n, g, aP, dE, al, dF, aQ, dG int32
	var P, dH, Q, dI, dJ, aR, dK, dL, dM, dN, aS, aT, dO, dP, aU, am int32
	var an, G, aV, dQ, dR, aW, dS, aX, dT, aY, aZ, c, a0, d, dU, a1 int32
	var a2, j, ao, dV, R, a3, ap, dW, o, a4, dX, dY, a5, dZ, aq, d0 int32
	var d1, d2, a6, d3, d4, d5, d6, d7, d8, d9, ea, a7, a8, eb, ec, ed int32
	var ee, ef, ar, eg, a9, as, i, ba, eh, ei, bb, ej, at, ek, el, em int32
	var bc, en, eo, ep, p, eq, er, es, et, eu, ev, ew, ex, ey, S, T int32
	var bd, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, A, eK, eL, eM int32
	var eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, s, U, eY, eZ, e0 int32
	var e1, e2, be, bf, B, bg, e3, e4, V, e5, bh, e6, e7, bi, C, bj int32
	var e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn int32
	var fo, fp, fq, fr, fs, ft, fu, bk, bl, fv, bm, bn, bo, fw, au, av int32
	var fx, aw, l, fy, H, ax, fz, fA, fB, bp, fC, fD, fE, ay, D, fF int32
	var fG, fH, bq, fI, fJ, fK, fL, fM, fN, fO, br, fP, fQ, fR, fS, fT int32
	var I, fU, bs, fV, az, fW, bt, fX, fY, fZ, f0, f1, bu, bv, aA, bw int32
	var bx, f2, aB, f3, f4, f5, f6, by, f7, bz, J, f8, bA, f9, bB, bC int32
	var ga, gb int32
	var q, h, K, gc, gd, ge, gf, gg, gh, gi, gj, W, gk, gl, gm, gn int64
	var gp, gq, e, gr, bD, bE, bF, bG, gs, gt, gu, gv, t, gw, gx, gy int64
	var gz, u, bH, bI, gA, gB, gC, gD, gE, gF, X, bJ, gG, gH, gI, bK int64
	var Y, gJ, gK, gL, gM, gN, bL, gO, bM, bN, bO, bP, E, bQ, bR, gP int64
	var gQ, bS, aC, gR, bT, gS, gT, bU, Z, bV, gU, bW, gV, gW, gX, gY int64
	var v, gZ, g0, g1, g2, w, bX, bY, g3, g4, g5, g6, g7, bZ, b0, g8 int64
	var b1, g9, aa, b2, ha, hb, aD, hc, hd, he, hf, hg, hh, hi, ab, b3 int64
	var hj, hk, hl, ac, hm, hn, ho, hp, hq, hr, hs, ht, b4, hu, b5, b6 int64
	var b7, b8, hv, hw, hx, hy, hz, hA, hB, hC, b9, hD, hE, hF, hG, hH int64
	var hI, hJ, hK, hL, hM, hN, hO, ca, cb, cc, cd, hP, hQ, ce, cf, hR int64
	var hS, cg, ch, hT, hU, hV, hW, ci, cj, hX, hY, hZ, h0, ck, cl, h1 int64
	var h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, cm, ad, ig int64
	var ih, aE, aF, ii, ij, cn, co, aG, ik, cp, cq, il, im, cr, in, io int64
	var ip, iq, ir, is, it, iu, cs, iv, iw, ct, cu, ix, iy, cv, cw, cx int64
	var iz, iA, cy, ae, iB, cz, cA, iC, iD, iE, iF, iG, iH, iI, iJ, iK int64
	var cB, iL, cC, cD, iM, iN, cE, iO, iP, cF, iQ, iR, iS, iT, iU, iV int64
	var cG, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, cH, i6, i7, i8, af int64
	var i9, ja, jb, jc, jd, je, jf, jg, cI, jh, ji, jj, jk, jl, jm, jn int64
	var jo, jp, cJ, cK, cL, jq, jr, cM, js, cN, cO, cP, cQ, jt, ju, ag int64
	var jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, cR, jF, jG, jH, jI, jJ int64
	var jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ int64
	var j0, j1, j2, j3, cS, j4, j5, j6, j7, j8, aH, j9, ka, kb, cT, kc int64
	var kd, ke, kf, kg, kh, ki, kj, kk, kl, km, kn, ko, kp, cU, cV, kq int64
	var kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, x, cW, cX, kD int64
	var kE, kF, kG, y, cY, cZ, kH, c0, kI, kJ, kK, c1, c2, c3, kL, c4 int64
	var c5, c6, c7, F, c8, c9, kM, kN, z, da, db, kO, dc, kP, kQ, kR int64
	var kS, kT, kU, kV, aI, kW, kX, L, aJ, kY, kZ, N, aK, k0, k1, dd int64
	var k2, k3, k4, k5, k6, k7, ah, k8, k9, la, lb, ai, de, df, lc, dg int64
	var dh, di, ld, le, lf, lg, lh, li, lj, lk, ll, lm, ln, lo, lp, lq int64
	var dj int64
	var r, aj, f, lr, dk, ls, dl, dm, lt, lu, lv, lw, lx, ly, dn, do float64
	var lz, lA, dp, dq, lB, lC, lD, lE, lF, lG, lH, lI, lJ, dr, ds, lK float64
	var lL, lM, dt, lN, du, lO, lP, lQ, lR, lS, lT, dv, dw, lU, lV, lW float64
	var lX, lY, lZ, l2, l3, dx, dy, l4, dz, l5, aL, l6, dA, l7, dB, dC float64
	_, _, _, _, _, _, _, _, _, _, _, _ = dJ, dN, dP, dQ, d9, eA, eD, eE, fD, fQ, fS, f7
	O = 0
	dD = m.G0
	b = dD - 4096
	m.G0 = b
	ak = l1 + 64
	k = l1 + 140
	aM = -1
	aN = O
	aO = O
	n = O
	g = O
	q = 0
	r = float64(0)
ae:
	if aM == 1 {
		c = aN
		a0 = aO
		d = n
		e = q
		f = r
		goto A
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3992)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3984)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3960)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3952)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3800)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3792)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3728)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3696)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = h
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if aP != 0 {
		goto af
	}
	dE = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if 1 <= al {
		goto ag
	}
	aI = -2251799813685248
ah:
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = int64(uint64(aI)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(base.I32_wrap_i64(aI))
	I = al
B:
	kW = *(*int64)(unsafe.Add(a, uint32(b)+3544))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = kX
	if I < 2 {
		aJ = -2251799813685248
		goto C
	}
	fU = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	L = *(*int64)(unsafe.Add(a, uint32(l1+fU)+176))
	if 18444492273895866367 < uint64(L) {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = L
	az = I
D:
	kY = *(*int64)(unsafe.Add(a, uint32(b)+3528))
	*(*int64)(unsafe.Add(a, uint32(b)+4040)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+3520))
	*(*int64)(unsafe.Add(a, uint32(b)+4032)) = kZ
	if az < 3 {
		aK = -2251799813685248
		goto E
	}
	fW = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	N = *(*int64)(unsafe.Add(a, uint32(l1+fW)+184))
	if 18444492273895866367 < uint64(N) {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = N
F:
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = k1
	dd = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	if dd == 0 {
		goto ak
	}
	if dd != 7 {
		goto G
	}
	l5 = *(*float64)(unsafe.Add(a, uint32(b)+4032))
	if base.I32_trunc_sat_f64_u(l5) != 0 {
		goto G
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = k
	Fn10017(m, 42, 96968)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = b + 4096
	return
H:
	ld = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(l1)+176)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(l1)+168)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(l1)+184)) = lf
	lg = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(l1)+192)) = lg
	lh = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(l1)+200)) = lh
	li = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(l1)+208)) = li
	*(*int64)(unsafe.Add(a, uint32(l1)+224)) = di
	*(*float64)(unsafe.Add(a, uint32(l1)+216)) = dC
	lj = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(l1)+232)) = lj
	lk = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(l1)+240)) = lk
	*(*int32)(unsafe.Add(a, uint32(l1)+280)) = bz
	ll = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(l1)+256)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(l1)+248)) = lm
	ln = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(l1)+264)) = ln
	lo = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(l1)+272)) = lo
	J = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if J == 0 {
		goto e
	}
	f8 = 0
	bA = *(*int32)(unsafe.Add(a, _consts[2]))
	if bA == f8 {
		goto e
	}
	if uint32(J) < uint32(bA) {
		goto al
	}
	f9 = *(*int32)(unsafe.Add(a, _consts[3]))
	bB = int32(uint32(J) >> 5)
	bC = f9 + bB&134217472 + bB&224
	lp = *(*int64)(unsafe.Add(a, uint32(bC)))
	lq = *(*int64)(unsafe.Add(a, uint32(bC)+16))
	if lp&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(J)>>4)))%64))&(lq^-1) == 0 {
		goto e
	}
al:
	ga = *(*int32)(unsafe.Add(a, _consts[4]))
	gb = 1
	*(*uint8)(unsafe.Add(a, uint32(ga+int32(uint32(J)>>9)))) = uint8(gb)
e:
	dj = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dj
	*(*int64)(unsafe.Add(a, uint32(l0))) = dj
	goto d
am:
	by = base.I32_trunc_sat_f64_u(aL)
	if by != 0 {
		goto an
	}
	dA = float64(1)
ao:
	ai = 0
	f7 = base.B2i32(ah == ai)
	if by != 0 {
		goto ap
	}
	de = 2
aq:
	df = *(*int64)(unsafe.Add(a, uint32(b)+3960))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = df
	lc = *(*int64)(unsafe.Add(a, uint32(b)+3952))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = lc
	if df != 0 {
		goto I
	}
	l7 = *(*float64)(unsafe.Add(a, uint32(b)+3968))
	if base.I32_trunc_sat_f64_u(l7) != 0 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = 4689017419987943424
I:
	if ah == ai {
		goto ar
	}
	dB = aL
as:
	if ah == ai {
		goto at
	}
	dg = ah
au:
	dh = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = dh
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = dh
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = 1
	bz = dE
	di = dg
	dC = dB
	goto H
a:
	f1 = int32(m.ExcTag)
	la = int64(m.ExcVals[0])
	m.ExcPending = 0
	if f1 == 0 {
		goto av
	}
	m.ExcPending = 1
aw:
	return
G:
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = k
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = k3
	Fn10157(m, b+3984, b+1992, 484624, 4454664)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+3992))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+3984))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = k5
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = k
	k6 = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = k7
	Fn10157(m, b+3488, b+1976, 316072, 4454736)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = k
	aL = *(*float64)(unsafe.Add(a, uint32(b)+3488))
	ah = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	k8 = *(*int64)(unsafe.Add(a, uint32(b)+4040))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(b)+4032))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = k9
	Fn10157(m, b+3952, b+1960, 222304, 4454808)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	goto am
A:
	if a0 != 0 {
		goto ax
	}
	dU = *(*int32)(unsafe.Add(a, uint32(c)))
	if dU == 2 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	a1 = 0
	a2 = Fn10106(m, a1, 2)
	a = m.M
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = j + a2
	*(*int32)(unsafe.Add(a, uint32(ao))) = a1
	*(*float64)(unsafe.Add(a, uint32(b)+3936)) = base.F64_convert_i32_u(a2)
	gr = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = gr
	bD = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = bD
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = bE
	bF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = bF
	bG = bD & 4294967295
	if bG == bF {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	gs = *(*int64)(unsafe.Add(a, uint32(b)+4056))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+4048))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gt
	Fn9115(m, b+3904, b+856)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gv
	Fn10116(m, b+840)
	a = m.M
ay:
	R = j + d
	lr = *(*float64)(unsafe.Add(a, uint32(b)+3920))
	a3 = base.I32_trunc_sat_f64_u(lr)
	ap = j + a3
	dW = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	dk = base.F64_convert_i32_u(d)
	o = 0
K:
	if bG != 72 {
		goto az
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if a4 <= o {
		goto f
	}
	if uint32(a4) <= uint32(o) {
		goto g
	}
	dX = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if uint32(dX) <= uint32(o) {
		goto g
	}
	dY = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	t = *(*int64)(unsafe.Add(a, uint32(j+dY+o<<3)))
	if t == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(t) {
		goto aA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = t
h:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = aC
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = gR
	if base.I32_wrap_i64(aC) != 0 {
		bU = aC
		goto aB
	}
	bT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = bT
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = base.F64_convert_i32_u(a3)
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bT
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = gS
	Fn9424(m, b+3872, b+568, o)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	bU = gT
aB:
	Z = bU
	ar = o + 1
aC:
	lw = *(*float64)(unsafe.Add(a, uint32(b)+3872))
	*(*float64)(unsafe.Add(a, uint32(b)+3888)) = lw
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = Z
	bV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = bV
	gU = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = gU
	bW = Z & 4294967295
	if bW == 72 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	gV = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gW
	Fn9115(m, b+3856, b+552)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gY
	Fn10116(m, b+536)
	a = m.M
aD:
	lx = *(*float64)(unsafe.Add(a, uint32(b)+3872))
	a9 = base.I32_trunc_sat_f64_u(lx)
	as = j + a9
	i = 0
c:
	if bW != 72 {
		goto aE
	}
	ba = *(*int32)(unsafe.Add(a, uint32(as)))
	if ba <= i {
		goto i
	}
	if uint32(ba) <= uint32(i) {
		goto j
	}
	eh = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if uint32(eh) <= uint32(i) {
		goto j
	}
	ei = *(*int32)(unsafe.Add(a, uint32(as)+4))
	v = *(*int64)(unsafe.Add(a, uint32(j+ei+i<<3)))
	if v == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(v) {
		goto aF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = v
k:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = b0
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = g8
	if base.I32_wrap_i64(b0) != 0 {
		goto aG
	}
	b1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = b1
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = base.F64_convert_i32_u(a9)
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b1
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g9
	Fn9424(m, b+3808, b+472, i)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
aG:
	p = i + 1
l:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = aa
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = aa
	if aa == 0 {
		goto aH
	}
	if aa != 7 {
		goto L
	}
	lA = *(*float64)(unsafe.Add(a, uint32(b)+3824))
	if base.I32_trunc_sat_f64_u(lA) != 0 {
		goto L
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	Fn10017(m, 42, 96968)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	goto b
af:
	gc = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+4056)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(l1)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+4048)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(l1)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l1)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(l1)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+4000)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l1)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+4008)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l1)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+3968)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(l1)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+3976)) = gj
	aj = *(*float64)(unsafe.Add(a, uint32(l1)+216))
	W = *(*int64)(unsafe.Add(a, uint32(l1)+224))
	gk = *(*int64)(unsafe.Add(a, uint32(l1)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+3944)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l1)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+3936)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l1)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l1)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = gn
	P = *(*int32)(unsafe.Add(a, uint32(l1)+280))
	switch aP + -1 {
	case 0:
		goto aI
	case 1:
		goto M
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = k
	dH = m.G0
	Q = dH - 16
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(Q))) = 33554836
	dI = *(*int32)(unsafe.Add(a, _consts[7]))
	dJ = Fn9991(m, dI, 33554854, Q)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	dF = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	K = *(*int64)(unsafe.Add(a, uint32(l1+dF)+168))
	if !(18444492273895866367 < uint64(K)) {
		*(*int64)(unsafe.Add(a, uint32(b)+3544)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+3536)) = K
		I = al
		goto B
	}
	if K&4398046511104 == 0 {
		aI = K
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = k
	aQ = b + 3536
	*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aQ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(K)), float64(2.251799813685248e+15))
	dG = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	I = dG
	goto B
M:
	dN = 0
	aS = *(*int32)(unsafe.Add(a, _consts[6]))
	aT = aS + 1
	*(*int32)(unsafe.Add(a, _consts[6])) = aT
	dO = *(*int32)(unsafe.Add(a, _consts[8]))
	if aS < dO {
		aX = aT
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = k
	dP = 0
	aU = *(*int32)(unsafe.Add(a, _consts[6]))
	am = *(*int32)(unsafe.Add(a, _consts[8]))
	if aU <= am {
		aV = am
		goto aJ
	}
	an = am
aK:
	if an != 0 {
		goto aL
	}
	G = 8
aM:
	if G < aU {
		an = G
		goto aK
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = G
	aV = G
aJ:
	dQ = 0
	dR = *(*int32)(unsafe.Add(a, _consts[9]))
	aW = Fn8674(m, dR, aV*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[9])) = aW
	if aW != 0 {
		goto aN
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = aR
	dK = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if dK == aR {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = W
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = k
	gp = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l1)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gq
	Fn10015(m, b+2008)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	goto b
aO:
	dM = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = dM
	goto M
N:
	dT = *(*int32)(unsafe.Add(a, _consts[9]))
	aY = dT + aX*164 + -164
	aZ = b + 2028
	if aZ == 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ
	c = k
	a0 = 0
	d = P
	e = W
	f = aj
	goto A
aN:
	dS = *(*int32)(unsafe.Add(a, _consts[6]))
	aX = dS
	goto N
aL:
	G = an << 1
	goto aM
aP:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	kz = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = kC
	Fn9150(m, b+3888, b+168, b+152, aw)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	l3 = *(*float64)(unsafe.Add(a, uint32(b)+3920))
	ax = H + base.I32_trunc_sat_f64_u(l3)
	fz = *(*int32)(unsafe.Add(a, uint32(ax)))
	if uint32(fz) < 3 {
		goto m
	}
	fA = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if uint32(fA) <= 2 {
		goto m
	}
	fB = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	x = *(*int64)(unsafe.Add(a, uint32(H+fB)+16))
	if x == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(x) {
		goto aQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = x
n:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	if 1 < uint64(cX+-1) {
		goto aR
	}
	dx = *(*float64)(unsafe.Add(a, uint32(b)+3152))
	dy = float64(0)
	if base.F64_gt(dx, dy)|base.F64_lt(dx, dy) == 1 {
		goto P
	}
Q:
	kU = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = kU
	kV = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = kV
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	fS = 0
	fT = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = fT + -1
	bz = d
	di = e
	dC = f
	goto H
J:
	bk = g
aS:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = bl
	fv = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if fv == bl {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	kw = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if kw == 38 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 1
aV:
	au = ak
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	kx = *(*int64)(unsafe.Add(a, uint32(au)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = ky
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	fx = *(*int32)(unsafe.Add(a, uint32(c)))
	if fx == 2 {
		bk = av
		goto aS
	}
	aw = av
	l = av
	goto O
ax:
	eA = 0
	eB = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = eB + -1
	hI = *(*int64)(unsafe.Add(a, _consts[10]))
	if hI != 38 {
		goto R
	}
	lD = *(*float64)(unsafe.Add(a, _consts[11]))
	if base.I32_trunc_sat_f64_u(lD) != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	hJ = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hJ
	hK = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hK
	Fn10015(m, b+872)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	goto b
g:
	bS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = bS
	goto h
f:
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	if gD != 0 {
		goto aX
	}
	lt = *(*float64)(unsafe.Add(a, uint32(b)+3904))
	if base.I32_trunc_sat_f64_u(lt) == 0 {
		goto aY
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	Fn10117(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gF
	Fn9116(m, b+3232, b+792)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
aY:
	d5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	switch d5 {
	case 0:
		goto aZ
	case 1:
		goto a0
	default:
	}
	bN = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = bN
	bO = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = bO
	bP = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = bP
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = E
	bQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = bQ
	bR = 4692843101977313280
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = E
	Fn9118(m, b+2944, b+648, b+632, b+616, b+600)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gQ
	Fn10015(m, b+584)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	goto b
az:
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gx
	Fn9207(m, b+3440, b+824)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = gz
	ls = *(*float64)(unsafe.Add(a, uint32(b)+3904))
	aq = j + base.I32_trunc_sat_f64_u(ls)
	d0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if uint32(d0) < 3 {
		goto o
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if uint32(d1) <= 2 {
		goto o
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	u = *(*int64)(unsafe.Add(a, uint32(j+d2)+16))
	if u == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(u) {
		goto a1
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = u
p:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if 1 < uint64(bI+-1) {
		goto a2
	}
	dl = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	dm = float64(0)
	if base.F64_gt(dl, dm)|base.F64_lt(dl, dm) != 1 {
		goto q
	}
	goto f
aA:
	if t&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
		*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
		*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
		a5 = b + 3472
		*(*int64)(unsafe.Add(a, uint32(a5)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a5))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto h
o:
	bH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = bH
	goto p
a1:
	if u&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
		*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
		*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
		a6 = b + 3424
		*(*int64)(unsafe.Add(a, uint32(a6)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a6))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto p
q:
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	Z = gC
	ar = o
	goto aC
a2:
	if bI == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	gA = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gB
	d3 = Fn10003(m, b+808)
	a = m.M
	if d3 != 0 {
		goto f
	}
	goto q
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	a7 = 0
	a8 = Fn10106(m, a7, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+a8))) = a7
	bL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = bL
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = base.F64_convert_i32_u(a8)
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bL
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = gO
	Fn9115(m, b+3920, b+776)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	bM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = bM
	ec = *(*int32)(unsafe.Add(a, uint32(c)))
	if ec == 2 {
		goto J
	}
	aw = 0
	l = g
	goto O
aZ:
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3920)) = dk
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = X
	bJ = int64(*(*uint8)(unsafe.Add(a, uint32(R)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = bJ
	lu = *(*float64)(unsafe.Add(a, uint32(R)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = lu
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bJ
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gG
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = X
	Fn9881(m, b+3888, b+760, b+744)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = gI
	Fn10157(m, b+3200, b+728, 244040, 4455024)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = bK
	lv = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = lv
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3184)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bK
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = Y
	gK = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = gN
	Fn9876(m, l0, b+712, b+696, b+680, b+664)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	d9 = 0
	ea = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = ea + -1
	goto d
j:
	bZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = bZ
	goto k
i:
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	if g5 != 0 {
		goto a3
	}
	lz = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	if base.I32_trunc_sat_f64_u(lz) == 0 {
		o = ar
		goto K
	}
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	Fn10117(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = g7
	Fn9116(m, b+3248, b+488)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	o = ar
	goto K
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = g0
	Fn9207(m, b+3376, b+520)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = g2
	ly = *(*float64)(unsafe.Add(a, uint32(b)+3856))
	at = j + base.I32_trunc_sat_f64_u(ly)
	ek = *(*int32)(unsafe.Add(a, uint32(at)))
	if uint32(ek) < 3 {
		goto r
	}
	el = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if uint32(el) <= 2 {
		goto r
	}
	em = *(*int32)(unsafe.Add(a, uint32(at)+4))
	w = *(*int64)(unsafe.Add(a, uint32(j+em)+16))
	if w == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(w) {
		goto a4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = w
s:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	if 1 < uint64(bY+-1) {
		goto a5
	}
	dn = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	do = float64(0)
	if base.F64_gt(dn, do)|base.F64_lt(dn, do) != 1 {
		p = i
		goto l
	}
	goto i
aF:
	if v&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
		*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
		*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
		bb = b + 3408
		*(*int64)(unsafe.Add(a, uint32(bb)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bb))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3408)) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto k
r:
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = bX
	goto s
a4:
	if w&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
		*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
		*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
		bc = b + 3360
		*(*int64)(unsafe.Add(a, uint32(bc)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bc))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto s
a5:
	if bY == 0 {
		p = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = g4
	en = Fn10003(m, b+504)
	a = m.M
	if en == 0 {
		p = i
		goto l
	}
	goto i
L:
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = hb
	Fn10157(m, b+3344, b+456, 484952, 4454880)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = aD
	hc = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = hc
	if 1 < uint64(aD+-1) {
		goto a6
	}
	dp = *(*float64)(unsafe.Add(a, uint32(b)+3808))
	dq = float64(0)
	if base.F64_gt(dp, dq)|base.F64_lt(dp, dq) != 1 {
		i = p
		goto c
	}
a7:
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = 37
	hf = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = hi
	*(*float64)(unsafe.Add(a, uint32(b)+3744)) = dk
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = ab
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(R)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+3736)) = b3
	lB = *(*float64)(unsafe.Add(a, uint32(R)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3728)) = lB
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b3
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hj
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ab
	Fn9881(m, b+3712, b+424, b+408)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3720))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3712))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = hl
	Fn10157(m, b+3696, b+392, 244040, 4454952)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = hn
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ac
	ho = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3704))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+3696))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ht
	Fn9933(m, b+3792, b+376, b+360, b+344, b+328, b+312)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = b4
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = hu
	if base.I32_wrap_i64(b4) != 0 {
		goto a8
	}
	lC = *(*float64)(unsafe.Add(a, uint32(b)+3808))
	if base.I32_trunc_sat_f64_u(lC) == 0 {
		i = p
		goto c
	}
a8:
	ew = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if ew == 0 {
		goto a9
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = b6
	b7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = b7
	b8 = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b7
	Fn9303(m, b+3744, b+296, b+280, -378767545)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	hv = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3744))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hA
	Fn9870(m, b+3776, b+264, b+248, b+232)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	i = p
	goto c
a6:
	if aD == 0 {
		i = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = he
	es = Fn10003(m, b+440)
	a = m.M
	if es == 0 {
		i = p
		goto c
	}
	goto a7
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	S = Fn10049(m, dW, 72)
	a = m.M
	T = j + S
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = S + 16
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(T))) = bd
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	hB = *(*int64)(unsafe.Add(a, uint32(b)+3800))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+3792))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hC
	Fn10109(m, S, bd, b+216)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T))) = 1
	b9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = b9
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = base.F64_convert_i32_u(S)
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3944))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3936))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hF
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b9
	Fn9301(m, b+3280, b+200, b+184)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = hH
	i = p
	goto c
R:
	eD = 8
	hL = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(b)+3688)) = hL
	eE = 0
	hM = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(b)+3680)) = hM
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	hN = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = hN
	hO = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = hO
	Fn10157(m, b+2864, b+1944, 125304, 4455168)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = cb
	eG = Fn10129(m, b+1928, 222400, 39)
	a = m.M
	if eG == 0 {
		goto S
	}
	eH = *(*int32)(unsafe.Add(a, uint32(b)+3688))
	if eH != 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	Fn10017(m, 42, 96824)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	goto b
S:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	if cm == 0 {
		goto bb
	}
	if cm != 7 {
		goto T
	}
	lF = *(*float64)(unsafe.Add(a, uint32(b)+4000))
	if base.I32_trunc_sat_f64_u(lF) != 0 {
		goto T
	}
bb:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = ad
bc:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = aG
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = ik
	if aG == 0 {
		goto t
	}
	if aG != 7 {
		goto bd
	}
	lG = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	if base.I32_trunc_sat_f64_u(lG) == 0 {
		goto t
	}
bd:
	cp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = cp
	cq = 4676634170280116224
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cq
	il = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = im
	Fn8883(m, b+2688, b+1672, b+1656)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = cr
	in = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = in
	if cr != 1 {
		goto U
	}
	io = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	if io != 1 {
		goto U
	}
	lH = *(*float64)(unsafe.Add(a, uint32(b)+3904))
	lI = *(*float64)(unsafe.Add(a, uint32(b)+4016))
	*(*float64)(unsafe.Add(a, uint32(b)+4016)) = base.F64_add(lH, lI)
t:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	if cs == 0 {
		goto be
	}
	if cs != 7 {
		goto V
	}
	lJ = *(*float64)(unsafe.Add(a, uint32(b)+3680))
	if base.I32_trunc_sat_f64_u(lJ) != 0 {
		goto V
	}
be:
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	Fn10017(m, 42, 96968)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	goto b
ba:
	cc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = cc
	cd = 4645603753121021952
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = hQ
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = cc
	Fn8916(m, b+3584, b+1912, b+1896, 1841185875, 4455240)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+3592))
	if A == 58 {
		goto W
	}
	if A == 195 {
		goto W
	}
	if A != 67 {
		goto bf
	}
W:
	ce = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = ce
	cf = 4696022614726934528
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = hS
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = ce
	Fn9281(m, b+3568, b+1880, b+1864)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
bg:
	eN = *(*int32)(unsafe.Add(a, uint32(b)+3576))
	if eN != 58 {
		goto bh
	}
	ck = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = ck
	cl = 4645603753121021952
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = h2
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ck
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = h4
	Fn9241(m, b+2768, b+1752, b+1736, 1841185875, b+1720, 1)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = h6
bi:
	id = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = ie
	goto S
bf:
	if A < 6 {
		goto u
	}
	if A != 7 {
		goto bj
	}
	lE = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	if base.I32_trunc_sat_f64_u(lE) == 0 {
		goto u
	}
bj:
	if A|128 == 195 {
		goto u
	}
	cg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = cg
	ch = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = hU
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = cg
	Fn9293(m, b+3552, b+1848, b+1832)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
bk:
	ci = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = ci
	cj = 4696022614726934528
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3560))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3552))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = hY
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = ci
	Fn9233(m, b+2800, b+1816, b+1800)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = h0
	goto bg
u:
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3584))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = hW
	goto bk
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ia
	Fn9166(m, b+2736, b+1784, 392, b+1768, 4455312, 1)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = ic
	goto bi
T:
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	ig = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ih
	Fn10157(m, b+2720, b+1704, 263336, 4455384)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+3664)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+3672)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	ii = *(*int64)(unsafe.Add(a, uint32(b)+4008))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+4000))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ij
	Fn10157(m, b+2704, b+1688, 263352, 4455456)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = cn
	goto bc
U:
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = is
	Fn9558(m, b+2672, b+1640, b+1624)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	it = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+4024)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+4016)) = iu
	goto t
V:
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = iw
	Fn10157(m, b+2656, b+1608, 128032, 4455528)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = iy
	Fn10157(m, b+2640, b+1592, 228608, 4455600)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = cv
	cx = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	if 1 < uint64(cx+-1) {
		goto bl
	}
	dr = *(*float64)(unsafe.Add(a, uint32(b)+3920))
	ds = float64(0)
	if base.F64_gt(dr, ds)|base.F64_lt(dr, ds) == 1 {
		goto X
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	ku = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = kv
	Fn10015(m, b+888)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	goto b
X:
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3920)) = base.F64_convert_i32_u(d)
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	U = s + d
	cy = int64(*(*uint8)(unsafe.Add(a, uint32(U)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = cy
	lK = *(*float64)(unsafe.Add(a, uint32(U)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3904)) = lK
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = cy
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = iB
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ae
	Fn9881(m, b+2624, b+1560, b+1544)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = cA
	Fn10157(m, b+2592, b+1528, 315992, 4455672)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = iC
	lL = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = lL
	iD = *(*int64)(unsafe.Add(a, uint32(b)+4016))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+4024))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = iE
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = iG
	Fn10157(m, b+3840, b+1512, 222232, 4455744)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3848))
	*(*int64)(unsafe.Add(a, uint32(b)+3832)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3840))
	*(*int64)(unsafe.Add(a, uint32(b)+3824)) = iI
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = iK
	Fn10157(m, b+2576, b+1496, 222240, 4455816)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	cB = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = cB
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = iL
	if cB != 1 {
		goto bm
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = 1
	lM = *(*float64)(unsafe.Add(a, uint32(b)+3808))
	dt = base.F64_add(lM, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+3776)) = dt
	be = 1
	du = dt
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	bf = 2
	Fn9120(m, b+3760, bf)
	a = m.M
	lO = *(*float64)(unsafe.Add(a, uint32(b)+3760))
	B = s + base.I32_trunc_sat_f64_u(lO)
	lP = *(*float64)(unsafe.Add(a, uint32(b)+3824))
	*(*float64)(unsafe.Add(a, uint32(B)+24)) = lP
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*uint8)(unsafe.Add(a, uint32(B)+16)) = uint8(iP)
	*(*uint8)(unsafe.Add(a, uint32(B)+17)) = uint8(be)
	*(*float64)(unsafe.Add(a, uint32(B)+32)) = du
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(bf)
	bg = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[14])))
	if bg != 0 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	e3 = Fn10115(m, 535088)
	a = m.M
	cF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = cF
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = base.F64_convert_i32_u(e3)
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = iS
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cF
	Fn9394(m, b+2512, b+1448, 2324832, b+1432)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
bp:
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3768))
	*(*int64)(unsafe.Add(a, uint32(b)+3752)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+3760))
	*(*int64)(unsafe.Add(a, uint32(b)+3744)) = iU
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	Fn9120(m, b+3728, 2)
	a = m.M
	lQ = *(*float64)(unsafe.Add(a, uint32(b)+3728))
	V = s + base.I32_trunc_sat_f64_u(lQ)
	lR = *(*float64)(unsafe.Add(a, uint32(b)+3744))
	*(*float64)(unsafe.Add(a, uint32(V)+24)) = lR
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3752))
	*(*uint8)(unsafe.Add(a, uint32(V)+16)) = uint8(iV)
	e5 = 1
	*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(e5)
	bh = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[15])))
	if bh != 0 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	e6 = Fn10115(m, 535120)
	a = m.M
	cG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = cG
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = base.F64_convert_i32_u(e6)
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = iY
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cG
	Fn9394(m, b+2480, b+1416, 2324904, b+1400)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
br:
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+3720)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+3712)) = i0
	*(*int64)(unsafe.Add(a, uint32(b)+3704)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+3696)) = f
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3664))
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3672))
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = i2
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	bi = 2
	Fn9120(m, b+2464, bi)
	a = m.M
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = i4
	lS = *(*float64)(unsafe.Add(a, uint32(b)+3568))
	C = s + base.I32_trunc_sat_f64_u(lS)
	*(*uint8)(unsafe.Add(a, uint32(C)+16)) = uint8(e)
	*(*float64)(unsafe.Add(a, uint32(C)+24)) = f
	lT = *(*float64)(unsafe.Add(a, uint32(b)+3584))
	*(*float64)(unsafe.Add(a, uint32(C)+32)) = lT
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3592))
	*(*uint8)(unsafe.Add(a, uint32(C)+17)) = uint8(i5)
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(bi)
	bj = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[16])))
	if bj != 0 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	e8 = Fn10115(m, 535144)
	a = m.M
	cH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = cH
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = base.F64_convert_i32_u(e8)
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = i8
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cH
	Fn9394(m, b+2432, b+1384, 2324976, b+1368)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
bt:
	af = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ja
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = af
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+3728))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+3736))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+3576))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+3568))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = jg
	Fn9933(m, b+3600, b+1352, b+1336, b+1320, b+1304, b+1288)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	cI = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	if 1 < uint64(cI+-1) {
		goto bu
	}
	dv = *(*float64)(unsafe.Add(a, uint32(b)+3616))
	dw = float64(0)
	if base.F64_gt(dv, dw)|base.F64_lt(dv, dw) == 1 {
		goto Y
	}
Z:
	jT = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	if jV&4294967167 != 67 {
		goto bv
	}
	jW = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = jX
bw:
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = j1
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = j3
	Fn10157(m, b+2208, b+1016, 392, 4456032)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = cS
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = j4
	if cS&4294967167 != 67 {
		goto bx
	}
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = j6
by:
	aH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = 0
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ka
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = 4692566780961357824
	kb = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = kb
	lX = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = lX
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = 4691705451039948800
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	Fn10143(m, b+2176, 5, b+2096)
	a = m.M
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = cT
	kc = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+3872)) = kc
	if cT != 1 {
		goto aa
	}
	kd = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	if kd != 1 {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = 1
	lY = *(*float64)(unsafe.Add(a, uint32(b)+3872))
	lZ = *(*float64)(unsafe.Add(a, uint32(b)+3600))
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = base.F64_add(lY, lZ)
bz:
	fo = *(*int32)(unsafe.Add(a, uint32(b)+3928))
	if fo != 0 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	Fn10017(m, 42, 96824)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	goto b
bl:
	if cx == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	iz = *(*int64)(unsafe.Add(a, uint32(b)+3928))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3920))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = iA
	eX = Fn10003(m, b+1576)
	a = m.M
	if eX == 0 {
		goto v
	}
	goto X
bm:
	cC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = cC
	cD = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	iM = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = iN
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cC
	Fn9558(m, b+2560, b+1480, b+1464)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = cE
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = iO
	lN = *(*float64)(unsafe.Add(a, uint32(b)+3776))
	be = base.I32_wrap_i64(cE)
	du = lN
	goto bn
bo:
	*(*uint16)(unsafe.Add(a, uint32(B)+6)) = uint16(bg)
	goto bp
bq:
	*(*uint16)(unsafe.Add(a, uint32(V)+6)) = uint16(bh)
	goto br
bs:
	*(*uint16)(unsafe.Add(a, uint32(C)+6)) = uint16(bj)
	goto bt
ab:
	fr = *(*int32)(unsafe.Add(a, uint32(b)+3688))
	if fr != 0 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	Fn10017(m, 42, 96824)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	goto b
Y:
	jj = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	if jl&4294967167 != 67 {
		goto bC
	}
	jm = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = jn
bD:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = cK
	cL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = 4691705451039948800
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	Fn10143(m, b+2384, 3, b+2336)
	a = m.M
	jq = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = jr
	cM = int64(*(*uint8)(unsafe.Add(a, uint32(U)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+3880)) = cM
	lU = *(*float64)(unsafe.Add(a, uint32(U)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+3872)) = lU
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cM
	js = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = js
	Fn10157(m, b+2320, b+1240, 6328, 4455888)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = cN
	cP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = cP
	cQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	jt = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ju
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cP
	Fn9878(m, b+3824, b+1224, b+1208)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	jv = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = jw
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ag
	jx = *(*int64)(unsafe.Add(a, uint32(b)+3824))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+3832))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = jE
	Fn9924(m, b+2288, b+1192, b+1176, b+1160, b+1144, b+1128, b+1112)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+3816)) = cR
	jF = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+3808)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	if jG != 1 {
		goto ac
	}
	if cR != 1 {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = 1
	lV = *(*float64)(unsafe.Add(a, uint32(b)+3888))
	lW = *(*float64)(unsafe.Add(a, uint32(b)+3808))
	*(*float64)(unsafe.Add(a, uint32(b)+3776)) = base.F64_add(lV, lW)
bE:
	fh = *(*int32)(unsafe.Add(a, uint32(b)+3928))
	if fh != 0 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	Fn10017(m, 42, 96824)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	goto b
bu:
	if cI == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	jh = *(*int64)(unsafe.Add(a, uint32(b)+3624))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3616))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ji
	fb = Fn10003(m, b+1272)
	a = m.M
	if fb == 0 {
		goto Z
	}
	goto Y
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	jo = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = jp
	Fn9072(m, b+2400, b+1256)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	goto bD
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	jH = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+3808))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+3816))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = jK
	Fn9558(m, b+2256, b+1096, b+1080)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	jL = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+3784)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+3776)) = jM
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	jN = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+3776))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+3784))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = jQ
	Fn9166(m, b+2240, b+1064, 392, b+1048, 4455960, 1)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	jR = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+3768)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+3760)) = jS
	goto ab
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	jY = *(*int64)(unsafe.Add(a, uint32(b)+3976))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+3968))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = jZ
	Fn9072(m, b+2224, b+1032)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	goto bw
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = j8
	Fn9072(m, b+2192, b+1000)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	goto by
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	ke = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+3600))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+3608))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = kh
	Fn9558(m, b+2080, b+984, b+968)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	ki = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+3856)) = kj
	goto bz
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	kk = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = kn
	Fn9166(m, b+2064, b+952, 392, b+936, 4456104, 1)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	ko = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+3848)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+3840)) = kp
	goto ab
bB:
	cU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = cU
	cV = 4692844338927894528
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	kq = *(*int64)(unsafe.Add(a, uint32(b)+3688))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+3680))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = kr
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cU
	Fn9166(m, b+2048, b+920, 125304, b+904, 4456176, 1)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	ks = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = kt
	goto v
aT:
	fw = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = fw
	goto aV
aU:
	l2 = *(*float64)(unsafe.Add(a, uint32(ak)))
	bm = base.I32_trunc_sat_f64_u(l2)
	if bm != 0 {
		goto bG
	}
	bn = 2
bH:
	*(*int32)(unsafe.Add(a, _consts[1])) = bn
	if bm != 0 {
		goto bI
	}
	bo = l1 + 48
bJ:
	au = bo
	goto aW
bG:
	bn = 1
	goto bH
bI:
	bo = ak
	goto bJ
m:
	cW = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = cW
	goto n
aQ:
	if x&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+4064)) = l
		*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
		*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
		bp = b + 3152
		*(*int64)(unsafe.Add(a, uint32(bp)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bp))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto n
P:
	if aw != 2 {
		goto bK
	}
	kF = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kG
	fD = 0
	fE = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = fE + -1
	goto d
aR:
	if cX == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	kD = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = kE
	fC = Fn10003(m, b+136)
	a = m.M
	if fC == 0 {
		goto Q
	}
	goto P
bK:
	l4 = *(*float64)(unsafe.Add(a, uint32(b)+3936))
	ay = base.I32_trunc_sat_f64_u(l4)
	D = H + ay
	fF = *(*int32)(unsafe.Add(a, uint32(D)))
	if fF == 0 {
		goto w
	}
	fG = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if fG == 0 {
		goto w
	}
	fH = *(*int32)(unsafe.Add(a, uint32(D)+4))
	y = *(*int64)(unsafe.Add(a, uint32(H+fH)))
	if y == 0 {
		goto w
	}
	if 18444492273895866367 < uint64(y) {
		goto bL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = y
x:
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = cZ
	kH = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = kH
	if base.I32_wrap_i64(cZ) != 0 {
		goto bM
	}
	c0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = base.F64_convert_i32_u(ay)
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c0
	kI = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = kI
	Fn9424(m, b+3120, b+120, 0)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = kK
bM:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(b)+3928)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(b)+3920)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c2
	Fn10157(m, b+3088, b+104, 54560, 4455096)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = c3
	kL = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = kL
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = 2
	c4 = c3 & 4294967295
	if c4 == 6 {
		goto bN
	}
	dz = float64(0)
bO:
	*(*float64)(unsafe.Add(a, uint32(b)+3888)) = dz
	if c4 != 6 {
		goto bP
	}
	c5 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = c5
	c6 = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = c6
	c7 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = c7
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = F
	c8 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = c8
	c9 = 4692841452709871616
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	Fn9118(m, b+3072, b+72, b+56, b+40, b+24)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	kM = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kN
	Fn10015(m, b+8)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	goto b
w:
	cY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = cY
	goto x
bL:
	if y&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+4064)) = l
		*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
		*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
		bq = b + 3136
		*(*int64)(unsafe.Add(a, uint32(bq)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bq))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto x
bN:
	dz = float64(1)
	goto bO
bP:
	fM = *(*int32)(unsafe.Add(a, uint32(D)))
	if fM == 0 {
		goto y
	}
	fN = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if fN == 0 {
		goto y
	}
	fO = *(*int32)(unsafe.Add(a, uint32(D)+4))
	z = *(*int64)(unsafe.Add(a, uint32(H+fO)))
	if z == 0 {
		goto y
	}
	if 18444492273895866367 < uint64(z) {
		goto bQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = z
z:
	db = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = db
	kO = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = kO
	if base.I32_wrap_i64(db) != 0 {
		goto bR
	}
	dc = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = base.F64_convert_i32_u(ay)
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dc
	kP = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kP
	Fn9424(m, b+2976, b+88, 0)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+3912)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+3904)) = kR
bR:
	kS = *(*int64)(unsafe.Add(a, uint32(b)+3912))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = kS
	kT = *(*int64)(unsafe.Add(a, uint32(b)+3904))
	*(*int64)(unsafe.Add(a, uint32(l0))) = kT
	fQ = 0
	fR = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = fR + -1
	goto d
y:
	da = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = da
	goto z
bQ:
	if z&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+4068)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+4064)) = l
		*(*int64)(unsafe.Add(a, uint32(b)+4072)) = e
		*(*float64)(unsafe.Add(a, uint32(b)+4080)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+4092)) = c
		br = b + 2992
		*(*int64)(unsafe.Add(a, uint32(br)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(br))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = int64(uint64(z)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto z
C:
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = int64(uint64(aJ)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = base.F64_convert_i32_u(base.I32_wrap_i64(aJ))
	az = I
	goto D
ai:
	if L&4398046511104 == 0 {
		aJ = L
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = k
	bs = b + 3520
	*(*int64)(unsafe.Add(a, uint32(bs)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(bs))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(L)), float64(2.251799813685248e+15))
	fV = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	az = fV
	goto D
E:
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = int64(uint64(aK)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3504)) = base.F64_convert_i32_u(base.I32_wrap_i64(aK))
	goto F
aj:
	if N&4398046511104 == 0 {
		aK = N
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4068)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4064)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+4072)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+4080)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4092)) = k
	bt = b + 3504
	*(*int64)(unsafe.Add(a, uint32(bt)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(bt))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(N)), float64(2.251799813685248e+15))
	goto F
av:
	bu = int32(la)
	m.G0 = b
	bv = *(*int32)(unsafe.Add(a, uint32(bu+4)))
	aA = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = b + 2028
	bx = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if bx == 0 {
		goto ad
	}
	if bw == 0 {
		goto ad
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if f2 == bw {
		goto bS
	}
	aB = 0
bT:
	if aB != 0 {
		f3 = *(*int32)(unsafe.Add(a, uint32(b)+4092))
		l6 = *(*float64)(unsafe.Add(a, uint32(b)+4080))
		lb = *(*int64)(unsafe.Add(a, uint32(b)+4072))
		f4 = *(*int32)(unsafe.Add(a, uint32(b)+4068))
		f5 = *(*int32)(unsafe.Add(a, uint32(b)+4064))
		aM = aB
		aN = f3
		aO = bv
		n = f4
		g = f5
		q = lb
		r = l6
		goto ae
	}
	Fn66(m, aA, bv)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	aB = bx
	goto bT
an:
	dA = aL
	goto ao
ap:
	de = ai
	goto aq
ar:
	dB = dA
	goto as
at:
	dg = de
	goto au
}
func Fn6774(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bn, b, bo, bp, bq, br, bs, bt, d, L, x, f, N, bu, bv, O int32
	var bw, y, bx, by, bz, P, bA, bB, bC, s, t, bD, Q, z, p, bE int32
	var bF, bG, R, bH, bI, bJ, S, bK, bL, bM, bN, T, bO, bP, bQ, bR int32
	var A, bS, bT, bU, U, B, e, V, bV, bW, W, bX, C, bY, bZ, b0 int32
	var X, b1, b2, b3, q, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce int32
	var cf, cg, Y, D, g, Z, ch, ci, aa, cj, E, ck, cl, cm, ab, cn int32
	var co, cp, v, cq, cr, cs, ac, r, ad, ct, cu, cv, cw, cx, cy, cz int32
	var cA int32
	var c, cB, cC, cD, cE, ae, af, cF, cG, cH, cI, h, cJ, cK, cL, cM int64
	var i, ag, ah, cN, cO, cP, cQ, cR, ai, aj, ak, cS, al, cT, cU, F int64
	var am, an, cV, cW, ao, ap, G, aq, w, u, cX, ar, as, cY, at, au int64
	var av, cZ, c0, c1, c2, c3, c4, c5, j, aw, ax, c6, c7, ay, az, c8 int64
	var c9, aA, aB, da, db, dc, aC, H, dd, aD, de, df, aE, I, J, dg int64
	var dh, di, dj, aF, aG, aH, dk, dl, dm, dn, k, do, dp, dq, dr, l int64
	var aI, aJ, ds, dt, du, dv, dw, aK, aL, dx, aM, dy, aN, aO, aP, aQ int64
	var dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, aR, aS int64
	var aT, aU, aV, aW, aX, aY, dN, dO, dP, dQ, n, dR, dS, dT, dU, o int64
	var aZ, a0, dV, dW, dX, dY, dZ, a1, a2, d0, a3, d1, a4, a5, a6, a7 int64
	var a8, a9, ba, bb, d2, d3, bc, d4, d5, d6, d7, d8, d9, ea, eb, ec int64
	var bd, ed, be, ee, ef, bf int64
	var eg, eh, bg, bh, ei, ej, ek, el, em, en, K, bi, eo, bj, bk, ep float64
	var eq, er, bl, bm, es, et, eu, ev float64
	bn = m.G0
	b = bn - 3568
	m.G0 = b
	if 33030144 <= uint32(b+1520) {
		goto w
	}
	bo = *(*int32)(unsafe.Add(a, _consts[17]))
	if uint32(bo-(b+1520)) < 131073 {
		goto w
	}
	Fn8678(m, b+1520)
	a = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
w:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c
	cB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cC
	Fn10157(m, b+1504, b+912, 127048, 4851240)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cE
	Fn10157(m, b+1488, b+896, 622128, 4851312)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ae
	eg = *(*float64)(unsafe.Add(a, uint32(b)+1488))
	af = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1496)))
	if af == 72 {
		goto G
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cG
	Fn9115(m, b+1472, b+880)
	a = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cI
	Fn10116(m, b+864)
	a = m.M
G:
	bt = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	L = base.I32_trunc_sat_f64_u(eg)
	x = d + L
	f = bt
x:
	if af != 72 {
		goto H
	}
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if N <= f {
		goto b
	}
	if uint32(N) <= uint32(f) {
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(bu) <= uint32(f) {
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(x)+4))
	h = *(*int64)(unsafe.Add(a, uint32(d+bv+f<<3)))
	if h == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(h) {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = h
d:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ak
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cS
	if base.I32_wrap_i64(ak) != 0 {
		goto J
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(L)
	al = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = al
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cT
	Fn9424(m, b+1440, b+800, f)
	a = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
J:
	s = f + 1
e:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = cU
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = F
	am = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = am
	t = base.I32_wrap_i64(am)
	if uint32(t+-80) < 12 {
		at = F
		goto y
	}
	ej = *(*float64)(unsafe.Add(a, uint32(b)+1456))
	an = 0
	if t == 72 {
		w = an
		goto z
	}
	if t == 195 {
		w = an
		goto z
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cW
	Fn9115(m, b+1184, b+784)
	a = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ao
	Fn10116(m, b+768)
	a = m.M
	ek = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	Q = base.I32_trunc_sat_f64_u(ek)
	G = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	aq = G & 4294967295
	if aq != 0 {
		goto A
	}
	if Q != 0 {
		goto A
	}
	w = G
z:
	if t != 72 {
		at = w
		goto y
	}
	z = base.I32_trunc_sat_f64_u(ej)
	p = d + z
	bE = *(*int32)(unsafe.Add(a, uint32(p)))
	if bE == 0 {
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if bF == 0 {
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	u = *(*int64)(unsafe.Add(a, uint32(d+bG)))
	if u == 0 {
		goto f
	}
	if uint64(u) <= 18444492273895866367 {
		goto B
	}
	if u&4398046511104 == 0 {
		goto K
	}
	R = b + 1184
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(R))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
	cX = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1192)))
	ar = cX
L:
	if ar != 0 {
		goto B
	}
f:
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(z)
	as = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = as
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cY
	Fn9424(m, b+1184, b+752, 0)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
B:
	bI = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(bI) < 2 {
		goto C
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 < uint32(bJ) {
		goto M
	}
C:
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aC
g:
	H = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = H
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dd
	if base.I32_wrap_i64(H) != 0 {
		aE = H
		goto N
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(z)
	aD = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aD
	de = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = de
	Fn9424(m, b+1408, b+736, 1)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	aE = df
N:
	en = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	A = 0
	K = en
	I = aE
	J = w
D:
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = I
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = K
	if J != 0 {
		goto O
	}
	if A == 0 {
		goto P
	}
O:
	Fn10117(m)
	a = m.M
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dh
	Fn9116(m, b+1184, b+560)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
P:
	di = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dj
	Fn10157(m, b+1184, b+544, 622176, 4851384)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aG
	bi = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = bi
	aH = aG & 4294967295
	if aH == 72 {
		goto Q
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dl
	Fn9115(m, b+1392, b+528)
	a = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dn
	Fn10116(m, b+512)
	a = m.M
Q:
	U = base.I32_trunc_sat_f64_u(bi)
	B = d + U
	e = 0
h:
	if aH != 72 {
		goto R
	}
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if V <= e {
		goto i
	}
	if uint32(V) <= uint32(e) {
		goto j
	}
	bV = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(bV) <= uint32(e) {
		goto j
	}
	bW = *(*int32)(unsafe.Add(a, uint32(B)+4))
	k = *(*int64)(unsafe.Add(a, uint32(d+bW+e<<3)))
	if k == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(k) {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = k
k:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aL
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dx
	if base.I32_wrap_i64(aL) != 0 {
		goto T
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(U)
	aM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aM
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dy
	Fn9424(m, b+1360, b+448, e)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
T:
	q = e + 1
l:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aN
	Fn10157(m, b+1184, b+432, 3152, 4851456)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aP
	Fn10157(m, b+1344, b+416, 139696, 4851528)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dA
	b6 = Fn10129(m, b+400, 98512, 12)
	a = m.M
	if b6 != 0 {
		goto U
	}
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dC
	b7 = Fn10129(m, b+384, 98552, 18)
	a = m.M
	if b7 == 0 {
		e = q
		goto h
	}
U:
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dE
	Fn10157(m, b+1328, b+368, 3152, 4985232)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dG
	Fn10157(m, b+1312, b+352, 597000, 4985304)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dI
	Fn10157(m, b+1296, b+336, 596928, 4985376)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dK
	Fn6775(m, b+1184, l1, b+320)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dM
	Fn10157(m, b+1184, b+304, 3152, 4985448)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aR
	Fn10157(m, b+1184, b+288, 597000, 4985520)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aT
	Fn10157(m, b+1184, b+272, 596928, 4985592)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aV
	Fn10157(m, b+1280, b+256, 263232, 4985664)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aX
	eq = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	aY = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1288)))
	if aY == 72 {
		goto V
	}
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dO
	Fn9115(m, b+1264, b+240)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dQ
	Fn10116(m, b+224)
	a = m.M
V:
	Y = base.I32_trunc_sat_f64_u(eq)
	D = d + Y
	g = 0
W:
	if aY != 72 {
		goto X
	}
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if Z <= g {
		goto m
	}
	if uint32(Z) <= uint32(g) {
		goto n
	}
	ch = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(ch) <= uint32(g) {
		goto n
	}
	ci = *(*int32)(unsafe.Add(a, uint32(D)+4))
	n = *(*int64)(unsafe.Add(a, uint32(d+ci+g<<3)))
	if n == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(n) {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = n
o:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = a2
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = d0
	if base.I32_wrap_i64(a2) != 0 {
		goto Z
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_u(Y)
	a3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a3
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d1
	Fn9424(m, b+1232, b+160, g)
	a = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
Z:
	v = g + 1
p:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a4
	Fn10157(m, b+1184, b+144, 183536, 4985736)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = a6
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = a8
	a9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a9
	Fn3499(m, b+1184, l1, b+128)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ba
	bb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bb
	et = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	Fn3499(m, b+1184, l1, b+112)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	eu = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	ac = 2
	Fn9120(m, b+1200, ac)
	a = m.M
	ev = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	r = d + base.I32_trunc_sat_f64_u(ev)
	*(*uint8)(unsafe.Add(a, uint32(r)+16)) = uint8(d2)
	*(*uint8)(unsafe.Add(a, uint32(r)+17)) = uint8(d3)
	*(*float64)(unsafe.Add(a, uint32(r)+32)) = eu
	*(*float64)(unsafe.Add(a, uint32(r)+24)) = et
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(ac)
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	if ad != 0 {
		goto aa
	}
	ct = Fn10115(m, 664304)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(ct)
	bc = 72
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bc
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d6
	Fn9394(m, b+1184, b+96, 2421168, b+80)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
ab:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+1224))
	if cv == 0 {
		goto E
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ea
	Fn9166(m, b+1184, b+64, 621704, b+48, 4985808, 1)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ec
	Fn10157(m, b+1184, b+32, 183536, 4985880)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bd
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ed
	if base.I32_wrap_i64(bd) == 0 {
		goto ac
	}
	be = 7
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = be
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ef
	bf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bf
	*(*int64)(unsafe.Add(a, uint32(b))) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = be
	Fn9166(m, b+1216, b+16, 268120, b, 4985952, 1)
	a = m.M
	cy = m.ExcPending
	if cy == 0 {
		g = v
		goto W
	}
a:
	return
ac:
	Fn10017(m, 42, 96824)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	Fn10017(m, 42, 96824)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aj
	goto d
b:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	if cP != 0 {
		goto ad
	}
	ei = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	if base.I32_trunc_sat_f64_u(ei) == 0 {
		goto ae
	}
ad:
	Fn10117(m)
	a = m.M
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cR
	Fn9116(m, b+1184, b+816)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
ae:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	m.G0 = b + 3568
	return
H:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cK
	Fn9207(m, b+1184, b+848)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = cM
	eh = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	y = d + base.I32_trunc_sat_f64_u(eh)
	bx = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(bx) < 3 {
		goto q
	}
	by = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(by) <= 2 {
		goto q
	}
	bz = *(*int32)(unsafe.Add(a, uint32(y)+4))
	i = *(*int64)(unsafe.Add(a, uint32(d+bz)+16))
	if i == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(i) {
		goto af
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = i
r:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if 1 < uint64(ah+-1) {
		goto ag
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	bh = float64(0)
	if base.F64_gt(bg, bh)|base.F64_lt(bg, bh) != 1 {
		s = f
		goto e
	}
	goto b
I:
	if h&4398046511104 != 0 {
		O = b + 1184
		*(*int64)(unsafe.Add(a, uint32(O)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto d
q:
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ag
	goto r
af:
	if i&4398046511104 != 0 {
		P = b + 1152
		*(*int64)(unsafe.Add(a, uint32(P)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(P))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto r
ag:
	if ah == 0 {
		s = f
		goto e
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cO
	bA = Fn10003(m, b+832)
	a = m.M
	if bA == 0 {
		s = f
		goto e
	}
	goto b
F:
	if S != 67 {
		goto ah
	}
	ay = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ay
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = az
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = az
	Fn9060(m, b+1184, b+592, b+576)
	a = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
ai:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	em = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	A = 0
	K = em
	I = dc
	J = at
	goto D
aj:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aw
	ax = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ax
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ax
	Fn9060(m, b+1184, b+656, b+640)
	a = m.M
	bO = m.ExcPending
	if bO != 0 {
		goto a
	}
	goto F
M:
	bN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	j = *(*int64)(unsafe.Add(a, uint32(d+bN)+8))
	if j == 0 {
		goto C
	}
	if 18444492273895866367 < uint64(j) {
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = j
	goto g
A:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c2
	Fn9207(m, b+1184, b+720)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c4
	Fn9207(m, b+1184, b+704)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	el = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	A = base.B2i32(aq == 0) | base.B2i32(Q != 0)
	K = el
	I = c5
	J = G
	goto D
y:
	S = t & -129
	if S == 67 {
		goto aj
	}
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = au
	av = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = av
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = av
	Fn9878(m, b+1184, b+688, b+672)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	goto F
K:
	ar = int64(uint64(u)>>43) & 255
	goto L
ak:
	if j&4398046511104 != 0 {
		T = b + 1184
		*(*int64)(unsafe.Add(a, uint32(T)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(T))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto g
ah:
	aA = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aA
	aB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = aB
	da = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = aB
	Fn9878(m, b+1184, b+624, b+608)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	goto ai
j:
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aK
	goto k
i:
	du = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	if du != 0 {
		goto al
	}
	ep = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	if base.I32_trunc_sat_f64_u(ep) == 0 {
		f = s
		goto x
	}
al:
	Fn10117(m)
	a = m.M
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dw
	Fn9116(m, b+1184, b+464)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	f = s
	goto x
R:
	do = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dp
	Fn9207(m, b+1184, b+496)
	a = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dr
	eo = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	C = d + base.I32_trunc_sat_f64_u(eo)
	bY = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(bY) < 3 {
		goto s
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(bZ) <= 2 {
		goto s
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	l = *(*int64)(unsafe.Add(a, uint32(d+b0)+16))
	if l == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(l) {
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = l
t:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	if 1 < uint64(aJ+-1) {
		goto an
	}
	bj = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	bk = float64(0)
	if base.F64_gt(bj, bk)|base.F64_lt(bj, bk) != 1 {
		q = e
		goto l
	}
	goto i
S:
	if k&4398046511104 != 0 {
		W = b + 1184
		*(*int64)(unsafe.Add(a, uint32(W)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(W))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto k
s:
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = aI
	goto t
am:
	if l&4398046511104 != 0 {
		X = b + 1024
		*(*int64)(unsafe.Add(a, uint32(X)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(X))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto t
an:
	if aJ == 0 {
		q = e
		goto l
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dt
	b1 = Fn10003(m, b+480)
	a = m.M
	if b1 == 0 {
		q = e
		goto l
	}
	goto i
n:
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = a1
	goto o
m:
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	if dX != 0 {
		goto ao
	}
	es = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	if base.I32_trunc_sat_f64_u(es) == 0 {
		e = q
		goto h
	}
ao:
	Fn10117(m)
	a = m.M
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dZ
	Fn9116(m, b+1184, b+176)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	e = q
	goto h
X:
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dS
	Fn9207(m, b+1184, b+208)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dU
	er = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	E = d + base.I32_trunc_sat_f64_u(er)
	ck = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(ck) < 3 {
		goto u
	}
	cl = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(cl) <= 2 {
		goto u
	}
	cm = *(*int32)(unsafe.Add(a, uint32(E)+4))
	o = *(*int64)(unsafe.Add(a, uint32(d+cm)+16))
	if o == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(o) {
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = o
v:
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if 1 < uint64(a0+-1) {
		goto aq
	}
	bl = *(*float64)(unsafe.Add(a, uint32(b)+992))
	bm = float64(0)
	if base.F64_gt(bl, bm)|base.F64_lt(bl, bm) != 1 {
		v = g
		goto p
	}
	goto m
Y:
	if n&4398046511104 != 0 {
		aa = b + 1184
		*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aa))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto o
u:
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aZ
	goto v
ap:
	if o&4398046511104 != 0 {
		ab = b + 992
		*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ab))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto v
aq:
	if a0 == 0 {
		v = g
		goto p
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dW
	cn = Fn10003(m, b+192)
	a = m.M
	if cn == 0 {
		v = g
		goto p
	}
	goto m
aa:
	*(*uint16)(unsafe.Add(a, uint32(r)+6)) = uint16(ad)
	goto ab
	goto E
}
func Fn6775(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c9, a, da, db, dc, W, d, w, dd, X, de, df, dg, dh, Y, x int32
	var di, Z, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, aa, ab, A int32
	var e, ac, du, dv, dw, dx, B, dy, dz, dA, ad, dB, g, dC, h, f int32
	var ae, dD, dE, af, C, dF, dG, dH, dI, dJ, dK, dL, ag, dM, dN, dO int32
	var D, dP, dQ, ah, j, dR, dS, ai, dT, dU, dV, dW, aj, dX, dY, dZ int32
	var ak, al, d0, d1, d2, d3, am, d4, d5, d6, an, d7, d8, d9, ea, ao int32
	var eb, ec, ed, ee, ap, ef, eg, eh, ei, ej, ek, el, em, aq, k, en int32
	var eo, ar, ep, eq, er, es, et, eu, ev, ew, ex, as, ey, ez, eA, eB int32
	var eC, eD, eE, eF, eG, at, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ int32
	var au, E, i, av, eR, eS, eT, eU, F, eV, eW, eX, aw, eY, G, eZ int32
	var e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff int32
	var fg, fh, fi, fj, ax, l, fk, ay, fl, fm, fn, fo, az, n, fp, aA int32
	var fq, fr, fs, aB, o, ft, aC, fu, fv, fw int32
	var c, fx, fy, fz, fA, aD, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK int64
	var fL, fM, fN, aE, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ int64
	var f0, f1, f2, f3, f4, f5, f6, f7, f8, aF, v, aG, aH, aI, aJ, f9 int64
	var aK, ga, gb, aL, aM, p, gc, H, aN, gd, ge, I, gf, gg, J, q int64
	var aO, aP, gh, gi, r, K, aQ, aR, gj, gk, aS, aT, gl, gm, aU, aV int64
	var gn, gp, aW, aX, gq, gr, aY, aZ, gs, gt, a0, a1, gu, gv, a2, a3 int64
	var gw, gx, a4, a5, gy, a6, a7, gz, gA, a8, a9, ba, bb, gB, bc, gC int64
	var gD, gE, bd, gF, gG, be, bf, gH, gI, bg, bh, gJ, gK, bi, bj, gL int64
	var gM, bk, bl, gN, gO, bm, bn, gP, gQ, bo, bp, gR, gS, bq, br, gT int64
	var gU, bs, bt, gV, gW, bu, bv, gX, gY, bw, gZ, g0, bx, g1, g2, by int64
	var bz, bA, bB, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf int64
	var hg, bC, hh, hi, hj, bD, bE, hk, hl, hm, hn, ho, hp, hq, hr, hs int64
	var ht, bF, bG, bH, bI, hu, hv, bJ, hw, hx, bK, hy, hz, bL, hA, hB int64
	var bM, bN, bO, bP, hC, hD, hE, hF, bQ, bR, bS, bT, bU, bV, hG, hH int64
	var hI, hJ, hK, hL, bW, hM, hN, hO, hP, hQ, bX, bY, bZ, s, b0, b1 int64
	var b2, b3, b4, hR, hS, hT, hU, b5, b6, b7, b8, b9, ca, hV, hW, hX int64
	var hY, hZ, h0, h1, L, cb, cc, cd, h2, h3, ce, cf, t, h4, N, cg int64
	var h5, h6, O, h7, h8, u, ch, ci, h9, ia, ib, y, ic, id, cj, ie int64
	var ig, ck, cl, cm, cn, ih, ii, ij, ik, co, cp, cq, cr, il, im, in int64
	var io, ip, iq, cs, ct, cu, cv, ir, is, P, it, iu, iv, iw, cw, cx int64
	var cy, cz, ix, iy, iz, iA, cA, cB, iB, iC, iD, iE, iF, iG, iH, iI int64
	var iJ, cC, cD, Q, iK, cE, iL, iM, cF, cG, R, iN, iO, cH, iP, iQ int64
	var cI, cJ, cK, cL, iR, iS, iT, iU, iV, cM, iW, iX, iY, iZ, i0, i1 int64
	var i2, i3, i4, i5, i6, cN, cO, i7, i8, i9, ja, jb, cP, jc, jd, je int64
	var jf, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, cQ int64
	var ju, jv, jw, jx, jy, jz, jA, jB, jC, cR int64
	var jD, jE, jF, jG, cS, jH, S, T, jI, cT, cU, z, cV, jJ, jK, jL float64
	var cW, cX, jM, cY, cZ, jN, jO, jP, c0, jQ, U, jR, c1, c2, jS, c3 float64
	var c4, c5, V, c6, jT, jU, jV, c7, c8, jW, jX, jY, jZ, j0, j1 float64
	c9 = m.G0
	a = c9 - 5712
	m.G0 = a
	if 33030144 <= uint32(a+3600) {
		goto t
	}
	da = *(*int32)(unsafe.Add(b, _consts[17]))
	if uint32(da-(a+3600)) < 131073 {
		goto t
	}
	Fn8678(m, a+3600)
	b = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
t:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = c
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
	fx = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = fx
	fy = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = fy
	Fn6774(m, a+5696, l1, a+2592)
	b = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	fz = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = fA
	W = 2
	Fn9120(m, a+3568, W)
	b = m.M
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	jD = *(*float64)(unsafe.Add(b, uint32(a)+3568))
	w = d + base.I32_trunc_sat_f64_u(jD)
	*(*uint8)(unsafe.Add(b, uint32(w)+16)) = uint8(W)
	*(*int64)(unsafe.Add(b, uint32(w)+24)) = 4607182418800017408
	dd = 1
	*(*uint16)(unsafe.Add(b, uint32(w))) = uint16(dd)
	X = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[19])))
	if X != 0 {
		goto G
	}
	de = Fn10115(m, 660184)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3312)) = base.F64_convert_i32_u(de)
	aD = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = aD
	fB = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = fB
	fC = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = fC
	fD = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = fD
	Fn9394(m, a+5696, a+2576, 2415624, a+2560)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
H:
	fE = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = fE
	fF = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = fF
	fG = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = fG
	fH = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = fH
	Fn6025(m, a+5696, l1, a+2544, a+2528)
	b = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	fI = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = fJ
	Fn5665(m, a+5696, l1, a+2512)
	b = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	fK = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = fL
	Y = 2
	Fn9120(m, a+5696, Y)
	b = m.M
	fM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = fM
	fN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = fN
	jE = *(*float64)(unsafe.Add(b, uint32(a)+3568))
	x = d + base.I32_trunc_sat_f64_u(jE)
	*(*uint8)(unsafe.Add(b, uint32(x)+16)) = uint8(Y)
	*(*int64)(unsafe.Add(b, uint32(x)+24)) = 4607182418800017408
	di = 1
	*(*uint16)(unsafe.Add(b, uint32(x))) = uint16(di)
	Z = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[22])))
	if Z != 0 {
		goto I
	}
	dj = Fn10115(m, 662192)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3296)) = base.F64_convert_i32_u(dj)
	aE = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = aE
	fO = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = fP
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+3296))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = fQ
	Fn9394(m, a+5696, a+2496, 2418792, a+2480)
	b = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
J:
	fR = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = fR
	fS = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = fU
	Fn5822(m, a+3536, l1, a+2464, a+2448)
	b = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	fV = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = fV
	fW = *(*int64)(unsafe.Add(b, uint32(a)+3536))
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = fW
	Fn10157(m, a+3520, a+2432, 220952, 4957296)
	b = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	fX = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = fX
	fY = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+3536))
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = fZ
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = f0
	Fn9881(m, a+3552, a+2416, a+2400)
	b = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	f1 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = f1
	f2 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = f2
	Fn6771(m, a+5696, l1, a+2384)
	b = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = f3
	f4 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = f4
	Fn6769(m, a+5696, l1, a+2368)
	b = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	dq = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if dq == 0 {
		goto K
	}
	f5 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = f5
	f6 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = f7
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = f8
	Fn9166(m, a+3584, a+2352, 621912, a+2336, 4983000, 1)
	b = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	aF = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = aF
	v = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = v
	aG = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = v
	aH = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = v
	Fn8869(m, a+3504, a+2320, a+2304, a+2288)
	b = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	aI = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = aJ
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = f9
	aK = aJ & 4294967295
	if aK == 72 {
		goto L
	}
	ga = *(*int64)(unsafe.Add(b, uint32(a)+3552))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = ga
	gb = *(*int64)(unsafe.Add(b, uint32(a)+3560))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = gb
	Fn9115(m, a+5696, a+2272)
	b = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = aL
	Fn10116(m, a+2256)
	b = m.M
L:
	aa = d + l1
	jF = *(*float64)(unsafe.Add(b, uint32(a)+3584))
	ab = base.I32_trunc_sat_f64_u(jF)
	A = d + ab
	e = 0
c:
	if aK != 72 {
		goto M
	}
	ac = *(*int32)(unsafe.Add(b, uint32(A)))
	if ac <= e {
		goto i
	}
	if uint32(ac) <= uint32(e) {
		goto f
	}
	du = *(*int32)(unsafe.Add(b, uint32(A)+8))
	if uint32(du) <= uint32(e) {
		goto f
	}
	dv = *(*int32)(unsafe.Add(b, uint32(A)+4))
	p = *(*int64)(unsafe.Add(b, uint32(d+dv+e<<3)))
	if p == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(p) {
		goto N
	}
	I = 1
	S = base.F64_reinterpret_i64(p)
u:
	g = e + 1
	r = I
	z = S
j:
	*(*float64)(unsafe.Add(b, uint32(a)+3520)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = r
	K = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = K
	Fn10157(m, a+5696, a+1360, 139696, 4983072)
	b = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = aQ
	cV = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*float64)(unsafe.Add(b, uint32(a)+3472)) = cV
	h = base.I32_wrap_i64(aQ)
	if h|128 != 195 {
		goto b
	}
	f = d + base.I32_trunc_sat_f64_u(cV)
	ae = *(*int32)(unsafe.Add(b, uint32(f)))
	switch ae + -5 {
	case 0:
		goto O
	case 1:
		goto P
	case 2:
		goto Q
	case 3, 4, 6, 8, 10, 12, 13:
		goto b
	case 5:
		goto R
	case 7:
		goto S
	case 9:
		goto T
	case 11:
		goto U
	case 14:
		goto V
	default:
	}
	if ae == 29 {
		goto W
	}
b:
	hK = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = hK
	hL = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = hL
	Fn10157(m, a+5696, a+96, 139696, 4984224)
	b = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = bW
	hM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = hM
	if bW&4294967167 != 67 {
		goto X
	}
	hN = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = hN
	hO = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = hO
Y:
	bX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = bX
	bY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = bY
	bZ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = 4693931481049858048
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = bX
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = bZ
	s = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = s
	at = a + 5696
	Fn10143(m, at, 3, a+2768)
	b = m.M
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = b1
	b2 = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = b2
	b3 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = s
	b4 = 7
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = b4
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = s
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = s
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = b4
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = b1
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = s
	Fn9118(m, at, a+64, a+48, a+32, a+16)
	b = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	hR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = hR
	hS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a))) = hS
	Fn10015(m, a)
	b = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
G:
	*(*uint16)(unsafe.Add(b, uint32(w)+6)) = uint16(X)
	goto H
I:
	*(*uint16)(unsafe.Add(b, uint32(x)+6)) = uint16(Z)
	goto J
i:
	hX = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	if hX != 0 {
		goto Z
	}
	jN = *(*float64)(unsafe.Add(b, uint32(a)+3568))
	if base.I32_trunc_sat_f64_u(jN) == 0 {
		goto aa
	}
Z:
	Fn10117(m)
	b = m.M
	hY = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = hY
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = hZ
	Fn9116(m, a+5696, a+2208)
	b = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
aa:
	h0 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = h0
	h1 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = h1
	Fn10157(m, a+5696, a+2192, 263232, 4984296)
	b = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = L
	cb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = cb
	cc = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = cb
	cd = L & 4294967295
	if cd == 72 {
		goto ab
	}
	h2 = *(*int64)(unsafe.Add(b, uint32(a)+3584))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = h2
	h3 = *(*int64)(unsafe.Add(b, uint32(a)+3592))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = h3
	Fn9115(m, a+5696, a+2176)
	b = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = ce
	Fn10116(m, a+2160)
	b = m.M
ab:
	jO = *(*float64)(unsafe.Add(b, uint32(a)+3568))
	au = base.I32_trunc_sat_f64_u(jO)
	E = d + au
	i = 0
v:
	if cd != 72 {
		goto ac
	}
	av = *(*int32)(unsafe.Add(b, uint32(E)))
	if av <= i {
		goto k
	}
	if uint32(av) <= uint32(i) {
		goto g
	}
	eR = *(*int32)(unsafe.Add(b, uint32(E)+8))
	if uint32(eR) <= uint32(i) {
		goto g
	}
	eS = *(*int32)(unsafe.Add(b, uint32(E)+4))
	t = *(*int64)(unsafe.Add(b, uint32(d+eS+i<<3)))
	if t == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(t) {
		goto ad
	}
	O = 1
	U = base.F64_reinterpret_i64(t)
w:
	G = i + 1
	y = O
	c3 = U
ae:
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = y
	*(*float64)(unsafe.Add(b, uint32(a)+3520)) = c3
	ic = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = ic
	id = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = id
	Fn8778(m, a+2720, a+1696)
	b = m.M
	cj = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	if 1 < uint64(cj+-1) {
		goto af
	}
	c4 = *(*float64)(unsafe.Add(b, uint32(a)+2720))
	c5 = float64(0)
	if base.F64_gt(c4, c5)|base.F64_lt(c4, c5) == 1 {
		goto x
	}
y:
	ip = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = ip
	iq = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = iq
	Fn10157(m, a+5696, a+1552, 183536, 4984512)
	b = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = ct
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = ct
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = cs
	Fn10157(m, a+5696, a+1536, 111736, 4984584)
	b = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = cv
	ir = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = ir
	is = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = is
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = cv
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = cu
	Fn8803(m, a+5696, a+1520, a+1504)
	b = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
ag:
	P = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	V = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = V
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = P
	if 1 < uint64(P+-1) {
		goto ah
	}
	c6 = float64(0)
	if base.F64_gt(V, c6)|base.F64_lt(V, c6) != 1 {
		goto l
	}
z:
	if base.I32_wrap_i64(y) == 0 {
		goto ai
	}
	cy = 4693811153246093312
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = cy
	cz = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = cz
	ix = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = ix
	iy = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = iy
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = cy
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = cz
	Fn9166(m, a+5696, a+1440, 593144, a+1424, 4984728, 1)
	b = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	iz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = iz
	iA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = iA
	i = G
	goto v
K:
	Fn10017(m, 42, 96824)
	b = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	gf = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = gg
	Fn9207(m, a+5696, a+2240)
	b = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	T = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	jI = *(*float64)(unsafe.Add(b, uint32(a)+3568))
	B = d + base.I32_trunc_sat_f64_u(jI)
	dy = *(*int32)(unsafe.Add(b, uint32(B)))
	if uint32(dy) < 3 {
		goto m
	}
	dz = *(*int32)(unsafe.Add(b, uint32(B)+8))
	if uint32(dz) <= 2 {
		goto m
	}
	dA = *(*int32)(unsafe.Add(b, uint32(B)+4))
	q = *(*int64)(unsafe.Add(b, uint32(d+dA)+16))
	if q == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(q) {
		goto aj
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = q
n:
	aP = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	if 1 < uint64(aP+-1) {
		goto ak
	}
	cT = *(*float64)(unsafe.Add(b, uint32(a)+3216))
	cU = float64(0)
	if base.F64_gt(cT, cU)|base.F64_lt(cT, cU) != 1 {
		g = e
		r = J
		z = T
		goto j
	}
	goto i
f:
	*(*float64)(unsafe.Add(b, uint32(a)+3232)) = base.F64_convert_i32_u(ab)
	aN = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = aN
	gd = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = gd
	Fn9424(m, a+5696, a+1376, e)
	b = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	ge = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	jH = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	I = ge
	S = jH
	goto u
N:
	if p&4398046511104 == 0 {
		goto al
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = 4
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
	gc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	jG = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	H = gc
	cS = jG
am:
	if base.I32_wrap_i64(H) != 0 {
		I = H
		S = cS
		goto u
	}
	goto f
al:
	H = int64(uint64(p)>>43) & 255
	cS = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto am
m:
	aO = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = aO
	goto n
aj:
	if q&4398046511104 != 0 {
		ad = a + 3216
		*(*int64)(unsafe.Add(b, uint32(ad)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ad))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+3216)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto n
ak:
	if aP == 0 {
		g = e
		r = J
		z = T
		goto j
	}
	gh = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = gh
	gi = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = gi
	dB = Fn10003(m, a+2224)
	b = m.M
	if dB != 0 {
		goto i
	}
	g = e
	r = J
	z = T
	goto j
o:
	hT = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = hT
	hU = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = hU
	Fn10157(m, a+5696, a+448, 3152, 4984008)
	b = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = b5
	Fn10157(m, a+5696, a+432, 183536, 4984080)
	b = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = b8
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = b8
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = b7
	Fn10157(m, a+5696, a+416, 111736, 4984152)
	b = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = ca
	hV = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = hV
	hW = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = hW
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = ca
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = b9
	Fn8871(m, a+5696, a+400, a+384)
	b = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	e = g
	goto c
d:
	hy = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = hy
	hz = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = hz
	Fn8778(m, a+2832, a+608)
	b = m.M
	bL = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	if 1 < uint64(bL+-1) {
		goto an
	}
	cY = *(*float64)(unsafe.Add(b, uint32(a)+2832))
	cZ = float64(0)
	if base.F64_gt(cY, cZ)|base.F64_lt(cY, cZ) == 1 {
		goto A
	}
	goto o
W:
	if h != 195 {
		goto ao
	}
	ew = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	as = ew
ap:
	if as != 77 {
		goto b
	}
	bJ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = bJ
	hw = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = hw
	hx = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = hx
	bK = 4693609255423442944
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = bJ
	ey = Fn10130(m, a+1248, a+1232)
	b = m.M
	if ey == 0 {
		goto b
	}
	goto d
p:
	hq = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = hq
	hr = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = hr
	Fn10157(m, a+3456, a+176, 248384, 4983360)
	b = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	hs = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = hs
	ht = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ht
	Fn10157(m, a+5696, a+160, 183536, 4983432)
	b = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	bF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = bF
	Fn10157(m, a+5696, a+144, 111736, 4983504)
	b = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = bH
	bI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = bI
	hu = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = hu
	hv = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = hv
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = bH
	Fn8871(m, a+5696, a+128, a+112)
	b = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	e = g
	goto c
B:
	hf = *(*int64)(unsafe.Add(b, uint32(a)+3368))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = hf
	hg = *(*int64)(unsafe.Add(b, uint32(a)+3360))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = hg
	Fn10112(m, D, 0, a+880)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+D))) = 1
	aq = 3
	Fn9120(m, a+3344, aq)
	b = m.M
	jM = *(*float64)(unsafe.Add(b, uint32(a)+3344))
	k = d + base.I32_trunc_sat_f64_u(jM)
	en = 195
	*(*uint8)(unsafe.Add(b, uint32(k)+16)) = uint8(en)
	eo = 18439
	*(*uint16)(unsafe.Add(b, uint32(k)+17)) = uint16(eo)
	*(*int64)(unsafe.Add(b, uint32(k)+24)) = 4693930037940846592
	*(*int64)(unsafe.Add(b, uint32(k)+32)) = 0
	*(*float64)(unsafe.Add(b, uint32(k)+40)) = base.F64_convert_i32_u(D)
	*(*uint16)(unsafe.Add(b, uint32(k))) = uint16(aq)
	ar = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[29])))
	if ar != 0 {
		goto aq
	}
	ep = Fn10115(m, 664152)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2864)) = base.F64_convert_i32_u(ep)
	bC = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = bC
	hh = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = hh
	hi = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = hi
	hj = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = hj
	Fn9394(m, a+5696, a+864, 2420952, a+848)
	b = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
ar:
	bD = 2
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = bD
	bE = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = bE
	hk = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = hk
	hl = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = hl
	hm = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = hm
	hn = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = hn
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = bD
	ho = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = ho
	hp = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = hp
	Fn9876(m, a+5696, a+832, a+816, a+800, a+784)
	b = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	goto d
as:
	*(*uint16)(unsafe.Add(b, uint32(j)+6)) = uint16(ai)
	goto B
e:
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = gZ
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = g0
	Fn8778(m, a+2912, a+336)
	b = m.M
	bx = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	if 1 < uint64(bx+-1) {
		goto at
	}
	cW = *(*float64)(unsafe.Add(b, uint32(a)+2912))
	cX = float64(0)
	if base.F64_gt(cW, cX)|base.F64_lt(cW, cX) == 1 {
		goto C
	}
	goto p
au:
	bv = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = bv
	gX = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = gX
	gY = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = gY
	bw = 4693606918961233920
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bv
	eg = Fn10130(m, a+368, a+352)
	b = m.M
	if eg == 0 {
		goto b
	}
	goto e
T:
	if h != 195 {
		goto av
	}
	ed = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	ap = ed
aw:
	if ap != 67 {
		goto b
	}
	bt = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = bt
	gV = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = gV
	gW = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = gW
	bu = 4693608843106582528
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = bt
	ef = Fn10130(m, a+1344, a+1328)
	b = m.M
	if ef != 0 {
		e = g
		goto c
	}
	goto b
S:
	if h != 195 {
		goto ax
	}
	d9 = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	ao = d9
ay:
	if ao != 77 {
		goto b
	}
	bp = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = bp
	gR = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = gR
	gS = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = gS
	bq = 4693609599020826624
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = bp
	eb = Fn10130(m, a+1312, a+1296)
	b = m.M
	if eb != 0 {
		e = g
		goto c
	}
	br = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = br
	gT = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = gT
	gU = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = gU
	bs = 4693609736459780096
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = br
	ec = Fn10130(m, a+1280, a+1264)
	b = m.M
	if ec != 0 {
		e = g
		goto c
	}
	goto b
U:
	if h != 195 {
		goto az
	}
	d5 = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	an = d5
aA:
	switch an&65535 + -73 {
	case 0:
		goto aB
	default:
		goto b
	case 4:
		goto aC
	}
V:
	if h != 195 {
		goto aD
	}
	d2 = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	am = d2
aE:
	if am != 77 {
		goto b
	}
	bj = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = bj
	gL = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = gL
	gM = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = gM
	bk = 4693609049265012736
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = bj
	d4 = Fn10130(m, a+1152, a+1136)
	b = m.M
	if d4 != 0 {
		goto d
	}
	goto b
R:
	if h != 195 {
		goto aF
	}
	dY = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	ak = dY
aG:
	al = ak & 65535
	if al == 77 {
		goto aH
	}
	if al != 67 {
		goto b
	}
	bf = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = bf
	gH = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = gH
	gI = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = gI
	bg = 4693608155911815168
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = bf
	d0 = Fn10130(m, a+1088, a+1072)
	b = m.M
	if d0 != 0 {
		goto e
	}
	goto b
Q:
	if h != 195 {
		goto aI
	}
	dV = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	aj = dV
aJ:
	if aj != 67 {
		goto b
	}
	bd = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = bd
	gF = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = gF
	gG = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = gG
	be = 4693608293350768640
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = bd
	dX = Fn10130(m, a+1056, a+1040)
	b = m.M
	if dX != 0 {
		goto e
	}
	goto b
O:
	if h != 195 {
		goto aK
	}
	dK = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	ag = dK
aL:
	if ag != 65 {
		goto b
	}
	a1 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = a1
	gu = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = gu
	gv = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = gv
	a2 = 4693607743594954752
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = a1
	dM = Fn10130(m, a+1024, a+1008)
	b = m.M
	if dM != 0 {
		goto e
	}
	a3 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = a3
	gw = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = gx
	a4 = 4693607881033908224
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = a3
	dN = Fn10130(m, a+992, a+976)
	b = m.M
	if dN == 0 {
		goto b
	}
	a5 = int64(*(*uint8)(unsafe.Add(b, uint32(aa)+1120)))
	jJ = *(*float64)(unsafe.Add(b, uint32(aa)+1112))
	*(*float64)(unsafe.Add(b, uint32(a)+3456)) = jJ
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = a5
	gy = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = gy
	Fn10157(m, a+5696, a+960, 487464, 4983576)
	b = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = a6
	a7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = a6
	D = Fn10106(m, 0, 2)
	b = m.M
	gz = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = gz
	gA = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = gA
	Fn10157(m, a+5696, a+944, 96600, 4983648)
	b = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = a8
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = a8
	Fn10157(m, a+5696, a+928, 128032, 4983720)
	b = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = ba
	bb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = ba
	ah = 3
	Fn9120(m, a+3360, ah)
	b = m.M
	jK = *(*float64)(unsafe.Add(b, uint32(a)+3360))
	j = d + base.I32_trunc_sat_f64_u(jK)
	dR = 195
	*(*uint8)(unsafe.Add(b, uint32(j)+16)) = uint8(dR)
	*(*int64)(unsafe.Add(b, uint32(j)+24)) = 4688354277037441024
	jL = *(*float64)(unsafe.Add(b, uint32(a)+3376))
	*(*float64)(unsafe.Add(b, uint32(j)+32)) = jL
	gB = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	*(*uint8)(unsafe.Add(b, uint32(j)+17)) = uint8(gB)
	dS = 7
	*(*uint8)(unsafe.Add(b, uint32(j)+18)) = uint8(dS)
	*(*int64)(unsafe.Add(b, uint32(j)+40)) = 0
	*(*uint16)(unsafe.Add(b, uint32(j))) = uint16(ah)
	ai = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[30])))
	if ai != 0 {
		goto as
	}
	dT = Fn10115(m, 664112)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2880)) = base.F64_convert_i32_u(dT)
	bc = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = bc
	gC = *(*int64)(unsafe.Add(b, uint32(a)+3360))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = gC
	gD = *(*int64)(unsafe.Add(b, uint32(a)+3368))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = gD
	gE = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = gE
	Fn9394(m, a+5696, a+912, 2420880, a+896)
	b = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	goto B
P:
	if h != 195 {
		goto aM
	}
	dD = int32(*(*uint8)(unsafe.Add(b, uint32(f)+4)))
	af = dD
aN:
	C = af & 65535
	switch C + -65 {
	case 0:
		goto au
	case 1, 3, 4, 6, 7:
		goto b
	case 2:
		goto aO
	case 5:
		goto aP
	case 8:
		goto aQ
	default:
	}
	if C == 77 {
		goto aR
	}
	if C != 82 {
		goto b
	}
	aR = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = aR
	gj = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = gj
	gk = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = gk
	aS = 4693607606156001280
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = aR
	dF = Fn10130(m, a+704, a+688)
	b = m.M
	if dF != 0 {
		e = g
		goto c
	}
	goto b
aM:
	dE = int32(*(*uint16)(unsafe.Add(b, uint32(f)+4)))
	af = dE
	goto aN
aP:
	aZ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = aZ
	gs = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = gs
	gt = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = gt
	a0 = 4693607193839140864
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = aZ
	dJ = Fn10130(m, a+768, a+752)
	b = m.M
	if dJ != 0 {
		e = g
		goto c
	}
	goto b
aO:
	aX = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = aX
	gq = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = gq
	gr = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = gr
	aY = 4693607056400187392
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = aX
	dI = Fn10130(m, a+736, a+720)
	b = m.M
	if dI != 0 {
		e = g
		goto c
	}
	goto b
aQ:
	aV = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = aV
	gn = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = gp
	aW = 4693607468717047808
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = aV
	dH = Fn10130(m, a+672, a+656)
	b = m.M
	if dH != 0 {
		e = g
		goto c
	}
	goto b
aR:
	aT = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = aT
	gl = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = gm
	aU = 4693607331278094336
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = aT
	dG = Fn10130(m, a+640, a+624)
	b = m.M
	if dG != 0 {
		goto d
	}
	goto b
aK:
	dL = int32(*(*uint16)(unsafe.Add(b, uint32(f)+4)))
	ag = dL
	goto aL
aI:
	dW = int32(*(*uint16)(unsafe.Add(b, uint32(f)+4)))
	aj = dW
	goto aJ
aF:
	dZ = int32(*(*uint16)(unsafe.Add(b, uint32(f)+4)))
	ak = dZ
	goto aG
aH:
	bh = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = bh
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = gJ
	gK = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = gK
	bi = 4693608018472861696
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = bh
	d1 = Fn10130(m, a+1120, a+1104)
	b = m.M
	if d1 != 0 {
		goto e
	}
	goto b
aD:
	d3 = int32(*(*uint16)(unsafe.Add(b, uint32(f)+4)))
	am = d3
	goto aE
az:
	d6 = int32(*(*uint16)(unsafe.Add(b, uint32(f)+4)))
	an = d6
	goto aA
aB:
	bn = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = bn
	gP = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = gP
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = gQ
	bo = 4693608430789722112
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = bn
	d8 = Fn10130(m, a+1216, a+1200)
	b = m.M
	if d8 != 0 {
		e = g
		goto c
	}
	goto b
aC:
	bl = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = bl
	gN = *(*int64)(unsafe.Add(b, uint32(a)+3472))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = gN
	gO = *(*int64)(unsafe.Add(b, uint32(a)+3480))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = gO
	bm = 4693608636948152320
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = bl
	d7 = Fn10130(m, a+1184, a+1168)
	b = m.M
	if d7 != 0 {
		goto d
	}
	goto b
ax:
	ea = int32(*(*uint16)(unsafe.Add(b, uint32(f)+4)))
	ao = ea
	goto ay
av:
	ee = int32(*(*uint16)(unsafe.Add(b, uint32(f)+4)))
	ap = ee
	goto aw
C:
	by = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = bz
	bA = 4676515423024316416
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = bA
	bB = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = bB
	Fn9303(m, a+3440, a+304, a+288, -130334799)
	b = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = g3
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = g4
	Fn10157(m, a+3424, a+272, 248384, 4983144)
	b = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = g5
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = g6
	Fn10157(m, a+3408, a+256, 183536, 4983216)
	b = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = g7
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = g8
	Fn10157(m, a+3392, a+240, 111736, 4983288)
	b = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = g9
	ha = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ha
	hb = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = hb
	hc = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = hc
	hd = *(*int64)(unsafe.Add(b, uint32(a)+3392))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = hd
	he = *(*int64)(unsafe.Add(b, uint32(a)+3400))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = he
	Fn9870(m, a+5696, a+224, a+208, a+192)
	b = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	e = g
	goto c
at:
	if bx == 0 {
		goto p
	}
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = g1
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = g2
	eh = Fn10003(m, a+320)
	b = m.M
	if eh == 0 {
		goto p
	}
	goto C
aq:
	*(*uint16)(unsafe.Add(b, uint32(k)+6)) = uint16(ar)
	goto ar
ao:
	ex = int32(*(*uint16)(unsafe.Add(b, uint32(f)+4)))
	as = ex
	goto ap
A:
	bM = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = bN
	bO = 4676515423024316416
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = bO
	bP = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = bP
	Fn9303(m, a+5696, a+576, a+560, -130334799)
	b = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	hC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = hC
	hD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = hD
	hE = *(*int64)(unsafe.Add(b, uint32(a)+3488))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = hE
	hF = *(*int64)(unsafe.Add(b, uint32(a)+3496))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = hF
	Fn10157(m, a+5696, a+544, 3152, 4983792)
	b = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bQ
	Fn10157(m, a+5696, a+528, 183536, 4983864)
	b = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = bS
	Fn10157(m, a+5696, a+512, 111736, 4983936)
	b = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = bV
	hG = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = hG
	hH = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = hH
	hI = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = hI
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = hJ
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bU
	Fn9870(m, a+5696, a+496, a+480, a+464)
	b = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	e = g
	goto c
an:
	if bL == 0 {
		goto o
	}
	hA = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = hA
	hB = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = hB
	ez = Fn10003(m, a+592)
	b = m.M
	if ez == 0 {
		goto o
	}
	goto A
X:
	hP = *(*int64)(unsafe.Add(b, uint32(a)+3464))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = hP
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+3456))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = hQ
	Fn9072(m, a+5696, a+80)
	b = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	goto Y
k:
	iF = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	if iF != 0 {
		goto aS
	}
	jT = *(*float64)(unsafe.Add(b, uint32(a)+3536))
	if base.I32_trunc_sat_f64_u(jT) == 0 {
		goto aT
	}
aS:
	Fn10117(m)
	b = m.M
	iG = *(*int64)(unsafe.Add(b, uint32(a)+3536))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = iG
	iH = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = iH
	Fn9116(m, a+5696, a+2112)
	b = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
aT:
	iI = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = iI
	iJ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = iJ
	Fn10157(m, a+5696, a+2096, 316048, 4984872)
	b = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = cD
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = cD
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = cC
	Fn10157(m, a+5696, a+2080, 592976, 4984944)
	b = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = Q
	iK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = iK
	if Q == 0 {
		goto aU
	}
	if Q != 7 {
		goto D
	}
	jU = *(*float64)(unsafe.Add(b, uint32(a)+3568))
	if base.I32_trunc_sat_f64_u(jU) != 0 {
		goto D
	}
aU:
	cE = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = cE
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = cE
aV:
	R = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	if R == 0 {
		goto h
	}
	if R != 7 {
		goto aW
	}
	jV = *(*float64)(unsafe.Add(b, uint32(a)+3536))
	if base.I32_trunc_sat_f64_u(jV) == 0 {
		goto h
	}
aW:
	if base.I32_wrap_i64(R) != 6 {
		goto aX
	}
	iN = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = iN
	iO = *(*int64)(unsafe.Add(b, uint32(a)+3536))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = iO
	Fn8778(m, a+2656, a+1936)
	b = m.M
	cH = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	if 1 < uint64(cH+-1) {
		goto aY
	}
	c7 = *(*float64)(unsafe.Add(b, uint32(a)+2656))
	c8 = float64(0)
	if base.F64_gt(c7, c8)|base.F64_lt(c7, c8) == 1 {
		goto E
	}
F:
	jn = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = jn
	jo = *(*int64)(unsafe.Add(b, uint32(a)+3536))
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = jo
	jp = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = jp
	jq = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = jq
	aB = 3
	Fn9120(m, a+5696, aB)
	b = m.M
	jr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = jr
	js = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = js
	j0 = *(*float64)(unsafe.Add(b, uint32(a)+3424))
	o = d + base.I32_trunc_sat_f64_u(j0)
	*(*int64)(unsafe.Add(b, uint32(o)+32)) = 4693952577929216000
	*(*int64)(unsafe.Add(b, uint32(o)+24)) = 4693590769884200960
	ft = 50115
	*(*uint16)(unsafe.Add(b, uint32(o)+16)) = uint16(ft)
	j1 = *(*float64)(unsafe.Add(b, uint32(a)+3440))
	*(*float64)(unsafe.Add(b, uint32(o)+40)) = j1
	jt = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*uint8)(unsafe.Add(b, uint32(o)+18)) = uint8(jt)
	*(*uint16)(unsafe.Add(b, uint32(o))) = uint16(aB)
	aC = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[31])))
	if aC != 0 {
		goto aZ
	}
	fu = Fn10115(m, 664264)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2624)) = base.F64_convert_i32_u(fu)
	cQ = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = cQ
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = cQ
	ju = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = ju
	jv = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = jv
	jw = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = jw
	Fn9394(m, a+5696, a+1792, 2421096, a+1776)
	b = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
a0:
	jx = *(*int64)(unsafe.Add(b, uint32(a)+3536))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = jx
	jy = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = jy
	jz = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = jz
	jA = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = jA
	jB = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = jB
	jC = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = jC
	Fn9870(m, a+5696, a+1760, a+1744, a+1728)
	b = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
h:
	cR = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = cR
	*(*int64)(unsafe.Add(b, uint32(l0))) = cR
	m.G0 = a + 5712
	return
a1:
	Fn10017(m, 42, 96824)
	b = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	Fn10017(m, 42, 96824)
	b = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	h7 = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = h7
	h8 = *(*int64)(unsafe.Add(b, uint32(a)+3536))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = h8
	Fn9207(m, a+3376, a+2144)
	b = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	jR = *(*float64)(unsafe.Add(b, uint32(a)+3536))
	F = d + base.I32_trunc_sat_f64_u(jR)
	eV = *(*int32)(unsafe.Add(b, uint32(F)))
	if uint32(eV) < 3 {
		goto q
	}
	eW = *(*int32)(unsafe.Add(b, uint32(F)+8))
	if uint32(eW) <= 2 {
		goto q
	}
	eX = *(*int32)(unsafe.Add(b, uint32(F)+4))
	u = *(*int64)(unsafe.Add(b, uint32(d+eX)+16))
	if u == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(u) {
		goto a2
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = u
r:
	ci = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	if 1 < uint64(ci+-1) {
		goto a3
	}
	c1 = *(*float64)(unsafe.Add(b, uint32(a)+2736))
	c2 = float64(0)
	if base.F64_gt(c1, c2)|base.F64_lt(c1, c2) != 1 {
		goto s
	}
	goto k
g:
	*(*float64)(unsafe.Add(b, uint32(a)+2752)) = base.F64_convert_i32_u(au)
	cg = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = cg
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = cg
	h5 = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = h5
	Fn9424(m, a+5696, a+1712, i)
	b = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	h6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	jQ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	O = h6
	U = jQ
	goto w
ad:
	if t&4398046511104 == 0 {
		goto a4
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = 4
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	jP = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	N = h4
	c0 = jP
a5:
	if base.I32_wrap_i64(N) != 0 {
		O = N
		U = c0
		goto w
	}
	goto g
a4:
	N = int64(uint64(t)>>43) & 255
	c0 = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto a5
q:
	ch = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = ch
	goto r
a2:
	if u&4398046511104 != 0 {
		aw = a + 2736
		*(*int64)(unsafe.Add(b, uint32(aw)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aw))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2736)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto r
s:
	ib = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	jS = *(*float64)(unsafe.Add(b, uint32(a)+3376))
	G = i
	y = ib
	c3 = jS
	goto ae
a3:
	if ci == 0 {
		goto s
	}
	h9 = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = h9
	ia = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = ia
	eY = Fn10003(m, a+2128)
	b = m.M
	if eY != 0 {
		goto k
	}
	goto s
x:
	ck = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = cl
	cm = 4686342583075471360
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = cm
	cn = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = cn
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = ck
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = cm
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = cn
	Fn9303(m, a+5696, a+1664, a+1648, -1535856657)
	b = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	ih = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = ih
	ii = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = ii
	ij = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = ij
	ik = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = ik
	Fn10157(m, a+5696, a+1632, 183536, 4984368)
	b = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = co
	cp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = cp
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = cp
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = co
	Fn10157(m, a+5696, a+1616, 111736, 4984440)
	b = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = cq
	cr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = cr
	il = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = il
	im = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = im
	in = *(*int64)(unsafe.Add(b, uint32(a)+3504))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = in
	io = *(*int64)(unsafe.Add(b, uint32(a)+3512))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = io
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = cr
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = cq
	Fn9870(m, a+5696, a+1600, a+1584, a+1568)
	b = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	goto ag
af:
	if cj == 0 {
		goto y
	}
	ie = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = ie
	ig = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = ig
	eZ = Fn10003(m, a+1680)
	b = m.M
	if eZ == 0 {
		goto y
	}
	goto x
a6:
	if base.I32_wrap_i64(y) == 0 {
		goto a1
	}
	cA = 4691818425859702784
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = cA
	cB = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = cB
	iB = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = iB
	iC = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = iC
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = cA
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = cB
	Fn9166(m, a+5696, a+1408, 593144, a+1392, 4984800, 1)
	b = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	iD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = iD
	iE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = iE
	i = G
	goto v
l:
	iv = *(*int64)(unsafe.Add(b, uint32(a)+3520))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = iv
	iw = *(*int64)(unsafe.Add(b, uint32(a)+3528))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = iw
	Fn10157(m, a+5696, a+1472, 593144, 4984656)
	b = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = cx
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = cx
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = cw
	e9 = Fn10129(m, a+1456, 647728, 7)
	b = m.M
	if e9 == 0 {
		goto a6
	}
	goto z
ah:
	if P == 0 {
		goto l
	}
	it = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = it
	iu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = iu
	e7 = Fn10003(m, a+1488)
	b = m.M
	if e7 != 0 {
		goto z
	}
	goto l
D:
	iL = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = iL
	iM = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = iM
	Fn10157(m, a+5696, a+2064, 592992, 4985016)
	b = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = cG
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = cG
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = cF
	goto aV
aX:
	cN = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+3536))
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = cO
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = cO
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = cN
	Fn10157(m, a+5696, a+2048, 96720, 6276840)
	b = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	i7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = i7
	i8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = i8
	i9 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = i9
	ja = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = ja
	az = 3
	Fn9120(m, a+3328, az)
	b = m.M
	jY = *(*float64)(unsafe.Add(b, uint32(a)+3328))
	n = d + base.I32_trunc_sat_f64_u(jY)
	*(*int64)(unsafe.Add(b, uint32(n)+32)) = 4693952577929216000
	*(*int64)(unsafe.Add(b, uint32(n)+24)) = 4693590769884200960
	fp = 50115
	*(*uint16)(unsafe.Add(b, uint32(n)+16)) = uint16(fp)
	jZ = *(*float64)(unsafe.Add(b, uint32(a)+3344))
	*(*float64)(unsafe.Add(b, uint32(n)+40)) = jZ
	jb = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*uint8)(unsafe.Add(b, uint32(n)+18)) = uint8(jb)
	*(*uint16)(unsafe.Add(b, uint32(n))) = uint16(az)
	aA = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[32])))
	if aA != 0 {
		goto a7
	}
	fq = Fn10115(m, 905808)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2608)) = base.F64_convert_i32_u(fq)
	cP = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = cP
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = cP
	jc = *(*int64)(unsafe.Add(b, uint32(a)+3328))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = jc
	jd = *(*int64)(unsafe.Add(b, uint32(a)+3336))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = jd
	je = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = je
	Fn9394(m, a+5696, a+2032, 4985160, a+2016)
	b = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
a8:
	jf = *(*int64)(unsafe.Add(b, uint32(a)+3360))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = jf
	jg = *(*int64)(unsafe.Add(b, uint32(a)+3368))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = jg
	jh = *(*int64)(unsafe.Add(b, uint32(a)+3536))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = jh
	ji = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = ji
	jj = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = jj
	jk = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = jk
	jl = *(*int64)(unsafe.Add(b, uint32(a)+3328))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = jl
	jm = *(*int64)(unsafe.Add(b, uint32(a)+3336))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = jm
	Fn9876(m, a+5696, a+2000, a+1984, a+1968, a+1952)
	b = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	goto h
E:
	cI = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = cI
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+3536))
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = cJ
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = cJ
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = cI
	Fn10157(m, a+5696, a+1904, 96720, 4985088)
	b = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = cL
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = cL
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = cK
	iR = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = iR
	iS = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = iS
	ax = 3
	Fn9120(m, a+5696, ax)
	b = m.M
	iT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = iT
	iU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = iU
	jW = *(*float64)(unsafe.Add(b, uint32(a)+3392))
	l = d + base.I32_trunc_sat_f64_u(jW)
	*(*int64)(unsafe.Add(b, uint32(l)+32)) = 4693952577929216000
	*(*int64)(unsafe.Add(b, uint32(l)+24)) = 4693590769884200960
	fk = 50115
	*(*uint16)(unsafe.Add(b, uint32(l)+16)) = uint16(fk)
	jX = *(*float64)(unsafe.Add(b, uint32(a)+3408))
	*(*float64)(unsafe.Add(b, uint32(l)+40)) = jX
	iV = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*uint8)(unsafe.Add(b, uint32(l)+18)) = uint8(iV)
	*(*uint16)(unsafe.Add(b, uint32(l))) = uint16(ax)
	ay = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[33])))
	if ay != 0 {
		goto a9
	}
	fl = Fn10115(m, 664224)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+2640)) = base.F64_convert_i32_u(fl)
	cM = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = cM
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = cM
	iW = *(*int64)(unsafe.Add(b, uint32(a)+3392))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = iW
	iX = *(*int64)(unsafe.Add(b, uint32(a)+3400))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = iX
	iY = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = iY
	Fn9394(m, a+5696, a+1888, 2421024, a+1872)
	b = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
ba:
	iZ = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = iZ
	i0 = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = i0
	i1 = *(*int64)(unsafe.Add(b, uint32(a)+3536))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = i1
	i2 = *(*int64)(unsafe.Add(b, uint32(a)+3544))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = i2
	i3 = *(*int64)(unsafe.Add(b, uint32(a)+3568))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = i3
	i4 = *(*int64)(unsafe.Add(b, uint32(a)+3576))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = i4
	i5 = *(*int64)(unsafe.Add(b, uint32(a)+3392))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = i5
	i6 = *(*int64)(unsafe.Add(b, uint32(a)+3400))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = i6
	Fn9876(m, a+5696, a+1856, a+1840, a+1824, a+1808)
	b = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	goto h
aY:
	if cH == 0 {
		goto F
	}
	iP = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = iP
	iQ = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = iQ
	fi = Fn10003(m, a+1920)
	b = m.M
	if fi == 0 {
		goto F
	}
	goto E
a9:
	*(*uint16)(unsafe.Add(b, uint32(l)+6)) = uint16(ay)
	goto ba
a7:
	*(*uint16)(unsafe.Add(b, uint32(n)+6)) = uint16(aA)
	goto a8
aZ:
	*(*uint16)(unsafe.Add(b, uint32(o)+6)) = uint16(aC)
	goto a0
}
func Fn7361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var cC, a, cD, cE, d, y, z, A, cF, f, Y, cG, cH, cI, cJ, cK int32
	var cL, cM, B, cN, cO, cP, cQ, cR, Z, j, aa, G, cS, cT, cU, ab int32
	var cV, cW, cX, cY, cZ, c0, c1, c2, C, c3, c4, c5, c6, c7, ac, k int32
	var ad, H, c8, c9, da, ae, db, dc, dd, de, df, dg, e, dh, af, I int32
	var di, dj, dk, ag, dl, dm, dn, do, dp, ah, dq, ai, dr, ds, aj, J int32
	var dt, du, dv, ak, dw, dx, dy, dz, dA, dB, dC, al, am, K, dD, dE int32
	var dF, an, dG, dH, dI, ao, dJ, ap, dK, dL, aq, L, dM, dN, dO, ar int32
	var dP, dQ, dR, dS, dT, as, dU, at, dV, dW, au, N, dX, dY, dZ, av int32
	var d0, d1, d2, d3, d4, aw, d5, ax, d6, d7, D, i, d8, d9, ea, ay int32
	var az, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, aA, eo int32
	var ep, eq, er, aB, es, aC, aD, O, et, eu, ev, aE, ew, ex, ey, aF int32
	var ez, aG, eA, eB, aH, P, eC, eD, eE, aI, eF, eG, eH, eI, eJ, eK int32
	var eL int32
	var c, aJ, eM, eN, eO, eP, eQ, aK, eR, eS, eT, eU, eV, eW, eX, eY int64
	var aL, aM, eZ, e0, E, F, e1, e2, e3, e4, e5, e6, e7, e8, l, e9 int64
	var fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp int64
	var fq, aN, aO, fr, aP, fs, ft, fu, fv, fw, aQ, aR, Q, R, aS, fx int64
	var fy, fz, aT, fA, fB, S, fC, aU, fD, fE, fF, fG, fH, fI, fJ, fK int64
	var fL, fM, n, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ int64
	var f0, f1, f2, aV, aW, f3, aX, f4, f5, f6, f7, f8, aY, aZ, T, U int64
	var a0, f9, ga, gb, gc, gd, o, a1, a2, ge, gf, gg, gh, a3, a4, gi int64
	var gj, gk, gl, a5, a6, gm, a7, gn, gp, gq, gr, gs, a8, a9, gt, gu int64
	var gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, p, ba int64
	var bb, gJ, gK, gL, gM, bc, bd, gN, gO, gP, gQ, gR, gS, gT, gU, V int64
	var gV, gW, gX, be, bf, gY, gZ, g0, g1, bg, bh, g2, g3, g4, g5, bi int64
	var bj, g6, bk, g7, g8, g9, ha, hb, hc, hd, q, bl, bm, he, bn, hf int64
	var hg, hh, hi, hj, bo, bp, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht int64
	var hu, hv, hw, hx, hy, hz, hA, hB, r, bq, br, hC, hD, hE, hF, bs int64
	var bt, hG, hH, hI, hJ, bu, bv, hK, bw, hL, hM, hN, hO, hP, bx, by int64
	var hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5 int64
	var h6, h7, s, bz, bA, h8, h9, ia, ib, bB, bC, ic, id, ie, ig, bD int64
	var bE, ih, bF, ii, ij, ik, il, im, bG, bH, in, io, ip, iq, ir, is int64
	var it, iu, iv, iw, ix, iy, iz, iA, iB, iC, t, bI, bJ, iD, iE, bK int64
	var bL, bM, bN, iF, iG, bO, bP, bQ, bR, iH, iI, iJ, iK, bS, bT, iL int64
	var iM, bU, bV, bW, bX, iN, iO, bY, bZ, b0, b1, iP, iQ, iR, iS, iT int64
	var iU, iV, iW, W, iX, iY, iZ, b2, b3, i0, i1, i2, i3, b4, b5, i4 int64
	var i5, i6, i7, b6, b7, i8, b8, i9, ja, jb, b9, ca, u, cb, cc, jc int64
	var cd, jd, je, jf, ce, cf, v, cg, ch, jg, ci, jh, ji, jj, jk, jl int64
	var jm, jn, w, cj, ck, jo, cl, jp, jq, jr, js, jt, cm, cn, ju, jv int64
	var jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI, jJ, x, co int64
	var cp, jK, jL, jM, jN, cq, cr, jO, jP, jQ, jR, cs, ct, jS, cu, jT int64
	var jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8, j9 int64
	var ka, kb, kc, kd, ke int64
	var X, kf, kg, cv, cw, g, kh, ki, kj, kk, kl, km, cx, cy, cz, h float64
	var kn, ko, kp, kq, kr, ks, kt, ku, kv, cA, kw, kx, ky, kz, kA, kB float64
	var kC, kD, kE, kF, kG, cB, kH, kI, kJ, kK, kL float64
	_, _, _, _ = cN, c3, dh, dw
	cC = m.G0
	a = cC - 4960
	m.G0 = a
	if 33030144 <= uint32(a+2912) {
		goto G
	}
	cD = *(*int32)(unsafe.Add(b, _consts[17]))
	if uint32(cD-(a+2912)) < 131073 {
		goto G
	}
	Fn8678(m, a+2912)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
G:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = c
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
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = c
	X = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(b, uint32(a)+2880)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = 37
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	y = d + l1
	aJ = int64(*(*uint8)(unsafe.Add(b, uint32(y)+336)))
	kf = *(*float64)(unsafe.Add(b, uint32(y)+328))
	*(*float64)(unsafe.Add(b, uint32(a)+2864)) = kf
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = aJ
	eM = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = eM
	z = a + 2624
	A = a + 2056
	cF = m.G0
	f = cF - 48
	m.G0 = f
	Y = *(*int32)(unsafe.Add(b, uint32(A)+8))
	if Y == 6 {
		goto X
	}
	if Y != 33 {
		goto Y
	}
	eN = *(*int64)(unsafe.Add(b, uint32(A)+8))
	*(*int64)(unsafe.Add(b, uint32(f)+24)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(A)))
	*(*int64)(unsafe.Add(b, uint32(f)+16)) = eO
	Fn8721(m, f+32, f+16)
	b = m.M
	eP = *(*int64)(unsafe.Add(b, uint32(f)+40))
	*(*int64)(unsafe.Add(b, uint32(f)+8)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(f)+32))
	*(*int64)(unsafe.Add(b, uint32(f))) = eQ
	Fn8779(m, z, f)
	b = m.M
H:
	m.G0 = f + 48
	aK = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	if 1 < uint64(aK+-1) {
		goto Z
	}
	cv = *(*float64)(unsafe.Add(b, uint32(a)+2624))
	cw = float64(0)
	if base.F64_gt(cv, cw)|base.F64_lt(cv, cw) == 1 {
		goto I
	}
J:
	Fn10017(m, 42, 243456)
	b = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
X:
	*(*int64)(unsafe.Add(b, uint32(z)+8)) = 2
	cG = *(*int32)(unsafe.Add(b, _consts[0]))
	kg = *(*float64)(unsafe.Add(b, uint32(A)))
	cH = *(*int32)(unsafe.Add(b, uint32(cG+base.I32_trunc_sat_f64_u(kg))))
	cI = int32(*(*uint8)(unsafe.Add(b, uint32(cH)+uint32(_consts[12]))))
	*(*float64)(unsafe.Add(b, uint32(z))) = base.F64_convert_i32_u(int32(uint32(cI)>>4) & 1)
	goto H
Y:
	*(*int64)(unsafe.Add(b, uint32(z)+8)) = 2
	*(*int64)(unsafe.Add(b, uint32(z))) = 0
	goto H
I:
	Fn9120(m, a+2848, 4)
	b = m.M
	eT = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = eU
	Fn10157(m, a+2832, a+2024, 376, 3747048)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	eV = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = eY
	Fn9306(m, a+2608, a+2008, a+1992)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = -2251799813685248
	aL = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = aL
	aM = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = aM
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = eZ
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = e0
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = aM
	Fn9895(m, a+2896, a+1976, a+1960, a+1944, 0, a+2600)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	E = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = E
	F = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = F
	g = float64(0)
aa:
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2880)) = g
	B = *(*int32)(unsafe.Add(b, uint32(l4)+8))
	cN = base.B2i32(B != 72)
	if B != 72 {
		goto ab
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = 1
	kh = *(*float64)(unsafe.Add(b, uint32(l4)))
	cO = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(kh))))
	*(*float64)(unsafe.Add(b, uint32(a)+2864)) = base.F64_convert_i32_u(cO)
ac:
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	if e3 != 1 {
		goto K
	}
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	if e4 != 1 {
		goto K
	}
	ki = *(*float64)(unsafe.Add(b, uint32(a)+2880))
	kj = *(*float64)(unsafe.Add(b, uint32(a)+2864))
	if base.F64_lt(ki, kj) != 0 {
		goto L
	}
ad:
	j1 = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = j1
	j2 = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = j2
	Fn10157(m, a+2880, a+1880, 436000, 3747336)
	b = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	j3 = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = j3
	j4 = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = j4
	j5 = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = j5
	j6 = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = j6
	Fn9881(m, a+2608, a+1864, a+1848)
	b = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	j7 = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = j7
	j8 = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = j8
	eK = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if eK == 0 {
		goto ae
	}
	j9 = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = j9
	ka = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = ka
	kb = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = kb
	kc = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = kc
	Fn10004(m, l0, a+1832, a+1816)
	b = m.M
af:
	m.G0 = a + 4960
	return
Z:
	if aK == 0 {
		goto J
	}
	eR = *(*int64)(unsafe.Add(b, uint32(a)+2632))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = eS
	cJ = Fn10003(m, a+2040)
	b = m.M
	if cJ == 0 {
		goto J
	}
	goto I
ab:
	e1 = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = e1
	e2 = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = e2
	Fn9872(m, a+2864, a+1928)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto ac
L:
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2848)) = g
	if B != 72 {
		goto ag
	}
	if base.F64_gt(g, float64(-1)) == 0 {
		goto M
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto M
	}
	j = base.I32_trunc_sat_f64_u(g)
ah:
	if 2147483646 < uint32(j) {
		goto N
	}
	if base.F64_ne(g, base.F64_convert_i32_u(j)) != 0 {
		goto N
	}
	kk = *(*float64)(unsafe.Add(b, uint32(l4)))
	aa = base.I32_trunc_sat_f64_u(kk)
	G = d + aa
	cS = *(*int32)(unsafe.Add(b, uint32(G)))
	if uint32(cS) <= uint32(j) {
		goto c
	}
	cT = *(*int32)(unsafe.Add(b, uint32(G)+8))
	if uint32(cT) <= uint32(j) {
		goto c
	}
	cU = *(*int32)(unsafe.Add(b, uint32(G)+4))
	l = *(*int64)(unsafe.Add(b, uint32(d+cU+j<<3)))
	if l == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(l) {
		goto ai
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = l
d:
	aO = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = aO
	fr = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = fr
	if base.I32_wrap_i64(aO) != 0 {
		goto aj
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2584)) = base.F64_convert_i32_u(aa)
	aP = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = aP
	fs = *(*int64)(unsafe.Add(b, uint32(a)+2584))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = fs
	Fn9424(m, a+2736, a+1704, j)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
aj:
	ft = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = fu
e:
	fv = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = fw
	if base.F64_gt(g, float64(0)) == 0 {
		goto ak
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = aQ
	Fn10157(m, a+2608, a+1688, 435984, 3747120)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2720)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = R
	aS = int64(*(*uint8)(unsafe.Add(b, uint32(y)+384)))
	kl = *(*float64)(unsafe.Add(b, uint32(y)+376))
	*(*float64)(unsafe.Add(b, uint32(a)+2704)) = kl
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = aS
	fx = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = fx
	fy = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = fz
	Fn9870(m, a+2608, a+1672, a+1656, a+1640)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
ak:
	aT = int64(*(*uint32)(unsafe.Add(b, uint32(a)+2760)))
	if aT != 72 {
		goto al
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = 1
	km = *(*float64)(unsafe.Add(b, uint32(a)+2752))
	c1 = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(km))))
	cx = base.F64_convert_i32_u(c1)
	*(*float64)(unsafe.Add(b, uint32(a)+2848)) = cx
	cz = cx
am:
	if base.F64_ne(cz, float64(0)) != 0 {
		goto f
	}
g:
	g = base.F64_add(g, float64(1))
	goto aa
K:
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = e8
	cQ = Fn10149(m, a+1912, a+1896)
	b = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	if cQ != -1 {
		goto ad
	}
	goto L
c:
	aN = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = aN
	goto d
ag:
	if B&-129 != 67 {
		goto an
	}
	ff = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = fh
	fi = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = fi
	Fn9060(m, a+2608, a+1768, a+1752)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	fj = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = fk
	goto e
M:
	if base.F64_gt(g, float64(0)) != 0 {
		goto ao
	}
	Z = 0
ap:
	j = Z
	goto ah
ao:
	Z = -1
	goto ap
N:
	e9 = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = fa
	fb = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = fb
	fc = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = fc
	Fn9878(m, a+2608, a+1736, a+1720)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	fd = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = fe
	goto e
ai:
	if l&4398046511104 != 0 {
		ab = a + 2608
		*(*int64)(unsafe.Add(b, uint32(ab)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ab))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2608)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto d
an:
	fl = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = fn
	fo = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = fo
	Fn9878(m, a+2608, a+1800, a+1784)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	fp = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = fq
	goto e
f:
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = 0
	aU = aT
	h = float64(0)
aq:
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2848)) = h
	C = base.I32_wrap_i64(aU)
	c3 = base.B2i32(C != 72)
	if C != 72 {
		goto ar
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = 1
	kn = *(*float64)(unsafe.Add(b, uint32(a)+2752))
	c4 = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(kn))))
	*(*float64)(unsafe.Add(b, uint32(a)+2832)) = base.F64_convert_i32_u(c4)
as:
	fH = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	if fH != 1 {
		goto O
	}
	fI = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	if fI != 1 {
		goto O
	}
	ko = *(*float64)(unsafe.Add(b, uint32(a)+2848))
	kp = *(*float64)(unsafe.Add(b, uint32(a)+2832))
	if base.F64_lt(ko, kp) == 0 {
		goto g
	}
at:
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2736)) = h
	if C != 72 {
		goto au
	}
	if base.F64_gt(h, float64(-1)) == 0 {
		goto P
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto P
	}
	k = base.I32_trunc_sat_f64_u(h)
av:
	if 2147483646 < uint32(k) {
		goto Q
	}
	if base.F64_ne(h, base.F64_convert_i32_u(k)) != 0 {
		goto Q
	}
	kq = *(*float64)(unsafe.Add(b, uint32(a)+2752))
	ad = base.I32_trunc_sat_f64_u(kq)
	H = d + ad
	c8 = *(*int32)(unsafe.Add(b, uint32(H)))
	if uint32(c8) <= uint32(k) {
		goto h
	}
	c9 = *(*int32)(unsafe.Add(b, uint32(H)+8))
	if uint32(c9) <= uint32(k) {
		goto h
	}
	da = *(*int32)(unsafe.Add(b, uint32(H)+4))
	n = *(*int64)(unsafe.Add(b, uint32(d+da+k<<3)))
	if n == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(n) {
		goto aw
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = n
i:
	aW = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = aW
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = f3
	if base.I32_wrap_i64(aW) != 0 {
		goto ax
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2568)) = base.F64_convert_i32_u(ad)
	aX = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = aX
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+2568))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = f4
	Fn9424(m, a+2704, a+1464, k)
	b = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
ax:
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = f5
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = f6
j:
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = f7
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = f8
	if base.F64_gt(h, float64(0)) == 0 {
		goto ay
	}
	aY = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = aY
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = aY
	Fn10157(m, a+2608, a+1448, 435984, 3747192)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = T
	kr = *(*float64)(unsafe.Add(b, uint32(y)+248))
	*(*float64)(unsafe.Add(b, uint32(a)+2640)) = kr
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+2656)) = X
	a0 = int64(*(*uint8)(unsafe.Add(b, uint32(y)+256)))
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = a0
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = f9
	ga = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = ga
	gb = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = gb
	Fn9870(m, a+2608, a+1432, a+1416, a+1400)
	b = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
ay:
	gc = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = gd
	e = *(*int32)(unsafe.Add(b, uint32(a)+2680))
	dh = base.B2i32(e != 72)
	if e != 72 {
		goto az
	}
	ks = *(*float64)(unsafe.Add(b, uint32(a)+2672))
	af = base.I32_trunc_sat_f64_u(ks)
	I = d + af
	di = *(*int32)(unsafe.Add(b, uint32(I)))
	if di == 0 {
		goto k
	}
	dj = *(*int32)(unsafe.Add(b, uint32(I)+8))
	if dj == 0 {
		goto k
	}
	dk = *(*int32)(unsafe.Add(b, uint32(I)+4))
	o = *(*int64)(unsafe.Add(b, uint32(d+dk)))
	if o == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(o) {
		goto aA
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = o
l:
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = a6
	gm = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = gm
	if base.I32_wrap_i64(a6) != 0 {
		goto aB
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2552)) = base.F64_convert_i32_u(af)
	a7 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = a7
	gn = *(*int64)(unsafe.Add(b, uint32(a)+2552))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = gn
	Fn9424(m, a+2608, a+1320, 0)
	b = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	gp = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = gq
aB:
	gr = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = gr
	gs = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = gs
R:
	a8 = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	if base.I32_wrap_i64(a8) == 4 {
		goto aC
	}
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	if a9&4294967295 != 4 {
		goto aD
	}
aC:
	gt = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = gt
	gu = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = gu
	gv = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = gv
	gw = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = gw
	Fn9070(m, a+2608, 1, a+1272, a+1256)
	b = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	gx = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = gx
	gy = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = gy
aE:
	gD = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = gD
	gE = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = gE
	Fn7354(m, a+2656, a+1240)
	b = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	gF = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = gF
	gG = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = gG
	gH = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = gH
	gI = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = gI
	Fn7353(m, a+2608, l1, a+1224, a+1208)
	b = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	if e != 72 {
		goto aF
	}
	kv = *(*float64)(unsafe.Add(b, uint32(a)+2672))
	aj = base.I32_trunc_sat_f64_u(kv)
	J = d + aj
	dt = *(*int32)(unsafe.Add(b, uint32(J)))
	if dt == 0 {
		goto m
	}
	du = *(*int32)(unsafe.Add(b, uint32(J)+8))
	if du == 0 {
		goto m
	}
	dv = *(*int32)(unsafe.Add(b, uint32(J)+4))
	p = *(*int64)(unsafe.Add(b, uint32(d+dv)))
	if p == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(p) {
		goto aG
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = p
n:
	bj = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = bj
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = g6
	if base.I32_wrap_i64(bj) != 0 {
		goto aH
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2488)) = base.F64_convert_i32_u(aj)
	bk = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = bk
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = g7
	Fn9424(m, a+2608, a+1048, 0)
	b = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = g8
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = g9
aH:
	ha = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = ha
	hb = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = hb
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = 1
	kw = *(*float64)(unsafe.Add(b, uint32(a)+2672))
	al = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(kw))))
	*(*float64)(unsafe.Add(b, uint32(a)+2736)) = base.F64_convert_i32_u(al)
	if al == 1 {
		goto b
	}
	hc = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = hc
	hd = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = hd
	kx = *(*float64)(unsafe.Add(b, uint32(a)+2672))
	am = base.I32_trunc_sat_f64_u(kx)
	K = d + am
	dD = *(*int32)(unsafe.Add(b, uint32(K)))
	if uint32(dD) < 2 {
		goto o
	}
	dE = *(*int32)(unsafe.Add(b, uint32(K)+8))
	if uint32(dE) <= 1 {
		goto o
	}
	dF = *(*int32)(unsafe.Add(b, uint32(K)+4))
	q = *(*int64)(unsafe.Add(b, uint32(d+dF)+8))
	if q == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(q) {
		goto aI
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = q
p:
	bm = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = bm
	he = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = he
	if base.I32_wrap_i64(bm) != 0 {
		goto aJ
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2440)) = base.F64_convert_i32_u(am)
	bn = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = bn
	hf = *(*int64)(unsafe.Add(b, uint32(a)+2440))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = hf
	Fn9424(m, a+2608, a+1032, 1)
	b = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	hg = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = hg
	hh = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = hh
aJ:
	hi = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = hi
	hj = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = hj
S:
	bo = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	if base.I32_wrap_i64(bo) == 4 {
		goto aK
	}
	bp = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	if bp&4294967295 != 4 {
		goto aL
	}
aK:
	hk = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = hk
	hl = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = hl
	hm = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = hm
	hn = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = hn
	Fn9070(m, a+2608, 1, a+984, a+968)
	b = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	ho = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = ho
	hp = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = hp
aM:
	hu = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = hu
	hv = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = hv
	Fn7354(m, a+2656, a+952)
	b = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	hw = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = hw
	hx = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = hx
	hy = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = hy
	hz = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = hz
	Fn7353(m, a+2608, l1, a+936, a+920)
	b = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	hA = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = hA
	hB = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = hB
	if e != 72 {
		goto aN
	}
	kA = *(*float64)(unsafe.Add(b, uint32(a)+2672))
	aq = base.I32_trunc_sat_f64_u(kA)
	L = d + aq
	dM = *(*int32)(unsafe.Add(b, uint32(L)))
	if uint32(dM) < 3 {
		goto q
	}
	dN = *(*int32)(unsafe.Add(b, uint32(L)+8))
	if uint32(dN) <= 2 {
		goto q
	}
	dO = *(*int32)(unsafe.Add(b, uint32(L)+4))
	r = *(*int64)(unsafe.Add(b, uint32(d+dO)+16))
	if r == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(r) {
		goto aO
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = r
r:
	bv = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = bv
	hK = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = hK
	if base.I32_wrap_i64(bv) != 0 {
		goto aP
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2392)) = base.F64_convert_i32_u(aq)
	bw = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = bw
	hL = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = hL
	Fn9424(m, a+2608, a+840, 2)
	b = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	hM = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = hM
	hN = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = hN
aP:
	hO = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = hO
	hP = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = hP
T:
	bx = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	if base.I32_wrap_i64(bx) == 4 {
		goto aQ
	}
	by = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	if by&4294967295 != 4 {
		goto aR
	}
aQ:
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = hQ
	hR = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = hR
	hS = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = hS
	hT = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = hT
	Fn9070(m, a+2608, 1, a+792, a+776)
	b = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	hU = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = hU
	hV = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = hV
aS:
	h0 = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = h0
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = h1
	Fn7354(m, a+2656, a+760)
	b = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	h2 = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = h2
	h3 = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = h3
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = h4
	h5 = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = h5
	Fn7353(m, a+2608, l1, a+744, a+728)
	b = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	h6 = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = h6
	h7 = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = h7
	if e != 72 {
		goto aT
	}
	kD = *(*float64)(unsafe.Add(b, uint32(a)+2672))
	au = base.I32_trunc_sat_f64_u(kD)
	N = d + au
	dX = *(*int32)(unsafe.Add(b, uint32(N)))
	if uint32(dX) < 4 {
		goto s
	}
	dY = *(*int32)(unsafe.Add(b, uint32(N)+8))
	if uint32(dY) <= 3 {
		goto s
	}
	dZ = *(*int32)(unsafe.Add(b, uint32(N)+4))
	s = *(*int64)(unsafe.Add(b, uint32(d+dZ)+24))
	if s == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(s) {
		goto aU
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = s
t:
	bE = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = bE
	ih = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = ih
	if base.I32_wrap_i64(bE) != 0 {
		goto aV
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2344)) = base.F64_convert_i32_u(au)
	bF = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = bF
	ii = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = ii
	Fn9424(m, a+2608, a+648, 3)
	b = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	ij = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = ij
	ik = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = ik
aV:
	il = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = il
	im = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = im
U:
	bG = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	if base.I32_wrap_i64(bG) == 4 {
		goto aW
	}
	bH = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	if bH&4294967295 != 4 {
		goto aX
	}
aW:
	in = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = in
	io = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = io
	ip = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = ip
	iq = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = iq
	Fn9070(m, a+2608, 1, a+600, a+584)
	b = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	ir = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = ir
	is = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = is
aY:
	ix = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = ix
	iy = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = iy
	Fn7354(m, a+2656, a+568)
	b = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	iz = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = iz
	iA = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = iA
	iB = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = iB
	iC = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = iC
	Fn7353(m, a+2608, l1, a+552, a+536)
	b = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	if e != 72 {
		goto aZ
	}
	kG = *(*float64)(unsafe.Add(b, uint32(a)+2672))
	D = base.I32_trunc_sat_f64_u(kG)
	i = d + D
	d8 = *(*int32)(unsafe.Add(b, uint32(i)))
	if uint32(d8) < 2 {
		goto u
	}
	d9 = *(*int32)(unsafe.Add(b, uint32(i)+8))
	if uint32(d9) <= 1 {
		goto u
	}
	ea = *(*int32)(unsafe.Add(b, uint32(i)+4))
	t = *(*int64)(unsafe.Add(b, uint32(d+ea)+8))
	if t == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(t) {
		goto a0
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = t
v:
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = b7
	i8 = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = i8
	if base.I32_wrap_i64(b7) != 0 {
		goto a1
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2296)) = base.F64_convert_i32_u(D)
	b8 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = b8
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = b8
	i9 = *(*int64)(unsafe.Add(b, uint32(a)+2296))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = i9
	Fn9424(m, a+2608, a+248, 1)
	b = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	ja = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = ja
	jb = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = jb
a1:
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = ca
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = ca
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = b9
	el = *(*int32)(unsafe.Add(b, uint32(i)))
	if uint32(el) < 3 {
		goto w
	}
	em = *(*int32)(unsafe.Add(b, uint32(i)+8))
	if uint32(em) <= 2 {
		goto w
	}
	en = *(*int32)(unsafe.Add(b, uint32(i)+4))
	u = *(*int64)(unsafe.Add(b, uint32(d+en)+16))
	if u == 0 {
		goto w
	}
	if 18444492273895866367 < uint64(u) {
		goto a2
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = u
x:
	cc = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = cc
	jc = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = jc
	if base.I32_wrap_i64(cc) != 0 {
		goto a3
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2248)) = base.F64_convert_i32_u(D)
	cd = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = cd
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = cd
	jd = *(*int64)(unsafe.Add(b, uint32(a)+2248))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = jd
	Fn9424(m, a+2608, a+232, 2)
	b = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	je = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = je
	jf = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = jf
a3:
	ce = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = ce
	ep = *(*int32)(unsafe.Add(b, uint32(i)))
	if uint32(ep) < 4 {
		goto y
	}
	eq = *(*int32)(unsafe.Add(b, uint32(i)+8))
	if uint32(eq) <= 3 {
		goto y
	}
	er = *(*int32)(unsafe.Add(b, uint32(i)+4))
	v = *(*int64)(unsafe.Add(b, uint32(d+er)+24))
	if v == 0 {
		goto y
	}
	if 18444492273895866367 < uint64(v) {
		goto a4
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = v
z:
	ch = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = ch
	jg = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = jg
	if base.I32_wrap_i64(ch) != 0 {
		goto a5
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2200)) = base.F64_convert_i32_u(D)
	ci = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = ci
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = ci
	jh = *(*int64)(unsafe.Add(b, uint32(a)+2200))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = jh
	Fn9424(m, a+2608, a+216, 3)
	b = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	ji = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = ji
	jj = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = jj
a5:
	jk = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = jk
	jl = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = jl
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = 1
	kH = *(*float64)(unsafe.Add(b, uint32(a)+2672))
	aC = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(kH))))
	*(*float64)(unsafe.Add(b, uint32(a)+2736)) = base.F64_convert_i32_u(aC)
	if aC == 4 {
		goto b
	}
	jm = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = jm
	jn = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = jn
	kI = *(*float64)(unsafe.Add(b, uint32(a)+2672))
	aD = base.I32_trunc_sat_f64_u(kI)
	O = d + aD
	et = *(*int32)(unsafe.Add(b, uint32(O)))
	if uint32(et) < 5 {
		goto A
	}
	eu = *(*int32)(unsafe.Add(b, uint32(O)+8))
	if uint32(eu) <= 4 {
		goto A
	}
	ev = *(*int32)(unsafe.Add(b, uint32(O)+4))
	w = *(*int64)(unsafe.Add(b, uint32(d+ev)+32))
	if w == 0 {
		goto A
	}
	if 18444492273895866367 < uint64(w) {
		goto a6
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = w
B:
	ck = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = ck
	jo = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = jo
	if base.I32_wrap_i64(ck) != 0 {
		goto a7
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2152)) = base.F64_convert_i32_u(aD)
	cl = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = cl
	jp = *(*int64)(unsafe.Add(b, uint32(a)+2152))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = jp
	Fn9424(m, a+2608, a+200, 4)
	b = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	jq = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = jq
	jr = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = jr
a7:
	js = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = js
	jt = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = jt
V:
	cm = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	if base.I32_wrap_i64(cm) == 4 {
		goto a8
	}
	cn = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	if cn&4294967295 != 4 {
		goto a9
	}
a8:
	ju = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ju
	jv = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = jv
	jw = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = jw
	jx = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = jx
	Fn9070(m, a+2608, 1, a+152, a+136)
	b = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	jy = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = jy
	jz = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = jz
ba:
	jE = *(*int64)(unsafe.Add(b, uint32(a)+2712))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = jE
	jF = *(*int64)(unsafe.Add(b, uint32(a)+2704))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = jF
	Fn7354(m, a+2656, a+120)
	b = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	jG = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = jG
	jH = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = jH
	jI = *(*int64)(unsafe.Add(b, uint32(a)+2656))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = jI
	jJ = *(*int64)(unsafe.Add(b, uint32(a)+2664))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = jJ
	Fn7353(m, a+2608, l1, a+104, a+88)
	b = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	if e != 72 {
		goto bb
	}
	kL = *(*float64)(unsafe.Add(b, uint32(a)+2672))
	aH = base.I32_trunc_sat_f64_u(kL)
	P = d + aH
	eC = *(*int32)(unsafe.Add(b, uint32(P)))
	if uint32(eC) < 5 {
		goto C
	}
	eD = *(*int32)(unsafe.Add(b, uint32(P)+8))
	if uint32(eD) <= 4 {
		goto C
	}
	eE = *(*int32)(unsafe.Add(b, uint32(P)+4))
	x = *(*int64)(unsafe.Add(b, uint32(d+eE)+32))
	if x == 0 {
		goto C
	}
	if 18444492273895866367 < uint64(x) {
		goto bc
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = x
D:
	ct = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = ct
	jS = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = jS
	if base.I32_wrap_i64(ct) != 0 {
		goto bd
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2104)) = base.F64_convert_i32_u(aH)
	cu = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = cu
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = cu
	jT = *(*int64)(unsafe.Add(b, uint32(a)+2104))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = jT
	Fn9424(m, a+2608, a+8, 4)
	b = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	jU = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = jU
	jV = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = jV
bd:
	jW = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = jW
	jX = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = jX
W:
	jY = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = jY
	jZ = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = jZ
b:
	j0 = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	aU = j0
	h = base.F64_add(h, float64(1))
	goto aq
be:
	if base.I32_wrap_i64(S) != 1 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(cy) == 0 {
		goto g
	}
	goto f
al:
	fA = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = fA
	fB = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = fB
	Fn9872(m, a+2608, a+1624)
	b = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = S
	fC = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = fC
	cy = *(*float64)(unsafe.Add(b, uint32(a)+2848))
	if S != 1 {
		goto be
	}
	cz = cy
	goto am
ar:
	fD = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = fE
	Fn9872(m, a+2608, a+1608)
	b = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	fF = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = fF
	fG = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = fG
	goto as
O:
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+2856))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = fJ
	fK = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = fK
	fL = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = fM
	c6 = Fn10149(m, a+1592, a+1576)
	b = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	if c6 != -1 {
		goto g
	}
	goto at
h:
	aV = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = aV
	goto i
au:
	if C&-129 != 67 {
		goto bf
	}
	fR = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = fR
	fS = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = fT
	fU = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = fU
	Fn9060(m, a+2608, a+1528, a+1512)
	b = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	fV = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = fV
	fW = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = fW
	goto j
P:
	if base.F64_gt(h, float64(0)) != 0 {
		goto bg
	}
	ac = 0
bh:
	k = ac
	goto av
bg:
	ac = -1
	goto bh
Q:
	fN = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = fP
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = fQ
	Fn9878(m, a+2720, a+1496, a+1480)
	b = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto j
aw:
	if n&4398046511104 != 0 {
		ae = a + 2608
		*(*int64)(unsafe.Add(b, uint32(ae)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ae))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2608)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto i
bf:
	fX = *(*int64)(unsafe.Add(b, uint32(a)+2752))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = fX
	fY = *(*int64)(unsafe.Add(b, uint32(a)+2760))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = fZ
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = f0
	Fn9878(m, a+2608, a+1560, a+1544)
	b = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = f1
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = f2
	goto j
k:
	a5 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = a5
	goto l
az:
	if e&-129 != 67 {
		goto bi
	}
	a1 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = a1
	a2 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = a2
	ge = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = ge
	gf = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = gf
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = a2
	Fn9060(m, a+2608, a+1352, a+1336)
	b = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	gg = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = gg
	gh = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = gh
	goto R
aA:
	if o&4398046511104 != 0 {
		ag = a + 2608
		*(*int64)(unsafe.Add(b, uint32(ag)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ag))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2608)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto l
bi:
	a3 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = a3
	a4 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = a4
	gi = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = gj
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = a4
	Fn9878(m, a+2608, a+1384, a+1368)
	b = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	gk = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = gk
	gl = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = gl
	goto R
aD:
	if a8 == 1 {
		ah = a + 2720
		goto bj
	}
	gz = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = gz
	gA = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = gA
	Fn9067(m, a+2608, a+1304)
	b = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	ah = a + 2608
bj:
	kt = *(*float64)(unsafe.Add(b, uint32(ah)))
	if a9 == 1 {
		ai = a + 2688
		goto bk
	}
	gB = *(*int64)(unsafe.Add(b, uint32(a)+2696))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = gB
	gC = *(*int64)(unsafe.Add(b, uint32(a)+2688))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = gC
	Fn9067(m, a+2504, a+1288)
	b = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	ai = a + 2504
bk:
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = 1
	ku = *(*float64)(unsafe.Add(b, uint32(ai)))
	*(*float64)(unsafe.Add(b, uint32(a)+2704)) = base.F64_sub(kt, ku)
	goto aE
m:
	bi = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = bi
	goto n
aF:
	dw = base.B2i32(e&-129 != 67)
	if e&-129 != 67 {
		goto bl
	}
	ba = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = ba
	bb = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = bb
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = gJ
	gK = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = gK
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = bb
	Fn9060(m, a+2608, a+1160, a+1144)
	b = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	gL = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = gL
	gM = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = gM
bm:
	gR = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = gR
	gS = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = gS
	gT = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = gT
	gU = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = gU
	Fn9872(m, a+2608, a+1128)
	b = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = V
	gV = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = gV
	cA = *(*float64)(unsafe.Add(b, uint32(a)+2736))
	if V != 1 {
		goto bn
	}
	if base.F64_ne(cA, float64(1)) != 0 {
		goto E
	}
	goto b
aG:
	if p&4398046511104 != 0 {
		ak = a + 2608
		*(*int64)(unsafe.Add(b, uint32(ak)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ak))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2608)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto n
bl:
	bc = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = bc
	bd = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = bd
	gN = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = gN
	gO = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = gO
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = bd
	Fn9878(m, a+2608, a+1192, a+1176)
	b = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	gP = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = gP
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = gQ
	goto bm
E:
	gW = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = gW
	gX = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = gX
	if e&-129 != 67 {
		goto bo
	}
	be = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = be
	bf = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = bf
	gY = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = gY
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = gZ
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = bf
	Fn9060(m, a+2608, a+1080, a+1064)
	b = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = g0
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = g1
	goto S
bn:
	if base.I32_wrap_i64(V) != 1 {
		goto E
	}
	if base.I32_trunc_sat_f64_u(cA) == 1 {
		goto b
	}
	goto E
bo:
	bg = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = bg
	bh = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = bh
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = g2
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = g3
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = bh
	Fn9878(m, a+2608, a+1112, a+1096)
	b = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = g4
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = g5
	goto S
o:
	bl = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = bl
	goto p
aI:
	if q&4398046511104 != 0 {
		an = a + 2608
		*(*int64)(unsafe.Add(b, uint32(an)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(an))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2608)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto p
aL:
	if bo == 1 {
		ao = a + 2720
		goto bp
	}
	hq = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = hq
	hr = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = hr
	Fn9067(m, a+2608, a+1016)
	b = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	ao = a + 2608
bp:
	ky = *(*float64)(unsafe.Add(b, uint32(ao)))
	if bp == 1 {
		ap = a + 2816
		goto bq
	}
	hs = *(*int64)(unsafe.Add(b, uint32(a)+2824))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = hs
	ht = *(*int64)(unsafe.Add(b, uint32(a)+2816))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = ht
	Fn9067(m, a+2504, a+1000)
	b = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	ap = a + 2504
bq:
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = 1
	kz = *(*float64)(unsafe.Add(b, uint32(ap)))
	*(*float64)(unsafe.Add(b, uint32(a)+2704)) = base.F64_sub(ky, kz)
	goto aM
q:
	bu = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = bu
	goto r
aN:
	if e&-129 != 67 {
		goto br
	}
	bq = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = bq
	br = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = br
	hC = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = hC
	hD = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = hD
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = br
	Fn9060(m, a+2608, a+872, a+856)
	b = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	hE = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = hE
	hF = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = hF
	goto T
aO:
	if r&4398046511104 != 0 {
		ar = a + 2608
		*(*int64)(unsafe.Add(b, uint32(ar)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ar))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2608)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto r
br:
	bs = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = bs
	bt = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = bt
	hG = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = hG
	hH = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = hH
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bt
	Fn9878(m, a+2608, a+904, a+888)
	b = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	hI = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = hI
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = hJ
	goto T
aR:
	if bx == 1 {
		as = a + 2720
		goto bs
	}
	hW = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = hW
	hX = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = hX
	Fn9067(m, a+2608, a+824)
	b = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	as = a + 2608
bs:
	kB = *(*float64)(unsafe.Add(b, uint32(as)))
	if by == 1 {
		at = a + 2800
		goto bt
	}
	hY = *(*int64)(unsafe.Add(b, uint32(a)+2808))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = hY
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+2800))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = hZ
	Fn9067(m, a+2504, a+808)
	b = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	at = a + 2504
bt:
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = 1
	kC = *(*float64)(unsafe.Add(b, uint32(at)))
	*(*float64)(unsafe.Add(b, uint32(a)+2704)) = base.F64_sub(kB, kC)
	goto aS
s:
	bD = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = bD
	goto t
aT:
	if e&-129 != 67 {
		goto bu
	}
	bz = 4613937818241073152
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = bz
	bA = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = bA
	h8 = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = h8
	h9 = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = h9
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bA
	Fn9060(m, a+2608, a+680, a+664)
	b = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	ia = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = ia
	ib = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = ib
	goto U
aU:
	if s&4398046511104 != 0 {
		av = a + 2608
		*(*int64)(unsafe.Add(b, uint32(av)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(av))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2608)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto t
bu:
	bB = 4613937818241073152
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = bB
	bC = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = bC
	ic = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = ic
	id = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = id
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = bC
	Fn9878(m, a+2608, a+712, a+696)
	b = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	ie = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = ie
	ig = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = ig
	goto U
aX:
	if bG == 1 {
		aw = a + 2720
		goto bv
	}
	it = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = it
	iu = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = iu
	Fn9067(m, a+2608, a+632)
	b = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	aw = a + 2608
bv:
	kE = *(*float64)(unsafe.Add(b, uint32(aw)))
	if bH == 1 {
		ax = a + 2784
		goto bw
	}
	iv = *(*int64)(unsafe.Add(b, uint32(a)+2792))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = iv
	iw = *(*int64)(unsafe.Add(b, uint32(a)+2784))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = iw
	Fn9067(m, a+2504, a+616)
	b = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	ax = a + 2504
bw:
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = 1
	kF = *(*float64)(unsafe.Add(b, uint32(ax)))
	*(*float64)(unsafe.Add(b, uint32(a)+2704)) = base.F64_sub(kE, kF)
	goto aY
u:
	b6 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = b6
	goto v
aZ:
	az = e & -129
	if az == 67 {
		goto bx
	}
	bI = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = bI
	bJ = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = bJ
	iD = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = iD
	iE = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = iE
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = bJ
	Fn9878(m, a+2608, a+520, a+504)
	b = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = bK
	bM = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = bM
	bN = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bN
	iF = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = iF
	iG = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = iG
	Fn9878(m, a+2608, a+488, a+472)
	b = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = bO
	bQ = 4613937818241073152
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = bQ
	bR = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bR
	iH = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = iH
	iI = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = iI
	Fn9878(m, a+2608, a+456, a+440)
	b = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	iJ = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = iJ
	iK = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = iK
by:
	iT = *(*int64)(unsafe.Add(b, uint32(a)+2744))
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = iT
	iU = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = iU
	iV = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = iV
	iW = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = iW
	Fn9872(m, a+2608, a+328)
	b = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = W
	iX = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = iX
	cB = *(*float64)(unsafe.Add(b, uint32(a)+2736))
	if W != 1 {
		goto bz
	}
	if base.F64_ne(cB, float64(4)) != 0 {
		goto F
	}
	goto b
a0:
	if t&4398046511104 != 0 {
		ay = a + 2608
		*(*int64)(unsafe.Add(b, uint32(ay)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ay))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2608)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto v
bx:
	bS = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = bS
	bT = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = bT
	iL = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = iL
	iM = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = iM
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bT
	Fn9060(m, a+2608, a+424, a+408)
	b = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = bU
	bW = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = bW
	bX = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = bX
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = bX
	iN = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = iN
	iO = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = iO
	Fn9060(m, a+2608, a+392, a+376)
	b = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = bY
	b0 = 4613937818241073152
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = b0
	b1 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = b1
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = b1
	iP = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = iP
	iQ = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = iQ
	Fn9060(m, a+2608, a+360, a+344)
	b = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	iR = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = iR
	iS = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = iS
	goto by
F:
	iY = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = iY
	iZ = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = iZ
	if az != 67 {
		goto bA
	}
	b2 = 4616189618054758400
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = b2
	b3 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = b3
	i0 = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = i0
	i1 = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = i1
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = b3
	Fn9060(m, a+2608, a+280, a+264)
	b = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	i2 = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = i2
	i3 = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = i3
	goto V
bz:
	if base.I32_wrap_i64(W) != 1 {
		goto F
	}
	if base.I32_trunc_sat_f64_u(cB) == 4 {
		goto b
	}
	goto F
bA:
	b4 = 4616189618054758400
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = b4
	b5 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = b5
	i4 = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = i4
	i5 = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = i5
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = b4
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = b5
	Fn9878(m, a+2608, a+312, a+296)
	b = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	i6 = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = i6
	i7 = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = i7
	goto V
w:
	cb = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = cb
	goto x
a2:
	if u&4398046511104 != 0 {
		aA = a + 2608
		*(*int64)(unsafe.Add(b, uint32(aA)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aA))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto x
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2608)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto x
y:
	cg = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = cg
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = cg
	goto z
a4:
	if v&4398046511104 != 0 {
		aB = a + 2608
		*(*int64)(unsafe.Add(b, uint32(aB)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aB))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto z
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2608)) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto z
A:
	cj = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = cj
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = cj
	goto B
a6:
	if w&4398046511104 != 0 {
		aE = a + 2608
		*(*int64)(unsafe.Add(b, uint32(aE)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aE))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
		goto B
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2608)) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto B
a9:
	if cm == 1 {
		aF = a + 2720
		goto bB
	}
	jA = *(*int64)(unsafe.Add(b, uint32(a)+2728))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = jA
	jB = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = jB
	Fn9067(m, a+2608, a+184)
	b = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	aF = a + 2608
bB:
	kJ = *(*float64)(unsafe.Add(b, uint32(aF)))
	if cn == 1 {
		aG = a + 2768
		goto bC
	}
	jC = *(*int64)(unsafe.Add(b, uint32(a)+2776))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = jC
	jD = *(*int64)(unsafe.Add(b, uint32(a)+2768))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = jD
	Fn9067(m, a+2504, a+168)
	b = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	aG = a + 2504
bC:
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = 1
	kK = *(*float64)(unsafe.Add(b, uint32(aG)))
	*(*float64)(unsafe.Add(b, uint32(a)+2704)) = base.F64_sub(kJ, kK)
	goto ba
C:
	cs = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = cs
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = cs
	goto D
bb:
	if e&-129 != 67 {
		goto bD
	}
	co = 4616189618054758400
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = co
	cp = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = cp
	jK = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = jK
	jL = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = jL
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = co
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = cp
	Fn9060(m, a+2608, a+40, a+24)
	b = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	jM = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = jM
	jN = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = jN
	goto W
bc:
	if x&4398046511104 != 0 {
		aI = a + 2608
		*(*int64)(unsafe.Add(b, uint32(aI)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aI))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		goto D
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2608)) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto D
bD:
	cq = 4616189618054758400
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = cq
	cr = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = cr
	jO = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = jO
	jP = *(*int64)(unsafe.Add(b, uint32(a)+2680))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = jP
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = cq
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = cr
	Fn9878(m, a+2608, a+72, a+56)
	b = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	jQ = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = jQ
	jR = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = jR
	goto W
ae:
	kd = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = kd
	ke = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(l0))) = ke
	goto af
}
func Fn9998(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l1)), float64(2.251799813685248e+15))
	return
}

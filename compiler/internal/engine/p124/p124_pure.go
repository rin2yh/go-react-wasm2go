package p124

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p123"
	"unsafe"
)

func Fn507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var b6, a, b7, b8, K, e, L, o, b9, g, ca, cb, N, D, E, d int32
	var O, cc, cd, P, ce, F, cf, cg, ch, Q, ci, cj, ck, cl, cm, cn int32
	var f, co, p, h, cp, cq, cr, R, cs, ct, cu, cv, cw, cx, cy, cz int32
	var cA, S, cB, cC, cD, cE, cF, cG, T, U, cH, cI, cJ, cK, cL, V int32
	var cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, W, cW, cX, cY, cZ, c0 int32
	var c1, c2, q, r, X, c3, Y, Z, c4, c5, c6, c7, c8, s, c9, da int32
	var db, dc, dd, aa, ab, G, de, df, dg, ac, dh, di, dj, dk, dl, dm int32
	var dn, i, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB int32
	var dC, dD, dE, t, u, ad, dF, dG, dH, dI, dJ, ae, af, dK, dL, dM int32
	var ag, ah, dN, dO, dP, dQ, dR, dS, v, w, ai, dT int32
	var c, aj, ak, dU, dV, dW, dX, H, k, dY, dZ, d0, d1, l, al, am int64
	var d2, d3, d4, d5, d6, an, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg int64
	var eh, ei, ej, ek, el, ao, ap, em, aq, en, x, y, ar, eo, as, ep int64
	var eq, at, er, es, et, eu, ev, ew, ex, ey, au, av, aw, ax, ez, eA int64
	var eB, eC, eD, eE, ay, eF, eG, az, eH, eI, eJ, eK, eL, eM, j, eN int64
	var eO, eP, eQ, eR, eS, aA, aB, aC, aD, eT, eU, eV, eW, aE, eX, eY int64
	var eZ, z, aF, e0, e1, e2, e3, e4, e5, e6, aG, e7, e8, aH, e9, fa int64
	var aI, aJ, aK, aL, aM, aN, fb, fc, fd, fe, ff, fg, aO, aP, fh, fi int64
	var fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, aQ, fx int64
	var fy, aR, fz, fA, fB, fC, aS, aT, fD, fE, fF, fG, aU, fH, fI, fJ int64
	var aV, aW, I, fK, fL, fM, aX, fN, fO, fP, fQ, fR, aY, fS, fT, aZ int64
	var a0, a1, fU, A, a2, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5 int64
	var a3, a4, f6, f7, a5, f8, f9, ga, J, gb, gc, gd, a6, ge, n, a7 int64
	var a8, gf, gg, gh, gi, a9, ba, gj, gk, gl, gm, bb, bc, bd, gn, gp int64
	var gq, gr, gs, be, bf, bg, bh, bi, gt, gu, bj, bk, gv, bl, gw, gx int64
	var gy, gz, gA, gB, gC, bm, bn, bo, bp, bq, gD, gE, gF, br, gG, gH int64
	var gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX int64
	var gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, bs, hb, hc int64
	var hd, bt, he, hf, hg, hh, hi, bu, bv, hj, hk, hl, hm, hn, ho, bw int64
	var bx, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, by, hz, hA, hB, hC int64
	var hD, hE, hF, bz, bA, bB, bC, bD, bE, hG, hH, hI, hJ, bF, bG, bH int64
	var hK, B, bI, hL, hM, hN, hO, hP, hQ, hR, hS, hT, bJ, bK, bL, hU int64
	var C, bM, hV, hW, hX, hY, hZ, h0, h1, bN, bO, bP, bQ, bR, bS, h2 int64
	var h3, h4, h5, h6, h7, h8, h9, bT, ia, ib, ic, id, ie int64
	var ig, bU, ih, bV, bW, ii, ij, ik, il, bX, im, in, bY, bZ, b0, io float64
	var b1, b2, b3, ip, iq, ir, is, it, iu, b4, b5 float64
	b6 = m.G0
	a = b6 - 5376
	m.G0 = a
	if 33030144 <= uint32(a+3328) {
		goto o
	}
	b7 = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(b7-(a+3328)) < 131073 {
		goto o
	}
	Fn8678(m, a+3328)
	b = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
o:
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
	K = 0
	e = *(*int32)(unsafe.Add(b, _consts[1]))
	L = Fn10106(m, K, 2)
	b = m.M
	o = e + L
	*(*int32)(unsafe.Add(b, uint32(o))) = K
	*(*float64)(unsafe.Add(b, uint32(a)+3312)) = base.F64_convert_i32_u(L)
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = c
	aj = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = aj
	ig = *(*float64)(unsafe.Add(b, uint32(l6)))
	ak = int64(*(*uint32)(unsafe.Add(b, uint32(l6)+8)))
	if ak == aj {
		goto q
	}
	dU = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = dV
	Fn9115(m, a+3296, a+2288)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	dW = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+3296))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = dX
	Fn10116(m, a+2272)
	b = m.M
q:
	g = e + l2
	ca = 0
	cb = *(*int32)(unsafe.Add(b, _consts[2]))
	N = base.I32_trunc_sat_f64_u(ig)
	D = e + N
	E = int32(*(*uint8)(unsafe.Add(b, _consts[3])))
	bU = base.F64_convert_i32_u(l2)
	d = ca
	H = 0
b:
	if ak != 72 {
		goto r
	}
	O = *(*int32)(unsafe.Add(b, uint32(D)))
	if O <= d {
		goto f
	}
	if uint32(O) <= uint32(d) {
		goto g
	}
	cc = *(*int32)(unsafe.Add(b, uint32(D)+8))
	if uint32(cc) <= uint32(d) {
		goto g
	}
	cd = *(*int32)(unsafe.Add(b, uint32(D)+4))
	k = *(*int64)(unsafe.Add(b, uint32(e+cd+d<<3)))
	if k == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(k) {
		goto s
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = k
h:
	ap = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = ap
	em = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = em
	if base.I32_wrap_i64(ap) != 0 {
		goto t
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2848)) = base.F64_convert_i32_u(N)
	aq = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = aq
	en = *(*int64)(unsafe.Add(b, uint32(a)+2848))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = en
	Fn9424(m, a+3248, a+2112, d)
	b = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
t:
	f = d + 1
i:
	x = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = x
	Fn10157(m, a+2864, a+2096, 139696, 5278056)
	b = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = ar
	eo = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = eo
	p = base.I32_wrap_i64(ar)
	if p|128 != 195 {
		goto c
	}
	ik = *(*float64)(unsafe.Add(b, uint32(a)+3248))
	h = e + base.I32_trunc_sat_f64_u(ik)
	cp = *(*int32)(unsafe.Add(b, uint32(h)))
	switch cp + -5 {
	case 0:
		goto u
	default:
	case 3:
		goto v
	case 6:
		goto w
	case 7:
		goto x
	}
c:
	bb = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = bb
	bc = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = bb
	Fn10157(m, a+2864, a+48, 139696, 5366688)
	b = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = bd
	gn = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = gn
	if bd&4294967167 != 67 {
		goto y
	}
	gp = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = gp
	gq = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = gq
z:
	be = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = be
	bf = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = bf
	bg = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = 4693643821320241152
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = 4681425292198150144
	Fn10143(m, a+2864, 3, a+2304)
	b = m.M
	bh = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = bh
	bi = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = bi
	gt = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = gt
	gu = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = gu
	*(*int64)(unsafe.Add(b, uint32(a))) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = bh
	Fn504(m, a, a+16, a)
	b = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	ao = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = ao
	goto h
f:
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	if d4 != 0 {
		goto A
	}
	ii = *(*float64)(unsafe.Add(b, uint32(a)+3296))
	if base.I32_trunc_sat_f64_u(ii) == 0 {
		goto B
	}
A:
	Fn10117(m)
	b = m.M
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+3296))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = d6
	Fn9116(m, a+2864, a+2224)
	b = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
B:
	an = int64(*(*uint8)(unsafe.Add(b, uint32(g)+uint32(_consts[4]))))
	ij = *(*float64)(unsafe.Add(b, uint32(g)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(b, uint32(a)+3296)) = ij
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = an
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+3296))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = d7
	Fn10157(m, a+3280, a+2208, 179232, 5366760)
	b = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+3296))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = ed
	Fn9870(m, a+2864, a+2192, a+2176, a+2160)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	ee = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = ef
	cm = *(*int32)(unsafe.Add(b, uint32(l3)+8))
	if cm == 0 {
		goto C
	}
	eg = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = ej
	Fn10004(m, l0, a+2144, a+2128)
	b = m.M
D:
	m.G0 = a + 5376
	return
r:
	dY = *(*int64)(unsafe.Add(b, uint32(a)+3296))
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = dZ
	Fn9207(m, a+2864, a+2256)
	b = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = d1
	ih = *(*float64)(unsafe.Add(b, uint32(a)+3296))
	F = e + base.I32_trunc_sat_f64_u(ih)
	cf = *(*int32)(unsafe.Add(b, uint32(F)))
	if uint32(cf) < 3 {
		goto j
	}
	cg = *(*int32)(unsafe.Add(b, uint32(F)+8))
	if uint32(cg) <= 2 {
		goto j
	}
	ch = *(*int32)(unsafe.Add(b, uint32(F)+4))
	l = *(*int64)(unsafe.Add(b, uint32(e+ch)+16))
	if l == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(l) {
		goto E
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = l
k:
	am = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	if 1 < uint64(am+-1) {
		goto F
	}
	bV = *(*float64)(unsafe.Add(b, uint32(a)+2832))
	bW = float64(0)
	if base.F64_gt(bV, bW)|base.F64_lt(bV, bW) != 1 {
		f = d
		goto i
	}
	goto f
s:
	if k&4398046511104 != 0 {
		P = a + 2864
		*(*int64)(unsafe.Add(b, uint32(P)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(P))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2864)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto h
j:
	al = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = al
	goto k
E:
	if l&4398046511104 != 0 {
		Q = a + 2832
		*(*int64)(unsafe.Add(b, uint32(Q)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(Q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2832)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto k
F:
	if am == 0 {
		f = d
		goto i
	}
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+2840))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+2832))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = d3
	ci = Fn10003(m, a+2240)
	b = m.M
	if ci == 0 {
		f = d
		goto i
	}
	goto f
C:
	ek = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(l0))) = el
	goto D
l:
	hE = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = hE
	hF = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = hF
	Fn10157(m, a+2864, a+1280, 97528, 5366472)
	b = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = bz
	dH = Fn10129(m, a+1264, 98232, 14)
	b = m.M
	if dH == 0 {
		goto G
	}
	dI = *(*int32)(unsafe.Add(b, uint32(o)+12))
	if dI == 0 {
		goto H
	}
	bB = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = bC
	bD = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = bD
	bE = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = bE
	Fn9303(m, a+2864, a+1248, a+1232, -378767545)
	b = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	hG = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = hG
	hH = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = hH
	ae = 0
	af = Fn10106(m, ae, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(e+af))) = ae
	hI = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = hI
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = hJ
	Fn10157(m, a+2864, a+1216, 127048, 5366544)
	b = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	b4 = base.F64_convert_i32_u(af)
	*(*float64)(unsafe.Add(b, uint32(a)+2464)) = b4
	bF = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = bF
	bG = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = bG
	bH = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = bF
	hK = *(*int64)(unsafe.Add(b, uint32(a)+2464))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = hK
	Fn9212(m, a+2864, a+1200, a+1184)
	b = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2432)) = b4
	B = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = B
	bI = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = bI
	hL = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = hL
	hM = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = hM
	hN = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = hN
	hO = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = hO
	hP = *(*int64)(unsafe.Add(b, uint32(a)+2432))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = hP
	Fn9894(m, a+2864, a+1168, a+1152, a+1136, a+1120)
	b = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = hQ
	hR = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = hR
	d = f
	goto b
d:
	gz = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = gz
	gA = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = gA
	gB = *(*int64)(unsafe.Add(b, uint32(i)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = gB
	gC = *(*int64)(unsafe.Add(b, uint32(i)))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = gC
	iq = *(*float64)(unsafe.Add(b, uint32(a)+3184))
	do = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(iq))+12))
	if do == 0 {
		goto I
	}
	bm = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = bm
	bn = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = bm
	Fn10157(m, a+2864, a+1776, 111680, 5365824)
	b = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	bo = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = bo
	ir = *(*float64)(unsafe.Add(b, uint32(g)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(b, uint32(a)+3040)) = ir
	bq = int64(*(*uint8)(unsafe.Add(b, uint32(g)+uint32(_consts[4]))))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = bq
	gD = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = gD
	Fn10157(m, a+3024, a+1760, 185720, 5365896)
	b = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	gE = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = gE
	gF = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = gF
	br = int64(*(*uint8)(unsafe.Add(b, uint32(g)+uint32(_consts[4]))))
	is = *(*float64)(unsafe.Add(b, uint32(g)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(b, uint32(a)+2992)) = is
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = br
	gG = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = gG
	Fn10157(m, a+2976, a+1744, 183536, 5365968)
	b = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	gH = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = gH
	gI = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = gI
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = gJ
	gK = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = gK
	Fn10157(m, a+2944, a+1728, 132312, 5366040)
	b = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	gL = *(*int64)(unsafe.Add(b, uint32(a)+2952))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = gL
	gM = *(*int64)(unsafe.Add(b, uint32(a)+2944))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = gM
	Fn10157(m, a+2928, a+1712, 111736, 5366112)
	b = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	gN = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = gN
	gO = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = gO
	Fn508(m, a+2912, a+1696)
	b = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	gP = *(*int64)(unsafe.Add(b, uint32(a)+2984))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = gP
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = gQ
	gR = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = gR
	gS = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = gS
	gT = *(*int64)(unsafe.Add(b, uint32(a)+2912))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = gT
	gU = *(*int64)(unsafe.Add(b, uint32(a)+2920))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = gU
	Fn9870(m, a+2896, a+1680, a+1664, a+1648)
	b = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	gV = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = gV
	gW = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = gW
	gX = *(*int64)(unsafe.Add(b, uint32(a)+3040))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = gX
	gY = *(*int64)(unsafe.Add(b, uint32(a)+3048))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = gY
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+2896))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = gZ
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+2904))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = g0
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = g1
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = g2
	Fn9876(m, a+2880, a+1632, a+1616, a+1600, a+1584)
	b = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = g3
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = g4
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = g5
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = g6
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+2880))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = g7
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+2888))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = g8
	Fn9870(m, a+2864, a+1568, a+1552, a+1536)
	b = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = g9
	ha = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = ha
	d = f
	goto b
e:
	bk = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = bk
	gv = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = gv
	if base.I32_wrap_i64(bk) != 0 {
		goto J
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2544)) = base.F64_convert_i32_u(ab)
	bl = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = bl
	gw = *(*int64)(unsafe.Add(b, uint32(a)+2544))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = gw
	Fn9424(m, a+3056, a+1792, 0)
	b = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
J:
	gx = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = gx
	gy = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = gy
	i = a + 3088
	goto d
m:
	bj = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = bj
	goto e
K:
	Fn10017(m, 42, 96824)
	b = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = f5
	Fn10157(m, a+2864, a+1936, 97528, 5365608)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = a3
	a4 = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = a3
	s = a + 3072
	c9 = Fn10129(m, a+1920, 98232, 14)
	b = m.M
	if c9 == 0 {
		i = s
		goto d
	}
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = f7
	Fn10157(m, a+2864, a+1904, 127048, 5365680)
	b = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	a5 = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = a5
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = f8
	if base.I32_wrap_i64(a5) != 72 {
		goto L
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = 1
	io = *(*float64)(unsafe.Add(b, uint32(a)+3168))
	db = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(io))))
	b1 = base.F64_convert_i32_u(db)
	*(*float64)(unsafe.Add(b, uint32(a)+3120)) = b1
	b3 = b1
M:
	if base.F64_eq(b3, float64(1)) != 0 {
		goto p
	}
	i = s
	goto d
N:
	if I == 0 {
		goto n
	}
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = f2
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = f3
	c7 = Fn10003(m, a+1952)
	b = m.M
	if c7 != 0 {
		goto l
	}
	goto n
O:
	aY = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = 4680794722279620608
	Y = 0
	Z = Fn10106(m, Y, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(e+Z))) = Y
	fS = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = fT
	Fn10157(m, a+2864, a+368, 127048, 5325504)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	b0 = base.F64_convert_i32_u(Z)
	*(*float64)(unsafe.Add(b, uint32(a)+2624)) = b0
	aZ = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = aZ
	a0 = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = a0
	a1 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aZ
	fU = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = fU
	Fn9212(m, a+2864, a+352, a+336)
	b = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2592)) = b0
	A = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = A
	a2 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = a2
	fV = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = fV
	fW = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = fX
	fY = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+2592))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = fZ
	Fn9894(m, a+2864, a+320, a+304, a+288, a+272)
	b = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = f0
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = f1
	d = f
	H = aY
	goto b
P:
	q = Fn10049(m, E, 72)
	b = m.M
	r = e + q
	*(*int64)(unsafe.Add(b, uint32(r)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(r)+4)) = q + 16
	X = 0
	*(*int32)(unsafe.Add(b, uint32(r))) = X
	fL = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = fM
	Fn10109(m, q, X, a+96)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(r))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2736)) = base.F64_convert_i32_u(q)
	aX = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = aX
	fN = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = fO
	fP = *(*int64)(unsafe.Add(b, uint32(a)+2736))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = fP
	Fn9301(m, a+2864, a+80, a+64)
	b = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	fQ = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = fQ
	fR = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = fR
	d = f
	goto b
v:
	if p != 195 {
		goto Q
	}
	cU = int32(*(*uint8)(unsafe.Add(b, uint32(h)+4)))
	W = cU
R:
	if W != 116 {
		goto c
	}
	aQ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = aQ
	fx = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = fx
	fy = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = fy
	aR = 4693591388359491584
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = aQ
	cW = Fn10130(m, a+2080, a+2064)
	b = m.M
	if cW == 0 {
		goto c
	}
	fz = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = fA
	fB = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = fB
	fC = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = fC
	Fn10157(m, a+2864, a+2048, 622144, 5365320)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = aS
	aT = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = aT
	fD = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = fE
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = aS
	Fn5770(m, a+3072, l2, a+2032, a+2016)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	cZ = *(*int32)(unsafe.Add(b, uint32(a)+3080))
	if cZ != 7 {
		goto S
	}
	im = *(*float64)(unsafe.Add(b, uint32(a)+3072))
	if base.I32_trunc_sat_f64_u(im) == 0 {
		d = f
		goto b
	}
S:
	fF = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = fF
	fG = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = fG
	Fn10157(m, a+2864, a+2000, 132312, 5365392)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = aU
	fH = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = fH
	if base.I32_wrap_i64(aU) != 7 {
		goto T
	}
	in = *(*float64)(unsafe.Add(b, uint32(a)+3200))
	if base.I32_trunc_sat_f64_u(in) == 0 {
		goto l
	}
T:
	fI = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = fI
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = fJ
	Fn10157(m, a+2864, a+1984, 132312, 5365464)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = aV
	Fn10157(m, a+2864, a+1968, 700752, 5365536)
	b = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = I
	fK = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = fK
	if 1 < uint64(I+-1) {
		goto N
	}
	bY = *(*float64)(unsafe.Add(b, uint32(a)+3168))
	bZ = float64(0)
	if base.F64_gt(bY, bZ)|base.F64_lt(bY, bZ) != 1 {
		goto n
	}
	goto l
u:
	if p != 195 {
		goto U
	}
	cK = int32(*(*uint8)(unsafe.Add(b, uint32(h)+4)))
	V = cK
V:
	if V != 115 {
		goto c
	}
	aG = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = aG
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = e8
	aH = 4688349878990929920
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = aG
	cM = Fn10130(m, a+864, a+848)
	b = m.M
	if cM == 0 {
		goto c
	}
	e9 = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = fa
	Fn10157(m, a+2864, a+832, 433832, 5325576)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = aJ
	aK = 4680770533023809536
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = aK
	aL = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = aL
	aM = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = aM
	aN = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = aI
	Fn9121(m, a+3104, a+816, a+800, a+784)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	fb = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = fb
	fc = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = fd
	fe = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = fg
	Fn10157(m, a+2864, a+768, 268120, 5349768)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = aO
	fh = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = fh
	fi = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = fi
	Fn10157(m, a+3088, a+752, 622176, 5349840)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	fj = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = fk
	fl = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = fm
	fn = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = fn
	fo = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = fo
	fp = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = fq
	Fn5515(m, a+2864, l2, a+736, a+720, a+704, a+688)
	b = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	cS = *(*int32)(unsafe.Add(b, uint32(l5)+8))
	if cS == 0 {
		goto K
	}
	fr = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = fs
	ft = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = fu
	Fn9166(m, a+2864, a+672, 433832, a+656, 5349912, 1)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	fv = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = fv
	fw = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = fw
	d = f
	goto b
x:
	if p != 195 {
		goto W
	}
	cz = int32(*(*uint8)(unsafe.Add(b, uint32(h)+4)))
	S = cz
X:
	if S != 112 {
		goto c
	}
	ay = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = ay
	eF = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = eG
	az = 4693593930980130816
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = ay
	cB = Fn10130(m, a+640, a+624)
	b = m.M
	if cB == 0 {
		goto c
	}
	eH = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = eK
	Fn10157(m, a+2864, a+608, 622176, 5325360)
	b = m.M
	cC = m.ExcPending
	if cC != 0 {
		goto a
	}
	eL = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = eM
	if H == 6 {
		goto Y
	}
	cD = Fn10113(m, cb+7854, l2)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+3136)) = base.F64_convert_i32_u(cD)
Y:
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = j
	eN = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = eO
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = j
	eP = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = eS
	Fn507(m, a+3152, a+592, l2, a+576, a+560, a+544, a+528)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	cF = *(*int32)(unsafe.Add(b, uint32(o)+12))
	if cF == 0 {
		goto O
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = aB
	aC = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = aC
	aD = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aD
	Fn9303(m, a+2864, a+512, a+496, -378767545)
	b = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = eU
	T = 0
	U = Fn10106(m, T, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(e+U))) = T
	eV = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = eW
	Fn10157(m, a+3120, a+480, 127048, 5325432)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	bX = base.F64_convert_i32_u(U)
	*(*float64)(unsafe.Add(b, uint32(a)+2672)) = bX
	aE = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aE
	eX = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+2672))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = eZ
	Fn9212(m, a+2864, a+464, a+448)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2640)) = bX
	z = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = z
	aF = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aF
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = e1
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+2640))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = e4
	Fn9894(m, a+2864, a+432, a+416, a+400, a+384)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = e6
	d = f
	H = 6
	goto b
w:
	if p != 195 {
		goto Z
	}
	cq = int32(*(*uint8)(unsafe.Add(b, uint32(h)+4)))
	R = cq
aa:
	if R != 105 {
		goto c
	}
	as = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = as
	ep = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = eq
	at = 4693956494939389952
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = as
	cs = Fn10130(m, a+256, a+240)
	b = m.M
	if cs == 0 {
		goto c
	}
	er = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = er
	es = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = eu
	Fn10157(m, a+3184, a+224, 664648, 5325288)
	b = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ey
	Fn5776(m, a+3216, l2, a+208, a+192)
	b = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(b, uint32(a)+3224))
	if cv != 7 {
		goto ab
	}
	il = *(*float64)(unsafe.Add(b, uint32(a)+3216))
	if base.I32_trunc_sat_f64_u(il) == 0 {
		d = f
		goto b
	}
ab:
	cw = *(*int32)(unsafe.Add(b, uint32(o)+12))
	if cw == 0 {
		goto P
	}
	au = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = av
	aw = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = aw
	ax = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ax
	Fn9303(m, a+3168, a+176, a+160, -378767545)
	b = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	ez = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = eE
	Fn9870(m, a+3200, a+144, a+128, a+112)
	b = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	d = f
	goto b
Z:
	cr = int32(*(*uint16)(unsafe.Add(b, uint32(h)+4)))
	R = cr
	goto aa
W:
	cA = int32(*(*uint16)(unsafe.Add(b, uint32(h)+4)))
	S = cA
	goto X
U:
	cL = int32(*(*uint16)(unsafe.Add(b, uint32(h)+4)))
	V = cL
	goto V
Q:
	cV = int32(*(*uint16)(unsafe.Add(b, uint32(h)+4)))
	W = cV
	goto R
p:
	gc = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = gd
	Fn10157(m, a+2864, a+1872, 127048, 5365752)
	b = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = a6
	ge = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = ge
	aa = base.I32_wrap_i64(a6)
	if aa != 72 {
		goto ac
	}
	ip = *(*float64)(unsafe.Add(b, uint32(a)+3120))
	ab = base.I32_trunc_sat_f64_u(ip)
	G = e + ab
	de = *(*int32)(unsafe.Add(b, uint32(G)))
	if de == 0 {
		goto m
	}
	df = *(*int32)(unsafe.Add(b, uint32(G)+8))
	if df == 0 {
		goto m
	}
	dg = *(*int32)(unsafe.Add(b, uint32(G)+4))
	n = *(*int64)(unsafe.Add(b, uint32(e+dg)))
	if n == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(n) {
		goto ad
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = n
	goto e
ae:
	if base.I32_wrap_i64(J) != 1 {
		i = s
		goto d
	}
	if base.I32_trunc_sat_f64_u(b2) != 1 {
		i = s
		goto d
	}
	goto p
L:
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = f9
	ga = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = ga
	Fn9872(m, a+2864, a+1888)
	b = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = J
	gb = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = gb
	b2 = *(*float64)(unsafe.Add(b, uint32(a)+3120))
	if J != 1 {
		goto ae
	}
	b3 = b2
	goto M
ac:
	if aa&-129 != 67 {
		goto af
	}
	a7 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = a7
	a8 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = a8
	gf = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = gg
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = a8
	Fn9060(m, a+2864, a+1824, a+1808)
	b = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	gh = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = gh
	gi = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = gi
	i = a + 3088
	goto d
ad:
	if n&4398046511104 != 0 {
		ac = a + 2864
		*(*int64)(unsafe.Add(b, uint32(ac)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ac))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2864)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto e
af:
	a9 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = a9
	ba = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = ba
	gj = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = gj
	gk = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = gk
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = ba
	Fn9878(m, a+2864, a+1856, a+1840)
	b = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	gl = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = gm
	i = a + 3088
	goto d
y:
	gr = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = gr
	gs = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = gs
	Fn9072(m, a+2864, a+32)
	b = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto z
I:
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+3120)) = bU
	bs = int64(*(*uint8)(unsafe.Add(b, uint32(g)+uint32(_consts[4]))))
	it = *(*float64)(unsafe.Add(b, uint32(g)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(b, uint32(a)+3088)) = it
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = bs
	hb = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = hb
	Fn10157(m, a+2864, a+1520, 185720, 5366184)
	b = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	hc = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = hc
	hd = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = hd
	bt = int64(*(*uint8)(unsafe.Add(b, uint32(g)+uint32(_consts[4]))))
	iu = *(*float64)(unsafe.Add(b, uint32(g)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(b, uint32(a)+3024)) = iu
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+3040)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = bt
	he = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = he
	Fn10157(m, a+3008, a+1504, 183536, 5366256)
	b = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	hf = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = hf
	hg = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = hg
	Fn10157(m, a+2992, a+1488, 132312, 5366328)
	b = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	hh = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = hh
	hi = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = hi
	Fn10157(m, a+2864, a+1472, 111736, 5366400)
	b = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = bu
	Fn508(m, a+2960, a+1456)
	b = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	hj = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = hj
	hk = *(*int64)(unsafe.Add(b, uint32(a)+3016))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = hk
	hl = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = hl
	hm = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = hm
	hn = *(*int64)(unsafe.Add(b, uint32(a)+2960))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = hn
	ho = *(*int64)(unsafe.Add(b, uint32(a)+2968))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = ho
	Fn9870(m, a+2864, a+1440, a+1424, a+1408)
	b = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = bx
	hp = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = hp
	hq = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = hq
	hr = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = hr
	hs = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = hs
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = bw
	ht = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = ht
	hu = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = hu
	Fn9876(m, a+2864, a+1392, a+1376, a+1360, a+1344)
	b = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	hv = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = hv
	hw = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = hw
	t = Fn10049(m, E, 72)
	b = m.M
	u = e + t
	*(*int64)(unsafe.Add(b, uint32(u)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(u)+4)) = t + 16
	ad = 0
	*(*int32)(unsafe.Add(b, uint32(u))) = ad
	hx = *(*int64)(unsafe.Add(b, uint32(a)+2936))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = hx
	hy = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = hy
	Fn10109(m, t, ad, a+1328)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(u))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2496)) = base.F64_convert_i32_u(t)
	by = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = by
	hz = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = hz
	hA = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = hA
	hB = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = hB
	Fn9301(m, a+2864, a+1312, a+1296)
	b = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	hC = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = hC
	hD = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = hD
	d = f
	goto b
G:
	dQ = *(*int32)(unsafe.Add(b, uint32(o)+12))
	if dQ == 0 {
		goto ag
	}
	bN = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = bN
	bO = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = bO
	bP = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = bP
	bQ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = bQ
	Fn9303(m, a+2864, a+992, a+976, -378767545)
	b = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = bR
	bS = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = bR
	h2 = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = h2
	h3 = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = h3
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = h4
	h5 = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = h5
	Fn9870(m, a+2864, a+960, a+944, a+928)
	b = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	h6 = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = h6
	h7 = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = h7
	d = f
	goto b
H:
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = 4680794722279620608
	ag = 0
	ah = Fn10106(m, ag, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(e+ah))) = ag
	hS = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = hS
	hT = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = hT
	Fn10157(m, a+2864, a+1104, 127048, 5366616)
	b = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	b5 = base.F64_convert_i32_u(ah)
	*(*float64)(unsafe.Add(b, uint32(a)+2416)) = b5
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = bJ
	bK = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = bK
	bL = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = bJ
	hU = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = hU
	Fn9212(m, a+2864, a+1088, a+1072)
	b = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2384)) = b5
	C = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = C
	bM = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = bM
	hV = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = hV
	hW = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = hW
	hX = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = hX
	hY = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = hY
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = hZ
	Fn9894(m, a+2864, a+1056, a+1040, a+1024, a+1008)
	b = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	h0 = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = h0
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = h1
	d = f
	goto b
ag:
	v = Fn10049(m, E, 72)
	b = m.M
	w = e + v
	*(*int64)(unsafe.Add(b, uint32(w)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(w)+4)) = v + 16
	ai = 0
	*(*int32)(unsafe.Add(b, uint32(w))) = ai
	h8 = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = h8
	h9 = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = h9
	Fn10109(m, v, ai, a+912)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(w))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2352)) = base.F64_convert_i32_u(v)
	bT = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = bT
	ia = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = ia
	ib = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = ib
	ic = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = ic
	Fn9301(m, a+2864, a+896, a+880)
	b = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	id = *(*int64)(unsafe.Add(b, uint32(a)+2872))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = id
	ie = *(*int64)(unsafe.Add(b, uint32(a)+2864))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = ie
	d = f
	goto b
}
func Fn510(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var P, b, Q, R, g, i, f, S, h, d, T, U, V, n, W, X int32
	var Y, Z, aa, ab, o, ac, p, q, ad, ae, r, af, ag, ah, s, ai int32
	var t, u, aj, ak, al, am, an, ao, ap, aq, ar, as, v, at, au, av int32
	var aw, ax, ay, az, w, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO int32
	var c, x, aP, aQ, y, aR, aS, z, aT, aU, aV, aW, aX, aY, aZ, a0 int64
	var A, a1, a2, B, C, a3, a4, a5, a6, a7, j, a8, D, a9, ba, E int64
	var F, bb, bc, bd, e, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int64
	var bp, bq, br, bs, bt, G, bu, bv, H, bw, bx, by, bz, bA, bB, bC int64
	var bD, bE, bF, bG, bH, bI, bJ, bK, bL, k, bM, bN, bO, bP, bQ, bR int64
	var bS, bT, I, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int64
	var b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm int64
	var cn, co, J, K, L, cp, cq, cr, cs, ct, cu, l, cv, cw, cx, cy int64
	var cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO int64
	var cP, cQ, cR, cS, cT, N, O float64
	_ = am
	P = m.G0
	b = P - 3424
	m.G0 = b
	if 33030144 <= uint32(b+1376) {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Q-(b+1376)) < 131073 {
		goto f
	}
	Fn8678(m, b+1376)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
f:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = c
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	i = Fn10114(m, l2, 1)
	a = m.M
	f = g + i
	cP = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = cP
	x = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(x)
	if uint32(base.I32_wrap_i64(x)) < 3 {
		goto j
	}
	Fn10056(m, i)
	a = m.M
j:
	aP = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aQ
	Fn10157(m, b+1360, b+944, 139696, 5283888)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+1368))
	if h|128 != 195 {
		goto b
	}
	cQ = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	d = g + base.I32_trunc_sat_f64_u(cQ)
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	switch T + -6 {
	case 0:
		goto k
	default:
	case 4:
		goto l
	case 6:
		goto m
	case 7:
		goto n
	}
b:
	cg = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cj
	Fn10157(m, b+1328, b+48, 139696, 5287344)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	if ck&4294967167 != 67 {
		goto o
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cm
p:
	J = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = K
	L = 195
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = 4693599222379839488
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = 4681425292198150144
	Fn10143(m, b+1296, 3, b+960)
	a = m.M
	cp = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b))) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cs
	Fn504(m, b, b+16, b)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	m.G0 = b + 3424
	return
d:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cG
	Fn9870(m, b+1040, b+224, b+208, b+192)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cI
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aO == 0 {
		goto q
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cM
	Fn10004(m, l0, b+176, b+160)
	a = m.M
	goto c
g:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cA
	goto d
e:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = l
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = l
	Fn9106(m, b+1216, b+448, b+432, b+416)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	goto g
r:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cu
	goto c
s:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cf
	goto c
t:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cd
	goto c
h:
	ay = *(*int32)(unsafe.Add(a, _consts[2]))
	az = Fn10113(m, ay+7900, i)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(az)
	w = base.I32_wrap_i64(j)
	if w == 81 {
		goto u
	}
	if w != 72 {
		goto v
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g+r)+12))
	if aA == 0 {
		goto w
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bF
	Fn10157(m, b+1200, b+400, 97256, 5286984)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bL
	Fn9870(m, b+1216, b+384, b+368, b+352)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
x:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = bR
	goto d
l:
	if h != 195 {
		goto y
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	v = ar
z:
	if v != 73 {
		goto b
	}
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = G
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bv
	H = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = G
	at = Fn10130(m, b+928, b+912)
	a = m.M
	if at == 0 {
		goto b
	}
	bw = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bx
	Fn10157(m, b+1344, b+896, 183536, 5287272)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	by = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bz
	Fn5769(m, b+1328, av, b+880)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ax == 0 {
		goto s
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bD
	Fn10004(m, l0, b+864, b+848)
	a = m.M
	goto c
k:
	if h != 195 {
		goto A
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	s = ag
B:
	if s != 83 {
		goto b
	}
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = D
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ba
	E = 4693371692192366592
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = D
	ai = Fn10130(m, b+832, b+816)
	a = m.M
	if ai == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 37
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(t)
	u = g + t
	F = int64(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[4]))))
	cT = *(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = F
	bb = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bb
	Fn10157(m, b+1312, b+800, 188328, 5287128)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = bd
	Fn10157(m, b+1264, b+784, 594416, 5287200)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	am = Fn10113(m, al+7899, i)
	a = m.M
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = e
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = e
	be = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = e
	bg = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bj
	Fn510(m, b+1248, b+768, an, b+752, b+736, b+720, b+704)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bp
	Fn9870(m, b+1232, b+688, b+672, b+656)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq == 0 {
		goto t
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bt
	Fn10004(m, l0, b+640, b+624)
	a = m.M
	goto c
n:
	if h != 195 {
		goto C
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	o = aa
D:
	if o != 79 {
		goto b
	}
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = A
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a2
	B = 4681885987570188288
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = A
	ac = Fn10130(m, b+608, b+592)
	a = m.M
	if ac == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 37
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(p)
	q = g + p
	C = int64(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[4]))))
	cR = *(*float64)(unsafe.Add(a, uint32(q)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = C
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = a3
	Fn10157(m, b+1312, b+576, 186728, 5285112)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = a6
	a7 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a7
	Fn10157(m, b+1280, b+560, 130624, 5285184)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = j
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = a8
	if j == 0 {
		goto E
	}
	cS = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	r = base.I32_trunc_sat_f64_u(cS)
	if j != 7 {
		goto h
	}
	if r != 0 {
		goto h
	}
E:
	Fn10017(m, 42, 97192)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if h != 195 {
		goto F
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	n = U
G:
	if n != 65 {
		goto b
	}
	y = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = y
	aR = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aS
	z = 4681453329744658432
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	W = Fn10130(m, b+144, b+128)
	a = m.M
	if W == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	aT = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aW
	Fn4849(m, b+1344, X, b+112, b+96)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z == 0 {
		goto r
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a0
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto c
F:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	n = V
	goto G
C:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	o = ab
	goto D
A:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	s = ah
	goto B
y:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	v = as
	goto z
v:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = b5
	Fn10157(m, b+1168, b+288, 97256, 6284400)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cb
	Fn9870(m, b+1232, b+272, b+256, b+240)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	goto d
u:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bT
	Fn8778(m, b+1072, b+544)
	a = m.M
	I = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	if 1 < uint64(I+-1) {
		goto H
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	O = float64(0)
	if base.F64_gt(N, O)|base.F64_lt(N, O) == 1 {
		goto i
	}
	goto e
w:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = k
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = k
	Fn8733(m, b+1216, b+336, b+320, b+304)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	goto x
i:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bX
	Fn10157(m, b+1200, b+512, 97256, 5287056)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b3
	Fn9870(m, b+1216, b+496, b+480, b+464)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto g
H:
	if I == 0 {
		goto e
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bV
	aE = Fn10003(m, b+528)
	a = m.M
	if aE == 0 {
		goto e
	}
	goto i
o:
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = co
	Fn9072(m, b+1040, b+32)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	goto p
q:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cO
	goto c
}
func Fn1885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aS, b, aT, aU, aV, aW, d, h, O, A, e, P, aX, aY, Q, aZ int32
	var a0, B, a1, a2, a3, R, a4, q, a5, a6, a7, S, T, i, U, C int32
	var a8, a9, ba, V, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, W int32
	var o, bm, X, Y, Z, t, bn, bo, aa, bp, bq, br, bs, ab, bt, bu int32
	var bv, u, bw, ac, bx, by, bz, r, v, bA, f, ad, bB, bC, bD, bE int32
	var bF, bG, bH, bI int32
	var c, ae, bJ, bK, af, bL, bM, bN, bO, j, bP, D, ag, bQ, bR, E int64
	var bS, bT, F, k, ah, ai, bU, bV, l, aj, bW, bX, ak, bY, bZ, b0 int64
	var b1, al, b2, n, b3, G, am, b4, b5, H, b6, b7, b8, b9, ca, cb int64
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr int64
	var cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, an, ao, ap, aq, p int64
	var ar, as, cD, cE, cF, cG, cH, cI, cJ, I, at, au, cK, w, av, cL int64
	var cM, cN, cO, cP, aw, cQ, cR, cS, x, cT, cU, cV, cW, cX, cY, ax int64
	var cZ, c0, c1, c2, c3, c4, c5, y, c6, c7, c8, c9, da, db, ay, dc int64
	var dd, de, z, df, dg, dh, di, dj, dk, dl, dm, az, dn, do, dp, dq int64
	var aA, dr, ds, dt, du, dv, dw, dx, dy, aB, aC, aD, dz, J, aE, aF int64
	var dA, dB int64
	var aG, dC, dD, aH, dE, K, L, dF, aI, aJ, g, dG, aK, aL, dH, dI float64
	var dJ, aM, dK, N, dL, aN, aO, aP, dM, dN, dO, dP, dQ, s, dR, aQ float64
	var aR float64
	aS = m.G0
	b = aS - 3712
	m.G0 = b
	if 33030144 <= uint32(b+1664) {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(aT-(b+1664)) < 131073 {
		goto k
	}
	Fn8678(m, b+1664)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
k:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = c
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
	Fn9120(m, b+1648, 2)
	a = m.M
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = c
	aG = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = bK
	af = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1656)))
	if af == 72 {
		goto w
	}
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bM
	Fn9115(m, b+1632, b+968)
	a = m.M
	aV = m.ExcPending
	if aV != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bO
	Fn10116(m, b+952)
	a = m.M
w:
	aW = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	h = d + l1
	dC = *(*float64)(unsafe.Add(a, uint32(b)+1648))
	O = base.I32_trunc_sat_f64_u(dC)
	A = d + O
	e = aW
l:
	if af != 72 {
		goto x
	}
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if P <= e {
		goto d
	}
	if uint32(P) <= uint32(e) {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(aX) <= uint32(e) {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(A)+4))
	j = *(*int64)(unsafe.Add(a, uint32(d+aY+e<<3)))
	if j == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(j) {
		goto y
	}
	K = base.F64_reinterpret_i64(j)
	E = 1
m:
	q = e + 1
	g = K
	l = E
e:
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = g
	dG = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = l
	aj = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = aj
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bX
	Fn9886(m, b+1232, b+360, b+344)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	if 1 < uint64(ak+-1) {
		goto z
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	aL = float64(0)
	if base.F64_gt(aK, aL)|base.F64_lt(aK, aL) == 1 {
		goto n
	}
o:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	if cy&4294967167 != 67 {
		goto A
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cA
B:
	an = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = ao
	ap = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = 4695455404165955584
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = 4695455472885432320
	Fn10143(m, b+1568, 3, b+1168)
	a = m.M
	aq = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aq
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = p
	ar = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = p
	as = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cE
	Fn9118(m, b+1152, b+72, b+56, b+40, b+24)
	a = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cG
	Fn10015(m, b+8)
	a = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	if cH != 0 {
		goto C
	}
	dL = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	if base.I32_trunc_sat_f64_u(dL) == 0 {
		goto D
	}
C:
	Fn10117(m)
	a = m.M
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cJ
	Fn9116(m, b+1280, b+904)
	a = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
D:
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = base.F64_convert_i32_u(l1)
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	aN = base.F64_convert_i32_u(W)
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = aN
	I = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = I
	o = d + W
	aO = *(*float64)(unsafe.Add(a, uint32(o)+1608))
	at = int64(*(*uint8)(unsafe.Add(a, uint32(o)+1616)))
	aP = *(*float64)(unsafe.Add(a, uint32(o)+1592))
	au = int64(*(*uint8)(unsafe.Add(a, uint32(o)+1600)))
	dM = *(*float64)(unsafe.Add(a, uint32(o)+2120))
	cK = int64(*(*uint8)(unsafe.Add(a, uint32(o)+2128)))
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cK
	*(*float64)(unsafe.Add(a, uint32(b)+1616)) = dM
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = au
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = at
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = aO
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = at
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = aO
	Fn9120(m, b+1472, 2)
	a = m.M
	dN = *(*float64)(unsafe.Add(a, uint32(h)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = dN
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = w
	av = int64(*(*uint8)(unsafe.Add(a, uint32(h)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = av
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = w
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = av
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cP
	Fn9876(m, b+1440, b+888, b+872, b+856, b+840)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	X = 0
	Y = 2
	Z = Fn10106(m, X, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+Z))) = X
	Fn9120(m, b+1424, Y)
	a = m.M
	dO = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	t = d + base.I32_trunc_sat_f64_u(dO)
	bn = 72
	*(*uint8)(unsafe.Add(a, uint32(t)+16)) = uint8(bn)
	*(*float64)(unsafe.Add(a, uint32(t)+24)) = base.F64_convert_i32_u(Z)
	bo = 1
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(bo)
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[6])))
	if aa != 0 {
		goto E
	}
	bp = Fn10115(m, 839176)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(bp)
	aw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aw
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cS
	Fn9394(m, b+1280, b+824, 2536080, b+808)
	a = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
F:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = x
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = x
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cY
	Fn9876(m, b+1408, b+792, b+776, b+760, b+744)
	a = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	ab = d + bs
	dP = *(*float64)(unsafe.Add(a, uint32(ab)+uint32(_consts[7])))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = dP
	ax = int64(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[8]))))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ax
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cZ
	Fn10157(m, b+1376, b+728, 721384, 5837136)
	a = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c5
	Fn9870(m, b+1360, b+712, b+696, b+680)
	a = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = y
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = db
	Fn9876(m, b+1344, b+664, b+648, b+632, b+616)
	a = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	Fn9120(m, b+1328, 2)
	a = m.M
	dQ = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	u = d + base.I32_trunc_sat_f64_u(dQ)
	*(*uint8)(unsafe.Add(a, uint32(u)+16)) = uint8(ae)
	*(*float64)(unsafe.Add(a, uint32(u)+24)) = aG
	bw = 1
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(bw)
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9])))
	if ac != 0 {
		goto G
	}
	bx = Fn10115(m, 839200)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(bx)
	ay = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ay
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = de
	Fn9394(m, b+1280, b+600, 2536152, b+584)
	a = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
H:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = z
	df = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1608))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = z
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dk
	Fn9876(m, b+1280, b+568, b+552, b+536, b+520)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dm
	az = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	s = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	r = b + 992
	v = b + 504
	bA = m.G0
	f = bA - 48
	m.G0 = f
	ad = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if ad == 6 {
		goto I
	}
	if ad != 33 {
		goto J
	}
	dn = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = do
	Fn8721(m, f+32, f+16)
	a = m.M
	dp = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f))) = dq
	Fn8779(m, r, f)
	a = m.M
p:
	m.G0 = f + 48
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if 1 < uint64(aA+-1) {
		goto K
	}
	aQ = *(*float64)(unsafe.Add(a, uint32(b)+992))
	aR = float64(0)
	if base.F64_gt(aQ, aR)|base.F64_lt(aQ, aR) == 1 {
		goto q
	}
r:
	Fn10017(m, 42, 243456)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bT
	Fn9207(m, b+1280, b+936)
	a = m.M
	a0 = m.ExcPending
	if a0 != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	L = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	dF = *(*float64)(unsafe.Add(a, uint32(b)+1632))
	B = d + base.I32_trunc_sat_f64_u(dF)
	a1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(a1) < 3 {
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(a2) <= 2 {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	k = *(*int64)(unsafe.Add(a, uint32(d+a3)+16))
	if k == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(k) {
		goto L
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = k
g:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	if 1 < uint64(ai+-1) {
		goto M
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	aJ = float64(0)
	if base.F64_gt(aI, aJ)|base.F64_lt(aI, aJ) != 1 {
		q = e
		g = L
		l = F
		goto e
	}
	goto d
b:
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(O)
	ag = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ag
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bQ
	Fn9424(m, b+1280, b+376, e)
	a = m.M
	aZ = m.ExcPending
	if aZ != 0 {
		goto a
	}
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	dE = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	K = dE
	E = bR
	goto m
y:
	if j&4398046511104 == 0 {
		goto N
	}
	Q = b + 1280
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(Q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	dD = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	aH = dD
	D = bP
O:
	if base.I32_wrap_i64(D) != 0 {
		K = aH
		E = D
		goto m
	}
	goto b
N:
	aH = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	D = int64(uint64(j)>>43) & 255
	goto O
f:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ah
	goto g
L:
	if k&4398046511104 != 0 {
		R = b + 1248
		*(*int64)(unsafe.Add(a, uint32(R)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(R))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto g
M:
	if ai == 0 {
		q = e
		g = L
		l = F
		goto e
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bV
	a4 = Fn10003(m, b+920)
	a = m.M
	if a4 != 0 {
		goto d
	}
	q = e
	g = L
	l = F
	goto e
n:
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = b1
	dH = *(*float64)(unsafe.Add(a, uint32(h)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = aG
	al = int64(*(*uint8)(unsafe.Add(a, uint32(h)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = al
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b2
	Fn10157(m, b+1520, b+312, 677592, 5837064)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+1528))
	if S != 72 {
		goto P
	}
	if l != 1 {
		goto h
	}
	if base.F64_gt(g, float64(-1)) == 0 {
		goto s
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto s
	}
	i = base.I32_trunc_sat_f64_u(g)
Q:
	if 2147483646 < uint32(i) {
		goto t
	}
	if base.F64_ne(g, base.F64_convert_i32_u(i)) != 0 {
		goto t
	}
	dI = *(*float64)(unsafe.Add(a, uint32(b)+1520))
	U = base.I32_trunc_sat_f64_u(dI)
	C = d + U
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(a8) <= uint32(i) {
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(a9) <= uint32(i) {
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(C)+4))
	n = *(*int64)(unsafe.Add(a, uint32(d+ba+i<<3)))
	if n == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(n) {
		goto R
	}
	N = base.F64_reinterpret_i64(n)
	H = 1
u:
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = H
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = N
i:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+1576))
	if bf != 1 {
		goto S
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cr
	Fn9292(m, b+1280, b+136, b+120, b+104)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	e = q
	goto l
z:
	if ak == 0 {
		goto o
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bZ
	a6 = Fn10003(m, b+328)
	a = m.M
	if a6 == 0 {
		goto o
	}
	goto n
h:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cj
	Fn9878(m, b+1280, b+264, b+248)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = cl
	goto i
P:
	if S&-129 != 67 {
		goto h
	}
	if l != 1 {
		goto h
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cd
	Fn9060(m, b+1280, b+296, b+280)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = cf
	goto i
s:
	if base.F64_gt(g, float64(0)) != 0 {
		goto T
	}
	T = 0
U:
	i = T
	goto Q
T:
	T = -1
	goto U
t:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b9
	Fn9878(m, b+1504, b+232, b+216)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	goto i
c:
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(U)
	am = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = am
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b4
	Fn9424(m, b+1280, b+200, i)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	dK = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	N = dK
	H = b5
	goto u
R:
	if n&4398046511104 == 0 {
		goto V
	}
	V = b + 1280
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	dJ = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	aM = dJ
	G = b3
W:
	if base.I32_wrap_i64(G) != 0 {
		N = aM
		H = G
		goto u
	}
	goto c
V:
	aM = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	G = int64(uint64(n)>>43) & 255
	goto W
S:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cx
	Fn9292(m, b+1280, b+184, b+168, b+152)
	a = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	e = q
	goto l
A:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cC
	Fn9072(m, b+1280, b+88)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	goto B
E:
	*(*uint16)(unsafe.Add(a, uint32(t)+6)) = uint16(aa)
	goto F
G:
	*(*uint16)(unsafe.Add(a, uint32(u)+6)) = uint16(ac)
	goto H
I:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	bB = *(*int32)(unsafe.Add(a, _consts[1]))
	dR = *(*float64)(unsafe.Add(a, uint32(v)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB+base.I32_trunc_sat_f64_u(dR))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+uint32(_consts[10]))))
	*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_convert_i32_u(int32(uint32(bD)>>4) & 1)
	goto p
J:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(r))) = 0
	goto p
q:
	Fn9120(m, b+1312, 4)
	a = m.M
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = du
	Fn10157(m, b+1296, b+472, 376, 5837208)
	a = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dy
	Fn9306(m, b+1280, b+456, b+440)
	a = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	aB = az + -1
	if 3 < uint64(aB) {
		goto j
	}
	switch base.I32_wrap_i64(aB) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto X
	}
	aC = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(aC) {
		goto Y
	}
	aD = aC
Z:
	J = aD
v:
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = J
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aF
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = aF
	Fn9895(m, l0, b+424, b+408, b+392, 1, b+984)
	a = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	m.G0 = b + 3712
	return
K:
	if aA == 0 {
		goto r
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ds
	bE = Fn10003(m, b+488)
	a = m.M
	if bE == 0 {
		goto r
	}
	goto q
j:
	J = az<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
	goto v
X:
	if base.F64_ge(s, float64(0)) == 0 {
		goto aa
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto j
	}
aa:
	dz = Fn9997(m, s)
	a = m.M
	J = dz
	goto v
Y:
	aD = 9221120237041090560
	goto Z
}
func Fn2552(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var cH, b, cI, cJ, c, aJ, f, g, cK, d, aK, cL, cM, cN, cO, cP int32
	var cQ, aL, cR, cS, cT, h, cU, i, aj, cV, aM, aN, aO, cW, cX, aP int32
	var j, cY, k, ak, cZ, aQ, aR, aS, c0, c1, aT, l, c2, n, al, c3 int32
	var aU, aV, aW, c4, c5, aX, o, c6, p, am, c7, aY, aZ, a0, c8, c9 int32
	var a1, q, da, r, an, db, a2, a3, a4, dc, dd, a5, s, de, t, ao int32
	var df, a6, a7, a8, dg, dh, a9, u, di, v, ap, dj, ba, bb, bc, dk int32
	var dl, dm, bd, w, dn, x, aq, do, be, bf, bg, dp, dq, bh, y, dr int32
	var z, ar, ds, bi, bj, bk, dt, du, dv, bl, A, dw, B, as, dx, bm int32
	var bn, bo, dy, dz, bp, C, dA, D, at, dB, bq, br, bs, dC, dD, bt int32
	var E, dE, F, au, dF, bu, bv, bw, dG, dH, bx, G, dI, H, av, dJ int32
	var by, bz, bA, dK, dL, dM, bB, I, dN, J, aw, dO, bC, bD, bE, dP int32
	var dQ, bF, K, dR, L, ax, dS, bG, bH, bI, dT, dU, dV, bJ, N, dW int32
	var O, ay, dX, bK, bL, bM, dY, dZ, bN, P, d0, Q, az, d1, bO, bP int32
	var bQ, d2, d3, bR, R, d4, S, aA, d5, bS, bT, bU, d6, d7, bV, T int32
	var d8, U, aB, d9, bW, bX, bY, ea, eb, bZ, V, ec, W, aC, ed, b0 int32
	var b1, b2, ee, ef, b3, X, eg, Y, aD, eh, b4, b5, b6, ei, ej, b7 int32
	var Z, ek, aa, aE, el, b8, b9, ca, em, en, cb, ab, eo, ac, aF, ep int32
	var cc, cd, ce, eq, er, es, cf, ad, et, ae, aG, eu, cg, ch, ci, ev int32
	var ew, cj, af, ex, ag, aH, ey, ck, cl, cm, ez, eA, cn, ah, eB, ai int32
	var aI, eC, co, cp, cq, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN int32
	var eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3 int32
	var e4, e5 int32
	var e, cr, e6, e7, e8, e9, fa, cs, fb, fc, fd, fe, ff, fg, fh, fi int64
	var ct, cu, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw int64
	var fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM int64
	var fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2 int64
	var f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi int64
	var gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz int64
	var gA, gB, gC, gD, gE, gF, gG, gH, gI, cv, cw, gJ, gK, gL, gM, gN int64
	var gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3 int64
	var g4, g5, g6, g7, g8, cx, cy, g9, ha, hb, hc, hd, he, hf, hg, hh int64
	var hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx int64
	var hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN int64
	var hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, cz, cA, hZ, h0, h1 int64
	var h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii int64
	var ij, ik, il, im, in, io, ip, cB, cC, iq, ir, is, it, iu, iv, iw int64
	var ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM int64
	var iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2 int64
	var i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ji int64
	var jj, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw, jx, jy int64
	var jz, jA, jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO int64
	var jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4 int64
	var j5, cD, cE, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki int64
	var kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky int64
	var kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO int64
	var kP, kQ, cF, cG, kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2 float64
	var k3, k4, k5, k6, k7, k8, k9, la, lb, lc, ld, le, lf, lg, lh, li float64
	var lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly float64
	var lz, lA, lB, lC, lD, lE, lF, lG float64
	cH = m.G0
	b = cH - 3616
	m.G0 = b
	if 33030144 <= uint32(b+1568) {
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cI-(b+1568)) < 131073 {
		goto b
	}
	Fn8678(m, b+1568)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = e
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	aJ = c + l1
	cr = int64(*(*uint8)(unsafe.Add(a, uint32(aJ)+16)))
	kP = *(*float64)(unsafe.Add(a, uint32(aJ)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = kP
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = cr
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = e6
	f = b + 1504
	g = b + 1464
	cK = m.G0
	d = cK - 48
	m.G0 = d
	aK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aK == 6 {
		goto G
	}
	if aK != 33 {
		goto H
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = e8
	Fn8721(m, d+32, d+16)
	a = m.M
	e9 = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d))) = fa
	Fn8779(m, f, d)
	a = m.M
c:
	m.G0 = d + 48
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	if 1 < uint64(cs+-1) {
		goto I
	}
	cF = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	cG = float64(0)
	if base.F64_gt(cF, cG)|base.F64_lt(cF, cG) == 1 {
		goto d
	}
e:
	Fn10017(m, 42, 243456)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
G:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	cL = *(*int32)(unsafe.Add(a, _consts[1]))
	kQ = *(*float64)(unsafe.Add(a, uint32(g)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL+base.I32_trunc_sat_f64_u(kQ))))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+uint32(_consts[10]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(cN)>>4) & 1)
	goto c
H:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto c
d:
	Fn9120(m, b+1536, 32)
	a = m.M
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = fe
	Fn10157(m, b+1520, b+1432, 376, 3001560)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fi
	Fn9306(m, b+1488, b+1416, b+1400)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = -2251799813685248
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = cu
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fk
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = cu
	aL = 0
	Fn9895(m, l0, b+1384, b+1368, b+1352, aL, b+1480)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	fl = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	cS = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cS != 9 {
		goto J
	}
	fm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fn
	Fn8798(m, b+1552, b+1320)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
K:
	if fl == 0 {
		goto L
	}
	fu = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = fx
	Fn9166(m, b+1488, b+1304, 46304, b+1288, 3001704, 1)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fz
	aP = 0
	kT = *(*float64)(unsafe.Add(a, uint32(l2)))
	fA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fA == 7 {
		goto M
	}
	j = aP
N:
	if j == 0 {
		k = aP
		goto O
	}
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	k = cY
O:
	fB = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	if k == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+k<<2&28)+uint32(_consts[11])))
	if int32(uint32(ak)>>16) != k {
		goto f
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	aQ = c + cZ
	aR = ak & 65535
	aS = aR << 3
	fC = int64(*(*uint8)(unsafe.Add(a, uint32(aQ+aR+aS&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fC
	kU = *(*float64)(unsafe.Add(a, uint32(aQ+aS+ak&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = kU
P:
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fG
	if fB == 0 {
		goto Q
	}
	fH = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = fK
	Fn9166(m, b+1488, b+1256, 262312, b+1240, 3001848, 1)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fM
	aT = 0
	kV = *(*float64)(unsafe.Add(a, uint32(l2)))
	fN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fN == 7 {
		goto R
	}
	l = aT
S:
	if l == 0 {
		n = aT
		goto T
	}
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = c2
T:
	fO = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	if n == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[12])))
	if int32(uint32(al)>>16) != n {
		goto g
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	aU = c + c3
	aV = al & 65535
	aW = aV << 3
	fP = int64(*(*uint8)(unsafe.Add(a, uint32(aU+aV+aW&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fP
	kW = *(*float64)(unsafe.Add(a, uint32(aU+aW+al&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = kW
U:
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fT
	if fO == 0 {
		goto V
	}
	fU = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fX
	Fn9166(m, b+1488, b+1208, 125896, b+1192, 3001992, 1)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fZ
	aX = 0
	kX = *(*float64)(unsafe.Add(a, uint32(l2)))
	f0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if f0 == 7 {
		goto W
	}
	o = aX
X:
	if o == 0 {
		p = aX
		goto Y
	}
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = c6
Y:
	f1 = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	if p == 0 {
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[13])))
	if int32(uint32(am)>>16) != p {
		goto h
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	aY = c + c7
	aZ = am & 65535
	a0 = aZ << 3
	f2 = int64(*(*uint8)(unsafe.Add(a, uint32(aY+aZ+a0&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = f2
	kY = *(*float64)(unsafe.Add(a, uint32(aY+a0+am&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = kY
Z:
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = f6
	if f1 == 0 {
		goto aa
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ga
	Fn9166(m, b+1488, b+1160, 125880, b+1144, 3002136, 1)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	gb = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = gc
	a1 = 0
	kZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	gd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gd == 7 {
		goto ab
	}
	q = a1
ac:
	if q == 0 {
		r = a1
		goto ad
	}
	da = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = da
ad:
	ge = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	if r == 0 {
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[14])))
	if int32(uint32(an)>>16) != r {
		goto i
	}
	db = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	a2 = c + db
	a3 = an & 65535
	a4 = a3 << 3
	gf = int64(*(*uint8)(unsafe.Add(a, uint32(a2+a3+a4&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = gf
	k0 = *(*float64)(unsafe.Add(a, uint32(a2+a4+an&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = k0
ae:
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gj
	if ge == 0 {
		goto af
	}
	gk = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = gn
	Fn9166(m, b+1488, b+1112, 262944, b+1096, 3002280, 1)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = gq
	a5 = 0
	k1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	gr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gr == 7 {
		goto ag
	}
	s = a5
ah:
	if s == 0 {
		t = a5
		goto ai
	}
	de = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = de
ai:
	gs = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	if t == 0 {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[15])))
	if int32(uint32(ao)>>16) != t {
		goto j
	}
	df = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	a6 = c + df
	a7 = ao & 65535
	a8 = a7 << 3
	gt = int64(*(*uint8)(unsafe.Add(a, uint32(a6+a7+a8&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = gt
	k2 = *(*float64)(unsafe.Add(a, uint32(a6+a8+ao&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = k2
aj:
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gx
	if gs == 0 {
		goto ak
	}
	gy = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = gB
	Fn9166(m, b+1488, b+1064, 262960, b+1048, 3002424, 1)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = gD
	a9 = 0
	k3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	gE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gE == 7 {
		goto al
	}
	u = a9
am:
	if u == 0 {
		v = a9
		goto an
	}
	di = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = di
an:
	gF = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	if v == 0 {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[16])))
	if int32(uint32(ap)>>16) != v {
		goto k
	}
	dj = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	ba = c + dj
	bb = ap & 65535
	bc = bb << 3
	gG = int64(*(*uint8)(unsafe.Add(a, uint32(ba+bb+bc&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = gG
	k4 = *(*float64)(unsafe.Add(a, uint32(ba+bc+ap&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = k4
ao:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cv
	Fn9880(m, b+1488, b+1016)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = gK
	if gF == 0 {
		goto ap
	}
	gL = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gO
	Fn9166(m, b+1488, b+1000, 262976, b+984, 3002568, 1)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = gQ
	bd = 0
	k5 = *(*float64)(unsafe.Add(a, uint32(l2)))
	gR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gR == 7 {
		goto aq
	}
	w = bd
ar:
	if w == 0 {
		x = bd
		goto as
	}
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = dn
as:
	gS = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	if x == 0 {
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[17])))
	if int32(uint32(aq)>>16) != x {
		goto l
	}
	do = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	be = c + do
	bf = aq & 65535
	bg = bf << 3
	gT = int64(*(*uint8)(unsafe.Add(a, uint32(be+bf+bg&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = gT
	k6 = *(*float64)(unsafe.Add(a, uint32(be+bg+aq&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = k6
at:
	gW = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = gX
	if gS == 0 {
		goto au
	}
	gY = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = g1
	Fn9166(m, b+1488, b+952, 262992, b+936, 3002712, 1)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = g3
	bh = 0
	k7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	g4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if g4 == 7 {
		goto av
	}
	y = bh
aw:
	if y == 0 {
		z = bh
		goto ax
	}
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = dr
ax:
	g5 = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	if z == 0 {
		goto m
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+z<<2&28)+uint32(_consts[18])))
	if int32(uint32(ar)>>16) != z {
		goto m
	}
	ds = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	bi = c + ds
	bj = ar & 65535
	bk = bj << 3
	g6 = int64(*(*uint8)(unsafe.Add(a, uint32(bi+bj+bk&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = g6
	k8 = *(*float64)(unsafe.Add(a, uint32(bi+bk+ar&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = k8
ay:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cx
	Fn9880(m, b+1488, b+904)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ha
	if g5 == 0 {
		goto az
	}
	hb = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = he
	Fn9166(m, b+1488, b+888, 263016, b+872, 3002856, 1)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	hf = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = hg
	bl = 0
	k9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	hh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hh == 7 {
		goto aA
	}
	A = bl
aB:
	if A == 0 {
		B = bl
		goto aC
	}
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = dw
aC:
	hi = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	if B == 0 {
		goto n
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+B<<2&28)+uint32(_consts[19])))
	if int32(uint32(as)>>16) != B {
		goto n
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	bm = c + dx
	bn = as & 65535
	bo = bn << 3
	hj = int64(*(*uint8)(unsafe.Add(a, uint32(bm+bn+bo&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = hj
	la = *(*float64)(unsafe.Add(a, uint32(bm+bo+as&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = la
aD:
	hm = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = hn
	if hi == 0 {
		goto aE
	}
	ho = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hr
	Fn9166(m, b+1488, b+840, 263048, b+824, 3003000, 1)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	hs = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ht
	bp = 0
	lb = *(*float64)(unsafe.Add(a, uint32(l2)))
	hu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hu == 7 {
		goto aF
	}
	C = bp
aG:
	if C == 0 {
		D = bp
		goto aH
	}
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(c+C)+6)))
	D = dA
aH:
	hv = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	if D == 0 {
		goto o
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[20])))
	if int32(uint32(at)>>16) != D {
		goto o
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c+C)+12))
	bq = c + dB
	br = at & 65535
	bs = br << 3
	hw = int64(*(*uint8)(unsafe.Add(a, uint32(bq+br+bs&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = hw
	lc = *(*float64)(unsafe.Add(a, uint32(bq+bs+at&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = lc
aI:
	hz = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = hA
	if hv == 0 {
		goto aJ
	}
	hB = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hE
	Fn9166(m, b+1488, b+792, 263112, b+776, 3003144, 1)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	hF = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = hG
	bt = 0
	ld = *(*float64)(unsafe.Add(a, uint32(l2)))
	hH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hH == 7 {
		goto aK
	}
	E = bt
aL:
	if E == 0 {
		F = bt
		goto aM
	}
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(c+E)+6)))
	F = dE
aM:
	hI = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	if F == 0 {
		goto p
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+F<<2&28)+uint32(_consts[21])))
	if int32(uint32(au)>>16) != F {
		goto p
	}
	dF = *(*int32)(unsafe.Add(a, uint32(c+E)+12))
	bu = c + dF
	bv = au & 65535
	bw = bv << 3
	hJ = int64(*(*uint8)(unsafe.Add(a, uint32(bu+bv+bw&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = hJ
	le = *(*float64)(unsafe.Add(a, uint32(bu+bw+au&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = le
aN:
	hM = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = hN
	if hI == 0 {
		goto aO
	}
	hO = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = hR
	Fn9166(m, b+1488, b+744, 263088, b+728, 3003288, 1)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	hS = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = hT
	bx = 0
	lf = *(*float64)(unsafe.Add(a, uint32(l2)))
	hU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hU == 7 {
		goto aP
	}
	G = bx
aQ:
	if G == 0 {
		H = bx
		goto aR
	}
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(c+G)+6)))
	H = dI
aR:
	hV = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	if H == 0 {
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+H<<2&28)+uint32(_consts[22])))
	if int32(uint32(av)>>16) != H {
		goto q
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(c+G)+12))
	by = c + dJ
	bz = av & 65535
	bA = bz << 3
	hW = int64(*(*uint8)(unsafe.Add(a, uint32(by+bz+bA&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = hW
	lg = *(*float64)(unsafe.Add(a, uint32(by+bA+av&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = lg
aS:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cz
	Fn9880(m, b+1488, b+696)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = h0
	if hV == 0 {
		goto aT
	}
	h1 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = h4
	Fn9166(m, b+1488, b+680, 263216, b+664, 3003432, 1)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = h6
	bB = 0
	lh = *(*float64)(unsafe.Add(a, uint32(l2)))
	h7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if h7 == 7 {
		goto aU
	}
	I = bB
aV:
	if I == 0 {
		J = bB
		goto aW
	}
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(c+I)+6)))
	J = dN
aW:
	h8 = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	if J == 0 {
		goto r
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+J<<2&28)+uint32(_consts[23])))
	if int32(uint32(aw)>>16) != J {
		goto r
	}
	dO = *(*int32)(unsafe.Add(a, uint32(c+I)+12))
	bC = c + dO
	bD = aw & 65535
	bE = bD << 3
	h9 = int64(*(*uint8)(unsafe.Add(a, uint32(bC+bD+bE&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = h9
	li = *(*float64)(unsafe.Add(a, uint32(bC+bE+aw&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = li
aX:
	ic = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = id
	if h8 == 0 {
		goto aY
	}
	ie = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ii
	Fn9166(m, b+1488, b+632, 262416, b+616, 3003576, 1)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	ij = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ik
	bF = 0
	lj = *(*float64)(unsafe.Add(a, uint32(l2)))
	il = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if il == 7 {
		goto aZ
	}
	K = bF
a0:
	if K == 0 {
		L = bF
		goto a1
	}
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(c+K)+6)))
	L = dR
a1:
	im = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	if L == 0 {
		goto s
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c+L<<2&28)+uint32(_consts[24])))
	if int32(uint32(ax)>>16) != L {
		goto s
	}
	dS = *(*int32)(unsafe.Add(a, uint32(c+K)+12))
	bG = c + dS
	bH = ax & 65535
	bI = bH << 3
	in = int64(*(*uint8)(unsafe.Add(a, uint32(bG+bH+bI&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = in
	lk = *(*float64)(unsafe.Add(a, uint32(bG+bI+ax&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = lk
a2:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cB
	Fn9880(m, b+1488, b+584)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	iq = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ir
	if im == 0 {
		goto a3
	}
	is = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = is
	it = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = iv
	Fn9166(m, b+1488, b+568, 262456, b+552, 3003720, 1)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	iw = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = ix
	bJ = 0
	ll = *(*float64)(unsafe.Add(a, uint32(l2)))
	iy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iy == 7 {
		goto a4
	}
	N = bJ
a5:
	if N == 0 {
		O = bJ
		goto a6
	}
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(c+N)+6)))
	O = dW
a6:
	iz = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	if O == 0 {
		goto t
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+O<<2&28)+uint32(_consts[25])))
	if int32(uint32(ay)>>16) != O {
		goto t
	}
	dX = *(*int32)(unsafe.Add(a, uint32(c+N)+12))
	bK = c + dX
	bL = ay & 65535
	bM = bL << 3
	iA = int64(*(*uint8)(unsafe.Add(a, uint32(bK+bL+bM&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = iA
	lm = *(*float64)(unsafe.Add(a, uint32(bK+bM+ay&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = lm
a7:
	iD = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = iE
	if iz == 0 {
		goto a8
	}
	iF = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = iI
	Fn9166(m, b+1488, b+520, 125312, b+504, 3003864, 1)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = iK
	bN = 0
	ln = *(*float64)(unsafe.Add(a, uint32(l2)))
	iL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iL == 7 {
		goto a9
	}
	P = bN
ba:
	if P == 0 {
		Q = bN
		goto bb
	}
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+P)+6)))
	Q = d0
bb:
	iM = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	if Q == 0 {
		goto u
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+Q<<2&28)+uint32(_consts[26])))
	if int32(uint32(az)>>16) != Q {
		goto u
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(c+P)+12))
	bO = c + d1
	bP = az & 65535
	bQ = bP << 3
	iN = int64(*(*uint8)(unsafe.Add(a, uint32(bO+bP+bQ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = iN
	lo = *(*float64)(unsafe.Add(a, uint32(bO+bQ+az&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = lo
bc:
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = iR
	if iM == 0 {
		goto bd
	}
	iS = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = iV
	Fn9166(m, b+1488, b+472, 97528, b+456, 3004008, 1)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	iW = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = iX
	bR = 0
	lp = *(*float64)(unsafe.Add(a, uint32(l2)))
	iY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iY == 7 {
		goto be
	}
	R = bR
bf:
	if R == 0 {
		S = bR
		goto bg
	}
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+R)+6)))
	S = d4
bg:
	iZ = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	if S == 0 {
		goto v
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+S<<2&28)+uint32(_consts[27])))
	if int32(uint32(aA)>>16) != S {
		goto v
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(c+R)+12))
	bS = c + d5
	bT = aA & 65535
	bU = bT << 3
	i0 = int64(*(*uint8)(unsafe.Add(a, uint32(bS+bT+bU&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = i0
	lq = *(*float64)(unsafe.Add(a, uint32(bS+bU+aA&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = lq
bh:
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = i4
	if iZ == 0 {
		goto bi
	}
	i5 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = i8
	Fn9166(m, b+1488, b+424, 3152, b+408, 3004152, 1)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = ja
	bV = 0
	lr = *(*float64)(unsafe.Add(a, uint32(l2)))
	jb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jb == 7 {
		goto bj
	}
	T = bV
bk:
	if T == 0 {
		U = bV
		goto bl
	}
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(c+T)+6)))
	U = d8
bl:
	jc = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	if U == 0 {
		goto w
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+U<<2&28)+uint32(_consts[28])))
	if int32(uint32(aB)>>16) != U {
		goto w
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(c+T)+12))
	bW = c + d9
	bX = aB & 65535
	bY = bX << 3
	jd = int64(*(*uint8)(unsafe.Add(a, uint32(bW+bX+bY&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = jd
	ls = *(*float64)(unsafe.Add(a, uint32(bW+bY+aB&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = ls
bm:
	jg = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = jh
	if jc == 0 {
		goto bn
	}
	ji = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = jl
	Fn9166(m, b+1488, b+376, 128016, b+360, 3004296, 1)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	jm = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = jn
	bZ = 0
	lt = *(*float64)(unsafe.Add(a, uint32(l2)))
	jo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jo == 7 {
		goto bo
	}
	V = bZ
bp:
	if V == 0 {
		W = bZ
		goto bq
	}
	ec = int32(*(*uint16)(unsafe.Add(a, uint32(c+V)+6)))
	W = ec
bq:
	jp = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	if W == 0 {
		goto x
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+W<<2&28)+uint32(_consts[29])))
	if int32(uint32(aC)>>16) != W {
		goto x
	}
	ed = *(*int32)(unsafe.Add(a, uint32(c+V)+12))
	b0 = c + ed
	b1 = aC & 65535
	b2 = b1 << 3
	jq = int64(*(*uint8)(unsafe.Add(a, uint32(b0+b1+b2&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = jq
	lu = *(*float64)(unsafe.Add(a, uint32(b0+b2+aC&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = lu
br:
	jt = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ju
	if jp == 0 {
		goto bs
	}
	jv = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = jy
	Fn9166(m, b+1488, b+328, 128040, b+312, 3004440, 1)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	jz = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = jA
	b3 = 0
	lv = *(*float64)(unsafe.Add(a, uint32(l2)))
	jB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jB == 7 {
		goto bt
	}
	X = b3
bu:
	if X == 0 {
		Y = b3
		goto bv
	}
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(c+X)+6)))
	Y = eg
bv:
	jC = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	if Y == 0 {
		goto y
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+Y<<2&28)+uint32(_consts[30])))
	if int32(uint32(aD)>>16) != Y {
		goto y
	}
	eh = *(*int32)(unsafe.Add(a, uint32(c+X)+12))
	b4 = c + eh
	b5 = aD & 65535
	b6 = b5 << 3
	jD = int64(*(*uint8)(unsafe.Add(a, uint32(b4+b5+b6&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = jD
	lw = *(*float64)(unsafe.Add(a, uint32(b4+b6+aD&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = lw
bw:
	jG = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = jG
	jH = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = jH
	if jC == 0 {
		goto bx
	}
	jI = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = jL
	Fn9166(m, b+1488, b+280, 245768, b+264, 3004584, 1)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	jM = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = jN
	b7 = 0
	lx = *(*float64)(unsafe.Add(a, uint32(l2)))
	jO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if jO == 7 {
		goto by
	}
	Z = b7
bz:
	if Z == 0 {
		aa = b7
		goto bA
	}
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(c+Z)+6)))
	aa = ek
bA:
	jP = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	if aa == 0 {
		goto z
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+aa<<2&28)+uint32(_consts[31])))
	if int32(uint32(aE)>>16) != aa {
		goto z
	}
	el = *(*int32)(unsafe.Add(a, uint32(c+Z)+12))
	b8 = c + el
	b9 = aE & 65535
	ca = b9 << 3
	jQ = int64(*(*uint8)(unsafe.Add(a, uint32(b8+b9+ca&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = jQ
	ly = *(*float64)(unsafe.Add(a, uint32(b8+ca+aE&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = ly
bB:
	jT = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = jT
	jU = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = jU
	if jP == 0 {
		goto bC
	}
	jV = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = jY
	Fn9166(m, b+1488, b+232, 245552, b+216, 3004728, 1)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = jZ
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = j0
	cb = 0
	lz = *(*float64)(unsafe.Add(a, uint32(l2)))
	j1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if j1 == 7 {
		goto bD
	}
	ab = cb
bE:
	if ab == 0 {
		ac = cb
		goto bF
	}
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(c+ab)+6)))
	ac = eo
bF:
	j2 = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	if ac == 0 {
		goto A
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+ac<<2&28)+uint32(_consts[32])))
	if int32(uint32(aF)>>16) != ac {
		goto A
	}
	ep = *(*int32)(unsafe.Add(a, uint32(c+ab)+12))
	cc = c + ep
	cd = aF & 65535
	ce = cd << 3
	j3 = int64(*(*uint8)(unsafe.Add(a, uint32(cc+cd+ce&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = j3
	lA = *(*float64)(unsafe.Add(a, uint32(cc+ce+aF&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = lA
bG:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cD
	Fn9880(m, b+1488, b+184)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = j7
	if j2 == 0 {
		goto bH
	}
	j8 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = kb
	Fn9166(m, b+1488, b+168, 263232, b+152, 3004872, 1)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	kc = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = kd
	cf = 0
	lB = *(*float64)(unsafe.Add(a, uint32(l2)))
	ke = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ke == 7 {
		goto bI
	}
	ad = cf
bJ:
	if ad == 0 {
		ae = cf
		goto bK
	}
	et = int32(*(*uint16)(unsafe.Add(a, uint32(c+ad)+6)))
	ae = et
bK:
	kf = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	if ae == 0 {
		goto B
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+ae<<2&28)+uint32(_consts[33])))
	if int32(uint32(aG)>>16) != ae {
		goto B
	}
	eu = *(*int32)(unsafe.Add(a, uint32(c+ad)+12))
	cg = c + eu
	ch = aG & 65535
	ci = ch << 3
	kg = int64(*(*uint8)(unsafe.Add(a, uint32(cg+ch+ci&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = kg
	lC = *(*float64)(unsafe.Add(a, uint32(cg+ci+aG&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = lC
bL:
	kj = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = kk
	if kf == 0 {
		goto bM
	}
	kl = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ko
	Fn9166(m, b+1488, b+120, 263248, b+104, 3005016, 1)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	kp = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = kq
	cj = 0
	lD = *(*float64)(unsafe.Add(a, uint32(l2)))
	kr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if kr == 7 {
		goto bN
	}
	af = cj
bO:
	if af == 0 {
		ag = cj
		goto bP
	}
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(c+af)+6)))
	ag = ex
bP:
	ks = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	if ag == 0 {
		goto C
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c+ag<<2&28)+uint32(_consts[34])))
	if int32(uint32(aH)>>16) != ag {
		goto C
	}
	ey = *(*int32)(unsafe.Add(a, uint32(c+af)+12))
	ck = c + ey
	cl = aH & 65535
	cm = cl << 3
	kt = int64(*(*uint8)(unsafe.Add(a, uint32(ck+cl+cm&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = kt
	lE = *(*float64)(unsafe.Add(a, uint32(ck+cm+aH&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = lE
bQ:
	kw = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = kx
	if ks == 0 {
		goto bR
	}
	ky = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kB
	Fn9166(m, b+1488, b+72, 263288, b+56, 3005160, 1)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	kC = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = kD
	cn = 0
	lF = *(*float64)(unsafe.Add(a, uint32(l2)))
	kE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if kE == 7 {
		goto bS
	}
	ah = cn
bT:
	if ah == 0 {
		ai = cn
		goto bU
	}
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(c+ah)+6)))
	ai = eB
bU:
	kF = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	if ai == 0 {
		goto D
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+ai<<2&28)+uint32(_consts[35])))
	if int32(uint32(aI)>>16) != ai {
		goto D
	}
	eC = *(*int32)(unsafe.Add(a, uint32(c+ah)+12))
	co = c + eC
	cp = aI & 65535
	cq = cp << 3
	kG = int64(*(*uint8)(unsafe.Add(a, uint32(co+cp+cq&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = kG
	lG = *(*float64)(unsafe.Add(a, uint32(co+cq+aI&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = lG
E:
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = kK
	if kF == 0 {
		goto bV
	}
	kL = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kO
	Fn9166(m, b+1488, b+24, 263304, b+8, 3005304, 1)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	m.G0 = b + 3616
	return
I:
	if cs == 0 {
		goto e
	}
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fc
	cO = Fn10003(m, b+1448)
	a = m.M
	if cO == 0 {
		goto e
	}
	goto d
J:
	kR = *(*float64)(unsafe.Add(a, uint32(l2)))
	fo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fo == 7 {
		goto bW
	}
	h = 0
bX:
	if h == 0 {
		i = aL
		goto bY
	}
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = cU
bY:
	if i == 0 {
		goto F
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[36])))
	if int32(uint32(aj)>>16) != i {
		goto F
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	aM = c + cV
	aN = aj & 65535
	aO = aN << 3
	fp = int64(*(*uint8)(unsafe.Add(a, uint32(aM+aN+aO&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fp
	kS = *(*float64)(unsafe.Add(a, uint32(aM+aO+aj&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = kS
bZ:
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ft
	goto K
bW:
	h = base.I32_trunc_sat_f64_u(kR)
	goto bX
F:
	fq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fr
	Fn9162(m, b+1488, b+1336, 46304, 3001632)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	goto bZ
bV:
	Fn10017(m, 42, 96824)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	Fn10017(m, 42, 96824)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	Fn10017(m, 42, 96824)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	Fn10017(m, 42, 96824)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	Fn10017(m, 42, 96824)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	Fn10017(m, 42, 96824)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	Fn10017(m, 42, 96824)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	Fn10017(m, 42, 96824)
	a = m.M
	eX = m.ExcPending
	if eX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	Fn10017(m, 42, 96824)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	Fn10017(m, 42, 96824)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	Fn10017(m, 42, 96824)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	Fn10017(m, 42, 96824)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	Fn10017(m, 42, 96824)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	Fn10017(m, 42, 96824)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	Fn10017(m, 42, 96824)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	Fn10017(m, 42, 96824)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	Fn10017(m, 42, 96824)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
az:
	Fn10017(m, 42, 96824)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
au:
	Fn10017(m, 42, 96824)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	Fn10017(m, 42, 96824)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	Fn10017(m, 42, 96824)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	Fn10017(m, 42, 96824)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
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
	Fn10017(m, 42, 96824)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn10017(m, 42, 96824)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn10017(m, 42, 96824)
	a = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	j = base.I32_trunc_sat_f64_u(kT)
	goto N
f:
	fD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fE
	Fn9162(m, b+1488, b+1272, 262312, 3001776)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	goto P
R:
	l = base.I32_trunc_sat_f64_u(kV)
	goto S
g:
	fQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fR
	Fn9162(m, b+1488, b+1224, 125896, 3001920)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	goto U
W:
	o = base.I32_trunc_sat_f64_u(kX)
	goto X
h:
	f3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = f4
	Fn9162(m, b+1488, b+1176, 125880, 3002064)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	goto Z
ab:
	q = base.I32_trunc_sat_f64_u(kZ)
	goto ac
i:
	gg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = gh
	Fn9162(m, b+1488, b+1128, 262944, 3002208)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	goto ae
ag:
	s = base.I32_trunc_sat_f64_u(k1)
	goto ah
j:
	gu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = gv
	Fn9162(m, b+1488, b+1080, 262960, 3002352)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto aj
al:
	u = base.I32_trunc_sat_f64_u(k3)
	goto am
k:
	gH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = gI
	Fn9162(m, b+1488, b+1032, 262976, 3002496)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	goto ao
aq:
	w = base.I32_trunc_sat_f64_u(k5)
	goto ar
l:
	gU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gV
	Fn9162(m, b+1488, b+968, 262992, 3002640)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto at
av:
	y = base.I32_trunc_sat_f64_u(k7)
	goto aw
m:
	g7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = g8
	Fn9162(m, b+1488, b+920, 263016, 3002784)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto ay
aA:
	A = base.I32_trunc_sat_f64_u(k9)
	goto aB
n:
	hk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hl
	Fn9162(m, b+1488, b+856, 263048, 3002928)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto aD
aF:
	C = base.I32_trunc_sat_f64_u(lb)
	goto aG
o:
	hx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hy
	Fn9162(m, b+1488, b+808, 263112, 3003072)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	goto aI
aK:
	E = base.I32_trunc_sat_f64_u(ld)
	goto aL
p:
	hK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = hL
	Fn9162(m, b+1488, b+760, 263088, 3003216)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	goto aN
aP:
	G = base.I32_trunc_sat_f64_u(lf)
	goto aQ
q:
	hX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hY
	Fn9162(m, b+1488, b+712, 263216, 3003360)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	goto aS
aU:
	I = base.I32_trunc_sat_f64_u(lh)
	goto aV
r:
	ia = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ib
	Fn9162(m, b+1488, b+648, 262416, 3003504)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto aX
aZ:
	K = base.I32_trunc_sat_f64_u(lj)
	goto a0
s:
	io = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ip
	Fn9162(m, b+1488, b+600, 262456, 3003648)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto a2
a4:
	N = base.I32_trunc_sat_f64_u(ll)
	goto a5
t:
	iB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = iC
	Fn9162(m, b+1488, b+536, 125312, 3003792)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	goto a7
a9:
	P = base.I32_trunc_sat_f64_u(ln)
	goto ba
u:
	iO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = iP
	Fn9162(m, b+1488, b+488, 97528, 3003936)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	goto bc
be:
	R = base.I32_trunc_sat_f64_u(lp)
	goto bf
v:
	i1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = i2
	Fn9162(m, b+1488, b+440, 3152, 3004080)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	goto bh
bj:
	T = base.I32_trunc_sat_f64_u(lr)
	goto bk
w:
	je = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = jf
	Fn9162(m, b+1488, b+392, 128016, 3004224)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	goto bm
bo:
	V = base.I32_trunc_sat_f64_u(lt)
	goto bp
x:
	jr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = jr
	js = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = js
	Fn9162(m, b+1488, b+344, 128040, 3004368)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	goto br
bt:
	X = base.I32_trunc_sat_f64_u(lv)
	goto bu
y:
	jE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = jF
	Fn9162(m, b+1488, b+296, 245768, 3004512)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto bw
by:
	Z = base.I32_trunc_sat_f64_u(lx)
	goto bz
z:
	jR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = jS
	Fn9162(m, b+1488, b+248, 245552, 3004656)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	goto bB
bD:
	ab = base.I32_trunc_sat_f64_u(lz)
	goto bE
A:
	j4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j5
	Fn9162(m, b+1488, b+200, 263232, 3004800)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	goto bG
bI:
	ad = base.I32_trunc_sat_f64_u(lB)
	goto bJ
B:
	kh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ki
	Fn9162(m, b+1488, b+136, 263248, 3004944)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	goto bL
bN:
	af = base.I32_trunc_sat_f64_u(lD)
	goto bO
C:
	ku = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kv
	Fn9162(m, b+1488, b+88, 263288, 3005088)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	goto bQ
bS:
	ah = base.I32_trunc_sat_f64_u(lF)
	goto bT
D:
	kH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = kI
	Fn9162(m, b+1488, b+40, 263304, 3005232)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	goto E
	goto E
}
func Fn3864(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var cJ, b, cK, cL, ax, c, l, cM, n, Q, cN, ay, az, aA, cO, cP int32
	var aB, o, cQ, p, R, cR, aC, aD, aE, cS, cT, cU, aF, q, cV, r int32
	var S, cW, aG, aH, aI, cX, cY, aJ, s, cZ, t, T, c0, aK, aL, aM int32
	var c1, c2, c3, aN, u, c4, v, U, c5, aO, aP, aQ, c6, c7, c8, aR int32
	var c9, da, db, aS, w, dc, x, V, dd, aT, aU, aV, de, df, dg, g int32
	var dh, di, dj, dk, dl, dm, dn, do, aW, y, dp, z, W, dq, aX, aY int32
	var aZ, dr, ds, dt, du, a0, dv, dw, dx, a1, A, dy, B, X, dz, a2 int32
	var a3, a4, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, a5, C, dL int32
	var D, Y, dM, a6, a7, a8, dN, dO, a9, E, dP, F, Z, dQ, ba, bb int32
	var bc, dR, dS, bd, G, dT, H, aa, dU, be, bf, bg, dV, dW, dX, bh int32
	var dY, dZ, bi, I, d0, J, ab, d1, bj, bk, bl, d2, d3, d4, j, K int32
	var d5, f, bm, d6, d7, d8, d9, ea, eb, ec, bn, e, ed, bo, ee, ef int32
	var bp, L, eg, N, ac, eh, bq, br, bs, ei, ej, ek, bt, bu, bv, bw int32
	var O, el, P, ad, em, bx, by, bz, en, eo, ep, eq, bA, er, es, et int32
	var eu, ev, ew int32
	var d, ex, ey, ez, eA, ae, eB, eC, eD, eE, eF, eG, eH, bB, bC, eI int64
	var eJ, eK, eL, eM, af, eN, eO, eP, eQ, bD, bE, eR, eS, eT, eU, eV int64
	var eW, eX, eY, eZ, e0, ag, bF, bG, e1, e2, e3, e4, e5, e6, e7, e8 int64
	var e9, fa, ah, fb, fc, fd, fe, ff, bH, bI, fg, fh, bJ, fi, fj, fk int64
	var fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, bK int64
	var bL, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, bM, bN, bO, fK, fL int64
	var fM, fN, bP, fO, fP, bQ, fQ, fR, bR, bS, ai, aj, fS, fT, fU, fV int64
	var fW, fX, bT, bU, bV, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8 int64
	var f9, ga, gb, gc, bW, gd, ge, gf, gg, gh, gi, bX, bY, bZ, b0, ak int64
	var b1, gj, gk, b2, b3, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw int64
	var gx, gy, gz, b4, b5, b6, b7, gA, gB, gC, gD, b8, gE, gF, gG, gH int64
	var gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX int64
	var gY, gZ, g0, g1, g2, g3, al, g4, g5, g6, b9, g7, g8, g9, ha, hb int64
	var hc, hd, he, am, an, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp int64
	var hq, ca, cb, hr, hs, ht, hu, cc, hv, hw, hx, hy, hz, hA, hB, hC int64
	var hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, cd, ce, hP, hQ int64
	var hR, hS, hT, hU, cf, hV, hW, hX, hY, cg, hZ, h0, h1, h2, h3, h4 int64
	var h5, h6, ch, ci, cj, h7, ao, ck, cl, cm, h8, ap, cn, co, h9, ia int64
	var ib, ic, id, cp, ie, ig, ih, ii, ij, ik, il, aq, im, cq, cr, in int64
	var io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, ar, as, iz, iA, iB int64
	var iC, iD, iE, iF, iG, iH, iI, cs, ct, cu, iJ, iK, iL, iM, iN, iO int64
	var iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1 int64
	var i2, i3, at, cv, i4, i5, i6, cw, h, i7, i8, i9, ja, jb, jc, jd float64
	var je, jf, jg, jh, ji, jj, jk, au, jl, jm, cx, cy, jn, cz, cA, jo float64
	var jp, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, cB, cC, jA, jB, jC float64
	var jD, jE, jF, jG, jH, jI, jJ, jK, k, jL, cD, cE, jM, jN, jO, jP float64
	var jQ, jR, jS, i, cF, av, cG, cH, aw, cI, jT, jU, jV float64
	cJ = m.G0
	b = cJ - 4240
	m.G0 = b
	if 33030144 <= uint32(b+2192) {
		goto e
	}
	cK = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cK-(b+2192)) < 131073 {
		goto e
	}
	Fn8678(m, b+2192)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
e:
	d = 0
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
	ax = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	i2 = *(*float64)(unsafe.Add(a, uint32(l2)))
	ex = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ex == 7 {
		goto L
	}
	l = ax
M:
	if l == 0 {
		n = ax
		goto N
	}
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(c+l)+6)))
	n = cM
N:
	if n == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+n<<2&28)+uint32(_consts[37])))
	if int32(uint32(Q)>>16) != n {
		goto f
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c+l)+12))
	ay = c + cN
	az = Q & 65535
	aA = az << 3
	ey = int64(*(*uint8)(unsafe.Add(a, uint32(ay+az+aA&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ey
	i3 = *(*float64)(unsafe.Add(a, uint32(ay+aA+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = i3
O:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ae
	eB = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = eB
	if 1 < uint64(ae+-1) {
		goto P
	}
	at = float64(0)
	cv = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	if base.F64_gt(cv, at)|base.F64_lt(cv, at) != 1 {
		goto b
	}
	cw = at
Q:
	h = cw
	af = 0
R:
	aF = 0
	i7 = *(*float64)(unsafe.Add(a, uint32(l2)))
	eN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eN == 7 {
		goto S
	}
	q = aF
T:
	if q == 0 {
		r = aF
		goto U
	}
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	r = cV
U:
	if r == 0 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+r<<2&28)+uint32(_consts[38])))
	if int32(uint32(S)>>16) != r {
		goto g
	}
	cW = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	aG = c + cW
	aH = S & 65535
	aI = aH << 3
	eO = int64(*(*uint8)(unsafe.Add(a, uint32(aG+aH+aI&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = eO
	i8 = *(*float64)(unsafe.Add(a, uint32(aG+aI+S&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = i8
V:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bD
	Fn10157(m, b+2160, b+1536, 125312, 3016536)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = eS
	aJ = 0
	i9 = *(*float64)(unsafe.Add(a, uint32(l2)))
	eT = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eT == 7 {
		goto W
	}
	s = aJ
X:
	if s == 0 {
		t = aJ
		goto Y
	}
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(c+s)+6)))
	t = cZ
Y:
	if t == 0 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+t<<2&28)+uint32(_consts[39])))
	if int32(uint32(T)>>16) != t {
		goto h
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c+s)+12))
	aK = c + c0
	aL = T & 65535
	aM = aL << 3
	eU = int64(*(*uint8)(unsafe.Add(a, uint32(aK+aL+aM&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = eU
	ja = *(*float64)(unsafe.Add(a, uint32(aK+aM+T&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = ja
Z:
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = e0
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	if ag != 1 {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 1
	jb = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_add(jb, float64(2))
ab:
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	e8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fa
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = e7
	Fn9890(m, b+2112, b+1472, b+1456, b+1440)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ah
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = fb
	if ah == 1 {
		goto ac
	}
	if base.I32_wrap_i64(ah) != 1 {
		goto i
	}
ad:
	iF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = iI
	Fn10155(m, b+1840, b+1424, 245448, 3016680, 1)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = ct
	bA = c + l1
	cu = int64(*(*uint8)(unsafe.Add(a, uint32(bA)+144)))
	jV = *(*float64)(unsafe.Add(a, uint32(bA)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = jV
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = cu
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = iJ
	Fn10157(m, b+2048, b+1408, 238160, 3016752)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	iK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = iL
	Fn10155(m, b+2016, b+1392, 245536, 3016824, 1)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = iN
	Fn10157(m, b+2000, b+1376, 263688, 3016896)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = iR
	Fn9881(m, b+1984, b+1360, b+1344)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	iV = *(*int64)(unsafe.Add(a, uint32(l2)))
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = iZ
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = iV
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = iU
	Fn9876(m, b+1808, b+1328, b+1312, b+1296, b+1280)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = i1
	Fn10015(m, b+1264)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
L:
	l = base.I32_trunc_sat_f64_u(i2)
	goto M
f:
	ez = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = eA
	Fn9162(m, b+1840, b+1648, 264104, 3016248)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	goto O
b:
	aB = 0
	i4 = *(*float64)(unsafe.Add(a, uint32(l2)))
	eE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if eE == 7 {
		goto ae
	}
	o = aB
af:
	if o == 0 {
		p = aB
		goto ag
	}
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(c+o)+6)))
	p = cQ
ag:
	if p == 0 {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+p<<2&28)+uint32(_consts[40])))
	if int32(uint32(R)>>16) != p {
		goto j
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c+o)+12))
	aC = c + cR
	aD = R & 65535
	aE = aD << 3
	eF = int64(*(*uint8)(unsafe.Add(a, uint32(aC+aD+aE&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = eF
	i5 = *(*float64)(unsafe.Add(a, uint32(aC+aE+R&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = i5
ah:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = bB
	Fn10157(m, b+2144, b+1600, 263688, 3016392)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = eL
	Fn9881(m, b+1840, b+1584, b+1568)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	i6 = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	h = i6
	af = eM
	goto R
P:
	if ae == 0 {
		goto b
	}
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = eD
	cP = Fn10003(m, b+1632)
	a = m.M
	if cP == 0 {
		goto b
	}
	cw = float64(0)
	goto Q
ae:
	o = base.I32_trunc_sat_f64_u(i4)
	goto af
j:
	eG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = eH
	Fn9162(m, b+1840, b+1616, 245536, 3016320)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	goto ah
S:
	q = base.I32_trunc_sat_f64_u(i7)
	goto T
g:
	eP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = eQ
	Fn9162(m, b+1840, b+1552, 245536, 3016464)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto V
W:
	s = base.I32_trunc_sat_f64_u(i9)
	goto X
h:
	eV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = eW
	Fn9162(m, b+1840, b+1520, 45304, 3016608)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto Z
aa:
	bF = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = bF
	bG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bG
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bG
	Fn9558(m, b+1840, b+1504, b+1488)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = e4
	goto ab
i:
	aN = 0
	jd = *(*float64)(unsafe.Add(a, uint32(l2)))
	fc = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fc == 7 {
		goto ai
	}
	u = aN
aj:
	if u == 0 {
		v = aN
		goto ak
	}
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(c+u)+6)))
	v = c4
ak:
	if v == 0 {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+v<<2&28)+uint32(_consts[41])))
	if int32(uint32(U)>>16) != v {
		goto k
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c+u)+12))
	aO = c + c5
	aP = U & 65535
	aQ = aP << 3
	fd = int64(*(*uint8)(unsafe.Add(a, uint32(aO+aP+aQ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = fd
	je = *(*float64)(unsafe.Add(a, uint32(aO+aQ+U&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = je
al:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bH
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = fh
	bJ = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if bJ != 72 {
		goto am
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = 1
	jf = *(*float64)(unsafe.Add(a, uint32(l3)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(jf))))
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_convert_i32_u(c7)
	aR = 1
an:
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	if fl != 1 {
		goto l
	}
	if aR == 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 1
	jg = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	jh = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_add(jg, jh)
ao:
	da = *(*int32)(unsafe.Add(a, uint32(b)+2168))
	if da == 0 {
		goto ap
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ft
	Fn9166(m, b+2064, b+1184, 125312, b+1168, 3017040, 1)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	aS = 0
	ji = *(*float64)(unsafe.Add(a, uint32(l2)))
	fu = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fu == 7 {
		goto aq
	}
	w = aS
ar:
	if w == 0 {
		x = aS
		goto as
	}
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(c+w)+6)))
	x = dc
as:
	if x == 0 {
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+x<<2&28)+uint32(_consts[42])))
	if int32(uint32(V)>>16) != x {
		goto m
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c+w)+12))
	aT = c + dd
	aU = V & 65535
	aV = aU << 3
	fv = int64(*(*uint8)(unsafe.Add(a, uint32(aT+aU+aV&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = fv
	jj = *(*float64)(unsafe.Add(a, uint32(aT+aV+V&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = jj
at:
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = fz
	if ag != 1 {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 1
	jk = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_add(jk, float64(2))
av:
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = fJ
	Fn9874(m, b+1968, b+1104, b+1088, b+1072)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 37
	au = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = au
	g = c + l1
	bM = int64(*(*uint8)(unsafe.Add(a, uint32(g)+704)))
	jl = *(*float64)(unsafe.Add(a, uint32(g)+696))
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = jl
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bM
	if bM == 0 {
		goto aw
	}
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = bN
	bO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bO
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = fL
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bO
	Fn9166(m, b+1840, b+1056, 304, b+1040, 3017184, 1)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = fN
ax:
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(g)+704)))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bP
	jm = *(*float64)(unsafe.Add(a, uint32(g)+696))
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = jm
	if bP != 9 {
		goto ay
	}
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fP
	Fn8778(m, b+1760, b+960)
	a = m.M
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	if 1 < uint64(bQ+-1) {
		goto az
	}
	cx = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	cy = float64(0)
	if base.F64_gt(cx, cy)|base.F64_lt(cx, cy) == 1 {
		goto n
	}
o:
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = f8
	Fn8800(m, b+1840, b+864, b+848)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = ga
aA:
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = gc
aB:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	if 1 < uint64(bW+-1) {
		goto aC
	}
	cz = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	cA = float64(0)
	if base.F64_gt(cz, cA)|base.F64_lt(cz, cA) == 1 {
		goto p
	}
q:
	a5 = 0
	jy = *(*float64)(unsafe.Add(a, uint32(l2)))
	g0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if g0 == 7 {
		goto aD
	}
	C = a5
aE:
	if C == 0 {
		D = a5
		goto aF
	}
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(c+C)+6)))
	D = dL
aF:
	if D == 0 {
		goto r
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+D<<2&28)+uint32(_consts[43])))
	if int32(uint32(Y)>>16) != D {
		goto r
	}
	dM = *(*int32)(unsafe.Add(a, uint32(c+C)+12))
	a6 = c + dM
	a7 = Y & 65535
	a8 = a7 << 3
	g1 = int64(*(*uint8)(unsafe.Add(a, uint32(a6+a7+a8&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = g1
	jz = *(*float64)(unsafe.Add(a, uint32(a6+a8+Y&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = jz
aG:
	al = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = al
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = g4
	if 1 < uint64(al+-1) {
		goto aH
	}
	cB = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	cC = float64(0)
	if base.F64_gt(cB, cC)|base.F64_lt(cB, cC) == 1 {
		goto s
	}
t:
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = ha
	a9 = 0
	jA = *(*float64)(unsafe.Add(a, uint32(l2)))
	hb = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hb == 7 {
		goto aI
	}
	E = a9
aJ:
	if E == 0 {
		F = a9
		goto aK
	}
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(c+E)+6)))
	F = dP
aK:
	if F == 0 {
		goto u
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+F<<2&28)+uint32(_consts[44])))
	if int32(uint32(Z)>>16) != F {
		goto u
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(c+E)+12))
	ba = c + dQ
	bb = Z & 65535
	bc = bb << 3
	hc = int64(*(*uint8)(unsafe.Add(a, uint32(ba+bb+bc&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = hc
	jB = *(*float64)(unsafe.Add(a, uint32(ba+bc+Z&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = jB
aL:
	am = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = am
	hf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = hi
	Fn9870(m, b+1840, b+496, b+480, b+464)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	hj = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = hm
	bd = 0
	jC = *(*float64)(unsafe.Add(a, uint32(l2)))
	hn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hn == 7 {
		goto aM
	}
	G = bd
aN:
	if G == 0 {
		H = bd
		goto aO
	}
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(c+G)+6)))
	H = dT
aO:
	if H == 0 {
		goto v
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+H<<2&28)+uint32(_consts[45])))
	if int32(uint32(aa)>>16) != H {
		goto v
	}
	dU = *(*int32)(unsafe.Add(a, uint32(c+G)+12))
	be = c + dU
	bf = aa & 65535
	bg = bf << 3
	ho = int64(*(*uint8)(unsafe.Add(a, uint32(be+bf+bg&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ho
	jD = *(*float64)(unsafe.Add(a, uint32(be+bg+aa&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = jD
aP:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ca
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = hs
	if bJ != 72 {
		goto aQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 1
	jE = *(*float64)(unsafe.Add(a, uint32(l3)))
	dW = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(jE))))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_convert_i32_u(dW)
	bh = 1
aR:
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	if hw != 1 {
		goto w
	}
	if bh == 0 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 1
	jF = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	jG = *(*float64)(unsafe.Add(a, uint32(b)+2000))
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_add(jF, jG)
aS:
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	hG = *(*int64)(unsafe.Add(a, uint32(l2)))
	hH = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = hI
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = hG
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = hF
	Fn9870(m, b+1840, b+384, b+368, b+352)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = au
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	jH = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	hK = int64(*(*uint8)(unsafe.Add(a, uint32(g)+608)))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = hK
	jI = *(*float64)(unsafe.Add(a, uint32(g)+600))
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = jI
	bi = 0
	jJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	hL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hL == 7 {
		goto aT
	}
	I = bi
aU:
	if I == 0 {
		J = bi
		goto aV
	}
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(c+I)+6)))
	J = d0
aV:
	if J == 0 {
		goto x
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+J<<2&28)+uint32(_consts[46])))
	if int32(uint32(ab)>>16) != J {
		goto x
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(c+I)+12))
	bj = c + d1
	bk = ab & 65535
	bl = bk << 3
	hM = int64(*(*uint8)(unsafe.Add(a, uint32(bj+bk+bl&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = hM
	jK = *(*float64)(unsafe.Add(a, uint32(bj+bl+ab&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = jK
aW:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cd
	Fn10157(m, b+1904, b+320, 263688, 3018048)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	hP = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hS
	Fn9881(m, b+1840, b+304, b+288)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	hT = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = hU
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	k = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	j = b + 1712
	K = b + 272
	d5 = m.G0
	f = d5 - 48
	m.G0 = f
	bm = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if bm == 6 {
		goto aX
	}
	if bm != 33 {
		goto aY
	}
	hV = *(*int64)(unsafe.Add(a, uint32(K)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = hW
	Fn8721(m, f+32, f+16)
	a = m.M
	hX = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f))) = hY
	Fn8779(m, j, f)
	a = m.M
y:
	m.G0 = f + 48
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	if 1 < uint64(cg+-1) {
		goto aZ
	}
	cD = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	cE = float64(0)
	if base.F64_gt(cD, cE)|base.F64_lt(cD, cE) == 1 {
		goto z
	}
A:
	Fn10017(m, 42, 243456)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	jc = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	if base.F64_eq(jc, float64(-1)) != 0 {
		goto ad
	}
	goto i
ai:
	u = base.I32_trunc_sat_f64_u(jd)
	goto aj
k:
	fe = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ff
	Fn9162(m, b+1840, b+1248, 245536, 3016968)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	goto al
am:
	fi = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fj
	Fn9872(m, b+2096, b+1232)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	aR = base.B2i32(fk == 1)
	goto an
l:
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fp
	Fn9558(m, b+2080, b+1216, b+1200)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto ao
ap:
	Fn10017(m, 42, 96824)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	w = base.I32_trunc_sat_f64_u(ji)
	goto ar
m:
	fw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fx
	Fn9162(m, b+1840, b+1152, 45304, 3017112)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto at
au:
	bK = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = bK
	bL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bL
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = bL
	Fn9558(m, b+1840, b+1136, b+1120)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = fD
	goto av
aw:
	Fn10017(m, 42, 96824)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	Fn10017(m, 42, 96824)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	Fn10017(m, 42, 96824)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bT
	Fn10157(m, b+1840, b+1024, 97168, 6199080)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	jn = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = jn
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bV
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = f2
	Fn9870(m, b+1840, b+1008, b+992, b+976)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = f4
	goto aB
n:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bR
	Fn10157(m, b+1840, b+928, 97168, 3017256)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = ai
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fV
	Fn9870(m, b+1840, b+912, b+896, b+880)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = fX
	goto aA
az:
	if bQ == 0 {
		goto o
	}
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fR
	di = Fn10003(m, b+944)
	a = m.M
	if di == 0 {
		goto o
	}
	goto n
p:
	aW = 0
	jo = *(*float64)(unsafe.Add(a, uint32(l2)))
	gf = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gf == 7 {
		goto a2
	}
	y = aW
a3:
	if y == 0 {
		z = aW
		goto a4
	}
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(c+y)+6)))
	z = dp
a4:
	if z == 0 {
		goto B
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+3017328+z<<2&28)))
	if int32(uint32(W)>>16) != z {
		goto B
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c+y)+12))
	aX = c + dq
	aY = W & 65535
	aZ = aY << 3
	gg = int64(*(*uint8)(unsafe.Add(a, uint32(aX+aY+aZ&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = gg
	jp = *(*float64)(unsafe.Add(a, uint32(aX+aZ+W&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = jp
a5:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bX
	Fn10157(m, b+1840, b+800, 125896, 3017400)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = bZ
	Fn9067(m, b+1840, b+784)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ak
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = b1
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ak
	if base.I32_wrap_i64(ak) != 4 {
		goto a6
	}
	b2 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = b2
	b3 = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = b2
	Fn9085(m, b+2016, b+768)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	a0 = base.B2i32(gl == 1)
a7:
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	if gm != 1 {
		goto C
	}
	if a0 == 0 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 1
	jq = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	jr = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_add(jq, jr)
a8:
	dw = *(*int32)(unsafe.Add(a, uint32(b)+2056))
	if dw == 0 {
		goto a1
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = gv
	Fn9166(m, b+1984, b+720, 125896, b+704, 3017472, 1)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	a1 = 0
	js = *(*float64)(unsafe.Add(a, uint32(l2)))
	gw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gw == 7 {
		goto a9
	}
	A = a1
ba:
	if A == 0 {
		B = a1
		goto bb
	}
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(c+A)+6)))
	B = dy
bb:
	if B == 0 {
		goto D
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+3017544+B<<2&28)))
	if int32(uint32(X)>>16) != B {
		goto D
	}
	dz = *(*int32)(unsafe.Add(a, uint32(c+A)+12))
	a2 = c + dz
	a3 = X & 65535
	a4 = a3 << 3
	gx = int64(*(*uint8)(unsafe.Add(a, uint32(a2+a3+a4&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = gx
	jt = *(*float64)(unsafe.Add(a, uint32(a2+a4+X&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = jt
bc:
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = b4
	if ag != 1 {
		goto bd
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 1
	ju = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_add(ju, float64(2))
be:
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = au
	b8 = int64(*(*uint8)(unsafe.Add(a, uint32(g)+704)))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = b8
	jv = *(*float64)(unsafe.Add(a, uint32(g)+696))
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = jv
	if b8 != 9 {
		goto bf
	}
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = gF
	Fn9604(m, b+1840, b+624)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = gH
bg:
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	if gM != 1 {
		goto E
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	if gN != 1 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = 1
	jw = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	jx = *(*float64)(unsafe.Add(a, uint32(b)+2016))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = base.F64_add(jw, jx)
bh:
	dF = *(*int32)(unsafe.Add(a, uint32(b)+2088))
	if dF == 0 {
		goto a0
	}
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = gX
	Fn9166(m, b+1840, b+576, 125880, b+560, 3017688, 1)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = gZ
	goto ax
aC:
	if bW == 0 {
		goto q
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ge
	do = Fn10003(m, b+832)
	a = m.M
	if do == 0 {
		goto q
	}
	goto p
a2:
	y = base.I32_trunc_sat_f64_u(jo)
	goto a3
B:
	gh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gi
	Fn9162(m, b+1840, b+816, 245536, 3017328)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto a5
a6:
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = 4607182418800017408
	a0 = 1
	goto a7
C:
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = gr
	Fn9558(m, b+2000, b+752, b+736)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	goto a8
a9:
	A = base.I32_trunc_sat_f64_u(js)
	goto ba
D:
	gy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gz
	Fn9162(m, b+1840, b+688, 245536, 3017544)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	goto bc
bd:
	b6 = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = b6
	b7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = b7
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = b7
	Fn9558(m, b+1840, b+672, b+656)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = gD
	goto be
bf:
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = gJ
	Fn10157(m, b+1840, b+640, 304, 3017616)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = gL
	goto bg
E:
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = gR
	Fn9558(m, b+1840, b+608, b+592)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gT
	goto bh
aD:
	C = base.I32_trunc_sat_f64_u(jy)
	goto aE
r:
	g2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = g3
	Fn9162(m, b+1840, b+544, 264104, 3017760)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto aG
F:
	m.G0 = b + 4240
	return
s:
	b9 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b9
	*(*int64)(unsafe.Add(a, uint32(l0))) = b9
	goto F
aH:
	if al == 0 {
		goto t
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = g6
	dO = Fn10003(m, b+528)
	a = m.M
	if dO == 0 {
		goto t
	}
	goto s
aI:
	E = base.I32_trunc_sat_f64_u(jA)
	goto aJ
u:
	hd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = he
	Fn9162(m, b+1840, b+512, 262288, 3017832)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto aL
aM:
	G = base.I32_trunc_sat_f64_u(jC)
	goto aN
v:
	hp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hq
	Fn9162(m, b+1840, b+448, 262288, 3017904)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	goto aP
aQ:
	ht = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hu
	Fn9872(m, b+1840, b+432)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = cc
	hv = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = hv
	bh = base.B2i32(cc == 1)
	goto aR
w:
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = hA
	Fn9558(m, b+1840, b+416, b+400)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	hB = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = hC
	goto aS
aT:
	I = base.I32_trunc_sat_f64_u(jJ)
	goto aU
x:
	hN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hO
	Fn9162(m, b+1840, b+336, 245536, 3017976)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	goto aW
aX:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	d6 = *(*int32)(unsafe.Add(a, _consts[1]))
	jL = *(*float64)(unsafe.Add(a, uint32(K)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6+base.I32_trunc_sat_f64_u(jL))))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(d7)+uint32(_consts[10]))))
	*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_convert_i32_u(int32(uint32(d8)>>4) & 1)
	goto y
aY:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	goto y
z:
	Fn9120(m, b+1888, 4)
	a = m.M
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h2
	Fn10157(m, b+1872, b+240, 376, 3018120)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h6
	Fn9306(m, b+1840, b+224, b+208)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	ch = af + -1
	if 3 < uint64(ch) {
		goto c
	}
	switch base.I32_wrap_i64(ch) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto bi
	}
	ci = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(ci) {
		goto bj
	}
	cj = ci
bk:
	ao = cj
G:
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = ao
	ck = cf + -1
	if 3 < uint64(ck) {
		goto d
	}
	switch base.I32_wrap_i64(ck) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto bl
	}
	cl = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(cl) {
		goto bm
	}
	cm = cl
bn:
	ap = cm
H:
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = ap
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = co
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ia
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = co
	Fn9895(m, b+1840, b+192, b+176, b+160, 2, b+1696)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	jM = *(*float64)(unsafe.Add(a, uint32(b)+1840))
	ib = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	bn = 5
	Fn9120(m, b+1856, bn)
	a = m.M
	jN = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	e = c + base.I32_trunc_sat_f64_u(jN)
	jO = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = jO
	ed = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ed)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4683851089726930944
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(ic)
	jP = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = jP
	id = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*uint8)(unsafe.Add(a, uint32(e)+19)) = uint8(hJ)
	*(*uint8)(unsafe.Add(a, uint32(e)+18)) = uint8(id)
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(ib)
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = jH
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(bn)
	*(*float64)(unsafe.Add(a, uint32(e)+56)) = jM
	bo = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[47])))
	if bo != 0 {
		goto bo
	}
	ee = Fn10115(m, 265056)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1680)) = base.F64_convert_i32_u(ee)
	cp = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cp
	ie = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ih
	Fn9394(m, b+1840, b+144, 2211504, b+128)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
bp:
	bp = 0
	jQ = *(*float64)(unsafe.Add(a, uint32(l2)))
	ii = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ii == 7 {
		goto bq
	}
	L = bp
br:
	if L == 0 {
		N = bp
		goto bs
	}
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(c+L)+6)))
	N = eg
bs:
	if N == 0 {
		goto I
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+N<<2&28)+uint32(_consts[48])))
	if int32(uint32(ac)>>16) != N {
		goto I
	}
	eh = *(*int32)(unsafe.Add(a, uint32(c+L)+12))
	bq = c + eh
	br = ac & 65535
	bs = br << 3
	ij = int64(*(*uint8)(unsafe.Add(a, uint32(bq+br+bs&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = ij
	jR = *(*float64)(unsafe.Add(a, uint32(bq+bs+ac&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = jR
bt:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = aq
	im = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = im
	if base.I32_wrap_i64(aq) != 4 {
		goto bu
	}
	cq = 4643211215818981376
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = cq
	cr = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = cr
	in = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = io
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cr
	Fn9070(m, b+1840, 6, b+80, b+64)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	ip = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = iq
	jS = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	aw = jS
bv:
	cI = float64(0)
	if base.F64_gt(aw, cI)|base.F64_lt(aw, cI) != 1 {
		goto bw
	}
	it = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = iu
	bw = 0
	jT = *(*float64)(unsafe.Add(a, uint32(l2)))
	iv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iv == 7 {
		goto bx
	}
	O = bw
by:
	if O == 0 {
		P = bw
		goto bz
	}
	el = int32(*(*uint16)(unsafe.Add(a, uint32(c+O)+6)))
	P = el
bz:
	if P == 0 {
		goto J
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+P<<2&28)+uint32(_consts[49])))
	if int32(uint32(ad)>>16) != P {
		goto J
	}
	em = *(*int32)(unsafe.Add(a, uint32(c+O)+12))
	bx = c + em
	by = ad & 65535
	bz = by << 3
	iw = int64(*(*uint8)(unsafe.Add(a, uint32(bx+by+bz&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = iw
	jU = *(*float64)(unsafe.Add(a, uint32(bx+bz+ad&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1840)) = jU
K:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ar
	iz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b))) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iC
	Fn9870(m, b+1840, b+32, b+16, b)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
bw:
	iD = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iE
	goto F
aZ:
	if cg == 0 {
		goto A
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h0
	d9 = Fn10003(m, b+256)
	a = m.M
	if d9 == 0 {
		goto A
	}
	goto z
c:
	ao = af<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto G
bi:
	if base.F64_ge(h, float64(0)) == 0 {
		goto bA
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto c
	}
bA:
	h7 = Fn9997(m, h)
	a = m.M
	ao = h7
	goto G
bj:
	cj = 9221120237041090560
	goto bk
d:
	ap = cf<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto H
bl:
	if base.F64_ge(k, float64(0)) == 0 {
		goto bB
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto d
	}
bB:
	h8 = Fn9997(m, k)
	a = m.M
	ap = h8
	goto H
bm:
	cm = 9221120237041090560
	goto bn
bo:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(bo)
	goto bp
bq:
	L = base.I32_trunc_sat_f64_u(jQ)
	goto br
I:
	ik = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = il
	Fn9162(m, b+1840, b+112, 244056, 3018192)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto bt
bu:
	if aq == 1 {
		bt = b + 2176
		goto bC
	}
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = is
	Fn9067(m, b+1840, b+96)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	bt = b + 1840
bC:
	i = *(*float64)(unsafe.Add(a, uint32(bt)))
	if base.F64_lt(base.F64_abs(i), float64(9.223372036854776e+18)) == 0 {
		goto bD
	}
	bv = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(i))
bE:
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 1
	cH = base.F64_convert_i32_u(bv & 256)
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = cH
	aw = cH
	goto bv
bD:
	if 9218868437227405311 < base.I64_reinterpret_f64(i)&9223372036854775807 {
		bu = 0
		goto bF
	}
	cF = float64(4.294967296e+09)
	av = base.F64_copysign(base.F64_sub(i, base.F64_mul(base.F64_trunc(base.F64_mul(i, float64(2.3283064365386963e-10))), cF)), i)
	if base.F64_lt(av, float64(0)) != 0 {
		goto bG
	}
	cG = av
bH:
	bu = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cG))
bF:
	bv = bu
	goto bE
bG:
	cG = base.F64_add(av, cF)
	goto bH
bx:
	O = base.I32_trunc_sat_f64_u(jT)
	goto by
J:
	ix = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iy
	Fn9162(m, b+1840, b+48, 264488, 3018264)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	goto K
	goto K
}
func Fn4737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var b1, b, b2, b3, d, e, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct int32
	var cu, O, h, cv, i, u, cw, P, Q, R, cx, cy, cz, cA, cB, cC int32
	var cD, S, j, cE, k, v, cF, T, U, V, cG, cH, cI, W, l, cJ int32
	var n, w, cK, X, Y, Z, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU int32
	var cV, cW, cX, cY, cZ, c0, c1, o, p, aa, c2, c3, c4, c5, c6, c7 int32
	var c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn int32
	var x, do, dp, dq, ab, ac, ad, dr, y, ae, ds, dt, z, du, dv, dw int32
	var dx, dy, dz, dA, dB, dC, dD, dE, dF int32
	var c, af, dG, dH, dI, ag, dJ, dK, ah, ai, aj, ak, dL, dM, dN, dO int64
	var al, am, an, ao, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0 int64
	var ap, d1, d2, aq, d3, d4, ar, as, at, au, d5, d6, d7, d8, d9, ea int64
	var eb, ec, av, aw, A, B, ed, ee, ef, eg, eh, ei, ej, ek, ax, ay int64
	var el, em, en, eo, ep, eq, er, es, et, eu, az, ev, ew, ex, ey, ez int64
	var eA, eB, eC, eD, eE, aA, aB, eF, eG, aC, eH, eI, eJ, eK, aD, aE int64
	var eL, eM, aF, eN, eO, aG, q, eP, eQ, eR, aH, eS, eT, eU, eV, aI int64
	var aJ, eW, eX, aK, eY, eZ, e0, e1, e2, e3, aL, aM, e4, e5, aN, e6 int64
	var e7, aO, aP, C, D, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi int64
	var fj, fk, fl, fm, fn, fo, fp, E, F, aQ, aR, fq, fr, aS, fs, ft int64
	var fu, fv, fw, fx, aT, aU, fy, fz, aV, fA, fB, fC, fD, aW, aX, fE int64
	var fF, aY, fG, fH, fI, fJ, aZ, a0, fK, fL, G, fM, fN, fO, a1, a2 int64
	var fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4 int64
	var a3, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj int64
	var gk, gl, gm, gn, gp, gq, gr, gs, H, I, gt, gu, gv, gw, gx, gy int64
	var gz, gA, gB, gC, gD, gE, gF, gG, a4, a5, a6, gH, gI, a7, gJ, gK int64
	var gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0 int64
	var g1, g2, g3, g4, g5, g6, g7, g8, a8, a9, g9, ha, ba, hb, hc, hd int64
	var he, r, bb, hf, hg, hh, hi, hj, hk, hl, hm, bc, hn, ho, hp, hq int64
	var bd, hr, hs, ht, hu, hv, hw, hx, hy, be, bf, hz, bg, hA, hB, hC int64
	var hD, bh, s, hE, hF, hG, hH, hI, hJ, hK, hL, hM, bi, hN, hO, hP int64
	var hQ, hR, t, hS, hT, hU, hV, bj, hW, hX, bk, hY, hZ, h0, bl, bm int64
	var J, K, bn, bo, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic int64
	var bp, f, bq, br, bs, bt, id, ie, ig, ih, ii, ij, ik, il, im, in int64
	var io, ip, iq, ir, is, it, iu, iv int64
	var g, iw, bu, bv, ix, bw, bx, iy, by, bz, bA, bB, iz, bC, bD, bE float64
	var bF, iA, iB, bG, bH, iC, iD, bI, bJ, iE, iF, bK, bL, bM, bN, bO float64
	var bP, iG, iH, iI, bQ, bR, bS, bT, bU, bV, bW, bX, L, N, iJ, bY float64
	var iK, bZ, b0, iL float64
	b1 = m.G0
	b = b1 - 5232
	m.G0 = b
	if 33030144 <= uint32(b+3184) {
		goto n
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(b2-(b+3184)) < 131073 {
		goto n
	}
	Fn8678(m, b+3184)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
n:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = c
	g = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = 37
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	e = d + l1
	af = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	iw = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = iw
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = af
	dG = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = dG
	Fn10157(m, b+3136, b+2416, 454760, 4076376)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+3144))
	if b5 != 6 {
		goto I
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = dI
	Fn8778(m, b+2832, b+2336)
	a = m.M
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	if 1 < uint64(ag+-1) {
		goto J
	}
	bu = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	bv = float64(0)
	if base.F64_gt(bu, bv)|base.F64_lt(bu, bv) == 1 {
		goto o
	}
p:
	dT = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = dW
	Fn9881(m, b+2816, b+2240, b+2224)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = dY
K:
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = d0
L:
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3168)) = g
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = ap
	ix = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = ix
	if ap != 6 {
		goto M
	}
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = d2
	Fn8778(m, b+2800, b+2128)
	a = m.M
	aq = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	if 1 < uint64(aq+-1) {
		goto N
	}
	bw = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	bx = float64(0)
	if base.F64_gt(bw, bx)|base.F64_lt(bw, bx) == 1 {
		goto q
	}
r:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ax
	el = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = eo
	Fn9870(m, b+2816, b+2016, b+2000, b+1984)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = eq
O:
	er = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = es
P:
	et = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3048)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = eu
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if az == 0 {
		goto s
	}
	if az != 7 {
		goto Q
	}
	iy = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(iy) == 0 {
		goto s
	}
Q:
	ev = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ew
	Fn10157(m, b+3168, b+1968, 428544, 4076592)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	ex = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = eA
	Fn10157(m, b+3152, b+1952, 317016, 4076664)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	eB = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = eE
	Fn10157(m, b+2816, b+1936, 102664, 4076736)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3176)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3168)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aA
	eF = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = eG
	Fn9881(m, b+2784, b+1920, b+1904)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	if 1 < uint64(aC+-1) {
		goto R
	}
	by = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	bz = float64(0)
	if base.F64_gt(by, bz)|base.F64_lt(by, bz) != 1 {
		goto h
	}
b:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = aO
	Fn10157(m, b+2816, b+1616, 455488, 4077024)
	a = m.M
	cA = m.ExcPending
	if cA != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = C
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fb
	Fn9870(m, b+2816, b+1600, b+1584, b+1568)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = fd
	cC = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cC == 0 {
		goto S
	}
	fe = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fh
	Fn10004(m, l0, b+1552, b+1536)
	a = m.M
c:
	m.G0 = b + 5232
	return
a:
	return
I:
	al = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = al
	Fn10157(m, b+2992, b+2400, 96720, 6231120)
	a = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = ao
	dP = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = dS
	Fn9870(m, b+3120, b+2384, b+2368, b+2352)
	a = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	goto L
o:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = ah
	Fn10157(m, b+3072, b+2304, 96720, 4076448)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = ak
	dL = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+3144))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = dO
	Fn9870(m, b+3104, b+2288, b+2272, b+2256)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto K
J:
	if ag == 0 {
		goto p
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = dK
	b6 = Fn10003(m, b+2320)
	a = m.M
	if b6 == 0 {
		goto p
	}
	goto o
M:
	av = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = av
	Fn10157(m, b+2816, b+2208, 96720, 6231192)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = A
	ed = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = ee
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = A
	ef = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = ei
	Fn9876(m, b+2816, b+2192, b+2176, b+2160, b+2144)
	a = m.M
	cg = m.ExcPending
	if cg != 0 {
		goto a
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = ek
	goto P
q:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = ar
	Fn10157(m, b+3088, b+2096, 96720, 4076520)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+3096))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+3088))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = at
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = ea
	Fn9876(m, b+2816, b+2080, b+2064, b+2048, b+2032)
	a = m.M
	ce = m.ExcPending
	if ce != 0 {
		goto a
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = ec
	goto O
N:
	if aq == 0 {
		goto r
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = d4
	cc = Fn10003(m, b+2112)
	a = m.M
	if cc == 0 {
		goto r
	}
	goto q
d:
	fk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = fl
	S = 0
	iC = *(*float64)(unsafe.Add(a, uint32(l3)))
	fm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fm == 7 {
		goto T
	}
	j = S
U:
	if j == 0 {
		k = S
		goto V
	}
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(d+j)+6)))
	k = cE
V:
	if k == 0 {
		goto t
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+k<<2&28)+uint32(_consts[50])))
	if int32(uint32(v)>>16) != k {
		goto t
	}
	cF = *(*int32)(unsafe.Add(a, uint32(d+j)+12))
	T = d + cF
	U = v & 65535
	V = U << 3
	fn = int64(*(*uint8)(unsafe.Add(a, uint32(T+U+V&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = fn
	iD = *(*float64)(unsafe.Add(a, uint32(T+V+v&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = iD
W:
	E = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+3120)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+3128)) = E
	aQ = 4681790330058571776
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = aQ
	aR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = E
	fq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	fr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fq
	Fn9870(m, b+2688, b+1504, b+1488, b+1472)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	if 1 < uint64(aS+-1) {
		goto X
	}
	bI = *(*float64)(unsafe.Add(a, uint32(b)+2688))
	bJ = float64(0)
	if base.F64_gt(bI, bJ)|base.F64_lt(bI, bJ) == 1 {
		goto u
	}
e:
	fC = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fD
	Fn10157(m, b+2816, b+1376, 103864, 4077240)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aW
	fE = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fF
	Fn9881(m, b+2640, b+1360, b+1344)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	if 1 < uint64(aY+-1) {
		goto Y
	}
	bM = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	bN = float64(0)
	if base.F64_gt(bM, bN)|base.F64_lt(bM, bN) == 1 {
		goto v
	}
i:
	gF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gG
	Fn10155(m, b+2816, b+928, 430904, 4077744, 1)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = a4
	Fn8719(m, b+2816, b+912)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	iH = *(*float64)(unsafe.Add(a, uint32(b)+2816))
	if base.F64_eq(iH, float64(0)) != 0 {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3088)) = g
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(e)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = a6
	iI = *(*float64)(unsafe.Add(a, uint32(e)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+3072)) = iI
	if a6 != 6 {
		goto aa
	}
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gI
	Fn8778(m, b+2608, b+176)
	a = m.M
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	if 1 < uint64(a7+-1) {
		goto ab
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	bR = float64(0)
	if base.F64_gt(bQ, bR)|base.F64_lt(bQ, bR) == 1 {
		goto w
	}
x:
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ij = *(*int64)(unsafe.Add(a, uint32(l3)))
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = il
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ij
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ii
	Fn9870(m, b+2816, b+64, b+48, b+32)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	im = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = in
ac:
	io = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = ip
ad:
	dF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dF == 0 {
		goto ae
	}
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = is
	it = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = it
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto c
s:
	Fn10017(m, 42, 96968)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = eK
	Fn10157(m, b+2816, b+1872, 105512, 4076808)
	a = m.M
	cn = m.ExcPending
	if cn != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aD
	eL = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = eM
	Fn9881(m, b+2768, b+1856, b+1840)
	a = m.M
	co = m.ExcPending
	if co != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	if 1 < uint64(aF+-1) {
		goto af
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+2768))
	bB = float64(0)
	if base.F64_gt(bA, bB)|base.F64_lt(bA, bB) != 1 {
		goto j
	}
	goto b
R:
	if aC == 0 {
		goto h
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = eI
	cm = Fn10003(m, b+1888)
	a = m.M
	if cm != 0 {
		goto b
	}
	goto h
j:
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3152)) = g
	aG = int64(*(*uint8)(unsafe.Add(a, uint32(e)+48)))
	iz = *(*float64)(unsafe.Add(a, uint32(e)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+3136)) = iz
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = q
	eP = *(*int64)(unsafe.Add(a, uint32(b)+3008))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+3016))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+3136))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = eR
	Fn9870(m, b+2752, b+1808, b+1792, b+1776)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	if 1 < uint64(aH+-1) {
		goto ag
	}
	bC = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	bD = float64(0)
	if base.F64_gt(bC, bD)|base.F64_lt(bC, bD) != 1 {
		goto k
	}
	goto b
af:
	if aF == 0 {
		goto j
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = eO
	cp = Fn10003(m, b+1824)
	a = m.M
	if cp != 0 {
		goto b
	}
	goto j
k:
	eU = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = eV
	Fn10157(m, b+2816, b+1744, 101488, 4076880)
	a = m.M
	cs = m.ExcPending
	if cs != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aI
	eW = *(*int64)(unsafe.Add(a, uint32(b)+3024))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+3032))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = eX
	Fn9881(m, b+2720, b+1728, b+1712)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	if 1 < uint64(aK+-1) {
		goto ah
	}
	bE = *(*float64)(unsafe.Add(a, uint32(b)+2720))
	bF = float64(0)
	if base.F64_gt(bE, bF)|base.F64_lt(bE, bF) == 1 {
		goto y
	}
	goto d
ag:
	if aH == 0 {
		goto k
	}
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = eT
	cr = Fn10003(m, b+1760)
	a = m.M
	if cr != 0 {
		goto b
	}
	goto k
y:
	O = 0
	iA = *(*float64)(unsafe.Add(a, uint32(l3)))
	e0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if e0 == 7 {
		goto ai
	}
	h = O
aj:
	if h == 0 {
		i = O
		goto ak
	}
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(d+h)+6)))
	i = cv
ak:
	if i == 0 {
		goto z
	}
	u = *(*int32)(unsafe.Add(a, uint32(d+i<<2&28)+uint32(_consts[51])))
	if int32(uint32(u)>>16) != i {
		goto z
	}
	cw = *(*int32)(unsafe.Add(a, uint32(d+h)+12))
	P = d + cw
	Q = u & 65535
	R = Q << 3
	e1 = int64(*(*uint8)(unsafe.Add(a, uint32(P+Q+R&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = e1
	iB = *(*float64)(unsafe.Add(a, uint32(P+R+u&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = iB
al:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = aL
	e4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = e5
	Fn9881(m, b+2704, b+1664, b+1648)
	a = m.M
	cy = m.ExcPending
	if cy != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	if 1 < uint64(aN+-1) {
		goto am
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	bH = float64(0)
	if base.F64_gt(bG, bH)|base.F64_lt(bG, bH) != 1 {
		goto d
	}
	goto b
ah:
	if aK == 0 {
		goto d
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = eZ
	cu = Fn10003(m, b+1696)
	a = m.M
	if cu == 0 {
		goto d
	}
	goto y
ai:
	h = base.I32_trunc_sat_f64_u(iA)
	goto aj
z:
	e2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = e3
	Fn9162(m, b+2816, b+1680, 99656, 4076952)
	a = m.M
	cx = m.ExcPending
	if cx != 0 {
		goto a
	}
	goto al
am:
	if aN == 0 {
		goto d
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = e7
	cz = Fn10003(m, b+1632)
	a = m.M
	if cz == 0 {
		goto d
	}
	goto b
S:
	fi = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fj
	goto c
T:
	j = base.I32_trunc_sat_f64_u(iC)
	goto U
t:
	fo = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = fp
	Fn9162(m, b+2816, b+1520, 456088, 4077096)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	goto W
f:
	fK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fL
	Fn10155(m, b+2816, b+1280, 214592, 4077384, 1)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = G
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = fM
	if 1 < uint64(G+-1) {
		goto an
	}
	bO = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	bP = float64(0)
	if base.F64_gt(bO, bP)|base.F64_lt(bO, bP) == 1 {
		goto A
	}
g:
	gp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = gs
	Fn10155(m, b+2816, b+1024, 456152, 4077672, 1)
	a = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = H
	gt = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gw
	Fn9870(m, b+2816, b+1008, b+992, b+976)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = gy
	c8 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if c8 == 0 {
		goto ao
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gC
	Fn10004(m, l0, b+960, b+944)
	a = m.M
	goto c
u:
	W = 0
	iE = *(*float64)(unsafe.Add(a, uint32(l3)))
	fu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if fu == 7 {
		goto ap
	}
	l = W
aq:
	if l == 0 {
		n = W
		goto ar
	}
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(d+l)+6)))
	n = cJ
ar:
	if n == 0 {
		goto B
	}
	w = *(*int32)(unsafe.Add(a, uint32(d+n<<2&28)+uint32(_consts[52])))
	if int32(uint32(w)>>16) != n {
		goto B
	}
	cK = *(*int32)(unsafe.Add(a, uint32(d+l)+12))
	X = d + cK
	Y = w & 65535
	Z = Y << 3
	fv = int64(*(*uint8)(unsafe.Add(a, uint32(X+Y+Z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = fv
	iF = *(*float64)(unsafe.Add(a, uint32(X+Z+w&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2816)) = iF
as:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = aT
	fy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fz
	Fn9881(m, b+2656, b+1424, b+1408)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	if 1 < uint64(aV+-1) {
		goto at
	}
	bK = *(*float64)(unsafe.Add(a, uint32(b)+2656))
	bL = float64(0)
	if base.F64_gt(bK, bL)|base.F64_lt(bK, bL) == 1 {
		goto e
	}
	goto f
X:
	if aS == 0 {
		goto e
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ft
	cI = Fn10003(m, b+1456)
	a = m.M
	if cI == 0 {
		goto e
	}
	goto u
ap:
	l = base.I32_trunc_sat_f64_u(iE)
	goto aq
B:
	fw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fx
	Fn9162(m, b+2816, b+1440, 105168, 4077168)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	goto as
at:
	if aV == 0 {
		goto f
	}
	fA = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fB
	cN = Fn10003(m, b+1392)
	a = m.M
	if cN == 0 {
		goto f
	}
	goto e
v:
	fI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = fJ
	Fn10155(m, b+2816, b+1312, 130592, 4077312, 1)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aZ
	cS = Fn10129(m, b+1296, 127168, 4)
	a = m.M
	if cS == 0 {
		goto i
	}
	goto f
Y:
	if aY == 0 {
		goto i
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fH
	cQ = Fn10003(m, b+1328)
	a = m.M
	if cQ == 0 {
		goto i
	}
	goto v
A:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+3048))
	if cV != 72 {
		goto au
	}
	iG = *(*float64)(unsafe.Add(a, uint32(b)+3040))
	cW = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(iG))+12))
	if cW == 0 {
		goto av
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = a1
	Fn10157(m, b+2816, b+1168, 111680, 4077456)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = fS
	Fn10155(m, b+2960, b+1152, 214592, 4077528, 1)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = fY
	Fn9870(m, b+2816, b+1136, b+1120, b+1104)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = f0
aw:
	ga = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = gb
	goto g
an:
	if G == 0 {
		goto g
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fO
	cU = Fn10003(m, b+1264)
	a = m.M
	if cU == 0 {
		goto g
	}
	goto A
au:
	gc = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = gd
	Fn10157(m, b+2880, b+1248, 111680, 6231264)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	ge = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = gf
	Fn10155(m, b+2848, b+1232, 214592, 6231336, 1)
	a = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = gl
	Fn9870(m, b+2816, b+1216, b+1200, b+1184)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = gn
	goto g
av:
	f1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = f2
	Fn10155(m, b+3056, b+1088, 214592, 4077600, 1)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	o = Fn10049(m, c1, 72)
	a = m.M
	p = d + o
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = o + 16
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = f4
	Fn10109(m, o, aa, b+1072)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2624)) = base.F64_convert_i32_u(o)
	a3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = a3
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = f7
	Fn9301(m, b+2816, b+1056, b+1040)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = f9
	goto aw
ao:
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gE
	goto c
Z:
	g7 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = g8
	Fn10155(m, b+2816, b+896, 456192, 4077888, 1)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a8
	g9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ha
	Fn9881(m, b+2592, b+880, b+864)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	if 1 < uint64(ba+-1) {
		goto ax
	}
	bS = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	bT = float64(0)
	if base.F64_gt(bS, bT)|base.F64_lt(bS, bT) == 1 {
		goto C
	}
D:
	bp = 6
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bp
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = f
	bq = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bq
	br = 4691581343664963584
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = br
	bs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = f
	bt = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	Fn9118(m, b+2496, b+336, b+320, b+304, b+288)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	id = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ie
	Fn10015(m, b+272)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gY
	Fn10157(m, b+2880, b+256, 96720, 6231408)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	g4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g6
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g4
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g3
	Fn9876(m, b+3056, b+240, b+224, b+208, b+192)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	goto ad
w:
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gM
	Fn10157(m, b+2960, b+144, 96720, 4077816)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	gS = *(*int64)(unsafe.Add(a, uint32(l3)))
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gU
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gS
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gR
	Fn9876(m, b+2816, b+128, b+112, b+96, b+80)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = gW
	goto ac
ab:
	if a7 == 0 {
		goto x
	}
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gK
	db = Fn10003(m, b+160)
	a = m.M
	if db == 0 {
		goto x
	}
	goto w
C:
	hd = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = he
	Fn10155(m, b+2816, b+832, 214592, 4077960, 1)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = r
	bb = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = r
	if 1 < uint64(r+-1) {
		goto ay
	}
	bU = *(*float64)(unsafe.Add(a, uint32(b)+3072))
	bV = float64(0)
	if base.F64_gt(bU, bV)|base.F64_lt(bU, bV) == 1 {
		goto E
	}
l:
	ht = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hy
	Fn10155(m, b+2816, b+720, 435256, 4078176, 1)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2976)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = bf
	hz = int64(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = hz
	iK = *(*float64)(unsafe.Add(a, uint32(e)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+2960)) = iK
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	if 1 < uint64(bg+-1) {
		goto az
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	b0 = float64(0)
	if base.F64_gt(bZ, b0)|base.F64_lt(bZ, b0) == 1 {
		goto F
	}
G:
	ad = 0
	dr = Fn10106(m, ad, 2)
	a = m.M
	y = dr
	ae = ad
aA:
	*(*int32)(unsafe.Add(a, uint32(d+y))) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+2944)) = base.F64_convert_i32_u(y)
	bh = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2952)) = bh
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bh
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2968))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2944))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hG
	Fn9870(m, b+2880, b+672, b+656, b+640)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	hK = *(*int64)(unsafe.Add(a, uint32(l3)))
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hM
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hK
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hJ
	Fn9870(m, b+2896, b+624, b+608, b+592)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = bi
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	z = base.I32_wrap_i64(hN)
	if uint32(z+-80) < 12 {
		goto m
	}
	if z == 72 {
		goto m
	}
	if z == 195 {
		goto m
	}
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hP
	Fn9115(m, b+2864, b+576)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hR
	Fn10116(m, b+560)
	a = m.M
m:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = t
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = hT
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = t
	dv = Fn10154(m, b+544, b+528)
	a = m.M
	if dv != 0 {
		goto aB
	}
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hV
	Fn9207(m, b+2848, b+480)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
aC:
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	if hY != 0 {
		goto aD
	}
	iL = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	if base.I32_trunc_sat_f64_u(iL) == 0 {
		goto aE
	}
aD:
	Fn10117(m)
	a = m.M
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = h0
	Fn9116(m, b+2816, b+464)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
aE:
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bl
	Fn10157(m, b+2816, b+448, 434816, 4078248)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = J
	bn = 4683467085290930176
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = bn
	bo = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = J
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3040))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = h4
	Fn9876(m, b+2816, b+432, b+416, b+400, b+384)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = h6
	dB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if dB == 0 {
		goto aF
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ia
	Fn10004(m, l0, b+368, b+352)
	a = m.M
	goto c
ax:
	if ba == 0 {
		goto D
	}
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hc
	di = Fn10003(m, b+848)
	a = m.M
	if di == 0 {
		goto D
	}
	goto C
E:
	hh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hi
	Fn10155(m, b+3056, b+800, 102664, 4078032, 1)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = hm
	Fn9881(m, b+2576, b+784, b+768)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	if 1 < uint64(bc+-1) {
		goto aG
	}
	bW = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	bX = float64(0)
	x = base.F64_gt(bW, bX) | base.F64_lt(bW, bX) ^ 1
H:
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = 2
	L = base.F64_convert_i32_u(x)
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = L
	N = float64(0)
	if base.F64_gt(L, N)|base.F64_lt(L, N) != 0 {
		goto aH
	}
	hp = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = hq
	Fn10157(m, b+2976, b+736, 133880, 4078104)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	if bd == 0 {
		bY = N
		goto aI
	}
	iJ = *(*float64)(unsafe.Add(a, uint32(b)+2976))
	bY = base.F64_convert_i32_u(base.B2i32(bd != 7) | base.B2i32(base.I32_trunc_sat_f64_u(iJ) != 0))
aI:
	*(*int64)(unsafe.Add(a, uint32(b)+3000)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2992)) = bY
aH:
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+3080)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2992))
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = hs
	goto l
ay:
	if r == 0 {
		goto l
	}
	hf = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hg
	dk = Fn10003(m, b+816)
	a = m.M
	if dk == 0 {
		goto l
	}
	goto E
aG:
	if base.B2i32(bc == 0) != 0 {
		x = 1
		goto H
	}
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ho
	dn = Fn10003(m, b+752)
	a = m.M
	x = base.B2i32(dn == 0)
	goto H
F:
	ab = 0
	ac = Fn10106(m, ab, 2)
	a = m.M
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = hD
	Fn10109(m, ac, ab, b+688)
	a = m.M
	y = ac
	ae = 1
	goto aA
az:
	if bg == 0 {
		goto G
	}
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hB
	dq = Fn10003(m, b+704)
	a = m.M
	if dq == 0 {
		goto G
	}
	goto F
aB:
	bj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bj
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hX
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bj
	Fn9878(m, b+2848, b+512, b+496)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto aC
aF:
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2984))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2976))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ic
	goto c
ae:
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3056))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iv
	goto c
}
func Fn4849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var a7, a, a8, a9, d, o, j, ba, G, bb, x, bc, H, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, I, bq, J, K, br, bs int32
	var bt, L, y, N, O, e, z, P, bu, bv, Q, bw, A, bx, by, bz int32
	var R, S, bA, bB, bC, g, k, bD, bE, bF, bG, bH, bI, B, p, bJ int32
	var bK, bL, bM, T, bN, bO, bP, bQ, bR, bS, q, r, U, V, bT, bU int32
	var bV, bW, bX, W, bY, bZ, X, b0, b1, Y, b2, b3, b4, b5, b6, b7 int32
	var b8, b9, ca, cb, cc int32
	var c, Z, cd, ce, s, aa, ab, ac, ad, cf, cg, ch, ci, t, cj, ck int64
	var cl, cm, cn, co, cp, cq, cr, cs, ae, ct, cu, af, ag, C, D, cv int64
	var cw, cx, cy, cz, cA, ah, ai, aj, ak, cB, cC, cD, cE, u, cF, cG int64
	var cH, cI, cJ, cK, cL, cM, al, cN, cO, am, cP, cQ, cR, an, cS, cT int64
	var cU, cV, cW, cX, cY, ao, ap, aq, cZ, c0, ar, as, h, c1, c2, i int64
	var at, au, c3, c4, c5, c6, c7, c8, c9, av, aw, da, ax, db, E, F int64
	var ay, az, dc, dd, aA, de, aB, aC, aD, aE, df, dg, dh, di, dj, dk int64
	var aF, dl, dm, dn, do, dp, dq, dr, ds, dt, aG, aH, du, dv, dw, dx int64
	var dy, dz, dA, dB, l, aI, f, dC, dD, dE, dF, dG, dH, dI, dJ, dK int64
	var dL, aJ, aK, dM, dN, dO, dP, dQ, dR, dS, dT, aL, dU, dV, dW, dX int64
	var dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, aM, d9, aN, aO, ea int64
	var eb, n, aP, ec, ed, aQ, aR, ee, ef, eg, eh, ei, ej, v, ek, el int64
	var em, en, eo, ep, eq, er, es, et, aS, eu, ev, ew, ex, aT, aU, ey int64
	var ez, eA, eB, eC, eD, eE, eF, aV, aW, eG, eH, eI, eJ, eK, eL, w int64
	var eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ int64
	var e0, aX, aY, aZ, a0, a1, e1, a2, e2, a3, a4, e3, e4, e5, e6, e7 float64
	var a5, a6 float64
	a7 = m.G0
	a = a7 - 3920
	m.G0 = a
	if 33030144 <= uint32(a+1872) {
		goto m
	}
	a8 = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(a8-(a+1872)) < 131073 {
		goto m
	}
	Fn8678(m, a+1872)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
m:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = c
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	o = Fn10114(m, l1, 1)
	b = m.M
	j = d + o
	e0 = *(*float64)(unsafe.Add(b, uint32(l2)))
	*(*float64)(unsafe.Add(b, uint32(j)+8)) = e0
	Z = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*uint8)(unsafe.Add(b, uint32(j)+16)) = uint8(Z)
	if uint32(base.I32_wrap_i64(Z)) < 3 {
		goto w
	}
	Fn10056(m, o)
	b = m.M
w:
	cd = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = ce
	Fn10157(m, a+1632, a+1392, 611128, 5283960)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = s
	aX = *(*float64)(unsafe.Add(b, uint32(a)+1632))
	*(*float64)(unsafe.Add(b, uint32(a)+1856)) = aX
	if s == 0 {
		goto n
	}
	G = base.I32_trunc_sat_f64_u(aX)
	if s != 7 {
		goto x
	}
	if G == 0 {
		goto n
	}
x:
	bb = 0
	x = *(*int32)(unsafe.Add(b, _consts[2]))
	bc = Fn10113(m, x+7897, bb)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+1840)) = base.F64_convert_i32_u(bc)
	H = base.I32_wrap_i64(s)
	if H == 81 {
		goto y
	}
	if H != 72 {
		goto z
	}
	bd = *(*int32)(unsafe.Add(b, uint32(d+G)+12))
	if bd == 0 {
		goto A
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = aa
	Fn10157(m, a+1776, a+1232, 269488, 5284104)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = ac
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = ci
	Fn9870(m, a+1808, a+1216, a+1200, a+1184)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
B:
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = cq
o:
	al = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	if 1 < uint64(al+-1) {
		goto C
	}
	a0 = *(*float64)(unsafe.Add(b, uint32(a)+1824))
	a1 = float64(0)
	if base.F64_gt(a0, a1)|base.F64_lt(a0, a1) != 1 {
		goto c
	}
D:
	bX = *(*int32)(unsafe.Add(b, uint32(j)))
	W = d + bX
	e6 = *(*float64)(unsafe.Add(b, uint32(W)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(b, uint32(a)+1856)) = e6
	aM = int64(*(*uint8)(unsafe.Add(b, uint32(W)+uint32(_consts[4]))))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = aM
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = d9
	Fn10157(m, a+1632, a+1040, 178656, 5284752)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = aN
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = aN
	ea = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = eb
	Fn10157(m, a+1632, a+1024, 611128, 5284824)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = n
	aP = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = aP
	if n == 0 {
		goto E
	}
	e7 = *(*float64)(unsafe.Add(b, uint32(a)+1792))
	X = base.I32_trunc_sat_f64_u(e7)
	if n != 7 {
		goto p
	}
	if X != 0 {
		goto p
	}
E:
	Fn10017(m, 42, 97192)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
q:
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = cL
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = cM
	goto o
d:
	u = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = u
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = cI
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = u
	Fn9051(m, a+1632, a+1280, a+1264, a+1248)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = cJ
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = cK
	goto q
n:
	Fn10017(m, 42, 97192)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ah = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = ah
	Fn10157(m, a+1728, a+1120, 269488, 6284112)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = aj
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = cB
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = cC
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = cE
	Fn9870(m, a+1824, a+1104, a+1088, a+1072)
	b = m.M
	bl = m.ExcPending
	if bl != 0 {
		goto a
	}
	goto o
y:
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = cs
	Fn8778(m, a+1600, a+1376)
	b = m.M
	ae = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	if 1 < uint64(ae+-1) {
		goto F
	}
	aY = *(*float64)(unsafe.Add(b, uint32(a)+1600))
	aZ = float64(0)
	if base.F64_gt(aY, aZ)|base.F64_lt(aY, aZ) == 1 {
		goto r
	}
	goto d
A:
	t = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = t
	cj = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = cj
	ck = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = ck
	cl = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = cm
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = t
	Fn9187(m, a+1632, a+1168, a+1152, a+1136)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = co
	goto B
r:
	af = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = af
	Fn10157(m, a+1632, a+1344, 269488, 5284176)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = C
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = cx
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = cy
	Fn9870(m, a+1632, a+1328, a+1312, a+1296)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = cz
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = cA
	goto q
F:
	if ae == 0 {
		goto d
	}
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = cu
	bh = Fn10003(m, a+1360)
	b = m.M
	if bh == 0 {
		goto d
	}
	goto r
s:
	m.G0 = a + 3920
	return
c:
	bp = *(*int32)(unsafe.Add(b, uint32(j)))
	I = d + bp
	e1 = *(*float64)(unsafe.Add(b, uint32(I)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(b, uint32(a)+1856)) = e1
	am = int64(*(*uint8)(unsafe.Add(b, uint32(I)+uint32(_consts[4]))))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = am
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = cP
	Fn10157(m, a+1840, a+640, 178656, 5284248)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = cR
	J = 0
	K = Fn10106(m, J, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+K))) = J
	*(*float64)(unsafe.Add(b, uint32(a)+1808)) = base.F64_convert_i32_u(K)
	an = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = an
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = cT
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = cW
	Fn9870(m, a+1744, a+624, a+608, a+592)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = cX
	cY = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = cY
	Fn10157(m, a+1632, a+576, 611128, 5284320)
	b = m.M
	bs = m.ExcPending
	if bs != 0 {
		goto a
	}
	ao = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = ap
	a2 = *(*float64)(unsafe.Add(b, uint32(a)+1632))
	*(*float64)(unsafe.Add(b, uint32(a)+1856)) = a2
	aq = ap & 4294967295
	if aq == 72 {
		goto G
	}
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = cZ
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = c0
	Fn9115(m, a+1632, a+560)
	b = m.M
	bt = m.ExcPending
	if bt != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = ar
	Fn10116(m, a+544)
	b = m.M
G:
	L = base.I32_trunc_sat_f64_u(a2)
	y = d + L
	N = int32(*(*uint8)(unsafe.Add(b, _consts[3])))
	O = 0
	e = O
	z = O
b:
	if aq != 72 {
		goto H
	}
	P = *(*int32)(unsafe.Add(b, uint32(y)))
	if P <= e {
		goto e
	}
	if uint32(P) <= uint32(e) {
		goto f
	}
	bu = *(*int32)(unsafe.Add(b, uint32(y)+8))
	if uint32(bu) <= uint32(e) {
		goto f
	}
	bv = *(*int32)(unsafe.Add(b, uint32(y)+4))
	h = *(*int64)(unsafe.Add(b, uint32(d+bv+e<<3)))
	if h == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(h) {
		goto I
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = h
g:
	aw = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = aw
	da = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = da
	if base.I32_wrap_i64(aw) != 0 {
		goto J
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1568)) = base.F64_convert_i32_u(L)
	ax = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = ax
	db = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = db
	Fn9424(m, a+1792, a+480, e)
	b = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
J:
	g = e + 1
	k = a + 1792
h:
	E = *(*int64)(unsafe.Add(b, uint32(k)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = E
	F = *(*int64)(unsafe.Add(b, uint32(k)))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = E
	Fn10157(m, a+1632, a+464, 139696, 5284392)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = ay
	bE = Fn10129(m, a+448, 597280, 4)
	b = m.M
	if bE == 0 {
		goto K
	}
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = dc
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = dd
	Fn10157(m, a+1632, a+432, 130952, 5284464)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = aA
	de = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = de
	if base.I32_wrap_i64(aA) != 72 {
		goto L
	}
	e4 = *(*float64)(unsafe.Add(b, uint32(a)+1776))
	bG = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(e4))+12))
	if bG == 0 {
		goto M
	}
	aB = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = aB
	aC = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aB
	Fn10157(m, a+1696, a+352, 111680, 5284536)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	aD = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = aD
	aE = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = aE
	df = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = df
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = dh
	di = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = di
	Fn9870(m, a+1632, a+336, a+320, a+304)
	b = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = dk
N:
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = dr
	e = g
	goto b
C:
	if al == 0 {
		goto c
	}
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = cO
	bo = Fn10003(m, a+1056)
	b = m.M
	if bo != 0 {
		goto D
	}
	goto c
O:
	Fn10017(m, 42, 97192)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	av = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = av
	goto g
e:
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	if c5 != 0 {
		goto P
	}
	e3 = *(*float64)(unsafe.Add(b, uint32(a)+1840))
	if base.I32_trunc_sat_f64_u(e3) == 0 {
		goto Q
	}
P:
	Fn10117(m)
	b = m.M
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = c7
	Fn9116(m, a+1632, a+496)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
Q:
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(l0))) = c9
	goto s
H:
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1848))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1840))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = c2
	Fn9207(m, a+1760, a+528)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	e2 = *(*float64)(unsafe.Add(b, uint32(a)+1840))
	A = d + base.I32_trunc_sat_f64_u(e2)
	bx = *(*int32)(unsafe.Add(b, uint32(A)))
	if uint32(bx) < 3 {
		goto i
	}
	by = *(*int32)(unsafe.Add(b, uint32(A)+8))
	if uint32(by) <= 2 {
		goto i
	}
	bz = *(*int32)(unsafe.Add(b, uint32(A)+4))
	i = *(*int64)(unsafe.Add(b, uint32(d+bz)+16))
	if i == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(i) {
		goto R
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = i
j:
	au = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	if 1 < uint64(au+-1) {
		goto S
	}
	a3 = *(*float64)(unsafe.Add(b, uint32(a)+1552))
	a4 = float64(0)
	if base.F64_gt(a3, a4)|base.F64_lt(a3, a4) != 1 {
		g = e
		k = a + 1760
		goto h
	}
	goto e
I:
	if h&4398046511104 != 0 {
		Q = a + 1632
		*(*int64)(unsafe.Add(b, uint32(Q)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(Q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1632)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto g
i:
	at = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = at
	goto j
R:
	if i&4398046511104 != 0 {
		R = a + 1552
		*(*int64)(unsafe.Add(b, uint32(R)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(R))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1552)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto j
S:
	S = a + 1760
	if au == 0 {
		g = e
		k = S
		goto h
	}
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = c4
	bA = Fn10003(m, a+512)
	b = m.M
	if bA == 0 {
		g = e
		k = S
		goto h
	}
	goto e
K:
	dA = *(*int64)(unsafe.Add(b, uint32(a)+1744))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+1752))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = dB
	Fn10157(m, a+1632, a+256, 130952, 5284608)
	b = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = l
	aI = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = aI
	if l == 0 {
		goto t
	}
	e5 = *(*float64)(unsafe.Add(b, uint32(a)+1760))
	T = base.I32_trunc_sat_f64_u(e5)
	if l != 7 {
		goto T
	}
	if T == 0 {
		goto t
	}
T:
	if z&1 != 0 {
		goto U
	}
	bN = Fn10113(m, x+7899, o)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+1680)) = base.F64_convert_i32_u(bN)
U:
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = f
	bO = *(*int32)(unsafe.Add(b, uint32(j)))
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1680))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1688))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = dD
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = f
	dE = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = dE
	dF = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = dH
	Fn510(m, a+1632, a+240, bO, a+224, a+208, a+192, a+176)
	b = m.M
	bP = m.ExcPending
	if bP != 0 {
		goto a
	}
	dI = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = dJ
	if base.I32_wrap_i64(l) != 72 {
		goto V
	}
	bQ = *(*int32)(unsafe.Add(b, uint32(d+T)+12))
	if bQ == 0 {
		goto W
	}
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = dL
	Fn10157(m, a+1632, a+96, 111680, 5284680)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = aJ
	aK = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aJ
	dM = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = dP
	Fn9870(m, a+1632, a+80, a+64, a+48)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = dQ
	dR = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = dR
X:
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+1704))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+1696))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = d0
	e = g
	z = 1
	goto b
L:
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = dt
	Fn10157(m, a+1664, a+416, 111680, 6284184)
	b = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	aG = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = aG
	aH = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = aH
	du = *(*int64)(unsafe.Add(b, uint32(a)+1664))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1672))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = dx
	Fn9870(m, a+1632, a+400, a+384, a+368)
	b = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = dz
	e = g
	goto b
M:
	B = Fn10049(m, N, 72)
	b = m.M
	p = d + B
	*(*int64)(unsafe.Add(b, uint32(p)+16)) = -2190227162529792
	*(*int64)(unsafe.Add(b, uint32(p)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(p)+4)) = B + 16
	*(*int32)(unsafe.Add(b, uint32(p))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1520)) = base.F64_convert_i32_u(B)
	aF = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aF
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = dl
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = dn
	Fn9301(m, a+1632, a+288, a+272)
	b = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = dp
	goto N
t:
	goto O
V:
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = d2
	Fn10157(m, a+1648, a+160, 111680, 6284256)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d8
	Fn9870(m, a+1712, a+144, a+128, a+112)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	e = g
	z = 1
	goto b
W:
	q = Fn10049(m, N, 72)
	b = m.M
	r = d + q
	*(*int64)(unsafe.Add(b, uint32(r)+8)) = 2
	U = 16
	*(*int32)(unsafe.Add(b, uint32(r)+4)) = q + U
	V = 0
	*(*int32)(unsafe.Add(b, uint32(r))) = V
	dS = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = dT
	Fn10109(m, q, V, a+32)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(r))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1456)) = base.F64_convert_i32_u(q)
	aL = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aL
	dU = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a))) = dW
	Fn9301(m, a+1632, a+U, a)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = dY
	goto X
p:
	b1 = Fn10113(m, x+7898, o)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+1776)) = base.F64_convert_i32_u(b1)
	Y = base.I32_wrap_i64(n)
	if Y == 81 {
		goto Y
	}
	if Y != 72 {
		goto Z
	}
	b2 = *(*int32)(unsafe.Add(b, uint32(d+X)+12))
	if b2 == 0 {
		goto aa
	}
	ec = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = ed
	Fn10157(m, a+1632, a+864, 97256, 5284968)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = aQ
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = aQ
	ee = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = ee
	ef = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = eh
	Fn9870(m, a+1632, a+848, a+832, a+816)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	ei = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = ej
ab:
	eq = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = er
u:
	eU = *(*int64)(unsafe.Add(b, uint32(a)+1832))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = eU
	eV = *(*int64)(unsafe.Add(b, uint32(a)+1824))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+1856))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(a)+1864))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(a)+1760))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+1768))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = eZ
	Fn9870(m, l0, a+688, a+672, a+656)
	b = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto s
v:
	eS = *(*int64)(unsafe.Add(b, uint32(a)+1736))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = eS
	eT = *(*int64)(unsafe.Add(b, uint32(a)+1728))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = eT
	goto u
k:
	w = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = w
	eM = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = eP
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = w
	Fn9106(m, a+1632, a+912, a+896, a+880)
	b = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = eR
	goto v
Z:
	eE = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = eF
	Fn10157(m, a+1632, a+752, 97256, 6284328)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = aV
	aW = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = aV
	eG = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = eJ
	Fn9870(m, a+1632, a+736, a+720, a+704)
	b = m.M
	ca = m.ExcPending
	if ca != 0 {
		goto a
	}
	eK = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = eL
	goto u
Y:
	es = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = et
	Fn8778(m, a+1424, a+1008)
	b = m.M
	aS = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	if 1 < uint64(aS+-1) {
		goto ac
	}
	a5 = *(*float64)(unsafe.Add(b, uint32(a)+1424))
	a6 = float64(0)
	if base.F64_gt(a5, a6)|base.F64_lt(a5, a6) == 1 {
		goto l
	}
	goto k
aa:
	v = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = v
	ek = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = en
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = v
	Fn8733(m, a+1632, a+800, a+784, a+768)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	eo = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = ep
	goto ab
l:
	ew = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = ex
	Fn10157(m, a+1632, a+976, 97256, 5285040)
	b = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	aT = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = aT
	aU = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = aT
	ey = *(*int64)(unsafe.Add(b, uint32(a)+1808))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+1816))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+1776))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+1784))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = eB
	Fn9870(m, a+1632, a+960, a+944, a+928)
	b = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	eC = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = eD
	goto v
ac:
	if aS == 0 {
		goto k
	}
	eu = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = ev
	b6 = Fn10003(m, a+992)
	b = m.M
	if b6 == 0 {
		goto k
	}
	goto l
	goto l
}
func Fn5447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var cp, b, cq, cr, V, d, q, cs, r, H, ct, W, X, Y, cu, cv int32
	var cw, cx, Z, cy, cz, cA, s, cB, cC, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, t, u, aa, cL, cM, cN, cO, cP, ab, cQ, cR, e, cS, cT, cU int32
	var cV, cW, ac, I, cX, cY, l, J, cZ, c0, c1, c2, c3, ad, g, c4 int32
	var c5, ae, c6, c7, af, j, c8, c9, ag, da, db, dc, dd, de, df, dg int32
	var dh, di, dj, dk, dl, dm, dn, do, dp, ah, dq, ai, v, dr, w, K int32
	var ds, aj, ak, al, dt, du, dv, dw, am, an, ao, x, dx, y, L, dy int32
	var ap, aq, ar, dz, dA, dB, dC, dD, N, O, dE, dF, as, h, dG, dH int32
	var at, dI, dJ, au, k, dK, dL, av, dM, dN, dO, aw, z, dP, A, P int32
	var dQ, ax, ay, az, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, aA, f int32
	var d1, d2, aB, d3, d4, d5, aC, B, d6, C, Q, d7, aD, aE, aF, d8 int32
	var d9, ea, eb, ec, ed, ee, ef, aG, i, eg, eh, aH, ei, ej, ek int32
	var c, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, n, D, ex int64
	var ey, R, S, aI, aJ, E, aK, ez, eA, eB, eC, aL, aM, eD, eE, eF int64
	var eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV int64
	var eW, aN, eX, eY, eZ, e0, e1, e2, e3, aO, aP, e4, e5, e6, e7, e8 int64
	var e9, fa, fb, fc, fd, fe, ff, aQ, fg, fh, fi, fj, fk, fl, aR, aS int64
	var aT, F, fm, fn, fo, fp, aU, aV, aW, aX, aY, fq, fr, fs, ft, fu int64
	var aZ, a0, T, fv, a1, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, a2 int64
	var a3, a4, a5, a6, a7, fG, fH, o, a8, fI, fJ, a9, ba, fK, fL, fM int64
	var fN, fO, fP, fQ, bb, fR, fS, fT, fU, fV, bc, fW, fX, fY, fZ, f0 int64
	var f1, f2, f3, f4, f5, f6, bd, be, bf, G, f7, f8, f9, ga, bg, gb int64
	var gc, gd, bh, bi, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq int64
	var bj, bk, gr, gs, gt, gu, gv, gw, gx, gy, bl, bm, gz, gA, bn, bo int64
	var gB, gC, bp, gD, bq, br, gE, gF, gG, gH, gI, gJ, gK, gL, bs, bt int64
	var bu, bv, gM, gN, bw, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, bx int64
	var by, bz, bA, gY, gZ, bB, g0, g1, g2, g3, g4, g5, bC, bD, bE, bF int64
	var g6, g7, g8, bG, g9, ha, hb, hc, hd, he, hf, bH, hg, hh, hi, hj int64
	var hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, bI int64
	var bJ, bK, bL, hz, hA, bM, bN, bO, bP, hB, hC, bQ, bR, hD, hE, hF int64
	var hG, bS, bT, bU, bV, hH, hI, hJ, hK, bW, hL, hM, hN, hO, hP, hQ int64
	var hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, bX, bY, bZ, b0, h2 int64
	var h3, b1, b2, b3, b4, h4, h5, b5, b6, b7, b8, h6, h7, h8, b9, h9 int64
	var ia, ib, ic, id, ie, ig, ih, ii, ca int64
	var ij, ik, cb, cc, il, im, in, p, io, ip, iq, cd, ce, ir, cf, is float64
	var it, cg, iu, iv, iw, ix, iy, iz, iA, U, ch, ci, cj, iB, iC, ck float64
	var cl, iD, iE, cm, iF, iG, iH, cn, iI, iJ, iK, iL, iM, co, iN, iO float64
	_ = cx
	cp = m.G0
	b = cp - 4656
	m.G0 = b
	if 33030144 <= uint32(b+2608) {
		goto e
	}
	cq = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(cq-(b+2608)) < 131073 {
		goto e
	}
	Fn8678(m, b+2608)
	a = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
e:
	c = 0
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
	V = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	ij = *(*float64)(unsafe.Add(a, uint32(l2)))
	el = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if el == 7 {
		goto r
	}
	q = V
s:
	if q == 0 {
		r = V
		goto t
	}
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(d+q)+6)))
	r = cs
t:
	if r == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(d+r<<2&28)+uint32(_consts[53])))
	if int32(uint32(H)>>16) != r {
		goto f
	}
	ct = *(*int32)(unsafe.Add(a, uint32(d+q)+12))
	W = d + ct
	X = H & 65535
	Y = X << 3
	em = int64(*(*uint8)(unsafe.Add(a, uint32(W+X+Y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = em
	ik = *(*float64)(unsafe.Add(a, uint32(W+Y+H&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = ik
u:
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = es
	Fn10157(m, b+2544, b+2000, 111736, 5849448)
	a = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	et = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ew
	Fn9900(m, b+2576, b+1984, b+1968)
	a = m.M
	cw = m.ExcPending
	if cw != 0 {
		goto a
	}
	cb = *(*float64)(unsafe.Add(a, uint32(b)+2576))
	n = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	cx = base.B2i32(n == 0)
	if n == 0 {
		goto v
	}
	Z = base.I32_trunc_sat_f64_u(cb)
	if n != 7 {
		goto g
	}
	if Z != 0 {
		goto g
	}
v:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = D
	cy = Fn10129(m, b+1920, 680152, 5)
	a = m.M
	if cy != 0 {
		goto h
	}
	if n == 0 {
		goto w
	}
	ab = base.I32_trunc_sat_f64_u(cb)
x:
	if n != 7 {
		goto i
	}
	if ab != 0 {
		goto i
	}
w:
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = aQ
y:
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2552))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fl
	cR = Fn10129(m, b+1552, 128040, 3)
	a = m.M
	if cR == 0 {
		goto b
	}
	aR = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = aR
	p = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = p
	e = d + l1
	aS = int64(*(*uint8)(unsafe.Add(a, uint32(e)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = aS
	io = *(*float64)(unsafe.Add(a, uint32(e)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = io
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = p
	aT = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[54]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = aT
	ip = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[55])))
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = ip
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = aS
	fm = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fm
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = F
	fn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aT
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fp
	Fn9876(m, b+2256, b+1536, b+1520, b+1504, b+1488)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = aV
	aW = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = aW
	aX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = aU
	Fn9940(m, b+2352, b+1472, b+1456)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = p
	aY = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1120)))
	iq = *(*float64)(unsafe.Add(a, uint32(e)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = iq
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = aY
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fq
	Fn10157(m, b+2496, b+1440, 487464, 5850024)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = fu
	Fn10157(m, b+2256, b+1424, 268120, 5850096)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aZ
	Fn10157(m, b+2256, b+1408, 111736, 5850168)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = T
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = fv
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	cd = *(*float64)(unsafe.Add(a, uint32(b)+2352))
	ce = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	if T != 1 {
		goto z
	}
	l = base.B2i32(a1 == 1) & base.F64_eq(ce, cd)
c:
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = base.F64_convert_i32_s(l)
	J = Fn10106(m, 0, 2)
	a = m.M
	fE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fF
	Fn10157(m, b+2256, b+1328, 622176, 5850240)
	a = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = a3
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = a4
	a5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = a2
	Fn9878(m, b+2592, b+1312, b+1296)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	if a6 == 0 {
		goto A
	}
	if a6 != 7 {
		goto j
	}
	ir = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	if base.I32_trunc_sat_f64_u(ir) != 0 {
		goto j
	}
A:
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = a7
k:
	fI = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = fJ
	Fn10157(m, b+2256, b+1264, 622144, 5850384)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = a9
	Fn10157(m, b+2336, b+1248, 111736, 5850456)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = fL
B:
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = fN
	ad = 3
	Fn9120(m, b+2256, ad)
	a = m.M
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = fP
	is = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	g = d + base.I32_trunc_sat_f64_u(is)
	c4 = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(c4)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4688354277037441024
	it = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = it
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(fQ)
	c5 = 7
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(c5)
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(ad)
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	if ae != 0 {
		goto C
	}
	c6 = Fn10115(m, 840696)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = base.F64_convert_i32_u(c6)
	bb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bb
	fR = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = fT
	Fn9394(m, b+2256, b+1232, 2536944, b+1216)
	a = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
D:
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = fV
	Fn10112(m, J, 0, b+1200)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+J))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 72
	cg = base.F64_convert_i32_u(J)
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = cg
	af = 3
	Fn9120(m, b+2304, af)
	a = m.M
	iu = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	j = d + base.I32_trunc_sat_f64_u(iu)
	c8 = 195
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(c8)
	c9 = 18439
	*(*uint16)(unsafe.Add(a, uint32(j)+17)) = uint16(c9)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 4695468117269151744
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = cg
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(af)
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[57])))
	if ag != 0 {
		goto E
	}
	da = Fn10115(m, 840736)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_u(da)
	bc = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bc
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = fY
	Fn9394(m, b+2256, b+1184, 2537016, b+1168)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
F:
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = f6
	Fn9876(m, b+2256, b+1152, b+1136, b+1120, b+1104)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	bd = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bd
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = p
	be = int64(*(*uint8)(unsafe.Add(a, uint32(e)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = be
	iv = *(*float64)(unsafe.Add(a, uint32(e)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = iv
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = p
	bf = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[54]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bf
	iw = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[55])))
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = iw
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = be
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = G
	f8 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = f9
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bf
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ga
	Fn9876(m, b+2256, b+1088, b+1072, b+1056, b+1040)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	bg = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bg
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = gb
	if base.I32_wrap_i64(bg) != 72 {
		goto G
	}
	ix = *(*float64)(unsafe.Add(a, uint32(b)+2464))
	de = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(ix))+12))
	if de == 0 {
		goto H
	}
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gd
	Fn10157(m, b+2256, b+976, 212544, 5850528)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bh
	ge = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = gf
	Fn9881(m, b+2256, b+960, b+944)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = gh
I:
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = gn
b:
	gv = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = gw
	Fn10157(m, b+2560, b+912, 622144, 5850600)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = gy
	Fn10157(m, b+2256, b+896, 139696, 5850672)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bl
	dm = Fn10129(m, b+880, 268120, 5)
	a = m.M
	if dm != 0 {
		goto J
	}
	gz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = gA
	Fn10157(m, b+2256, b+864, 622144, 5850744)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bn
	Fn10157(m, b+2512, b+848, 139696, 5850816)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = gC
	dp = Fn10129(m, b+832, 622440, 12)
	a = m.M
	if dp == 0 {
		goto K
	}
J:
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = base.F64_convert_i32_u(l1)
	ah = d + l1
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(ah)+1120)))
	iy = *(*float64)(unsafe.Add(a, uint32(ah)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = iy
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bp
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gD
	Fn10157(m, b+2256, b+816, 487464, 5850888)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bq
	ai = 0
	iz = *(*float64)(unsafe.Add(a, uint32(l2)))
	gE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gE == 7 {
		goto L
	}
	v = ai
M:
	if v == 0 {
		w = ai
		goto N
	}
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(d+v)+6)))
	w = dr
N:
	if w == 0 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(d+w<<2&28)+uint32(_consts[58])))
	if int32(uint32(K)>>16) != w {
		goto l
	}
	ds = *(*int32)(unsafe.Add(a, uint32(d+v)+12))
	aj = d + ds
	ak = K & 65535
	al = ak << 3
	gF = int64(*(*uint8)(unsafe.Add(a, uint32(aj+ak+al&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = gF
	iA = *(*float64)(unsafe.Add(a, uint32(aj+al+K&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = iA
O:
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = gL
	Fn10157(m, b+2256, b+784, 622144, 5851032)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	bs = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bs
	Fn10157(m, b+2256, b+768, 142488, 5851104)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = bv
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gN
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bu
	Fn9886(m, b+2112, b+752, b+736)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	if 1 < uint64(bw+-1) {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 2
	U = float64(0)
	ch = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	am = base.F64_gt(ch, U) | base.F64_lt(ch, U)
	if am != 0 {
		goto Q
	}
	ci = float64(1)
R:
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = ci
	if am == 0 {
		goto d
	}
m:
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = g3
	O = Fn10106(m, 0, 2)
	a = m.M
	g4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = g5
	Fn10157(m, b+2256, b+608, 622144, 5851392)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bC
	Fn10157(m, b+2256, b+592, 128032, 5851464)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bE
	as = 3
	Fn9120(m, b+2256, as)
	a = m.M
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = g7
	iD = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	h = d + base.I32_trunc_sat_f64_u(iD)
	dG = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(dG)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4688354277037441024
	iE = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = iE
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(g8)
	dH = 7
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(dH)
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = 0
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(as)
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59])))
	if at != 0 {
		goto S
	}
	dI = Fn10115(m, 840832)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_convert_i32_u(dI)
	bG = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bG
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hb
	Fn9394(m, b+2256, b+576, 2537088, b+560)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
T:
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = hd
	Fn10112(m, O, 0, b+544)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+O))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = 72
	cm = base.F64_convert_i32_u(O)
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = cm
	au = 3
	Fn9120(m, b+2256, au)
	a = m.M
	he = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = hf
	iF = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	k = d + base.I32_trunc_sat_f64_u(iF)
	dK = 195
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(dK)
	dL = 18439
	*(*uint16)(unsafe.Add(a, uint32(k)+17)) = uint16(dL)
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 4695469422939209728
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(k)+40)) = cm
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(au)
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[60])))
	if av != 0 {
		goto U
	}
	dM = Fn10115(m, 840872)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = base.F64_convert_i32_u(dM)
	bH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bH
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hi
	Fn9394(m, b+2256, b+528, 2537160, b+512)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
V:
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2512))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2520))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = hq
	Fn9876(m, b+2256, b+496, b+480, b+464, b+448)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	aw = 0
	iG = *(*float64)(unsafe.Add(a, uint32(l2)))
	hr = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hr == 7 {
		goto W
	}
	z = aw
X:
	if z == 0 {
		A = aw
		goto Y
	}
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(d+z)+6)))
	A = dP
Y:
	if A == 0 {
		goto n
	}
	P = *(*int32)(unsafe.Add(a, uint32(d+A<<2&28)+uint32(_consts[61])))
	if int32(uint32(P)>>16) != A {
		goto n
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(d+z)+12))
	ax = d + dQ
	ay = P & 65535
	az = ay << 3
	hs = int64(*(*uint8)(unsafe.Add(a, uint32(ax+ay+az&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = hs
	iH = *(*float64)(unsafe.Add(a, uint32(ax+az+P&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = iH
Z:
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hy
	Fn10157(m, b+2256, b+416, 622144, 5851608)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bI
	Fn10157(m, b+2256, b+400, 142488, 5851680)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bK
	hz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = hA
	Fn10157(m, b+2256, b+384, 622144, 5851752)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bM
	Fn10157(m, b+2256, b+368, 268120, 5851824)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bO
	hB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = hC
	Fn10157(m, b+2256, b+352, 622144, 5851896)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bQ
	Fn10157(m, b+2400, b+336, 139696, 5851968)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hE
	dY = Fn10129(m, b+320, 622440, 12)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = 2
	cn = base.F64_convert_i32_s(dY)
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = cn
	hF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hG
	Fn10157(m, b+2256, b+304, 622144, 5852040)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bS
	Fn10157(m, b+2256, b+288, 598376, 5852112)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	bU = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bU
	aA = 4
	Fn9120(m, b+2256, aA)
	a = m.M
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = hI
	iI = *(*float64)(unsafe.Add(a, uint32(b)+2304))
	f = d + base.I32_trunc_sat_f64_u(iI)
	d1 = 195
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(d1)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4694089673285304320
	iJ = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = iJ
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*float64)(unsafe.Add(a, uint32(f)+40)) = cn
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(hJ)
	d2 = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(d2)
	iK = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	*(*float64)(unsafe.Add(a, uint32(f)+48)) = iK
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*uint8)(unsafe.Add(a, uint32(f)+19)) = uint8(hK)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(aA)
	aB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[62])))
	if aB != 0 {
		goto aa
	}
	d3 = Fn10115(m, 840912)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = base.F64_convert_i32_u(d3)
	bW = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bW
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hN
	Fn9394(m, b+2256, b+272, 2537232, b+256)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
ab:
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hT
	Fn9901(m, b+2256, b+240, b+224, b+208)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	aC = 0
	iL = *(*float64)(unsafe.Add(a, uint32(l2)))
	hU = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if hU == 7 {
		goto ac
	}
	B = aC
ad:
	if B == 0 {
		C = aC
		goto ae
	}
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(d+B)+6)))
	C = d6
ae:
	if C == 0 {
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d+C<<2&28)+uint32(_consts[63])))
	if int32(uint32(Q)>>16) != C {
		goto o
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(d+B)+12))
	aD = d + d7
	aE = Q & 65535
	aF = aE << 3
	hV = int64(*(*uint8)(unsafe.Add(a, uint32(aD+aE+aF&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = hV
	iM = *(*float64)(unsafe.Add(a, uint32(aD+aF+Q&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = iM
af:
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h1
	Fn10157(m, b+2256, b+176, 622144, 5852256)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	bX = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bX
	Fn10157(m, b+2256, b+160, 598376, 5852328)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2496)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = bZ
	h2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h3
	Fn10157(m, b+2256, b+144, 622144, 5852400)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b1
	Fn10157(m, b+2256, b+128, 268120, 5852472)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = b3
	h4 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h5
	Fn10157(m, b+2256, b+112, 622144, 5852544)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b5
	Fn10157(m, b+2256, b+96, 139696, 5852616)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b7
	ef = Fn10129(m, b+80, 622440, 12)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = 2
	co = base.F64_convert_i32_s(ef)
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = co
	aG = 3
	Fn9120(m, b+2256, aG)
	a = m.M
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = h7
	iN = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	i = d + base.I32_trunc_sat_f64_u(iN)
	eg = 195
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(eg)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 4683535255011852288
	iO = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = iO
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(h8)
	eh = 2
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(eh)
	*(*float64)(unsafe.Add(a, uint32(i)+40)) = co
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(aG)
	aH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[64])))
	if aH != 0 {
		goto ag
	}
	ei = Fn10115(m, 840960)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = base.F64_convert_i32_u(ei)
	b9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b9
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ib
	Fn9394(m, b+2256, b+64, 2537304, b+48)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
ah:
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b))) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ii
	Fn9901(m, b+2256, b+32, b+16, b)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
K:
	ca = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ca
	*(*int64)(unsafe.Add(a, uint32(l0))) = ca
	m.G0 = b + 4656
	return
a:
	return
r:
	q = base.I32_trunc_sat_f64_u(ij)
	goto s
f:
	en = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = eo
	Fn9162(m, b+2256, b+2016, 680136, 5849376)
	a = m.M
	cu = m.ExcPending
	if cu != 0 {
		goto a
	}
	goto u
i:
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = fh
	Fn10157(m, b+2528, b+1568, 139696, 5849952)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2536))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = fj
	goto y
h:
	aI = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = aI
	cc = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = cc
	s = d + l1
	aJ = int64(*(*uint8)(unsafe.Add(a, uint32(s)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = aJ
	il = *(*float64)(unsafe.Add(a, uint32(s)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = il
	*(*float64)(unsafe.Add(a, uint32(b)+2512)) = cc
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = E
	aK = int64(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[54]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = aK
	im = *(*float64)(unsafe.Add(a, uint32(s)+uint32(_consts[55])))
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = im
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aJ
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2528))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = E
	eA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eB = *(*int64)(unsafe.Add(a, uint32(l2)))
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = eA
	Fn9876(m, b+2480, b+1904, b+1888, b+1872, b+1856)
	a = m.M
	cB = m.ExcPending
	if cB != 0 {
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(b)+2488))
	if cC != 72 {
		goto ai
	}
	in = *(*float64)(unsafe.Add(a, uint32(b)+2480))
	cD = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(in))+12))
	if cD == 0 {
		goto aj
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aL
	Fn10157(m, b+2416, b+1744, 111680, 5849592)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = eG
	Fn10157(m, b+2384, b+1728, 268120, 5849664)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = eI
	Fn10157(m, b+2368, b+1712, 111736, 5849736)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = eO
	Fn9870(m, b+2448, b+1696, b+1680, b+1664)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
ak:
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = e3
	goto b
g:
	ex = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ey
	Fn10157(m, b+2256, b+1952, 139696, 5849520)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = R
	cA = Fn10129(m, b+1936, 680152, 5)
	a = m.M
	if cA == 0 {
		ab = Z
		goto x
	}
	goto h
ai:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aO
	Fn10157(m, b+2320, b+1840, 111680, 6312624)
	a = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = e7
	Fn10157(m, b+2288, b+1824, 268120, 6312696)
	a = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = e9
	Fn10157(m, b+2272, b+1808, 111736, 6312768)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = ff
	Fn9870(m, b+2464, b+1792, b+1776, b+1760)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	goto b
aj:
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2584))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = eQ
	Fn10157(m, b+2432, b+1648, 268120, 5849808)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = eS
	Fn10157(m, b+2256, b+1632, 111736, 5849880)
	a = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = eU
	cK = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	t = Fn10049(m, cK, 72)
	a = m.M
	u = d + t
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = t + 16
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = aa
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2424))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = eW
	Fn10109(m, t, aa, b+1616)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = base.F64_convert_i32_u(t)
	aN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = aN
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2488))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = eZ
	Fn9301(m, b+2256, b+1600, b+1584)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = e1
	goto ak
z:
	ac = base.I32_wrap_i64(a1)
	I = base.I32_wrap_i64(T)
	if I&-129 != 67 {
		goto al
	}
	if ac&-129 == 67 {
		fw = *(*int64)(unsafe.Add(a, uint32(b)+2456))
		*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fw
		fx = *(*int64)(unsafe.Add(a, uint32(b)+2448))
		*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fx
		fy = *(*int64)(unsafe.Add(a, uint32(b)+2352))
		*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fy
		fz = *(*int64)(unsafe.Add(a, uint32(b)+2360))
		*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fz
		cX = Fn10130(m, b+1360, b+1344)
		a = m.M
		l = cX
		goto c
	}
al:
	if I != ac {
		l = 0
		goto c
	}
	if I == 4 {
		fA = *(*int64)(unsafe.Add(a, uint32(b)+2456))
		*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fA
		fB = *(*int64)(unsafe.Add(a, uint32(b)+2448))
		*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fB
		fC = *(*int64)(unsafe.Add(a, uint32(b)+2352))
		*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fC
		fD = *(*int64)(unsafe.Add(a, uint32(b)+2360))
		*(*int64)(unsafe.Add(a, uint32(b)+1384)) = fD
		cY = Fn10146(m, b+1392, b+1376)
		a = m.M
		l = base.B2i32(cY == 0)
		goto c
	}
	l = base.B2i32(base.I32_trunc_sat_f64_u(ce) == base.I32_trunc_sat_f64_u(cd))
	goto c
j:
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = fH
	Fn10157(m, b+2256, b+1280, 128032, 5850312)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = o
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = o
	if o == 0 {
		goto k
	}
	cf = *(*float64)(unsafe.Add(a, uint32(b)+2400))
	if o != 7 {
		goto am
	}
	if base.I32_trunc_sat_f64_u(cf) == 0 {
		goto k
	}
am:
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = cf
	goto B
C:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(ae)
	goto D
E:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(ag)
	goto F
G:
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = gq
	Fn10157(m, b+2256, b+1024, 212544, 6312840)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bj
	gr = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gs
	Fn9881(m, b+2256, b+1008, b+992)
	a = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2448)) = gu
	goto b
H:
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2472))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = gj
	Fn8734(m, b+2256, b+928)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = gl
	goto I
L:
	v = base.I32_trunc_sat_f64_u(iz)
	goto M
l:
	gG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = gH
	Fn9162(m, b+2256, b+800, 680136, 5850960)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	goto O
d:
	ao = 0
	iB = *(*float64)(unsafe.Add(a, uint32(l2)))
	gQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if gQ == 7 {
		goto an
	}
	x = ao
ao:
	if x == 0 {
		y = ao
		goto ap
	}
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(d+x)+6)))
	y = dx
ap:
	if y == 0 {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(d+y<<2&28)+uint32(_consts[65])))
	if int32(uint32(L)>>16) != y {
		goto p
	}
	dy = *(*int32)(unsafe.Add(a, uint32(d+x)+12))
	ap = d + dy
	aq = L & 65535
	ar = aq << 3
	gR = int64(*(*uint8)(unsafe.Add(a, uint32(ap+aq+ar&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = gR
	iC = *(*float64)(unsafe.Add(a, uint32(ap+ar+L&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = iC
aq:
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gX
	Fn10157(m, b+2256, b+688, 622144, 5851248)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bx
	Fn10157(m, b+2256, b+672, 598376, 5851320)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = bA
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2408))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = gZ
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bz
	Fn9886(m, b+2096, b+656, b+640)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	if 1 < uint64(bB+-1) {
		goto ar
	}
	ck = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	cl = float64(0)
	N = base.F64_gt(ck, cl) | base.F64_lt(ck, cl) ^ 1
q:
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = base.F64_convert_i32_u(N)
	goto m
P:
	if bw != 0 {
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = 4607182418800017408
	goto d
Q:
	ci = U
	goto R
as:
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gP
	an = Fn10003(m, b+720)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = 2
	if an != 0 {
		goto at
	}
	cj = float64(1)
au:
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = cj
	if an != 0 {
		goto m
	}
	goto d
at:
	cj = float64(0)
	goto au
an:
	x = base.I32_trunc_sat_f64_u(iB)
	goto ao
p:
	gS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gT
	Fn9162(m, b+2256, b+704, 680136, 5851176)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	goto aq
ar:
	if base.B2i32(bB == 0) != 0 {
		N = 1
		goto q
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = g1
	dD = Fn10003(m, b+624)
	a = m.M
	N = base.B2i32(dD == 0)
	goto q
S:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(at)
	goto T
U:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(av)
	goto V
W:
	z = base.I32_trunc_sat_f64_u(iG)
	goto X
n:
	ht = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hu
	Fn9162(m, b+2256, b+432, 680136, 5851536)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	goto Z
aa:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(aB)
	goto ab
ac:
	B = base.I32_trunc_sat_f64_u(iL)
	goto ad
o:
	hW = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hX
	Fn9162(m, b+2256, b+192, 680136, 5852184)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	goto af
ag:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(aH)
	goto ah
}

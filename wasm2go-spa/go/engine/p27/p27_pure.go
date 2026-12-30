package p27

import (
	base "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/p26"
	"math"
	"unsafe"
)

func Fn27(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var e, aj, ak, by, bz, al, am, bA, bB, bC, bD, an, ao, bE, bF, ap int64
	var bG, bH, aq, ar, as, at, bI, bJ, bK, au, bL, bM, bN, bO, bP, bQ int64
	var bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, av int64
	var n, aw, ax, b6, b7, b8, b9, ca, cb, cc, ay, cd, ce, cf, cg, az int64
	var aA, ch, ci, cj, ck, aB, aC, cl, cm, cn, aD, co, cp, cq, cr, cs int64
	var ct, cu, cv, cw, g, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH int64
	var cI, cJ, cK, cL, cM, aE, w, cN, cO, cP, aF, cQ, cR, cS, cT, aG int64
	var cU, cV, cW, cX, cY, cZ, aH, aI, aJ, aK, c0, c1, c2, c3, c4, c5 int64
	var c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl int64
	var dm, dn, do, dp, aL, dq, dr, ds, aM, o, aN, aO, dt, du, dv, dw int64
	var dx, dy, dz, dA, dB, h, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL int64
	var dM, dN, dO, dP, dQ, dR, dS, dT, aP, aQ, aR, dU, aS, dV, dW, dX int64
	var dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, i, d8, d9, ea, eb, ec int64
	var ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, aT int64
	var aU, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG int64
	var eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW int64
	var eX, eY, eZ, e0, e1, e2, e3, e4, e5, aV, aW, e6, e7, e8, e9, fa int64
	var fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq int64
	var fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD int64
	var fE, b, x, aX, aY, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP int32
	var C, D, E, fQ, fR, q, fS, fT, c, aZ, F, fU, fV, fW, a0, fX int32
	var fY, p, f, G, a1, y, a2, fZ, a3, H, a4, z, a5, f0, a6, a7 int32
	var a8, u, r, f1, j, a9, ba, f2, A, f3, f4, f5, f6, f7, f8, f9 int32
	var I, J, K, ga, bb, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl int32
	var gm, gn, L, N, O, gp, gq, gr, bc, s, gs, gt, d, bd, P, gu int32
	var gv, gw, be, gx, gy, gz, gA, gB, gC, gD, gE, Q, R, S, gF, bf int32
	var bg, v, t, gG, k, bh, bi, gH, B, T, bj, gI, gJ, gK, gL, gM int32
	var gN, gO, gP, U, V, W, gQ, gR, gS, X, Y, Z, gT, gU, gV, gW int32
	var gX, gY, aa, ab, ac, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9 int32
	var ha, hb, hc, hd, ad, ae, af, he, hf int32
	var bk, bl, bm, hg, hh, hi, hj, bn, hk, bo, ag, bp, ah, l, ai, bq float64
	var br, hl, hm, hn, ho, hp, hq, hr, bs, bt, bu, bv, hs, ht, hu, bw float64
	var bx, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG float64
	_, _, _ = f6, gB, gM
	e = 0
	fE = m.G0
	b = fE - 2176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = e
	aj = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	ak = aj & 4294967295
	x = base.I32_wrap_i64(aj)
	aX = x & -129
	if aX != 67 {
		goto D
	}
	by = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bz
	aY = 0
	fF = Fn2593(m, b+1664, aY, aY)
	a = m.M
	if fF != 0 {
		goto e
	}
	bk = base.F64_convert_i32_u(l2)
	if (base.I32_wrap_i64(ak)|128)&255 == 195 {
		bl = bk
		goto p
	}
	al = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = al
	am = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = am
	bA = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = al
	Fn1127(m, b+2096, b+224, b+208)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	bm = bk
E:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = an
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ao
	bE = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = bF
	Fn1168(m, b+2160, b+192, b+176)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	hg = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	bG = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bH
	Fn2612(m, b+2080, b+160, 88000, 1130120)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	fJ = *(*int32)(unsafe.Add(a, _consts[0]))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ+base.I32_trunc_sat_f64_u(bm))))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = hg
	aq = 4618441417868443648
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = aq
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ap
	as = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ap
	at = 7
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = at
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bK
	Fn755(m, b+2160, fK, b+144, b+128, b+112, b+96)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = au
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = bL
	if base.I32_wrap_i64(au) == 0 {
		goto F
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bP
	Fn1531(m, b+2160, b+80, 88040, b+64, 1125008, 1)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(l6))) = bR
	fN = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if fN == 0 {
		goto G
	}
	bS = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bV
	Fn1531(m, b+2064, b+48, 4488, b+32, 1130192, 1)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	fP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fP == 0 {
		goto H
	}
	bW = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bZ
	C = b + 16
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if D < 6 {
		goto q
	}
	if D&2147483519 == 67 {
		goto q
	}
	hh = *(*float64)(unsafe.Add(a, uint32(C)))
	if base.B2i32(D != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hh) != 0) != 0 {
		E = C
		goto I
	}
q:
	E = b
I:
	b0 = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b1
b:
	m.G0 = b + 2176
	return
J:
	Fn2501(m, 42, 67560)
	a = m.M
	hf = m.ExcPending
	if hf != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn2501(m, 42, 67560)
	a = m.M
	he = m.ExcPending
	if he != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if base.F64_eq(bn, float64(0)) != 0 {
		goto f
	}
	if ak != 7 {
		goto L
	}
	hk = *(*float64)(unsafe.Add(a, uint32(l6)))
	if base.I32_trunc_sat_f64_u(hk) == 0 {
		goto f
	}
L:
	cb = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = cc
	Fn2612(m, b+2096, b+1648, 68240, 1130264)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	f = p + l2
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	bo = base.F64_convert_i32_u(G)
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 37
	a1 = p + G
	ag = *(*float64)(unsafe.Add(a, uint32(a1)+2520))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+2528)))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = base.I64_extend_i32_u(y)
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = ag
	bp = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	if ay != 1 {
		goto M
	}
	if y != 1 {
		goto g
	}
	if base.F64_eq(bp, ag) != 0 {
		goto h
	}
g:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	H = a3
	ah = base.F64_convert_i32_u(a3)
N:
	l = base.F64_convert_i32_u(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = ah
	az = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = az
	a4 = p + H
	ai = *(*float64)(unsafe.Add(a, uint32(a4)+248))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = base.I64_extend_i32_u(z)
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = ai
	bq = *(*float64)(unsafe.Add(a, uint32(b)+2096))
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	if aA != 1 {
		goto O
	}
	if z != 1 {
		goto i
	}
	if base.F64_eq(bq, ai) != 0 {
		goto j
	}
i:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	a7 = a6
	br = base.F64_convert_i32_u(a6)
P:
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = br
	aB = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = aB
	a8 = p + a7
	hl = *(*float64)(unsafe.Add(a, uint32(a8)+344))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = hl
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(a8)+352)))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = aC
	cl = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aC
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cn
	u = b + 1152
	r = b + 1136
	f1 = m.G0
	j = f1 - 32
	m.G0 = j
	aD = *(*int64)(unsafe.Add(a, uint32(u)+8))
	if aD != 1 {
		goto Q
	}
	co = *(*int64)(unsafe.Add(a, uint32(r)+8))
	hm = *(*float64)(unsafe.Add(a, uint32(u)))
	hn = *(*float64)(unsafe.Add(a, uint32(r)))
	A = base.B2i32(co == 1) & base.F64_eq(hm, hn)
k:
	m.G0 = j + 32
	if A == 0 {
		goto R
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(f)))
	ct = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = cu
	Fn105(m, b+2160, f3, b+1120)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(l6))) = cw
	f5 = *(*int32)(unsafe.Add(a, _consts[1]))
	f6 = Fn2579(m, f5+359, l2)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = g
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cE
	Fn27(m, b+2080, b+1104, l2, b+1088, b+1072, b+1056, b+1040, b+1024)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f9 == 0 {
		goto S
	}
	cF = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cI
	I = b + 1008
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if J < 6 {
		goto s
	}
	if J&2147483519 == 67 {
		goto s
	}
	hq = *(*float64)(unsafe.Add(a, uint32(I)))
	if base.B2i32(J != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hq) != 0) != 0 {
		K = I
		goto T
	}
s:
	K = b + 992
T:
	cJ = *(*int64)(unsafe.Add(a, uint32(K)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cK
	goto b
U:
	b4 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = b5
	q = b + 1936
	fS = 0
	fT = m.G0
	c = fT - 48
	m.G0 = c
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	hi = *(*float64)(unsafe.Add(a, uint32(b+1696)))
	F = aZ + base.I32_trunc_sat_f64_u(hi)
	fU = *(*int32)(unsafe.Add(a, uint32(F)))
	if fU == fS {
		goto V
	}
	fV = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if fV != 0 {
		goto W
	}
V:
	av = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = av
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = av
c:
	ax = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ax
	b6 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = b6
	a0 = base.I32_wrap_i64(ax)
	if a0 == 33 {
		goto X
	}
	if a0 != 6 {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(q))) = 4665034322607079424
t:
	m.G0 = c + 48
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = ca
	fX = Fn2593(m, b+1680, 7576, 6)
	a = m.M
	bn = base.F64_convert_i32_s(fX)
	goto r
G:
	Fn2501(m, 42, 67560)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	Fn2501(m, 42, 67560)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bn = base.F64_convert_i32_u(base.B2i32(2 < uint32(x&-5)) & base.B2i32(aX != 67))
	goto r
Z:
	if x == 33 {
		goto U
	}
	goto e
p:
	bC = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = bD
	bm = bl
	goto E
D:
	switch x + -1 {
	case 0, 3:
		goto aa
	case 1, 2:
		goto e
	default:
		goto Z
	}
a:
	return
aa:
	bl = base.F64_convert_i32_u(l2)
	goto p
H:
	b2 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b3
	goto b
W:
	fW = *(*int32)(unsafe.Add(a, uint32(F)+4))
	n = *(*int64)(unsafe.Add(a, uint32(aZ+fW)))
	if n == 0 {
		aw = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = aw
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = aw
		goto c
	}
	if !(18444492273895866367 < uint64(n)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = n
		goto c
	}
	if n&4398046511104 != 0 {
		Fn2482(m, c+32, n)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto c
Y:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(q))) = 4665051914793123840
	goto t
X:
	b7 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = b8
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 195
	hj = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(hj))
	goto t
h:
	eU = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = eV
	Fn2612(m, b+2080, b+1600, 68448, 1130336)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = eZ
	Fn2612(m, b+2048, b+1584, 68296, 1130408)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = e3
	Fn2612(m, b+2016, b+1568, 67544, 1130480)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = e5
	Fn2612(m, b+2000, b+1552, 88000, 1130552)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = aV
	aW = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = aW
	g4 = *(*int32)(unsafe.Add(a, uint32(f)))
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aW
	fe = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = ff
	Fn757(m, b+2160, g4, b+1536, b+1520, b+1504, b+1488, b+1472, b+1456)
	a = m.M
	g5 = m.ExcPending
	if g5 != 0 {
		goto a
	}
	fg = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(l7)+8)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(l7))) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = fj
	Fn2612(m, b+2160, b+1440, 67544, 1118384)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = fl
	Fn2612(m, b+2144, b+1424, 68440, 1118456)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	fm = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = fn
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+2152))
	if g8 != 0 {
		goto u
	}
	hF = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.I32_trunc_sat_f64_u(hF) != 0 {
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = 0
u:
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+2168))
	if g9 == 0 {
		goto K
	}
	fo = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = fr
	Fn1531(m, b+2128, b+1408, 68440, b+1392, 1118528, 1)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
	hb = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if hb == 0 {
		goto J
	}
	fs = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fv
	Fn1531(m, b+2160, b+1376, 4488, b+1360, 1130624, 1)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	hd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if hd == 0 {
		goto ab
	}
	fw = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = fz
	ad = b + 1344
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if ae < 6 {
		goto v
	}
	if ae&2147483519 == 67 {
		goto v
	}
	hG = *(*float64)(unsafe.Add(a, uint32(ad)))
	if base.B2i32(ae != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hG) != 0) != 0 {
		af = ad
		goto ac
	}
v:
	af = b + 1328
ac:
	fA = *(*int64)(unsafe.Add(a, uint32(af)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fB
	goto b
j:
	ew = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ez
	Fn2612(m, b+2064, b+1280, 88000, 1130696)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	gU = *(*int32)(unsafe.Add(a, uint32(f)))
	eA = *(*int64)(unsafe.Add(a, uint32(l6)))
	eB = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eA
	eD = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eF
	Fn758(m, b+2160, gU, b+1264, b+1248, b+1232)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(l6))) = eH
	gW = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if gW == 0 {
		goto ad
	}
	eI = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = eL
	Fn1531(m, b+2048, b+1216, 4488, b+1200, 1130768, 1)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	gY = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gY == 0 {
		goto ae
	}
	eM = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = eP
	aa = b + 1184
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if ab < 6 {
		goto w
	}
	if ab&2147483519 == 67 {
		goto w
	}
	hE = *(*float64)(unsafe.Add(a, uint32(aa)))
	if base.B2i32(ab != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hE) != 0) != 0 {
		ac = aa
		goto af
	}
w:
	ac = b + 1168
af:
	eQ = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eR
	goto b
f:
	gS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gS == 0 {
		goto ag
	}
	aT = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = aT
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aT
	es = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = et
	X = b + 256
	Y = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if Y < 6 {
		goto x
	}
	if Y&2147483519 == 67 {
		goto x
	}
	hD = *(*float64)(unsafe.Add(a, uint32(X)))
	if base.B2i32(Y != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hD) != 0) != 0 {
		Z = X
		goto ah
	}
x:
	Z = b + 240
ah:
	eu = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ev
	goto b
M:
	a2 = base.I32_wrap_i64(ay)
	if a2&-129 != 67 {
		goto ai
	}
	if y&127 == 67 {
		goto aj
	}
ai:
	if a2 != y {
		H = G
		ah = bo
		goto N
	}
	if base.I32_trunc_sat_f64_u(bp) != base.I32_trunc_sat_f64_u(ag) {
		goto g
	}
	goto h
aj:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cg
	fZ = Fn2594(m, b+1632, b+1616)
	a = m.M
	if fZ != 0 {
		goto h
	}
	goto g
O:
	a5 = base.I32_wrap_i64(aA)
	if a5&-129 != 67 {
		goto ak
	}
	if z&127 == 67 {
		goto al
	}
ak:
	if a5 != z {
		a7 = H
		br = ah
		goto P
	}
	if base.I32_trunc_sat_f64_u(bq) != base.I32_trunc_sat_f64_u(ai) {
		goto i
	}
	goto j
al:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ck
	f0 = Fn2594(m, b+1312, b+1296)
	a = m.M
	if f0 != 0 {
		goto j
	}
	goto i
R:
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = l
	ga = *(*int32)(unsafe.Add(a, uint32(f)))
	bb = p + ga
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(bb)+944)))
	hr = *(*float64)(unsafe.Add(a, uint32(bb)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = hr
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = w
	cN = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cP
	Fn1682(m, b+1856, b+976, b+960, b+944)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	if 1 < uint64(aF+-1) {
		goto am
	}
	bs = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	bt = float64(0)
	if base.F64_gt(bs, bt)|base.F64_lt(bs, bt) != 1 {
		goto l
	}
m:
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = l
	cW = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cZ
	Fn2612(m, b+2032, b+880, 88000, 1130840)
	a = m.M
	gg = m.ExcPending
	if gg != 0 {
		goto a
	}
	gh = *(*int32)(unsafe.Add(a, uint32(f)))
	aH = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aH
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = aI
	aJ = 4619567317775286272
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = aJ
	aK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aK
	c0 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	c1 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = c0
	c2 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	c3 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c2
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c5
	Fn755(m, b+2112, gh, b+864, b+848, b+832, b+816)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	gj = *(*int32)(unsafe.Add(a, uint32(b)+2120))
	if gj == 0 {
		goto an
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c9
	Fn1531(m, b+2144, b+800, 88040, b+784, 1119464, 1)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(l6)+8)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(l6))) = db
	gl = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if gl == 0 {
		goto ao
	}
	dc = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = df
	Fn1531(m, b+2016, b+768, 4488, b+752, 1130912, 1)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	gn = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gn == 0 {
		goto ap
	}
	dg = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dj
	L = b + 736
	N = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if N < 6 {
		goto y
	}
	if N&2147483519 == 67 {
		goto y
	}
	hs = *(*float64)(unsafe.Add(a, uint32(L)))
	if base.B2i32(N != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hs) != 0) != 0 {
		O = L
		goto aq
	}
y:
	O = b + 720
aq:
	dk = *(*int64)(unsafe.Add(a, uint32(O)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dl
	goto b
Q:
	a9 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ba = base.I32_wrap_i64(aD)
	if ba&-129 != 67 {
		goto ar
	}
	if a9&-129 == 67 {
		cp = *(*int64)(unsafe.Add(a, uint32(u)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+24)) = cp
		cq = *(*int64)(unsafe.Add(a, uint32(u)))
		*(*int64)(unsafe.Add(a, uint32(j)+16)) = cq
		cr = *(*int64)(unsafe.Add(a, uint32(r)))
		*(*int64)(unsafe.Add(a, uint32(j))) = cr
		cs = *(*int64)(unsafe.Add(a, uint32(r)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = cs
		f2 = Fn2594(m, j+16, j)
		a = m.M
		A = f2
		goto k
	}
ar:
	if ba != a9 {
		A = 0
		goto k
	}
	ho = *(*float64)(unsafe.Add(a, uint32(u)))
	hp = *(*float64)(unsafe.Add(a, uint32(r)))
	A = base.B2i32(base.I32_trunc_sat_f64_u(ho) == base.I32_trunc_sat_f64_u(hp))
	goto k
S:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cM
	goto b
n:
	do = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dp
	Fn2612(m, b+2160, b+704, 31232, 1130984)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = aL
	dq = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = dq
	bc = base.I32_wrap_i64(aL)
	if bc != 33 {
		goto as
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ds
	s = b + 1808
	gs = 0
	gt = m.G0
	d = gt - 48
	m.G0 = d
	bd = *(*int32)(unsafe.Add(a, _consts[0]))
	ht = *(*float64)(unsafe.Add(a, uint32(b+688)))
	P = bd + base.I32_trunc_sat_f64_u(ht)
	gu = *(*int32)(unsafe.Add(a, uint32(P)))
	if gu == gs {
		goto at
	}
	gv = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if gv != 0 {
		goto au
	}
at:
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aM
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aM
d:
	aO = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aO
	dt = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dt
	be = base.I32_wrap_i64(aO)
	if be == 33 {
		goto av
	}
	if be != 6 {
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(s))) = 4665034322607079424
z:
	m.G0 = d + 48
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dx
	gx = Fn2593(m, b+672, 7560, 8)
	a = m.M
	bx = base.F64_convert_i32_s(gx)
ax:
	if base.F64_eq(bx, float64(0)) != 0 {
		goto ay
	}
	dy = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = l
	gy = *(*int32)(unsafe.Add(a, uint32(f)))
	dA = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dB
	Fn314(m, b+2048, gy, b+400)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	gA = *(*int32)(unsafe.Add(a, _consts[1]))
	gB = Fn2579(m, gA+359, l2)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	dF = *(*int64)(unsafe.Add(a, uint32(l5)))
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dE
	dI = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dJ
	Fn27(m, b+2032, b+384, l2, b+368, b+352, b+336, b+320, b+304)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	gE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gE == 0 {
		goto az
	}
	dK = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dN
	Q = b + 288
	R = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if R < 6 {
		goto A
	}
	if R&2147483519 == 67 {
		goto A
	}
	hv = *(*float64)(unsafe.Add(a, uint32(Q)))
	if base.B2i32(R != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hv) != 0) != 0 {
		S = Q
		goto aA
	}
A:
	S = b + 272
aA:
	dO = *(*int64)(unsafe.Add(a, uint32(S)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dP
	goto b
l:
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = l
	gd = *(*int32)(unsafe.Add(a, uint32(f)))
	cS = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cT
	Fn359(m, b+1824, gd, b+912)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	if 1 < uint64(aG+-1) {
		goto aB
	}
	bu = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	bv = float64(0)
	if base.F64_gt(bu, bv)|base.F64_lt(bu, bv) == 1 {
		goto m
	}
	goto n
am:
	if aF == 0 {
		goto l
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cR
	gc = Fn2487(m, b+928)
	a = m.M
	if gc != 0 {
		goto m
	}
	goto l
aB:
	if aG == 0 {
		goto n
	}
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cV
	gf = Fn2487(m, b+896)
	a = m.M
	if gf == 0 {
		goto n
	}
	goto m
ao:
	Fn2501(m, 42, 67560)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
an:
	Fn2501(m, 42, 67560)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	dm = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dn
	goto b
as:
	if bc == 6 {
		goto aC
	}
	bw = float64(0)
aD:
	bx = bw
	goto ax
au:
	gw = *(*int32)(unsafe.Add(a, uint32(P)+4))
	o = *(*int64)(unsafe.Add(a, uint32(bd+gw)))
	if o == 0 {
		aN = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = aN
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = aN
		goto d
	}
	if !(18444492273895866367 < uint64(o)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = o
		goto d
	}
	if o&4398046511104 != 0 {
		Fn2482(m, d+32, o)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto d
aw:
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(s))) = 4665051914793123840
	goto z
av:
	du = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = du
	dv = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = dv
	Fn1283(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 195
	hu = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(hu))
	goto z
aC:
	bw = float64(1)
	goto aD
ay:
	dS = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dT
	Fn2612(m, b+2160, b+656, 68240, 1131056)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = aQ
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_convert_i32_u(bf)
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 37
	bg = p + bf
	hw = *(*float64)(unsafe.Add(a, uint32(bg)+264))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = hw
	aR = int64(*(*uint8)(unsafe.Add(a, uint32(bg)+272)))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aR
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dU
	v = b + 640
	t = b + 624
	gG = m.G0
	k = gG - 32
	m.G0 = k
	aS = *(*int64)(unsafe.Add(a, uint32(v)+8))
	if aS != 1 {
		goto aE
	}
	dV = *(*int64)(unsafe.Add(a, uint32(t)+8))
	hx = *(*float64)(unsafe.Add(a, uint32(v)))
	hy = *(*float64)(unsafe.Add(a, uint32(t)))
	B = base.B2i32(dV == 1) & base.F64_eq(hx, hy)
o:
	m.G0 = k + 32
	if B == 0 {
		goto aF
	}
	d0 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = d1
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = l
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	bj = p + T
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+2144)))
	if gI != 7 {
		goto B
	}
	hB = *(*float64)(unsafe.Add(a, uint32(bj)+2136))
	if base.I32_trunc_sat_f64_u(hB) != 0 {
		goto B
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d3
	Fn103(m, b+2160, T, b+608)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
B:
	d4 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d7
	Fn270(m, b+2032, T, b+592, b+576)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	gL = *(*int32)(unsafe.Add(a, _consts[1]))
	gM = Fn2579(m, gL+359, l2)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = i
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	eb = *(*int64)(unsafe.Add(a, uint32(l5)))
	ec = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ed
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ea
	ee = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ef
	Fn27(m, b+2016, b+560, l2, b+544, b+528, b+512, b+496, b+480)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	gP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gP == 0 {
		goto aG
	}
	eg = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ej
	U = b + 464
	V = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if V < 6 {
		goto C
	}
	if V&2147483519 == 67 {
		goto C
	}
	hC = *(*float64)(unsafe.Add(a, uint32(U)))
	if base.B2i32(V != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hC) != 0) != 0 {
		W = U
		goto aH
	}
C:
	W = b + 448
aH:
	ek = *(*int64)(unsafe.Add(a, uint32(W)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = el
	goto b
az:
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dR
	goto b
aF:
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = l
	gQ = *(*int32)(unsafe.Add(a, uint32(f)))
	eo = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = er
	Fn315(m, b+2160, gQ, b+432, b+416)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	goto f
aE:
	bh = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bi = base.I32_wrap_i64(aS)
	if bi&-129 != 67 {
		goto aI
	}
	if bh&-129 == 67 {
		dW = *(*int64)(unsafe.Add(a, uint32(v)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+24)) = dW
		dX = *(*int64)(unsafe.Add(a, uint32(v)))
		*(*int64)(unsafe.Add(a, uint32(k)+16)) = dX
		dY = *(*int64)(unsafe.Add(a, uint32(t)))
		*(*int64)(unsafe.Add(a, uint32(k))) = dY
		dZ = *(*int64)(unsafe.Add(a, uint32(t)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = dZ
		gH = Fn2594(m, k+16, k)
		a = m.M
		B = gH
		goto o
	}
aI:
	if bi != bh {
		B = 0
		goto o
	}
	hz = *(*float64)(unsafe.Add(a, uint32(v)))
	hA = *(*float64)(unsafe.Add(a, uint32(t)))
	B = base.B2i32(base.I32_trunc_sat_f64_u(hz) == base.I32_trunc_sat_f64_u(hA))
	goto o
aG:
	em = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(l0))) = en
	goto b
ag:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
ad:
	Fn2501(m, 42, 67560)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	eS = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eT
	goto b
ab:
	fC = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fD
	goto b
}
func Fn29(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var e, ax, bQ, bR, bS, bT, ay, n, az, aA, bU, bV, bW, bX, bY, bZ int64
	var b0, aB, J, b1, b2, b3, b4, b5, aC, aD, b6, b7, b8, b9, aE, ca int64
	var cb, cc, aF, cd, ce, cf, cg, ch, ci, cj, ck, cl, g, cm, cn, co int64
	var cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE int64
	var cF, aG, aH, C, cG, cH, cI, aI, cJ, cK, cL, cM, aJ, cN, cO, cP int64
	var cQ, cR, cS, aK, cT, cU, aL, aM, cV, cW, cX, cY, cZ, c0, c1, c2 int64
	var c3, c4, c5, c6, c7, c8, c9, da, db, dc, aN, dd, de, df, aO, o int64
	var aP, aQ, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, h int64
	var dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI int64
	var dJ, dK, dL, dM, dN, dO, aR, aS, aT, aU, dP, aV, dQ, dR, dS, dT int64
	var dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, i, d5, d6, d7, d8 int64
	var d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo int64
	var ep, eq, er, es, aW, aX, et, eu, ev, ew, ex, ey, aY, aZ, ez, eA int64
	var a0, eB, eC, eD, eE, eF, eG, eH, a1, a2, eI, eJ, K, eK, eL, eM int64
	var eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2 int64
	var e3, e4, e5, e6, a3, a4, e7, e8, L, e9, fa, fb, fc, fd, fe, ff int64
	var fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv int64
	var x, fw, fx, D, fy, fz, fA, a5, a6, fB, fC, fD, fE, a7, a8, fF int64
	var fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV int64
	var fW int64
	var fX, b, p, a9, ba, fY, s, fZ, f0, c, bb, N, f1, f2, f3, bc int32
	var f4, f5, q, f, O, bd, E, be, f6, bf, P, bg, F, bh, f7, bi int32
	var bj, bk, y, t, f8, j, bl, bm, f9, G, ga, gb, gc, gd, ge, gf int32
	var gg, Q, R, S, bn, bo, gh, gi, gj, gk, gl, gm, gn, gp, gq, T int32
	var U, V, gr, bp, u, gs, gt, d, bq, W, gu, gv, gw, br, gx, gy int32
	var gz, gA, gB, gC, gD, gE, X, Y, Z, gF, bs, bt, z, v, gG, k int32
	var bu, bv, gH, H, aa, bw, gI, gJ, gK, gL, gM, gN, gO, gP, ab, ac int32
	var ad, gQ, gR, gS, ae, af, ag, gT, A, w, gU, l, bx, by, gV, I int32
	var gW, ah, gX, gY, gZ, g0, ai, aj, ak, g1, g2, g3, al, g4, g5, g6 int32
	var g7, am, an, ao, g8, g9, ha, hb, hc, hd, ap, aq, ar int32
	var he, hf, bz, hg, r, bA, as, bB, at, au, bC, bD, hh, hi, hj, hk float64
	var hl, hm, hn, bE, bF, bG, bH, bI, bJ, ho, hp, hq, bK, av, hr, hs float64
	var ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, bL, bM, hE, hF, bN float64
	var bO, hG, B, bP, aw, hH, hI float64
	_, _, _ = gd, gB, gM
	e = 0
	fX = m.G0
	b = fX - 2192
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = e
	ax = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	p = base.I32_wrap_i64(ax)
	a9 = p & -129
	if a9 != 67 {
		goto L
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = bR
	ba = 0
	fY = Fn2593(m, b+1680, ba, ba)
	a = m.M
	if fY != 0 {
		goto e
	}
M:
	fs = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fv
	Fn1680(m, b+2176, b+192, b+176)
	a = m.M
	g8 = m.ExcPending
	if g8 != 0 {
		goto a
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	x = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = B
	if 1 < uint64(x+-1) {
		goto N
	}
	bP = float64(0)
	if base.F64_gt(B, bP)|base.F64_lt(B, bP) != 1 {
		goto f
	}
	D = x
	aw = B
v:
	*(*float64)(unsafe.Add(a, uint32(l5))) = aw
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = D
	fy = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = fA
	if uint32(p) < 6 {
		goto g
	}
	hH = *(*float64)(unsafe.Add(a, uint32(l8)))
	if base.B2i32(p == 7)&base.B2i32(base.I32_trunc_sat_f64_u(hH) == 0) != 0 {
		goto g
	}
	if p|128 == 195 {
		goto g
	}
	a5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = a5
	a6 = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = a6
	fB = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fC
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a5
	Fn1127(m, b+2128, b+144, b+128)
	a = m.M
	ha = m.ExcPending
	if ha != 0 {
		goto a
	}
O:
	a7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = a7
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = a7
	fF = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fG
	Fn1168(m, b+2112, b+112, b+96)
	a = m.M
	hb = m.ExcPending
	if hb != 0 {
		goto a
	}
	fH = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = fO
	Fn25(m, b+2096, l2, b+80, b+64, b+48, b+32)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	hd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if hd == 0 {
		goto P
	}
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fS
	ap = b + 16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if aq < 6 {
		goto w
	}
	if aq&2147483519 == 67 {
		goto w
	}
	hI = *(*float64)(unsafe.Add(a, uint32(ap)))
	if base.B2i32(aq != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hI) != 0) != 0 {
		ar = ap
		goto Q
	}
w:
	ar = b
Q:
	fT = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fU
b:
	m.G0 = b + 2192
	return
x:
	if base.F64_eq(bz, float64(0)) != 0 {
		goto h
	}
	if ax&4294967295 != 7 {
		goto R
	}
	hg = *(*float64)(unsafe.Add(a, uint32(l8)))
	if base.I32_trunc_sat_f64_u(hg) == 0 {
		goto h
	}
R:
	bZ = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = b0
	Fn2612(m, b+2160, b+1664, 68240, 1131488)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	r = base.F64_convert_i32_u(l2)
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = r
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	f = q + l2
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	bA = base.F64_convert_i32_u(O)
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = bA
	aB = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aB
	J = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = J
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = b1
	bd = q + O
	as = *(*float64)(unsafe.Add(a, uint32(bd)+2520))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+2528)))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = base.I64_extend_i32_u(E)
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = as
	bB = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	if J != 1 {
		goto S
	}
	if E != 1 {
		goto i
	}
	if base.F64_eq(bB, as) != 0 {
		goto j
	}
i:
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	P = bf
	at = base.F64_convert_i32_u(bf)
T:
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = at
	aC = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = aC
	bg = q + P
	au = *(*float64)(unsafe.Add(a, uint32(bg)+248))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = base.I64_extend_i32_u(F)
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = au
	bC = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	if aD != 1 {
		goto U
	}
	if F != 1 {
		goto k
	}
	if base.F64_eq(bC, au) != 0 {
		goto l
	}
k:
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	bj = bi
	bD = base.F64_convert_i32_u(bi)
V:
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = 37
	bk = q + bj
	hh = *(*float64)(unsafe.Add(a, uint32(bk)+344))
	*(*float64)(unsafe.Add(a, uint32(b)+1952)) = hh
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(bk)+352)))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = aE
	ca = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aE
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cc
	y = b + 1200
	t = b + 1184
	f8 = m.G0
	j = f8 - 32
	m.G0 = j
	aF = *(*int64)(unsafe.Add(a, uint32(y)+8))
	if aF != 1 {
		goto W
	}
	cd = *(*int64)(unsafe.Add(a, uint32(t)+8))
	hi = *(*float64)(unsafe.Add(a, uint32(y)))
	hj = *(*float64)(unsafe.Add(a, uint32(t)))
	G = base.B2i32(cd == 1) & base.F64_eq(hi, hj)
m:
	m.G0 = j + 32
	if G == 0 {
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = r
	ga = *(*int32)(unsafe.Add(a, uint32(f)))
	ci = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cj
	Fn105(m, b+2176, ga, b+1168)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(l8)+8)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(l8))) = cl
	gc = *(*int32)(unsafe.Add(a, _consts[1]))
	gd = Fn2579(m, gc+361, l2)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = g
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = cx
	Fn29(m, b+2128, b+1152, l2, b+1136, b+1120, b+1104, b+1088, b+1072, b+1056, b+1040)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	gg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gg == 0 {
		goto Y
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cB
	Q = b + 1024
	R = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if R < 6 {
		goto y
	}
	if R&2147483519 == 67 {
		goto y
	}
	hm = *(*float64)(unsafe.Add(a, uint32(Q)))
	if base.B2i32(R != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hm) != 0) != 0 {
		S = Q
		goto Z
	}
y:
	S = b + 1008
Z:
	cC = *(*int64)(unsafe.Add(a, uint32(S)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cD
	goto b
aa:
	bS = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = bT
	s = b + 1968
	fZ = 0
	f0 = m.G0
	c = f0 - 48
	m.G0 = c
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	he = *(*float64)(unsafe.Add(a, uint32(b+1712)))
	N = bb + base.I32_trunc_sat_f64_u(he)
	f1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if f1 == fZ {
		goto ab
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if f2 != 0 {
		goto ac
	}
ab:
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ay
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ay
c:
	aA = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aA
	bU = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bU
	bc = base.I32_wrap_i64(aA)
	if bc == 33 {
		goto ad
	}
	if bc != 6 {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(s))) = 4665034322607079424
z:
	m.G0 = c + 48
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = bY
	f4 = Fn2593(m, b+1696, 7576, 6)
	a = m.M
	bz = base.F64_convert_i32_s(f4)
	goto x
e:
	bz = base.F64_convert_i32_u(base.B2i32(2 < uint32(p&-5)) & base.B2i32(a9 != 67))
	goto x
L:
	switch p + -1 {
	case 0, 3:
		goto M
	case 1, 2:
		goto e
	default:
	}
	if p == 33 {
		goto aa
	}
	goto e
ac:
	f3 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	n = *(*int64)(unsafe.Add(a, uint32(bb+f3)))
	if n == 0 {
		az = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = az
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = az
		goto c
	}
	if !(18444492273895866367 < uint64(n)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = n
		goto c
	}
	if n&4398046511104 != 0 {
		Fn2482(m, c+32, n)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto c
ae:
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(s))) = 4665051914793123840
	goto z
ad:
	bV = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bW
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 195
	hf = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(hf))
	goto z
j:
	e3 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = e4
	Fn2612(m, b+2144, b+1616, 68296, 1131560)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+2152))
	if g2 != 7 {
		goto af
	}
	hF = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	if base.I32_trunc_sat_f64_u(hF) == 0 {
		al = l7
		goto ag
	}
af:
	e5 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = e6
	Fn2612(m, b+2112, b+1600, 68296, 1131632)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	al = b + 2112
ag:
	a3 = *(*int64)(unsafe.Add(a, uint32(al)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = a4
	e7 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = e8
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = a3
	Fn1680(m, b+2176, b+1584, b+1568)
	a = m.M
	g4 = m.ExcPending
	if g4 != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = L
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = e9
	if 1 < uint64(L+-1) {
		goto ah
	}
	bN = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	bO = float64(0)
	if base.F64_gt(bN, bO)|base.F64_lt(bN, bO) != 1 {
		goto n
	}
A:
	fc = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = fj
	Fn107(m, b+2096, l2, b+1536, b+1520, b+1504, b+1488)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g7 == 0 {
		goto ai
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fn
	am = b + 1472
	an = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if an < 6 {
		goto B
	}
	if an&2147483519 == 67 {
		goto B
	}
	hG = *(*float64)(unsafe.Add(a, uint32(am)))
	if base.B2i32(an != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hG) != 0) != 0 {
		ao = am
		goto aj
	}
B:
	ao = b + 1456
aj:
	fo = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fp
	goto b
l:
	ex = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ey
	Fn2612(m, b+2144, b+1408, 68296, 1131704)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	aY = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = aY
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aY
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = eA
	A = b + 1392
	w = b + 1376
	gU = m.G0
	l = gU - 32
	m.G0 = l
	a0 = *(*int64)(unsafe.Add(a, uint32(A)+8))
	if a0 != 1 {
		goto ak
	}
	eB = *(*int64)(unsafe.Add(a, uint32(w)+8))
	hA = *(*float64)(unsafe.Add(a, uint32(A)))
	hB = *(*float64)(unsafe.Add(a, uint32(w)))
	I = base.B2i32(eB == 1) & base.F64_eq(hA, hB)
o:
	m.G0 = l + 32
	if I != 0 {
		ah = l7
		goto al
	}
	eG = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eH
	Fn2612(m, b+2112, b+1360, 68296, 1131776)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	ah = b + 2112
al:
	a1 = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = a2
	eI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = eJ
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = a1
	Fn1680(m, b+2176, b+1344, b+1328)
	a = m.M
	gX = m.ExcPending
	if gX != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = K
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = eK
	if 1 < uint64(K+-1) {
		goto am
	}
	bL = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	bM = float64(0)
	if base.F64_gt(bL, bM)|base.F64_lt(bL, bM) != 1 {
		goto p
	}
C:
	eN = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eU
	Fn108(m, b+2096, l2, b+1296, b+1280, b+1264, b+1248)
	a = m.M
	gZ = m.ExcPending
	if gZ != 0 {
		goto a
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g0 == 0 {
		goto an
	}
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = eY
	ai = b + 1232
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if aj < 6 {
		goto D
	}
	if aj&2147483519 == 67 {
		goto D
	}
	hE = *(*float64)(unsafe.Add(a, uint32(ai)))
	if base.B2i32(aj != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hE) != 0) != 0 {
		ak = ai
		goto ao
	}
D:
	ak = b + 1216
ao:
	eZ = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e0
	goto b
h:
	gS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gS == 0 {
		goto ap
	}
	aW = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aW
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aW
	et = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eu
	ae = b + 224
	af = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if af < 6 {
		goto E
	}
	if af&2147483519 == 67 {
		goto E
	}
	hz = *(*float64)(unsafe.Add(a, uint32(ae)))
	if base.B2i32(af != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hz) != 0) != 0 {
		ag = ae
		goto aq
	}
E:
	ag = b + 208
aq:
	ev = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ev
	ew = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ew
	goto b
a:
	return
S:
	be = base.I32_wrap_i64(J)
	if be&-129 != 67 {
		goto ar
	}
	if E&127 == 67 {
		goto as
	}
ar:
	if be != E {
		P = O
		at = bA
		goto T
	}
	if base.I32_trunc_sat_f64_u(bB) != base.I32_trunc_sat_f64_u(as) {
		goto i
	}
	goto j
as:
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = b5
	f6 = Fn2594(m, b+1648, b+1632)
	a = m.M
	if f6 != 0 {
		goto j
	}
	goto i
U:
	bh = base.I32_wrap_i64(aD)
	if bh&-129 != 67 {
		goto at
	}
	if F&127 == 67 {
		goto au
	}
at:
	if bh != F {
		bj = P
		bD = at
		goto V
	}
	if base.I32_trunc_sat_f64_u(bC) != base.I32_trunc_sat_f64_u(au) {
		goto k
	}
	goto l
au:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = b9
	f7 = Fn2594(m, b+1440, b+1424)
	a = m.M
	if f7 != 0 {
		goto l
	}
	goto k
X:
	aG = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aG
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = aG
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_u(bn)
	bo = q + bn
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(bo)+944)))
	hn = *(*float64)(unsafe.Add(a, uint32(bo)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = hn
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = C
	cG = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cI
	Fn1682(m, b+1888, b+992, b+976, b+960)
	a = m.M
	gh = m.ExcPending
	if gh != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	if 1 < uint64(aI+-1) {
		goto av
	}
	bE = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	bF = float64(0)
	if base.F64_gt(bE, bF)|base.F64_lt(bE, bF) != 1 {
		goto q
	}
r:
	cP = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cS
	Fn1680(m, b+2112, b+896, b+880)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto a
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	if 1 < uint64(aK+-1) {
		goto aw
	}
	bI = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	bJ = float64(0)
	if base.F64_gt(bI, bJ)|base.F64_lt(bI, bJ) != 1 {
		goto s
	}
F:
	aL = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = aL
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = aM
	cV = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	cW = *(*int64)(unsafe.Add(a, uint32(l6)))
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cV
	cZ = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aM
	Fn26(m, b+2096, l2, b+848, b+832, b+816, b+800, b+784)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	gq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gq == 0 {
		goto ax
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c6
	T = b + 768
	U = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if U < 6 {
		goto G
	}
	if U&2147483519 == 67 {
		goto G
	}
	ho = *(*float64)(unsafe.Add(a, uint32(T)))
	if base.B2i32(U != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ho) != 0) != 0 {
		V = T
		goto ay
	}
G:
	V = b + 752
ay:
	c7 = *(*int64)(unsafe.Add(a, uint32(V)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c8
	goto b
W:
	bl = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bm = base.I32_wrap_i64(aF)
	if bm&-129 != 67 {
		goto az
	}
	if bl&-129 == 67 {
		ce = *(*int64)(unsafe.Add(a, uint32(y)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+24)) = ce
		cf = *(*int64)(unsafe.Add(a, uint32(y)))
		*(*int64)(unsafe.Add(a, uint32(j)+16)) = cf
		cg = *(*int64)(unsafe.Add(a, uint32(t)))
		*(*int64)(unsafe.Add(a, uint32(j))) = cg
		ch = *(*int64)(unsafe.Add(a, uint32(t)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = ch
		f9 = Fn2594(m, j+16, j)
		a = m.M
		G = f9
		goto m
	}
az:
	if bm != bl {
		G = 0
		goto m
	}
	hk = *(*float64)(unsafe.Add(a, uint32(y)))
	hl = *(*float64)(unsafe.Add(a, uint32(t)))
	G = base.B2i32(base.I32_trunc_sat_f64_u(hk) == base.I32_trunc_sat_f64_u(hl))
	goto m
Y:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cF
	goto b
t:
	db = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dc
	Fn2612(m, b+2176, b+736, 31232, 1131848)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aN
	dd = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = dd
	bp = base.I32_wrap_i64(aN)
	if bp != 33 {
		goto aA
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = df
	u = b + 1824
	gs = 0
	gt = m.G0
	d = gt - 48
	m.G0 = d
	bq = *(*int32)(unsafe.Add(a, _consts[0]))
	hp = *(*float64)(unsafe.Add(a, uint32(b+720)))
	W = bq + base.I32_trunc_sat_f64_u(hp)
	gu = *(*int32)(unsafe.Add(a, uint32(W)))
	if gu == gs {
		goto aB
	}
	gv = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if gv != 0 {
		goto aC
	}
aB:
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aO
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aO
d:
	aQ = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aQ
	dg = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dg
	br = base.I32_wrap_i64(aQ)
	if br == 33 {
		goto aD
	}
	if br != 6 {
		goto aE
	}
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(u))) = 4665034322607079424
H:
	m.G0 = d + 48
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dk
	gx = Fn2593(m, b+704, 7560, 8)
	a = m.M
	av = base.F64_convert_i32_s(gx)
aF:
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = av
	if base.F64_eq(av, float64(0)) != 0 {
		goto aG
	}
	dl = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = dq
	gy = *(*int32)(unsafe.Add(a, uint32(f)))
	dr = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ds
	Fn314(m, b+2064, gy, b+400)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	gA = *(*int32)(unsafe.Add(a, _consts[1]))
	gB = Fn2579(m, gA+361, l2)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h
	dt = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dE
	Fn29(m, b+2032, b+384, l2, b+368, b+352, b+336, b+320, b+304, b+288, b+272)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	gE = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gE == 0 {
		goto aH
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dI
	X = b + 256
	Y = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if Y < 6 {
		goto I
	}
	if Y&2147483519 == 67 {
		goto I
	}
	hr = *(*float64)(unsafe.Add(a, uint32(X)))
	if base.B2i32(Y != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hr) != 0) != 0 {
		Z = X
		goto aI
	}
I:
	Z = b + 240
aI:
	dJ = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dK
	goto b
q:
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = r
	gj = *(*int32)(unsafe.Add(a, uint32(f)))
	cL = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cM
	Fn359(m, b+1856, gj, b+928)
	a = m.M
	gk = m.ExcPending
	if gk != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	if 1 < uint64(aJ+-1) {
		goto aJ
	}
	bG = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	bH = float64(0)
	if base.F64_gt(bG, bH)|base.F64_lt(bG, bH) == 1 {
		goto r
	}
	goto t
av:
	if aI == 0 {
		goto q
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cK
	gi = Fn2487(m, b+944)
	a = m.M
	if gi != 0 {
		goto r
	}
	goto q
aJ:
	if aJ == 0 {
		goto t
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cO
	gl = Fn2487(m, b+912)
	a = m.M
	if gl == 0 {
		goto t
	}
	goto r
s:
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 0
	goto F
aw:
	if aK == 0 {
		goto s
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cU
	gn = Fn2487(m, b+864)
	a = m.M
	if gn != 0 {
		goto F
	}
	goto s
ax:
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(l0))) = da
	goto b
aA:
	if bp == 6 {
		goto aK
	}
	bK = float64(0)
aL:
	av = bK
	goto aF
aC:
	gw = *(*int32)(unsafe.Add(a, uint32(W)+4))
	o = *(*int64)(unsafe.Add(a, uint32(bq+gw)))
	if o == 0 {
		aP = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = aP
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = aP
		goto d
	}
	if !(18444492273895866367 < uint64(o)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = o
		goto d
	}
	if o&4398046511104 != 0 {
		Fn2482(m, d+32, o)
		a = m.M
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto d
aE:
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(u))) = 4665051914793123840
	goto H
aD:
	dh = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = dh
	di = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = di
	Fn1283(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 195
	hq = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(hq))
	goto H
aK:
	bK = float64(1)
	goto aL
aG:
	dN = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dO
	Fn2612(m, b+2176, b+688, 68240, 1131920)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = r
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = base.F64_convert_i32_u(bs)
	aT = 37
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = aT
	bt = q + bs
	hs = *(*float64)(unsafe.Add(a, uint32(bt)+264))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = hs
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(bt)+272)))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aU
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dP
	z = b + 672
	v = b + 656
	gG = m.G0
	k = gG - 32
	m.G0 = k
	aV = *(*int64)(unsafe.Add(a, uint32(z)+8))
	if aV != 1 {
		goto aM
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(v)+8))
	ht = *(*float64)(unsafe.Add(a, uint32(z)))
	hu = *(*float64)(unsafe.Add(a, uint32(v)))
	H = base.B2i32(dQ == 1) & base.F64_eq(ht, hu)
u:
	m.G0 = k + 32
	if H == 0 {
		goto aN
	}
	dV = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = dY
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	bw = q + aa
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+2144)))
	if gI != 7 {
		goto J
	}
	hx = *(*float64)(unsafe.Add(a, uint32(bw)+2136))
	if base.I32_trunc_sat_f64_u(hx) != 0 {
		goto J
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d0
	Fn103(m, b+2176, aa, b+640)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
J:
	d1 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d4
	Fn270(m, b+2032, aa, b+624, b+608)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	gL = *(*int32)(unsafe.Add(a, _consts[1]))
	gM = Fn2579(m, gL+361, l2)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = i
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l9)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(l9)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = eg
	Fn29(m, b+2016, b+592, l2, b+576, b+560, b+544, b+528, b+512, b+496, b+480)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	gP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if gP == 0 {
		goto aO
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ek
	ab = b + 464
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if ac < 6 {
		goto K
	}
	if ac&2147483519 == 67 {
		goto K
	}
	hy = *(*float64)(unsafe.Add(a, uint32(ab)))
	if base.B2i32(ac != 7)|base.B2i32(base.I32_trunc_sat_f64_u(hy) != 0) != 0 {
		ad = ab
		goto aP
	}
K:
	ad = b + 448
aP:
	el = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = el
	em = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = em
	goto b
aH:
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dM
	goto b
aN:
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = r
	gQ = *(*int32)(unsafe.Add(a, uint32(f)))
	ep = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = er
	es = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = es
	Fn315(m, b+2176, gQ, b+432, b+416)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	goto h
aM:
	bu = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bv = base.I32_wrap_i64(aV)
	if bv&-129 != 67 {
		goto aQ
	}
	if bu&-129 == 67 {
		dR = *(*int64)(unsafe.Add(a, uint32(z)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+24)) = dR
		dS = *(*int64)(unsafe.Add(a, uint32(z)))
		*(*int64)(unsafe.Add(a, uint32(k)+16)) = dS
		dT = *(*int64)(unsafe.Add(a, uint32(v)))
		*(*int64)(unsafe.Add(a, uint32(k))) = dT
		dU = *(*int64)(unsafe.Add(a, uint32(v)+8))
		*(*int64)(unsafe.Add(a, uint32(k)+8)) = dU
		gH = Fn2594(m, k+16, k)
		a = m.M
		H = gH
		goto u
	}
aQ:
	if bv != bu {
		H = 0
		goto u
	}
	hv = *(*float64)(unsafe.Add(a, uint32(z)))
	hw = *(*float64)(unsafe.Add(a, uint32(v)))
	H = base.B2i32(base.I32_trunc_sat_f64_u(hv) == base.I32_trunc_sat_f64_u(hw))
	goto u
aO:
	en = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eo
	goto b
ap:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
ak:
	bx = *(*int32)(unsafe.Add(a, uint32(w)+8))
	by = base.I32_wrap_i64(a0)
	if by&-129 != 67 {
		goto aR
	}
	if bx&-129 == 67 {
		eC = *(*int64)(unsafe.Add(a, uint32(A)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+24)) = eC
		eD = *(*int64)(unsafe.Add(a, uint32(A)))
		*(*int64)(unsafe.Add(a, uint32(l)+16)) = eD
		eE = *(*int64)(unsafe.Add(a, uint32(w)))
		*(*int64)(unsafe.Add(a, uint32(l))) = eE
		eF = *(*int64)(unsafe.Add(a, uint32(w)+8))
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = eF
		gV = Fn2594(m, l+16, l)
		a = m.M
		I = gV
		goto o
	}
aR:
	if by != bx {
		I = 0
		goto o
	}
	hC = *(*float64)(unsafe.Add(a, uint32(A)))
	hD = *(*float64)(unsafe.Add(a, uint32(w)))
	I = base.B2i32(base.I32_trunc_sat_f64_u(hC) == base.I32_trunc_sat_f64_u(hD))
	goto o
p:
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 0
	goto C
am:
	if K == 0 {
		goto p
	}
	eL = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = eM
	gY = Fn2487(m, b+1312)
	a = m.M
	if gY != 0 {
		goto C
	}
	goto p
an:
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e2
	goto b
n:
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = 0
	goto A
ah:
	if L == 0 {
		goto n
	}
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = fb
	g5 = Fn2487(m, b+1552)
	a = m.M
	if g5 != 0 {
		goto A
	}
	goto n
ai:
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fr
	goto b
f:
	D = 7
	aw = float64(0)
	goto v
N:
	if x == 0 {
		goto f
	}
	fw = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fx
	g9 = Fn2487(m, b+160)
	a = m.M
	if g9 != 0 {
		D = x
		aw = B
		goto v
	}
	goto f
g:
	fD = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = fE
	goto O
P:
	fV = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fW
	goto b
}
func Fn370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b8, b9, aE, aF, ca, cb, cc, cd, ce, cf, aG, cg, ch, ci, cj int64
	var w, o, aH, aI, ck, cl, cm, cn, co, cp, aJ, cq, cr, cs, I, ad int64
	var ct, cu, cv, cw, cx, cy, C, aK, cz, cA, cB, p, cC, cD, cE, cF int64
	var cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, aL, aM, cS, aN int64
	var cT, cU, cV, cW, cX, aO, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int64
	var aP, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm int64
	var dn, do, h, dp, dq, J, aQ, dr, ds, aR, aS, dt, du, dv, dw, dx int64
	var K, dy, dz, dA, dB, dC, dD, dE, dF, aT, dG, dH, dI, dJ, dK, q int64
	var aU, aV, dL, dM, dN, dO, dP, dQ, aW, dR, dS, ae, r, dT, dU, dV int64
	var dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, aX int64
	var aY, eb, aZ, ec, ed, ee, x, ef, eg, eh, ei, ej, ek, D, a0, el int64
	var em, en, eo, ep, s, eq, af, a1, er, es, et, eu, ev, ew, ex, ey int64
	var ez, eA, eB, eC, eD, eE, ag, a2, eF, eG, eH, eI, eJ, eK, eL, eM int64
	var eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY int64
	var eZ, b, e0, a3, e1, a4, a5, ah, L, e2, e3, e4, e5, N, e6, e7 int32
	var O, a6, a7, a8, a9, i, E, ba, P, e8, e9, fa, fb, fc, fd, Q int32
	var fe, bb, ff, fg, fh, fi, fj, fk, ai, aj, bc, R, ak, fl, al, bd int32
	var am, an, ao, S, k, ap, fm, fn, fo, be, aq, fp, fq, fr, fs, ft int32
	var fu, bf, fv, ar, fw, fx, fy, y, fz, d, bg, bh, fA, as, fB, bi int32
	var bj, bk, t, fC, fD, fE, bl, fF, fG, fH, fI, fJ, bm, fK, bn, T int32
	var fL, fM, fN, fO, bo, bp, bq, br, fP, fQ, bs, bt, fR, fS, U, fT int32
	var at, bu, bv, fU, bw, bx, au, V, fV, fW, fX, fY, W, fZ, f0, X int32
	var by, bz, bA, f1, f, F, bB, Y, f2, f3, f4, f5, f6, f7, Z, f8 int32
	var f9, ga, gb, gc, gd, ge, av, bC, aa, aw, gf, bD, l, n, ax, ay int32
	var gg, gh, gi, bE, gj, gk, gl, gm, gn, gp, gq, bF, bG, u, bH, az int32
	var gr, gs, gt, bI, gu, gv, gw, gx, gy, bJ, aA, gz, gA, gB, gC, z int32
	var gD, e, bK, bL, gE, aB, gF, bM, bN, bO, v, bP, aC, gG, gH, gI int32
	var bQ, gJ, gK, gL, gM, gN, bR, gO, bS, ab, gP, gQ, gR, gS, bT, gT int32
	var gU int32
	var gV, gW, gX, gY, A, bU, bV, B, ac, gZ, bW, g0, g1, G, g2, g3 float64
	var bX, g4, j, bY, bZ, b0, b1, b2, g5, g6, g7, g8, b3, b4, g, g9 float64
	var ha, b5, hb, hc, b6, hd, he, hf, b7, hg, aD, hh, H float64
	_, _, _, _ = fa, fh, f4, gb
	c = 0
	eZ = m.G0
	b = eZ - 1296
	m.G0 = b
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
	b8 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c
	aE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aE
	aF = 4679439574198386688
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = aF
	ca = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aE
	Fn1090(m, b+1136, b+1008, b+992)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	gV = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	if base.F64_ne(gV, float64(0)) != 0 {
		goto O
	}
	br = 0
P:
	dp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dq
	Fn2612(m, b+1136, b+592, 69760, 1191176)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = J
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aQ
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(l2))) = aQ
	if 1 < uint64(J+-1) {
		goto Q
	}
	bZ = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	b0 = float64(0)
	if base.F64_gt(bZ, b0)|base.F64_lt(bZ, b0) == 1 {
		goto y
	}
f:
	m.G0 = b + 1296
	return
a:
	return
R:
	Fn2501(m, 42, 67560)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	a3 = b + 1280
	e1 = 2
	a4 = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(a4<<1)+uint32(_consts[3]))))
	ah = a4 * 12
	L = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[4])))
	e2 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[5])))
	if uint32(e2) <= uint32(L) {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[4]))) = L + a5
	e3 = *(*int32)(unsafe.Add(a, _consts[6]))
	e4 = 7
	*(*uint8)(unsafe.Add(a, uint32(e3+int32(uint32(L)>>4)))) = uint8(e4)
	N = L
T:
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(a3))) = base.F64_convert_i32_u(N)
	e6 = 0
	e7 = *(*int32)(unsafe.Add(a, _consts[0]))
	O = e7 + N
	*(*uint16)(unsafe.Add(a, uint32(O)+2)) = uint16(e1)
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(e6)
	*(*int64)(unsafe.Add(a, uint32(O)+4)) = 65536
	a6 = N + 16
	a7 = 2147483647
	if uint32(a6) < uint32(a7) {
		goto U
	}
	a8 = a7
V:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = a8
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cf
	a9 = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	aG = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1288)))
	if aG != 7 {
		Q = a9
		goto m
	}
	gW = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	E = base.I32_trunc_sat_f64_u(gW)
	ba = i + E
	P = int32(*(*uint16)(unsafe.Add(a, uint32(ba)+6)))
	if P == 0 {
		Q = E
		goto m
	}
	cg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = ch
	e8 = Fn1158(m, b+976)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	if e8 != 0 {
		Q = E
		goto m
	}
	fa = 0
	fb = *(*int32)(unsafe.Add(a, _consts[0]))
	fc = *(*int32)(unsafe.Add(a, _consts[7]))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(fb+fc+P*24)+22)))
	if fd == 0 {
		goto W
	}
	Q = E
m:
	ci = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cj
	Fn1005(m, b+1264, b+960)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	gX = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	bb = base.I32_trunc_sat_f64_u(gX)
	ff = *(*int32)(unsafe.Add(a, uint32(i+bb)))
	ai = a9
	aj = Q
	bc = bb
	R = 65536
	ak = ff
X:
	fl = *(*int32)(unsafe.Add(a, _consts[8]))
	if ak != 0 {
		goto Y
	}
	bq = ai
	bY = float64(0)
Z:
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = bY
	br = bq
	goto P
S:
	e5 = Fn2503(m, a5, 7)
	a = m.M
	N = e5
	goto T
U:
	a8 = a6
	goto V
W:
	fg = int32(*(*uint16)(unsafe.Add(a, uint32(ba))))
	fh = 0
	fi = *(*int32)(unsafe.Add(a, _consts[0]))
	fj = *(*int32)(unsafe.Add(a, _consts[7]))
	fk = *(*int32)(unsafe.Add(a, uint32(fi+fj+P*24)+8))
	ai = fk + 8
	aj = E
	bc = 0
	R = P
	ak = fg
	goto X
Y:
	al = i + bc
	bd = i + aj
	gY = *(*float64)(unsafe.Add(a, uint32(l3)))
	am = base.I32_trunc_sat_f64_u(gY)
	an = i + am
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	S = ai
	k = 0
	A = float64(0)
	ap = i
	w = 0
aa:
	if R != 65536 {
		goto ab
	}
	fm = *(*int32)(unsafe.Add(a, uint32(al)))
	if uint32(fm) <= uint32(k) {
		goto n
	}
	fn = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if uint32(fn) <= uint32(k) {
		goto n
	}
	fo = *(*int32)(unsafe.Add(a, uint32(al)+4))
	o = *(*int64)(unsafe.Add(a, uint32(ap+fo)))
	if o == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(o) {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = o
o:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cl
ad:
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(bd)+6)))
	if R == fr {
		goto g
	}
	if aG != 7 {
		goto ae
	}
	fs = *(*int32)(unsafe.Add(a, _consts[8]))
	if fs == fl {
		goto g
	}
ae:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cp
	Fn1523(m, b+1104, b+944, b+928)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	if 1 < uint64(aJ+-1) {
		goto af
	}
	bU = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	bV = float64(0)
	if base.F64_gt(bU, bV)|base.F64_lt(bU, bV) == 1 {
		goto g
	}
	j = A
	h = w
e:
	bo = S + 12
	bp = k + 1
	if ak != bp {
		S = bo
		k = bp
		A = j
		ap = ap + 8
		w = h
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = h
	bq = bo
	bY = j
	goto Z
n:
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aI
	goto o
ab:
	aq = i + S
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(aq+8))))
	if fp&4 == 0 {
		j = A
		h = w
		goto e
	}
	aH = int64(*(*uint8)(unsafe.Add(a, uint32(aq+9))))
	if aH == 5 {
		j = A
		h = w
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aH
	fq = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(fq)
	goto ad
ac:
	if o&4398046511104 != 0 {
		be = b + 1136
		*(*int64)(unsafe.Add(a, uint32(be)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(be))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto o
g:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cs
	I = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = I
	B = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	bf = Fn2593(m, b+896, 68440, 3)
	a = m.M
	if bf != 0 {
		goto ag
	}
	ac = float64(1)
ah:
	ad = 2
	if bf != 0 {
		j = ac
		h = ad
		goto e
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cw
	if ao == 72 {
		goto ai
	}
	if ao != 7 {
		goto aj
	}
	if aj != am {
		goto c
	}
	fv = int32(*(*uint16)(unsafe.Add(a, uint32(bd)+6)))
	if R != fv {
		goto c
	}
	ar = i + S
	fw = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	if fw != base.I32_trunc_sat_f64_u(B) {
		goto c
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(ar+9))))
	if base.I32_wrap_i64(I) != fx {
		goto c
	}
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(ar+8))))
	if fy&1 != 0 {
		goto c
	}
	cx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cy
	y = b + 1184
	fz = m.G0
	d = fz - 48
	m.G0 = d
	bg = *(*int32)(unsafe.Add(a, _consts[0]))
	gZ = *(*float64)(unsafe.Add(a, uint32(b+832)))
	bh = bg + base.I32_trunc_sat_f64_u(gZ)
	fA = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	as = bg + fA
	fB = int32(*(*uint16)(unsafe.Add(a, uint32(bh)+6)))
	if fB != 0 {
		goto ak
	}
	bi = as + k*20
	bW = *(*float64)(unsafe.Add(a, uint32(bi)+8))
	C = int64(*(*uint8)(unsafe.Add(a, uint32(bi)+17)))
	if C != 58 {
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = C
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = bW
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = C
	aK = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aK
	*(*int64)(unsafe.Add(a, uint32(d))) = aK
	Fn2591(m, d+32, d)
	a = m.M
	cz = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(y))) = cA
z:
	m.G0 = d + 48
am:
	aO = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1224)))
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+1208))
	if fJ != 1 {
		goto an
	}
	bm = base.I32_wrap_i64(aO)
	if bm == 72 {
		goto ao
	}
	if bm != 0 {
		goto ap
	}
	Fn2501(m, 42, 67560)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
af:
	if aJ == 0 {
		j = A
		h = w
		goto e
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cr
	fu = Fn2487(m, b+912)
	a = m.M
	if fu == 0 {
		j = A
		h = w
		goto e
	}
	goto g
ag:
	ac = float64(0)
	goto ah
h:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = cX
	goto am
i:
	aM = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aM
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cS
	if base.I32_wrap_i64(aM) != 0 {
		goto aq
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(am)
	aN = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aN
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cT
	Fn1583(m, b+1152, b+848, t)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
aq:
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cV
	goto h
p:
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aL
	goto i
c:
	cM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cP
	Fn1683(m, b+1136, b+816, b+800)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cR
	goto h
aj:
	if ao&-129 != 67 {
		goto c
	}
	if I != 1 {
		goto c
	}
	cG = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cJ
	Fn1086(m, b+1136, b+784, b+768)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cL
	goto h
ai:
	if I != 1 {
		goto c
	}
	if base.F64_gt(B, float64(-1)) == 0 {
		goto A
	}
	if base.F64_lt(B, float64(4.294967296e+09)) == 0 {
		goto A
	}
	t = base.I32_trunc_sat_f64_u(B)
ar:
	if 2147483646 < uint32(t) {
		goto B
	}
	if base.F64_ne(B, base.F64_convert_i32_u(t)) != 0 {
		goto B
	}
	fC = *(*int32)(unsafe.Add(a, uint32(an)))
	if uint32(fC) <= uint32(t) {
		goto p
	}
	fD = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if uint32(fD) <= uint32(t) {
		goto p
	}
	fE = *(*int32)(unsafe.Add(a, uint32(an)+4))
	p = *(*int64)(unsafe.Add(a, uint32(i+fE+t<<3)))
	if p == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(p) {
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = p
	goto i
ak:
	bj = k << 3
	cB = int64(*(*uint8)(unsafe.Add(a, uint32(as+k+bj&-64))))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = cB
	g0 = *(*float64)(unsafe.Add(a, uint32(as+bj+k&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(y))) = g0
	goto z
al:
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = C
	*(*float64)(unsafe.Add(a, uint32(y))) = bW
	goto z
A:
	if base.F64_gt(B, float64(0)) != 0 {
		goto at
	}
	bk = 0
au:
	t = bk
	goto ar
at:
	bk = -1
	goto au
B:
	cC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cF
	Fn1683(m, b+1168, b+880, b+864)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	goto h
as:
	if p&4398046511104 != 0 {
		bl = b + 1136
		*(*int64)(unsafe.Add(a, uint32(bl)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bl))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto i
an:
	if aO == 0 {
		goto R
	}
	di = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dn
	Fn1126(m, b+1136, b+752, b+736, b+720)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = do
	g4 = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = g4
	j = ac
	h = ad
	goto e
C:
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dh
	j = ac
	h = ad
	goto e
ap:
	c8 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dd
	Fn1126(m, b+1136, b+640, b+624, b+608)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = df
	goto C
ao:
	g1 = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	G = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	if base.F64_gt(G, float64(-1)) == 0 {
		goto D
	}
	if base.F64_lt(G, float64(4.294967296e+09)) == 0 {
		goto D
	}
	T = base.I32_trunc_sat_f64_u(G)
av:
	if 2147483646 < uint32(T) {
		goto E
	}
	if base.F64_ne(G, base.F64_convert_i32_u(T)) != 0 {
		goto E
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cZ
	Fn2578(m, base.I32_trunc_sat_f64_u(g1), T, b+656)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	g2 = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	aP = c0
	bX = g2
aw:
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = aP
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = bX
	goto C
D:
	if base.F64_gt(G, float64(0)) != 0 {
		goto ax
	}
	bn = 0
ay:
	T = bn
	goto av
ax:
	bn = -1
	goto ay
E:
	c1 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c6
	Fn1126(m, b+1136, b+704, b+688, b+672)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	g3 = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	aP = c7
	bX = g3
	goto aw
az:
	Fn2501(m, 42, 67560)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	b1 = *(*float64)(unsafe.Add(a, uint32(l0)))
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	b2 = *(*float64)(unsafe.Add(a, uint32(l3)))
	aS = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if aS != 1 {
		goto aA
	}
	U = base.B2i32(aR == 1) & base.F64_eq(b1, b2)
F:
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_s(U)
	fT = 0
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	if U == fT {
		f = at
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(l1)
	bu = at + l1
	dx = int64(*(*uint8)(unsafe.Add(a, uint32(bu)+1136)))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dx
	g5 = *(*float64)(unsafe.Add(a, uint32(bu)+1128))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = g5
	bv = b + 1216
	fU = 2
	bw = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(bw<<1)+uint32(_consts[3]))))
	au = bw * 12
	V = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[4])))
	fV = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[5])))
	if uint32(fV) <= uint32(V) {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[4]))) = V + bx
	fW = *(*int32)(unsafe.Add(a, _consts[6]))
	fX = 7
	*(*uint8)(unsafe.Add(a, uint32(fW+int32(uint32(V)>>4)))) = uint8(fX)
	W = V
aC:
	*(*int64)(unsafe.Add(a, uint32(bv)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bv))) = base.F64_convert_i32_u(W)
	fZ = 0
	f0 = *(*int32)(unsafe.Add(a, _consts[0]))
	X = f0 + W
	*(*uint16)(unsafe.Add(a, uint32(X)+2)) = uint16(fU)
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(fZ)
	*(*int64)(unsafe.Add(a, uint32(X)+4)) = 65536
	by = W + 16
	bz = 2147483647
	if uint32(by) < uint32(bz) {
		goto aD
	}
	bA = bz
aE:
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bA
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = K
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dD
	Fn1689(m, b+1136, b+528, b+512, b+496, b+480)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dF
	f = at
G:
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = aT
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = dG
	if base.I32_wrap_i64(aT) != 7 {
		Z = 0
		goto q
	}
	g6 = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	F = base.I32_trunc_sat_f64_u(g6)
	bB = f + F
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(bB)+6)))
	if Y == 0 {
		Z = F
		goto q
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dI
	f2 = Fn1158(m, b+464)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	if f2 != 0 {
		Z = F
		goto q
	}
	f4 = 0
	f5 = *(*int32)(unsafe.Add(a, _consts[0]))
	f6 = *(*int32)(unsafe.Add(a, _consts[7]))
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(f5+f6+Y*24)+22)))
	if f7 == 0 {
		goto aF
	}
	Z = F
q:
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dK
	Fn1005(m, b+1248, b+448)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
	g7 = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	f9 = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(g7))))
	av = f9
	bC = br
	aa = 65536
	aw = Z
aG:
	gf = *(*int32)(unsafe.Add(a, _consts[8]))
	if av == 0 {
		goto f
	}
	bD = f + aw
	l = 0
	n = bC + f + 9
	ax = f
aH:
	if aa != 65536 {
		goto aI
	}
	g8 = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	ay = f + base.I32_trunc_sat_f64_u(g8)
	gg = *(*int32)(unsafe.Add(a, uint32(ay)))
	if uint32(gg) <= uint32(l) {
		goto r
	}
	gh = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if uint32(gh) <= uint32(l) {
		goto r
	}
	gi = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	q = *(*int64)(unsafe.Add(a, uint32(ax+gi)))
	if q == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(q) {
		goto aJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = q
s:
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dM
aK:
	gl = int32(*(*uint16)(unsafe.Add(a, uint32(bD)+6)))
	if aa == gl {
		goto j
	}
	gm = *(*int32)(unsafe.Add(a, uint32(b)+1272))
	if gm != 7 {
		goto aL
	}
	gn = *(*int32)(unsafe.Add(a, _consts[8]))
	if gn == gf {
		goto j
	}
aL:
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dQ
	Fn1523(m, b+1056, b+432, b+416)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	if 1 < uint64(aW+-1) {
		goto aM
	}
	b3 = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	b4 = float64(0)
	if base.F64_gt(b3, b4)|base.F64_lt(b3, b4) == 1 {
		goto j
	}
b:
	bT = l + 1
	if av != bT {
		l = bT
		n = n + 12
		ax = ax + 8
		goto aH
	}
	goto f
Q:
	if J == 0 {
		goto f
	}
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ds
	fQ = Fn2487(m, b+576)
	a = m.M
	if fQ == 0 {
		goto f
	}
	goto y
aA:
	bs = base.I32_wrap_i64(aR)
	bt = base.I32_wrap_i64(aS)
	if bt&-129 != 67 {
		goto aN
	}
	if bs&-129 == 67 {
		dt = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+568)) = dt
		du = *(*int64)(unsafe.Add(a, uint32(l0)))
		*(*int64)(unsafe.Add(a, uint32(b)+560)) = du
		dv = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(b)+544)) = dv
		dw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+552)) = dw
		fR = Fn2594(m, b+560, b+544)
		a = m.M
		U = fR
		goto F
	}
aN:
	if bt != bs {
		fS = *(*int32)(unsafe.Add(a, _consts[0]))
		f = fS
		goto G
	}
	U = base.B2i32(base.I32_trunc_sat_f64_u(b1) == base.I32_trunc_sat_f64_u(b2))
	goto F
aB:
	fY = Fn2503(m, bx, 7)
	a = m.M
	W = fY
	goto aC
aD:
	bA = by
	goto aE
aF:
	ga = int32(*(*uint16)(unsafe.Add(a, uint32(bB))))
	gb = 0
	gc = *(*int32)(unsafe.Add(a, _consts[0]))
	gd = *(*int32)(unsafe.Add(a, _consts[7]))
	ge = *(*int32)(unsafe.Add(a, uint32(gc+gd+Y*24)+8))
	av = ga
	bC = ge + 8
	aa = Y
	aw = F
	goto aG
r:
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aV
	goto s
aI:
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(n+-1))))
	if gj&4 == 0 {
		goto b
	}
	aU = int64(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aU == 5 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aU
	gk = *(*int32)(unsafe.Add(a, uint32(n+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(gk)
	goto aK
aJ:
	if q&4398046511104 != 0 {
		bE = b + 1136
		*(*int64)(unsafe.Add(a, uint32(bE)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bE))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto s
j:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	g = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bF != 72 {
		goto aO
	}
	if ae != 1 {
		goto t
	}
	if base.F64_gt(g, float64(-1)) == 0 {
		goto H
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto H
	}
	u = base.I32_trunc_sat_f64_u(g)
aP:
	if 2147483646 < uint32(u) {
		goto I
	}
	if base.F64_ne(g, base.F64_convert_i32_u(u)) != 0 {
		goto I
	}
	g9 = *(*float64)(unsafe.Add(a, uint32(l0)))
	bH = base.I32_trunc_sat_f64_u(g9)
	az = f + bH
	gr = *(*int32)(unsafe.Add(a, uint32(az)))
	if uint32(gr) <= uint32(u) {
		goto u
	}
	gs = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if uint32(gs) <= uint32(u) {
		goto u
	}
	gt = *(*int32)(unsafe.Add(a, uint32(az)+4))
	r = *(*int64)(unsafe.Add(a, uint32(f+gt+u<<3)))
	if r == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(r) {
		goto aQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = r
v:
	aY = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aY
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = eb
	if base.I32_wrap_i64(aY) != 0 {
		goto aR
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(bH)
	aZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aZ
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ec
	Fn1583(m, b+1200, b+288, u)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
aR:
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ee
	x = 1
w:
	gy = *(*int32)(unsafe.Add(a, uint32(b)+1224))
	if gy == 0 {
		goto aS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = 0
	goto b
aM:
	if aW == 0 {
		goto b
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dS
	gq = Fn2487(m, b+400)
	a = m.M
	if gq == 0 {
		goto b
	}
	goto j
u:
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = aX
	goto v
t:
	d5 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d8
	Fn1683(m, b+1136, b+352, b+336)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ea
	x = ae
	goto w
aO:
	if bF&-129 != 67 {
		goto t
	}
	if ae != 1 {
		goto t
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d2
	Fn1086(m, b+1136, b+384, b+368)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = d4
	x = 1
	goto w
H:
	if base.F64_gt(g, float64(0)) != 0 {
		goto aT
	}
	bG = 0
aU:
	u = bG
	goto aP
aT:
	bG = -1
	goto aU
I:
	dT = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dW
	Fn1683(m, b+1136, b+320, b+304)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dY
	x = 1
	goto w
aQ:
	if r&4398046511104 != 0 {
		bI = b + 1136
		*(*int64)(unsafe.Add(a, uint32(bI)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bI))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto v
aS:
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 2
	ha = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	bJ = base.I32_trunc_sat_f64_u(ha)
	if bJ != 0 {
		goto aV
	}
	b5 = float64(1)
aW:
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = b5
	if bJ != 0 {
		goto b
	}
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ei
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aA == 72 {
		goto aX
	}
	if aA != 7 {
		goto aY
	}
	hb = *(*float64)(unsafe.Add(a, uint32(l2)))
	if aw != base.I32_trunc_sat_f64_u(hb) {
		goto d
	}
	gz = int32(*(*uint16)(unsafe.Add(a, uint32(bD)+6)))
	if aa != gz {
		goto d
	}
	gA = *(*int32)(unsafe.Add(a, uint32(n+-5)))
	if gA != base.I32_trunc_sat_f64_u(g) {
		goto d
	}
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if base.I32_wrap_i64(x) != gB {
		goto d
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(n+-1))))
	if gC&1 != 0 {
		goto d
	}
	ej = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ek
	z = b + 1136
	gD = m.G0
	e = gD - 48
	m.G0 = e
	bK = *(*int32)(unsafe.Add(a, _consts[0]))
	hc = *(*float64)(unsafe.Add(a, uint32(b+224)))
	bL = bK + base.I32_trunc_sat_f64_u(hc)
	gE = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	aB = bK + gE
	gF = int32(*(*uint16)(unsafe.Add(a, uint32(bL)+6)))
	if gF != 0 {
		goto aZ
	}
	bM = aB + l*20
	b6 = *(*float64)(unsafe.Add(a, uint32(bM)+8))
	D = int64(*(*uint8)(unsafe.Add(a, uint32(bM)+17)))
	if D != 58 {
		goto a0
	}
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = D
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = b6
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = D
	a0 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = a0
	*(*int64)(unsafe.Add(a, uint32(e))) = a0
	Fn2591(m, e+32, e)
	a = m.M
	el = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = el
	em = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(z))) = em
J:
	m.G0 = e + 48
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ep
a1:
	a2 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1192)))
	gN = *(*int32)(unsafe.Add(a, uint32(b)+1176))
	if gN != 1 {
		goto a2
	}
	bR = base.I32_wrap_i64(a2)
	if bR == 72 {
		goto a3
	}
	if bR != 0 {
		goto a4
	}
	Fn2501(m, 42, 67560)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	b5 = float64(0)
	goto aW
x:
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ag
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = aD
	goto a1
k:
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	hg = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	ag = eE
	aD = hg
	goto x
d:
	eA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eD
	Fn1683(m, b+1136, b+208, b+192)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	goto k
aY:
	if aA&-129 != 67 {
		goto d
	}
	if x != 1 {
		goto d
	}
	ew = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ez
	Fn1086(m, b+1136, b+176, b+160)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	goto k
aX:
	if x != 1 {
		goto d
	}
	if base.F64_gt(g, float64(-1)) == 0 {
		goto K
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto K
	}
	v = base.I32_trunc_sat_f64_u(g)
a5:
	if 2147483646 < uint32(v) {
		goto L
	}
	if base.F64_ne(g, base.F64_convert_i32_u(v)) != 0 {
		goto L
	}
	he = *(*float64)(unsafe.Add(a, uint32(l2)))
	bP = base.I32_trunc_sat_f64_u(he)
	aC = f + bP
	gG = *(*int32)(unsafe.Add(a, uint32(aC)))
	if uint32(gG) <= uint32(v) {
		goto l
	}
	gH = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if uint32(gH) <= uint32(v) {
		goto l
	}
	gI = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	s = *(*int64)(unsafe.Add(a, uint32(f+gI+v<<3)))
	if s == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(s) {
		goto a6
	}
	ag = 1
	aD = base.F64_reinterpret_i64(s)
	goto x
aZ:
	bN = l << 3
	en = int64(*(*uint8)(unsafe.Add(a, uint32(aB+l+bN&-64))))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = en
	hd = *(*float64)(unsafe.Add(a, uint32(aB+bN+l&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(z))) = hd
	goto J
a0:
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = D
	*(*float64)(unsafe.Add(a, uint32(z))) = b6
	goto J
K:
	if base.F64_gt(g, float64(0)) != 0 {
		goto a7
	}
	bO = 0
a8:
	v = bO
	goto a5
a7:
	bO = -1
	goto a8
L:
	es = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ev
	Fn1683(m, b+1136, b+272, b+256)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	goto k
l:
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(bP)
	a1 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = a1
	er = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = er
	Fn1583(m, b+1136, b+240, v)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	goto k
a6:
	if s&4398046511104 == 0 {
		goto a9
	}
	bQ = b + 1136
	*(*int64)(unsafe.Add(a, uint32(bQ)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(bQ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	hf = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	af = eq
	b7 = hf
ba:
	if base.I32_wrap_i64(af) != 0 {
		ag = af
		aD = b7
		goto x
	}
	goto l
a9:
	af = int64(uint64(s)>>43) & 255
	b7 = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto ba
a2:
	if a2 == 0 {
		goto az
	}
	eT = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eY
	Fn1126(m, b+1136, b+144, b+128, b+112)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	goto b
a4:
	eN = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b))) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eS
	Fn1126(m, b+1136, b+32, b+16, b)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	goto b
a3:
	hh = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	H = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	if base.F64_gt(H, float64(-1)) == 0 {
		goto M
	}
	if base.F64_lt(H, float64(4.294967296e+09)) == 0 {
		goto M
	}
	ab = base.I32_trunc_sat_f64_u(H)
bb:
	if 2147483646 < uint32(ab) {
		goto N
	}
	if base.F64_ne(H, base.F64_convert_i32_u(ab)) != 0 {
		goto N
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eG
	Fn2578(m, base.I32_trunc_sat_f64_u(hh), ab, b+48)
	a = m.M
	gP = m.ExcPending
	if gP != 0 {
		goto a
	}
	goto b
M:
	if base.F64_gt(H, float64(0)) != 0 {
		goto bc
	}
	bS = 0
bd:
	ab = bS
	goto bb
bc:
	bS = -1
	goto bd
N:
	eH = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eM
	Fn1126(m, b+1136, b+96, b+80, b+64)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn515(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, bh, bi, bj, bk, bl, bm, P, n, Q, R, bn, bo, bp, bq, br int64
	var S, T, bs, bt, U, V, W, X, Y, Z, bu, bv, bw, bx, by, bz int64
	var bA, bB, bC, bD, o, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO int64
	var bP, bQ, bR, bS, bT, aa, ab, bU, ac, bV, bW, bX, ad, ae, af, ag int64
	var bY, bZ, v, b0, b1, b2, ah, ai, aj, b3, b4, ak, b5, b6, b7, al int64
	var b8, b9, ca, cb, am, an, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl int64
	var p, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA int64
	var cB, ao, ap, cC, aq, cD, cE, cF, ar, as, A, at, cG, cH, cI, cJ int64
	var cK, cL, cM, au, av, cN, cO, aw, ax, cP, B, cQ, cR, cS, cT, C int64
	var cU, cV, cW, cX, cY, D, ay, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int64
	var E, c8, c9, da, db, dc, dd, de, df, dg, az, dh, di, dj, dk, dl int64
	var aA, dm, dn, do, dp, dq, aB, dr, ds, dt, aC, du, dv, dw, dx, dy int64
	var dz, dA, aD, dB, dC, dD, dE, dF, w, dG, dH, dI, dJ, aE, aF, F int64
	var dK, dL, dM, dN, dO, dP, dQ, aG, aH, G, aI, dR, dS, dT, dU int64
	var dV, b, dW, dX, aJ, t, dY, dZ, d, aK, H, d0, d1, d2, aL, d3 int32
	var d4, d5, d6, u, j, d7, d8, d9, ea, eb, ec, aM, q, aN, I, ed int32
	var ee, ef, aO, eg, eh, ei, ej, ek, el, em, en, eo, k, ep, eq, er int32
	var es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH int32
	var eI, eJ, eK, aP, r, aQ, J, eL, eM, eN, aR, eO, eP, eQ, eR, eS int32
	var eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, aS, e3, e4, aT, e5, aU int32
	var e6, aV, e7, e8, e9, K, fa, fb, aW, fc, fd, fe, l, ff, fg, fh int32
	var fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx int32
	var fy, fz, fA, fB int32
	var fC, fD, aX, L, aY, e, f, fE, fF, fG, fH, aZ, a0, a1, a2, a3 float64
	var a4, a5, a6, s, h, fI, fJ, fK, fL, fM, fN, a7, a8, a9, ba, fO float64
	var fP, fQ, fR, fS, fT, fU, N, fV, bb, x, fW, fX, bc, fY, bd, fZ float64
	var y, g, i, O, f0, z, f1, be, bf, bg float64
	_, _, _ = d7, d8, e3
	c = 0
	dV = m.G0
	b = dV - 1520
	m.G0 = b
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
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = c
	bh = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = bh
	bi = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bi
	Fn2612(m, b+1488, b+1088, 70952, 1328912)
	a = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bk
	Fn2612(m, b+1472, b+1072, 107272, 1328984)
	a = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+1480))
	if aJ != 33 {
		goto L
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bm
	t = b + 1168
	dY = 0
	dZ = m.G0
	d = dZ - 48
	m.G0 = d
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	fC = *(*float64)(unsafe.Add(a, uint32(b+1056)))
	H = aK + base.I32_trunc_sat_f64_u(fC)
	d0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if d0 == dY {
		goto M
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if d1 != 0 {
		goto N
	}
M:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = P
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = P
c:
	R = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = R
	bn = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bn
	aL = base.I32_wrap_i64(R)
	if aL == 33 {
		goto O
	}
	if aL != 6 {
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(t))) = 4665034322607079424
o:
	m.G0 = d + 48
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = br
	d3 = Fn2593(m, b+1040, 7560, 8)
	a = m.M
	L = base.F64_convert_i32_s(d3)
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = L
	if base.F64_eq(L, float64(0)) != 0 {
		goto p
	}
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = S
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = T
	bs = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = bs
	bt = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bt
	Fn2612(m, b+1392, b+1024, 70952, 1329056)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = U
	Fn2612(m, b+1360, b+1008, 107272, 1329128)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	W = 4682109738186440704
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = W
	X = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = Y
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bv
	Fn1682(m, b+1408, b+992, b+976, b+960)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	j = *(*int32)(unsafe.Add(a, uint32(b)+1416))
	d7 = base.B2i32(j != 72)
	d8 = base.B2i32(j&-129 != 67)
	aY = float64(0)
	e = aY
	f = aY
R:
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = e
	if j != 72 {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = 1
	fE = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	d9 = *(*int32)(unsafe.Add(a, uint32(u+base.I32_trunc_sat_f64_u(fE))))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = base.F64_convert_i32_u(d9)
T:
	by = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	if by != 1 {
		goto q
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	if bz != 1 {
		goto q
	}
	fF = *(*float64)(unsafe.Add(a, uint32(b)+1392))
	fG = *(*float64)(unsafe.Add(a, uint32(b)+1376))
	if base.F64_lt(fF, fG) != 0 {
		goto r
	}
	O = f
s:
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = 0
	aD = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aD
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	if dB != aD {
		goto U
	}
	f0 = *(*float64)(unsafe.Add(a, uint32(b)+1440))
	if base.F64_gt(f0, float64(0)) != 0 {
		goto t
	}
p:
	dI = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dI
	dJ = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dJ
	Fn2612(m, b+1504, b+96, 107376, 1329848)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aE
	Fn2612(m, b+1504, b+80, 107392, 1329920)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = F
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dK
	if 1 < uint64(F+-1) {
		goto V
	}
	bf = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	bg = float64(0)
	if base.F64_gt(bf, bg)|base.F64_lt(bf, bg) == 1 {
		goto d
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = 4617315517961601024
W:
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dU
X:
	m.G0 = b + 1520
	return
a:
	return
L:
	if aJ == 6 {
		goto Y
	}
	aX = float64(0)
Z:
	L = aX
	goto Q
N:
	d2 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	n = *(*int64)(unsafe.Add(a, uint32(aK+d2)))
	if n == 0 {
		Q = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = Q
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = Q
		goto c
	}
	if !(18444492273895866367 < uint64(n)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = n
		goto c
	}
	if n&4398046511104 != 0 {
		Fn2482(m, d+32, n)
		a = m.M
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto c
P:
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(t))) = 4665051914793123840
	goto o
O:
	bo = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bp
	Fn1283(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 195
	fD = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(fD))
	goto o
Y:
	aX = float64(1)
	goto Z
S:
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = bx
	Fn1690(m, b+1376, b+944)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	goto T
r:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = e
	if j != 72 {
		goto aa
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto u
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto u
	}
	q = base.I32_trunc_sat_f64_u(e)
ab:
	if 2147483646 < uint32(q) {
		goto v
	}
	if base.F64_ne(e, base.F64_convert_i32_u(q)) != 0 {
		goto v
	}
	fH = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	aN = base.I32_trunc_sat_f64_u(fH)
	I = u + aN
	ed = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(ed) <= uint32(q) {
		goto f
	}
	ee = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if uint32(ee) <= uint32(q) {
		goto f
	}
	ef = *(*int32)(unsafe.Add(a, uint32(I)+4))
	o = *(*int64)(unsafe.Add(a, uint32(u+ef+q<<3)))
	if o == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(o) {
		goto ac
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = o
g:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ab
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = bU
	if base.I32_wrap_i64(ab) != 0 {
		goto ad
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(aN)
	ac = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ac
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bV
	Fn1583(m, b+1312, b+800, q)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
ad:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bX
h:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ad
	Fn2612(m, b+1504, b+784, 107312, 1329200)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = af
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bZ
	Fn2612(m, b+1504, b+768, 107328, 1329272)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = v
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = b2
	aZ = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	Fn2612(m, b+1504, b+752, 103048, 1329344)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ah
	aj = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if 1 < uint64(aj+-1) {
		goto ae
	}
	a0 = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	a1 = float64(0)
	if base.F64_gt(a0, a1)|base.F64_lt(a0, a1) == 1 {
		goto w
	}
	g = e
	i = f
b:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = g
	e = base.F64_add(g, float64(1))
	f = i
	goto R
q:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bD
	eb = Fn2606(m, b+928, b+912)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	if eb != -1 {
		O = f
		goto s
	}
	goto r
f:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = aa
	goto g
aa:
	if j&-129 != 67 {
		goto af
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bL
	Fn1086(m, b+1504, b+864, b+848)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bN
	goto h
u:
	if base.F64_gt(e, float64(0)) != 0 {
		goto ag
	}
	aM = 0
ah:
	q = aM
	goto ab
ag:
	aM = -1
	goto ah
v:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bH
	Fn1683(m, b+1344, b+832, b+816)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	goto h
ac:
	if o&4398046511104 != 0 {
		aO = b + 1504
		*(*int64)(unsafe.Add(a, uint32(aO)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aO))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto g
af:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bR
	Fn1683(m, b+1504, b+896, b+880)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bT
	goto h
w:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	if 1 < uint64(ak+-1) {
		goto ai
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	a3 = float64(0)
	if base.F64_gt(a2, a3)|base.F64_lt(a2, a3) == 1 {
		goto x
	}
	g = e
	i = f
	goto b
ae:
	if aj == 0 {
		g = e
		i = f
		goto b
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = b4
	en = Fn2487(m, b+736)
	a = m.M
	if en == 0 {
		g = e
		i = f
		goto b
	}
	goto w
x:
	if v&-129 != 67 {
		goto y
	}
	k = base.I32_trunc_sat_f64_u(aZ)
	ep = *(*int32)(unsafe.Add(a, _consts[11]))
	if ep != k {
		goto aj
	}
	eq = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = eq
aj:
	er = *(*int32)(unsafe.Add(a, _consts[13]))
	if er != k {
		goto ak
	}
	es = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = es
ak:
	et = *(*int32)(unsafe.Add(a, _consts[15]))
	if et != k {
		goto al
	}
	eu = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = eu
al:
	ev = *(*int32)(unsafe.Add(a, _consts[17]))
	if ev != k {
		goto am
	}
	ew = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = ew
am:
	ex = *(*int32)(unsafe.Add(a, _consts[19]))
	if ex != k {
		goto an
	}
	ey = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = ey
an:
	ez = *(*int32)(unsafe.Add(a, _consts[21]))
	if ez != k {
		goto ao
	}
	eA = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = eA
ao:
	eB = *(*int32)(unsafe.Add(a, _consts[23]))
	if eB != k {
		goto ap
	}
	eC = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = eC
ap:
	eD = *(*int32)(unsafe.Add(a, _consts[25]))
	if eD != k {
		goto y
	}
	eE = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = eE
y:
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = v
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = b7
	Fn514(m, b+1504, b+704)
	a = m.M
	al = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	if 1 < uint64(al+-1) {
		goto aq
	}
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	a5 = float64(0)
	if base.F64_gt(a4, a5)|base.F64_lt(a4, a5) == 1 {
		goto z
	}
	g = e
	i = f
	goto b
ai:
	if ak == 0 {
		g = e
		i = f
		goto b
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = b6
	eo = Fn2487(m, b+720)
	a = m.M
	if eo == 0 {
		g = e
		i = f
		goto b
	}
	goto x
z:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cb
	Fn2612(m, b+1504, b+672, 107360, 1329416)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = am
	a6 = e
	s = float64(0)
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 1
	h = base.F64_add(a6, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = h
	if j != 72 {
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 1
	fI = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	eH = *(*int32)(unsafe.Add(a, uint32(u+base.I32_trunc_sat_f64_u(fI))))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(eH)
at:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	if cg != 1 {
		goto A
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	if ch != 1 {
		goto A
	}
	fJ = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	fK = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	if base.F64_lt(fJ, fK) != 0 {
		goto B
	}
i:
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = s
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = az
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	if dh != az {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 1
	fW = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_add(s, fW)
	K = b + 1344
C:
	fX = *(*float64)(unsafe.Add(a, uint32(K)))
	bc = base.F64_mul(fX, float64(8))
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = bc
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 1
	Fn2612(m, b+1504, b+192, 103048, 1329776)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aB
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dr
	if aB == 1 {
		aW = b + 1248
		goto av
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dt
	Fn1001(m, b+1504, b+176)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	aW = b + 1504
av:
	fY = *(*float64)(unsafe.Add(a, uint32(aW)))
	bd = base.F64_div(bc, base.F64_div(fY, float64(1000)))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = bd
	aC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = aC
	du = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	if du != aC {
		goto aw
	}
	fZ = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_add(bd, fZ)
ax:
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 1
	y = base.F64_add(f, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = y
	if base.F64_gt(y, float64(10)) != 0 {
		O = y
		goto s
	}
	g = base.F64_add(h, float64(-1))
	i = y
	goto b
aq:
	if al == 0 {
		g = e
		i = f
		goto b
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = b9
	eF = Fn2487(m, b+688)
	a = m.M
	if eF == 0 {
		g = e
		i = f
		goto b
	}
	goto z
as:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cd
	Fn1690(m, b+1504, b+656)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cf
	goto at
B:
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = h
	if j != 72 {
		goto ay
	}
	if base.F64_gt(h, float64(-1)) == 0 {
		goto D
	}
	if base.F64_lt(h, float64(4.294967296e+09)) == 0 {
		goto D
	}
	r = base.I32_trunc_sat_f64_u(h)
az:
	if 2147483646 < uint32(r) {
		goto E
	}
	if base.F64_ne(h, base.F64_convert_i32_u(r)) != 0 {
		goto E
	}
	fL = *(*float64)(unsafe.Add(a, uint32(b)+1408))
	aQ = base.I32_trunc_sat_f64_u(fL)
	J = u + aQ
	eL = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(eL) <= uint32(r) {
		goto j
	}
	eM = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if uint32(eM) <= uint32(r) {
		goto j
	}
	eN = *(*int32)(unsafe.Add(a, uint32(J)+4))
	p = *(*int64)(unsafe.Add(a, uint32(u+eN+r<<3)))
	if p == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(p) {
		goto aA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = p
k:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = ap
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cC
	if base.I32_wrap_i64(ap) != 0 {
		goto aB
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = base.F64_convert_i32_u(aQ)
	aq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aq
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cD
	Fn1583(m, b+1232, b+512, r)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
aB:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cF
l:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ar
	Fn2612(m, b+1504, b+496, 71064, 1329488)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = A
	at = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = A
	if A != 1 {
		goto F
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if cG != 1 {
		goto F
	}
	fM = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	fN = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	if base.F64_gt(fM, fN) != 0 {
		goto i
	}
aC:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cM
	Fn2612(m, b+1504, b+448, 107312, 1329560)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = au
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cO
	Fn2612(m, b+1504, b+432, 107328, 1329632)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ax
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cP
	B = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = B
	if 1 < uint64(B+-1) {
		goto aD
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	a8 = float64(0)
	if base.F64_gt(a7, a8)|base.F64_lt(a7, a8) == 1 {
		goto G
	}
m:
	C = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = C
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cU
	if 1 < uint64(C+-1) {
		goto aE
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	ba = float64(0)
	if base.F64_gt(a9, ba)|base.F64_lt(a9, ba) == 1 {
		goto H
	}
	x = s
n:
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = h
	a6 = h
	s = x
	goto ar
A:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cl
	eJ = Fn2606(m, b+640, b+624)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	if eJ != -1 {
		goto i
	}
	goto B
j:
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = ao
	goto k
ay:
	if j&-129 != 67 {
		goto aF
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ct
	Fn1086(m, b+1504, b+576, b+560)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cv
	goto l
D:
	if base.F64_gt(h, float64(0)) != 0 {
		goto aG
	}
	aP = 0
aH:
	r = aP
	goto az
aG:
	aP = -1
	goto aH
E:
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cp
	Fn1683(m, b+1248, b+544, b+528)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	goto l
aA:
	if p&4398046511104 != 0 {
		aR = b + 1504
		*(*int64)(unsafe.Add(a, uint32(aR)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aR))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto k
aF:
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cz
	Fn1683(m, b+1504, b+608, b+592)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cB
	goto l
F:
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cK
	eT = Fn2606(m, b+480, b+464)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	if eT == 1 {
		goto i
	}
	goto aC
G:
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cT
	Fn514(m, b+1312, b+400)
	a = m.M
	goto m
aD:
	if B == 0 {
		goto m
	}
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cR
	eX = Fn2487(m, b+416)
	a = m.M
	if eX == 0 {
		goto m
	}
	goto G
H:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cY
	Fn2612(m, b+1504, b+368, 107360, 1329704)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = D
	ay = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = D
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	fO = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	if D != 1 {
		goto I
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if c0 != 1 {
		goto I
	}
	fP = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	fQ = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	if base.F64_lt(fP, fQ) == 0 {
		goto J
	}
	N = float64(1)
K:
	if cZ == 1 {
		bb = fO
		goto aI
	}
	df = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dg
	Fn1001(m, b+1504, b+256)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	fV = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	bb = fV
aI:
	x = base.F64_add(base.F64_mul(bb, N), s)
	goto n
aE:
	if C == 0 {
		x = s
		goto n
	}
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cW
	eY = Fn2487(m, b+384)
	a = m.M
	if eY == 0 {
		x = s
		goto n
	}
	goto H
J:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	if c5 == 1 {
		aS = b + 1280
		goto aJ
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c7
	Fn1001(m, b+1504, b+320)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	aS = b + 1504
aJ:
	fR = *(*float64)(unsafe.Add(a, uint32(aS)))
	E = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	e3 = base.B2i32(E == 1)
	if E == 1 {
		aT = b + 1216
		goto aK
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c9
	Fn1001(m, b+1104, b+304)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	aT = b + 1104
aK:
	fS = *(*float64)(unsafe.Add(a, uint32(aT)))
	da = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	if da == 1 {
		aU = b + 1264
		goto aL
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dc
	Fn1001(m, b+1504, b+288)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	aU = b + 1504
aL:
	fT = *(*float64)(unsafe.Add(a, uint32(aU)))
	if E == 1 {
		aV = b + 1216
		goto aM
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = de
	Fn1001(m, b+1104, b+272)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	aV = b + 1104
aM:
	fU = *(*float64)(unsafe.Add(a, uint32(aV)))
	N = base.F64_div(base.F64_sub(fR, fS), base.F64_sub(fT, fU))
	goto K
I:
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c4
	e0 = Fn2606(m, b+352, b+336)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	if e0 != -1 {
		goto J
	}
	N = float64(1)
	goto K
au:
	di = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dl
	Fn1501(m, b+1504, b+240, b+224)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aA
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = dm
	if aA == 1 {
		K = b + 1344
		goto C
	}
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = do
	Fn1001(m, b+1504, b+208)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	K = b + 1504
	goto C
aw:
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dy
	Fn1004(m, b+1504, b+160, b+144)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = dA
	goto ax
t:
	z = *(*float64)(unsafe.Add(a, uint32(b)+1424))
	w = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	if w&-129 != 67 {
		goto aN
	}
	l = base.I32_trunc_sat_f64_u(z)
	ff = *(*int32)(unsafe.Add(a, _consts[11]))
	if ff != l {
		goto aO
	}
	fg = 0
	*(*int32)(unsafe.Add(a, _consts[12])) = fg
aO:
	fh = *(*int32)(unsafe.Add(a, _consts[13]))
	if fh != l {
		goto aP
	}
	fi = 0
	*(*int32)(unsafe.Add(a, _consts[14])) = fi
aP:
	fj = *(*int32)(unsafe.Add(a, _consts[15]))
	if fj != l {
		goto aQ
	}
	fk = 0
	*(*int32)(unsafe.Add(a, _consts[16])) = fk
aQ:
	fl = *(*int32)(unsafe.Add(a, _consts[17]))
	if fl != l {
		goto aR
	}
	fm = 0
	*(*int32)(unsafe.Add(a, _consts[18])) = fm
aR:
	fn = *(*int32)(unsafe.Add(a, _consts[19]))
	if fn != l {
		goto aS
	}
	fo = 0
	*(*int32)(unsafe.Add(a, _consts[20])) = fo
aS:
	fp = *(*int32)(unsafe.Add(a, _consts[21]))
	if fp != l {
		goto aT
	}
	fq = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = fq
aT:
	fr = *(*int32)(unsafe.Add(a, _consts[23]))
	if fr != l {
		goto aU
	}
	fs = 0
	*(*int32)(unsafe.Add(a, _consts[24])) = fs
aU:
	ft = *(*int32)(unsafe.Add(a, _consts[25]))
	if ft != l {
		goto aV
	}
	fu = 0
	*(*int32)(unsafe.Add(a, _consts[26])) = fu
aV:
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = z
aW:
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b))) = dH
	Fn1001(m, b+1504, b)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	f1 = *(*float64)(unsafe.Add(a, uint32(b)+1504))
	be = f1
aX:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_div(base.F64_div(be, O), float64(1e+06))
	goto X
U:
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dF
	fd = Fn2606(m, b+128, b+112)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	if fd != -1 {
		goto p
	}
	goto t
aN:
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = w
	if w == 1 {
		be = z
		goto aX
	}
	goto aW
d:
	dN = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dN
	dO = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dO
	Fn2612(m, b+1456, b+48, 107376, 1329992)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dQ
	Fn2612(m, b+1504, b+32, 107392, 1330064)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aG
	Fn2612(m, b+1504, b+16, 107408, 1330136)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = G
	aI = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = aI
	if base.I32_wrap_i64(G) != 1 {
		goto e
	}
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dS
	goto W
V:
	if F == 0 {
		goto e
	}
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dM
	fy = Fn2487(m, b+64)
	a = m.M
	if fy == 0 {
		goto e
	}
	goto d
	goto d
}
func Fn608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var d, S, cu, at, cv, cw, cx, cy, cz, cA, cB, au, cC, cD, cE, cF int64
	var cG, cH, cI, av, cJ, cK, cL, cM, cN, cO, cP, aw, cQ, cR, cS, cT int64
	var cU, cV, cW, ax, cX, cY, cZ, c0, c1, c2, ay, c3, c4, c5, c6, c7 int64
	var c8, c9, da, db, dc, dd, r, az, aA, de, df, dg, dh, di, dj, aB int64
	var dk, dl, dm, dn, aC, do, aD, dp, dq, dr, ds, dt, T, du, dv, dw int64
	var U, dx, dy, x, aE, dz, dA, dB, dC, s, dD, dE, dF, dG, dH, dI int64
	var dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, aF, aG, dU, aH, dV int64
	var dW, dX, dY, dZ, V, d0, d1, d2, aI, d3, d4, aJ, aK, D, d5, d6 int64
	var d7, d8, d9, t, ea, W, aL, eb, ec, X, ed, ee, ef, eg, eh, ei int64
	var ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey int64
	var ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN, aM int64
	var eO, eP, eQ, eR, eS, eT, eU, eV, eW, aN, eX, eY, eZ, e0, Y, e1 int64
	var e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh int64
	var fi, b, aO, c, f, fj, E, Z, fk, aP, aQ, aR, aS, fl, aT, fm int32
	var aU, aV, fn, fo, fp, aW, g, fq, F, aa, fr, aX, aY, aZ, a0, fs int32
	var a1, ft, a2, a3, fu, fv, fw, a4, h, fx, G, ab, fy, a5, a6, a7 int32
	var a8, fz, a9, fA, ba, bb, fB, fC, fD, bc, i, fE, H, ac, fF, bd int32
	var be, bf, bg, fG, bh, fH, bi, bj, fI, fJ, fK, bk, j, fL, I, ad int32
	var fM, bl, bm, bn, bo, fN, bp, fO, bq, br, fP, fQ, fR, bs, k, fS int32
	var J, ae, fT, bt, bu, bv, fU, fV, bw, fW, bx, by, fX, fY, fZ, l int32
	var af, bz, y, bA, K, f0, f1, f2, f3, f4, f5, L, f6, bB, f7, f8 int32
	var f9, ga, gb, gc, bC, bD, ag, N, ah, gd, bE, ai, aj, n, o, ge int32
	var gf, gg, bF, gh, gi, gj, gk, gl, gm, gn, gp, gq, O, gr, gs, gt int32
	var gu, gv, w, gw, e, bG, bH, gx, ak, gy, bI, bJ, bK, u, bL, al int32
	var gz, gA, gB, bM, gC, gD, gE, gF, gG, gH, bN, bO, v, bP, am, gI int32
	var gJ, gK, bQ, gL, gM, gN, gO, gP, bR, gQ, bS, P, gR, gS, gT, gU int32
	var bT, gV, gW, gX, gY, gZ, g0, g1, bU, bV, g2, bW, an, bX, p, g3 int32
	var Q, ao, g4, bY, bZ, b0, b1, g5, b2, g6, b3, b4, g7, g8, g9, b5 int32
	var b6, ap, b7, q, ha, R, aq, hb, b8, b9, ca, cb, hc, cc, hd, cd int32
	var ce, he, hf, hg int32
	var hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, cf, hs, cg, ch, ht float64
	var hu, ci, cj, z, hv, hw, ck, hx, A, hy, cl, cm, B, hz, hA, cn float64
	var hB, ar, C, hC, hD, co, hE, cp, hF, hG, cq, as, cr, cs, ct, hH float64
	_, _ = f2, f9
	d = 0
	fi = m.G0
	b = fi - 1216
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if base.I32_wrap_i64(S) == 0 {
		goto T
	}
	aO = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	hh = *(*float64)(unsafe.Add(a, uint32(l3)))
	cu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cu == 7 {
		goto U
	}
	f = aO
V:
	if f == 0 {
		E = aO
		goto W
	}
	fj = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	E = fj
W:
	if E == 0 {
		goto x
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c+E<<2&28)+uint32(_consts[27])))
	if int32(uint32(Z)>>16) != E {
		goto x
	}
	at = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	aP = c + fk
	aQ = Z & 65535
	aR = 3
	aS = aQ << (uint(aR) % 32)
	hi = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(aP+aS+Z&65528)+8)) = hi
	*(*uint8)(unsafe.Add(a, uint32(aP+aQ+aS&524224))) = uint8(at)
	if uint32(base.I32_wrap_i64(at)) < uint32(aR) {
		goto e
	}
	fl = 0
	aT = *(*int32)(unsafe.Add(a, _consts[28]))
	if aT == fl {
		goto e
	}
	if uint32(f) < uint32(aT) {
		goto X
	}
	fm = *(*int32)(unsafe.Add(a, _consts[29]))
	aU = int32(uint32(f) >> 5)
	aV = fm + aU&134217472 + aU&224
	cv = *(*int64)(unsafe.Add(a, uint32(aV)))
	cw = *(*int64)(unsafe.Add(a, uint32(aV)+16))
	if cv&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(f)>>4)))%64))&(cw^-1) == 0 {
		goto e
	}
X:
	fn = *(*int32)(unsafe.Add(a, _consts[30]))
	fo = 1
	*(*uint8)(unsafe.Add(a, uint32(fn+int32(uint32(f)>>9)))) = uint8(fo)
e:
	aW = 0
	hj = *(*float64)(unsafe.Add(a, uint32(l3)))
	cB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cB == 7 {
		goto Y
	}
	g = aW
Z:
	if g == 0 {
		F = aW
		goto aa
	}
	fq = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	F = fq
aa:
	if F == 0 {
		goto y
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+F<<2&28)+uint32(_consts[31])))
	if int32(uint32(aa)>>16) != F {
		goto y
	}
	au = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	fr = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	aX = c + fr
	aY = aa & 65535
	aZ = 3
	a0 = aY << (uint(aZ) % 32)
	hk = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(aX+a0+aa&65528)+8)) = hk
	*(*uint8)(unsafe.Add(a, uint32(aX+aY+a0&524224))) = uint8(au)
	if uint32(base.I32_wrap_i64(au)) < uint32(aZ) {
		goto f
	}
	fs = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[28]))
	if a1 == fs {
		goto f
	}
	if uint32(g) < uint32(a1) {
		goto ab
	}
	ft = *(*int32)(unsafe.Add(a, _consts[29]))
	a2 = int32(uint32(g) >> 5)
	a3 = ft + a2&134217472 + a2&224
	cC = *(*int64)(unsafe.Add(a, uint32(a3)))
	cD = *(*int64)(unsafe.Add(a, uint32(a3)+16))
	if cC&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(g)>>4)))%64))&(cD^-1) == 0 {
		goto f
	}
ab:
	fu = *(*int32)(unsafe.Add(a, _consts[30]))
	fv = 1
	*(*uint8)(unsafe.Add(a, uint32(fu+int32(uint32(g)>>9)))) = uint8(fv)
f:
	a4 = 0
	hl = *(*float64)(unsafe.Add(a, uint32(l3)))
	cI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cI == 7 {
		goto ac
	}
	h = a4
ad:
	if h == 0 {
		G = a4
		goto ae
	}
	fx = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	G = fx
ae:
	if G == 0 {
		goto z
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+G<<2&28)+uint32(_consts[32])))
	if int32(uint32(ab)>>16) != G {
		goto z
	}
	av = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	a5 = c + fy
	a6 = ab & 65535
	a7 = 3
	a8 = a6 << (uint(a7) % 32)
	hm = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(a5+a8+ab&65528)+8)) = hm
	*(*uint8)(unsafe.Add(a, uint32(a5+a6+a8&524224))) = uint8(av)
	if uint32(base.I32_wrap_i64(av)) < uint32(a7) {
		goto g
	}
	fz = 0
	a9 = *(*int32)(unsafe.Add(a, _consts[28]))
	if a9 == fz {
		goto g
	}
	if uint32(h) < uint32(a9) {
		goto af
	}
	fA = *(*int32)(unsafe.Add(a, _consts[29]))
	ba = int32(uint32(h) >> 5)
	bb = fA + ba&134217472 + ba&224
	cJ = *(*int64)(unsafe.Add(a, uint32(bb)))
	cK = *(*int64)(unsafe.Add(a, uint32(bb)+16))
	if cJ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(h)>>4)))%64))&(cK^-1) == 0 {
		goto g
	}
af:
	fB = *(*int32)(unsafe.Add(a, _consts[30]))
	fC = 1
	*(*uint8)(unsafe.Add(a, uint32(fB+int32(uint32(h)>>9)))) = uint8(fC)
g:
	bc = 0
	hn = *(*float64)(unsafe.Add(a, uint32(l3)))
	cP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cP == 7 {
		goto ag
	}
	i = bc
ah:
	if i == 0 {
		H = bc
		goto ai
	}
	fE = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	H = fE
ai:
	if H == 0 {
		goto A
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+H<<2&28)+uint32(_consts[33])))
	if int32(uint32(ac)>>16) != H {
		goto A
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	bd = c + fF
	be = ac & 65535
	bf = 3
	bg = be << (uint(bf) % 32)
	ho = *(*float64)(unsafe.Add(a, uint32(l7)))
	*(*float64)(unsafe.Add(a, uint32(bd+bg+ac&65528)+8)) = ho
	*(*uint8)(unsafe.Add(a, uint32(bd+be+bg&524224))) = uint8(aw)
	if uint32(base.I32_wrap_i64(aw)) < uint32(bf) {
		goto h
	}
	fG = 0
	bh = *(*int32)(unsafe.Add(a, _consts[28]))
	if bh == fG {
		goto h
	}
	if uint32(i) < uint32(bh) {
		goto aj
	}
	fH = *(*int32)(unsafe.Add(a, _consts[29]))
	bi = int32(uint32(i) >> 5)
	bj = fH + bi&134217472 + bi&224
	cQ = *(*int64)(unsafe.Add(a, uint32(bj)))
	cR = *(*int64)(unsafe.Add(a, uint32(bj)+16))
	if cQ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(i)>>4)))%64))&(cR^-1) == 0 {
		goto h
	}
aj:
	fI = *(*int32)(unsafe.Add(a, _consts[30]))
	fJ = 1
	*(*uint8)(unsafe.Add(a, uint32(fI+int32(uint32(i)>>9)))) = uint8(fJ)
h:
	bk = 0
	hp = *(*float64)(unsafe.Add(a, uint32(l3)))
	cW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if cW == 7 {
		goto ak
	}
	j = bk
al:
	if j == 0 {
		I = bk
		goto am
	}
	fL = int32(*(*uint16)(unsafe.Add(a, uint32(c+j)+6)))
	I = fL
am:
	if I == 0 {
		goto B
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+I<<2&28)+uint32(_consts[34])))
	if int32(uint32(ad)>>16) != I {
		goto B
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	fM = *(*int32)(unsafe.Add(a, uint32(c+j)+12))
	bl = c + fM
	bm = ad & 65535
	bn = 3
	bo = bm << (uint(bn) % 32)
	hq = *(*float64)(unsafe.Add(a, uint32(l8)))
	*(*float64)(unsafe.Add(a, uint32(bl+bo+ad&65528)+8)) = hq
	*(*uint8)(unsafe.Add(a, uint32(bl+bm+bo&524224))) = uint8(ax)
	if uint32(base.I32_wrap_i64(ax)) < uint32(bn) {
		goto i
	}
	fN = 0
	bp = *(*int32)(unsafe.Add(a, _consts[28]))
	if bp == fN {
		goto i
	}
	if uint32(j) < uint32(bp) {
		goto an
	}
	fO = *(*int32)(unsafe.Add(a, _consts[29]))
	bq = int32(uint32(j) >> 5)
	br = fO + bq&134217472 + bq&224
	cX = *(*int64)(unsafe.Add(a, uint32(br)))
	cY = *(*int64)(unsafe.Add(a, uint32(br)+16))
	if cX&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(j)>>4)))%64))&(cY^-1) == 0 {
		goto i
	}
an:
	fP = *(*int32)(unsafe.Add(a, _consts[30]))
	fQ = 1
	*(*uint8)(unsafe.Add(a, uint32(fP+int32(uint32(j)>>9)))) = uint8(fQ)
i:
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = 0
	ay = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ay
	bs = 0
	hr = *(*float64)(unsafe.Add(a, uint32(l3)))
	c3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if c3 == ay {
		goto ao
	}
	k = bs
ap:
	if k == 0 {
		J = bs
		goto aq
	}
	fS = int32(*(*uint16)(unsafe.Add(a, uint32(c+k)+6)))
	J = fS
aq:
	if J == 0 {
		goto C
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+J<<2&28)+uint32(_consts[35])))
	if int32(uint32(ae)>>16) != J {
		goto C
	}
	fT = *(*int32)(unsafe.Add(a, uint32(c+k)+12))
	bt = c + fT
	bu = ae & 65535
	bv = bu << 3
	*(*int64)(unsafe.Add(a, uint32(bt+bv+ae&65528)+8)) = 0
	fU = 7
	*(*uint8)(unsafe.Add(a, uint32(bt+bu+bv&524224))) = uint8(fU)
	fV = 0
	bw = *(*int32)(unsafe.Add(a, _consts[28]))
	if bw == fV {
		goto p
	}
	if uint32(k) < uint32(bw) {
		goto ar
	}
	fW = *(*int32)(unsafe.Add(a, _consts[29]))
	bx = int32(uint32(k) >> 5)
	by = fW + bx&134217472 + bx&224
	c4 = *(*int64)(unsafe.Add(a, uint32(by)))
	c5 = *(*int64)(unsafe.Add(a, uint32(by)+16))
	if c4&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(k)>>4)))%64))&(c5^-1) == 0 {
		goto p
	}
ar:
	fX = *(*int32)(unsafe.Add(a, _consts[30]))
	fY = 1
	*(*uint8)(unsafe.Add(a, uint32(fX+int32(uint32(k)>>9)))) = uint8(fY)
p:
	l = c + l1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	cf = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = base.I64_extend_i32_u(af)
	bz = 0
	if af != 7 {
		L = bz
		goto q
	}
	y = base.I32_trunc_sat_f64_u(cf)
	bA = c + y
	K = int32(*(*uint16)(unsafe.Add(a, uint32(bA)+6)))
	if K == 0 {
		L = y
		goto q
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = db
	f0 = Fn1158(m, b+736)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	if f0 != 0 {
		L = y
		goto q
	}
	f2 = 0
	f3 = *(*int32)(unsafe.Add(a, _consts[0]))
	f4 = *(*int32)(unsafe.Add(a, _consts[7]))
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(f3+f4+K*24)+22)))
	if f5 == 0 {
		goto as
	}
	L = y
q:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dd
	Fn1005(m, b+1200, b+720)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	hs = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	bB = base.I32_trunc_sat_f64_u(hs)
	f7 = *(*int32)(unsafe.Add(a, uint32(c+bB)))
	bC = bB
	bD = bz
	ag = f7
	N = 65536
	ah = L
at:
	gd = *(*int32)(unsafe.Add(a, _consts[8]))
	if ag == 0 {
		goto au
	}
	bE = c + ah
	ai = c + bC
	aj = c
	n = 0
	o = bD + c + 9
av:
	if N != 65536 {
		goto aw
	}
	ge = *(*int32)(unsafe.Add(a, uint32(ai)))
	if uint32(ge) <= uint32(n) {
		goto r
	}
	gf = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if uint32(gf) <= uint32(n) {
		goto r
	}
	gg = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	r = *(*int64)(unsafe.Add(a, uint32(aj+gg)))
	if r == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(r) {
		goto ax
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = r
s:
	de = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = df
ay:
	gj = int32(*(*uint16)(unsafe.Add(a, uint32(bE)+6)))
	if N == gj {
		goto j
	}
	if af != 7 {
		goto az
	}
	gk = *(*int32)(unsafe.Add(a, _consts[8]))
	if gk == gd {
		goto j
	}
az:
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dj
	Fn1523(m, b+992, b+704, b+688)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	if 1 < uint64(aB+-1) {
		goto aA
	}
	cg = *(*float64)(unsafe.Add(a, uint32(b)+992))
	ch = float64(0)
	if base.F64_gt(cg, ch)|base.F64_lt(cg, ch) == 1 {
		goto j
	}
b:
	bT = n + 1
	if ag != bT {
		aj = aj + 8
		n = bT
		o = o + 12
		goto av
	}
au:
	cp = *(*float64)(unsafe.Add(a, uint32(l3)))
	eV = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eW
	Fn2612(m, b+1152, b+112, 82200, 1104488)
	a = m.M
	gV = m.ExcPending
	if gV != 0 {
		goto a
	}
	aN = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	if aN == 0 {
		goto aB
	}
	if aN != 7 {
		goto D
	}
	hF = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	if base.I32_trunc_sat_f64_u(hF) != 0 {
		goto D
	}
aB:
	eX = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eY
	Fn2612(m, b+1136, b+64, 82416, 1104632)
	a = m.M
	gW = m.ExcPending
	if gW != 0 {
		goto a
	}
	gX = *(*int32)(unsafe.Add(a, uint32(b)+1144))
	hG = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	as = base.F64_convert_i32_u(base.B2i32(gX == 2) & base.B2i32(base.I32_trunc_sat_f64_u(hG) == 0))
aC:
	cr = float64(0)
	if base.F64_gt(as, cr)|base.F64_lt(as, cr) != 1 {
		goto t
	}
aD:
	bU = 1096
	bV = 1104
aE:
	g2 = *(*int32)(unsafe.Add(a, uint32(l)))
	bW = c + g2
	an = int32(*(*uint8)(unsafe.Add(a, uint32(bW+bV))))
	cs = *(*float64)(unsafe.Add(a, uint32(bW+bU)))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = base.I64_extend_i32_u(an) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = S
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = cp
	bX = 0
	if S == 7 {
		goto aF
	}
	p = bX
aG:
	if p == 0 {
		Q = bX
		goto aH
	}
	g3 = int32(*(*uint16)(unsafe.Add(a, uint32(c+p)+6)))
	Q = g3
aH:
	if Q == 0 {
		goto E
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c+Q<<2&28)+uint32(_consts[36])))
	if int32(uint32(ao)>>16) != Q {
		goto E
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(c+p)+12))
	bY = c + g4
	bZ = ao & 65535
	b0 = 3
	b1 = bZ << (uint(b0) % 32)
	*(*float64)(unsafe.Add(a, uint32(bY+b1+ao&65528)+8)) = cs
	*(*uint8)(unsafe.Add(a, uint32(bY+bZ+b1&524224))) = uint8(an)
	if uint32(an&255) < uint32(b0) {
		goto k
	}
	g5 = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[28]))
	if b2 == g5 {
		goto k
	}
	if uint32(p) < uint32(b2) {
		goto aI
	}
	g6 = *(*int32)(unsafe.Add(a, _consts[29]))
	b3 = int32(uint32(p) >> 5)
	b4 = g6 + b3&134217472 + b3&224
	e3 = *(*int64)(unsafe.Add(a, uint32(b4)))
	e4 = *(*int64)(unsafe.Add(a, uint32(b4)+16))
	if e3&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(p)>>4)))%64))&(e4^-1) == 0 {
		goto k
	}
aI:
	g7 = *(*int32)(unsafe.Add(a, _consts[30]))
	g8 = 1
	*(*uint8)(unsafe.Add(a, uint32(g7+int32(uint32(p)>>9)))) = uint8(g8)
k:
	b5 = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(b5)
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 37
	b6 = c + b5
	ct = *(*float64)(unsafe.Add(a, uint32(b6)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = ct
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+1120)))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = base.I64_extend_i32_u(ap) & 255
	b7 = 0
	hH = *(*float64)(unsafe.Add(a, uint32(l3)))
	e9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if e9 == 7 {
		goto aJ
	}
	q = b7
aK:
	if q == 0 {
		R = b7
		goto aL
	}
	ha = int32(*(*uint16)(unsafe.Add(a, uint32(c+q)+6)))
	R = ha
aL:
	if R == 0 {
		goto F
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c+R<<2&28)+uint32(_consts[37])))
	if int32(uint32(aq)>>16) != R {
		goto F
	}
	hb = *(*int32)(unsafe.Add(a, uint32(c+q)+12))
	b8 = c + hb
	b9 = aq & 65535
	ca = 3
	cb = b9 << (uint(ca) % 32)
	*(*float64)(unsafe.Add(a, uint32(b8+cb+aq&65528)+8)) = ct
	*(*uint8)(unsafe.Add(a, uint32(b8+b9+cb&524224))) = uint8(ap)
	if uint32(ap&255) < uint32(ca) {
		goto c
	}
	hc = 0
	cc = *(*int32)(unsafe.Add(a, _consts[28]))
	if cc == hc {
		goto c
	}
	if uint32(q) < uint32(cc) {
		goto aM
	}
	hd = *(*int32)(unsafe.Add(a, _consts[29]))
	cd = int32(uint32(q) >> 5)
	ce = hd + cd&134217472 + cd&224
	fa = *(*int64)(unsafe.Add(a, uint32(ce)))
	fb = *(*int64)(unsafe.Add(a, uint32(ce)+16))
	if fa&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(q)>>4)))%64))&(fb^-1) == 0 {
		goto c
	}
aM:
	he = *(*int32)(unsafe.Add(a, _consts[30]))
	hf = 1
	*(*uint8)(unsafe.Add(a, uint32(he+int32(uint32(q)>>9)))) = uint8(hf)
c:
	fg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fh
	m.G0 = b + 1216
	return
T:
	Fn2501(m, 42, 67560)
	a = m.M
	g1 = m.ExcPending
	if g1 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	f = base.I32_trunc_sat_f64_u(hh)
	goto V
x:
	cx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cA
	Fn1531(m, b+1200, b+928, 82304, b+912, 1104056, 1)
	a = m.M
	fp = m.ExcPending
	if fp == 0 {
		goto e
	}
a:
	return
Y:
	g = base.I32_trunc_sat_f64_u(hj)
	goto Z
y:
	cE = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cH
	Fn1531(m, b+1200, b+896, 82320, b+880, 1104128, 1)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	goto f
ac:
	h = base.I32_trunc_sat_f64_u(hl)
	goto ad
z:
	cL = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cO
	Fn1531(m, b+1200, b+864, 68448, b+848, 1104200, 1)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	goto g
ag:
	i = base.I32_trunc_sat_f64_u(hn)
	goto ah
A:
	cS = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cV
	Fn1531(m, b+1200, b+832, 82336, b+816, 1104272, 1)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	goto h
ak:
	j = base.I32_trunc_sat_f64_u(hp)
	goto al
B:
	cZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(l8)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l8)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c2
	Fn1531(m, b+1200, b+800, 82352, b+784, 1104344, 1)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	goto i
ao:
	k = base.I32_trunc_sat_f64_u(hr)
	goto ap
C:
	c6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c9
	Fn1531(m, b+1200, b+768, 82368, b+752, 1104416, 1)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	goto p
as:
	f8 = int32(*(*uint16)(unsafe.Add(a, uint32(bA))))
	f9 = 0
	ga = *(*int32)(unsafe.Add(a, _consts[0]))
	gb = *(*int32)(unsafe.Add(a, _consts[7]))
	gc = *(*int32)(unsafe.Add(a, uint32(ga+gb+K*24)+8))
	bC = 0
	bD = gc + 8
	ag = f8
	N = K
	ah = y
	goto at
aN:
	Fn2501(m, 42, 67560)
	a = m.M
	g0 = m.ExcPending
	if g0 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aA
	goto s
aw:
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(o+-1))))
	if gh&4 == 0 {
		goto b
	}
	az = int64(*(*uint8)(unsafe.Add(a, uint32(o))))
	if az == 5 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = az
	gi = *(*int32)(unsafe.Add(a, uint32(o+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(gi)
	goto ay
ax:
	if r&4398046511104 != 0 {
		bF = b + 1200
		*(*int64)(unsafe.Add(a, uint32(bF)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto s
j:
	ht = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = ht
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dn
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = aC
	do = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = do
	Fn2612(m, b+1200, b+656, 67016, 1467800)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	hu = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = hu
	aD = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aD
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dt
	Fn1682(m, b+1104, b+640, b+624, b+608)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = T
	du = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = du
	if 1 < uint64(T+-1) {
		goto aO
	}
	ci = *(*float64)(unsafe.Add(a, uint32(b)+1104))
	cj = float64(0)
	if base.F64_gt(ci, cj)|base.F64_lt(ci, cj) == 1 {
		goto G
	}
	goto b
aA:
	if aB == 0 {
		goto b
	}
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dl
	gm = Fn2487(m, b+672)
	a = m.M
	if gm == 0 {
		goto b
	}
	goto j
G:
	z = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = z
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	U = base.I64_extend_i32_u(O)
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = U
	if O != 7 {
		goto aP
	}
	if ah != base.I32_trunc_sat_f64_u(z) {
		goto d
	}
	gr = int32(*(*uint16)(unsafe.Add(a, uint32(bE)+6)))
	if N != gr {
		goto d
	}
	gs = *(*int32)(unsafe.Add(a, uint32(o+-5)))
	hv = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	if gs != base.I32_trunc_sat_f64_u(hv) {
		goto d
	}
	gt = *(*int32)(unsafe.Add(a, uint32(b)+1128))
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if gt != gu {
		goto d
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(o+-1))))
	if gv&1 != 0 {
		goto d
	}
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dy
	w = b + 1056
	gw = m.G0
	e = gw - 48
	m.G0 = e
	bG = *(*int32)(unsafe.Add(a, _consts[0]))
	hw = *(*float64)(unsafe.Add(a, uint32(b+464)))
	bH = bG + base.I32_trunc_sat_f64_u(hw)
	gx = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	ak = bG + gx
	gy = int32(*(*uint16)(unsafe.Add(a, uint32(bH)+6)))
	if gy != 0 {
		goto aQ
	}
	bI = ak + n*20
	ck = *(*float64)(unsafe.Add(a, uint32(bI)+8))
	x = int64(*(*uint8)(unsafe.Add(a, uint32(bI)+17)))
	if x != 58 {
		goto aR
	}
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = x
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = ck
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = x
	aE = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aE
	*(*int64)(unsafe.Add(a, uint32(e))) = aE
	Fn2591(m, e+32, e)
	a = m.M
	dz = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(w))) = dA
H:
	m.G0 = e + 48
aS:
	V = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = V
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(l4))) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = d2
	aI = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	hy = *(*float64)(unsafe.Add(a, uint32(l3)))
	if 1 < uint64(V+-1) {
		goto aT
	}
	cl = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	cm = float64(0)
	if base.F64_gt(cl, cm)|base.F64_lt(cl, cm) == 1 {
		goto I
	}
J:
	bN = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	if bN != 72 {
		goto aU
	}
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if d9 != 1 {
		goto u
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	if base.F64_gt(B, float64(-1)) == 0 {
		goto K
	}
	if base.F64_lt(B, float64(4.294967296e+09)) == 0 {
		goto K
	}
	v = base.I32_trunc_sat_f64_u(B)
aV:
	if 2147483646 < uint32(v) {
		goto L
	}
	if base.F64_ne(B, base.F64_convert_i32_u(v)) != 0 {
		goto L
	}
	hz = *(*float64)(unsafe.Add(a, uint32(l7)))
	bP = base.I32_trunc_sat_f64_u(hz)
	am = c + bP
	gI = *(*int32)(unsafe.Add(a, uint32(am)))
	if uint32(gI) <= uint32(v) {
		goto l
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if uint32(gJ) <= uint32(v) {
		goto l
	}
	gK = *(*int32)(unsafe.Add(a, uint32(am)+4))
	t = *(*int64)(unsafe.Add(a, uint32(c+gK+v<<3)))
	if t == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(t) {
		goto aW
	}
	X = 1
	ar = base.F64_reinterpret_i64(t)
M:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = X
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = ar
v:
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = ex
aX:
	gP = *(*int32)(unsafe.Add(a, uint32(b)+1048))
	if gP != 1 {
		goto aY
	}
	bR = base.I32_wrap_i64(aI)
	if bR == 72 {
		goto aZ
	}
	if bR != 0 {
		goto a0
	}
	Fn2501(m, 42, 67560)
	a = m.M
	gQ = m.ExcPending
	if gQ != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	if T == 0 {
		goto b
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dw
	gq = Fn2487(m, b+592)
	a = m.M
	if gq == 0 {
		goto b
	}
	goto G
m:
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dZ
	goto aS
n:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aG
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = dU
	if base.I32_wrap_i64(aG) != 0 {
		goto a1
	}
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(bL)
	aH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aH
	dV = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dV
	Fn1583(m, b+1008, b+512, u)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto a
	}
a1:
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dX
	goto m
w:
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = aF
	goto n
o:
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dR
	Fn1683(m, b+1200, b+496, b+480)
	a = m.M
	gE = m.ExcPending
	if gE != 0 {
		goto a
	}
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dT
	goto m
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = z
	goto o
aP:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = z
	if O != 72 {
		goto a2
	}
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if dC != 1 {
		goto o
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	if base.F64_gt(A, float64(-1)) == 0 {
		goto N
	}
	if base.F64_lt(A, float64(4.294967296e+09)) == 0 {
		goto N
	}
	u = base.I32_trunc_sat_f64_u(A)
a3:
	if 2147483646 < uint32(u) {
		goto O
	}
	if base.F64_ne(A, base.F64_convert_i32_u(u)) != 0 {
		goto O
	}
	bL = base.I32_trunc_sat_f64_u(z)
	al = c + bL
	gz = *(*int32)(unsafe.Add(a, uint32(al)))
	if uint32(gz) <= uint32(u) {
		goto w
	}
	gA = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if uint32(gA) <= uint32(u) {
		goto w
	}
	gB = *(*int32)(unsafe.Add(a, uint32(al)+4))
	s = *(*int64)(unsafe.Add(a, uint32(c+gB+u<<3)))
	if s == 0 {
		goto w
	}
	if 18444492273895866367 < uint64(s) {
		goto a4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = s
	goto n
aQ:
	bJ = n << 3
	dB = int64(*(*uint8)(unsafe.Add(a, uint32(ak+n+bJ&-64))))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = dB
	hx = *(*float64)(unsafe.Add(a, uint32(ak+bJ+n&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(w))) = hx
	goto H
aR:
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = x
	*(*float64)(unsafe.Add(a, uint32(w))) = ck
	goto H
a2:
	if O&127 != 67 {
		goto o
	}
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if dH != 1 {
		goto o
	}
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = dL
	Fn1086(m, b+1200, b+576, b+560)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dN
	goto m
N:
	if base.F64_gt(A, float64(0)) != 0 {
		goto a5
	}
	bK = 0
a6:
	u = bK
	goto a3
a5:
	bK = -1
	goto a6
O:
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dG
	Fn1683(m, b+1024, b+544, b+528)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	goto m
a4:
	if s&4398046511104 != 0 {
		bM = b + 1200
		*(*int64)(unsafe.Add(a, uint32(bM)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bM))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto n
I:
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aK
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = D
	d5 = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d6
	Fn1682(m, b+1200, b+432, b+416, b+400)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = d8
	goto aX
aT:
	if V == 0 {
		goto J
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d4
	gG = Fn2487(m, b+448)
	a = m.M
	if gG == 0 {
		goto J
	}
	goto I
u:
	eq = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = es
	et = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = et
	Fn1683(m, b+1200, b+352, b+336)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ev
	goto v
aU:
	if bN&-129 != 67 {
		goto u
	}
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	if ej != 1 {
		goto u
	}
	ek = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = en
	Fn1086(m, b+1200, b+384, b+368)
	a = m.M
	gN = m.ExcPending
	if gN != 0 {
		goto a
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ep
	goto v
K:
	if base.F64_gt(B, float64(0)) != 0 {
		goto a7
	}
	bO = 0
a8:
	v = bO
	goto aV
a7:
	bO = -1
	goto a8
L:
	ed = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = eg
	Fn1683(m, b+1200, b+320, b+304)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ei
	goto v
l:
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_u(bP)
	aL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = aL
	eb = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eb
	Fn1583(m, b+1200, b+288, v)
	a = m.M
	gL = m.ExcPending
	if gL != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	hB = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	X = ec
	ar = hB
	goto M
aW:
	if t&4398046511104 == 0 {
		goto a9
	}
	bQ = b + 1200
	*(*int64)(unsafe.Add(a, uint32(bQ)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(bQ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	hA = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	W = ea
	cn = hA
ba:
	if base.I32_wrap_i64(W) != 0 {
		X = W
		ar = cn
		goto M
	}
	goto l
a9:
	W = int64(uint64(t)>>43) & 255
	cn = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto ba
aY:
	if aI == 0 {
		goto aN
	}
	eO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eT
	Fn1126(m, b+1200, b+272, b+256, b+240)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = eU
	hE = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = hE
	goto b
P:
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aM
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = co
	goto b
Q:
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	hD = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	aM = eN
	co = hD
	goto P
a0:
	eH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eM
	Fn1126(m, b+1200, b+160, b+144, b+128)
	a = m.M
	gT = m.ExcPending
	if gT != 0 {
		goto a
	}
	goto Q
aZ:
	C = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if base.F64_gt(C, float64(-1)) == 0 {
		goto R
	}
	if base.F64_lt(C, float64(4.294967296e+09)) == 0 {
		goto R
	}
	P = base.I32_trunc_sat_f64_u(C)
bb:
	if 2147483646 < uint32(P) {
		goto S
	}
	if base.F64_ne(C, base.F64_convert_i32_u(P)) != 0 {
		goto S
	}
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ez
	Fn2578(m, base.I32_trunc_sat_f64_u(hy), P, b+176)
	a = m.M
	gR = m.ExcPending
	if gR != 0 {
		goto a
	}
	eA = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	hC = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	aM = eA
	co = hC
	goto P
R:
	if base.F64_gt(C, float64(0)) != 0 {
		goto bc
	}
	bS = 0
bd:
	P = bS
	goto bb
bc:
	bS = -1
	goto bd
S:
	eB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eG
	Fn1126(m, b+1200, b+224, b+208, b+192)
	a = m.M
	gS = m.ExcPending
	if gS != 0 {
		goto a
	}
	goto Q
t:
	bU = 1112
	bV = 1120
	goto aE
be:
	if Y == 0 {
		goto t
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e2
	gZ = Fn2487(m, b+80)
	a = m.M
	if gZ != 0 {
		goto aD
	}
	goto t
D:
	eZ = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e0
	Fn2612(m, b+1136, b+96, 82200, 1104560)
	a = m.M
	gY = m.ExcPending
	if gY != 0 {
		goto a
	}
	cq = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = cq
	if 1 < uint64(Y+-1) {
		goto be
	}
	as = cq
	goto aC
aF:
	p = base.I32_trunc_sat_f64_u(cp)
	goto aG
E:
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e8
	Fn1531(m, b+1200, b+48, 82392, b+32, 1104704, 1)
	a = m.M
	g9 = m.ExcPending
	if g9 != 0 {
		goto a
	}
	goto k
aJ:
	q = base.I32_trunc_sat_f64_u(hH)
	goto aK
F:
	fc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b))) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ff
	Fn1531(m, b+1200, b+16, 82432, b, 1104776, 1)
	a = m.M
	hg = m.ExcPending
	if hg != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var L, aY, a, d, l, aZ, n, t, a0, N, O, P, a1, a2, a3, a4 int32
	var u, v, w, a5, Q, o, a6, p, x, a7, R, S, T, a8, e, a9 int32
	var ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, U, q, bm, bn int32
	var bo, bp, bq, V, h, br, bs, bt, W, bu, bv, bw, bx, by, bz, bA int32
	var bB, bC, bD, bE, bF, bG, bH, bI, X, r, bJ, bK, bL, bM, bN, Y int32
	var i, bO, bP, bQ, Z, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, y, z, A, b4, b5, b6, B, C, D int32
	var c, b7, b8, b9, ca, aa, ab, ac, ad, cb, cc, cd, ce, cf, cg, ch int64
	var ci, cj, ck, cl, cm, E, ae, cn, co, cp, cq, af, cr, cs, ct, cu int64
	var cv, cw, cx, ag, cy, cz, cA, cB, ah, cC, ai, aj, ak, al, am, an int64
	var cD, cE, ao, ap, cF, cG, F, G, aq, ar, cH, cI, cJ, as, cK, cL int64
	var cM, cN, cO, H, cP, cQ, cR, cS, cT, j, cU, cV, cW, cX, cY, cZ int64
	var c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, at, au, dc, av int64
	var dd, de, df, dg, dh, aw, ax, ay, az, di, dj, dk, dl, dm, dn, do int64
	var dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, aA, aB, aC, dA, dB int64
	var dC, dD, dE, aD, aE, aF, dF, dG, dH, dI, dJ, dK, dL, aG, dM, dN int64
	var dO, dP, dQ, I, dR, dS, dT, dU, dV, k, dW, dX, dY, dZ, d0, d1 int64
	var d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, aH, aI, ee, aJ int64
	var ef, eg, eh, ei, ej, aK, aL, ek, el, em, en, eo, ep, eq, er, es int64
	var et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, aM int64
	var aN, aO, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, aP int64
	var aQ, aR, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8 int64
	var e9 int64
	var fa, fb, fc, fd, fe, ff, s, fg, aS, aT, fh, fi, aU, aV, f, fj float64
	var J, fk, fl, fm, aW, aX, g, fn, K, fo, fp, fq, fr, fs float64
	_, _ = bm, bJ
	L = 0
	c = 0
	aY = m.G0
	a = aY - 1664
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = c
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	fa = *(*float64)(unsafe.Add(b, uint32(l3)))
	b7 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if b7 == 7 {
		goto C
	}
	l = L
D:
	if l == 0 {
		n = L
		goto E
	}
	aZ = int32(*(*uint16)(unsafe.Add(b, uint32(d+l)+6)))
	n = aZ
E:
	if n == 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(b, uint32(d+n<<2&28)+uint32(_consts[38])))
	if int32(uint32(t)>>16) != n {
		goto m
	}
	a0 = *(*int32)(unsafe.Add(b, uint32(d+l)+12))
	N = d + a0
	O = t & 65535
	P = O << 3
	b8 = int64(*(*uint8)(unsafe.Add(b, uint32(N+O+P&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = b8
	fb = *(*float64)(unsafe.Add(b, uint32(N+P+t&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+1648)) = fb
F:
	aa = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = aa
	Fn779(m, a+1632, a+1296)
	b = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(b, uint32(a)+1640))
	if a3 != 7 {
		goto n
	}
	fc = *(*float64)(unsafe.Add(b, uint32(a)+1632))
	if base.I32_trunc_sat_f64_u(fc) != 0 {
		goto n
	}
	a4 = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if a4 == 0 {
		goto G
	}
	ac = 2
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = ac
	ad = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ac
	cb = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = cc
	u = a + 16
	v = *(*int32)(unsafe.Add(b, uint32(u)+8))
	if v < 6 {
		goto o
	}
	if v&2147483519 == 67 {
		goto o
	}
	fd = *(*float64)(unsafe.Add(b, uint32(u)))
	if base.B2i32(v != 7)|base.B2i32(base.I32_trunc_sat_f64_u(fd) != 0) != 0 {
		w = u
		goto H
	}
o:
	w = a
H:
	cd = *(*int64)(unsafe.Add(b, uint32(w)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = cd
	ce = *(*int64)(unsafe.Add(b, uint32(w)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = ce
b:
	m.G0 = a + 1664
	return
C:
	l = base.I32_trunc_sat_f64_u(fa)
	goto D
m:
	b9 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = ca
	Fn1525(m, a+1648, a+1312, 98544, 1287296)
	b = m.M
	a1 = m.ExcPending
	if a1 == 0 {
		goto F
	}
a:
	return
n:
	cf = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = cf
	cg = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = cg
	Fn783(m, a+1648, a, a+1280)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = ch
	ci = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = ci
	Q = 0
	fe = *(*float64)(unsafe.Add(b, uint32(l3)))
	cj = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	if cj == 7 {
		goto I
	}
	o = Q
J:
	if o == 0 {
		p = Q
		goto K
	}
	a6 = int32(*(*uint16)(unsafe.Add(b, uint32(d+o)+6)))
	p = a6
K:
	if p == 0 {
		goto p
	}
	x = *(*int32)(unsafe.Add(b, uint32(d+p<<2&28)+uint32(_consts[39])))
	if int32(uint32(x)>>16) != p {
		goto p
	}
	a7 = *(*int32)(unsafe.Add(b, uint32(d+o)+12))
	R = d + a7
	S = x & 65535
	T = S << 3
	ck = int64(*(*uint8)(unsafe.Add(b, uint32(R+S+T&524224))))
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = ck
	ff = *(*float64)(unsafe.Add(b, uint32(R+T+x&65528)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+1648)) = ff
L:
	E = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = E
	ae = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = E
	s = *(*float64)(unsafe.Add(b, uint32(a)+1600))
	e = base.I32_wrap_i64(E)
	if e == 72 {
		goto M
	}
	if e != 7 {
		goto N
	}
	if base.I32_trunc_sat_f64_u(s) == 0 {
		goto f
	}
N:
	cn = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = cn
	co = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = co
	Fn1690(m, a+1648, a+1248)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cp = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = cp
	cq = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = cq
O:
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = 0
	af = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = af
	cr = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	if cr != af {
		goto P
	}
	fg = *(*float64)(unsafe.Add(b, uint32(a)+1616))
	if base.F64_gt(fg, float64(0)) == 0 {
		goto f
	}
c:
	cA = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = cA
	cB = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = cB
	Fn2612(m, a+1648, a+1072, 72672, 1287512)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = ah
	cC = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = cC
	if ah != 1 {
		goto q
	}
	fh = *(*float64)(unsafe.Add(b, uint32(a)+1616))
	if base.F64_ne(fh, float64(9)) != 0 {
		goto q
	}
	ai = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = ai
	Fn2612(m, a+1552, a+1056, 103384, 1287584)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = al
	am = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = am
	an = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = ak
	cD = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = cD
	cE = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = cE
	Fn1682(m, a+1648, a+1040, a+1024, a+1008)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
Q:
	fi = *(*float64)(unsafe.Add(b, uint32(a)+1648))
	cJ = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = cJ
	*(*float64)(unsafe.Add(b, uint32(a)+1584)) = fi
	as = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	if 1 < uint64(as+-1) {
		goto R
	}
	aU = *(*float64)(unsafe.Add(b, uint32(a)+1600))
	aV = float64(0)
	if base.F64_gt(aU, aV)|base.F64_lt(aU, aV) == 1 {
		goto r
	}
d:
	aA = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = aA
	Fn2612(m, a+1648, a+576, 97288, 1288016)
	b = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	fl = *(*float64)(unsafe.Add(b, uint32(a)+1648))
	*(*float64)(unsafe.Add(b, uint32(a)+1568)) = fl
	aC = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = aC
	dA = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = dA
	dB = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = dC
	dD = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = dE
	Fn1682(m, a+1648, a+560, a+544, a+528)
	b = m.M
	bF = m.ExcPending
	if bF != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = aD
	aE = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = aE
	Fn2612(m, a+1648, a+512, 68136, 1288088)
	b = m.M
	bG = m.ExcPending
	if bG != 0 {
		goto a
	}
	fm = *(*float64)(unsafe.Add(b, uint32(a)+1648))
	*(*float64)(unsafe.Add(b, uint32(a)+1568)) = fm
	aF = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = aF
	dF = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = dG
	dH = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = dI
	dJ = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = dJ
	Fn1682(m, a+1648, a+496, a+480, a+464)
	b = m.M
	bH = m.ExcPending
	if bH != 0 {
		goto a
	}
	dK = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(l4)+8)) = dK
	dL = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(l4))) = dL
	aG = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	if 1 < uint64(aG+-1) {
		goto S
	}
	aW = *(*float64)(unsafe.Add(b, uint32(a)+1600))
	aX = float64(0)
	if base.F64_gt(aW, aX)|base.F64_lt(aW, aX) == 1 {
		goto s
	}
e:
	aM = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aM
	Fn2612(m, a+1648, a+112, 91768, 1288448)
	b = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	fp = *(*float64)(unsafe.Add(b, uint32(a)+1648))
	*(*float64)(unsafe.Add(b, uint32(a)+1568)) = fp
	aO = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aO
	eI = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = eI
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = eK
	eL = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = eM
	Fn1682(m, a+1648, a+96, a+80, a+64)
	b = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	b3 = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if b3 == 0 {
		goto T
	}
	eN = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = eQ
	y = a + 48
	z = *(*int32)(unsafe.Add(b, uint32(y)+8))
	if z < 6 {
		goto t
	}
	if z&2147483519 == 67 {
		goto t
	}
	fq = *(*float64)(unsafe.Add(b, uint32(y)))
	if base.B2i32(z != 7)|base.B2i32(base.I32_trunc_sat_f64_u(fq) != 0) != 0 {
		A = y
		goto U
	}
t:
	A = a + 32
U:
	eR = *(*int64)(unsafe.Add(b, uint32(A)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = eR
	eS = *(*int64)(unsafe.Add(b, uint32(A)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = eS
	goto b
G:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(b, uint32(l0))) = 4607182418800017408
	goto b
I:
	o = base.I32_trunc_sat_f64_u(fe)
	goto J
p:
	cl = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = cl
	cm = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = cm
	Fn1525(m, a+1648, a+1264, 91784, 1287368)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	goto L
u:
	aP = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = aP
	aQ = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = aP
	Fn2612(m, a+1648, a+1168, 68136, 1288520)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	fr = *(*float64)(unsafe.Add(b, uint32(a)+1648))
	*(*float64)(unsafe.Add(b, uint32(a)+1568)) = fr
	aR = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = aR
	eV = *(*int64)(unsafe.Add(b, uint32(a)+1632))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+1640))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = eW
	eX = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = eY
	eZ = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = eZ
	Fn1682(m, a+1648, a+1152, a+1136, a+1120)
	b = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = e1
	b6 = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if b6 == 0 {
		goto V
	}
	e2 = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = e3
	e4 = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = e4
	e5 = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = e5
	B = a + 1104
	C = *(*int32)(unsafe.Add(b, uint32(B)+8))
	if C < 6 {
		goto v
	}
	if C&2147483519 == 67 {
		goto v
	}
	fs = *(*float64)(unsafe.Add(b, uint32(B)))
	if base.B2i32(C != 7)|base.B2i32(base.I32_trunc_sat_f64_u(fs) != 0) != 0 {
		D = B
		goto W
	}
v:
	D = a + 1088
W:
	e6 = *(*int64)(unsafe.Add(b, uint32(D)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = e6
	e7 = *(*int64)(unsafe.Add(b, uint32(D)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = e7
	goto b
f:
	cw = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = cw
	cx = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = cx
	Fn2612(m, a+1616, a+1200, 68024, 1287440)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	if 1 < uint64(ag+-1) {
		goto X
	}
	aS = *(*float64)(unsafe.Add(b, uint32(a)+1616))
	aT = float64(0)
	if base.F64_gt(aS, aT)|base.F64_lt(aS, aT) != 1 {
		goto c
	}
	goto u
M:
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = 1
	ba = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(s))))
	*(*float64)(unsafe.Add(b, uint32(a)+1616)) = base.F64_convert_i32_u(ba)
	goto O
P:
	cs = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = cs
	ct = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = ct
	cu = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = cu
	cv = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = cv
	bb = Fn2606(m, a+1232, a+1216)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	if bb == -1 {
		goto c
	}
	goto f
X:
	if ag == 0 {
		goto c
	}
	cy = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = cy
	cz = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = cz
	be = Fn2487(m, a+1184)
	b = m.M
	if be != 0 {
		goto u
	}
	goto c
q:
	ao = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = ao
	ap = 4680375258593624064
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = ao
	Fn1510(m, a+1568, a+992, -1925467671)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	cF = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = cF
	cG = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = cG
	Fn2612(m, a+1648, a+976, 103408, 1287656)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = F
	aq = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = aq
	ar = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = F
	cH = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = cH
	cI = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = cI
	Fn1682(m, a+1648, a+960, a+944, a+928)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	goto Q
r:
	U = base.I32_trunc_sat_f64_u(s)
	q = d + U
	bm = base.B2i32(e != 72)
	f = float64(0)
Y:
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1616)) = f
	if e != 72 {
		goto Z
	}
	bn = *(*int32)(unsafe.Add(b, uint32(q)))
	H = 1
	J = base.F64_convert_i32_u(bn)
aa:
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = H
	*(*float64)(unsafe.Add(b, uint32(a)+1648)) = J
	cP = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	if cP != 1 {
		goto w
	}
	if H != 1 {
		goto w
	}
	fk = *(*float64)(unsafe.Add(b, uint32(a)+1616))
	if base.F64_lt(fk, J) == 0 {
		goto d
	}
ab:
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1568)) = f
	if e != 72 {
		goto ac
	}
	if base.F64_gt(f, float64(-1)) == 0 {
		goto x
	}
	if base.F64_lt(f, float64(4.294967296e+09)) == 0 {
		goto x
	}
	h = base.I32_trunc_sat_f64_u(f)
ad:
	if 2147483646 < uint32(h) {
		goto y
	}
	if base.F64_ne(f, base.F64_convert_i32_u(h)) != 0 {
		goto y
	}
	br = *(*int32)(unsafe.Add(b, uint32(q)))
	if uint32(br) <= uint32(h) {
		goto g
	}
	bs = *(*int32)(unsafe.Add(b, uint32(q)+8))
	if uint32(bs) <= uint32(h) {
		goto g
	}
	bt = *(*int32)(unsafe.Add(b, uint32(q)+4))
	j = *(*int64)(unsafe.Add(b, uint32(d+bt+h<<3)))
	if j == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(j) {
		goto ae
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = j
h:
	au = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = au
	dc = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = dc
	if base.I32_wrap_i64(au) != 0 {
		goto af
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1344)) = base.F64_convert_i32_u(U)
	av = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = av
	dd = *(*int64)(unsafe.Add(b, uint32(a)+1344))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = dd
	Fn1583(m, a+1536, a+752, h)
	b = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
af:
	de = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = df
i:
	dg = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = dg
	dh = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = dh
	aw = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = ax
	Fn2612(m, a+1648, a+736, 82112, 1287728)
	b = m.M
	by = m.ExcPending
	if by != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = ay
	di = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = di
	dj = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = dj
	Fn2612(m, a+1504, a+720, 68448, 1287800)
	b = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	dk = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = dk
	dl = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = dl
	Fn2612(m, a+1488, a+704, 91808, 1287872)
	b = m.M
	bA = m.ExcPending
	if bA != 0 {
		goto a
	}
	dm = *(*int64)(unsafe.Add(b, uint32(a)+1528))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = dm
	dn = *(*int64)(unsafe.Add(b, uint32(a)+1520))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = dn
	Fn2612(m, a+1472, a+688, 91904, 1287944)
	b = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	do = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = do
	dp = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = dp
	Fn794(m, a+1456, a+672)
	b = m.M
	bC = m.ExcPending
	if bC != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = dq
	dr = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = ds
	dt = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = du
	dv = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = dw
	dx = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+1464))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = dy
	dz = *(*int64)(unsafe.Add(b, uint32(a)+1456))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = dz
	Fn2439(m, a+1648, a+656, a+640, a+624, a+608, a+592)
	b = m.M
	bD = m.ExcPending
	if bD != 0 {
		goto a
	}
	f = base.F64_add(f, float64(1))
	goto Y
R:
	if as == 0 {
		goto d
	}
	cK = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = cL
	bl = Fn2487(m, a+912)
	b = m.M
	if bl == 0 {
		goto d
	}
	goto r
Z:
	cM = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = cM
	cN = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = cN
	Fn1690(m, a+1648, a+896)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	cO = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	fj = *(*float64)(unsafe.Add(b, uint32(a)+1648))
	H = cO
	J = fj
	goto aa
w:
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = cQ
	cR = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = cR
	cS = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = cS
	cT = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = cT
	bp = Fn2606(m, a+880, a+864)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	if bp != -1 {
		goto d
	}
	goto ab
g:
	at = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = at
	goto h
ac:
	if e&-129 != 67 {
		goto ag
	}
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = c0
	c1 = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = c1
	c2 = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = c2
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = c3
	Fn1086(m, a+1648, a+816, a+800)
	b = m.M
	bv = m.ExcPending
	if bv != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = c4
	c5 = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = c5
	goto i
x:
	if base.F64_gt(f, float64(0)) != 0 {
		goto ah
	}
	V = 0
ai:
	h = V
	goto ad
ah:
	V = -1
	goto ai
y:
	cU = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = cU
	cV = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = cV
	cW = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = cX
	Fn1683(m, a+1648, a+784, a+768)
	b = m.M
	bu = m.ExcPending
	if bu != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = cY
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = cZ
	goto i
ae:
	if j&4398046511104 != 0 {
		W = a + 1648
		*(*int64)(unsafe.Add(b, uint32(W)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(W))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1648)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto h
ag:
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = c6
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = c8
	c9 = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = c9
	Fn1683(m, a+1648, a+848, a+832)
	b = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = da
	db = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = db
	goto i
s:
	X = base.I32_trunc_sat_f64_u(s)
	r = d + X
	bJ = base.B2i32(e != 72)
	g = float64(0)
aj:
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1616)) = g
	if e != 72 {
		goto ak
	}
	bK = *(*int32)(unsafe.Add(b, uint32(r)))
	I = 1
	K = base.F64_convert_i32_u(bK)
al:
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = I
	*(*float64)(unsafe.Add(b, uint32(a)+1648)) = K
	dR = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	if dR != 1 {
		goto z
	}
	if I != 1 {
		goto z
	}
	fo = *(*float64)(unsafe.Add(b, uint32(a)+1616))
	if base.F64_lt(fo, K) == 0 {
		goto e
	}
am:
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+1568)) = g
	if e != 72 {
		goto an
	}
	if base.F64_gt(g, float64(-1)) == 0 {
		goto A
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto A
	}
	i = base.I32_trunc_sat_f64_u(g)
ao:
	if 2147483646 < uint32(i) {
		goto B
	}
	if base.F64_ne(g, base.F64_convert_i32_u(i)) != 0 {
		goto B
	}
	bO = *(*int32)(unsafe.Add(b, uint32(r)))
	if uint32(bO) <= uint32(i) {
		goto j
	}
	bP = *(*int32)(unsafe.Add(b, uint32(r)+8))
	if uint32(bP) <= uint32(i) {
		goto j
	}
	bQ = *(*int32)(unsafe.Add(b, uint32(r)+4))
	k = *(*int64)(unsafe.Add(b, uint32(d+bQ+i<<3)))
	if k == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(k) {
		goto ap
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = k
k:
	aI = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = aI
	ee = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = ee
	if base.I32_wrap_i64(aI) != 0 {
		goto aq
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1328)) = base.F64_convert_i32_u(X)
	aJ = 72
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = aJ
	ef = *(*int64)(unsafe.Add(b, uint32(a)+1328))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = ef
	Fn1583(m, a+1648, a+288, i)
	b = m.M
	bU = m.ExcPending
	if bU != 0 {
		goto a
	}
	eg = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = eg
	eh = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = eh
aq:
	ei = *(*int64)(unsafe.Add(b, uint32(a)+1544))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = ei
	ej = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = ej
l:
	aK = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aK
	Fn2612(m, a+1648, a+272, 82144, 1288160)
	b = m.M
	bV = m.ExcPending
	if bV != 0 {
		goto a
	}
	ek = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = ek
	el = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = em
	en = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = en
	Fn2612(m, a+1648, a+256, 68448, 1288232)
	b = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	eo = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = eo
	ep = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = er
	Fn2612(m, a+1648, a+240, 91808, 1288304)
	b = m.M
	bX = m.ExcPending
	if bX != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ev
	Fn2612(m, a+1440, a+224, 91904, 1288376)
	b = m.M
	bY = m.ExcPending
	if bY != 0 {
		goto a
	}
	ew = *(*int64)(unsafe.Add(b, uint32(a)+1448))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+1440))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ex
	Fn794(m, a+1424, a+208)
	b = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
	ey = *(*int64)(unsafe.Add(b, uint32(a)+1504))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(a)+1512))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+1584))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+1592))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+1488))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(a)+1496))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+1472))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = eE
	eF = *(*int64)(unsafe.Add(b, uint32(a)+1480))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+1432))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = eG
	eH = *(*int64)(unsafe.Add(b, uint32(a)+1424))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = eH
	Fn2439(m, a+1648, a+192, a+176, a+160, a+144, a+128)
	b = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	g = base.F64_add(g, float64(1))
	goto aj
S:
	if aG == 0 {
		goto e
	}
	dM = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = dM
	dN = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = dN
	bI = Fn2487(m, a+448)
	b = m.M
	if bI == 0 {
		goto e
	}
	goto s
ak:
	dO = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = dO
	dP = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = dP
	Fn1690(m, a+1648, a+432)
	b = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	fn = *(*float64)(unsafe.Add(b, uint32(a)+1648))
	I = dQ
	K = fn
	goto al
z:
	dS = *(*int64)(unsafe.Add(b, uint32(a)+1624))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = dS
	dT = *(*int64)(unsafe.Add(b, uint32(a)+1616))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = dU
	dV = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = dV
	bM = Fn2606(m, a+416, a+400)
	b = m.M
	bN = m.ExcPending
	if bN != 0 {
		goto a
	}
	if bM != -1 {
		goto e
	}
	goto am
j:
	aH = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = aH
	goto k
an:
	if e&-129 != 67 {
		goto ar
	}
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = d2
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = d4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = d5
	Fn1086(m, a+1648, a+352, a+336)
	b = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = d6
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = d7
	goto l
A:
	if base.F64_gt(g, float64(0)) != 0 {
		goto as
	}
	Y = 0
at:
	i = Y
	goto ao
as:
	Y = -1
	goto at
B:
	dW = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = dW
	dX = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = dY
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = dZ
	Fn1683(m, a+1648, a+320, a+304)
	b = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = d0
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = d1
	goto l
ap:
	if k&4398046511104 != 0 {
		Z = a + 1648
		*(*int64)(unsafe.Add(b, uint32(Z)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(Z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+1648)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto k
ar:
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+1600))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = d8
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+1608))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+1568))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = ea
	eb = *(*int64)(unsafe.Add(b, uint32(a)+1576))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = eb
	Fn1683(m, a+1648, a+384, a+368)
	b = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	ec = *(*int64)(unsafe.Add(b, uint32(a)+1656))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = ec
	ed = *(*int64)(unsafe.Add(b, uint32(a)+1648))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = ed
	goto l
T:
	eT = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = eU
	goto b
V:
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = e8
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(l0))) = e9
	goto b
}
func Fn1031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var al, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, am, y, bw, bx, by int64
	var an, z, bz, bA, bB, ao, ap, aq, A, bC, bD, bE, ar, B, bF, bG int64
	var bH, as, at, C, au, D, bI, bJ, bK, av, E, bL, bM, bN, aw, ax int64
	var bO, b, c, F, Q, h, ay, bP, G, H, az, aA, r, R, aB, aC int32
	var S, aD, aE, aF, e, aG, bQ, aH, aI, aJ, s, I, J, T, U, V int32
	var aK, aL, bR, aM, bS, W, bT, aN, aO, bU, aP, f, bV, g, aQ, bW int32
	var aR, aS, i, t, u, bX, aT, bY, aU, X, bZ, b0, b1, aV, aW, j int32
	var K, Y, Z, aa, aX, aY, b2, b3, ab, ac, aZ, b4, a0, a1, a2, b5 int32
	var b6, b7, b8, a3, a4, a5, k, L, ad, ae, af, a6, a7, b9, ca, ag int32
	var v, cb, cc, N, cd, a8, a9, l, O, ah, ai, aj, ba, bb, ce, cf int32
	var ak, w int32
	var cg, P, n, d, bc, o, ch, ci, bd, p, q, be, bf, bg, bh, bi float64
	var bj, x, bk, bl, cj float64
	_ = bV
	al = 0
	bO = m.G0
	b = bO - 512
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = al
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	cg = *(*float64)(unsafe.Add(a, uint32(l1)))
	Q = base.I32_trunc_sat_f64_u(cg)
	h = F + Q
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if ay != -1 {
		e = ay
		goto f
	}
	P = float64(0)
	bP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	H = *(*int32)(unsafe.Add(a, uint32(F+(bP-G)+-4)))
	if H < 0 {
		d = P
		goto b
	}
	if 83 <= c {
		goto q
	}
	r = 1
e:
	R = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if -1 < R {
		goto r
	}
	if H < G {
		d = P
		goto b
	}
	n = base.F64_floor(base.F64_div(base.F64_convert_i32_s(H-G), base.F64_convert_i32_u(r)))
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto g
	}
	S = base.I32_trunc_sat_f64_s(n)
s:
	if S < 0 {
		d = P
		goto b
	}
	aD = S
t:
	d = base.F64_convert_i32_u(aD)
b:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto h
	}
	e = base.I32_trunc_sat_f64_s(d)
f:
	if e == 0 {
		goto u
	}
	aG = 0
	bc = *(*float64)(unsafe.Add(a, uint32(l4)))
	if aG < e {
		goto v
	}
	v = aG
	x = base.F64_convert_i32_u(Q)
c:
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 0
	bk = base.F64_convert_i32_s(e)
	bl = base.F64_convert_i32_s(v)
	if c != 195 {
		goto w
	}
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bl
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bk
	au = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = au
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = D
	bI = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bK
	Fn1562(m, b+432, b+96, b+80, b+64)
	a = m.M
	cb = m.ExcPending
	if cb != 0 {
		goto a
	}
x:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	N = base.I32_trunc_sat_f64_u(bc)
	Fn2586(m, b+496, N, b+48)
	a = m.M
	cd = m.ExcPending
	if cd != 0 {
		goto a
	}
	cj = *(*float64)(unsafe.Add(a, uint32(b)+496))
	a8 = base.I32_trunc_sat_f64_s(cj)
	a9 = 0
	if a9 < a8 {
		goto y
	}
	l = a9
z:
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = O + N
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	if uint32(ai) <= uint32(l) {
		ak = O
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if uint32(aj) <= uint32(l) {
		ak = O
		goto i
	}
	if uint32(ai) < uint32(aj) {
		goto A
	}
	ba = aj
B:
	bb = (ba - l) << 3
	if bb == 0 {
		goto C
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	base.MemoryFill(m, O+ce+l<<3, int32(0), bb)
C:
	cf = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = cf
i:
	*(*int32)(unsafe.Add(a, uint32(ak+N))) = l
	w = N
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(w)
	m.G0 = b + 512
	return
q:
	if !(85 <= uint32(c)) {
		r = 2
		goto e
	}
	if !(87 <= uint32(c)) {
		r = 4
		goto e
	}
	if c == 90 {
		goto D
	}
	az = 8
E:
	if c == 89 {
		goto F
	}
	aA = az
G:
	r = aA
	goto e
D:
	az = 4
	goto E
F:
	aA = 2
	goto G
g:
	if base.F64_lt(n, float64(0)) != 0 {
		goto H
	}
	aB = 2147483647
I:
	if base.F64_ne(n, n) != 0 {
		goto J
	}
	aC = aB
K:
	S = aC
	goto s
r:
	if R*r+G <= H {
		aD = R
		goto t
	}
	d = P
	goto b
H:
	aB = -2147483648
	goto I
J:
	aC = 0
	goto K
h:
	if base.F64_lt(d, float64(0)) != 0 {
		goto L
	}
	aE = 2147483647
M:
	if base.F64_ne(d, d) != 0 {
		goto N
	}
	aF = aE
O:
	e = aF
	goto f
L:
	aE = -2147483648
	goto M
N:
	aF = 0
	goto O
v:
	ci = *(*float64)(unsafe.Add(a, uint32(l2)))
	aN = F + base.I32_trunc_sat_f64_u(ci)
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(aN)+6)))
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(aN)+4)))
	aP = 0
	bd = *(*float64)(unsafe.Add(a, uint32(l3)))
	f = base.I32_trunc_sat_f64_u(bc)
	p = base.F64_convert_i32_u(Q)
	bV = base.B2i32(c != 195)
	g = aP
P:
	aQ = g
Q:
	bs = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bv
	Fn1014(m, b+496, b+416, b+400, 2, aQ)
	a = m.M
	bW = m.ExcPending
	if bW != 0 {
		goto a
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.F64_gt(q, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(q, float64(2.147483648e+09)) == 0 {
		goto j
	}
	i = base.I32_trunc_sat_f64_s(q)
R:
	if i == -1 {
		v = g
		x = p
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[40]))
	if e <= t {
		v = g
		x = p
		goto c
	}
	if i != g {
		goto S
	}
	u = t + 1
	if base.B2i32(bU&144 == aP)|base.B2i32(c != 67)|base.B2i32(e <= u) != 0 {
		X = u
		goto T
	}
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(h+u<<1)+4)))
	if uint32((bX+8192)&65535) < 64512 {
		goto U
	}
	aT = t + 2
V:
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(h+t<<1)+4)))
	if bY&64512 != 55296 {
		goto W
	}
	aU = aT
X:
	X = aU
T:
	if e <= X {
		v = g
		x = p
		goto c
	}
	aQ = X
	goto Q
u:
	bm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bp
	Fn1014(m, b+496, b+32, b+16, 2, 0)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.F64_gt(o, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(o, float64(2.147483648e+09)) == 0 {
		goto k
	}
	aJ = base.I32_trunc_sat_f64_s(o)
Y:
	ch = *(*float64)(unsafe.Add(a, uint32(l4)))
	s = base.I32_trunc_sat_f64_u(ch)
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	T = J + s
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(U) <= uint32(I) {
		W = J
		goto l
	}
	V = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if uint32(V) <= uint32(I) {
		W = J
		goto l
	}
	if uint32(U) < uint32(V) {
		goto Z
	}
	aK = V
aa:
	aL = (aK - I) << 3
	if aL == 0 {
		goto ab
	}
	bR = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aM = 0
	base.MemoryFill(m, J+bR+aM, aM, aL)
ab:
	bS = *(*int32)(unsafe.Add(a, _consts[0]))
	W = bS
l:
	*(*int32)(unsafe.Add(a, uint32(W+s))) = I
	if aJ != -1 {
		w = s
		goto d
	}
	bq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = br
	Fn2586(m, b+496, s, b)
	a = m.M
	bT = m.ExcPending
	if bT == 0 {
		w = s
		goto d
	}
a:
	return
k:
	if base.F64_lt(o, float64(0)) != 0 {
		goto ac
	}
	aH = 2147483647
ad:
	if base.F64_ne(o, o) != 0 {
		goto ae
	}
	aI = aH
af:
	aJ = aI
	goto Y
ac:
	aH = -2147483648
	goto ad
ae:
	aI = 0
	goto af
Z:
	aK = U
	goto aa
ag:
	v = i
	x = p
	goto c
S:
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 0
	be = base.F64_convert_i32_s(t)
	bf = base.F64_convert_i32_s(g)
	if c != 195 {
		goto ah
	}
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bf
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = be
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = am
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = y
	bw = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = y
	bx = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = by
	Fn1562(m, b+432, b+336, b+320, b+304)
	a = m.M
	bZ = m.ExcPending
	if bZ != 0 {
		goto a
	}
ai:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ap
	Fn2586(m, b+496, f, b+288)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	bg = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.F64_le(bd, base.F64_trunc(bg)) != 0 {
		goto aj
	}
	if aO == 0 {
		goto m
	}
	ac = F
	aZ = aO
ak:
	b4 = *(*int32)(unsafe.Add(a, _consts[41]))
	a0 = ac + b4
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if a1 == -1 {
		goto n
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(a0+4)))
	if a2 == -1 {
		goto n
	}
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 0
	bh = base.F64_convert_i32_s(a2)
	bi = base.F64_convert_i32_s(a1)
	if c != 195 {
		goto al
	}
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bi
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bh
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aq
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = A
	bC = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	bD = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = bE
	Fn1562(m, b+432, b+208, b+192, b+176)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
am:
	as = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = at
	Fn2586(m, b+496, f, b+160)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
an:
	bj = *(*float64)(unsafe.Add(a, uint32(b)+496))
	if base.F64_le(bd, base.F64_trunc(bj)) != 0 {
		goto ao
	}
	a3 = aZ + -1
	if a3 == 0 {
		goto m
	}
	ac = ac + 8
	aZ = a3
	goto ak
j:
	if base.F64_lt(q, float64(0)) != 0 {
		goto ap
	}
	aR = 2147483647
aq:
	if base.F64_ne(q, q) != 0 {
		goto ar
	}
	aS = aR
as:
	i = aS
	goto R
ap:
	aR = -2147483648
	goto aq
ar:
	aS = 0
	goto as
U:
	aT = u
	goto V
W:
	aU = u
	goto X
ah:
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bf
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = be
	an = 67
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = an
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = z
	bz = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = z
	bA = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bB
	Fn1111(m, b+432, b+384, b+368, b+352)
	a = m.M
	b0 = m.ExcPending
	if b0 != 0 {
		goto a
	}
	goto ai
m:
	if i < e {
		g = i
		goto P
	}
	goto ag
aj:
	aV = base.I32_trunc_sat_f64_s(bg)
	aW = 0
	if aW < aV {
		goto at
	}
	j = aW
au:
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = K + f
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(Z) <= uint32(j) {
		ab = K
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if uint32(aa) <= uint32(j) {
		ab = K
		goto o
	}
	if uint32(Z) < uint32(aa) {
		goto av
	}
	aX = aa
aw:
	aY = (aX - j) << 3
	if aY == 0 {
		goto ax
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	base.MemoryFill(m, K+b2+j<<3, int32(0), aY)
ax:
	b3 = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = b3
o:
	*(*int32)(unsafe.Add(a, uint32(ab+f))) = j
	w = f
	goto d
at:
	j = aV
	goto au
av:
	aX = Z
	goto aw
ao:
	a4 = base.I32_trunc_sat_f64_s(bj)
	a5 = 0
	if a5 < a4 {
		goto ay
	}
	k = a5
az:
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = L + f
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(ae) <= uint32(k) {
		ag = L
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if uint32(af) <= uint32(k) {
		ag = L
		goto p
	}
	if uint32(ae) < uint32(af) {
		goto aA
	}
	a6 = af
aB:
	a7 = (a6 - k) << 3
	if a7 == 0 {
		goto aC
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	base.MemoryFill(m, L+b9+k<<3, int32(0), a7)
aC:
	ca = *(*int32)(unsafe.Add(a, _consts[0]))
	ag = ca
p:
	*(*int32)(unsafe.Add(a, uint32(ag+f))) = k
	w = f
	goto d
n:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = C
	Fn2586(m, b+496, f, b+272)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	goto an
al:
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bi
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bh
	ar = 67
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ar
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = B
	bF = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = B
	bG = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bH
	Fn1111(m, b+432, b+256, b+240, b+224)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
	goto am
ay:
	k = a4
	goto az
aA:
	a6 = ae
	goto aB
w:
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = bl
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = bk
	av = 67
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = av
	E = 1
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = E
	bL = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = E
	bM = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bN
	Fn1111(m, b+432, b+144, b+128, b+112)
	a = m.M
	cc = m.ExcPending
	if cc != 0 {
		goto a
	}
	goto x
y:
	l = a8
	goto z
A:
	ba = ai
	goto B
}
func Fn1145(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, R, f, bm, bn, bo, bp, bq, br, h, ah, r, ai, bs, bt, i int64
	var aj, S, T, bu, bv, ak, bw, bx, al, am, by, bz, an, ao, bA, bB int64
	var ap, aq, ar, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO int64
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int64
	var as, z, b5, b6, b7, j, at, b8, b9, ca, cb, cc, au, cd, ce, av int64
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu int64
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, k, aw, A, U int64
	var cH, cI, l, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV int64
	var cW, cX, cY, cZ, c0, c1, c2, ax, c3, c4, c5, c6, c7, c8, ay, c9 int64
	var da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp int64
	var dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, az int64
	var dF, dG, dH, dI, s, aA, dJ, dK, dL, dM, dN, aB, dO, dP, dQ, dR int64
	var dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7 int64
	var d8, d9, ea, eb, ec, ed, ee, ef int64
	var eg, b, V, eh, d, B, aC, aD, t, ei, ej, aE, C, u, ek, D int32
	var aF, E, aG, W, el, em, aH, en, eo, ep, eq, er, es, aI, et, aJ int32
	var F, eu, ev, ew, ex, aK, aL, ey, n, aM, e, ez, eA, eB, eC, aN int32
	var o, eD, eE, eF, aO, eG, eH, aP, eI, aQ, G, eJ, eK, eL, eM, aR int32
	var X, eN, H, aS, Y, I, aT, Z, eO, eP, aU, aV, p, eQ, eR, eS int32
	var aW, eT, eU, eV, eW, eX, aX, eY, aY, J, eZ, e0, e1, e2, aZ, a0 int32
	var e3, e4, e5, e6, g, e7, e8, e9, aa, K, L, ab, ac, N, q, O int32
	var a1, fa, a2, fb, fc, fd, ad, fe, a3, a4, a5, ae, a6, af, ff, a7 int32
	var fg, fh, fi, fj, fk, a8, a9, ba, fl, bb, bc, fm, bd, P, fn, fo int32
	var fp, fq, be, bf, bg, bh, fr, fs int32
	var ft, fu, fv, fw, fx, bi, bj, fy, v, bk, Q, fz, w, fA, x, fB float64
	var y, fC, ag, bl, fD, fE float64
	c = 0
	eg = m.G0
	b = eg - 1408
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = c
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
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if R == c {
		goto v
	}
	ft = *(*float64)(unsafe.Add(a, uint32(l2)))
	if R != 7 {
		goto P
	}
	fu = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(fu) == 0 {
		goto v
	}
P:
	V = base.I32_wrap_i64(R)
	if uint32(V+-1) < 2 {
		goto w
	}
	if V == 195 {
		goto w
	}
	if V != 67 {
		goto Q
	}
w:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = f
	bm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bn
	Fn1365(m, b+1168, b+1088, b+1072, b+1056)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
R:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(l1))) = br
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	B = d + base.I32_trunc_sat_f64_u(ft)
	aC = *(*int32)(unsafe.Add(a, uint32(B)))
	if aC < 1 {
		goto x
	}
	aD = aC
	t = 0
S:
	if uint32(aD) <= uint32(t) {
		goto g
	}
	ei = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(ei) <= uint32(t) {
		goto g
	}
	ej = *(*int32)(unsafe.Add(a, uint32(B)+4))
	h = *(*int64)(unsafe.Add(a, uint32(d+ej+t<<3)))
	if h == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(h) {
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = h
h:
	r = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = r
	ai = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = r
	if r == 0 {
		goto b
	}
	fv = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	C = base.I32_trunc_sat_f64_u(fv)
	if r != 7 {
		goto U
	}
	if C == 0 {
		goto b
	}
U:
	u = base.I32_wrap_i64(r)
	switch u + -33 {
	case 0:
		goto V
	case 1, 2, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38:
		goto i
	case 3, 34:
		goto y
	case 39:
		goto W
	default:
	}
	if u != 195 {
		goto i
	}
y:
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cG
	Fn1146(m, b+1328, b+288, 7)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	fA = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	H = d + base.I32_trunc_sat_f64_u(fA)
	aS = *(*int32)(unsafe.Add(a, uint32(H)))
	if aS < 1 {
		goto b
	}
	Y = d + C
	I = 0
	aT = aS
	Z = d
X:
	if uint32(aT) <= uint32(I) {
		goto j
	}
	eO = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if uint32(eO) <= uint32(I) {
		goto j
	}
	eP = *(*int32)(unsafe.Add(a, uint32(H)+4))
	k = *(*int64)(unsafe.Add(a, uint32(Z+eP)))
	if k == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(k) {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = k
k:
	A = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = A
	U = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = A
	cH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cI
	if base.I32_wrap_i64(A) != 1 {
		goto Z
	}
	switch u + -67 {
	case 0:
		goto z
	case 1, 2, 3, 4:
		goto aa
	case 5:
		goto ab
	default:
	}
	if u == 195 {
		goto z
	}
aa:
	cN = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cQ
	Fn1121(m, b+1392, b+176, b+160)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cS
l:
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = c8
	ay = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1272)))
	eX = *(*int32)(unsafe.Add(a, uint32(b)+1256))
	if eX != 1 {
		goto ac
	}
	aX = base.I32_wrap_i64(ay)
	if aX == 72 {
		goto ad
	}
	if aX != 0 {
		goto ae
	}
	Fn2501(m, 42, 42792)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn2501(m, 42, 5200)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = bp
	goto R
a:
	return
af:
	Fn2501(m, 42, 42792)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ee = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ef
	m.G0 = b + 1408
	return
g:
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ah
	goto h
T:
	if h&4398046511104 != 0 {
		aE = b + 1392
		*(*int64)(unsafe.Add(a, uint32(aE)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aE))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto h
b:
	bg = t + 1
	bh = *(*int32)(unsafe.Add(a, uint32(B)))
	if bg < bh {
		aD = bh
		t = bg
		goto S
	}
	goto x
A:
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dA
	Fn1129(m, b+1344, b+512)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+1352))
	if e6 != 7 {
		goto b
	}
	fC = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	g = d + base.I32_trunc_sat_f64_u(fC)
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+6)))
	if e7 != 0 {
		goto ag
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(g)))
	aa = e8
ah:
	if aa < 1 {
		goto b
	}
	K = 0
	L = K
	ab = 8
	ac = K
	N = K
	q = K
ai:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(g)+6)))
	if O != 0 {
		goto aj
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(d+(N+a1)+16))))
	if fa&4 == 0 {
		goto m
	}
	dB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dC
	a2 = d + a1 + q*20
	a3 = a2
	a4 = a2 + 18
ak:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	ae = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	ag = base.F64_convert_i32_s(ae)
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = base.I64_extend_i32_u(a5) & 255
	if O != 0 {
		goto al
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	af = d + (N + a6)
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(af+16))))
	if ff&1 == 0 {
		goto am
	}
	a8 = a6
	a9 = q*20 + 8
an:
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 6
	ba = *(*int32)(unsafe.Add(a, uint32(d+a9+a8)))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(ba)
	if ba != 0 {
		goto ao
	}
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = az
d:
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dN
	aB = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1336)))
	if a5&255 != 1 {
		goto ap
	}
	bc = base.I32_wrap_i64(aB)
	if bc == 72 {
		goto aq
	}
	if bc != 0 {
		goto ar
	}
	Fn2501(m, 42, 42792)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Fn2501(m, 42, 42792)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if 11 < uint32(u+-80) {
		goto A
	}
	goto y
W:
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 72
	bk = base.F64_convert_i32_u(C)
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = bk
	n = d + C
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	if aM < 1 {
		goto A
	}
	e = 0
at:
	ez = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(ez) <= uint32(e) {
		goto e
	}
	eA = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(eA) <= uint32(e) {
		goto e
	}
	eB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b4 = *(*int64)(unsafe.Add(a, uint32(d+eB+e<<3)))
	if b4 == 0 {
		goto e
	}
	Q = base.F64_convert_i32_s(e)
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = Q
	as = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = as
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = z
	b5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = z
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = b7
	Fn1408(m, b+1312, b+1040, b+1024)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = bk
	if -1 < e {
		o = e
		goto au
	}
	if base.F64_gt(Q, float64(0)) != 0 {
		goto av
	}
	aN = 0
aw:
	o = aN
au:
	if 2147483646 < uint32(o) {
		goto B
	}
	if base.F64_ne(Q, base.F64_convert_i32_u(o)) != 0 {
		goto B
	}
	eD = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(eD) <= uint32(o) {
		goto n
	}
	eE = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(eE) <= uint32(o) {
		goto n
	}
	eF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	j = *(*int64)(unsafe.Add(a, uint32(d+eF+o<<3)))
	if j == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(j) {
		goto ax
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = j
o:
	cd = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ce
ay:
	av = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1336)))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+1320))
	if eH != 1 {
		goto az
	}
	aP = base.I32_wrap_i64(av)
	if aP == 72 {
		goto aA
	}
	if aP != 0 {
		goto aB
	}
	Fn2501(m, 42, 42792)
	a = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bt
	Fn1008(m, b+1328, b+816)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	fw = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	D = d + base.I32_trunc_sat_f64_u(fw)
	aF = *(*int32)(unsafe.Add(a, uint32(D)))
	if aF < 1 {
		goto b
	}
	E = 0
	aG = aF
	W = d
aC:
	if uint32(aG) <= uint32(E) {
		goto p
	}
	el = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(el) <= uint32(E) {
		goto p
	}
	em = *(*int32)(unsafe.Add(a, uint32(D)+4))
	i = *(*int64)(unsafe.Add(a, uint32(W+em)))
	if i == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(i) {
		goto aD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = i
q:
	S = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = S
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = S
	Fn1281(m, b+1280, b+800, b+784)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	eo = *(*int32)(unsafe.Add(a, uint32(b)+1288))
	if eo != 0 {
		goto aE
	}
	fx = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	if base.I32_trunc_sat_f64_u(fx) == 0 {
		goto c
	}
aE:
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ak
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bx
	al = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ak
	Fn1139(m, b+1264, b+768, b+752, -2091850227)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	if 1 < uint64(am+-1) {
		goto aF
	}
	bi = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	bj = float64(0)
	if base.F64_gt(bi, bj)|base.F64_lt(bi, bj) == 1 {
		goto C
	}
c:
	aK = E + 1
	aL = *(*int32)(unsafe.Add(a, uint32(D)))
	if aK < aL {
		E = aK
		aG = aL
		W = W + 8
		goto aC
	}
	goto b
aG:
	Fn2501(m, 42, 42792)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aj
	goto q
aD:
	if i&4398046511104 != 0 {
		aH = b + 1392
		*(*int64)(unsafe.Add(a, uint32(aH)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aH))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto q
C:
	an = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ao
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = bB
	ap = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aq
	Fn1128(m, b+1232, b+720, b+704, b+688)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	ar = int64(*(*uint32)(unsafe.Add(a, uint32(b)+1272)))
	es = *(*int32)(unsafe.Add(a, uint32(b)+1256))
	if es != 1 {
		goto aH
	}
	aI = base.I32_wrap_i64(ar)
	if aI == 72 {
		goto aI
	}
	if aI != 0 {
		goto aJ
	}
	Fn2501(m, 42, 42792)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	if am == 0 {
		goto c
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = bz
	eq = Fn2487(m, b+736)
	a = m.M
	if eq == 0 {
		goto c
	}
	goto C
aH:
	if ar == 0 {
		goto aG
	}
	bW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = b1
	Fn1126(m, b+1200, b+672, b+656, b+640)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = b3
	goto c
D:
	bU = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = bV
	goto c
aJ:
	bO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = bT
	Fn1126(m, b+1200, b+560, b+544, b+528)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	goto D
aI:
	fy = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	v = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	if base.F64_gt(v, float64(-1)) == 0 {
		goto E
	}
	if base.F64_lt(v, float64(4.294967296e+09)) == 0 {
		goto E
	}
	F = base.I32_trunc_sat_f64_u(v)
aK:
	if 2147483646 < uint32(F) {
		goto F
	}
	if base.F64_ne(v, base.F64_convert_i32_u(F)) != 0 {
		goto F
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bD
	Fn2578(m, base.I32_trunc_sat_f64_u(fy), F, b+576)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = bF
aL:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = bN
	goto D
E:
	if base.F64_gt(v, float64(0)) != 0 {
		goto aM
	}
	aJ = 0
aN:
	F = aJ
	goto aK
aM:
	aJ = -1
	goto aN
F:
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bL
	Fn1126(m, b+1184, b+624, b+608, b+592)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	goto aL
e:
	aR = e + 1
	if aR < e {
		goto aO
	}
	X = aR
aP:
	if X < aM {
		e = X
		goto at
	}
	goto i
av:
	aN = -1
	goto aw
n:
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = au
	goto o
B:
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = Q
	at = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = at
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = at
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = ca
	Fn1121(m, b+1392, b+1008, b+992)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = cc
	goto ay
ax:
	if j&4398046511104 != 0 {
		aO = b + 1392
		*(*int64)(unsafe.Add(a, uint32(aO)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aO))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto o
r:
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cE
	goto e
az:
	if av == 0 {
		goto as
	}
	cx = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = cC
	Fn1126(m, b+1232, b+976, b+960, b+944)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	goto r
aB:
	cr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cw
	Fn1126(m, b+1232, b+864, b+848, b+832)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	goto r
aA:
	fz = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	w = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	if base.F64_gt(w, float64(-1)) == 0 {
		goto G
	}
	if base.F64_lt(w, float64(4.294967296e+09)) == 0 {
		goto G
	}
	G = base.I32_trunc_sat_f64_u(w)
aQ:
	if 2147483646 < uint32(G) {
		goto H
	}
	if base.F64_ne(w, base.F64_convert_i32_u(G)) != 0 {
		goto H
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cg
	Fn2578(m, base.I32_trunc_sat_f64_u(fz), G, b+880)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = ci
aR:
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = cq
	goto r
G:
	if base.F64_gt(w, float64(0)) != 0 {
		goto aS
	}
	aQ = 0
aT:
	G = aQ
	goto aQ
aS:
	aQ = -1
	goto aT
H:
	cj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = co
	Fn1126(m, b+1216, b+928, b+912, b+896)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	goto aR
aO:
	X = 2147483647
	goto aP
aU:
	Fn2501(m, 42, 42792)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aw
	goto k
Y:
	if k&4398046511104 != 0 {
		aU = b + 1392
		*(*int64)(unsafe.Add(a, uint32(aU)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aU))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto k
I:
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = c6
	goto l
f:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = c4
	goto I
s:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ax
	goto f
z:
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c2
	Fn1086(m, b+1216, b+240, b+224)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	goto l
Z:
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cW
	Fn1121(m, b+1392, b+272, b+256)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cY
	goto l
ab:
	x = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	if base.F64_gt(x, float64(-1)) == 0 {
		goto J
	}
	if base.F64_lt(x, float64(4.294967296e+09)) == 0 {
		goto J
	}
	p = base.I32_trunc_sat_f64_u(x)
aV:
	if 2147483646 < uint32(p) {
		goto K
	}
	if base.F64_ne(x, base.F64_convert_i32_u(p)) != 0 {
		goto K
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if uint32(eQ) <= uint32(p) {
		goto s
	}
	eR = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if uint32(eR) <= uint32(p) {
		goto s
	}
	eS = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	l = *(*int64)(unsafe.Add(a, uint32(d+eS+p<<3)))
	if l == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(l) {
		goto aW
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = l
	goto f
J:
	if base.F64_gt(x, float64(0)) != 0 {
		goto aX
	}
	aV = 0
aY:
	p = aV
	goto aV
aX:
	aV = -1
	goto aY
K:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cM
	Fn1121(m, b+1200, b+208, b+192)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	goto I
aW:
	if l&4398046511104 != 0 {
		aW = b + 1392
		*(*int64)(unsafe.Add(a, uint32(aW)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aW))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto f
t:
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = dy
	aZ = I + 1
	a0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if aZ < a0 {
		I = aZ
		aT = a0
		Z = Z + 8
		goto X
	}
	goto b
ac:
	if ay == 0 {
		goto aU
	}
	dr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dw
	Fn1126(m, b+1200, b+144, b+128, b+112)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	goto t
ae:
	dl = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b))) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dq
	Fn1126(m, b+1200, b+32, b+16, b)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	goto t
ad:
	fB = *(*float64)(unsafe.Add(a, uint32(b)+1264))
	y = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	if base.F64_gt(y, float64(-1)) == 0 {
		goto L
	}
	if base.F64_lt(y, float64(4.294967296e+09)) == 0 {
		goto L
	}
	J = base.I32_trunc_sat_f64_u(y)
aZ:
	if 2147483646 < uint32(J) {
		goto M
	}
	if base.F64_ne(y, base.F64_convert_i32_u(J)) != 0 {
		goto M
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = da
	Fn2578(m, base.I32_trunc_sat_f64_u(fB), J, b+48)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dc
a0:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dk
	goto t
L:
	if base.F64_gt(y, float64(0)) != 0 {
		goto a1
	}
	aY = 0
a2:
	J = aY
	goto aZ
a1:
	aY = -1
	goto a2
M:
	dd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = di
	Fn1126(m, b+1184, b+96, b+80, b+64)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	goto a0
ag:
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	aa = e9
	goto ah
m:
	be = 8
	bf = q + 1
	if aa != bf {
		L = L + 12
		ab = ab + be
		ac = ac + be
		N = N + 20
		q = bf
		goto ai
	}
	goto b
aj:
	fb = 0
	fc = *(*int32)(unsafe.Add(a, _consts[7]))
	fd = *(*int32)(unsafe.Add(a, uint32(d+fc+O*24)+8))
	ad = d + (L + fd)
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(ad+16))))
	if fe&4 == fb {
		goto m
	}
	dD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = dE
	a3 = ad + 8
	a4 = ad + 17
	goto ak
a3:
	bb = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dL = int64(*(*uint8)(unsafe.Add(a, uint32(d+(q+bb+ac&-64)))))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dL
	fD = *(*float64)(unsafe.Add(a, uint32(d+(bb+a7))))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = fD
	goto d
am:
	bl = *(*float64)(unsafe.Add(a, uint32(af+8)))
	s = int64(*(*uint8)(unsafe.Add(a, uint32(af+17))))
	if s != 58 {
		goto a4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = s
	aA = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aA
	Fn2591(m, b+1392, b+464)
	a = m.M
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = dK
	goto d
al:
	a7 = ab + q&-8
	fg = 0
	fh = *(*int32)(unsafe.Add(a, _consts[7]))
	fi = *(*int32)(unsafe.Add(a, uint32(d+fh+O*24)+8))
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(d+(L+fi)+16))))
	if fj&1 == fg {
		goto a3
	}
	fk = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a8 = fk
	a9 = a7
	goto an
ao:
	dF = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dI
	Fn1693(m, b+1168, b+496, b+480)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	goto d
a4:
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = bl
	goto d
u:
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = ed
	goto m
ap:
	if aB == 0 {
		goto af
	}
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eb
	Fn1126(m, b+1248, b+448, b+432, b+416)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	goto u
ar:
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d5
	Fn1126(m, b+1248, b+336, b+320, b+304)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	goto u
aq:
	fE = *(*float64)(unsafe.Add(a, uint32(b)+1328))
	if -1 < ae {
		P = ae
		goto a5
	}
	if base.F64_gt(ag, float64(0)) != 0 {
		goto a6
	}
	bd = 0
a7:
	P = bd
a5:
	if 2147483646 < uint32(P) {
		goto N
	}
	if base.F64_ne(ag, base.F64_convert_i32_u(P)) != 0 {
		goto N
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dP
	Fn2578(m, base.I32_trunc_sat_f64_u(fE), P, b+352)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dR
O:
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = dZ
	goto u
a6:
	bd = -1
	goto a7
N:
	dS = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dX
	Fn1126(m, b+1232, b+400, b+384, b+368)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	goto O
	goto O
}
func Fn1192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var z, cM, a1, cN, cO, cP, cQ, cR, a2, cS, cT, a3, cU, a4, cV, cW int64
	var cX, cY, cZ, c0, c1, a5, c2, c3, a6, R, c4, c5, c6, a7, S, c7 int64
	var c8, c9, da, db, dc, a8, dd, de, df, dg, dh, di, dj, t, a9, dk int64
	var dl, dm, ba, bb, dn, do, dp, dq, dr, ds, dt, bc, du, dv, bd, dw int64
	var dx, be, T, dy, dz, dA, bf, U, dB, dC, dD, dE, bg, bh, u, bi int64
	var dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU int64
	var as, dV, dW, dX, dY, dZ, d0, d1, d2, bj, d3, d4, bk, d5, bl, bm int64
	var V, d6, d7, bn, bo, W, d8, d9, ea, eb, bp, X, ec, ed, ee, bq int64
	var Y, ef, eg, eh, br, bs, ei, ej, ek, el, em, en, eo, ep, bt, Z int64
	var eq, er, es, bu, aa, et, eu, ev, bv, bw, ew, ex int64
	var ey, b, v, h, ab, bx, ez, ac, ad, by, bz, G, at, bA, bB, au int32
	var bC, bD, bE, H, bF, e, bG, eA, ae, af, I, bH, bI, J, av, bJ int32
	var bK, aw, bL, bM, bN, j, ag, bO, d, eB, eC, ah, c, eD, eE, eF int32
	var eG, eH, bP, eI, bQ, f, eJ, eK, eL, eM, bR, eN, bS, bT, K, ai int32
	var bU, eO, aj, ak, L, bV, bW, N, ax, bX, bY, ay, bZ, b0, b1, az int32
	var b2, b3, aA, b4, eP, eQ, O, aB, b5, P, eR, eS, eT, eU, b6, eV int32
	var b7, b8, aC, al, aD, aE, b9, am, an, eW, eX, eY, ca, eZ, cb, aF int32
	var g, e0, e1, e2, e3, cc, e4, e5, e6, e7, cd, aG, e8, e9, ce, cf int32
	var A, o, cg, aH, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, ch int32
	var i, ci, fl, fm, aI, fn, fo, aJ, aK, fp, fq int32
	var cj, ao, B, k, fr, ap, C, l, fs, D, ck, aL, w, p, cl, cm float64
	var aM, cn, co, aN, aO, cp, q, cq, cr, aP, cs, ct, aQ, aR, ft, x float64
	var fu, aq, E, n, F, cu, cv, cw, r, cx, cy, aS, cz, cA, aT, aU float64
	var fv, y, aV, fw, cB, aW, s, cC, aX, cD, cE, aY, aZ, fx, cF, cG float64
	var Q, cH, fy, ar, a0, cI, cJ, cK, cL float64
	_, _, _, _, _, _ = eB, eC, eD, eJ, eR, e0
	z = 0
	ey = m.G0
	b = ey - 1152
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = z
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	cj = *(*float64)(unsafe.Add(a, uint32(l2)))
	ab = h + base.I32_trunc_sat_f64_u(cj)
	bx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bx != -1 {
		H = bx
		goto o
	}
	ao = float64(0)
	ez = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(h+(ez-ac)+-4)))
	if ad < 0 {
		k = ao
		goto d
	}
	if 83 <= v {
		goto ag
	}
	G = 1
j:
	at = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if -1 < at {
		goto ah
	}
	if ad < ac {
		k = ao
		goto d
	}
	B = base.F64_floor(base.F64_div(base.F64_convert_i32_s(ad-ac), base.F64_convert_i32_u(G)))
	if base.F64_gt(B, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(B, float64(2.147483648e+09)) == 0 {
		goto p
	}
	au = base.I32_trunc_sat_f64_s(B)
ai:
	if au < 0 {
		k = ao
		goto d
	}
	bC = au
aj:
	k = base.F64_convert_i32_u(bC)
d:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto q
	}
	H = base.I32_trunc_sat_f64_s(k)
o:
	fr = *(*float64)(unsafe.Add(a, uint32(l6)))
	bF = base.I32_trunc_sat_f64_u(fr)
	e = h + bF
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	if bG != -1 {
		j = bG
		goto r
	}
	ap = float64(0)
	eA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+8))
	af = *(*int32)(unsafe.Add(a, uint32(h+(eA-ae)+-4)))
	if af < 0 {
		l = ap
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(l6)+8))
	if 83 <= I {
		goto ak
	}
	J = 1
k:
	av = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if -1 < av {
		goto al
	}
	if af < ae {
		l = ap
		goto e
	}
	C = base.F64_floor(base.F64_div(base.F64_convert_i32_s(af-ae), base.F64_convert_i32_u(J)))
	if base.F64_gt(C, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(C, float64(2.147483648e+09)) == 0 {
		goto s
	}
	aw = base.I32_trunc_sat_f64_s(C)
am:
	if aw < 0 {
		l = ap
		goto e
	}
	bL = aw
an:
	l = base.F64_convert_i32_u(bL)
e:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto t
	}
	j = base.I32_trunc_sat_f64_s(l)
r:
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = 0
	if j < 1 {
		goto ao
	}
	fs = *(*float64)(unsafe.Add(a, uint32(l4)))
	ag = h + base.I32_trunc_sat_f64_u(fs)
	bO = *(*int32)(unsafe.Add(a, uint32(ag)))
	D = base.F64_convert_i32_u(bF)
	ck = base.F64_convert_i32_s(H)
	aL = base.F64_convert_i32_s(l3)
	cM = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	d = base.I32_wrap_i64(cM)
	eB = base.B2i32(d != 195)
	eC = base.B2i32(d != 67)
	w = cj
	ah = 0
ap:
	c = ah
aq:
	eD = base.B2i32(c < 0)
	if c < 0 {
		goto u
	}
	if d != 195 {
		goto u
	}
	eE = *(*int32)(unsafe.Add(a, uint32(e)))
	if eE <= c {
		goto v
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(e+c)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(eF)
ar:
	a2 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = a2
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = cT
	a3 = 4630263366890291200
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = a2
	bQ = Fn2607(m, b+896, b+880)
	a = m.M
	if bQ != 2 {
		goto as
	}
	i = c + 1
b:
	if i < j {
		c = i
		goto aq
	}
	aK = ah
at:
	if aK != 0 {
		goto au
	}
ao:
	eo = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ep
av:
	m.G0 = b + 1152
	return
ag:
	if !(85 <= uint32(v)) {
		G = 2
		goto j
	}
	if !(87 <= uint32(v)) {
		G = 4
		goto j
	}
	if v == 90 {
		goto aw
	}
	by = 8
ax:
	if v == 89 {
		goto ay
	}
	bz = by
az:
	G = bz
	goto j
aw:
	by = 4
	goto ax
ay:
	bz = 2
	goto az
p:
	if base.F64_lt(B, float64(0)) != 0 {
		goto aA
	}
	bA = 2147483647
aB:
	if base.F64_ne(B, B) != 0 {
		goto aC
	}
	bB = bA
aD:
	au = bB
	goto ai
ah:
	if at*G+ac <= ad {
		bC = at
		goto aj
	}
	k = ao
	goto d
aA:
	bA = -2147483648
	goto aB
aC:
	bB = 0
	goto aD
q:
	if base.F64_lt(k, float64(0)) != 0 {
		goto aE
	}
	bD = 2147483647
aF:
	if base.F64_ne(k, k) != 0 {
		goto aG
	}
	bE = bD
aH:
	H = bE
	goto o
aE:
	bD = -2147483648
	goto aF
aG:
	bE = 0
	goto aH
ak:
	if !(85 <= uint32(I)) {
		J = 2
		goto k
	}
	if !(87 <= uint32(I)) {
		J = 4
		goto k
	}
	if I == 90 {
		goto aI
	}
	bH = 8
aJ:
	if I == 89 {
		goto aK
	}
	bI = bH
aL:
	J = bI
	goto k
aI:
	bH = 4
	goto aJ
aK:
	bI = 2
	goto aL
s:
	if base.F64_lt(C, float64(0)) != 0 {
		goto aM
	}
	bJ = 2147483647
aN:
	if base.F64_ne(C, C) != 0 {
		goto aO
	}
	bK = bJ
aP:
	aw = bK
	goto am
al:
	if av*J+ae <= af {
		bL = av
		goto an
	}
	l = ap
	goto e
aM:
	bJ = -2147483648
	goto aN
aO:
	bK = 0
	goto aP
t:
	if base.F64_lt(l, float64(0)) != 0 {
		goto aQ
	}
	bM = 2147483647
aR:
	if base.F64_ne(l, l) != 0 {
		goto aS
	}
	bN = bM
aT:
	j = bN
	goto r
aQ:
	bM = -2147483648
	goto aR
aS:
	bN = 0
	goto aT
au:
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 0
	cK = base.F64_convert_i32_s(j)
	cL = base.F64_convert_i32_s(aK)
	if d != 195 {
		goto aU
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cL
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = cK
	bt = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bt
	Z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = Z
	eq = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	er = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = es
	Fn1562(m, b+992, b+64, b+48, b+32)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
w:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bw
	ew = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ex
	*(*int64)(unsafe.Add(a, uint32(b))) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bw
	Fn1167(m, l0, b+16, b)
	a = m.M
	goto av
l:
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 0
	cI = base.F64_convert_i32_s(c)
	cJ = base.F64_convert_i32_s(ah)
	if d != 195 {
		goto aV
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cJ
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = cI
	bp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bp
	X = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = X
	ec = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ec
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = X
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ee
	Fn1562(m, b+992, b+224, b+208, b+192)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
aW:
	br = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bs
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bs
	Fn1167(m, b+1056, b+176, b+160)
	a = m.M
	ek = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = em
	en = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = en
	Fn1167(m, b+1088, b+144, b+128)
	a = m.M
	aJ = aI + c
	if aJ < j {
		w = a0
		ah = aJ
		goto ap
	}
	aK = aJ
	goto at
f:
	a0 = ar
	aI = 2
	goto l
aX:
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(w))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 0
	if v != 195 {
		goto aY
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = aL
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bl
	bm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bm
	V = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = V
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d6
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = V
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d7
	Fn1562(m, b+992, b+688, b+672, b+656)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
aZ:
	ea = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = ea
	eb = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = eb
	ar = w
	goto f
x:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = bk
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d5
	if base.I32_wrap_i64(bk) != 0 {
		goto y
	}
	fy = *(*float64)(unsafe.Add(a, uint32(b)+1040))
	if base.I32_trunc_sat_f64_u(fy) != 0 {
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = 0
y:
	if b9 != 0 {
		goto a0
	}
	ci = 2
a1:
	a0 = w
	aI = ci
	goto l
g:
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = d4
	goto x
m:
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bj
	goto g
c:
	cH = *(*float64)(unsafe.Add(a, uint32(b)+1136))
	as = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	if base.I32_wrap_i64(as) != 0 {
		goto z
	}
	if base.I32_trunc_sat_f64_u(cH) != 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = 0
a2:
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = d1
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = d2
	ch = g - c + 1
	if ch != 0 {
		a0 = w
		aI = ch
		goto l
	}
	i = f
	goto b
A:
	dR = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dU
	Fn1086(m, b+1136, b+448, b+432)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	goto c
a3:
	Fn2501(m, 42, 31992)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	Fn2501(m, 42, 31992)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	Fn2501(m, 42, 31992)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = cR
	goto ar
v:
	p = base.F64_convert_i32_s(c)
	eH = *(*int32)(unsafe.Add(a, uint32(e)))
	cl = base.F64_convert_i32_s(eH)
	if c < 0 {
		goto C
	}
	if base.F64_lt(p, cl) == 0 {
		goto C
	}
	if base.F64_lt(base.F64_abs(p), float64(9.223372036854776e+18)) != 0 {
		aN = p
		goto D
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(p)&9223372036854775807 {
		bP = 0
		goto a6
	}
	cm = float64(4.294967296e+09)
	aM = base.F64_copysign(base.F64_sub(p, base.F64_mul(base.F64_trunc(base.F64_mul(p, float64(2.3283064365386963e-10))), cm)), p)
	if base.F64_lt(aM, float64(0)) != 0 {
		goto a7
	}
	cn = aM
a8:
	bP = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cn))
a6:
	aN = base.F64_convert_i32_s(bP)
D:
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(base.F64_add(aN, D)))+4)))
	aO = base.F64_convert_i32_u(eI)
E:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = aO
	goto B
u:
	if d == 195 {
		goto v
	}
	if d != 67 {
		goto a5
	}
	a1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = a1
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_s(c)
	cN = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = cO
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = a1
	Fn1063(m, b+1056, b+928, b+912)
	a = m.M
	eG = m.ExcPending
	if eG == 0 {
		goto B
	}
a:
	return
C:
	co = math.Float64frombits(uint64(0x7ff8000000000000))
	if c < 0 {
		aO = co
		goto E
	}
	if base.F64_ge(p, cl) != 0 {
		aO = co
		goto E
	}
	aN = p
	goto D
a7:
	cn = base.F64_add(aM, cm)
	goto a8
as:
	f = c + 1
	if bQ == 0 {
		i = f
		goto b
	}
	if j <= f {
		i = f
		goto b
	}
	eJ = base.B2i32(c < -1)
	if c < -1 {
		goto F
	}
	if d != 195 {
		goto F
	}
	cU = int64(*(*int32)(unsafe.Add(a, uint32(e))))
	if cU <= base.I64_extend_i32_u(f) {
		goto G
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(e+f)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 1
	cp = base.F64_convert_i32_u(eK)
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = cp
	x = cp
a9:
	if base.F64_gt(x, float64(-2.147483649e+09)) == 0 {
		goto H
	}
	if base.F64_lt(x, float64(2.147483648e+09)) == 0 {
		goto H
	}
	K = base.I32_trunc_sat_f64_s(x)
ba:
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = a5
	switch K + -36 {
	case 0:
		goto bb
	case 1:
		goto bc
	case 2:
		goto bd
	case 3:
		goto be
	default:
	}
	if K == 96 {
		goto aX
	}
bc:
	O = K + -48
	if 9 < uint32(O) {
		goto bf
	}
	aB = 2
	b5 = 1
	P = c + aB
	if P < j {
		goto bg
	}
	al = O
	aD = b5
	aE = aB
I:
	b9 = aD | base.B2i32(al <= bO)
	if b9 != 0 {
		goto bh
	}
	am = O
bi:
	if am == 0 {
		i = f
		goto b
	}
	if bO < am {
		i = f
		goto b
	}
	an = am + -1
	aV = base.F64_convert_i32_u(an)
	if base.F64_ne(aV, aV) != 0 {
		goto bj
	}
	eW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(eW) <= uint32(an) {
		goto m
	}
	eX = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if uint32(eX) <= uint32(an) {
		goto m
	}
	eY = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	t = *(*int64)(unsafe.Add(a, uint32(h+eY+an<<3)))
	if t == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(t) {
		goto bk
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = t
	goto g
J:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c1
	ft = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	x = ft
	goto a9
G:
	q = base.F64_convert_i32_s(f)
	eM = *(*int32)(unsafe.Add(a, uint32(e)))
	cq = base.F64_convert_i32_s(eM)
	if c < -1 {
		goto K
	}
	if base.F64_lt(q, cq) == 0 {
		goto K
	}
	if base.F64_lt(base.F64_abs(q), float64(9.223372036854776e+18)) != 0 {
		aQ = q
		goto L
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(q)&9223372036854775807 {
		bR = 0
		goto bl
	}
	cr = float64(4.294967296e+09)
	aP = base.F64_copysign(base.F64_sub(q, base.F64_mul(base.F64_trunc(base.F64_mul(q, float64(2.3283064365386963e-10))), cr)), q)
	if base.F64_lt(aP, float64(0)) != 0 {
		goto bm
	}
	cs = aP
bn:
	bR = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cs))
bl:
	aQ = base.F64_convert_i32_s(bR)
L:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(base.F64_add(aQ, D)))+4)))
	aR = base.F64_convert_i32_u(eN)
M:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = aR
	goto J
F:
	if d == 195 {
		goto G
	}
	if d != 67 {
		goto a4
	}
	a4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a4
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_s(f)
	cV = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	cW = *(*int64)(unsafe.Add(a, uint32(l6)))
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cV
	Fn1063(m, b+1136, b+864, b+848)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cZ
	goto J
K:
	ct = math.Float64frombits(uint64(0x7ff8000000000000))
	if c < -1 {
		aR = ct
		goto M
	}
	if base.F64_ge(q, cq) != 0 {
		aR = ct
		goto M
	}
	aQ = q
	goto L
bm:
	cs = base.F64_add(aP, cr)
	goto bn
H:
	if base.F64_lt(x, float64(0)) != 0 {
		goto bo
	}
	bS = 2147483647
bp:
	if base.F64_ne(x, x) != 0 {
		goto bq
	}
	bT = bS
br:
	K = bT
	goto ba
bo:
	bS = -2147483648
	goto bp
bq:
	bT = 0
	goto br
bb:
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = 4674542899164086272
	ar = w
	goto f
be:
	fu = *(*float64)(unsafe.Add(a, uint32(l1)))
	ai = h + base.I32_trunc_sat_f64_u(fu)
	bU = *(*int32)(unsafe.Add(a, uint32(ai)))
	if bU != -1 {
		az = bU
		goto N
	}
	aq = float64(0)
	eO = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(h+(eO-aj)+-4)))
	if ak < 0 {
		n = aq
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 83 <= L {
		goto bs
	}
	N = 1
n:
	ax = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if -1 < ax {
		goto bt
	}
	if ak < aj {
		n = aq
		goto h
	}
	E = base.F64_floor(base.F64_div(base.F64_convert_i32_s(ak-aj), base.F64_convert_i32_u(N)))
	if base.F64_gt(E, float64(-2.147483649e+09)) == 0 {
		goto O
	}
	if base.F64_lt(E, float64(2.147483648e+09)) == 0 {
		goto O
	}
	ay = base.I32_trunc_sat_f64_s(E)
bu:
	if ay < 0 {
		n = aq
		goto h
	}
	bZ = ay
bv:
	n = base.F64_convert_i32_u(bZ)
h:
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto P
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto P
	}
	az = base.I32_trunc_sat_f64_s(n)
N:
	F = base.F64_add(aL, base.F64_convert_i32_s(az))
	if base.F64_gt(F, float64(-2.147483649e+09)) == 0 {
		goto Q
	}
	if base.F64_lt(F, float64(2.147483648e+09)) == 0 {
		goto Q
	}
	aA = base.I32_trunc_sat_f64_s(F)
bw:
	cu = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 0
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(cu))
	if aA < H {
		goto bx
	}
	b4 = H
by:
	cv = base.F64_convert_i32_s(b4)
	if v != 195 {
		goto bz
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cv
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = ck
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = a6
	R = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = R
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c4
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = R
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c6
	Fn1562(m, b+992, b+784, b+768, b+752)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
bA:
	da = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = db
	ar = cu
	goto f
bd:
	c2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c3
	ar = w
	goto f
bs:
	if !(85 <= uint32(L)) {
		N = 2
		goto n
	}
	if !(87 <= uint32(L)) {
		N = 4
		goto n
	}
	if L == 90 {
		goto bB
	}
	bV = 8
bC:
	if L == 89 {
		goto bD
	}
	bW = bV
bE:
	N = bW
	goto n
bB:
	bV = 4
	goto bC
bD:
	bW = 2
	goto bE
O:
	if base.F64_lt(E, float64(0)) != 0 {
		goto bF
	}
	bX = 2147483647
bG:
	if base.F64_ne(E, E) != 0 {
		goto bH
	}
	bY = bX
bI:
	ay = bY
	goto bu
bt:
	if ax*N+aj <= ak {
		bZ = ax
		goto bv
	}
	n = aq
	goto h
bF:
	bX = -2147483648
	goto bG
bH:
	bY = 0
	goto bI
P:
	if base.F64_lt(n, float64(0)) != 0 {
		goto bJ
	}
	b0 = 2147483647
bK:
	if base.F64_ne(n, n) != 0 {
		goto bL
	}
	b1 = b0
bM:
	az = b1
	goto N
bJ:
	b0 = -2147483648
	goto bK
bL:
	b1 = 0
	goto bM
Q:
	if base.F64_lt(F, float64(0)) != 0 {
		goto bN
	}
	b2 = 2147483647
bO:
	if base.F64_ne(F, F) != 0 {
		goto bP
	}
	b3 = b2
bQ:
	aA = b3
	goto bw
bN:
	b2 = -2147483648
	goto bO
bP:
	b3 = 0
	goto bQ
bx:
	b4 = aA
	goto by
bz:
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cv
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = ck
	a7 = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = a7
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = S
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = S
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c9
	Fn1111(m, b+992, b+832, b+816, b+800)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	goto bA
bf:
	if K != 60 {
		i = f
		goto b
	}
	fw = *(*float64)(unsafe.Add(a, uint32(l5)))
	cb = base.I32_trunc_sat_f64_u(fw)
	ba = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if ba != 0 {
		goto bR
	}
	if cb == 0 {
		i = f
		goto b
	}
bR:
	aF = c + 2
	if j <= aF {
		i = f
		goto b
	}
	g = aF
bS:
	e0 = base.B2i32(g < 0)
	if g < 0 {
		goto R
	}
	if d != 195 {
		goto R
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(e)))
	cB = base.F64_convert_i32_s(e1)
	if base.F64_lt(base.F64_convert_i32_u(g), cB) == 0 {
		aW = cB
		goto S
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(e+g)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(e2)
bT:
	bc = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bc
	du = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dv
	bd = 4633922541587529728
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bc
	e7 = Fn2607(m, b+608, b+592)
	a = m.M
	switch e7 {
	case 0, 2:
		goto bU
	default:
	}
	if g == -1 {
		i = f
		goto b
	}
	dw = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dx
	fx = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(fx))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 0
	cF = base.F64_convert_i32_s(g)
	cG = base.F64_convert_i32_s(aF)
	if d != 195 {
		goto bV
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cG
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = cF
	be = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = be
	T = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = T
	dy = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = T
	dz = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dA
	Fn1562(m, b+992, b+528, b+512, b+496)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
bW:
	dE = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dE
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = bg
	if base.I32_wrap_i64(bg) != 1 {
		goto bX
	}
	ce = base.I32_wrap_i64(ba)
	switch ce + -67 {
	case 0:
		goto A
	case 1, 2, 3, 4:
		goto bY
	case 5:
		goto bZ
	default:
	}
	if ce == 195 {
		goto A
	}
bY:
	dJ = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dM
	Fn1121(m, b+1136, b+384, b+368)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	goto c
bg:
	eR = base.B2i32(c < -2)
	if c < -2 {
		goto T
	}
	if d != 195 {
		goto T
	}
	dc = int64(*(*int32)(unsafe.Add(a, uint32(e))))
	if dc <= base.I64_extend_i32_u(P) {
		goto U
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(e+P)+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 1
	cw = base.F64_convert_i32_u(eS)
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = cw
	y = cw
b0:
	if base.F64_gt(y, float64(-2.147483649e+09)) == 0 {
		goto V
	}
	if base.F64_lt(y, float64(2.147483648e+09)) == 0 {
		goto V
	}
	aC = base.I32_trunc_sat_f64_s(y)
b1:
	if 9 < uint32(aC+-48) {
		al = O
		aD = b5
		aE = aB
		goto I
	}
	al = O*10 + aC + -48
	aD = 0
	aE = 3
	goto I
W:
	di = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dj
	fv = *(*float64)(unsafe.Add(a, uint32(b)+1072))
	y = fv
	goto b0
U:
	r = base.F64_convert_i32_s(P)
	eU = *(*int32)(unsafe.Add(a, uint32(e)))
	cx = base.F64_convert_i32_s(eU)
	if c < -2 {
		goto X
	}
	if base.F64_lt(r, cx) == 0 {
		goto X
	}
	if base.F64_lt(base.F64_abs(r), float64(9.223372036854776e+18)) != 0 {
		aT = r
		goto Y
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(r)&9223372036854775807 {
		b6 = 0
		goto b2
	}
	cy = float64(4.294967296e+09)
	aS = base.F64_copysign(base.F64_sub(r, base.F64_mul(base.F64_trunc(base.F64_mul(r, float64(2.3283064365386963e-10))), cy)), r)
	if base.F64_lt(aS, float64(0)) != 0 {
		goto b3
	}
	cz = aS
b4:
	b6 = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cz))
b2:
	aT = base.F64_convert_i32_s(b6)
Y:
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(base.F64_add(aT, D)))+4)))
	aU = base.F64_convert_i32_u(eV)
Z:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = aU
	goto W
T:
	if d == 195 {
		goto U
	}
	if d != 67 {
		goto a3
	}
	a8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = a8
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_s(P)
	dd = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	de = *(*int64)(unsafe.Add(a, uint32(l6)))
	df = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dd
	Fn1063(m, b+1136, b+336, b+320)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dh
	goto W
X:
	cA = math.Float64frombits(uint64(0x7ff8000000000000))
	if c < -2 {
		aU = cA
		goto Z
	}
	if base.F64_ge(r, cx) != 0 {
		aU = cA
		goto Z
	}
	aT = r
	goto Y
b3:
	cz = base.F64_add(aS, cy)
	goto b4
V:
	if base.F64_lt(y, float64(0)) != 0 {
		goto b5
	}
	b7 = 2147483647
b6:
	if base.F64_ne(y, y) != 0 {
		goto b7
	}
	b8 = b7
b8:
	aC = b8
	goto b1
b5:
	b7 = -2147483648
	goto b6
b7:
	b8 = 0
	goto b8
bh:
	am = al
	goto bi
bj:
	a9 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = a9
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = aV
	dk = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dk
	dl = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = a9
	Fn1121(m, b+1072, b+304, b+288)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	goto x
bk:
	if t&4398046511104 != 0 {
		ca = b + 1136
		*(*int64)(unsafe.Add(a, uint32(ca)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ca))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto g
aa:
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dt
	goto bT
b9:
	bb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bb
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = base.F64_convert_i32_s(g)
	dn = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	do = *(*int64)(unsafe.Add(a, uint32(l6)))
	dp = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = dn
	Fn1063(m, b+1136, b+640, b+624)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dr
	goto aa
ca:
	Fn2501(m, 42, 31992)
	a = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	s = base.F64_convert_i32_s(g)
	if g < 0 {
		goto ab
	}
	if base.F64_gt(aW, s) == 0 {
		goto ab
	}
	if base.F64_lt(base.F64_abs(s), float64(9.223372036854776e+18)) != 0 {
		aY = s
		goto ac
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(s)&9223372036854775807 {
		cc = 0
		goto cb
	}
	cC = float64(4.294967296e+09)
	aX = base.F64_copysign(base.F64_sub(s, base.F64_mul(base.F64_trunc(base.F64_mul(s, float64(2.3283064365386963e-10))), cC)), s)
	if base.F64_lt(aX, float64(0)) != 0 {
		goto cc
	}
	cD = aX
cd:
	cc = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(cD))
cb:
	aY = base.F64_convert_i32_s(cc)
ac:
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(base.F64_add(aY, D)))+4)))
	aZ = base.F64_convert_i32_u(e4)
ad:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = aZ
	goto aa
R:
	if d == 67 {
		goto b9
	}
	if d != 195 {
		goto ca
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(e)))
	aW = base.F64_convert_i32_s(e3)
	goto S
ab:
	cE = math.Float64frombits(uint64(0x7ff8000000000000))
	if g < 0 {
		aZ = cE
		goto ad
	}
	if base.F64_le(aW, s) != 0 {
		aZ = cE
		goto ad
	}
	aY = s
	goto ac
cc:
	cD = base.F64_add(aX, cC)
	goto cd
bU:
	cd = g + 1
	if cd < g {
		goto ce
	}
	aG = cd
cf:
	if aG < j {
		g = aG
		goto bS
	}
	i = f
	goto b
ce:
	aG = 2147483647
	goto cf
bV:
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cG
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = cF
	bf = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bf
	U = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = U
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = U
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dD
	Fn1111(m, b+992, b+576, b+560, b+544)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	goto bW
bX:
	dN = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dP
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dQ
	Fn1121(m, b+1136, b+480, b+464)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	goto c
bZ:
	Q = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	if base.F64_gt(Q, float64(-1)) == 0 {
		goto ae
	}
	if base.F64_lt(Q, float64(4.294967296e+09)) == 0 {
		goto ae
	}
	A = base.I32_trunc_sat_f64_u(Q)
cg:
	if 2147483646 < uint32(A) {
		goto af
	}
	if base.F64_ne(Q, base.F64_convert_i32_u(A)) != 0 {
		goto af
	}
	o = b + 1136
	cg = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = cg + cb
	fa = *(*int32)(unsafe.Add(a, uint32(aH)))
	if uint32(fa) <= uint32(A) {
		goto ch
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if uint32(A) < uint32(fb) {
		goto ci
	}
ch:
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bh
	*(*int64)(unsafe.Add(a, uint32(o))) = bh
i:
	goto c
ae:
	if base.F64_gt(Q, float64(0)) != 0 {
		goto cj
	}
	cf = 0
ck:
	A = cf
	goto cg
cj:
	cf = -1
	goto ck
af:
	dF = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dI
	Fn1121(m, b+1136, b+416, b+400)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	goto c
ci:
	fc = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	u = *(*int64)(unsafe.Add(a, uint32(cg+fc+A<<3)))
	if u == 0 {
		bi = 0
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = bi
		*(*int64)(unsafe.Add(a, uint32(o))) = bi
		goto i
	}
	if !(18444492273895866367 < uint64(u)) {
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(o))) = u
		goto i
	}
	if u&4398046511104 != 0 {
		Fn2482(m, o, u)
		a = m.M
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto i
z:
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = as
	if as&4294967167 != 67 {
		goto cl
	}
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = dW
cm:
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = d0
	goto a2
cl:
	dX = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dY
	Fn982(m, b+1120, b+352)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	goto cm
a0:
	ci = aE
	goto a1
aY:
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = aL
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = bn
	bo = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bo
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = W
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = W
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d9
	Fn1111(m, b+992, b+736, b+720, b+704)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	goto aZ
aV:
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cJ
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = cI
	bq = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bq
	Y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = Y
	ef = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Y
	eg = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eg
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eh
	Fn1111(m, b+992, b+272, b+256, b+240)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	goto aW
aU:
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = cL
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = cK
	bu = 67
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = bu
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = aa
	et = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	eu = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ev
	Fn1111(m, b+992, b+112, b+96, b+80)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	goto w
	goto w
}
func Fn1274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, aQ, aR int64
	var dz, dA, dB, dC, aS, dD, dE, dF, dG, dH, dI, aa, dJ, aT, aU, dK int64
	var dL, aV, dM, dN, aW, aX, dO, dP, dQ, dR, aY, dS, dT, aZ, d, a0 int64
	var dU, dV, dW, dX, a1, a2, dY, dZ, a3, d0, d1, a4, d2, d3, d4, d5 int64
	var d6, a5, d7, d8, d9, a6, ea, eb, ec, ed, ee, ef, eg, ab, eh, ei int64
	var r, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, a7 int64
	var a8, a9, ba, ex, ey, ez, eA, bb, bc, eB, eC, bd, eD, eE, be, eF int64
	var eG, eH, eI, eJ, bf, eK, eL, ac, eM, eN, eO, eP, eQ, eR, eS, eT int64
	var eU, eV, eW, eX, ad, eY, ae, eZ, e0, e1, e2, bg, e3, e4, e5, e6 int64
	var e7, e8, e9, fa, fb, fc, fd, fe, ff, bh, fg, fh, fi, fj, fk, fl int64
	var fm, fn, fo, bi, fp, fq, fr, bj, fs, ft, fu, fv, fw, fx, fy, fz int64
	var fA, fB, fC, fD, af, fE, fF, fG, fH int64
	var fI, b, i, fJ, fK, bk, fL, fM, fN, bl, bm, bn, fO, bo, bp, fP int32
	var ag, fQ, fR, fS, fT, fU, fV, bq, c, j, F, fW, ah, s, br, bs int32
	var bt, bu, G, bv, fX, fY, bw, bx, t, ai, fZ, by, f0, bz, bA, f1 int32
	var bB, H, f2, aj, ak, I, bC, bD, f3, J, al, K, f4, bE, u, bF int32
	var bG, f5, bH, bI, f6, bJ, am, f7, f8, bK, an, bL, bM, v, bN, f9 int32
	var ga, ao, ap, aq, gb, bO, gc, k, gd, bP, ge, gf, gg, ar, L, gh int32
	var gi, bQ, bR, bS, bT, bU, N, gj, as, at, gk, bV, bW, gl, O, bX int32
	var gm, bY, bZ, gn, b0, b1, au, b2, gp, gq, gr, b3, gs, b4, gt, gu int32
	var gv, b5, gw, gx, b6, gy, gz, l, b7, b8, av, n, P, gA, aw, w int32
	var b9, Q, ca, gB, gC, cb, cc, x, ax, gD, cd, gE, ce, cf, gF, cg int32
	var R, gG, ay, az, S, ch, ci, gH, T, aA, U, gI, cj, y, ck, cl int32
	var gJ, cm, cn, gK, co, aB, gL, gM, cp, aC, cq, cr, z, cs, gN, gO int32
	var aD, aE, aF, gP, ct, gQ, o, gR, cu, gS, gT, gU, aG, V, gV, gW int32
	var cv, cw, cx, cy, cz, W, gX, aH, aI, gY, cA, cB, gZ, X, cC, g0 int32
	var cD, cE, g1, cF, cG, aJ, cH, g2, g3, g4, cI, g5, cJ, g6, g7, cK int32
	var cL, Y, g8, cM, aK, cN, g9, A, cO, cP, cQ, ha, hb, cR, cS, hc int32
	var hd, aL, B, he, cT, aM, cU, hf, cV, cW, cX, hg, hh, cY, cZ, hi int32
	var c0, hj, hk, hl, hm, hn, ho, hp, C, g, c1, c2, hq, c3, c4, c5 int32
	var hr, c6, c7, hs, c8, c9, ht, hu, hv, da, hw, hx, aN, hy, hz, hA int32
	var aO, hB, hC, db, hD, hE, hF int32
	var hG, e, dc, hH, hI, dd, de, f, hJ, D, p, hK, hL, hM, df, dg float64
	var hN, dh, aP, hO, E, q, hP, di, hQ, hR, hS, hT, dj, dk, hU, Z float64
	var hV, dl float64
	h = 0
	fI = m.G0
	b = fI - 1024
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i != 33 {
		goto Q
	}
	dm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dt
	Fn1132(m, b+1008, b+48, b+32, b+16, b)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dv
b:
	m.G0 = b + 1024
	return
Q:
	dw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = dx
	if i != 9 {
		goto e
	}
	fK = *(*int32)(unsafe.Add(a, _consts[0]))
	hG = *(*float64)(unsafe.Add(a, uint32(l1)))
	bk = fK + base.I32_trunc_sat_f64_u(hG)
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+20)))
	if fL != 0 {
		goto e
	}
	dy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if dy&4294967167 != 67 {
		goto e
	}
	aQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aQ
	aR = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aR
	dz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aQ
	fM = Fn2594(m, b+880, b+864)
	a = m.M
	if fM == 0 {
		goto e
	}
	fN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fN != 1 {
		goto e
	}
	e = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_ne(e, base.F64_trunc(e)) != 0 {
		goto e
	}
	if base.F64_gt(e, float64(2.147483647e+09)) != 0 {
		goto e
	}
	if base.F64_lt(e, float64(-2.147483648e+09)) != 0 {
		goto e
	}
	if base.F64_ne(e, float64(0)) != 0 {
		goto R
	}
	if base.F64_lt(base.F64_div(float64(1), e), float64(0)) != 0 {
		goto e
	}
R:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto n
	}
	bn = base.I32_trunc_sat_f64_s(e)
S:
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = bn
	dB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dC
	goto b
a:
	return
e:
	aS = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if base.I32_wrap_i64(aS) == 7 {
		aZ = aS
		goto o
	}
	if 11 < uint32(i+-80) {
		goto T
	}
	dD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dI
	Fn1160(m, l0, b+752, b+736, b+720)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	goto b
n:
	if base.F64_lt(e, float64(0)) != 0 {
		goto U
	}
	bl = 2147483647
V:
	if base.F64_ne(e, e) != 0 {
		goto W
	}
	bm = bl
X:
	bn = bm
	goto S
U:
	bl = -2147483648
	goto V
W:
	bm = 0
	goto X
o:
	de = *(*float64)(unsafe.Add(a, uint32(b)+944))
	bq = base.I32_trunc_sat_f64_u(de)
	if bq == 0 {
		goto Y
	}
	d = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	f = *(*float64)(unsafe.Add(a, uint32(l2)))
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	j = c + bq
	F = int32(*(*uint16)(unsafe.Add(a, uint32(j)+6)))
	if F != 0 {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aZ
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = de
	fW = *(*int32)(unsafe.Add(a, uint32(j)))
	ah = fW * 20
	s = *(*int32)(unsafe.Add(a, uint32(j)+12))
	br = ah + s
	if base.I32_wrap_i64(d) != 5 {
		goto aa
	}
	if ah < 1 {
		goto d
	}
	bs = base.I32_trunc_sat_f64_u(f)
	bt = 2147483647
	if uint32(bs) < uint32(bt) {
		goto ab
	}
	bu = bt
ac:
	G = s
ad:
	bv = c + G
	fX = *(*int32)(unsafe.Add(a, uint32(bv+4)))
	if fX != bu {
		goto ae
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(bv+18))))
	if fY&255 == 5 {
		k = G
		goto h
	}
ae:
	bw = G + 20
	if bw < br {
		G = bw
		goto ad
	}
d:
	if i != 7 {
		goto af
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a4
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = d2
	b2 = base.I32_wrap_i64(a4)
	if b2 == 7 {
		goto p
	}
	if b2 != 33 {
		goto ag
	}
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d4
	Fn1131(m, b+992, b+512)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
q:
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = d9
ah:
	r = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = r
	ej = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = ej
	if r == 0 {
		goto g
	}
	dg = *(*float64)(unsafe.Add(a, uint32(b)+928))
	if r != 7 {
		goto ai
	}
	if base.I32_trunc_sat_f64_u(dg) == 0 {
		goto g
	}
ai:
	b6 = base.I32_wrap_i64(r)
	if b6 == 7 {
		a7 = r
		dh = dg
		goto r
	}
	if b6 != 33 {
		goto aj
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = er
	Fn1132(m, b+1008, b+480, b+464, b+448, b+432)
	a = m.M
	gy = m.ExcPending
	if gy != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = es
	et = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = et
	goto b
T:
	if i != 36 {
		goto s
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	dc = *(*float64)(unsafe.Add(a, uint32(l2)))
	bo = *(*int32)(unsafe.Add(a, _consts[0]))
	hH = *(*float64)(unsafe.Add(a, uint32(l1)))
	bp = base.I32_trunc_sat_f64_u(hH)
	fP = *(*int32)(unsafe.Add(a, uint32(bo+bp)))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aa
	dJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dJ
	ag = Fn1083(m, b+848)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	if ag == -1 {
		goto ak
	}
	if fP <= ag {
		goto j
	}
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = base.F64_convert_i32_u(bp)
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_s(ag)
	aT = 67
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aT
	aU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aU
	dK = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = dL
	Fn1086(m, b+896, b+832, b+816)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	fS = *(*int32)(unsafe.Add(a, uint32(b)+904))
	if fS != 0 {
		goto t
	}
	hI = *(*float64)(unsafe.Add(a, uint32(b)+896))
	dd = hI
al:
	if base.I32_trunc_sat_f64_u(dd) == 0 {
		goto s
	}
t:
	dO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dP
	goto b
s:
	dQ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = dR
	Fn1129(m, b+944, b+768)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(b)+952))
	if base.I32_wrap_i64(aY) == 7 {
		aZ = aY
		goto o
	}
	dS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = dT
	goto b
j:
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = aX
	dd = float64(0)
	goto al
ak:
	if base.I32_wrap_i64(aa) != 195 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = dc
	fT = *(*int32)(unsafe.Add(a, uint32(bo+base.I32_trunc_sat_f64_u(dc))))
	if fT != 6 {
		goto j
	}
	aV = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = aV
	dM = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = dN
	aW = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aV
	fU = Fn2594(m, b+800, b+784)
	a = m.M
	if fU != 0 {
		goto t
	}
	goto j
u:
	fC = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fD
	hV = *(*float64)(unsafe.Add(a, uint32(b)+912))
	g = base.I32_trunc_sat_f64_u(hV)
	c1 = c + g
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dl = *(*float64)(unsafe.Add(a, uint32(l3)))
	hq = int32(*(*uint16)(unsafe.Add(a, uint32(c1)+6)))
	if hq != 0 {
		goto am
	}
	c3 = c + c2 + C*20
	*(*uint8)(unsafe.Add(a, uint32(c3)+17)) = uint8(af)
	*(*float64)(unsafe.Add(a, uint32(c3)+8)) = dl
an:
	if uint32(base.I32_wrap_i64(af)) < 3 {
		goto f
	}
	if g == 0 {
		goto f
	}
	hr = 0
	c6 = *(*int32)(unsafe.Add(a, _consts[28]))
	if c6 == hr {
		goto f
	}
	c7 = int32(uint32(g) >> 4)
	if uint32(g) < uint32(c6) {
		goto ao
	}
	hs = *(*int32)(unsafe.Add(a, _consts[29]))
	c8 = int32(uint32(g) >> 5)
	c9 = hs + c8&134217472 + c8&224
	fE = *(*int64)(unsafe.Add(a, uint32(c9)))
	fF = *(*int64)(unsafe.Add(a, uint32(c9)+16))
	if fE&(int64(1)<<(uint(base.I64_extend_i32_u(c7))%64))&(fF^-1) == 0 {
		goto ap
	}
ao:
	ht = *(*int32)(unsafe.Add(a, _consts[30]))
	hu = 1
	*(*uint8)(unsafe.Add(a, uint32(ht+int32(uint32(g)>>9)))) = uint8(hu)
ap:
	hv = *(*int32)(unsafe.Add(a, _consts[6]))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(hv+c7))))
	if da == 7 {
		goto f
	}
	if da == 246 {
		goto f
	}
	hw = 7
	hx = *(*int32)(unsafe.Add(a, _consts[42]))
	aN = int32(uint32(g) >> 13)
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(hx+aN))))
	switch hy + -1 {
	case 0:
		goto aq
	case 1:
		goto ar
	default:
	}
f:
	fG = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fH
	goto b
g:
	bi = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bi
	fp = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fp
	c0 = base.I32_wrap_i64(bi)
	if c0 == 7 {
		goto v
	}
	if c0 != 33 {
		goto as
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fr
	Fn1245(m, b+1008, b+128)
	a = m.M
	hj = m.ExcPending
	if hj != 0 {
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if 1 < uint64(bj+-1) {
		goto at
	}
	dj = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	dk = float64(0)
	Z = base.F64_convert_i32_u(base.F64_gt(dj, dk) | base.F64_lt(dj, dk) ^ 1)
l:
	if base.F64_eq(Z, float64(0)) != 0 {
		goto w
	}
	fw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fx
	goto b
x:
	fc = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fd
	he = *(*int32)(unsafe.Add(a, _consts[7]))
	hS = *(*float64)(unsafe.Add(a, uint32(b)+912))
	cT = c + base.I32_trunc_sat_f64_u(hS)
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(cT)+6)))
	if aM != 0 {
		goto au
	}
	cU = cT + 12
av:
	hf = *(*int32)(unsafe.Add(a, uint32(cU)))
	if aM != 0 {
		goto aw
	}
	cV = 20
ax:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(c+hf+B*cV+16))))
	if cW&1 == 0 {
		goto ay
	}
	hT = *(*float64)(unsafe.Add(a, uint32(b)+912))
	cX = c + base.I32_trunc_sat_f64_u(hT)
	hg = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	hh = int32(*(*uint16)(unsafe.Add(a, uint32(cX)+6)))
	if hh != 0 {
		goto az
	}
	cY = B*20 + 8
aA:
	cZ = *(*int32)(unsafe.Add(a, uint32(c+cY+hg)+4))
	if cZ != 0 {
		goto aB
	}
	fe = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ff
	goto b
m:
	B = aL + -1
	goto x
Y:
	Fn2501(m, 42, 6328)
	a = m.M
	hd = m.ExcPending
	if hd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = eZ
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = e0
	g8 = *(*int32)(unsafe.Add(a, _consts[7]))
	hQ = *(*float64)(unsafe.Add(a, uint32(b)+912))
	cM = c + base.I32_trunc_sat_f64_u(hQ)
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(cM)+6)))
	if aK != 0 {
		goto aC
	}
	cN = cM + 12
aD:
	g9 = *(*int32)(unsafe.Add(a, uint32(cN)))
	A = Y + -1
	if aK != 0 {
		goto aE
	}
	cO = 20
aF:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(c+g9+A*cO+16))))
	if cP&1 == 0 {
		goto aG
	}
	hR = *(*float64)(unsafe.Add(a, uint32(b)+912))
	cQ = c + base.I32_trunc_sat_f64_u(hR)
	ha = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	hb = int32(*(*uint16)(unsafe.Add(a, uint32(cQ)+6)))
	if hb != 0 {
		goto aH
	}
	cR = A*20 + 8
aI:
	cS = *(*int32)(unsafe.Add(a, uint32(c+cR+ha)+4))
	if cS != 0 {
		goto aJ
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e2
	goto b
aK:
	Y = ar + 1
	goto k
y:
	if au != 0 {
		Y = au
		goto k
	}
	goto d
z:
	if base.F64_lt(p, float64(0)) != 0 {
		goto aL
	}
	b0 = 2147483647
aM:
	if base.F64_ne(p, p) != 0 {
		goto aN
	}
	b1 = b0
aO:
	au = b1
	goto y
Z:
	if base.I32_wrap_i64(d) != 5 {
		goto aP
	}
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if bP == 0 {
		goto d
	}
	ge = 0
	gf = *(*int32)(unsafe.Add(a, _consts[7]))
	gg = *(*int32)(unsafe.Add(a, uint32(c+gf+F*24)+8))
	ar = ge
	L = gg + c + 17
aQ:
	gh = *(*int32)(unsafe.Add(a, uint32(L+-5)))
	if gh != base.I32_trunc_sat_f64_u(f) {
		goto aR
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if gi&255 == 5 {
		goto aK
	}
aR:
	bQ = ar + 1
	if bP != bQ {
		ar = bQ
		L = L + 12
		goto aQ
	}
	goto d
h:
	if k == 0 {
		goto d
	}
	gd = *(*int32)(unsafe.Add(a, uint32(j)+12))
	p = base.F64_add(base.F64_div(base.F64_convert_i32_s(k-gd), float64(20)), float64(1))
	if base.F64_gt(p, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(p, float64(2.147483648e+09)) == 0 {
		goto z
	}
	au = base.I32_trunc_sat_f64_s(p)
	goto y
aa:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bx&8 != 0 {
		goto aS
	}
	if ah < 1 {
		goto d
	}
	t = s
aT:
	ai = c + t
	fZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if fZ != l4 {
		goto aU
	}
	by = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	if by == base.I32_trunc_sat_f64_u(f) {
		k = t
		goto h
	}
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(ai+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_s(by)
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a0
	dU = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dV
	f0 = Fn2594(m, b+624, b+608)
	a = m.M
	if f0 != 0 {
		k = t
		goto h
	}
aU:
	bz = t + 20
	if bz < br {
		t = bz
		goto aT
	}
	goto d
ab:
	bu = bs
	goto ac
aS:
	if bx&32 == 0 {
		goto aV
	}
	dW = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dX
	bA = b + 1008
	f1 = 0
	bB = *(*int32)(unsafe.Add(a, _consts[0]))
	hJ = *(*float64)(unsafe.Add(a, uint32(b+672)))
	H = bB + base.I32_trunc_sat_f64_u(hJ)
	f2 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	aj = bB + f2
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+19)))
	I = ak & 31
	bC = *(*int32)(unsafe.Add(a, uint32(H)))
	bD = int32(1) << (uint(ak) % 32)
	if bD < 16 {
		J = f1
		goto A
	}
	if 15 < uint32(I) {
		goto aW
	}
	D = base.F64_convert_i32_u(int32(5) << (uint(I) % 32))
aX:
	if base.F64_gt(D, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(D, float64(2.147483648e+09)) == 0 {
		goto B
	}
	J = base.I32_trunc_sat_f64_s(D)
A:
	al = int32(int64(aj) + int64(int32(20)<<(uint(ak)%32)))
	if J == 0 {
		goto aY
	}
	base.MemoryFill(m, al, int32(0), J)
aY:
	if bC < 1 {
		goto aZ
	}
	K = 0
a0:
	f4 = *(*int32)(unsafe.Add(a, uint32(aj+K*20)))
	bE = f4
a1:
	u = bE & int32(int64(int32(2)<<(uint(I)%32))+int64(int32(-1)))
	if bD < 32769 {
		goto a2
	}
	bF = 2
	bG = al + int32(uint32(u)>>(uint(bF)%32))*20 + u<<(uint(bF)%32)&12
	f5 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if f5 != 0 {
		goto C
	}
	bH = K + 1
	*(*int32)(unsafe.Add(a, uint32(bG))) = bH
	am = bH
a3:
	if am != bC {
		K = am
		goto a0
	}
aZ:
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(bA))) = a1
	*(*int64)(unsafe.Add(a, uint32(bA)+8)) = a1
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	f8 = f7 & 223
	*(*uint8)(unsafe.Add(a, uint32(H)+4)) = uint8(f8)
aV:
	bK = c + s
	an = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+19)))
	bL = int32(int64(bK) + int64(int32(20)<<(uint(an)%32)))
	bM = l4
a4:
	v = bM & int32(int64(int32(2)<<(uint(an)%32))+int64(int32(-1)))
	if int32(1)<<(uint(an)%32) < 32769 {
		goto a5
	}
	bN = 2
	f9 = *(*int32)(unsafe.Add(a, uint32(bL+int32(uint32(v)>>(uint(bN)%32))*20+v<<(uint(bN)%32)&12)))
	ao = f9
a6:
	if ao == 0 {
		goto d
	}
	ap = s + -20 + ao*20
	aq = c + ap
	gb = *(*int32)(unsafe.Add(a, uint32(aq)))
	if gb != l4 {
		goto a7
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if bO == base.I32_trunc_sat_f64_u(f) {
		k = ap
		goto h
	}
	a2 = int64(*(*uint8)(unsafe.Add(a, uint32(aq)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_s(bO)
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a2
	dY = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dZ
	gc = Fn2594(m, b+656, b+640)
	a = m.M
	if gc != 0 {
		k = ap
		goto h
	}
a7:
	bM = v + 1
	goto a4
B:
	f3 = Fn2490(m, D)
	a = m.M
	J = f3
	goto A
aW:
	D = base.F64_convert_i32_s(int32(10) << (uint(I) % 32))
	goto aX
a8:
	bJ = K + 1
	*(*uint16)(unsafe.Add(a, uint32(bI))) = uint16(bJ)
	am = bJ
	goto a3
C:
	bE = u + 1
	goto a1
a2:
	bI = al + u>>3*20 + u<<1&14
	f6 = int32(*(*uint16)(unsafe.Add(a, uint32(bI))))
	if f6 == 0 {
		goto a8
	}
	goto C
a5:
	ga = int32(*(*uint16)(unsafe.Add(a, uint32(bL+v>>3*20+v<<1&14))))
	ao = ga
	goto a6
aP:
	if F == 1 {
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, _consts[7]))
	bS = F * 24
	bT = bR + bS
	bU = c + bT
	N = int32(*(*uint16)(unsafe.Add(a, uint32(bU)+6)))
	if 11 < uint32(N) {
		goto a9
	}
	if N == 0 {
		goto d
	}
	gj = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	as = 0
	at = c + gj + 8
ba:
	gk = *(*int32)(unsafe.Add(a, uint32(at)))
	if gk == l4 {
		goto bb
	}
	bV = as + 1
	if N != bV {
		as = bV
		at = at + 12
		goto ba
	}
	goto d
D:
	gm = *(*int32)(unsafe.Add(a, uint32(c+bX+bS)+8))
	bY = c + gm + O*12
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if bZ == base.I32_trunc_sat_f64_u(f) {
		Y = O
		goto k
	}
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(bY+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_s(bZ)
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a3
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = d1
	gn = Fn2594(m, b+704, b+688)
	a = m.M
	if gn == 0 {
		goto d
	}
	Y = O
	goto k
bb:
	O = as + 1
	bX = bR
	goto D
a9:
	bW = Fn1585(m, bT, N, l4)
	a = m.M
	if bW == 0 {
		goto d
	}
	gl = *(*int32)(unsafe.Add(a, _consts[7]))
	O = bW
	bX = gl
	goto D
aL:
	b0 = -2147483648
	goto aM
aN:
	b1 = 0
	goto aO
af:
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = a6
	ea = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ea
	b4 = base.I32_wrap_i64(a6)
	if b4 == 7 {
		goto E
	}
	if b4 != 33 {
		goto bc
	}
	eb = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eb
	ec = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ec
	Fn1131(m, b+992, b+544)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	ed = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	hL = *(*float64)(unsafe.Add(a, uint32(b)+992))
	ab = ed
	df = hL
bd:
	if base.I32_wrap_i64(ab) == 0 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ab
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = df
be:
	eh = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = ei
	goto ah
p:
	hK = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	b3 = c + base.I32_trunc_sat_f64_u(hK)
	d7 = int64(*(*uint8)(unsafe.Add(a, uint32(b3)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d7
	gs = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_s(gs)
	goto q
ag:
	d5 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d6
	Fn1129(m, b+1008, b+496)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	gr = *(*int32)(unsafe.Add(a, uint32(b)+1016))
	if gr == 7 {
		goto p
	}
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = a5
	goto q
F:
	Fn1412(m, b+1008, i)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto a
	}
	goto be
E:
	hM = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	b5 = c + base.I32_trunc_sat_f64_u(hM)
	eg = int64(*(*uint8)(unsafe.Add(a, uint32(b5)+5)))
	gw = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	ab = eg
	df = base.F64_convert_i32_s(gw)
	goto bd
bc:
	ee = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ef
	Fn1129(m, b+1008, b+528)
	a = m.M
	gu = m.ExcPending
	if gu != 0 {
		goto a
	}
	gv = *(*int32)(unsafe.Add(a, uint32(b)+1016))
	if gv != 7 {
		goto F
	}
	goto E
r:
	l = base.I32_trunc_sat_f64_u(f)
	b7 = 2147483647
	if uint32(l) < uint32(b7) {
		goto bf
	}
	b8 = b7
bg:
	a8 = d & 4294967295
	a9 = a7
	aP = dh
bh:
	av = base.I32_trunc_sat_f64_u(aP)
	if av == 0 {
		goto c
	}
	n = c + av
	P = int32(*(*uint16)(unsafe.Add(a, uint32(n)+6)))
	if P != 0 {
		goto bi
	}
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = a9
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = aP
	gA = *(*int32)(unsafe.Add(a, uint32(n)))
	aw = gA * 20
	w = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b9 = aw + w
	if a8 != 5 {
		goto bj
	}
	if aw < 1 {
		goto c
	}
	Q = w
bk:
	ca = c + Q
	gB = *(*int32)(unsafe.Add(a, uint32(ca+4)))
	if gB != b8 {
		goto bl
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(ca+18))))
	if gC&255 == 5 {
		o = Q
		goto i
	}
bl:
	cb = Q + 20
	if cb < b9 {
		Q = cb
		goto bk
	}
c:
	be = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = be
	eF = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = eF
	cH = base.I32_wrap_i64(be)
	if cH == 7 {
		goto G
	}
	if cH != 33 {
		goto bm
	}
	eG = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eH
	Fn1131(m, b+992, b+240)
	a = m.M
	g2 = m.ExcPending
	if g2 != 0 {
		goto a
	}
H:
	eL = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = eL
	ac = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ac
	cJ = base.I32_wrap_i64(ac)
	if cJ == 7 {
		ae = ac
		goto I
	}
	if cJ != 33 {
		goto bn
	}
	eM = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eS
	eT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = eT
	Fn1132(m, b+1008, b+208, b+192, b+176, b+160)
	a = m.M
	g6 = m.ExcPending
	if g6 != 0 {
		goto a
	}
	eU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = eV
	goto b
aj:
	eu = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = eu
	ev = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ev
	Fn1129(m, b+928, b+416)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	ew = *(*int64)(unsafe.Add(a, uint32(b)+936))
	hN = *(*float64)(unsafe.Add(a, uint32(b)+928))
	a7 = ew
	dh = hN
	goto r
bf:
	b8 = l
	goto bg
J:
	if aJ != 0 {
		aL = aJ
		goto m
	}
	goto c
K:
	if base.F64_lt(q, float64(0)) != 0 {
		goto bo
	}
	cF = 2147483647
bp:
	if base.F64_ne(q, q) != 0 {
		goto bq
	}
	cG = cF
br:
	aJ = cG
	goto J
bi:
	if a8 != 5 {
		goto bs
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if cu == 0 {
		goto c
	}
	gS = 0
	gT = *(*int32)(unsafe.Add(a, _consts[7]))
	gU = *(*int32)(unsafe.Add(a, uint32(c+gT+P*24)+8))
	aG = gS
	V = c + 17 + gU
bt:
	gV = *(*int32)(unsafe.Add(a, uint32(V+-5)))
	if gV != l {
		goto bu
	}
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if gW&255 == 5 {
		B = aG
		goto x
	}
bu:
	cv = aG + 1
	if cu != cv {
		aG = cv
		V = V + 12
		goto bt
	}
	goto c
i:
	if o == 0 {
		goto c
	}
	gR = *(*int32)(unsafe.Add(a, uint32(n)+12))
	q = base.F64_add(base.F64_div(base.F64_convert_i32_s(o-gR), float64(20)), float64(1))
	if base.F64_gt(q, float64(-2.147483649e+09)) == 0 {
		goto K
	}
	if base.F64_lt(q, float64(2.147483648e+09)) == 0 {
		goto K
	}
	aJ = base.I32_trunc_sat_f64_s(q)
	goto J
bj:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if cc&8 != 0 {
		goto bv
	}
	if aw < 1 {
		goto c
	}
	x = w
bw:
	ax = c + x
	gD = *(*int32)(unsafe.Add(a, uint32(ax)))
	if gD != l4 {
		goto bx
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	if cd == l {
		o = x
		goto i
	}
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(ax+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_s(cd)
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = ba
	ex = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ex
	ey = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ey
	gE = Fn2594(m, b+320, b+304)
	a = m.M
	if gE != 0 {
		o = x
		goto i
	}
bx:
	ce = x + 20
	if ce < b9 {
		x = ce
		goto bw
	}
	goto c
bv:
	if cc&32 == 0 {
		goto by
	}
	ez = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(b)+984))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = eA
	cf = b + 1008
	gF = 0
	cg = *(*int32)(unsafe.Add(a, _consts[0]))
	hO = *(*float64)(unsafe.Add(a, uint32(b+368)))
	R = cg + base.I32_trunc_sat_f64_u(hO)
	gG = *(*int32)(unsafe.Add(a, uint32(R)+12))
	ay = cg + gG
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+19)))
	S = az & 31
	ch = *(*int32)(unsafe.Add(a, uint32(R)))
	ci = int32(1) << (uint(az) % 32)
	if ci < 16 {
		T = gF
		goto L
	}
	if 15 < uint32(S) {
		goto bz
	}
	E = base.F64_convert_i32_u(int32(5) << (uint(S) % 32))
bA:
	if base.F64_gt(E, float64(-2.147483649e+09)) == 0 {
		goto M
	}
	if base.F64_lt(E, float64(2.147483648e+09)) == 0 {
		goto M
	}
	T = base.I32_trunc_sat_f64_s(E)
L:
	aA = int32(int64(ay) + int64(int32(20)<<(uint(az)%32)))
	if T == 0 {
		goto bB
	}
	base.MemoryFill(m, aA, int32(0), T)
bB:
	if ch < 1 {
		goto bC
	}
	U = 0
bD:
	gI = *(*int32)(unsafe.Add(a, uint32(ay+U*20)))
	cj = gI
bE:
	y = cj & int32(int64(int32(2)<<(uint(S)%32))+int64(int32(-1)))
	if ci < 32769 {
		goto bF
	}
	ck = 2
	cl = aA + int32(uint32(y)>>(uint(ck)%32))*20 + y<<(uint(ck)%32)&12
	gJ = *(*int32)(unsafe.Add(a, uint32(cl)))
	if gJ != 0 {
		goto N
	}
	cm = U + 1
	*(*int32)(unsafe.Add(a, uint32(cl))) = cm
	aB = cm
bG:
	if aB != ch {
		U = aB
		goto bD
	}
bC:
	bb = 0
	*(*int64)(unsafe.Add(a, uint32(cf))) = bb
	*(*int64)(unsafe.Add(a, uint32(cf)+8)) = bb
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(R)+4)))
	gM = gL & 223
	*(*uint8)(unsafe.Add(a, uint32(R)+4)) = uint8(gM)
by:
	cp = c + w
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(cp)+19)))
	cq = int32(int64(cp) + int64(int32(20)<<(uint(aC)%32)))
	cr = l4
bH:
	z = cr & int32(int64(int32(2)<<(uint(aC)%32))+int64(int32(-1)))
	if int32(1)<<(uint(aC)%32) < 32769 {
		goto bI
	}
	cs = 2
	gN = *(*int32)(unsafe.Add(a, uint32(cq+int32(uint32(z)>>(uint(cs)%32))*20+z<<(uint(cs)%32)&12)))
	aD = gN
bJ:
	if aD == 0 {
		goto c
	}
	aE = w + -20 + aD*20
	aF = c + aE
	gP = *(*int32)(unsafe.Add(a, uint32(aF)))
	if gP != l4 {
		goto bK
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if ct == l {
		o = aE
		goto i
	}
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(aF)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_s(ct)
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bc
	eB = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eC
	gQ = Fn2594(m, b+352, b+336)
	a = m.M
	if gQ != 0 {
		o = aE
		goto i
	}
bK:
	cr = z + 1
	goto bH
M:
	gH = Fn2490(m, E)
	a = m.M
	T = gH
	goto L
bz:
	E = base.F64_convert_i32_s(int32(10) << (uint(S) % 32))
	goto bA
bL:
	co = U + 1
	*(*uint16)(unsafe.Add(a, uint32(cn))) = uint16(co)
	aB = co
	goto bG
N:
	cj = y + 1
	goto bE
bF:
	cn = aA + y>>3*20 + y<<1&14
	gK = int32(*(*uint16)(unsafe.Add(a, uint32(cn))))
	if gK == 0 {
		goto bL
	}
	goto N
bI:
	gO = int32(*(*uint16)(unsafe.Add(a, uint32(cq+z>>3*20+z<<1&14))))
	aD = gO
	goto bJ
bs:
	if P == 1 {
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, _consts[7]))
	cx = P * 24
	cy = cw + cx
	cz = c + cy
	W = int32(*(*uint16)(unsafe.Add(a, uint32(cz)+6)))
	if 11 < uint32(W) {
		goto bM
	}
	if W == 0 {
		goto c
	}
	gX = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	aH = 0
	aI = c + gX + 8
bN:
	gY = *(*int32)(unsafe.Add(a, uint32(aI)))
	if gY == l4 {
		goto bO
	}
	cA = aH + 1
	if W != cA {
		aH = cA
		aI = aI + 12
		goto bN
	}
	goto c
O:
	g0 = *(*int32)(unsafe.Add(a, uint32(c+cC+cx)+8))
	cD = c + g0 + X*12
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	if cE == l {
		aL = X
		goto m
	}
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(cD+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+1008)) = base.F64_convert_i32_s(cE)
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bd
	eD = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = eE
	g1 = Fn2594(m, b+400, b+384)
	a = m.M
	if g1 == 0 {
		goto c
	}
	aL = X
	goto m
bO:
	X = aH + 1
	cC = cw
	goto O
bM:
	cB = Fn1585(m, cy, W, l4)
	a = m.M
	if cB == 0 {
		goto c
	}
	gZ = *(*int32)(unsafe.Add(a, _consts[7]))
	X = cB
	cC = gZ
	goto O
bo:
	cF = -2147483648
	goto bp
bq:
	cG = 0
	goto br
G:
	hP = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	cI = c + base.I32_trunc_sat_f64_u(hP)
	eK = int64(*(*uint8)(unsafe.Add(a, uint32(cI)+5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = eK
	g5 = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_s(g5)
	goto H
bm:
	eI = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eJ
	Fn1129(m, b+1008, b+224)
	a = m.M
	g3 = m.ExcPending
	if g3 != 0 {
		goto a
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+1016))
	if g4 == 7 {
		goto G
	}
	bf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = bf
	goto H
I:
	di = *(*float64)(unsafe.Add(a, uint32(b)+928))
	cK = base.I32_trunc_sat_f64_u(di)
	if cK == av {
		goto g
	}
	cL = 0
	if base.B2i32(ae == 7)&base.B2i32(cK == cL) == cL {
		a9 = ae
		aP = di
		goto bh
	}
	goto g
bn:
	eW = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = eX
	Fn1129(m, b+1008, b+144)
	a = m.M
	g7 = m.ExcPending
	if g7 != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = ad
	eY = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = eY
	if ad == 0 {
		goto g
	}
	ae = ad
	goto I
aG:
	if cP&8 != 0 {
		C = A
		goto u
	}
	fa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fb
	goto b
aC:
	cN = c + g8 + aK*24 + 8
	goto aD
aE:
	cO = 12
	goto aF
aH:
	cR = A<<3 + A&-8 + 8
	goto aI
aJ:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(cS)
	bg = 6
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bg
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = e7
	Fn1682(m, b+1008, b+592, b+576, b+560)
	a = m.M
	hc = m.ExcPending
	if hc != 0 {
		goto a
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e9
	goto b
ay:
	if cW&8 != 0 {
		goto g
	}
	fn = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fo
	goto b
au:
	cU = c + he + aM*24 + 8
	goto av
aw:
	cV = 12
	goto ax
az:
	cY = B<<3 + B&-8 + 8
	goto aA
aB:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(cZ)
	bh = 6
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bh
	fg = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fk
	Fn1682(m, b+1008, b+288, b+272, b+256)
	a = m.M
	hi = m.ExcPending
	if hi != 0 {
		goto a
	}
	fl = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fm
	goto b
w:
	fy = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fB
	ho = Fn1514(m, b+80, b+64, l4, 14)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto a
	}
	C = ho
	goto u
v:
	hU = *(*float64)(unsafe.Add(a, uint32(b)+992))
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(hU))+4)))
	Z = base.F64_convert_i32_u(hn & 1)
	goto l
as:
	fu = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fv
	Fn1129(m, b+992, b+96)
	a = m.M
	hl = m.ExcPending
	if hl != 0 {
		goto a
	}
	hm = *(*int32)(unsafe.Add(a, uint32(b)+1000))
	if hm != 7 {
		goto w
	}
	goto v
at:
	if base.B2i32(bj == 0) != 0 {
		Z = base.F64_convert_i32_u(int32(1))
		goto l
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ft
	hk = Fn2487(m, b+112)
	a = m.M
	Z = base.F64_convert_i32_u(base.B2i32(hk == 0))
	goto l
am:
	c4 = c + c2
	c5 = C << 3
	*(*float64)(unsafe.Add(a, uint32(c4+c5+C&-8+8))) = dl
	*(*uint8)(unsafe.Add(a, uint32(c4+C+c5&-64))) = uint8(af)
	goto an
P:
	hF = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(hF+int32(uint32(g)>>4)))) = uint8(hw)
	goto f
ar:
	if g&8191 != 0 {
		goto f
	}
	goto P
aq:
	hz = 0
	hA = *(*int32)(unsafe.Add(a, _consts[43]))
	aO = hA + aN*12
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+2)))
	if hB&8 == hz {
		db = aN
		goto bP
	}
	hC = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	db = hC
bP:
	hD = int32(*(*uint16)(unsafe.Add(a, uint32(aO))))
	hE = base.I32_rem_u_s(g-db<<13, hD)
	if hE == 0 {
		goto P
	}
	goto f
	goto f
}
func Fn1649(m *base.Module) int32 {
	return 16998884
}
func Fn1661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var cy, oE, cz, fG, fH, fI, fJ, oF, cA, fK, fL, fM, fN, oG, cB, fO int64
	var fP, fQ, fR, oH, cC, fS, fT, fU, fV, oI, cD, fW, fX, fY, fZ, oJ int64
	var cE, f0, f1, f2, f3, oK, cF, f4, f5, f6, f7, oL, cG, f8, f9, ga int64
	var gb, oM, cH, gc, gd, ge, gf, oN, gg, oO, oP, bO, bP, oQ, oR, oS int64
	var cI, gh, gi, gj, gk, oT, cJ, gl, gm, gn, gp, oU, cK, gq, gr, gs int64
	var gt, cL, gu, oV, oW, cM, gv, gw, gx, gy, bQ, gz, gA, gB, oX, oY int64
	var cN, gC, gD, gE, gF, oZ, o0, o1, o2, cO, gG, gH, gI, gJ, o3, cP int64
	var gK, gL, gM, gN, o4, cQ, gO, gP, gQ, gR, gS, o5, cR, gT, gU, gV int64
	var gW, gX, bR, W, X, bS, Y, Z, o6, cS, gY, gZ, g0, g1, g2, aw int64
	var bT, g3, cT, o7, cU, cV, cW, o8, cX, cY, q, cZ, g4, r, g5, o9 int64
	var pa, bU, bV, pb, pc, g6, g7, pd, g8, pe, g9, ha, hb, pf, pg, hc int64
	var hd, ph, pi, pj, pk, pl, pm, he, hf, pn, hg, po, hh, hi, pp, pq int64
	var hj, hk, pr, ps, pt, pu, hl, hm, pv, hn, pw, ho, hp, px, py, hq int64
	var hr, pz, pA, pB, pC, hs, ht, pD, hu, pE, hv, hw, hx, pF, pG, hy int64
	var hz, pH, pI, pJ, pK, pL, pM, hA, hB, pN, hC, pO, hD, hE, hF, pP int64
	var pQ, hG, hH, pR, pS, pT, pU, hI, hJ, pV, hK, pW, hL, hM, pX, pY int64
	var pZ, p0, p1, p2, hN, hO, p3, hP, p4, hQ, hR, hS, p5, p6, hT, hU int64
	var p7, p8, p9, qa, hV, hW, qb, hX, qc, hY, hZ, qd, qe, qf, qg, qh int64
	var qi, qj, bW, h0, h1, c0, h2, qk, ql, h3, h4, qm, qn, h5, qo, qp int64
	var h6, h7, qq, qr, qs, qt, qu, qv, qw, qx, h8, qy, qz, h9, ia, qA int64
	var qB, qC, qD, qE, qF, qG, qH, ib, qI, qJ, ic, id, ie, qK, qL, qM int64
	var qN, qO, qP, ig, ih, qQ, ii, qR, ij, ik, qS, qT, qU, qV, bX, c1 int64
	var c2, il, s, im, qW, qX, bY, bZ, in, t, io, qY, qZ, b0, b1, q0 int64
	var q1, q2, q3, ip, iq, q4, q5, ir, q6, is, q7, q8, q9, ra, rb, rc int64
	var L, N, it, iu, iv, iw, ix, u, iy, rd, re, b2, b3, rf, rg, rh int64
	var ri, rj, rk, iz, v, iA, rl, rm, b4, b5, rn, ro, rp, rq, rr, rs int64
	var iB, w, iC, rt, ru, b6, b7, rv, rw, rx, ry, rz, rA, iD, x, iE int64
	var rB, rC, b8, b9, rD, rE, rF, rG, rH, rI, D, E, rJ, rK, rL, rM int64
	var rN, aa, F, i, c3, iF, iG, iH, iI, rO, iJ, iK, G, p, rP, rQ int64
	var rR, rS, rT, rU, ca, y, h, c4, iL, iM, iN, H, ab, O, c5, iO int64
	var iP, rV, c6, rW, c7, ax, ay, iQ, iR, rX, rY, iS, iT, rZ, r0, az int64
	var aA, r1, r2, r3, r4, P, e, f int64
	var r5, b, iU, iV, ac, z, iW, c8, r6, r7, iX, iY, c9, r8, r9, da int32
	var iZ, aB, db, dc, i0, i1, aC, dd, de, sa, sb, i2, i3, df, sc, sd int32
	var dg, i4, aD, dh, di, i5, i6, ad, c, i7, dj, se, sf, i8, i9, dk int32
	var sg, sh, dl, ja, aE, dm, dn, jb, jc, jd, do, si, sj, je, jf, dp int32
	var sk, sl, dq, jg, aF, dr, ds, jh, ji, jj, dt, sm, sn, jk, jl, du int32
	var so, sp, dv, jm, aG, dw, dx, jn, jo, jp, jq, dy, sq, sr, jr, js int32
	var dz, ss, st, dA, jt, aH, dB, dC, ju, jv, jw, dD, su, sv, jx, jy int32
	var dE, sw, sx, dF, jz, aI, dG, dH, jA, jB, jC, dI, sy, sz, jD, jE int32
	var dJ, sA, sB, dK, jF, aJ, dL, dM, jG, jH, jI, dN, sC, sD, jJ, jK int32
	var dO, sE, sF, dP, jL, aK, dQ, dR, jM, jN, jO, cb, jP, sG, sH, sI int32
	var aL, jQ, Q, jR, dS, sJ, sK, jS, jT, dT, sL, sM, dU, jU, aM, dV int32
	var dW, jV, jW, jX, dX, sN, sO, jY, jZ, dY, sP, sQ, dZ, j0, aN, d0 int32
	var d1, j1, j2, j3, d2, sR, sS, j4, j5, d3, sT, sU, d4, j6, aO, d5 int32
	var d6, j7, j8, j9, sV, cc, d7, sW, sX, ka, kb, d8, sY, sZ, d9, kc int32
	var aP, ea, eb, kd, ke, ae, s0, s1, s2, ec, s3, s4, kf, kg, ed, s5 int32
	var s6, ee, kh, aQ, ef, eg, ki, kj, kk, kl, km, cd, eh, s7, s8, ei int32
	var ej, kn, ko, kp, ek, s9, ta, el, kq, aR, em, en, kr, ks, kt, ku int32
	var aS, eo, tb, tc, kv, kw, ep, td, te, eq, kx, aT, er, es, ky, kz int32
	var et, kA, eu, ev, tf, tg, kB, kC, ew, th, ti, ex, kD, aU, ey, ez int32
	var kE, kF, eA, eB, tj, tk, kG, kH, eC, tl, tm, eD, kI, aV, eE, eF int32
	var kJ, kK, eG, kL, kM, kN, kO, kP, kQ, R, eH, ce, cf, cg, kR, kS int32
	var tn, kT, eI, aW, eJ, eK, af, ag, A, ah, I, kU, to, kV, kW, kX int32
	var eL, tp, kY, tq, ai, aj, ak, al, am, eM, tr, ts, kZ, k0, eN, tt int32
	var tu, eO, k1, aX, eP, eQ, k2, k3, S, eR, k4, eS, eT, k5, ch, ci int32
	var cj, tv, k6, k7, eU, eV, eW, eX, tw, eY, eZ, e0, e1, ck, e2, T int32
	var aY, k8, tx, aZ, k9, la, ty, a0, lb, lc, ld, le, lf, tz, a1, lg int32
	var lh, tA, a2, li, lj, lk, ll, lm, tB, a3, ln, lo, lp, lq, lr, ls int32
	var lt, lu, lv, lw, lx, ly, lz, e3, lA, lB, lC, lD, lE, lF, e4, J int32
	var lG, tC, a4, lH, lI, lJ, lK, lL, e5, tD, a5, lM, lN, tE, a6, lO int32
	var lP, lQ, lR, lS, e6, tF, a7, lT, lU, cl, tG, a8, lV, lW, lX, lY int32
	var cm, lZ, l4, tH, a9, l5, l6, l7, l8, l9, tI, ba, ma, mb, cn, tJ int32
	var bb, mc, md, me, mf, e7, e8, bc, mg, tK, e9, fa, mh, fb, tL, fc int32
	var co, fd, fe, cp, mi, mj, mk, ml, mm, cq, cr, ff, mn, fg, fh, fi int32
	var mo, mp, mq, bd, an, mr, ms, cs, fj, tM, B, mt, mu, ao, mv, ct int32
	var mw, mx, fk, my, mz, fl, mA, mB, mC, tN, tO, mD, mE, mF, d, mG int32
	var be, bf, ap, mH, fm, C, k, U, mI, fn, mJ, mK, mL, mM, mN, tP int32
	var V, fo, mO, cu, mP, fp, cv, mQ, mR, mS, mT, aq, bg, fq, mU, mV int32
	var tQ, cw, fr, mW, mX, tR, mY, mZ, m0, m1, m2, m3, tS, ar, bh, l int32
	var as, m4, tT, bi, m5, m6, m7, m8, fs, m9, ft, tU, bj, na, nb, tV int32
	var nc, bk, nd, ne, fu, nf, fv, tW, bl, ng, nh, tX, ni, bm, nj, nk int32
	var cx, nl, fw, tY, bn, nm, nn, tZ, no, bo, np, t0, bp, nq, nr, ns int32
	var nt, nu, bq, nv, nw, t1, K, nx, n, ny, nz, nA, nB, br, t2, bs int32
	var nC, nD, o, nE, nF, nG, nH, bt, t3, bu, nI, nJ, t4, nK, bv, nL int32
	var t5, nM, bw, nN, t6, nO, bx, nP, fx, nQ, t7, by, nR, nS, t8, nT int32
	var bz, nU, t9, bA, nV, nW, ua, nX, bB, nY, ub, bC, nZ, n0, uc, n1 int32
	var bD, n2, ud, bE, n3, n4, ue, n5, bF, n6, uf, n7, bG, n8, ug, n9 int32
	var bH, oa, ob, oc, od, oe, at, fy, uh, of, ui, og, bI, oh, uj, oi int32
	var bJ, oj, ok, ol, om, on, au, oo, op, oq, or, os, ot, av, bK, uk int32
	var fz, fA, j, ou, ul, g, ov, ow, ox, oy, bL, um, fB, fC, fD int32
	var fE, oz, oA, bM, fF, oB, oC, bN, oD float64
	_ = uh
	cy = 0
	r5 = m.G0
	b = r5 - 9088
	m.G0 = b
	switch l2 {
	case 0:
		ac = -149
		z = 24
		iW = 0
		goto i
	case 1:
		goto ar
	case 2:
		goto as
	default:
		e = cy
		f = cy
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	m.G0 = b + 9088
	return
i:
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r6 = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if c8 == r6 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = c8 + 1
	r7 = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	aC = r7
au:
	if uint32(aC+-9) < 5 {
		goto i
	}
	switch aC + -32 {
	case 0:
		goto i
	default:
	case 11, 13:
		goto av
	}
	ad = aC
	c = 1
G:
	i7 = ad & -33
	if i7 != 73 {
		goto aw
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	se = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dj == se {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dj + 1
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	jd = sf
ay:
	if jd&-33 != 78 {
		goto e
	}
	do = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	si = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if do == si {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = do + 1
	sj = int32(*(*uint8)(unsafe.Add(a, uint32(do))))
	jj = sj
aA:
	if jj&-33 != 70 {
		goto e
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sm = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dt == sm {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dt + 1
	sn = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	jp = sn
aC:
	jq = jp & -33
	if jq != 73 {
		jP = -3
		goto aD
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sq = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dy == sq {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dy + 1
	sr = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	jw = sr
aF:
	if jw&-33 == 78 {
		goto aG
	}
	cb = -4
p:
	if l3 == 0 {
		goto e
	}
	jP = cb
aD:
	oN = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if oN < 0 {
		goto j
	}
	sG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = sG + -1
	if l3 == 0 {
		goto j
	}
	if jq != 73 {
		goto j
	}
	sH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = sH + jP + 3
j:
	sI = m.G0
	aL = sI - 16
	m.G0 = aL
	jQ = base.I32_reinterpret_f32(base.F32_mul(base.F32_convert_i32_s(c), math.Float32frombits(uint32(0x7f800000))))
	Q = jQ & 2147483647
	if 2130706431 < uint32(Q+-8388608) {
		goto aH
	}
	bO = base.I64_extend_i32_u(Q)<<25 + 4575657221408423936
	bP = 0
q:
	*(*int64)(unsafe.Add(a, uint32(b))) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bO | base.I64_extend_i32_u(jQ&-2147483648)<<32
	m.G0 = aL + 16
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	oR = *(*int64)(unsafe.Add(a, uint32(b)))
	e = oR
	f = oQ
	goto a
H:
	ac = iU
	z = iV
	iW = 1
	goto i
as:
	iU = -16494
	iV = 113
	goto H
ar:
	iU = -1074
	iV = 53
	goto H
av:
	if aC == 45 {
		goto aI
	}
	dd = 1
aJ:
	de = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sa = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if de == sa {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = de + 1
	sb = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	ad = sb
	c = dd
	goto G
at:
	oE = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	iX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cz = oE + base.I64_extend_i32_s(iX-iY)
	fG = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if fG == 0 {
		goto aL
	}
	if fG <= cz {
		da = iX
		iZ = iY
		goto aM
	}
aL:
	c9 = Fn1656(m, l1)
	a = m.M
	if -1 < c9 {
		goto aN
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r9 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	da = r8
	iZ = r9
aM:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = da
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = cz + base.I64_extend_i32_s(iZ-da)
	i1 = -1
aO:
	aC = i1
	goto au
aN:
	fH = cz + 1
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	db = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fI = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if fI == 0 {
		dc = db
		goto I
	}
	fJ = fI - fH
	if base.I64_extend_i32_s(db-aB) <= fJ {
		dc = db
		goto I
	}
	dc = aB + base.I32_wrap_i64(fJ)
I:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dc
	i0 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = fH + base.I64_extend_i32_s(i0-aB)
	if uint32(i0) < uint32(aB) {
		goto aP
	}
	*(*uint8)(unsafe.Add(a, uint32(aB+-1))) = uint8(c9)
aP:
	i1 = c9
	goto aO
aI:
	dd = -1
	goto aJ
aK:
	oF = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	i2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i3 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cA = oF + base.I64_extend_i32_s(i2-i3)
	fK = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if fK == 0 {
		goto aQ
	}
	if fK <= cA {
		dg = i2
		i4 = i3
		goto aR
	}
aQ:
	df = Fn1656(m, l1)
	a = m.M
	if -1 < df {
		goto aS
	}
	sc = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sd = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	dg = sc
	i4 = sd
aR:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dg
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = cA + base.I64_extend_i32_s(i4-dg)
	i6 = -1
aT:
	ad = i6
	c = dd
	goto G
aS:
	fL = cA + 1
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fM = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if fM == 0 {
		di = dh
		goto J
	}
	fN = fM - fL
	if base.I64_extend_i32_s(dh-aD) <= fN {
		di = dh
		goto J
	}
	di = aD + base.I32_wrap_i64(fN)
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = di
	i5 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = fL + base.I64_extend_i32_s(i5-aD)
	if uint32(i5) < uint32(aD) {
		goto aU
	}
	*(*uint8)(unsafe.Add(a, uint32(aD+-1))) = uint8(df)
aU:
	i6 = df
	goto aT
r:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = P
	um = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	fB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = base.I64_extend_i32_s(um - fB)
	fC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if P == 0 {
		fD = fC
		goto K
	}
	if base.I64_extend_i32_s(fC-fB) <= P {
		fD = fC
		goto K
	}
	fD = fB + base.I32_wrap_i64(P)
K:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = fD
	e = P
	f = 0
	goto a
aV:
	if ad != 48 {
		goto aW
	}
	ec = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s3 = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if ec == s3 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ec + 1
	s4 = int32(*(*uint8)(unsafe.Add(a, uint32(ec))))
	kk = s4
aY:
	if kk&-33 != 88 {
		goto aZ
	}
	Fn1662(m, b+16, l1, z, ac, c, l3)
	a = m.M
	oZ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	o0 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	e = o0
	f = oZ
	goto a
e:
	gB = 0
	oX = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if oX < gB {
		goto a0
	}
	s2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = s2 + -1
a0:
	*(*int32)(unsafe.Add(a, _consts[44])) = 28
	P = gB
	goto r
aw:
	if i7 != 78 {
		goto aV
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sJ = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dS == sJ {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dS + 1
	sK = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	jX = sK
a2:
	if jX&-33 != 65 {
		goto e
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sN = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dX == sN {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dX + 1
	sO = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	j3 = sO
a4:
	if j3&-33 != 78 {
		goto e
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sR = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if d2 == sR {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = d2 + 1
	sS = int32(*(*uint8)(unsafe.Add(a, uint32(d2))))
	j9 = sS
a6:
	if j9 != 40 {
		goto a7
	}
	cc = 1
a8:
	d7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sW = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if d7 == sW {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = d7 + 1
	sX = int32(*(*uint8)(unsafe.Add(a, uint32(d7))))
	ae = sX
ba:
	if uint32(ae+-48) < 10 {
		goto s
	}
	if uint32(ae+-65) < 26 {
		goto s
	}
	if ae == 95 {
		goto s
	}
	if 26 <= uint32(ae+-97) {
		goto bb
	}
s:
	cc = cc + 1
	goto a8
ax:
	oG = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	i8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i9 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cB = oG + base.I64_extend_i32_s(i8-i9)
	fO = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if fO == 0 {
		goto bc
	}
	if fO <= cB {
		dl = i8
		ja = i9
		goto bd
	}
bc:
	dk = Fn1656(m, l1)
	a = m.M
	if -1 < dk {
		goto be
	}
	sg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sh = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	dl = sg
	ja = sh
bd:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dl
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = cB + base.I64_extend_i32_s(ja-dl)
	jc = -1
bf:
	jd = jc
	goto ay
be:
	fP = cB + 1
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fQ = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if fQ == 0 {
		dn = dm
		goto L
	}
	fR = fQ - fP
	if base.I64_extend_i32_s(dm-aE) <= fR {
		dn = dm
		goto L
	}
	dn = aE + base.I32_wrap_i64(fR)
L:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dn
	jb = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = fP + base.I64_extend_i32_s(jb-aE)
	if uint32(jb) < uint32(aE) {
		goto bg
	}
	*(*uint8)(unsafe.Add(a, uint32(aE+-1))) = uint8(dk)
bg:
	jc = dk
	goto bf
az:
	oH = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	je = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jf = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cC = oH + base.I64_extend_i32_s(je-jf)
	fS = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if fS == 0 {
		goto bh
	}
	if fS <= cC {
		dq = je
		jg = jf
		goto bi
	}
bh:
	dp = Fn1656(m, l1)
	a = m.M
	if -1 < dp {
		goto bj
	}
	sk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sl = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	dq = sk
	jg = sl
bi:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dq
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = cC + base.I64_extend_i32_s(jg-dq)
	ji = -1
bk:
	jj = ji
	goto aA
bj:
	fT = cC + 1
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fU = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if fU == 0 {
		ds = dr
		goto M
	}
	fV = fU - fT
	if base.I64_extend_i32_s(dr-aF) <= fV {
		ds = dr
		goto M
	}
	ds = aF + base.I32_wrap_i64(fV)
M:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = ds
	jh = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = fT + base.I64_extend_i32_s(jh-aF)
	if uint32(jh) < uint32(aF) {
		goto bl
	}
	*(*uint8)(unsafe.Add(a, uint32(aF+-1))) = uint8(dp)
bl:
	ji = dp
	goto bk
aB:
	oI = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	jk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jl = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cD = oI + base.I64_extend_i32_s(jk-jl)
	fW = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if fW == 0 {
		goto bm
	}
	if fW <= cD {
		dv = jk
		jm = jl
		goto bn
	}
bm:
	du = Fn1656(m, l1)
	a = m.M
	if -1 < du {
		goto bo
	}
	so = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sp = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	dv = so
	jm = sp
bn:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dv
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = cD + base.I64_extend_i32_s(jm-dv)
	jo = -1
bp:
	jp = jo
	goto aC
bo:
	fX = cD + 1
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fY = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if fY == 0 {
		dx = dw
		goto N
	}
	fZ = fY - fX
	if base.I64_extend_i32_s(dw-aG) <= fZ {
		dx = dw
		goto N
	}
	dx = aG + base.I32_wrap_i64(fZ)
N:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dx
	jn = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = fX + base.I64_extend_i32_s(jn-aG)
	if uint32(jn) < uint32(aG) {
		goto bq
	}
	*(*uint8)(unsafe.Add(a, uint32(aG+-1))) = uint8(du)
bq:
	jo = du
	goto bp
aE:
	oJ = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	jr = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	js = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cE = oJ + base.I64_extend_i32_s(jr-js)
	f0 = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if f0 == 0 {
		goto br
	}
	if f0 <= cE {
		dA = jr
		jt = js
		goto bs
	}
br:
	dz = Fn1656(m, l1)
	a = m.M
	if -1 < dz {
		goto bt
	}
	ss = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	st = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	dA = ss
	jt = st
bs:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dA
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = cE + base.I64_extend_i32_s(jt-dA)
	jv = -1
bu:
	jw = jv
	goto aF
bt:
	f1 = cE + 1
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f2 = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if f2 == 0 {
		dC = dB
		goto O
	}
	f3 = f2 - f1
	if base.I64_extend_i32_s(dB-aH) <= f3 {
		dC = dB
		goto O
	}
	dC = aH + base.I32_wrap_i64(f3)
O:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dC
	ju = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = f1 + base.I64_extend_i32_s(ju-aH)
	if uint32(ju) < uint32(aH) {
		goto bv
	}
	*(*uint8)(unsafe.Add(a, uint32(aH+-1))) = uint8(dz)
bv:
	jv = dz
	goto bu
aG:
	dD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	su = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dD == su {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dD + 1
	sv = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	jC = sv
bx:
	if jC&-33 == 73 {
		goto by
	}
	cb = -5
	goto p
bw:
	oK = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	jx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jy = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cF = oK + base.I64_extend_i32_s(jx-jy)
	f4 = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if f4 == 0 {
		goto bz
	}
	if f4 <= cF {
		dF = jx
		jz = jy
		goto bA
	}
bz:
	dE = Fn1656(m, l1)
	a = m.M
	if -1 < dE {
		goto bB
	}
	sw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sx = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	dF = sw
	jz = sx
bA:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dF
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = cF + base.I64_extend_i32_s(jz-dF)
	jB = -1
bC:
	jC = jB
	goto bx
bB:
	f5 = cF + 1
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f6 = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if f6 == 0 {
		dH = dG
		goto P
	}
	f7 = f6 - f5
	if base.I64_extend_i32_s(dG-aI) <= f7 {
		dH = dG
		goto P
	}
	dH = aI + base.I32_wrap_i64(f7)
P:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dH
	jA = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = f5 + base.I64_extend_i32_s(jA-aI)
	if uint32(jA) < uint32(aI) {
		goto bD
	}
	*(*uint8)(unsafe.Add(a, uint32(aI+-1))) = uint8(dE)
bD:
	jB = dE
	goto bC
by:
	dI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sy = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dI == sy {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dI + 1
	sz = int32(*(*uint8)(unsafe.Add(a, uint32(dI))))
	jI = sz
bF:
	if jI&-33 == 84 {
		goto bG
	}
	cb = -6
	goto p
bE:
	oL = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	jD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jE = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cG = oL + base.I64_extend_i32_s(jD-jE)
	f8 = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if f8 == 0 {
		goto bH
	}
	if f8 <= cG {
		dK = jD
		jF = jE
		goto bI
	}
bH:
	dJ = Fn1656(m, l1)
	a = m.M
	if -1 < dJ {
		goto bJ
	}
	sA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sB = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	dK = sA
	jF = sB
bI:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dK
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = cG + base.I64_extend_i32_s(jF-dK)
	jH = -1
bK:
	jI = jH
	goto bF
bJ:
	f9 = cG + 1
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ga = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if ga == 0 {
		dM = dL
		goto Q
	}
	gb = ga - f9
	if base.I64_extend_i32_s(dL-aJ) <= gb {
		dM = dL
		goto Q
	}
	dM = aJ + base.I32_wrap_i64(gb)
Q:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dM
	jG = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = f9 + base.I64_extend_i32_s(jG-aJ)
	if uint32(jG) < uint32(aJ) {
		goto bL
	}
	*(*uint8)(unsafe.Add(a, uint32(aJ+-1))) = uint8(dJ)
bL:
	jH = dJ
	goto bK
bG:
	dN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sC = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if dN == sC {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = dN + 1
	sD = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	jO = sD
bN:
	if jO&-33 == 89 {
		goto j
	}
	cb = -7
	goto p
bM:
	oM = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	jJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jK = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cH = oM + base.I64_extend_i32_s(jJ-jK)
	gc = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gc == 0 {
		goto bO
	}
	if gc <= cH {
		dP = jJ
		jL = jK
		goto bP
	}
bO:
	dO = Fn1656(m, l1)
	a = m.M
	if -1 < dO {
		goto bQ
	}
	sE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sF = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	dP = sE
	jL = sF
bP:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dP
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = cH + base.I64_extend_i32_s(jL-dP)
	jN = -1
bR:
	jO = jN
	goto bN
bQ:
	gd = cH + 1
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ge = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if ge == 0 {
		dR = dQ
		goto R
	}
	gf = ge - gd
	if base.I64_extend_i32_s(dQ-aK) <= gf {
		dR = dQ
		goto R
	}
	dR = aK + base.I32_wrap_i64(gf)
R:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dR
	jM = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = gd + base.I64_extend_i32_s(jM-aK)
	if uint32(jM) < uint32(aK) {
		goto bS
	}
	*(*uint8)(unsafe.Add(a, uint32(aK+-1))) = uint8(dO)
bS:
	jN = dO
	goto bR
aH:
	if !(uint32(Q) < 2139095040) {
		bO = base.I64_extend_i32_u(Q)<<25 | 9223090561878065152
		bP = 0
		goto q
	}
	if Q == 0 {
		gg = 0
		bO = gg
		bP = gg
		goto q
	}
	jR = (base.I32_clz(Q) + 56) & 63
	Fn2670(m, aL, base.I64_extend_i32_u(Q), 0, jR+89)
	a = m.M
	oO = *(*int64)(unsafe.Add(a, uint32(aL)+8))
	oP = *(*int64)(unsafe.Add(a, uint32(aL)))
	bO = oO ^ 281474976710656 | base.I64_extend_i32_u(16257-jR)<<48
	bP = oP
	goto q
a1:
	oS = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	jS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jT = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cI = oS + base.I64_extend_i32_s(jS-jT)
	gh = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gh == 0 {
		goto bT
	}
	if gh <= cI {
		dU = jS
		jU = jT
		goto bU
	}
bT:
	dT = Fn1656(m, l1)
	a = m.M
	if -1 < dT {
		goto bV
	}
	sL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sM = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	dU = sL
	jU = sM
bU:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dU
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = cI + base.I64_extend_i32_s(jU-dU)
	jW = -1
bW:
	jX = jW
	goto a2
bV:
	gi = cI + 1
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gj = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gj == 0 {
		dW = dV
		goto S
	}
	gk = gj - gi
	if base.I64_extend_i32_s(dV-aM) <= gk {
		dW = dV
		goto S
	}
	dW = aM + base.I32_wrap_i64(gk)
S:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dW
	jV = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = gi + base.I64_extend_i32_s(jV-aM)
	if uint32(jV) < uint32(aM) {
		goto bX
	}
	*(*uint8)(unsafe.Add(a, uint32(aM+-1))) = uint8(dT)
bX:
	jW = dT
	goto bW
a3:
	oT = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	jY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jZ = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cJ = oT + base.I64_extend_i32_s(jY-jZ)
	gl = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gl == 0 {
		goto bY
	}
	if gl <= cJ {
		dZ = jY
		j0 = jZ
		goto bZ
	}
bY:
	dY = Fn1656(m, l1)
	a = m.M
	if -1 < dY {
		goto b0
	}
	sP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sQ = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	dZ = sP
	j0 = sQ
bZ:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = dZ
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = cJ + base.I64_extend_i32_s(j0-dZ)
	j2 = -1
b1:
	j3 = j2
	goto a4
b0:
	gm = cJ + 1
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gn = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gn == 0 {
		d1 = d0
		goto T
	}
	gp = gn - gm
	if base.I64_extend_i32_s(d0-aN) <= gp {
		d1 = d0
		goto T
	}
	d1 = aN + base.I32_wrap_i64(gp)
T:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = d1
	j1 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = gm + base.I64_extend_i32_s(j1-aN)
	if uint32(j1) < uint32(aN) {
		goto b2
	}
	*(*uint8)(unsafe.Add(a, uint32(aN+-1))) = uint8(dY)
b2:
	j2 = dY
	goto b1
a5:
	oU = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	j4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j5 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cK = oU + base.I64_extend_i32_s(j4-j5)
	gq = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gq == 0 {
		goto b3
	}
	if gq <= cK {
		d4 = j4
		j6 = j5
		goto b4
	}
b3:
	d3 = Fn1656(m, l1)
	a = m.M
	if -1 < d3 {
		goto b5
	}
	sT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sU = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	d4 = sT
	j6 = sU
b4:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = d4
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = cK + base.I64_extend_i32_s(j6-d4)
	j8 = -1
b6:
	j9 = j8
	goto a6
b5:
	gr = cK + 1
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gs = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gs == 0 {
		d6 = d5
		goto U
	}
	gt = gs - gr
	if base.I64_extend_i32_s(d5-aO) <= gt {
		d6 = d5
		goto U
	}
	d6 = aO + base.I32_wrap_i64(gt)
U:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = d6
	j7 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = gr + base.I64_extend_i32_s(j7-aO)
	if uint32(j7) < uint32(aO) {
		goto b7
	}
	*(*uint8)(unsafe.Add(a, uint32(aO+-1))) = uint8(d3)
b7:
	j8 = d3
	goto b6
a7:
	cL = 0
	gu = 9223231299366420480
	oV = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if oV < cL {
		e = cL
		f = gu
		goto a
	}
	sV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = sV + -1
	e = cL
	f = gu
	goto a
bb:
	bQ = 9223231299366420480
	if ae == 41 {
		e = cy
		f = bQ
		goto a
	}
	gz = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gz < 0 {
		goto b8
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = s0 + -1
b8:
	if l3 == 0 {
		goto b9
	}
	if cc != 0 {
		goto ca
	}
	e = 0
	f = bQ
	goto a
a9:
	oW = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	ka = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	kb = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cM = oW + base.I64_extend_i32_s(ka-kb)
	gv = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gv == 0 {
		goto cb
	}
	if gv <= cM {
		d9 = ka
		kc = kb
		goto cc
	}
cb:
	d8 = Fn1656(m, l1)
	a = m.M
	if -1 < d8 {
		goto cd
	}
	sY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	sZ = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	d9 = sY
	kc = sZ
cc:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = d9
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = cM + base.I64_extend_i32_s(kc-d9)
	ke = -1
ce:
	ae = ke
	goto ba
cd:
	gw = cM + 1
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gx = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gx == 0 {
		eb = ea
		goto V
	}
	gy = gx - gw
	if base.I64_extend_i32_s(ea-aP) <= gy {
		eb = ea
		goto V
	}
	eb = aP + base.I32_wrap_i64(gy)
V:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = eb
	kd = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = gw + base.I64_extend_i32_s(kd-aP)
	if uint32(kd) < uint32(aP) {
		goto cf
	}
	*(*uint8)(unsafe.Add(a, uint32(aP+-1))) = uint8(d8)
cf:
	ke = d8
	goto ce
b9:
	*(*int32)(unsafe.Add(a, _consts[44])) = 28
	P = 0
	goto r
ca:
	gA = 0
	if !(gA <= gz) {
		e = 0
		f = bQ
		goto a
	}
	s1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = s1 - cc
	e = gA
	f = bQ
	goto a
t:
	kR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = kR
	kS = R + -48
	tn = base.B2i32(R == 46)
	if R == 46 {
		goto W
	}
	if uint32(kS) <= 9 {
		goto W
	}
	kT = 0
	eS = R
	g2 = bR
	aw = 0
	eT = ce
	k5 = cg
	ch = kR
	ci = kT
	cj = kT
cg:
	if k5 != 0 {
		goto ch
	}
	bT = aw
ci:
	if eT == 0 {
		goto X
	}
	if eS&-33 != 69 {
		goto X
	}
	g3 = Fn1663(m, l1, l3)
	a = m.M
	if g3 != int64(-9223372036854775807-1) {
		cU = g3
		goto Y
	}
	if l3 == 0 {
		goto Z
	}
	cT = 0
	o7 = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if o7 < cT {
		cU = cT
		goto Y
	}
	tv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = tv + -1
	cU = cT
Y:
	q = cU + bT
	cZ = aw
	ck = ch
	e2 = ci
	T = cj
cj:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+896))
	if aY != 0 {
		goto ck
	}
	k8 = b + 32
	tx = m.G0
	aZ = tx - 16
	m.G0 = aZ
	g4 = base.I64_reinterpret_f64(base.F64_copysign(float64(0), base.F64_convert_i32_s(c)))
	r = g4 & 9223372036854775807
	if 9214364837600034815 < uint64(r+-4503599627370496) {
		goto cl
	}
	bU = int64(uint64(r)>>4) + 4323455642275676160
	bV = r << 60
u:
	*(*int64)(unsafe.Add(a, uint32(k8))) = bV
	*(*int64)(unsafe.Add(a, uint32(k8)+8)) = bU | g4&int64(-9223372036854775807-1)
	m.G0 = aZ + 16
	pb = *(*int64)(unsafe.Add(a, uint32(b)+40))
	pc = *(*int64)(unsafe.Add(a, uint32(b)+32))
	e = pc
	f = pb
	goto a
aa:
	R = kM
	bR = 0
	eH = kN
	ce = kO
	cf = kP
	cg = kQ
	goto t
ab:
	ev = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	tf = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if ev == tf {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ev + 1
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(ev))))
	eA = tg
cn:
	if eA == 48 {
		goto co
	}
	kM = eA
	kN = et
	kO = kA
	kP = eu
	kQ = 1
	goto aa
ac:
	ku = eh - z
	aS = kt
ad:
	if aS == 48 {
		goto cp
	}
	if aS != 46 {
		goto cq
	}
	et = eh
	kA = 1
	eu = ku
	goto ab
cr:
	o2 = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	ko = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	kp = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cO = o2 + base.I64_extend_i32_s(ko-kp)
	gG = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gG == 0 {
		goto cs
	}
	if gG <= cO {
		el = ko
		kq = kp
		goto ct
	}
cs:
	ek = Fn1656(m, l1)
	a = m.M
	if -1 < ek {
		goto cu
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ta = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	el = s9
	kq = ta
ct:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = el
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = cO + base.I64_extend_i32_s(kq-el)
	ks = -1
cv:
	kt = ks
	goto ac
aW:
	ei = 0
	ej = ei - ac
	kn = ej - z
	if ad == 46 {
		et = ej
		kA = ei
		eu = kn
		goto ab
	}
	R = ad
	bR = 0
	eH = ej
	ce = ei
	cf = kn
	cg = 0
	goto t
aX:
	oY = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	kf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	kg = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cN = oY + base.I64_extend_i32_s(kf-kg)
	gC = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gC == 0 {
		goto cw
	}
	if gC <= cN {
		ee = kf
		kh = kg
		goto cx
	}
cw:
	ed = Fn1656(m, l1)
	a = m.M
	if -1 < ed {
		goto cy
	}
	s5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s6 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	ee = s5
	kh = s6
cx:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = ee
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = cN + base.I64_extend_i32_s(kh-ee)
	kj = -1
cz:
	kk = kj
	goto aY
cy:
	gD = cN + 1
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gE = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gE == 0 {
		eg = ef
		goto ae
	}
	gF = gE - gD
	if base.I64_extend_i32_s(ef-aQ) <= gF {
		eg = ef
		goto ae
	}
	eg = aQ + base.I32_wrap_i64(gF)
ae:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = eg
	ki = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = gD + base.I64_extend_i32_s(ki-aQ)
	if uint32(ki) < uint32(aQ) {
		goto cA
	}
	*(*uint8)(unsafe.Add(a, uint32(aQ+-1))) = uint8(ed)
cA:
	kj = ed
	goto cz
aZ:
	kl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o1 = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if o1 < 0 {
		cd = kl
		goto cB
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = km
	cd = km
cB:
	eh = 0 - ac
	s7 = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if cd == s7 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = cd + 1
	s8 = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	kt = s8
	goto ac
cu:
	gH = cO + 1
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	em = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gI = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gI == 0 {
		en = em
		goto af
	}
	gJ = gI - gH
	if base.I64_extend_i32_s(em-aR) <= gJ {
		en = em
		goto af
	}
	en = aR + base.I32_wrap_i64(gJ)
af:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = en
	kr = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = gH + base.I64_extend_i32_s(kr-aR)
	if uint32(kr) < uint32(aR) {
		goto cC
	}
	*(*uint8)(unsafe.Add(a, uint32(aR+-1))) = uint8(ek)
cC:
	ks = ek
	goto cv
cq:
	kM = aS
	kN = eh
	kO = 1
	kP = ku
	kQ = 0
	goto aa
cp:
	eo = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	tb = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if eo != tb {
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = eo + 1
		tc = int32(*(*uint8)(unsafe.Add(a, uint32(eo))))
		aS = tc
		goto ad
	}
	o3 = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	kv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	kw = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cP = o3 + base.I64_extend_i32_s(kv-kw)
	gK = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gK == 0 {
		goto cD
	}
	if gK <= cP {
		eq = kv
		kx = kw
		goto cE
	}
cD:
	ep = Fn1656(m, l1)
	a = m.M
	if -1 < ep {
		goto cF
	}
	td = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	te = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	eq = td
	kx = te
cE:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = eq
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = cP + base.I64_extend_i32_s(kx-eq)
	kz = -1
cG:
	aS = kz
	goto ad
cF:
	gL = cP + 1
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	er = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gM = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gM == 0 {
		es = er
		goto ag
	}
	gN = gM - gL
	if base.I64_extend_i32_s(er-aT) <= gN {
		es = er
		goto ag
	}
	es = aT + base.I32_wrap_i64(gN)
ag:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = es
	ky = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = gL + base.I64_extend_i32_s(ky-aT)
	if uint32(ky) < uint32(aT) {
		goto cH
	}
	*(*uint8)(unsafe.Add(a, uint32(aT+-1))) = uint8(ep)
cH:
	kz = ep
	goto cG
cm:
	o4 = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	kB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	kC = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cQ = o4 + base.I64_extend_i32_s(kB-kC)
	gO = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gO == 0 {
		goto cI
	}
	if gO <= cQ {
		ex = kB
		kD = kC
		goto cJ
	}
cI:
	ew = Fn1656(m, l1)
	a = m.M
	if -1 < ew {
		goto cK
	}
	th = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ti = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	ex = th
	kD = ti
cJ:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = ex
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = cQ + base.I64_extend_i32_s(kD-ex)
	kF = -1
cL:
	eA = kF
	goto cn
cK:
	gP = cQ + 1
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gQ = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gQ == 0 {
		ez = ey
		goto ah
	}
	gR = gQ - gP
	if base.I64_extend_i32_s(ey-aU) <= gR {
		ez = ey
		goto ah
	}
	ez = aU + base.I32_wrap_i64(gR)
ah:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = ez
	kE = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = gP + base.I64_extend_i32_s(kE-aU)
	if uint32(kE) < uint32(aU) {
		goto cM
	}
	*(*uint8)(unsafe.Add(a, uint32(aU+-1))) = uint8(ew)
cM:
	kF = ew
	goto cL
co:
	gS = 0
cN:
	eB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	tj = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if eB == tj {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = eB + 1
	tk = int32(*(*uint8)(unsafe.Add(a, uint32(eB))))
	eG = tk
cP:
	gX = gS + -1
	if eG == 48 {
		gS = gX
		goto cN
	}
	kL = 1
	R = eG
	bR = gX
	eH = et
	ce = kL
	cf = eu
	cg = kL
	goto t
cO:
	o5 = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	kG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	kH = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cR = o5 + base.I64_extend_i32_s(kG-kH)
	gT = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gT == 0 {
		goto cQ
	}
	if gT <= cR {
		eD = kG
		kI = kH
		goto cR
	}
cQ:
	eC = Fn1656(m, l1)
	a = m.M
	if -1 < eC {
		goto cS
	}
	tl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	tm = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	eD = tl
	kI = tm
cR:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = eD
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = cR + base.I64_extend_i32_s(kI-eD)
	kK = -1
cT:
	eG = kK
	goto cP
cS:
	gU = cR + 1
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gV = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gV == 0 {
		eF = eE
		goto ai
	}
	gW = gV - gU
	if base.I64_extend_i32_s(eE-aV) <= gW {
		eF = eE
		goto ai
	}
	eF = aV + base.I32_wrap_i64(gW)
ai:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = eF
	kJ = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = gU + base.I64_extend_i32_s(kJ-aV)
	if uint32(kJ) < uint32(aV) {
		goto cU
	}
	*(*uint8)(unsafe.Add(a, uint32(aV+-1))) = uint8(eC)
cU:
	kK = eC
	goto cT
Z:
	P = 0
	goto r
v:
	if eY == 0 {
		q = cX
		cZ = cY
		ck = eZ
		e2 = e0
		T = e1
		goto cj
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = 28
	goto Z
aj:
	o8 = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if o8 < 0 {
		cX = cV
		cY = cW
		eY = eU
		eZ = eV
		e0 = eW
		e1 = eX
		goto v
	}
	tw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = tw + -1
	cX = cV
	cY = cW
	eY = eU
	eZ = eV
	e0 = eW
	e1 = eX
	goto v
W:
	eI = 0
	aW = R
	W = bR
	X = 0
	eJ = tn
	eK = kS
	af = ce
	ag = cg
	A = eI
	ah = eI
	I = eI
ak:
	if eJ&1 == 0 {
		goto cV
	}
	if ag != 0 {
		goto cW
	}
	Y = X
	Z = X
	ai = af
	aj = 1
	ak = A
	al = ah
	am = I
w:
	eM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	tr = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if eM == tr {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = eM + 1
	ts = int32(*(*uint8)(unsafe.Add(a, uint32(eM))))
	S = ts
cY:
	eR = S + -48
	k4 = base.B2i32(S == 46)
	if S == 46 {
		aW = S
		W = Y
		X = Z
		eJ = k4
		eK = eR
		af = ai
		ag = aj
		A = ak
		ah = al
		I = am
		goto ak
	}
	if uint32(eR) < 10 {
		aW = S
		W = Y
		X = Z
		eJ = k4
		eK = eR
		af = ai
		ag = aj
		A = ak
		ah = al
		I = am
		goto ak
	}
	eS = S
	g2 = Y
	aw = Z
	eT = ai
	k5 = aj
	ch = ak
	ci = al
	cj = am
	goto cg
cV:
	bS = X + 1
	if 2044 < A {
		goto cZ
	}
	kU = b + 896 + A<<2
	if I == 0 {
		kV = eK
		goto c0
	}
	to = *(*int32)(unsafe.Add(a, uint32(kU)))
	kV = aW + to*10 + -48
c0:
	if aW == 48 {
		goto c1
	}
	kW = base.I32_wrap_i64(bS)
c2:
	*(*int32)(unsafe.Add(a, uint32(kU))) = kV
	kX = 1
	eL = I + kX
	tp = base.B2i32(eL == 9)
	if eL == 9 {
		goto c3
	}
	kY = eL
c4:
	Y = W
	Z = bS
	ai = kX
	aj = ag
	ak = A + tp
	al = kW
	am = kY
	goto w
cW:
	cV = W
	cW = X
	eU = base.B2i32(af == 0)
	eV = A
	eW = ah
	eX = I
	goto aj
cZ:
	if aW == 48 {
		Y = W
		Z = bS
		ai = af
		aj = ag
		ak = A
		al = ah
		am = I
		goto w
	}
	tq = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = tq | 1
	Y = W
	Z = bS
	ai = af
	aj = ag
	ak = A
	al = 18396
	am = I
	goto w
c1:
	kW = ah
	goto c2
c3:
	kY = 0
	goto c4
cX:
	o6 = *(*int64)(unsafe.Add(a, uint32(l1)+96))
	kZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k0 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cS = o6 + base.I64_extend_i32_s(kZ-k0)
	gY = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if gY == 0 {
		goto c5
	}
	if gY <= cS {
		eO = kZ
		k1 = k0
		goto c6
	}
c5:
	eN = Fn1656(m, l1)
	a = m.M
	if -1 < eN {
		goto c7
	}
	tt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	tu = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	eO = tt
	k1 = tu
c6:
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = eO
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = cS + base.I64_extend_i32_s(k1-eO)
	k3 = -1
c8:
	S = k3
	goto cY
c7:
	gZ = cS + 1
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g0 = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	if g0 == 0 {
		eQ = eP
		goto al
	}
	g1 = g0 - gZ
	if base.I64_extend_i32_s(eP-aX) <= g1 {
		eQ = eP
		goto al
	}
	eQ = aX + base.I32_wrap_i64(g1)
al:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = eQ
	k2 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+96)) = gZ + base.I64_extend_i32_s(k2-aX)
	if uint32(k2) < uint32(aX) {
		goto c9
	}
	*(*uint8)(unsafe.Add(a, uint32(aX+-1))) = uint8(eN)
c9:
	k3 = eN
	goto c8
ch:
	bT = g2
	goto ci
X:
	k6 = 0
	k7 = base.B2i32(eT == k6)
	if eS < k6 {
		cX = bT
		cY = aw
		eY = k7
		eZ = ch
		e0 = ci
		e1 = cj
		goto v
	}
	cV = bT
	cW = aw
	eU = k7
	eV = ch
	eW = ci
	eX = cj
	goto aj
ck:
	if 9 < cZ {
		goto x
	}
	if q != cZ {
		goto x
	}
	if iW|base.B2i32(int32(uint32(aY)>>(uint(z)%32)) == 0) != 1 {
		goto x
	}
	la = b + 80
	ty = m.G0
	a0 = ty - 16
	m.G0 = a0
	if c != 0 {
		goto da
	}
	g6 = 0
	g9 = g6
	ha = g6
db:
	*(*int64)(unsafe.Add(a, uint32(la))) = g9
	*(*int64)(unsafe.Add(a, uint32(la)+8)) = ha
	m.G0 = a0 + 16
	lf = b + 64
	tz = m.G0
	a1 = tz - 16
	m.G0 = a1
	if aY != 0 {
		goto dc
	}
	hb = 0
	hc = hb
	hd = hb
dd:
	*(*int64)(unsafe.Add(a, uint32(lf))) = hc
	*(*int64)(unsafe.Add(a, uint32(lf)+8)) = hd
	m.G0 = a1 + 16
	ph = *(*int64)(unsafe.Add(a, uint32(b)+80))
	pi = *(*int64)(unsafe.Add(a, uint32(b)+88))
	pj = *(*int64)(unsafe.Add(a, uint32(b)+64))
	pk = *(*int64)(unsafe.Add(a, uint32(b)+72))
	Fn2653(m, b+48, ph, pi, pj, pk)
	a = m.M
	pl = *(*int64)(unsafe.Add(a, uint32(b)+56))
	pm = *(*int64)(unsafe.Add(a, uint32(b)+48))
	e = pm
	f = pl
	goto a
cl:
	if !(uint64(r) < 9218868437227405312) {
		bU = int64(uint64(r)>>4) | 9223090561878065152
		bV = r << 60
		goto u
	}
	if base.B2i32(r == 0) != 0 {
		g5 = 0
		bU = g5
		bV = g5
		goto u
	}
	k9 = base.I32_wrap_i64(base.I64_clz(r))
	Fn2670(m, aZ, r, 0, k9+49)
	a = m.M
	o9 = *(*int64)(unsafe.Add(a, uint32(aZ)+8))
	pa = *(*int64)(unsafe.Add(a, uint32(aZ)))
	bU = base.I64_extend_i32_u(15361-(k9+117)&127)<<48 | (o9 ^ 281474976710656)
	bV = pa
	goto u
x:
	if q <= base.I64_extend_i32_u(int32(uint32(eH)>>1)) {
		goto de
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = 68
	lh = b + 128
	tA = m.G0
	a2 = tA - 16
	m.G0 = a2
	if c != 0 {
		goto df
	}
	he = 0
	hh = he
	hi = he
dg:
	*(*int64)(unsafe.Add(a, uint32(lh))) = hh
	*(*int64)(unsafe.Add(a, uint32(lh)+8)) = hi
	m.G0 = a2 + 16
	pp = *(*int64)(unsafe.Add(a, uint32(b)+128))
	pq = *(*int64)(unsafe.Add(a, uint32(b)+136))
	hj = -1
	hk = 9223090561878065151
	Fn2653(m, b+112, pp, pq, hj, hk)
	a = m.M
	pr = *(*int64)(unsafe.Add(a, uint32(b)+112))
	ps = *(*int64)(unsafe.Add(a, uint32(b)+120))
	Fn2653(m, b+96, pr, ps, hj, hk)
	a = m.M
	pt = *(*int64)(unsafe.Add(a, uint32(b)+104))
	pu = *(*int64)(unsafe.Add(a, uint32(b)+96))
	e = pu
	f = pt
	goto a
da:
	lb = 31
	lc = c >> (uint(lb) % 32)
	ld = c ^ lc - lc
	g7 = 0
	le = base.I32_clz(ld) ^ lb
	Fn2670(m, a0, base.I64_extend_i32_u(ld), g7, 112-le)
	a = m.M
	pd = *(*int64)(unsafe.Add(a, uint32(a0)+8))
	if c < 0 {
		goto dh
	}
	g8 = g7
di:
	pe = *(*int64)(unsafe.Add(a, uint32(a0)))
	g9 = pe
	ha = base.I64_extend_i32_u(le)<<48 + (pd ^ 281474976710656) + 4611404543450677248 | g8
	goto db
dh:
	g8 = int64(-9223372036854775807 - 1)
	goto di
dc:
	lg = base.I32_clz(aY) ^ 31
	Fn2670(m, a1, base.I64_extend_i32_u(aY), 0, 112-lg)
	a = m.M
	pf = *(*int64)(unsafe.Add(a, uint32(a1)+8))
	pg = *(*int64)(unsafe.Add(a, uint32(a1)))
	hc = pg
	hd = base.I64_extend_i32_u(lg)<<48 + (pf ^ 281474976710656) + 4611404543450677248
	goto dd
de:
	if base.I64_extend_i32_s(ac+-226) <= q {
		goto dj
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = 68
	lm = b + 176
	tB = m.G0
	a3 = tB - 16
	m.G0 = a3
	if c != 0 {
		goto dk
	}
	hl = 0
	ho = hl
	hp = hl
dl:
	*(*int64)(unsafe.Add(a, uint32(lm))) = ho
	*(*int64)(unsafe.Add(a, uint32(lm)+8)) = hp
	m.G0 = a3 + 16
	px = *(*int64)(unsafe.Add(a, uint32(b)+176))
	py = *(*int64)(unsafe.Add(a, uint32(b)+184))
	hq = 0
	hr = 281474976710656
	Fn2653(m, b+160, px, py, hq, hr)
	a = m.M
	pz = *(*int64)(unsafe.Add(a, uint32(b)+160))
	pA = *(*int64)(unsafe.Add(a, uint32(b)+168))
	Fn2653(m, b+144, pz, pA, hq, hr)
	a = m.M
	pB = *(*int64)(unsafe.Add(a, uint32(b)+152))
	pC = *(*int64)(unsafe.Add(a, uint32(b)+144))
	e = pC
	f = pB
	goto a
df:
	li = 31
	lj = c >> (uint(li) % 32)
	lk = c ^ lj - lj
	hf = 0
	ll = base.I32_clz(lk) ^ li
	Fn2670(m, a2, base.I64_extend_i32_u(lk), hf, 112-ll)
	a = m.M
	pn = *(*int64)(unsafe.Add(a, uint32(a2)+8))
	if c < 0 {
		goto dm
	}
	hg = hf
dn:
	po = *(*int64)(unsafe.Add(a, uint32(a2)))
	hh = po
	hi = base.I64_extend_i32_u(ll)<<48 + (pn ^ 281474976710656) + 4611404543450677248 | hg
	goto dg
dm:
	hg = int64(-9223372036854775807 - 1)
	goto dn
dj:
	if T == 0 {
		e4 = ck
		goto do
	}
	if 8 < T {
		goto dp
	}
	lr = b + 896 + ck<<2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	lt = (1 - T) & 7
	if lt != 0 {
		goto dq
	}
	e3 = ls
	lA = T
dr:
	if uint32(T+-2) < 7 {
		lF = e3
		goto ds
	}
	lB = e3
	lC = lA + -9
dt:
	lD = lB * 100000000
	lE = lC + 8
	if lE != 0 {
		lB = lD
		lC = lE
		goto dt
	}
	lF = lD
ds:
	*(*int32)(unsafe.Add(a, uint32(lr))) = lF
dp:
	e4 = ck + 1
do:
	J = base.I32_wrap_i64(q)
	if 9 <= e2 {
		goto k
	}
	if 17 < q {
		goto k
	}
	if J < e2 {
		goto k
	}
	if q != 9 {
		goto du
	}
	lG = b + 224
	tC = m.G0
	a4 = tC - 16
	m.G0 = a4
	if c != 0 {
		goto dv
	}
	hs = 0
	hv = hs
	hw = hs
dw:
	*(*int64)(unsafe.Add(a, uint32(lG))) = hv
	*(*int64)(unsafe.Add(a, uint32(lG)+8)) = hw
	m.G0 = a4 + 16
	lL = b + 208
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+896))
	tD = m.G0
	a5 = tD - 16
	m.G0 = a5
	if e5 != 0 {
		goto dx
	}
	hx = 0
	hy = hx
	hz = hx
dy:
	*(*int64)(unsafe.Add(a, uint32(lL))) = hy
	*(*int64)(unsafe.Add(a, uint32(lL)+8)) = hz
	m.G0 = a5 + 16
	pH = *(*int64)(unsafe.Add(a, uint32(b)+224))
	pI = *(*int64)(unsafe.Add(a, uint32(b)+232))
	pJ = *(*int64)(unsafe.Add(a, uint32(b)+208))
	pK = *(*int64)(unsafe.Add(a, uint32(b)+216))
	Fn2653(m, b+192, pH, pI, pJ, pK)
	a = m.M
	pL = *(*int64)(unsafe.Add(a, uint32(b)+200))
	pM = *(*int64)(unsafe.Add(a, uint32(b)+192))
	e = pM
	f = pL
	goto a
dk:
	ln = 31
	lo = c >> (uint(ln) % 32)
	lp = c ^ lo - lo
	hm = 0
	lq = base.I32_clz(lp) ^ ln
	Fn2670(m, a3, base.I64_extend_i32_u(lp), hm, 112-lq)
	a = m.M
	pv = *(*int64)(unsafe.Add(a, uint32(a3)+8))
	if c < 0 {
		goto dz
	}
	hn = hm
dA:
	pw = *(*int64)(unsafe.Add(a, uint32(a3)))
	ho = pw
	hp = base.I64_extend_i32_u(lq)<<48 + (pv ^ 281474976710656) + 4611404543450677248 | hn
	goto dl
dz:
	hn = int64(-9223372036854775807 - 1)
	goto dA
dq:
	lu = ls
	lv = T
	lw = lt
dB:
	lx = lv + 1
	ly = lu * 10
	lz = lw + -1
	if lz != 0 {
		lu = ly
		lv = lx
		lw = lz
		goto dB
	}
	e3 = ly
	lA = lx
	goto dr
k:
	e7 = e4<<2 + (b + 896) + 4
	e8 = e4 + 1
dC:
	bc = e8 + -1
	mg = e7 + -4
	tK = *(*int32)(unsafe.Add(a, uint32(e7+-8)))
	if tK == 0 {
		e7 = mg
		e8 = bc
		goto dC
	}
	e9 = base.I32_rem_s(J, int32(9))
	if e9 != 0 {
		goto dD
	}
	mo = J
	mp = 0
	mq = bc
dE:
	bd = mo
	an = mp
	mr = mq
	ms = 0
dF:
	cs = mr
	fj = ms
dG:
	if bd < 36 {
		goto dH
	}
	if bd != 36 {
		goto am
	}
	tM = *(*int32)(unsafe.Add(a, uint32(b+896+an<<2)))
	if 10384592 < uint32(tM) {
		goto am
	}
dH:
	B = cs
	mt = cs + 2047
	mu = 0
dI:
	ao = mt & 2047
	mv = b + 896 + ao<<2
	qj = int64(*(*uint32)(unsafe.Add(a, uint32(mv))))
	bW = qj<<29 + base.I64_extend_i32_u(mu)
	if 1000000001 <= uint64(bW) {
		goto dJ
	}
	c0 = bW
	ct = 0
dK:
	*(*uint32)(unsafe.Add(a, uint32(mv))) = uint32(c0)
	if c0 == 0 {
		goto dL
	}
	mw = B
dM:
	if ao == an {
		goto dN
	}
	mx = mw
dO:
	fk = (B + -1) & 2047
	if ao != fk {
		goto dP
	}
	my = mx
dQ:
	if ao != an {
		B = my
		mt = ao + -1
		mu = ct
		goto dI
	}
	mz = fj + -29
	if ct == 0 {
		cs = B
		fj = mz
		goto dG
	}
	fl = (an + -1) & 2047
	if fl == B {
		goto dR
	}
	mD = B
dS:
	*(*int32)(unsafe.Add(a, uint32(b+896+fl<<2))) = ct
	bd = bd + 9
	an = fl
	mr = mD
	ms = mz
	goto dF
du:
	if 8 < q {
		goto dT
	}
	lN = b + 304
	tE = m.G0
	a6 = tE - 16
	m.G0 = a6
	if c != 0 {
		goto dU
	}
	hA = 0
	hD = hA
	hE = hA
dV:
	*(*int64)(unsafe.Add(a, uint32(lN))) = hD
	*(*int64)(unsafe.Add(a, uint32(lN)+8)) = hE
	m.G0 = a6 + 16
	lS = b + 288
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+896))
	tF = m.G0
	a7 = tF - 16
	m.G0 = a7
	if e6 != 0 {
		goto dW
	}
	hF = 0
	hG = hF
	hH = hF
dX:
	*(*int64)(unsafe.Add(a, uint32(lS))) = hG
	*(*int64)(unsafe.Add(a, uint32(lS)+8)) = hH
	m.G0 = a7 + 16
	pR = *(*int64)(unsafe.Add(a, uint32(b)+304))
	pS = *(*int64)(unsafe.Add(a, uint32(b)+312))
	pT = *(*int64)(unsafe.Add(a, uint32(b)+288))
	pU = *(*int64)(unsafe.Add(a, uint32(b)+296))
	Fn2653(m, b+272, pR, pS, pT, pU)
	a = m.M
	lU = b + 256
	cl = *(*int32)(unsafe.Add(a, uint32((8-J)<<2)+uint32(_consts[46])))
	tG = m.G0
	a8 = tG - 16
	m.G0 = a8
	if cl != 0 {
		goto dY
	}
	hI = 0
	hL = hI
	hM = hI
dZ:
	*(*int64)(unsafe.Add(a, uint32(lU))) = hL
	*(*int64)(unsafe.Add(a, uint32(lU)+8)) = hM
	m.G0 = a8 + 16
	pX = *(*int64)(unsafe.Add(a, uint32(b)+272))
	pY = *(*int64)(unsafe.Add(a, uint32(b)+280))
	pZ = *(*int64)(unsafe.Add(a, uint32(b)+256))
	p0 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	Fn2652(m, b+240, pX, pY, pZ, p0)
	a = m.M
	p1 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	p2 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	e = p2
	f = p1
	goto a
dv:
	lH = 31
	lI = c >> (uint(lH) % 32)
	lJ = c ^ lI - lI
	ht = 0
	lK = base.I32_clz(lJ) ^ lH
	Fn2670(m, a4, base.I64_extend_i32_u(lJ), ht, 112-lK)
	a = m.M
	pD = *(*int64)(unsafe.Add(a, uint32(a4)+8))
	if c < 0 {
		goto d0
	}
	hu = ht
d1:
	pE = *(*int64)(unsafe.Add(a, uint32(a4)))
	hv = pE
	hw = base.I64_extend_i32_u(lK)<<48 + (pD ^ 281474976710656) + 4611404543450677248 | hu
	goto dw
d0:
	hu = int64(-9223372036854775807 - 1)
	goto d1
dx:
	lM = base.I32_clz(e5) ^ 31
	Fn2670(m, a5, base.I64_extend_i32_u(e5), 0, 112-lM)
	a = m.M
	pF = *(*int64)(unsafe.Add(a, uint32(a5)+8))
	pG = *(*int64)(unsafe.Add(a, uint32(a5)))
	hy = pG
	hz = base.I64_extend_i32_u(lM)<<48 + (pF ^ 281474976710656) + 4611404543450677248
	goto dy
dT:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+896))
	lZ = z + J*-3 + 27
	if 30 < lZ {
		goto d2
	}
	if int32(uint32(cm)>>(uint(lZ)%32)) != 0 {
		goto k
	}
d2:
	l4 = b + 384
	tH = m.G0
	a9 = tH - 16
	m.G0 = a9
	if c != 0 {
		goto d3
	}
	hN = 0
	hQ = hN
	hR = hN
d4:
	*(*int64)(unsafe.Add(a, uint32(l4))) = hQ
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = hR
	m.G0 = a9 + 16
	l9 = b + 368
	tI = m.G0
	ba = tI - 16
	m.G0 = ba
	if cm != 0 {
		goto d5
	}
	hS = 0
	hT = hS
	hU = hS
d6:
	*(*int64)(unsafe.Add(a, uint32(l9))) = hT
	*(*int64)(unsafe.Add(a, uint32(l9)+8)) = hU
	m.G0 = ba + 16
	p7 = *(*int64)(unsafe.Add(a, uint32(b)+384))
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	qa = *(*int64)(unsafe.Add(a, uint32(b)+376))
	Fn2653(m, b+352, p7, p8, p9, qa)
	a = m.M
	mb = b + 336
	cn = *(*int32)(unsafe.Add(a, uint32(J<<2)+uint32(_consts[47])))
	tJ = m.G0
	bb = tJ - 16
	m.G0 = bb
	if cn != 0 {
		goto d7
	}
	hV = 0
	hY = hV
	hZ = hV
d8:
	*(*int64)(unsafe.Add(a, uint32(mb))) = hY
	*(*int64)(unsafe.Add(a, uint32(mb)+8)) = hZ
	m.G0 = bb + 16
	qd = *(*int64)(unsafe.Add(a, uint32(b)+352))
	qe = *(*int64)(unsafe.Add(a, uint32(b)+360))
	qf = *(*int64)(unsafe.Add(a, uint32(b)+336))
	qg = *(*int64)(unsafe.Add(a, uint32(b)+344))
	Fn2653(m, b+320, qd, qe, qf, qg)
	a = m.M
	qh = *(*int64)(unsafe.Add(a, uint32(b)+328))
	qi = *(*int64)(unsafe.Add(a, uint32(b)+320))
	e = qi
	f = qh
	goto a
dU:
	lO = 31
	lP = c >> (uint(lO) % 32)
	lQ = c ^ lP - lP
	hB = 0
	lR = base.I32_clz(lQ) ^ lO
	Fn2670(m, a6, base.I64_extend_i32_u(lQ), hB, 112-lR)
	a = m.M
	pN = *(*int64)(unsafe.Add(a, uint32(a6)+8))
	if c < 0 {
		goto d9
	}
	hC = hB
ea:
	pO = *(*int64)(unsafe.Add(a, uint32(a6)))
	hD = pO
	hE = base.I64_extend_i32_u(lR)<<48 + (pN ^ 281474976710656) + 4611404543450677248 | hC
	goto dV
d9:
	hC = int64(-9223372036854775807 - 1)
	goto ea
dW:
	lT = base.I32_clz(e6) ^ 31
	Fn2670(m, a7, base.I64_extend_i32_u(e6), 0, 112-lT)
	a = m.M
	pP = *(*int64)(unsafe.Add(a, uint32(a7)+8))
	pQ = *(*int64)(unsafe.Add(a, uint32(a7)))
	hG = pQ
	hH = base.I64_extend_i32_u(lT)<<48 + (pP ^ 281474976710656) + 4611404543450677248
	goto dX
dY:
	lV = 31
	lW = cl >> (uint(lV) % 32)
	lX = cl ^ lW - lW
	hJ = 0
	lY = base.I32_clz(lX) ^ lV
	Fn2670(m, a8, base.I64_extend_i32_u(lX), hJ, 112-lY)
	a = m.M
	pV = *(*int64)(unsafe.Add(a, uint32(a8)+8))
	if cl < 0 {
		goto eb
	}
	hK = hJ
ec:
	pW = *(*int64)(unsafe.Add(a, uint32(a8)))
	hL = pW
	hM = base.I64_extend_i32_u(lY)<<48 + (pV ^ 281474976710656) + 4611404543450677248 | hK
	goto dZ
eb:
	hK = int64(-9223372036854775807 - 1)
	goto ec
d3:
	l5 = 31
	l6 = c >> (uint(l5) % 32)
	l7 = c ^ l6 - l6
	hO = 0
	l8 = base.I32_clz(l7) ^ l5
	Fn2670(m, a9, base.I64_extend_i32_u(l7), hO, 112-l8)
	a = m.M
	p3 = *(*int64)(unsafe.Add(a, uint32(a9)+8))
	if c < 0 {
		goto ed
	}
	hP = hO
ee:
	p4 = *(*int64)(unsafe.Add(a, uint32(a9)))
	hQ = p4
	hR = base.I64_extend_i32_u(l8)<<48 + (p3 ^ 281474976710656) + 4611404543450677248 | hP
	goto d4
ed:
	hP = int64(-9223372036854775807 - 1)
	goto ee
d5:
	ma = base.I32_clz(cm) ^ 31
	Fn2670(m, ba, base.I64_extend_i32_u(cm), 0, 112-ma)
	a = m.M
	p5 = *(*int64)(unsafe.Add(a, uint32(ba)+8))
	p6 = *(*int64)(unsafe.Add(a, uint32(ba)))
	hT = p6
	hU = base.I64_extend_i32_u(ma)<<48 + (p5 ^ 281474976710656) + 4611404543450677248
	goto d6
d7:
	mc = 31
	md = cn >> (uint(mc) % 32)
	me = cn ^ md - md
	hW = 0
	mf = base.I32_clz(me) ^ mc
	Fn2670(m, bb, base.I64_extend_i32_u(me), hW, 112-mf)
	a = m.M
	qb = *(*int64)(unsafe.Add(a, uint32(bb)+8))
	if cn < 0 {
		goto ef
	}
	hX = hW
eg:
	qc = *(*int64)(unsafe.Add(a, uint32(bb)))
	hY = qc
	hZ = base.I64_extend_i32_u(mf)<<48 + (qb ^ 281474976710656) + 4611404543450677248 | hX
	goto d8
ef:
	hX = int64(-9223372036854775807 - 1)
	goto eg
dD:
	if q < 0 {
		goto eh
	}
	fa = e9
ei:
	if bc != 0 {
		goto ej
	}
	mh = 0
	fg = J
	fh = mh
	fi = mh
an:
	mo = fg - fa + 9
	mp = fh
	mq = fi
	goto dE
eh:
	fa = e9 + 9
	goto ei
ej:
	fb = *(*int32)(unsafe.Add(a, uint32((8-fa)<<2)+uint32(_consts[46])))
	tL = base.I32_div_s(int32(1000000000), fb)
	fc = 0
	co = b + 896
	fd = fc
	fe = J
	cp = fc
	mi = fc
ek:
	mj = *(*int32)(unsafe.Add(a, uint32(co)))
	mk = base.I32_div_u_s(mj, fb)
	ml = mk + mi
	*(*int32)(unsafe.Add(a, uint32(co))) = ml
	mm = base.B2i32(fd == cp) & base.B2i32(ml == 0)
	if mm != 0 {
		goto el
	}
	cq = cp
em:
	if mm != 0 {
		goto en
	}
	cr = fe
eo:
	ff = (mj - mk*fb) * tL
	mn = fd + 1
	if bc != mn {
		co = co + 4
		fd = mn
		fe = cr
		cp = cq
		mi = ff
		goto ek
	}
	if ff == 0 {
		fg = cr
		fh = cq
		fi = bc
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(mg))) = ff
	fg = cr
	fh = cq
	fi = e8 + 0
	goto an
el:
	cq = (cp + 1) & 2047
	goto em
en:
	cr = fe + -9
	goto eo
ep:
	mE = bd
	mF = an
	d = cs
	mG = fj
eq:
	be = b + 896
	bf = 2047
	ap = 2
	mH = be + (d+-1)&bf<<(uint(ap)%32)
	fm = (d + 1) & bf
	C = mE
	k = mF
	U = mG
ao:
	mI = k & 2047
	if mI == d {
		goto er
	}
	fn = *(*int32)(unsafe.Add(a, uint32(b+896+mI<<2)))
	if uint32(fn) < 10384593 {
		goto d
	}
	if fn != 10384593 {
		goto b
	}
	mJ = (k + 1) & 2047
	if mJ == d {
		goto d
	}
	mK = *(*int32)(unsafe.Add(a, uint32(b+896+mJ<<2)))
	if uint32(mK) < 717069655 {
		goto d
	}
	if mK != 717069655 {
		goto b
	}
	mL = (k + 2) & 2047
	if mL == d {
		goto d
	}
	mM = *(*int32)(unsafe.Add(a, uint32(b+896+mL<<2)))
	if uint32(mM) < 257060992 {
		goto d
	}
	if mM != 257060992 {
		goto b
	}
	mN = (k + 3) & 2047
	if mN == d {
		goto d
	}
	tP = *(*int32)(unsafe.Add(a, uint32(b+896+mN<<2)))
	if 658440191 < uint32(tP) {
		goto b
	}
	if C != 36 {
		goto b
	}
	ar = 10384593
	bh = d
	l = k
	as = U
y:
	m4 = b + 880
	tT = m.G0
	bi = tT - 16
	m.G0 = bi
	if ar != 0 {
		goto es
	}
	h2 = 0
	h3 = h2
	h4 = h2
et:
	*(*int64)(unsafe.Add(a, uint32(m4))) = h3
	*(*int64)(unsafe.Add(a, uint32(m4)+8)) = h4
	m.G0 = bi + 16
	qm = *(*int64)(unsafe.Add(a, uint32(b)+888))
	qn = *(*int64)(unsafe.Add(a, uint32(b)+880))
	m6 = (l + 1) & 2047
	if m6 != bh {
		fs = bh
		goto eu
	}
	m7 = 2
	m8 = (l + m7) & 2047
	*(*int32)(unsafe.Add(a, uint32(b+896+m8<<(uint(m7)%32)+-4))) = 0
	fs = m8
eu:
	m9 = b + 864
	ft = *(*int32)(unsafe.Add(a, uint32(b+896+m6<<2)))
	tU = m.G0
	bj = tU - 16
	m.G0 = bj
	if ft != 0 {
		goto ev
	}
	h5 = 0
	h6 = h5
	h7 = h5
ew:
	*(*int64)(unsafe.Add(a, uint32(m9))) = h6
	*(*int64)(unsafe.Add(a, uint32(m9)+8)) = h7
	m.G0 = bj + 16
	Fn2653(m, b+848, qn, qm, 0, 4619810130798575616)
	a = m.M
	nb = b + 832
	qq = *(*int64)(unsafe.Add(a, uint32(b)+848))
	qr = *(*int64)(unsafe.Add(a, uint32(b)+856))
	qs = *(*int64)(unsafe.Add(a, uint32(b)+864))
	qt = *(*int64)(unsafe.Add(a, uint32(b)+872))
	tV = m.G0
	nc = 16
	bk = tV - nc
	m.G0 = bk
	Fn2655(m, bk, qq, qr, qs, qt)
	a = m.M
	qu = *(*int64)(unsafe.Add(a, uint32(bk)+8))
	qv = *(*int64)(unsafe.Add(a, uint32(bk)))
	*(*int64)(unsafe.Add(a, uint32(nb))) = qv
	*(*int64)(unsafe.Add(a, uint32(nb)+8)) = qu
	m.G0 = bk + nc
	qw = *(*int64)(unsafe.Add(a, uint32(b)+840))
	qx = *(*int64)(unsafe.Add(a, uint32(b)+832))
	nd = (l + 2) & 2047
	if nd != fs {
		fu = fs
		goto ex
	}
	ne = (l + 3) & 2047
	*(*int32)(unsafe.Add(a, uint32(b+896+ne<<2+-4))) = 0
	fu = ne
ex:
	nf = b + 816
	fv = *(*int32)(unsafe.Add(a, uint32(b+896+nd<<2)))
	tW = m.G0
	bl = tW - 16
	m.G0 = bl
	if fv != 0 {
		goto ey
	}
	h8 = 0
	h9 = h8
	ia = h8
ez:
	*(*int64)(unsafe.Add(a, uint32(nf))) = h9
	*(*int64)(unsafe.Add(a, uint32(nf)+8)) = ia
	m.G0 = bl + 16
	Fn2653(m, b+800, qx, qw, 0, 4619810130798575616)
	a = m.M
	nh = b + 784
	qA = *(*int64)(unsafe.Add(a, uint32(b)+800))
	qB = *(*int64)(unsafe.Add(a, uint32(b)+808))
	qC = *(*int64)(unsafe.Add(a, uint32(b)+816))
	qD = *(*int64)(unsafe.Add(a, uint32(b)+824))
	tX = m.G0
	ni = 16
	bm = tX - ni
	m.G0 = bm
	Fn2655(m, bm, qA, qB, qC, qD)
	a = m.M
	qE = *(*int64)(unsafe.Add(a, uint32(bm)+8))
	qF = *(*int64)(unsafe.Add(a, uint32(bm)))
	*(*int64)(unsafe.Add(a, uint32(nh))) = qF
	*(*int64)(unsafe.Add(a, uint32(nh)+8)) = qE
	m.G0 = bm + ni
	qG = *(*int64)(unsafe.Add(a, uint32(b)+792))
	qH = *(*int64)(unsafe.Add(a, uint32(b)+784))
	nj = (l + 3) & 2047
	if nj != fu {
		cx = fu
		goto eA
	}
	nk = (l + 4) & 2047
	*(*int32)(unsafe.Add(a, uint32(b+896+nk<<2+-4))) = 0
	cx = nk
eA:
	nl = b + 768
	fw = *(*int32)(unsafe.Add(a, uint32(b+896+nj<<2)))
	tY = m.G0
	bn = tY - 16
	m.G0 = bn
	if fw != 0 {
		goto eB
	}
	ib = 0
	ic = ib
	id = ib
eC:
	*(*int64)(unsafe.Add(a, uint32(nl))) = ic
	*(*int64)(unsafe.Add(a, uint32(nl)+8)) = id
	m.G0 = bn + 16
	ie = 0
	Fn2653(m, b+752, qH, qG, ie, 4619810130798575616)
	a = m.M
	nn = b + 736
	qK = *(*int64)(unsafe.Add(a, uint32(b)+752))
	qL = *(*int64)(unsafe.Add(a, uint32(b)+760))
	qM = *(*int64)(unsafe.Add(a, uint32(b)+768))
	qN = *(*int64)(unsafe.Add(a, uint32(b)+776))
	tZ = m.G0
	no = 16
	bo = tZ - no
	m.G0 = bo
	Fn2655(m, bo, qK, qL, qM, qN)
	a = m.M
	qO = *(*int64)(unsafe.Add(a, uint32(bo)+8))
	qP = *(*int64)(unsafe.Add(a, uint32(bo)))
	*(*int64)(unsafe.Add(a, uint32(nn))) = qP
	*(*int64)(unsafe.Add(a, uint32(nn)+8)) = qO
	m.G0 = bo + no
	np = b + 720
	t0 = m.G0
	bp = t0 - 16
	m.G0 = bp
	if c != 0 {
		goto eD
	}
	ig = 0
	ij = ig
	ik = ig
eE:
	*(*int64)(unsafe.Add(a, uint32(np))) = ij
	*(*int64)(unsafe.Add(a, uint32(np)+8)) = ik
	m.G0 = bp + 16
	qS = *(*int64)(unsafe.Add(a, uint32(b)+736))
	qT = *(*int64)(unsafe.Add(a, uint32(b)+744))
	qU = *(*int64)(unsafe.Add(a, uint32(b)+720))
	qV = *(*int64)(unsafe.Add(a, uint32(b)+728))
	Fn2653(m, b+704, qS, qT, qU, qV)
	a = m.M
	bX = *(*int64)(unsafe.Add(a, uint32(b)+712))
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	nu = as + 113
	bq = nu - ac
	nv = 0
	if nv < bq {
		goto eF
	}
	nw = nv
eG:
	t1 = base.B2i32(bq < z)
	if bq < z {
		goto eH
	}
	K = z
eI:
	if uint32(K) <= 112 {
		goto eJ
	}
	c2 = 0
	L = ie
	N = c2
	it = bX
	iu = c1
	iv = c2
	iw = c2
eK:
	nP = (l + 4) & 2047
	if nP == cx {
		G = L
		p = N
		goto eL
	}
	fx = *(*int32)(unsafe.Add(a, uint32(b+896+nP<<2)))
	if 499999999 < uint32(fx) {
		goto eM
	}
	if fx != 0 {
		goto eN
	}
	if (l+5)&2047 == cx {
		D = L
		E = N
		goto l
	}
eN:
	nQ = b + 512
	t7 = m.G0
	by = t7 - 16
	m.G0 = by
	ix = base.I64_reinterpret_f64(base.F64_mul(base.F64_convert_i32_s(c), float64(0.25)))
	u = ix & 9223372036854775807
	if 9214364837600034815 < uint64(u+-4503599627370496) {
		goto eO
	}
	b2 = int64(uint64(u)>>4) + 4323455642275676160
	b3 = u << 60
z:
	*(*int64)(unsafe.Add(a, uint32(nQ))) = b3
	*(*int64)(unsafe.Add(a, uint32(nQ)+8)) = b2 | ix&int64(-9223372036854775807-1)
	m.G0 = by + 16
	nS = b + 496
	rf = *(*int64)(unsafe.Add(a, uint32(b)+512))
	rg = *(*int64)(unsafe.Add(a, uint32(b)+520))
	t8 = m.G0
	nT = 16
	bz = t8 - nT
	m.G0 = bz
	Fn2655(m, bz, L, N, rf, rg)
	a = m.M
	rh = *(*int64)(unsafe.Add(a, uint32(bz)+8))
	ri = *(*int64)(unsafe.Add(a, uint32(bz)))
	*(*int64)(unsafe.Add(a, uint32(nS))) = ri
	*(*int64)(unsafe.Add(a, uint32(nS)+8)) = rh
	m.G0 = bz + nT
	rj = *(*int64)(unsafe.Add(a, uint32(b)+504))
	rk = *(*int64)(unsafe.Add(a, uint32(b)+496))
	D = rk
	E = rj
l:
	n6 = b + 480
	uf = m.G0
	n7 = 16
	bG = uf - n7
	m.G0 = bG
	Fn2647(m, bG, D, E, 0, 4611404543450677248)
	a = m.M
	rJ = *(*int64)(unsafe.Add(a, uint32(bG)+8))
	rK = *(*int64)(unsafe.Add(a, uint32(bG)))
	*(*int64)(unsafe.Add(a, uint32(n6))) = rK
	*(*int64)(unsafe.Add(a, uint32(n6)+8)) = rJ
	m.G0 = bG + n7
	n8 = b + 464
	ug = m.G0
	n9 = 16
	bH = ug - n9
	m.G0 = bH
	Fn2655(m, bH, D, E, 0, 4611404543450677248)
	a = m.M
	rL = *(*int64)(unsafe.Add(a, uint32(bH)+8))
	rM = *(*int64)(unsafe.Add(a, uint32(bH)))
	*(*int64)(unsafe.Add(a, uint32(n8))) = rM
	*(*int64)(unsafe.Add(a, uint32(n8)+8)) = rL
	m.G0 = bH + n9
	rN = *(*int64)(unsafe.Add(a, uint32(b)+472))
	aa = *(*int64)(unsafe.Add(a, uint32(b)+480))
	F = *(*int64)(unsafe.Add(a, uint32(b)+488))
	i = 0
	c3 = F & 9223372036854775807
	iF = 9223090561878065152
	if c3 == iF {
		goto eP
	}
	oa = base.B2i32(uint64(iF) < uint64(c3))
eQ:
	if oa != 0 {
		at = 16998400
		goto f
	}
	if base.B2i32(i|aa|(0|c3) == 0) == 0 {
		goto eR
	}
	at = 16998408
f:
	iG = *(*int64)(unsafe.Add(a, uint32(at)))
	if iG&4294967296 == 0 {
		goto eS
	}
	fy = base.I32_wrap_i64(iG)
eT:
	if fy != 0 {
		goto eU
	}
	iH = rN
eV:
	uh = base.B2i32(111 < uint32(K))
	if 111 < uint32(K) {
		goto eW
	}
	iI = iH
eX:
	rO = *(*int64)(unsafe.Add(a, uint32(b)+464))
	if fy != 0 {
		goto eY
	}
	iJ = rO
eZ:
	if 111 < uint32(K) {
		goto e0
	}
	iK = iJ
e1:
	G = iK
	p = iI
eL:
	of = b + 448
	ui = m.G0
	og = 16
	bI = ui - og
	m.G0 = bI
	Fn2655(m, bI, iu, it, G, p)
	a = m.M
	rP = *(*int64)(unsafe.Add(a, uint32(bI)+8))
	rQ = *(*int64)(unsafe.Add(a, uint32(bI)))
	*(*int64)(unsafe.Add(a, uint32(of))) = rQ
	*(*int64)(unsafe.Add(a, uint32(of)+8)) = rP
	m.G0 = bI + og
	oh = b + 432
	rR = *(*int64)(unsafe.Add(a, uint32(b)+448))
	rS = *(*int64)(unsafe.Add(a, uint32(b)+456))
	uj = m.G0
	oi = 16
	bJ = uj - oi
	m.G0 = bJ
	Fn2655(m, bJ, rR, rS, iv, iw^int64(-9223372036854775807-1))
	a = m.M
	rT = *(*int64)(unsafe.Add(a, uint32(bJ)+8))
	rU = *(*int64)(unsafe.Add(a, uint32(bJ)))
	*(*int64)(unsafe.Add(a, uint32(oh))) = rU
	*(*int64)(unsafe.Add(a, uint32(oh)+8)) = rT
	m.G0 = bJ + oi
	ca = *(*int64)(unsafe.Add(a, uint32(b)+440))
	y = *(*int64)(unsafe.Add(a, uint32(b)+432))
	if nu&2147483647 <= cf+-2 {
		ax = ca
		j = as
		ay = y
		goto ap
	}
	h = 0
	Fn2653(m, b+416, y, ca, h, 4611123068473966592)
	a = m.M
	c4 = p & 9223372036854775807
	iL = 9223090561878065152
	if c4 == iL {
		goto e2
	}
	oj = base.B2i32(uint64(iL) < uint64(c4))
e3:
	if oj != 0 {
		au = 16998400
		goto g
	}
	if base.B2i32(h|G|(0|c4) == 0) == 0 {
		goto e4
	}
	au = 16998408
g:
	iM = *(*int64)(unsafe.Add(a, uint32(au)))
	if iM&4294967296 == 0 {
		goto e5
	}
	oo = base.I32_wrap_i64(iM)
e6:
	iN = 9223372036854775807
	H = ca & iN
	ab = 0
	O = 4643211215818981376
	c5 = H & iN
	iO = 9223090561878065152
	if c5 == iO {
		goto e7
	}
	op = base.B2i32(uint64(iO) < uint64(c5))
e8:
	if op != 0 {
		av = 16998400
		goto h
	}
	if base.B2i32(ab|y|(4643211215818981376|c5) == 0) == 0 {
		goto e9
	}
	av = 16998408
h:
	iP = *(*int64)(unsafe.Add(a, uint32(av)))
	if iP&4294967296 == 0 {
		goto fa
	}
	bK = base.I32_wrap_i64(iP)
fb:
	rV = *(*int64)(unsafe.Add(a, uint32(b)+424))
	uk = base.B2i32(-1 < bK)
	if -1 < bK {
		goto fc
	}
	c6 = ca
fd:
	rW = *(*int64)(unsafe.Add(a, uint32(b)+416))
	if -1 < bK {
		goto fe
	}
	c7 = y
ff:
	fz = as + uk
	if cf < fz+110 {
		goto fg
	}
	fA = 0
	if t1&(base.B2i32(K != bq)|base.B2i32(bK < fA))&base.B2i32(oo != fA) == fA {
		ax = c6
		j = fz
		ay = c7
		goto ap
	}
fg:
	*(*int32)(unsafe.Add(a, _consts[44])) = 68
	ax = c6
	j = fz
	ay = c7
ap:
	ou = b + 400
	ul = m.G0
	g = ul - 80
	m.G0 = g
	if j < 16384 {
		goto fh
	}
	Fn2653(m, g+32, ay, ax, 0, 9222809086901354496)
	a = m.M
	iQ = *(*int64)(unsafe.Add(a, uint32(g)+40))
	iR = *(*int64)(unsafe.Add(a, uint32(g)+32))
	if 32767 <= uint32(j) {
		goto fi
	}
	az = iR
	aA = iQ
	bL = j + -16383
m:
	Fn2653(m, g, az, aA, 0, base.I64_extend_i32_u(bL+16383)<<48)
	a = m.M
	r1 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(ou)+8)) = r1
	r2 = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(ou))) = r2
	m.G0 = g + 80
	r3 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	r4 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	e = r4
	f = r3
	goto a
am:
	goto ep
dJ:
	h0 = 1000000000
	h1 = base.I64_div_u_s(bW, h0)
	c0 = bW - h1*h0
	ct = base.I32_wrap_i64(h1)
	goto dK
dL:
	mw = ao
	goto dM
dN:
	mx = B
	goto dO
dP:
	my = B
	goto dQ
dR:
	mA = b + 896
	mB = 2
	mC = mA + (B+2046)&2047<<(uint(mB)%32)
	tN = *(*int32)(unsafe.Add(a, uint32(mC)))
	tO = *(*int32)(unsafe.Add(a, uint32(mA+fk<<(uint(mB)%32))))
	*(*int32)(unsafe.Add(a, uint32(mC))) = tN | tO
	mD = fk
	goto dS
aq:
	m1 = b + 896
	m2 = (d + 1) & 2047
	m3 = 2
	*(*int32)(unsafe.Add(a, uint32(m1+m2<<(uint(m3)%32)+-4))) = 0
	tS = *(*int32)(unsafe.Add(a, uint32(m1+d<<(uint(m3)%32))))
	ar = tS
	bh = m2
	l = mZ
	as = m0
	goto y
fj:
	cw = V + U
fk:
	if uint32(d) < 2048 {
		goto fl
	}
	fr = *(*int32)(unsafe.Add(a, uint32(be+d&bf<<(uint(ap)%32))))
	if uint32(fr) < 10384593 {
		goto A
	}
	if fr != 10384593 {
		goto c
	}
	mW = *(*int32)(unsafe.Add(a, uint32(be+fm<<(uint(ap)%32))))
	if uint32(mW) < 717069655 {
		goto A
	}
	if mW != 717069655 {
		goto c
	}
	mX = *(*int32)(unsafe.Add(a, uint32(be+(d+ap)&bf<<(uint(ap)%32))))
	if uint32(mX) < 257060992 {
		goto A
	}
	if mX != 257060992 {
		goto c
	}
	tR = *(*int32)(unsafe.Add(a, uint32(be+(d+3)&bf<<(uint(ap)%32))))
	if 658440191 < uint32(tR) {
		goto c
	}
	if mV == 0 {
		goto c
	}
	mY = 10384593
fm:
	ar = mY
	bh = d
	l = d
	as = cw
	goto y
b:
	if 45 < C {
		goto fn
	}
	V = 1
fo:
	if k == d {
		goto fp
	}
	fo = V + U
	mO = -1
	cu = k
	mP = 0
	fp = C
	cv = k
fq:
	mQ = b + 896 + cu<<2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	mS = int32(uint32(mR)>>(uint(V)%32)) + mP
	*(*int32)(unsafe.Add(a, uint32(mQ))) = mS
	mT = base.B2i32(cu == cv) & base.B2i32(mS == 0)
	if mT != 0 {
		goto fr
	}
	aq = cv
fs:
	if mT != 0 {
		goto ft
	}
	bg = fp
fu:
	fq = mR & int32(int64(mO<<(uint(V)%32))^int64(mO)) * int32(base.Ui32(int32(1000000000))>>(uint(V)%32))
	mU = (cu + 1) & 2047
	if mU != d {
		cu = mU
		mP = fq
		fp = bg
		cv = aq
		goto fq
	}
	if fq != 0 {
		goto fv
	}
	C = bg
	k = aq
	U = fo
	goto ao
er:
	if C == 36 {
		mZ = k
		m0 = U
		goto aq
	}
	goto b
d:
	if C != 36 {
		goto b
	}
	ar = fn
	bh = d
	l = k
	as = U
	goto y
fn:
	V = 9
	goto fo
fv:
	if fm == aq {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(b+896+d<<2))) = fq
	mE = bg
	mF = aq
	d = fm
	mG = fo
	goto eq
fp:
	mV = base.B2i32(C == 36)
	goto fj
fr:
	aq = (cv + 1) & 2047
	goto fs
ft:
	bg = fp + -9
	goto fu
fw:
	tQ = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = tQ | 1
	C = bg
	k = aq
	U = fo
	goto ao
fx:
	mZ = d
	m0 = cw
	goto aq
c:
	cw = cw + V
	goto fk
fl:
	if C == 36 {
		goto fx
	}
	goto c
A:
	if mV == 0 {
		goto c
	}
	mY = fr
	goto fm
es:
	m5 = base.I32_clz(ar) ^ 31
	Fn2670(m, bi, base.I64_extend_i32_u(ar), 0, 112-m5)
	a = m.M
	qk = *(*int64)(unsafe.Add(a, uint32(bi)+8))
	ql = *(*int64)(unsafe.Add(a, uint32(bi)))
	h3 = ql
	h4 = base.I64_extend_i32_u(m5)<<48 + (qk ^ 281474976710656) + 4611404543450677248
	goto et
ev:
	na = base.I32_clz(ft) ^ 31
	Fn2670(m, bj, base.I64_extend_i32_u(ft), 0, 112-na)
	a = m.M
	qo = *(*int64)(unsafe.Add(a, uint32(bj)+8))
	qp = *(*int64)(unsafe.Add(a, uint32(bj)))
	h6 = qp
	h7 = base.I64_extend_i32_u(na)<<48 + (qo ^ 281474976710656) + 4611404543450677248
	goto ew
ey:
	ng = base.I32_clz(fv) ^ 31
	Fn2670(m, bl, base.I64_extend_i32_u(fv), 0, 112-ng)
	a = m.M
	qy = *(*int64)(unsafe.Add(a, uint32(bl)+8))
	qz = *(*int64)(unsafe.Add(a, uint32(bl)))
	h9 = qz
	ia = base.I64_extend_i32_u(ng)<<48 + (qy ^ 281474976710656) + 4611404543450677248
	goto ez
eB:
	nm = base.I32_clz(fw) ^ 31
	Fn2670(m, bn, base.I64_extend_i32_u(fw), 0, 112-nm)
	a = m.M
	qI = *(*int64)(unsafe.Add(a, uint32(bn)+8))
	qJ = *(*int64)(unsafe.Add(a, uint32(bn)))
	ic = qJ
	id = base.I64_extend_i32_u(nm)<<48 + (qI ^ 281474976710656) + 4611404543450677248
	goto eC
eD:
	nq = 31
	nr = c >> (uint(nq) % 32)
	ns = c ^ nr - nr
	ih = 0
	nt = base.I32_clz(ns) ^ nq
	Fn2670(m, bp, base.I64_extend_i32_u(ns), ih, 112-nt)
	a = m.M
	qQ = *(*int64)(unsafe.Add(a, uint32(bp)+8))
	if c < 0 {
		goto fy
	}
	ii = ih
fz:
	qR = *(*int64)(unsafe.Add(a, uint32(bp)))
	ij = qR
	ik = base.I64_extend_i32_u(nt)<<48 + (qQ ^ 281474976710656) + 4611404543450677248 | ii
	goto eE
fy:
	ii = int64(-9223372036854775807 - 1)
	goto fz
eJ:
	nx = b + 688
	fE = float64(1)
	n = 225 - K
	if n < 1024 {
		goto fA
	}
	oz = base.F64_mul(fE, float64(8.98846567431158e+307))
	if 2047 <= uint32(n) {
		goto fB
	}
	bM = oz
	br = n + -1023
n:
	t2 = m.G0
	bs = t2 - 16
	m.G0 = bs
	il = base.I64_reinterpret_f64(base.F64_mul(bM, base.F64_reinterpret_i64(base.I64_extend_i32_u(br+1023)<<52)))
	s = il & 9223372036854775807
	if 9214364837600034815 < uint64(s+-4503599627370496) {
		goto fC
	}
	bY = int64(uint64(s)>>4) + 4323455642275676160
	bZ = s << 60
B:
	*(*int64)(unsafe.Add(a, uint32(nx))) = bZ
	*(*int64)(unsafe.Add(a, uint32(nx)+8)) = bY | il&int64(-9223372036854775807-1)
	m.G0 = bs + 16
	nD = b + 672
	fF = float64(1)
	o = 113 - K
	if o < 1024 {
		goto fD
	}
	oB = base.F64_mul(fF, float64(8.98846567431158e+307))
	if 2047 <= uint32(o) {
		goto fE
	}
	bN = oB
	bt = o + -1023
o:
	t3 = m.G0
	bu = t3 - 16
	m.G0 = bu
	in = base.I64_reinterpret_f64(base.F64_mul(bN, base.F64_reinterpret_i64(base.I64_extend_i32_u(bt+1023)<<52)))
	t = in & 9223372036854775807
	if 9214364837600034815 < uint64(t+-4503599627370496) {
		goto fF
	}
	b0 = int64(uint64(t)>>4) + 4323455642275676160
	b1 = t << 60
C:
	*(*int64)(unsafe.Add(a, uint32(nD))) = b1
	*(*int64)(unsafe.Add(a, uint32(nD)+8)) = b0 | in&int64(-9223372036854775807-1)
	m.G0 = bu + 16
	nJ = b + 656
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	t4 = m.G0
	nK = 16
	bv = t4 - nK
	m.G0 = bv
	Fn2647(m, bv, c1, bX, q0, q1)
	a = m.M
	q2 = *(*int64)(unsafe.Add(a, uint32(bv)+8))
	q3 = *(*int64)(unsafe.Add(a, uint32(bv)))
	*(*int64)(unsafe.Add(a, uint32(nJ))) = q3
	*(*int64)(unsafe.Add(a, uint32(nJ)+8)) = q2
	m.G0 = bv + nK
	nL = b + 640
	ip = *(*int64)(unsafe.Add(a, uint32(b)+656))
	iq = *(*int64)(unsafe.Add(a, uint32(b)+664))
	t5 = m.G0
	nM = 16
	bw = t5 - nM
	m.G0 = bw
	Fn2655(m, bw, c1, bX, ip, iq^int64(-9223372036854775807-1))
	a = m.M
	q4 = *(*int64)(unsafe.Add(a, uint32(bw)+8))
	q5 = *(*int64)(unsafe.Add(a, uint32(bw)))
	*(*int64)(unsafe.Add(a, uint32(nL))) = q5
	*(*int64)(unsafe.Add(a, uint32(nL)+8)) = q4
	m.G0 = bw + nM
	nN = b + 624
	ir = *(*int64)(unsafe.Add(a, uint32(b)+688))
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	is = q6&9223372036854775807 | bX&int64(-9223372036854775807-1)
	q7 = *(*int64)(unsafe.Add(a, uint32(b)+640))
	q8 = *(*int64)(unsafe.Add(a, uint32(b)+648))
	t6 = m.G0
	nO = 16
	bx = t6 - nO
	m.G0 = bx
	Fn2655(m, bx, ir, is, q7, q8)
	a = m.M
	q9 = *(*int64)(unsafe.Add(a, uint32(bx)+8))
	ra = *(*int64)(unsafe.Add(a, uint32(bx)))
	*(*int64)(unsafe.Add(a, uint32(nN))) = ra
	*(*int64)(unsafe.Add(a, uint32(nN)+8)) = q9
	m.G0 = bx + nO
	rb = *(*int64)(unsafe.Add(a, uint32(b)+632))
	rc = *(*int64)(unsafe.Add(a, uint32(b)+624))
	L = ip
	N = iq
	it = rb
	iu = rc
	iv = ir
	iw = is
	goto eK
eF:
	nw = bq
	goto eG
eH:
	K = nw
	goto eI
fA:
	if -1023 < n {
		bM = fE
		br = n
		goto n
	}
	oA = base.F64_mul(fE, float64(2.004168360008973e-292))
	if uint32(n) <= 4294965304 {
		goto fG
	}
	bM = oA
	br = n + 969
	goto n
fB:
	ny = 3069
	if uint32(n) < uint32(ny) {
		goto fH
	}
	nz = ny
fI:
	bM = base.F64_mul(oz, float64(8.98846567431158e+307))
	br = nz + -2046
	goto n
fH:
	nz = n
	goto fI
fG:
	nA = -2960
	if uint32(nA) < uint32(n) {
		goto fJ
	}
	nB = nA
fK:
	bM = base.F64_mul(oA, float64(2.004168360008973e-292))
	br = nB + 1938
	goto n
fJ:
	nB = n
	goto fK
fC:
	if !(uint64(s) < 9218868437227405312) {
		bY = int64(uint64(s)>>4) | 9223090561878065152
		bZ = s << 60
		goto B
	}
	if base.B2i32(s == 0) != 0 {
		im = 0
		bY = im
		bZ = im
		goto B
	}
	nC = base.I32_wrap_i64(base.I64_clz(s))
	Fn2670(m, bs, s, 0, nC+49)
	a = m.M
	qW = *(*int64)(unsafe.Add(a, uint32(bs)+8))
	qX = *(*int64)(unsafe.Add(a, uint32(bs)))
	bY = base.I64_extend_i32_u(15361-(nC+117)&127)<<48 | (qW ^ 281474976710656)
	bZ = qX
	goto B
fD:
	if -1023 < o {
		bN = fF
		bt = o
		goto o
	}
	oC = base.F64_mul(fF, float64(2.004168360008973e-292))
	if uint32(o) <= 4294965304 {
		goto fL
	}
	bN = oC
	bt = o + 969
	goto o
fE:
	nE = 3069
	if uint32(o) < uint32(nE) {
		goto fM
	}
	nF = nE
fN:
	bN = base.F64_mul(oB, float64(8.98846567431158e+307))
	bt = nF + -2046
	goto o
fM:
	nF = o
	goto fN
fL:
	nG = -2960
	if uint32(nG) < uint32(o) {
		goto fO
	}
	nH = nG
fP:
	bN = base.F64_mul(oC, float64(2.004168360008973e-292))
	bt = nH + 1938
	goto o
fO:
	nH = o
	goto fP
fF:
	if !(uint64(t) < 9218868437227405312) {
		b0 = int64(uint64(t)>>4) | 9223090561878065152
		b1 = t << 60
		goto C
	}
	if base.B2i32(t == 0) != 0 {
		io = 0
		b0 = io
		b1 = io
		goto C
	}
	nI = base.I32_wrap_i64(base.I64_clz(t))
	Fn2670(m, bu, t, 0, nI+49)
	a = m.M
	qY = *(*int64)(unsafe.Add(a, uint32(bu)+8))
	qZ = *(*int64)(unsafe.Add(a, uint32(bu)))
	b0 = base.I64_extend_i32_u(15361-(nI+117)&127)<<48 | (qY ^ 281474976710656)
	b1 = qZ
	goto C
eM:
	if fx == 500000000 {
		goto fQ
	}
	nU = b + 608
	t9 = m.G0
	bA = t9 - 16
	m.G0 = bA
	iz = base.I64_reinterpret_f64(base.F64_mul(base.F64_convert_i32_s(c), float64(0.75)))
	v = iz & 9223372036854775807
	if 9214364837600034815 < uint64(v+-4503599627370496) {
		goto fR
	}
	b4 = int64(uint64(v)>>4) + 4323455642275676160
	b5 = v << 60
D:
	*(*int64)(unsafe.Add(a, uint32(nU))) = b5
	*(*int64)(unsafe.Add(a, uint32(nU)+8)) = b4 | iz&int64(-9223372036854775807-1)
	m.G0 = bA + 16
	nW = b + 592
	rn = *(*int64)(unsafe.Add(a, uint32(b)+608))
	ro = *(*int64)(unsafe.Add(a, uint32(b)+616))
	ua = m.G0
	nX = 16
	bB = ua - nX
	m.G0 = bB
	Fn2655(m, bB, L, N, rn, ro)
	a = m.M
	rp = *(*int64)(unsafe.Add(a, uint32(bB)+8))
	rq = *(*int64)(unsafe.Add(a, uint32(bB)))
	*(*int64)(unsafe.Add(a, uint32(nW))) = rq
	*(*int64)(unsafe.Add(a, uint32(nW)+8)) = rp
	m.G0 = bB + nX
	rr = *(*int64)(unsafe.Add(a, uint32(b)+600))
	rs = *(*int64)(unsafe.Add(a, uint32(b)+592))
	D = rs
	E = rr
	goto l
eO:
	if !(uint64(u) < 9218868437227405312) {
		b2 = int64(uint64(u)>>4) | 9223090561878065152
		b3 = u << 60
		goto z
	}
	if base.B2i32(u == 0) != 0 {
		iy = 0
		b2 = iy
		b3 = iy
		goto z
	}
	nR = base.I32_wrap_i64(base.I64_clz(u))
	Fn2670(m, by, u, 0, nR+49)
	a = m.M
	rd = *(*int64)(unsafe.Add(a, uint32(by)+8))
	re = *(*int64)(unsafe.Add(a, uint32(by)))
	b2 = base.I64_extend_i32_u(15361-(nR+117)&127)<<48 | (rd ^ 281474976710656)
	b3 = re
	goto z
fQ:
	oD = base.F64_convert_i32_s(c)
	if (l+5)&2047 != cx {
		goto fS
	}
	nY = b + 544
	ub = m.G0
	bC = ub - 16
	m.G0 = bC
	iB = base.I64_reinterpret_f64(base.F64_mul(oD, float64(0.5)))
	w = iB & 9223372036854775807
	if 9214364837600034815 < uint64(w+-4503599627370496) {
		goto fT
	}
	b6 = int64(uint64(w)>>4) + 4323455642275676160
	b7 = w << 60
E:
	*(*int64)(unsafe.Add(a, uint32(nY))) = b7
	*(*int64)(unsafe.Add(a, uint32(nY)+8)) = b6 | iB&int64(-9223372036854775807-1)
	m.G0 = bC + 16
	n0 = b + 528
	rv = *(*int64)(unsafe.Add(a, uint32(b)+544))
	rw = *(*int64)(unsafe.Add(a, uint32(b)+552))
	uc = m.G0
	n1 = 16
	bD = uc - n1
	m.G0 = bD
	Fn2655(m, bD, L, N, rv, rw)
	a = m.M
	rx = *(*int64)(unsafe.Add(a, uint32(bD)+8))
	ry = *(*int64)(unsafe.Add(a, uint32(bD)))
	*(*int64)(unsafe.Add(a, uint32(n0))) = ry
	*(*int64)(unsafe.Add(a, uint32(n0)+8)) = rx
	m.G0 = bD + n1
	rz = *(*int64)(unsafe.Add(a, uint32(b)+536))
	rA = *(*int64)(unsafe.Add(a, uint32(b)+528))
	D = rA
	E = rz
	goto l
fR:
	if !(uint64(v) < 9218868437227405312) {
		b4 = int64(uint64(v)>>4) | 9223090561878065152
		b5 = v << 60
		goto D
	}
	if base.B2i32(v == 0) != 0 {
		iA = 0
		b4 = iA
		b5 = iA
		goto D
	}
	nV = base.I32_wrap_i64(base.I64_clz(v))
	Fn2670(m, bA, v, 0, nV+49)
	a = m.M
	rl = *(*int64)(unsafe.Add(a, uint32(bA)+8))
	rm = *(*int64)(unsafe.Add(a, uint32(bA)))
	b4 = base.I64_extend_i32_u(15361-(nV+117)&127)<<48 | (rl ^ 281474976710656)
	b5 = rm
	goto D
fS:
	n2 = b + 576
	ud = m.G0
	bE = ud - 16
	m.G0 = bE
	iD = base.I64_reinterpret_f64(base.F64_mul(oD, float64(0.75)))
	x = iD & 9223372036854775807
	if 9214364837600034815 < uint64(x+-4503599627370496) {
		goto fU
	}
	b8 = int64(uint64(x)>>4) + 4323455642275676160
	b9 = x << 60
F:
	*(*int64)(unsafe.Add(a, uint32(n2))) = b9
	*(*int64)(unsafe.Add(a, uint32(n2)+8)) = b8 | iD&int64(-9223372036854775807-1)
	m.G0 = bE + 16
	n4 = b + 560
	rD = *(*int64)(unsafe.Add(a, uint32(b)+576))
	rE = *(*int64)(unsafe.Add(a, uint32(b)+584))
	ue = m.G0
	n5 = 16
	bF = ue - n5
	m.G0 = bF
	Fn2655(m, bF, L, N, rD, rE)
	a = m.M
	rF = *(*int64)(unsafe.Add(a, uint32(bF)+8))
	rG = *(*int64)(unsafe.Add(a, uint32(bF)))
	*(*int64)(unsafe.Add(a, uint32(n4))) = rG
	*(*int64)(unsafe.Add(a, uint32(n4)+8)) = rF
	m.G0 = bF + n5
	rH = *(*int64)(unsafe.Add(a, uint32(b)+568))
	rI = *(*int64)(unsafe.Add(a, uint32(b)+560))
	D = rI
	E = rH
	goto l
fT:
	if !(uint64(w) < 9218868437227405312) {
		b6 = int64(uint64(w)>>4) | 9223090561878065152
		b7 = w << 60
		goto E
	}
	if base.B2i32(w == 0) != 0 {
		iC = 0
		b6 = iC
		b7 = iC
		goto E
	}
	nZ = base.I32_wrap_i64(base.I64_clz(w))
	Fn2670(m, bC, w, 0, nZ+49)
	a = m.M
	rt = *(*int64)(unsafe.Add(a, uint32(bC)+8))
	ru = *(*int64)(unsafe.Add(a, uint32(bC)))
	b6 = base.I64_extend_i32_u(15361-(nZ+117)&127)<<48 | (rt ^ 281474976710656)
	b7 = ru
	goto E
fU:
	if !(uint64(x) < 9218868437227405312) {
		b8 = int64(uint64(x)>>4) | 9223090561878065152
		b9 = x << 60
		goto F
	}
	if base.B2i32(x == 0) != 0 {
		iE = 0
		b8 = iE
		b9 = iE
		goto F
	}
	n3 = base.I32_wrap_i64(base.I64_clz(x))
	Fn2670(m, bE, x, 0, n3+49)
	a = m.M
	rB = *(*int64)(unsafe.Add(a, uint32(bE)+8))
	rC = *(*int64)(unsafe.Add(a, uint32(bE)))
	b8 = base.I64_extend_i32_u(15361-(n3+117)&127)<<48 | (rB ^ 281474976710656)
	b9 = rC
	goto F
eP:
	oa = base.B2i32(aa != i)
	goto eQ
eR:
	if i&F < 0 {
		goto fV
	}
	if F == i {
		goto fW
	}
	ob = base.B2i32(F < i)
fX:
	if ob == 0 {
		goto fY
	}
	at = 16998416
	goto f
fZ:
	if aa^i|(F^i) == 0 {
		goto f0
	}
	oe = 16998424
f1:
	at = oe
	goto f
fY:
	if aa^i|(F^i) == 0 {
		goto f2
	}
	od = 16998424
f3:
	at = od
	goto f
fV:
	if F == i {
		goto f4
	}
	oc = base.B2i32(i < F)
f5:
	if oc == 0 {
		goto fZ
	}
	at = 16998416
	goto f
fW:
	ob = base.B2i32(uint64(aa) < uint64(i))
	goto fX
f4:
	oc = base.B2i32(uint64(i) < uint64(aa))
	goto f5
f2:
	od = 16998408
	goto f3
f0:
	oe = 16998408
	goto f1
eS:
	fy = 1
	goto eT
eU:
	iH = E
	goto eV
eW:
	iI = E
	goto eX
eY:
	iJ = D
	goto eZ
e0:
	iK = D
	goto e1
e2:
	oj = base.B2i32(G != h)
	goto e3
e4:
	if h&p < 0 {
		goto f6
	}
	if p == h {
		goto f7
	}
	ok = base.B2i32(p < h)
f8:
	if ok == 0 {
		goto f9
	}
	au = 16998416
	goto g
ga:
	if G^h|(p^h) == 0 {
		goto gb
	}
	on = 16998424
gc:
	au = on
	goto g
f9:
	if G^h|(p^h) == 0 {
		goto gd
	}
	om = 16998424
ge:
	au = om
	goto g
f6:
	if p == h {
		goto gf
	}
	ol = base.B2i32(h < p)
gg:
	if ol == 0 {
		goto ga
	}
	au = 16998416
	goto g
f7:
	ok = base.B2i32(uint64(G) < uint64(h))
	goto f8
gf:
	ol = base.B2i32(uint64(h) < uint64(G))
	goto gg
gd:
	om = 16998408
	goto ge
gb:
	on = 16998408
	goto gc
e5:
	oo = 1
	goto e6
e7:
	op = base.B2i32(y != ab)
	goto e8
e9:
	if O&H < 0 {
		goto gh
	}
	if H == O {
		goto gi
	}
	oq = base.B2i32(H < O)
gj:
	if oq == 0 {
		goto gk
	}
	av = 16998416
	goto h
gl:
	if y^ab|(H^O) == 0 {
		goto gm
	}
	ot = 16998424
gn:
	av = ot
	goto h
gk:
	if y^ab|(H^O) == 0 {
		goto gp
	}
	os = 16998424
gq:
	av = os
	goto h
gh:
	if H == O {
		goto gr
	}
	or = base.B2i32(O < H)
gs:
	if or == 0 {
		goto gl
	}
	av = 16998416
	goto h
gi:
	oq = base.B2i32(uint64(y) < uint64(ab))
	goto gj
gr:
	or = base.B2i32(uint64(ab) < uint64(y))
	goto gs
gp:
	os = 16998408
	goto gq
gm:
	ot = 16998408
	goto gn
fa:
	bK = -1
	goto fb
fc:
	c6 = rV
	goto fd
fe:
	c7 = rW
	goto ff
fh:
	if -16383 < j {
		az = ay
		aA = ax
		bL = j
		goto m
	}
	Fn2653(m, g+64, ay, ax, 0, 32088147345014784)
	a = m.M
	iS = *(*int64)(unsafe.Add(a, uint32(g)+72))
	iT = *(*int64)(unsafe.Add(a, uint32(g)+64))
	if uint32(j) <= 4294934644 {
		goto gt
	}
	az = iT
	aA = iS
	bL = j + 16269
	goto m
fi:
	Fn2653(m, g+16, iR, iQ, 0, 9222809086901354496)
	a = m.M
	ov = 49149
	if uint32(j) < uint32(ov) {
		goto gu
	}
	ow = ov
gv:
	rX = *(*int64)(unsafe.Add(a, uint32(g)+24))
	rY = *(*int64)(unsafe.Add(a, uint32(g)+16))
	az = rY
	aA = rX
	bL = ow + -32766
	goto m
gu:
	ow = j
	goto gv
gt:
	Fn2653(m, g+48, iT, iS, 0, 32088147345014784)
	a = m.M
	ox = -48920
	if uint32(ox) < uint32(j) {
		goto gw
	}
	oy = ox
gx:
	rZ = *(*int64)(unsafe.Add(a, uint32(g)+56))
	r0 = *(*int64)(unsafe.Add(a, uint32(g)+48))
	az = r0
	aA = rZ
	bL = oy + 32538
	goto m
gw:
	oy = j
	goto gx
}

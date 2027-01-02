package p95

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p94"
	"unsafe"
)

func Fn1104(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, cE, b, q, aM, Z, aN, aa, d, r, s, ab, aO, Q, ac, cF int32
	var aP, cG, aQ, cH, R, cI, cJ, D, cK, aR, cL, ad, cM, aS, cN, S int32
	var cO, cP, cQ, cR, cS, cT, cU, aT, aU, aV, cV, aW, aX, aY, cW, ae int32
	var af, cX, ag, ah, y, cY, aZ, ai, cZ, c0, c1, a0, c2, c3, aj, ak int32
	var c4, a1, a2, c5, c6, a3, al, am, E, a4, c7, c8, a5, c9, a6, da int32
	var a7, a8, n, o, p, a9, db, dc, ba, dd, de, df, an, bb, bc, dg int32
	var bd, be, bf, dh, ao, ap, di, dj, dk, dl, dm, dn, do, dp, dq, dr int32
	var ds, dt, du, dv, dw, dx, dy, u, aq, dz, dA, dB, dC, dD, dE, dF int32
	var dG, dH, ar, dI, dJ, bg, as, at, F, bh, dK, dL, bi, dM, bj, dN int32
	var bk, bl, h, i, f, j, bm, dO, dP, bn, dQ, dR, dS, dT, dU, dV int32
	var dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb int32
	var ec, ed, ee, ef, eg, bo, eh, ei, ej, au, bp, ek, el, em, bq, t int32
	var br, en, eo, ep, bs, bt, av, bu, bv, eq, aw, er, es, et, eu, ev int32
	var ew, ex, bw, G, ey, bx, ez, by, bz, eA, eB int32
	var bA, e, g, c, H, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, ax int64
	var eM, eN, I, ay, eO, eP, J, az, eQ, eR, bB, eS, eT, eU, eV, eW int64
	var eX, eY, bC, eZ, bD, T, e0, e1, e2, U, e3, e4, e5, e6, e7, e8 int64
	var e9, fa, fb, fc, fd, fe, bE, ff, fg, fh, fi, fj, fk, fl, v, bF int64
	var bG, fm, fn, fo, fp, bH, bI, fq, fr, fs, ft, fu, fv, z, bJ, bK int64
	var bL, bM, bN, aA, A, bO, bP, bQ, bR, bS, aB, K, fw, fx, fy, fz int64
	var fA, fB, fC, fD, bT, aC, aD, fE, fF, fG, fH, fI, fJ, bU, bV, fK int64
	var fL, L, fM, V, fN, fO, fP, fQ, fR, fS, fT, fU, bW, fV, fW, fX int64
	var fY, fZ, bX, bY, aE, bZ, f0, f1, f2, f3, f4, f5, f6, f7, aF, f8 int64
	var f9, ga, b0, b1, gb, gc, gd, ge, gf, gg, w, x, gh, gi, gj, gk int64
	var gl, gm, gn, gp, gq, gr, gs, gt, B, k, l, gu, gv, b2, gw, b3 int64
	var gx, gy, gz, gA, gB, W, gC, gD, gE, gF, gG, gH, b4, gI, gJ, gK int64
	var gL, gM, gN, b5, gO, gP, b6, b7, b8, b9, ca, gQ, gR, gS, cb, cc int64
	var gT, gU, gV, cd, ce, gW, gX, N, gY, X, gZ, g0, g1, g2, g3, g4 int64
	var g5, g6, cf, g7, g8, g9, ha, hb, cg, ch, aG, ci, hc, hd, he, hf int64
	var hg, hh, hi, hj, aH, hk, hl, hm, cj, ck, hn, ho, hp, hq, hr, hs int64
	var ht, hu, cl, cm, cn, hv, hw, hx, hy, hz, hA, hB, co, cp, hC, cq int64
	var hD, hE, hF, Y, hG, hH, hI, hJ, hK, hL, hM, hN, hO, cr, hP, hQ int64
	var hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6 int64
	var h7, h8, h9, ia, ib, ic, cs int64
	var ct, id, ie, ig, ih, ii, cu, cv, O, P, ij, ik, aI, aJ, cw, cx float64
	var il, im, in, io, ip, iq, ir, is, it, aK, aL, cy, cz, cA, cB, cC float64
	var cD, iu, iv, iw, ix, iy, iz, iA, iB, iC float64
	_, _, _, _, _, _, _, _, _, _, _, _ = cJ, c4, c6, c7, dj, dF, dH, dJ, dK, dW, d1, ew
	C = 0
	bA = 0
	cE = m.G0
	b = cE - 2432
	m.G0 = b
	q = l1 + 140
	aM = l1 + 48
	Z = l1 + 64
	aN = -1
	aa = C
	e = bA
	d = C
	g = bA
	r = C
	s = C
	ab = C
M:
	switch aN + -1 {
	case 0:
		n = aa
		o = r
		p = s
		a9 = ab
		goto k
	case 1:
		h = aa
		k = e
		i = d
		l = g
		f = r
		j = s
		bm = ab
		goto l
	default:
	}
	c = 0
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
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	if aO != 0 {
		goto N
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	if 1 <= ac {
		goto O
	}
	ax = -2251799813685248
P:
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = int64(uint64(ax)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1944)) = base.F64_convert_i32_u(base.I32_wrap_i64(ax))
	D = ac
m:
	eM = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = eM
	eN = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = eN
	if D < 2 {
		ay = -2251799813685248
		goto n
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	I = *(*int64)(unsafe.Add(a, uint32(l1+cK)+176))
	if 18444492273895866367 < uint64(I) {
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = I
	ad = D
o:
	eO = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = eO
	eP = *(*int64)(unsafe.Add(a, uint32(b)+1928))
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = eP
	if ad < 3 {
		az = -2251799813685248
		goto p
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	J = *(*int64)(unsafe.Add(a, uint32(l1+cM)+184))
	if 18444492273895866367 < uint64(J) {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = J
q:
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = eQ
	eR = *(*int64)(unsafe.Add(a, uint32(b)+1912))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = 37
	ct = base.F64_convert_i32_u(Q)
	*(*float64)(unsafe.Add(a, uint32(b)+2312)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = q
	cN = *(*int32)(unsafe.Add(a, _consts[0]))
	S = cN + Q
	bB = int64(*(*uint8)(unsafe.Add(a, uint32(S)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = bB
	id = *(*float64)(unsafe.Add(a, uint32(S)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+2296)) = id
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = bB
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = eS
	Fn10157(m, b+2280, b+1128, 6328, 4466400)
	a = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	eT = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = eT
	eU = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = eU
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = q
	eV = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = eW
	Fn10157(m, b+2248, b+1112, 518488, 4466472)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = 37
	eX = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = eY
	*(*float64)(unsafe.Add(a, uint32(b)+2216)) = ct
	bC = int64(*(*uint8)(unsafe.Add(a, uint32(S)+48)))
	ie = *(*float64)(unsafe.Add(a, uint32(S)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+2200)) = ie
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = bC
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = eZ
	Fn10157(m, b+1896, b+1096, 6328, 4466544)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = bD
	ig = *(*float64)(unsafe.Add(a, uint32(b)+1896))
	*(*float64)(unsafe.Add(a, uint32(b)+2184)) = ig
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bD
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = T
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = e2
	Fn9870(m, b+2168, b+1080, b+1064, b+1048)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = q
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = e4
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = U
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+2360))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fc
	Fn9924(m, b+1864, b+1032, b+1016, b+1000, b+984, b+968, b+952)
	a = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = q
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fe
	Fn9115(m, b+2152, b+936)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bE
	cU = *(*int32)(unsafe.Add(a, uint32(q)))
	if cU != 1 {
		ag = Q
		ah = 0
		y = s
		goto S
	}
	aT = Q
T:
	aU = s
U:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = aV
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if cV == aV {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	ff = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if ff == 38 {
		goto W
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 1
X:
	ae = Z
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = q
	fg = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = fh
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	cX = *(*int32)(unsafe.Add(a, uint32(q)))
	if cX == 1 {
		aU = af
		goto U
	}
	ag = aT
	ah = af
	y = af
S:
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = q
	fi = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = fl
	Fn9150(m, b+2120, b+920, b+904, ah)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	ii = *(*float64)(unsafe.Add(a, uint32(b)+2152))
	ai = aZ + base.I32_trunc_sat_f64_u(ii)
	cZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if uint32(cZ) < 3 {
		goto c
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if uint32(c0) <= 2 {
		goto c
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	v = *(*int64)(unsafe.Add(a, uint32(aZ+c1)+16))
	if v == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(v) {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = v
d:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	if 1 < uint64(bG+-1) {
		goto aa
	}
	cu = *(*float64)(unsafe.Add(a, uint32(b)+1832))
	cv = float64(0)
	if base.F64_gt(cu, cv)|base.F64_lt(cu, cv) == 1 {
		goto r
	}
s:
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = h0
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = 1
	bw = ag
ab:
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(l1)+176)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(l1)+168)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(l1)+184)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(l1)+192)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(l1)+200)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(l1)+208)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(l1)+216)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(l1)+224)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(l1)+240)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(l1)+232)) = ia
	*(*int32)(unsafe.Add(a, uint32(l1)+248)) = bw
	G = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	if G == 0 {
		goto e
	}
	ey = 0
	bx = *(*int32)(unsafe.Add(a, _consts[2]))
	if bx == ey {
		goto e
	}
	if uint32(G) < uint32(bx) {
		goto ac
	}
	ez = *(*int32)(unsafe.Add(a, _consts[3]))
	by = int32(uint32(G) >> 5)
	bz = ez + by&134217472 + by&224
	ib = *(*int64)(unsafe.Add(a, uint32(bz)))
	ic = *(*int64)(unsafe.Add(a, uint32(bz)+16))
	if ib&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(G)>>4)))%64))&(ic^-1) == 0 {
		goto e
	}
ac:
	eA = *(*int32)(unsafe.Add(a, _consts[4]))
	eB = 1
	*(*uint8)(unsafe.Add(a, uint32(eA+int32(uint32(G)>>9)))) = uint8(eB)
e:
	cs = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cs
	*(*int64)(unsafe.Add(a, uint32(l0))) = cs
f:
	m.G0 = b + 2432
	return
b:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	hX = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hY
	goto f
ad:
	*(*uint16)(unsafe.Add(a, uint32(t)+6)) = uint16(br)
	goto t
ae:
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = hW
	*(*int32)(unsafe.Add(a, uint32(n))) = 2
	ew = 0
	ex = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, _consts[5])) = ex + -1
	bw = o
	goto ab
a:
	ep = int32(m.ExcTag)
	hS = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ep == 0 {
		goto af
	}
	m.ExcPending = 1
ag:
	return
l:
	if bm != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = h
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gv
	Fn10157(m, b+1520, b+344, 125304, 4468848)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = b2
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = gw
	if base.I32_wrap_i64(b2) != 2 {
		goto ai
	}
	in = *(*float64)(unsafe.Add(a, uint32(b)+2312))
	if base.I32_trunc_sat_f64_u(in) == 0 {
		goto u
	}
ai:
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = 37
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+2296)) = base.F64_convert_i32_u(f)
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = h
	dP = *(*int32)(unsafe.Add(a, _consts[0]))
	bn = dP + f
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(bn)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = b3
	io = *(*float64)(unsafe.Add(a, uint32(bn)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+2280)) = io
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = b3
	gx = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gx
	Fn10157(m, b+2264, b+328, 6328, 4468920)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	gy = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = gz
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = h
	gA = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gB
	Fn10157(m, b+2232, b+312, 518488, 4468992)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	W = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = h
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gD
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = W
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gH
	Fn9876(m, b+2040, b+296, b+280, b+264, b+248)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	if b4 == 0 {
		goto aj
	}
	if b4 != 7 {
		goto v
	}
	ip = *(*float64)(unsafe.Add(a, uint32(b)+2040))
	if base.I32_trunc_sat_f64_u(ip) != 0 {
		goto v
	}
aj:
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = h
	Fn10017(m, 42, 96968)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto b
k:
	if a9 != 0 {
		goto ak
	}
	db = *(*int32)(unsafe.Add(a, uint32(n)))
	if db == 2 {
		aC = e
		aD = g
		goto al
	}
	fs = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = ft
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = n
	fu = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fv
	Fn10157(m, b+2296, b+664, 518488, 4468416)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = z
	O = *(*float64)(unsafe.Add(a, uint32(b)+2312))
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	bK = bJ + -1
	if 3 < uint64(bK) {
		goto g
	}
	switch base.I32_wrap_i64(bK) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto am
	}
	bL = base.I64_reinterpret_f64(O)
	if 18444492273895866367 < uint64(bL) {
		goto an
	}
	bM = bL
ao:
	aA = bM
	A = g
w:
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aA
	P = *(*float64)(unsafe.Add(a, uint32(b)+2296))
	bO = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	bP = bO + -1
	if 3 < uint64(bP) {
		goto h
	}
	switch base.I32_wrap_i64(bP) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto ap
	}
	bQ = base.I64_reinterpret_f64(P)
	if 18444492273895866367 < uint64(bQ) {
		goto aq
	}
	bR = bQ
ar:
	aB = bR
	K = e
x:
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = n
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fB
	ba = 2
	dd = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn9927(m, b+1816, ba, dd+4749, b+648, o, b+632, b+616, ba, b+1752)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = fD
	bT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = bT
	df = *(*int32)(unsafe.Add(a, uint32(n)))
	if df != 2 {
		w = K
		u = d
		x = A
		aq = 0
		goto as
	}
	aC = K
	aD = A
al:
	an = l1 + 64
	bb = d
at:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = bc
	dg = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if dg == bc {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+144)) = 0
	fE = *(*int64)(unsafe.Add(a, uint32(l1)+72))
	if fE == 38 {
		goto av
	}
	*(*int32)(unsafe.Add(a, _consts[1])) = 1
aw:
	ao = an
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = n
	fF = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = fG
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	di = *(*int32)(unsafe.Add(a, uint32(n)))
	if di == 2 {
		bb = ap
		goto at
	}
	w = aC
	u = ap
	x = aD
	aq = ap
as:
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = n
	gh = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = gk
	dz = Fn9956(m, b+600, b+584, aq)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = n
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = gm
	dB = Fn9958(m, b+568)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = n
	dD = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(dD)+148)) = dB
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = n
	gn = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = gp
	Fn9957(m, b+1736, b+552)
	a = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = gr
	if dz == 0 {
		goto ae
	}
	if aq != 2 {
		goto ay
	}
	gs = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gt
	dF = 0
	dG = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, _consts[5])) = dG + -1
	goto f
y:
	c4 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[5]))
	a2 = a1 + 1
	*(*int32)(unsafe.Add(a, _consts[5])) = a2
	c5 = *(*int32)(unsafe.Add(a, _consts[8]))
	if a1 < c5 {
		a6 = a2
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = q
	c6 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[5]))
	al = *(*int32)(unsafe.Add(a, _consts[8]))
	if a3 <= al {
		a4 = al
		goto az
	}
	am = al
aA:
	if am != 0 {
		goto aB
	}
	E = 8
aC:
	if E < a3 {
		am = E
		goto aA
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = E
	a4 = E
az:
	c7 = 0
	c8 = *(*int32)(unsafe.Add(a, _consts[9]))
	a5 = Fn8674(m, c8, a4*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[9])) = a5
	if a5 != 0 {
		goto aD
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
N:
	eC = *(*int64)(unsafe.Add(a, uint32(l1)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l1)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l1)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(l1)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(l1)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l1)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l1)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = eI
	eJ = *(*int64)(unsafe.Add(a, uint32(l1)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l1)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l1)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = eL
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+248))
	switch aO + -1 {
	case 0:
		aT = aQ
		goto T
	case 1:
		aj = aQ
		ak = s
		goto y
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = q
	cH = m.G0
	R = cH - 16
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 33554495
	*(*int32)(unsafe.Add(a, uint32(R))) = 33554836
	cI = *(*int32)(unsafe.Add(a, _consts[10]))
	cJ = Fn9991(m, cI, 33554854, R)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+128))
	H = *(*int64)(unsafe.Add(a, uint32(l1+cF)+168))
	if !(18444492273895866367 < uint64(H)) {
		*(*int64)(unsafe.Add(a, uint32(b)+1952)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+1944)) = H
		D = ac
		goto m
	}
	if H&4398046511104 == 0 {
		ax = H
		goto P
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = q
	aP = b + 1944
	*(*int64)(unsafe.Add(a, uint32(aP)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aP))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(H)), float64(2.251799813685248e+15))
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	D = cG
	goto m
n:
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = int64(uint64(ay)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1928)) = base.F64_convert_i32_u(base.I32_wrap_i64(ay))
	ad = D
	goto o
Q:
	if I&4398046511104 == 0 {
		ay = I
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = q
	aR = b + 1928
	*(*int64)(unsafe.Add(a, uint32(aR)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aR))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(I)), float64(2.251799813685248e+15))
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	ad = cL
	goto o
p:
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = int64(uint64(az)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1912)) = base.F64_convert_i32_u(base.I32_wrap_i64(az))
	goto q
R:
	if J&4398046511104 == 0 {
		az = J
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = q
	aS = b + 1912
	*(*int64)(unsafe.Add(a, uint32(aS)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aS))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(J)), float64(2.251799813685248e+15))
	goto q
V:
	cW = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = cW
	goto X
W:
	ih = *(*float64)(unsafe.Add(a, uint32(Z)))
	aW = base.I32_trunc_sat_f64_u(ih)
	if aW != 0 {
		goto aE
	}
	aX = 2
aF:
	*(*int32)(unsafe.Add(a, _consts[1])) = aX
	if aW != 0 {
		goto aG
	}
	aY = aM
aH:
	ae = aY
	goto Y
aE:
	aX = 1
	goto aF
aG:
	aY = Z
	goto aH
c:
	bF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bF
	goto d
Z:
	if v&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+2400)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+2396)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+2408)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+2420)) = r
		*(*int32)(unsafe.Add(a, uint32(b)+2424)) = y
		*(*int32)(unsafe.Add(a, uint32(b)+2428)) = q
		a0 = b + 1832
		*(*int64)(unsafe.Add(a, uint32(a0)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a0))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+1832)) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto d
r:
	if ah != 2 {
		goto aI
	}
	fo = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fp
	goto f
aa:
	if bG == 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = q
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fn
	c2 = Fn10003(m, b+888)
	a = m.M
	if c2 == 0 {
		goto s
	}
	goto r
aI:
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = bI
	Fn10157(m, b+2312, b+872, 455032, 4466616)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = fr
	aj = ag
	ak = y
	goto y
z:
	da = *(*int32)(unsafe.Add(a, _consts[9]))
	a7 = da + a6*164 + -164
	a8 = b + 1148
	if a8 == 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(a7))) = a8
	n = q
	o = aj
	p = ak
	a9 = 0
	goto k
aD:
	c9 = *(*int32)(unsafe.Add(a, _consts[5]))
	a6 = c9
	goto z
aB:
	E = am << 1
	goto aC
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	dj = 0
	dk = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, _consts[5])) = dk + -1
	fH = *(*int64)(unsafe.Add(a, _consts[11]))
	if fH != 38 {
		goto A
	}
	ik = *(*float64)(unsafe.Add(a, _consts[12]))
	if base.I32_trunc_sat_f64_u(ik) != 0 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = n
	fI = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fI
	fJ = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = fJ
	Fn10015(m, b+680)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto b
g:
	aA = bJ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(O)) | -2251799813685248
	A = g
	goto w
am:
	if base.F64_ge(O, float64(0)) == 0 {
		goto aK
	}
	if base.F64_lt(O, float64(4.294967296e+09)) != 0 {
		goto g
	}
aK:
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = n
	bN = Fn9997(m, O)
	a = m.M
	aA = bN
	A = bN
	goto w
an:
	bM = 9221120237041090560
	goto ao
h:
	aB = bO<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(P)) | -2251799813685248
	K = e
	goto x
ap:
	if base.F64_ge(P, float64(0)) == 0 {
		goto aL
	}
	if base.F64_lt(P, float64(4.294967296e+09)) != 0 {
		goto h
	}
aL:
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = n
	bS = Fn9997(m, P)
	a = m.M
	aB = bS
	K = bS
	goto x
aq:
	bR = 9221120237041090560
	goto ar
au:
	dh = 0
	*(*int32)(unsafe.Add(a, _consts[1])) = dh
	goto aw
av:
	ij = *(*float64)(unsafe.Add(a, uint32(an)))
	bd = base.I32_trunc_sat_f64_u(ij)
	if bd != 0 {
		goto aM
	}
	be = 2
aN:
	*(*int32)(unsafe.Add(a, _consts[1])) = be
	if bd != 0 {
		goto aO
	}
	bf = aM
aP:
	ao = bf
	goto ax
aM:
	be = 1
	goto aN
aO:
	bf = an
	goto aP
A:
	bU = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = bU
	bV = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = n
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = fL
	Fn10157(m, b+1720, b+856, 222304, 4468488)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = L
	fM = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = fM
	if L == 0 {
		goto aQ
	}
	aI = *(*float64)(unsafe.Add(a, uint32(b)+2296))
	if L != 7 {
		V = L
		aJ = aI
		goto B
	}
	if base.I32_trunc_sat_f64_u(aI) != 0 {
		V = L
		aJ = aI
		goto B
	}
aQ:
	V = 195
	aJ = float64(518192)
B:
	*(*float64)(unsafe.Add(a, uint32(b)+2280)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = V
	if V&4294967167 != 67 {
		goto aR
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = fO
aS:
	fR = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = fS
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = n
	fT = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fU
	Fn10157(m, b+1688, b+824, 392, 4468560)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	bW = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = bW
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = fV
	if bW&4294967167 != 67 {
		goto aT
	}
	fW = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = fX
aU:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bY
	aE = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = aE
	bZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = 4691705451039948800
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = n
	Fn10143(m, b+2216, 5, b+1592)
	a = m.M
	dq = *(*int32)(unsafe.Add(a, uint32(b)+2320))
	if dq != 0 {
		goto aV
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = n
	Fn10017(m, 42, 96824)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto b
aR:
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = n
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fQ
	Fn9072(m, b+1704, b+840)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	goto aS
aT:
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = n
	fY = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = fZ
	Fn9072(m, b+1672, b+808)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	goto aU
aV:
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = n
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = f5
	Fn9166(m, b+2200, b+792, 392, b+776, 4468632, 1)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = n
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = f7
	Fn10157(m, b+1576, b+760, 125304, 4468704)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = aF
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = f8
	if 1 < uint64(aF+-1) {
		goto aW
	}
	cw = *(*float64)(unsafe.Add(a, uint32(b)+2312))
	cx = float64(0)
	if base.F64_gt(cw, cx)|base.F64_lt(cw, cx) != 1 {
		goto i
	}
C:
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = n
	gf = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gg
	Fn10015(m, b+696)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto b
i:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+2096))
	if dv != 0 {
		goto aX
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = n
	Fn10017(m, 42, 96824)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	goto b
aW:
	if aF == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = n
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ga
	du = Fn10003(m, b+744)
	a = m.M
	if du != 0 {
		goto C
	}
	goto i
aX:
	b0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = b0
	b1 = 4692863992698241024
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = n
	gb = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = b0
	Fn9166(m, b+1560, b+728, 125304, b+712, 4468776, 1)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = ge
	goto C
ay:
	dH = 0
	ar = *(*int32)(unsafe.Add(a, _consts[5]))
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = B
	il = *(*float64)(unsafe.Add(a, uint32(b)+1736))
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = il
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = B
	im = *(*float64)(unsafe.Add(a, uint32(b)+1736))
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = im
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = B
	*(*int32)(unsafe.Add(a, _consts[5])) = ar
	dI = *(*int32)(unsafe.Add(a, _consts[8]))
	if ar <= dI {
		bj = ar
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = n
	dJ = 0
	bg = *(*int32)(unsafe.Add(a, _consts[5]))
	as = *(*int32)(unsafe.Add(a, _consts[8]))
	if bg <= as {
		bh = as
		goto aY
	}
	at = as
aZ:
	if at != 0 {
		goto a0
	}
	F = 8
a1:
	if F < bg {
		at = F
		goto aZ
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = F
	bh = F
aY:
	dK = 0
	dL = *(*int32)(unsafe.Add(a, _consts[9]))
	bi = Fn8674(m, dL, bh*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[9])) = bi
	if bi != 0 {
		goto a2
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	dN = *(*int32)(unsafe.Add(a, _consts[9]))
	bk = dN + bj*164 + -164
	bl = b + 1148
	if bl == 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(bk))) = bl
	h = n
	k = w
	i = u
	l = x
	f = o
	j = p
	bm = 0
	goto l
a2:
	dM = *(*int32)(unsafe.Add(a, _consts[5]))
	bj = dM
	goto D
a0:
	F = at << 1
	goto a1
a3:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = hu
	cA = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	*(*float64)(unsafe.Add(a, uint32(b)+2216)) = cA
	cl = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = cl
	if base.I32_wrap_i64(cl) != 0 {
		goto F
	}
	if base.I32_trunc_sat_f64_u(cA) != 0 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 0
	cC = float64(0)
	bo = 7
a4:
	cD = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	*(*float64)(unsafe.Add(a, uint32(b)+2184)) = cD
	cn = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = cn
	if base.I32_wrap_i64(cn) != 0 {
		goto G
	}
	if base.I32_trunc_sat_f64_u(cD) != 0 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 0
a5:
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = hx
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = h
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hz
	Fn10157(m, b+2136, b+152, 317152, 4469784)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = h
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hB
	Fn10157(m, b+1232, b+136, 134064, 4469856)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = co
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cp
	Fn10157(m, b+1216, b+120, 139232, 4469928)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = f
	hC = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	iv = *(*float64)(unsafe.Add(a, uint32(b)+1216))
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	bp = au + f
	cq = int64(*(*uint8)(unsafe.Add(a, uint32(bp)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = cq
	iw = *(*float64)(unsafe.Add(a, uint32(bp)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+2008)) = iw
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cq
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hD
	Fn10157(m, b+1992, b+104, 484792, 4470000)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = h
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hF
	Fn10157(m, b+1976, b+88, 485000, 4470072)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = h
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hH
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	hI = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hJ
	Fn9870(m, b+1200, b+72, b+56, b+40)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = h
	hK = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	ix = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	bq = 7
	Fn9120(m, b+1960, bq)
	a = m.M
	iy = *(*float64)(unsafe.Add(a, uint32(b)+1960))
	t = au + base.I32_trunc_sat_f64_u(iy)
	iz = *(*float64)(unsafe.Add(a, uint32(b)+2296))
	*(*float64)(unsafe.Add(a, uint32(t)+24)) = iz
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*uint8)(unsafe.Add(a, uint32(t)+16)) = uint8(hL)
	iA = *(*float64)(unsafe.Add(a, uint32(b)+2280))
	*(*float64)(unsafe.Add(a, uint32(t)+32)) = iA
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*uint8)(unsafe.Add(a, uint32(t)+17)) = uint8(hM)
	iB = *(*float64)(unsafe.Add(a, uint32(b)+2232))
	*(*float64)(unsafe.Add(a, uint32(t)+40)) = iB
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*float64)(unsafe.Add(a, uint32(t)+48)) = cC
	*(*uint8)(unsafe.Add(a, uint32(t)+18)) = uint8(hN)
	*(*uint8)(unsafe.Add(a, uint32(t)+19)) = uint8(bo)
	iC = *(*float64)(unsafe.Add(a, uint32(b)+2152))
	*(*float64)(unsafe.Add(a, uint32(t)+56)) = iC
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*uint8)(unsafe.Add(a, uint32(t)+21)) = uint8(hC)
	*(*uint8)(unsafe.Add(a, uint32(t)+20)) = uint8(hO)
	*(*uint8)(unsafe.Add(a, uint32(t)+22)) = uint8(hK)
	*(*float64)(unsafe.Add(a, uint32(t)+64)) = iv
	*(*float64)(unsafe.Add(a, uint32(t)+72)) = ix
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(bq)
	br = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[13])))
	if br != 0 {
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = h
	en = Fn10115(m, 537520)
	a = m.M
	cr = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cr
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(en)
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = h
	hP = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hR
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cr
	Fn9394(m, b+1152, b+24, 2327568, b+8)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	goto t
H:
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = 0
	goto E
ah:
	d1 = 0
	d2 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, _consts[5])) = d2 + -1
	gT = *(*int64)(unsafe.Add(a, _consts[11]))
	if gT != 38 {
		goto I
	}
	it = *(*float64)(unsafe.Add(a, _consts[12]))
	if base.I32_trunc_sat_f64_u(it) != 0 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = h
	gU = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gU
	gV = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = gV
	Fn10015(m, b+360)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	goto b
u:
	dW = 0
	dX = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, _consts[5])) = dX + -1
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = h
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gP
	Fn10157(m, b+1280, b+200, 318152, 4469568)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = b6
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = b8
	Fn10157(m, b+1264, b+184, 317152, 4469640)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = ca
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = gQ
	if base.I32_wrap_i64(ca) != 2 {
		goto H
	}
	is = *(*float64)(unsafe.Add(a, uint32(b)+2264))
	if base.I32_trunc_sat_f64_u(is) != 1 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = h
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gS
	Fn10157(m, b+1248, b+168, 317152, 4469712)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	cb = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = cb
	goto E
v:
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = h
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gJ
	Fn10157(m, b+2216, b+232, 537288, 4469064)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	iq = *(*float64)(unsafe.Add(a, uint32(b)+2216))
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = iq
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = gK
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = h
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gM
	Fn10157(m, b+1488, b+216, 537304, 4469136)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = gN
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = b5
	ir = *(*float64)(unsafe.Add(a, uint32(b)+2216))
	*(*float64)(unsafe.Add(a, uint32(b)+2064)) = ir
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = b5
	goto u
I:
	cd = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = cd
	ce = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = h
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2104))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gX
	Fn10157(m, b+1472, b+536, 222304, 4469208)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = N
	gY = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = gY
	if N == 0 {
		goto a6
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+2296))
	if N != 7 {
		X = N
		aL = aK
		goto J
	}
	if base.I32_trunc_sat_f64_u(aK) != 0 {
		X = N
		aL = aK
		goto J
	}
a6:
	X = 195
	aL = float64(518192)
J:
	*(*float64)(unsafe.Add(a, uint32(b)+2280)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = X
	if X&4294967167 != 67 {
		goto a7
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = g0
a8:
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = g4
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = h
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = g6
	Fn10157(m, b+1440, b+504, 392, 4469280)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+1448))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = cf
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = g7
	if cf&4294967167 != 67 {
		goto a9
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = g9
ba:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = ch
	aG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aG
	ci = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = ci
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = hd
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = 4691705451039948800
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = h
	Fn10143(m, b+2216, 5, b+1344)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+2320))
	if d8 != 0 {
		goto bb
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = h
	Fn10017(m, 42, 96824)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	goto b
a7:
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = h
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = g2
	Fn9072(m, b+1456, b+520)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	goto a8
a9:
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = h
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = hb
	Fn9072(m, b+1424, b+488)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	goto ba
bb:
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = h
	he = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hh
	Fn9166(m, b+2200, b+472, 392, b+456, 4469352, 1)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = h
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hj
	Fn10157(m, b+1328, b+440, 125304, 4469424)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = aH
	hk = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = hk
	if 1 < uint64(aH+-1) {
		goto bc
	}
	cy = *(*float64)(unsafe.Add(a, uint32(b)+2312))
	cz = float64(0)
	if base.F64_gt(cy, cz)|base.F64_lt(cy, cz) != 1 {
		goto j
	}
K:
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = h
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = hs
	Fn10015(m, b+376)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	goto b
j:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+2032))
	if ed != 0 {
		goto bd
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = h
	Fn10017(m, 42, 96824)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	goto b
bc:
	if aH == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = h
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hm
	ec = Fn10003(m, b+424)
	a = m.M
	if ec != 0 {
		goto K
	}
	goto j
bd:
	cj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cj
	ck = 4692864267576147968
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+2396)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+2420)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+2424)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+2428)) = h
	hn = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ho
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cj
	Fn9166(m, b+1312, b+408, 125304, b+392, 4469496, 1)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	hp = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = hq
	goto K
F:
	cB = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	*(*float64)(unsafe.Add(a, uint32(b)+2200)) = cB
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = cm
	cC = cB
	bo = base.I32_wrap_i64(cm)
	goto a4
G:
	iu = *(*float64)(unsafe.Add(a, uint32(b)+2064))
	*(*float64)(unsafe.Add(a, uint32(b)+2168)) = iu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = hv
	goto a5
af:
	bs = int32(hS)
	m.G0 = b
	bt = *(*int32)(unsafe.Add(a, uint32(bs+4)))
	av = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = b + 1148
	bv = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if bv == 0 {
		goto L
	}
	if bu == 0 {
		goto L
	}
	eq = *(*int32)(unsafe.Add(a, uint32(av)))
	if eq == bu {
		goto be
	}
	aw = 0
bf:
	if aw != 0 {
		er = *(*int32)(unsafe.Add(a, uint32(b)+2428))
		es = *(*int32)(unsafe.Add(a, uint32(b)+2424))
		et = *(*int32)(unsafe.Add(a, uint32(b)+2420))
		hT = *(*int64)(unsafe.Add(a, uint32(b)+2408))
		hU = *(*int64)(unsafe.Add(a, uint32(b)+2400))
		eu = *(*int32)(unsafe.Add(a, uint32(b)+2396))
		aN = aw
		aa = er
		e = hU
		d = eu
		g = hT
		r = et
		s = es
		ab = bt
		goto M
	}
	Fn66(m, av, bt)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
be:
	aw = bv
	goto bf
}
func Fn3392(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var b1, a, b2, b3, b4, f, e, d, b5, b6, b7, A, b8, b9, ca, cb int32
	var B, cc, cd, ce, cf, C, cg, ch, ci, cj, D, ck, cl, cm, cn, E int32
	var co, cp, cq, cr, cs, ct, F, G, cu, cv, cw, cx, H, cy, cz, cA int32
	var cB, cC, I, cD, cE, cF, J, cG, cH, cI, cJ, cK, cL, cM, K, L int32
	var cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2 int32
	var c3, c4, c5, N, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh int32
	var di, dj, dk, dl, dm, dn, do, O, dp, dq, dr, P, Q, ds, dt, du int32
	var dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK int32
	var dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0 int32
	var d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg int32
	var eh, ei int32
	var c, ej, ek, R, el, em, S, en, eo, ep, eq, er, T, es, et, U int64
	var V, eu, ev, W, X, ew, ex, Y, ey, ez, Z, aa, eA, eB, ab, eC int64
	var eD, r, eE, ac, eF, eG, ad, eH, eI, ae, af, eJ, eK, eL, eM, eN int64
	var ag, eO, eP, ah, eQ, eR, ai, eS, eT, eU, aj, eV, eW, ak, eX, eY int64
	var al, eZ, am, e0, e1, an, e2, e3, ao, e4, e5, e6, e7, e8, e9, fa int64
	var fb, fc, fd, k, fe, ff, fg, fh, fi, fj, fk, fl, fm, ap, aq, ar int64
	var fn, fo, fp, fq, fr, fs, as, at, ft, fu, fv, au, av, fw, fx, l int64
	var fy, fz, fA, fB, fC, fD, fE, fF, fG, aw, ax, fH, fI, fJ, fK, fL int64
	var fM, ay, az, fN, fO, aA, aB, fP, fQ, fR, fS, fT, fU, fV, aC, aD int64
	var fW, fX, aE, aF, fY, fZ, f0, f1, f2, f3, f4, aG, aH, f5, f6, aI int64
	var aJ, f7, f8, f9, ga, gb, gc, gd, aK, aL, ge, gf, gg, gh, gi, gj int64
	var gk, s, gl, gm, gn, gp, gq, gr, gs, gt, gu, aM, aN, gv, gw, aO int64
	var aP, gx, gy, aQ, gz, gA, gB, gC, gD, gE, gF, aR, aS, aT, gG, gH int64
	var aU, gI, gJ, aV, gK, gL, gM, gN, gO, aW, aX, aY, gP, gQ, gR, gS int64
	var gT, aZ, gU, gV, gW, gX, gY, t, gZ, g0, g1, g2, n, a0, a1, g3 int64
	var g4, g5, g6, g7, g8, g9, ha, hb, a2, a3, a4, hc, hd, he, hf, a5 int64
	var a6, hg, hh, hi, o, a7, a8, hj, hk, hl, hm, hn, ho, hp, hq, hr int64
	var a9, ba, bb, hs, ht, hu, bc, bd, be, hv, hw, hx, hy, bf, bg, g int64
	var hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO int64
	var hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, bh, h1, h2, h3 int64
	var h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, bi int64
	var ik, il, im, in, io, ip, iq, ir, is, it, iu, iv, bj, bk, bl, iw int64
	var ix, iy, iz, u, bm, iA, iB, iC, iD, bn, iE, iF, iG, iH, iI, iJ int64
	var iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ int64
	var i0, bo, bp, bq, i1, i2, i3, i4, br, bs, bt, i5, i6, i7, bu, bv int64
	var bw, i8, i9, ja, jb, bx, by, h, jc, jd, je, jf, jg, jh, ji, jj int64
	var jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw, jx, jy, jz int64
	var jA, jB, jC, jD, i, jE, p, jF, jG, jH, jI, jJ, jK, jL, jM, jN int64
	var jO, jP, jQ, jR, jS, jT, bz, bA, bB, jU, jV, jW, jX, jY, jZ, j0 int64
	var j1, j2, j3, j4, j5, bC, bD, bE, j6, j7, j8, j9, v, bF, ka, kb int64
	var kc, kd, j, ke, q, kf, kg, kh, ki, kj, kk, kl, km, kn, ko, kp int64
	var kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, bG, bH, bI, kB, kC int64
	var kD, kE, bJ, bK int64
	var kF, bL, bM, bN, bO, kG, kH, kI, bP, bQ, bR, kJ, kK, bS, kL, bT float64
	var kM, kN, bU, kO, kP, bV, bW, bX, bY, bZ, b0, w, x, y, z float64
	b1 = m.G0
	a = b1 - 6336
	m.G0 = a
	if 33030144 <= uint32(a+4272) {
		goto g
	}
	b2 = *(*int32)(unsafe.Add(b, _consts[36]))
	if uint32(b2-(a+4272)) < 131073 {
		goto g
	}
	Fn8678(m, a+4272)
	b = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
g:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+4088)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+4080)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+4072)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+4064)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+4056)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+4048)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+4024)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+4016)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+4008)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+4000)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3992)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3984)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3968)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3960)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3952)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3944)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3936)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = c
	ej = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = ek
	Fn10157(m, a+4256, a+2352, 125304, 5742528)
	b = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	if f|128 != 195 {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	kF = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	d = e + base.I32_trunc_sat_f64_u(kF)
	b5 = *(*int32)(unsafe.Add(b, uint32(d)))
	switch b5 + -7 {
	case 0:
		goto D
	default:
	case 2:
		goto E
	case 4:
		goto F
	case 5:
		goto G
	case 6:
		goto H
	case 7:
		goto I
	case 8:
		goto J
	case 10:
		goto K
	}
b:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(b, uint32(l0))) = 4695252544270630912
c:
	m.G0 = a + 6336
	return
a:
	return
h:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = bY
	bt = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32]))) = bt
	i5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33]))) = i5
	i6 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = i6
	i7 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = i7
	Fn10157(m, a+6320, a+912, 747848, 5743032)
	b = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = bu
	bv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = bu
	Fn3391(m, a+4080, l1, a+896)
	b = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	bw = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	if 1 < uint64(bw+-1) {
		goto L
	}
	bZ = *(*float64)(unsafe.Add(b, uint32(a)+4080))
	b0 = float64(0)
	if base.F64_gt(bZ, b0)|base.F64_lt(bZ, b0) == 1 {
		goto i
	}
j:
	kc = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = kc
	kd = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = kd
	Fn10157(m, a+6320, a+528, 747848, 5743752)
	b = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = j
	ke = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = ke
	if j == 0 {
		goto M
	}
	y = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	if j != 7 {
		q = j
		z = y
		goto k
	}
	if base.I32_trunc_sat_f64_u(y) != 0 {
		q = j
		z = y
		goto k
	}
M:
	q = 67
	z = float64(814784)
k:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = z
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = q
	if q&4294967167 != 67 {
		goto N
	}
	kf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = kf
	kg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = kg
O:
	kj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = kj
	kk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = kk
	kl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	if kl&4294967167 != 67 {
		goto P
	}
	km = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = km
	kn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = kn
Q:
	kq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = kq
	kr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = kr
	ks = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = ks
	kt = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = kt
	Fn10157(m, a+4176, a+480, 724936, 5743824)
	b = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	ku = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = ku
	kv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = kv
	Fn9896(m, a+4160, a+464)
	b = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	kw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	if kw&4294967167 != 67 {
		goto R
	}
	kx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = kx
	ky = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = ky
l:
	bG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = bH
	bI = 67
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = 4695245397445050368
	kB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = kB
	kC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = kC
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = 4695246634395631616
	kD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = kD
	kE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = kE
	bJ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = bJ
	bK = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = bK
	Fn10143(m, l0, 7, a+3216)
	b = m.M
	goto c
m:
	bY = float64(127456)
	goto h
n:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = bV
	bb = 195
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+4040)) = bb
	hs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+4032)) = hs
	ht = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = ht
	hu = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = hu
	Fn10157(m, a+6320, a+1456, 747848, 5743968)
	b = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	bc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = bc
	bd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = bc
	Fn3391(m, a+4016, l1, a+1440)
	b = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	be = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	if 1 < uint64(be+-1) {
		goto S
	}
	bW = *(*float64)(unsafe.Add(b, uint32(a)+4016))
	bX = float64(0)
	if base.F64_gt(bW, bX)|base.F64_lt(bW, bX) == 1 {
		goto o
	}
p:
	iC = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = iC
	iD = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = iD
	Fn10157(m, a+6320, a+1072, 747848, 5744688)
	b = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	bn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = bn
	iE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = iE
	if bn&4294967167 != 67 {
		goto T
	}
	iF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = iF
	iG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = iG
U:
	iJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = iJ
	iK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = iK
	iL = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	if iL&4294967167 != 67 {
		goto V
	}
	iM = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = iM
	iN = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = iN
W:
	iQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = iQ
	iR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = iR
	iS = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = iS
	iT = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = iT
	Fn10157(m, a+4192, a+1024, 725136, 5744760)
	b = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	iU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = iU
	iV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = iV
	Fn9896(m, a+4176, a+1008)
	b = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	iW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	if iW&4294967167 != 67 {
		goto X
	}
	iX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = iX
	iY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = iY
Y:
	bo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = bo
	bp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = bp
	bq = 67
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = 4695246840554061824
	i1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = i1
	i2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = i2
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = 4695246634395631616
	i3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = i3
	i4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = i4
	br = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = br
	bs = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = bs
	Fn10143(m, l0, 7, a+2928)
	b = m.M
	goto c
q:
	bV = float64(127448)
	goto n
d:
	a6 = 37
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = a6
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = base.F64_convert_i32_u(l1)
	P = *(*int32)(unsafe.Add(b, uint32(e+l1)))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = base.F64_convert_i32_u(P)
	Q = e + P
	hg = int64(*(*uint8)(unsafe.Add(b, uint32(Q)+uint32(_consts[39]))))
	kP = *(*float64)(unsafe.Add(b, uint32(Q)+uint32(_consts[40])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = kP
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = hg
	hh = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = hh
	hi = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = hi
	Fn10157(m, a+4192, a+368, 473728, 5742888)
	b = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = o
	a7 = 4683507217465344000
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = a7
	a8 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = a7
	hj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = hj
	hk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = hk
	hl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = hl
	hm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = hm
	Fn9876(m, a+4176, a+352, a+336, a+320, a+304)
	b = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	hn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	if hn&4294967167 != 67 {
		goto Z
	}
	ho = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = ho
	hp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = hp
aa:
	a9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = a9
	ba = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = 67
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = 4695244710250283008
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = 0
	Fn10143(m, l0, 3, a+3504)
	b = m.M
	goto c
r:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = bT
	aY = 67
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = aY
	gP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = gP
	gQ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = gQ
	gR = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = gR
	Fn10157(m, a+4176, a+2176, 212688, 5745696)
	b = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	dj = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	if dj != 72 {
		goto ab
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = 1
	kM = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	dk = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(kM))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = base.F64_convert_i32_u(dk)
ac:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = 4607182418800017408
	aZ = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = aZ
	gU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	if gU != aZ {
		goto ad
	}
	kN = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	if base.F64_gt(kN, float64(1)) == 0 {
		goto s
	}
ae:
	t = 67
	bU = float64(815480)
af:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = t
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = t
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = gZ
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = 37
	do = *(*int32)(unsafe.Add(b, uint32(e+l1)))
	O = e + do
	kO = *(*float64)(unsafe.Add(b, uint32(O)+uint32(_consts[40])))
	*(*float64)(unsafe.Add(b, uint32(a)+3968)) = kO
	g0 = int64(*(*uint8)(unsafe.Add(b, uint32(O)+uint32(_consts[39]))))
	*(*int64)(unsafe.Add(b, uint32(a)+3976)) = g0
	g1 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = g1
	g2 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = g2
	Fn10157(m, a+3952, a+2112, 212688, 5745768)
	b = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = n
	a0 = 4687098222441660416
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = a0
	a1 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = a0
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+3968))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = g3
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+3976))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = g4
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+3952))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = g5
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+3960))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = g6
	Fn9876(m, a+3936, a+2096, a+2080, a+2064, a+2048)
	b = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	if g7&4294967167 != 67 {
		goto ag
	}
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = g8
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = g9
ah:
	a2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+3928)) = a2
	a3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+3920)) = a3
	a4 = 67
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = 4695251582197956608
	hc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = hc
	hd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = hd
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = 4695251994514817024
	he = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = he
	hf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = hf
	a5 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = 4691705451039948800
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = 0
	Fn10143(m, l0, 7, a+2464)
	b = m.M
	goto c
t:
	bT = float64(815448)
	goto r
ai:
	gI = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = gI
	gJ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = gJ
	Fn10157(m, a+6320, a+1984, 747848, 5745912)
	b = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	aV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = aV
	gK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = gK
	if aV&4294967167 != 67 {
		goto aj
	}
	gL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = gL
	gM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = gM
ak:
	aW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = aW
	aX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = 67
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = 4695253025306968064
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = 0
	Fn10143(m, l0, 3, a+2368)
	b = m.M
	goto c
al:
	aT = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3800)) = aT
	gG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = gG
	gH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = gH
	aU = 4694458215839039488
	*(*int64)(unsafe.Add(b, uint32(a)+3792)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = aT
	df = Fn10130(m, a+2016, a+2000)
	b = m.M
	if df != 0 {
		goto ai
	}
	goto b
u:
	aR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = aR
	aS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = 67
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = 4695252200673247232
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = 0
	Fn10143(m, l0, 3, a+2416)
	b = m.M
	goto c
am:
	gE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = gE
	gF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = gF
	Fn9072(m, a+6320, a+2288)
	b = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	goto u
v:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = 4607182418800017408
	aQ = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = aQ
	gz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	if gz != aQ {
		goto an
	}
	kL = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	if base.F64_gt(kL, float64(1)) == 0 {
		goto w
	}
	goto t
ao:
	gx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = gx
	gy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = gy
	Fn9872(m, a+4224, a+2224)
	b = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	goto v
x:
	aO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = aO
	aP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = 67
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = 4695250895003189248
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = 0
	Fn10143(m, l0, 3, a+2640)
	b = m.M
	goto c
ap:
	gv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = gv
	gw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = gw
	Fn9072(m, a+6320, a+1904)
	b = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	goto x
aq:
	fN = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = fN
	fO = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = fO
	Fn10157(m, a+6320, a+1792, 444352, 5744976)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = aA
	aB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = aA
	cV = Fn10129(m, a+1776, 722592, 9)
	b = m.M
	if cV == 0 {
		goto ar
	}
	fP = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = fP
	fQ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = fQ
	Fn10157(m, a+4224, a+1760, 722640, 5745048)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	fR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	if fR&4294967167 != 67 {
		goto as
	}
	fS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = fT
at:
	aC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = aC
	aD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = 67
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = 4695248352382550016
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = 4683926956029247488
	Fn10143(m, l0, 3, a+2832)
	b = m.M
	goto c
y:
	ay = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = ay
	az = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = az
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = 67
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = 4695247665187782656
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = 4683926956029247488
	Fn10143(m, l0, 3, a+2880)
	b = m.M
	goto c
au:
	fL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = fL
	fM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = fM
	Fn9072(m, a+6320, a+1808)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto y
e:
	bV = float64(127432)
	goto n
av:
	if r == 0 {
		goto e
	}
	fJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = fJ
	fK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = fK
	cS = Fn10003(m, a+1472)
	b = m.M
	if cS != 0 {
		goto q
	}
	goto e
f:
	bY = float64(127440)
	goto h
aw:
	if Z == 0 {
		goto f
	}
	fH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = fH
	fI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = fI
	cR = Fn10003(m, a+928)
	b = m.M
	if cR != 0 {
		goto m
	}
	goto f
ax:
	fp = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = fp
	fq = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = fq
	Fn10157(m, a+4240, a+400, 473728, 5742744)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	cK = *(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	if cK != 72 {
		goto ay
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = 1
	kI = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	cL = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(kI))))
	bP = base.F64_convert_i32_u(cL)
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = bP
	bR = bP
az:
	if base.F64_eq(bR, float64(1)) != 0 {
		goto z
	}
	goto d
A:
	e9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = e9
	fa = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = fa
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = base.F64_convert_i32_u(l1)
	J = e + l1
	fb = int64(*(*uint8)(unsafe.Add(b, uint32(J)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = fb
	kH = *(*float64)(unsafe.Add(b, uint32(J)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = kH
	fc = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = fc
	fd = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = fd
	Fn10157(m, a+4176, a+64, 45304, 5742672)
	b = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3752)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+3744)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = k
	fe = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = fe
	ff = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ff
	fg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = fg
	fh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = fh
	Fn9870(m, a+4160, a+48, a+32, a+16)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	fi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	if fi&4294967167 != 67 {
		goto aA
	}
	fj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = fj
	fk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = fk
aB:
	ap = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = aq
	ar = 67
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = 4695243954336038912
	fn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+3680)) = fn
	fo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = fo
	*(*int64)(unsafe.Add(b, uint32(a)+3704)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+3696)) = 4695244435372376064
	*(*int64)(unsafe.Add(b, uint32(a)+3712)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+3720)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+3728)) = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3736)) = 195
	Fn10143(m, l0, 5, a+3664)
	b = m.M
	goto c
aC:
	e7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e7
	e8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = e8
	Fn9072(m, a+6320, a+80)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto A
F:
	if f != 195 {
		goto aD
	}
	cB = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	I = cB
aE:
	if I != 105 {
		goto b
	}
	am = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3768)) = am
	e0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = e0
	e1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = e1
	an = 4694457872241655808
	*(*int64)(unsafe.Add(b, uint32(a)+3760)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = am
	cD = Fn10130(m, a+2336, a+2320)
	b = m.M
	if cD == 0 {
		goto b
	}
	e2 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = e2
	e3 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = e3
	Fn10157(m, a+6320, a+2304, 747848, 5745840)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = ao
	e4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = e4
	if ao&4294967167 != 67 {
		goto am
	}
	e5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = e5
	e6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = e6
	goto u
K:
	if f != 195 {
		goto aF
	}
	cw = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	H = cw
aG:
	if H != 117 {
		goto b
	}
	aj = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3784)) = aj
	eV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = eV
	eW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = eW
	ak = 4694725259725635584
	*(*int64)(unsafe.Add(b, uint32(a)+3776)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = aj
	cy = Fn10130(m, a+2272, a+2256)
	b = m.M
	if cy == 0 {
		goto b
	}
	eX = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = eX
	eY = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = eY
	Fn10157(m, a+6320, a+2240, 212688, 5745624)
	b = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = al
	eZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = eZ
	if base.I32_wrap_i64(al) != 72 {
		goto ao
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = 1
	kG = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	cA = *(*int32)(unsafe.Add(b, uint32(e+base.I32_trunc_sat_f64_u(kG))))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = base.F64_convert_i32_u(cA)
	goto v
J:
	if f != 195 {
		goto aH
	}
	cs = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	F = cs
aI:
	G = F & 65535
	if G == 105 {
		goto al
	}
	if G != 110 {
		goto b
	}
	ag = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3816)) = ag
	eO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = eO
	eP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = eP
	ah = 4694674613471281152
	*(*int64)(unsafe.Add(b, uint32(a)+3808)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = ag
	cu = Fn10130(m, a+1952, a+1936)
	b = m.M
	if cu == 0 {
		goto b
	}
	eQ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = eQ
	eR = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = eR
	Fn10157(m, a+6320, a+1920, 748272, 5745552)
	b = m.M
	cv = m.ExcPending
	if cv != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = ai
	eS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = eS
	if ai&4294967167 != 67 {
		goto ap
	}
	eT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = eT
	eU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = eU
	goto x
I:
	if f != 195 {
		goto aJ
	}
	cm = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	E = cm
aK:
	if E != 105 {
		goto b
	}
	ac = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3832)) = ac
	eF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = eG
	ad = 4694691106145697792
	*(*int64)(unsafe.Add(b, uint32(a)+3824)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = ac
	co = Fn10130(m, a+1888, a+1872)
	b = m.M
	if co == 0 {
		goto b
	}
	eH = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = eI
	Fn10157(m, a+6320, a+1856, 444352, 5744832)
	b = m.M
	cp = m.ExcPending
	if cp != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = af
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = ae
	cq = Fn10129(m, a+1840, 726216, 11)
	b = m.M
	if cq == 0 {
		goto aq
	}
	eJ = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = eK
	Fn10157(m, a+4224, a+1824, 142880, 5744904)
	b = m.M
	cr = m.ExcPending
	if cr != 0 {
		goto a
	}
	eL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	if eL&4294967167 != 67 {
		goto au
	}
	eM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = eM
	eN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = eN
	goto y
E:
	if f != 195 {
		goto aL
	}
	ci = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	D = ci
aM:
	if D != 116 {
		goto b
	}
	aa = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3848)) = aa
	eA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = eA
	eB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = eB
	ab = 4694672758045409280
	*(*int64)(unsafe.Add(b, uint32(a)+3840)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = aa
	ck = Fn10130(m, a+1520, a+1504)
	b = m.M
	if ck == 0 {
		goto b
	}
	eC = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = eC
	eD = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = eD
	Fn10157(m, a+6320, a+1488, 723208, 5743896)
	b = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = r
	eE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = eE
	if 1 < uint64(r+-1) {
		goto av
	}
	bN = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	bO = float64(0)
	if base.F64_gt(bN, bO)|base.F64_lt(bN, bO) != 1 {
		goto e
	}
	goto q
D:
	if f != 195 {
		goto aN
	}
	ce = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	C = ce
aO:
	if C != 116 {
		goto b
	}
	X = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3864)) = X
	ew = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = ew
	ex = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = ex
	Y = 4694671040058490880
	*(*int64)(unsafe.Add(b, uint32(a)+3856)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = X
	cg = Fn10130(m, a+976, a+960)
	b = m.M
	if cg == 0 {
		goto b
	}
	ey = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = ey
	ez = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = ez
	Fn10157(m, a+4240, a+944, 723208, 5742960)
	b = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	if 1 < uint64(Z+-1) {
		goto aw
	}
	bL = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	bM = float64(0)
	if base.F64_gt(bL, bM)|base.F64_lt(bL, bM) != 1 {
		goto f
	}
	goto m
H:
	if f != 195 {
		goto aP
	}
	ca = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	B = ca
aQ:
	if B != 105 {
		goto b
	}
	T = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3896)) = T
	es = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = es
	et = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = et
	U = 4694544596221296640
	*(*int64)(unsafe.Add(b, uint32(a)+3888)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = T
	cc = Fn10130(m, a+432, a+416)
	b = m.M
	if cc != 0 {
		goto ax
	}
	V = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3880)) = V
	eu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = eu
	ev = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ev
	W = 4694350532418994176
	*(*int64)(unsafe.Add(b, uint32(a)+3872)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = V
	cd = Fn10130(m, a+160, a+144)
	b = m.M
	if cd == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 67
	*(*int64)(unsafe.Add(b, uint32(l0))) = 4695252544270630912
	goto c
G:
	if f != 195 {
		goto aR
	}
	b6 = int32(*(*uint8)(unsafe.Add(b, uint32(d)+4)))
	A = b6
aS:
	if A != 105 {
		goto b
	}
	R = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3912)) = R
	el = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = em
	S = 4694676056580292608
	*(*int64)(unsafe.Add(b, uint32(a)+3904)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = R
	b8 = Fn10130(m, a+128, a+112)
	b = m.M
	if b8 == 0 {
		goto b
	}
	en = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = eo
	Fn10157(m, a+4240, a+96, 232304, 5742600)
	b = m.M
	b9 = m.ExcPending
	if b9 != 0 {
		goto a
	}
	ep = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	if ep&4294967167 != 67 {
		goto aC
	}
	eq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = eq
	er = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = er
	goto A
aR:
	b7 = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	A = b7
	goto aS
aP:
	cb = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	B = cb
	goto aQ
aN:
	cf = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	C = cf
	goto aO
aL:
	cj = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	D = cj
	goto aM
aJ:
	cn = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	E = cn
	goto aK
aH:
	ct = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	F = ct
	goto aI
aF:
	cx = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	H = cx
	goto aG
aD:
	cC = int32(*(*uint16)(unsafe.Add(b, uint32(d)+4)))
	I = cC
	goto aE
aA:
	fl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = fl
	fm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a))) = fm
	Fn9072(m, a+6320, a)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	goto aB
z:
	at = 37
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = at
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = at
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = base.F64_convert_i32_u(l1)
	K = *(*int32)(unsafe.Add(b, uint32(e+l1)))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = base.F64_convert_i32_u(K)
	L = e + K
	ft = int64(*(*uint8)(unsafe.Add(b, uint32(L)+uint32(_consts[41]))))
	kJ = *(*float64)(unsafe.Add(b, uint32(L)+uint32(_consts[42])))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = kJ
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = ft
	fu = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = fu
	fv = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = fv
	Fn10157(m, a+4160, a+272, 473728, 5742816)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	au = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = au
	av = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = au
	fw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = fw
	fx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = fx
	Fn9878(m, a+4144, a+256, a+240)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3640)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+3632)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = l
	fy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = fy
	fz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = fz
	fA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = fA
	fB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = fB
	Fn9870(m, a+4128, a+224, a+208, a+192)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	fC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	if fC&4294967167 != 67 {
		goto aT
	}
	fD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = fD
	fE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = fE
aU:
	aw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30]))) = aw
	ax = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31]))) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = 67
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = 4695243954336038912
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = 0
	Fn10143(m, l0, 3, a+3584)
	b = m.M
	goto c
aV:
	if base.I32_wrap_i64(as) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(bQ) != 1 {
		goto d
	}
	goto z
ay:
	fr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = fr
	fs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = fs
	Fn9872(m, a+4224, a+384)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	bQ = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	as = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	if as != 1 {
		goto aV
	}
	bR = bQ
	goto az
aT:
	fF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = fF
	fG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = fG
	Fn9072(m, a+6320, a+176)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	goto aU
ar:
	fW = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = fX
	Fn10157(m, a+6320, a+1728, 444352, 5745120)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	aE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = aE
	aF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = aE
	cZ = Fn10129(m, a+1712, 206696, 8)
	b = m.M
	if cZ == 0 {
		goto aW
	}
	fY = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = fZ
	Fn10157(m, a+4224, a+1696, 206696, 5745192)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	if f0&4294967167 != 67 {
		goto aX
	}
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = f1
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = f2
aY:
	aG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = aG
	aH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = 67
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = 4695249108296794112
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = 4683926956029247488
	Fn10143(m, l0, 3, a+2784)
	b = m.M
	goto c
as:
	fU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = fV
	Fn9072(m, a+6320, a+1744)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	goto at
aW:
	f5 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = f5
	f6 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = f6
	Fn10157(m, a+6320, a+1664, 444352, 5745264)
	b = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	aI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = aI
	aJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = aI
	c3 = Fn10129(m, a+1648, 244120, 5)
	b = m.M
	if c3 == 0 {
		goto aZ
	}
	f7 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = f7
	f8 = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = f8
	Fn10157(m, a+4224, a+1632, 137896, 5745336)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	if f9&4294967167 != 67 {
		goto a0
	}
	ga = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = ga
	gb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = gb
a1:
	aK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = aK
	aL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = 67
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = 4695249795491561472
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = 0
	Fn10143(m, l0, 3, a+2736)
	b = m.M
	goto c
aX:
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = f3
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = f4
	Fn9072(m, a+6320, a+1680)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	goto aY
aZ:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = base.F64_convert_i32_u(l1)
	N = e + l1
	ge = int64(*(*uint8)(unsafe.Add(b, uint32(N)+48)))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = ge
	kK = *(*float64)(unsafe.Add(b, uint32(N)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = kK
	gf = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = gg
	Fn10157(m, a+4208, a+1600, 444352, 5745408)
	b = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	gh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = gh
	gi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = gi
	gj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = gj
	gk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = gk
	Fn9878(m, a+6320, a+1584, a+1568)
	b = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	if s == 0 {
		goto B
	}
	bS = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	if s != 7 {
		goto a2
	}
	if base.I32_trunc_sat_f64_u(bS) == 0 {
		goto B
	}
a2:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = s
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = bS
a3:
	gq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	if gq&4294967167 != 67 {
		goto a4
	}
	gr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = gr
	gs = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = gs
a5:
	aM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = aM
	aN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = 67
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = 4695250688844759040
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = 0
	Fn10143(m, l0, 3, a+2688)
	b = m.M
	goto c
a0:
	gc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = gc
	gd = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = gd
	Fn9072(m, a+6320, a+1616)
	b = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	goto a1
B:
	gl = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = gm
	Fn10157(m, a+4176, a+1552, 444352, 5745480)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	gn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = gp
	goto a3
a4:
	gt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = gt
	gu = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = gu
	Fn9072(m, a+6320, a+1536)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto a5
w:
	bT = float64(815456)
	goto r
an:
	gA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = gA
	gB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = gB
	gC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = gC
	gD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = gD
	dc = Fn10149(m, a+2208, a+2192)
	b = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	if dc == 1 {
		goto t
	}
	goto w
aj:
	gN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = gN
	gO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = gO
	Fn9072(m, a+6320, a+1968)
	b = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	goto ak
ab:
	gS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = gS
	gT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = gT
	Fn9872(m, a+4160, a+2160)
	b = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto ac
s:
	t = 195
	bU = float64(0)
	goto af
ad:
	gV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = gV
	gW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = gW
	gX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = gX
	gY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = gY
	dm = Fn10149(m, a+2144, a+2128)
	b = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if dm == 1 {
		goto ae
	}
	goto s
ag:
	ha = *(*int64)(unsafe.Add(b, uint32(a)+3944))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = ha
	hb = *(*int64)(unsafe.Add(b, uint32(a)+3936))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = hb
	Fn9072(m, a+6320, a+2032)
	b = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	goto ah
Z:
	hq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = hq
	hr = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = hr
	Fn9072(m, a+6320, a+288)
	b = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	goto aa
o:
	hx = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = hx
	hy = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = hy
	Fn10157(m, a+6320, a+1408, 725136, 5744040)
	b = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	bf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = bf
	bg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = bg
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = bf
	Fn9068(m, a+4000, a+1392, a+1376, a+1360)
	b = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	hz = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = hz
	hA = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = hA
	hB = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = hB
	hC = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = hC
	Fn10157(m, a+4224, a+1344, 760424, 5744112)
	b = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	hD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = hD
	hE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = hE
	Fn10157(m, a+4208, a+1328, 764184, 5744184)
	b = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	hF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = hF
	hG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = hG
	hH = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = hH
	hI = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = hI
	Fn10157(m, a+4176, a+1312, 760424, 5744256)
	b = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = hJ
	hK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = hK
	Fn10157(m, a+4160, a+1296, 764192, 5744328)
	b = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	hL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = hL
	hM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = hM
	hN = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = hN
	hO = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = hO
	Fn10157(m, a+4128, a+1280, 760424, 5744400)
	b = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	hP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = hP
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = hQ
	Fn10157(m, a+4112, a+1264, 764200, 5744472)
	b = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	hR = *(*int64)(unsafe.Add(b, uint32(a)+4008))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = hR
	hS = *(*int64)(unsafe.Add(b, uint32(a)+4000))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = hS
	hT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = hT
	hU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = hU
	hV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = hV
	hW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = hW
	hX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = hX
	hY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = hY
	Fn3390(m, a+3984, a+1248, a+1232, a+1216, a+1200)
	b = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	hZ = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = hZ
	h0 = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = h0
	Fn10157(m, a+6320, a+1184, 747848, 5744544)
	b = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = bh
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = h1
	if bh&4294967167 != 67 {
		goto a6
	}
	h2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = h2
	h3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = h3
a7:
	h6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = h6
	h7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = h7
	h8 = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	if h8&4294967167 != 67 {
		goto a8
	}
	h9 = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = h9
	ia = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = ia
a9:
	id = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = id
	ie = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = ie
	ig = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = ig
	ih = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = ih
	Fn10157(m, a+4192, a+1136, 725136, 5744616)
	b = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	ii = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = ii
	ij = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = ij
	Fn9896(m, a+6320, a+1120)
	b = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	bi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = bi
	ik = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = ik
	if bi&4294967167 != 67 {
		goto ba
	}
	il = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = il
	im = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = im
bb:
	ip = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = ip
	iq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = iq
	ir = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	if ir&4294967167 != 67 {
		goto bc
	}
	is = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = is
	it = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = it
bd:
	bj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = bj
	bk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = bk
	bl = 67
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = 4695246840554061824
	iw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = iw
	ix = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = ix
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = 4695246359517724672
	iy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = iy
	iz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = iz
	u = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = u
	bm = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = bm
	iA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = iA
	iB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = iB
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = bm
	Fn10143(m, l0, 9, a+3040)
	b = m.M
	goto c
S:
	if be == 0 {
		goto p
	}
	hv = *(*int64)(unsafe.Add(b, uint32(a)+4024))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = hv
	hw = *(*int64)(unsafe.Add(b, uint32(a)+4016))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = hw
	dx = Fn10003(m, a+1424)
	b = m.M
	if dx == 0 {
		goto p
	}
	goto o
a6:
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = h4
	h5 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = h5
	Fn9072(m, a+6320, a+1168)
	b = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	goto a7
a8:
	ib = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = ib
	ic = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = ic
	Fn9072(m, a+6320, a+1152)
	b = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	goto a9
ba:
	in = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = in
	io = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = io
	Fn9072(m, a+6320, a+1104)
	b = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto bb
bc:
	iu = *(*int64)(unsafe.Add(b, uint32(a)+3992))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = iu
	iv = *(*int64)(unsafe.Add(b, uint32(a)+3984))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = iv
	Fn9072(m, a+6320, a+1088)
	b = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	goto bd
T:
	iH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = iH
	iI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = iI
	Fn9072(m, a+6320, a+1056)
	b = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	goto U
V:
	iO = *(*int64)(unsafe.Add(b, uint32(a)+4040))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = iO
	iP = *(*int64)(unsafe.Add(b, uint32(a)+4032))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = iP
	Fn9072(m, a+6320, a+1040)
	b = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	goto W
X:
	iZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = iZ
	i0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = i0
	Fn9072(m, a+6320, a+992)
	b = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	goto Y
i:
	ja = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = ja
	jb = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = jb
	Fn10157(m, a+6320, a+864, 724936, 5743104)
	b = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = bx
	by = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = by
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = bx
	Fn9068(m, a+4064, a+848, a+832, a+816)
	b = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	jc = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = jc
	jd = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = jd
	je = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = je
	jf = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = jf
	Fn10157(m, a+4224, a+800, 760424, 5743176)
	b = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	jg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = jg
	jh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = jh
	Fn10157(m, a+4208, a+784, 764184, 5743248)
	b = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	ji = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = ji
	jj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = jj
	jk = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = jk
	jl = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = jl
	Fn10157(m, a+4176, a+768, 760424, 5743320)
	b = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	jm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = jm
	jn = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = jn
	Fn10157(m, a+4160, a+752, 764192, 5743392)
	b = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	jo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = jo
	jp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = jp
	jq = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = jq
	jr = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = jr
	Fn10157(m, a+4128, a+736, 760424, 5743464)
	b = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
	js = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = js
	jt = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = jt
	Fn10157(m, a+4112, a+720, 764200, 5743536)
	b = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	ju = *(*int64)(unsafe.Add(b, uint32(a)+4072))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = ju
	jv = *(*int64)(unsafe.Add(b, uint32(a)+4064))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = jv
	jw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = jw
	jx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = jx
	jy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = jy
	jz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = jz
	jA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = jA
	jB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = jB
	Fn3390(m, a+4048, a+704, a+688, a+672, a+656)
	b = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	jC = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = jC
	jD = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = jD
	Fn10157(m, a+6320, a+640, 747848, 5743608)
	b = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[14]))) = i
	jE = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[15]))) = jE
	if i == 0 {
		goto be
	}
	w = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[15])))
	if i != 7 {
		p = i
		x = w
		goto C
	}
	if base.I32_trunc_sat_f64_u(w) != 0 {
		p = i
		x = w
		goto C
	}
be:
	p = 67
	x = float64(814784)
C:
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[17]))) = x
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16]))) = p
	if p&4294967167 != 67 {
		goto bf
	}
	jF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = jF
	jG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = jG
bg:
	jJ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18]))) = jJ
	jK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19]))) = jK
	jL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	if jL&4294967167 != 67 {
		goto bh
	}
	jM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = jM
	jN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = jN
bi:
	jQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20]))) = jQ
	jR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21]))) = jR
	jS = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = jS
	jT = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = jT
	Fn10157(m, a+6320, a+592, 724936, 5743680)
	b = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[22]))) = bz
	bA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[23]))) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bz
	Fn9896(m, a+6320, a+576)
	b = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	bB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24]))) = bB
	jU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25]))) = jU
	if bB&4294967167 != 67 {
		goto bj
	}
	jV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = jV
	jW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = jW
bk:
	jZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26]))) = jZ
	j0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27]))) = j0
	j1 = *(*int64)(unsafe.Add(b, uint32(a)+4056))
	if j1&4294967167 != 67 {
		goto bl
	}
	j2 = *(*int64)(unsafe.Add(b, uint32(a)+4056))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37]))) = j2
	j3 = *(*int64)(unsafe.Add(b, uint32(a)+4048))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38]))) = j3
bm:
	bC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[28]))) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[29]))) = bD
	bE = 67
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = 4695245397445050368
	j6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = j6
	j7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = j7
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = 4695246359517724672
	j8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = j8
	j9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = j9
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = v
	bF = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = bF
	ka = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = ka
	kb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = kb
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = bF
	Fn10143(m, l0, 9, a+3328)
	b = m.M
	goto c
L:
	if bw == 0 {
		goto j
	}
	i8 = *(*int64)(unsafe.Add(b, uint32(a)+4088))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = i8
	i9 = *(*int64)(unsafe.Add(b, uint32(a)+4080))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = i9
	dW = Fn10003(m, a+880)
	b = m.M
	if dW == 0 {
		goto j
	}
	goto i
bf:
	jH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = jH
	jI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = jI
	Fn9072(m, a+6320, a+624)
	b = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	goto bg
bh:
	jO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = jO
	jP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = jP
	Fn9072(m, a+6320, a+608)
	b = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	goto bi
bj:
	jX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = jX
	jY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = jY
	Fn9072(m, a+6320, a+560)
	b = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	goto bk
bl:
	j4 = *(*int64)(unsafe.Add(b, uint32(a)+4056))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = j4
	j5 = *(*int64)(unsafe.Add(b, uint32(a)+4048))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = j5
	Fn9072(m, a+6320, a+544)
	b = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	goto bm
N:
	kh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = kh
	ki = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = ki
	Fn9072(m, a+6320, a+512)
	b = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	goto O
P:
	ko = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = ko
	kp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = kp
	Fn9072(m, a+6320, a+496)
	b = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	goto Q
R:
	kz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = kz
	kA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = kA
	Fn9072(m, a+6320, a+448)
	b = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto l
	goto l
}
func Fn4497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var dA, a, dB, dC, j, ax, d, ay, i, dD, dE, az, dF, aA, dG, dH int32
	var dI, dJ, aB, P, aC, aD, aE, aF, aG, aH, aI, aJ, aK, f, aL, dK int32
	var dL, dM, Q, dN, dO, dP, aM, dQ, dR, dS, dT, dU, dV, dW, dX, dY int32
	var aN, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, A, k, eb int32
	var aO, aP, R, ec, ed, ee, ef, eg, eh, ei, ej, aQ, S, ek, el, em int32
	var en, eo, ep, aR, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, B int32
	var C, aS, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, aT, eN int32
	var eO, aU, aV, T, e, aW, eP, eQ, eR, U, eS, eT, eU, aX, eV, eW int32
	var eX, eY, eZ, e0, e1, e2, w, e3, e4, e5, aY, e6, e7, aZ, D, E int32
	var a0, a1, e8, e9, a2, fa, V, W, a3, X, g, a4, fb, fc, fd, fe int32
	var ff, fg, a5, a6, fh, fi, fj, a7, fk, Y, Z, a8, aa, h, a9, fl int32
	var fm, fn, fo, fp, fq, ba, bb, fr, fs, ft, fu, fv, fw, fx, fy, fz int32
	var fA, fB, F, x, fC, fD, fE, fF, G, y, fG, fH, fI int32
	var c, bc, bd, be, bf, fJ, fK, H, fL, bg, ab, fM, fN, fO, bh, fP int64
	var fQ, bi, bj, fR, bk, fS, fT, bl, bm, bn, l, fU, fV, fW, fX, n int64
	var bo, bp, fY, fZ, f0, f1, f2, bq, br, bs, bt, f3, f4, f5, f6, f7 int64
	var f8, I, f9, ga, gb, gc, gd, ge, ac, ad, bu, bv, gf, gg, gh, gi int64
	var bw, bx, gj, gk, gl, gm, gn, gp, gq, gr, by, gs, gt, gu, gv, ae int64
	var af, bz, bA, gw, gx, gy, gz, bB, bC, ag, ah, bD, bE, gA, gB, gC int64
	var gD, bF, bG, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, bH int64
	var bI, gQ, bJ, gR, bK, ai, aj, bL, gS, gT, bM, bN, ak, bO, J, o int64
	var al, bP, gU, gV, bQ, bR, bS, gW, gX, gY, gZ, g0, g1, g2, g3, g4 int64
	var g5, g6, g7, bT, bU, g8, bV, g9, ha, hb, am, bW, bX, p, bY, bZ int64
	var hc, hd, he, hf, b0, b1, hg, hh, hi, hj, b2, b3, hk, b4, hl, hm int64
	var hn, ho, hp, b5, hq, hr, hs, ht, b6, b7, hu, hv, hw, hx, hy, hz int64
	var hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, b8, b9, hK, hL, an, hM int64
	var hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2 int64
	var ca, h3, h4, h5, h6, h7, cb, cc, h8, h9, ao, ia, ib, cd, ic, id int64
	var ie, ig, ih, ii, ij, ce, cf, cg, ch, ik, il, im, in, io, ip, iq int64
	var ir, is, it, iu, iv, iw, ix, ci, cj, iy, iz, ap, iA, iB, iC, iD int64
	var iE, iF, iG, iH, iI, iJ, ck, iK, iL, iM, iN, iO, iP, iQ, iR, iS int64
	var iT, iU, iV, iW, cl, iX, iY, iZ, i0, i1, i2, i3, cm, cn, i4, co int64
	var i5, i6, i7, i8, q, i9, ja, jb, jc, r, cp, cq, jd, je, jf, jg int64
	var jh, cr, cs, ct, cu, cv, cw, cx, cy, ji, jj, jk, jl, cz, cA, jm int64
	var jn, jo, jp, K, jq, jr, js, jt, cB, cC, ju, cD, jv, cE, cF, cG int64
	var cH, cI, cJ, jw, jx, jy, jz, jA, cK, cL, cM, cN, cO, jB, jC, jD int64
	var jE, jF, jG, jH, jI, jJ, jK, jL, cP, cQ, cR, jM, jN, jO, jP, cS int64
	var jQ, jR, jS, jT, jU, jV, jW, aq, cT, cU, cV, jX, jY, cW, cX, s int64
	var jZ, j0, j1, j2, t, cY, cZ, j3, j4, j5, j6, j7, j8, j9, ar, c0 int64
	var c1, c2, ka, kb, c3, c4, u, kc, kd, ke, kf, v, c5, c6, kg, kh int64
	var ki, kj, kk, kl, km, c7, c8, kn, ko, as, kp, c9, kq, kr, ks, da int64
	var L, kt, ku, kv, kw, db, dc, kx, dd, ky, kz, kA, at, au, de, df int64
	var N, kB, kC, dg, dh, kD, di, kE, kF, kG, av, aw, dj, dk, O, kH int64
	var kI int64
	var dl, kJ, dm, dn, do, kK, z, kL, kM, dp, dq, kN, kO, kP, dr, ds float64
	var dt, kQ, kR, kS, kT, kU, du, dv, kV, kW, kX, dw, dx, kY, kZ, dy float64
	var dz, k0, k1 float64
	dA = m.G0
	a = dA - 5520
	m.G0 = a
	if 33030144 <= uint32(a+3456) {
		goto E
	}
	dB = *(*int32)(unsafe.Add(b, _consts[36]))
	if uint32(dB-(a+3456)) < 131073 {
		goto E
	}
	Fn8678(m, a+3456)
	b = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
E:
	c = 0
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
	j = Fn10114(m, l1, 3)
	b = m.M
	bc = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	if base.I32_wrap_i64(bc) != 0 {
		be = bc
		goto U
	}
	bd = 7
	*(*int64)(unsafe.Add(b, uint32(l5)+8)) = bd
	*(*int64)(unsafe.Add(b, uint32(l5))) = 0
	be = bd
U:
	ax = 0
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	ay = Fn10106(m, ax, 2)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(d+ay))) = ax
	i = d + j
	dl = base.F64_convert_i32_u(ay)
	*(*float64)(unsafe.Add(b, uint32(i)+8)) = dl
	dD = 72
	*(*uint8)(unsafe.Add(b, uint32(i)+16)) = uint8(dD)
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = 72
	*(*float64)(unsafe.Add(b, uint32(a)+3440)) = dl
	Fn10056(m, j)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = 4676634170280116224
	if be != 7 {
		goto F
	}
	kJ = *(*float64)(unsafe.Add(b, uint32(l5)))
	if base.I32_trunc_sat_f64_u(kJ) != 0 {
		goto F
	}
	bf = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = bf
V:
	ab = 1
	do = float64(0)
W:
	*(*float64)(unsafe.Add(b, uint32(a)+3392)) = do
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = ab
	fM = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = fM
	fN = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = fN
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = ab
	fO = *(*int64)(unsafe.Add(b, uint32(a)+3392))
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = fO
	Fn8883(m, a+5504, a+2144, a+2128)
	b = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	kK = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	bh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*uint8)(unsafe.Add(b, uint32(i)+48)) = uint8(bh)
	*(*float64)(unsafe.Add(b, uint32(i)+40)) = kK
	if uint32(base.I32_wrap_i64(bh)) < 3 {
		goto X
	}
	Fn10056(m, j)
	b = m.M
X:
	aA = *(*int32)(unsafe.Add(b, _consts[6]))
	dG = Fn10113(m, aA+7307, j)
	b = m.M
	dH = 6
	*(*uint8)(unsafe.Add(b, uint32(i)+32)) = uint8(dH)
	z = base.F64_convert_i32_u(dG)
	*(*float64)(unsafe.Add(b, uint32(i)+24)) = z
	Fn10056(m, j)
	b = m.M
	fP = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = fP
	fQ = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = fQ
	Fn10157(m, a+3424, a+2112, 622128, 4666704)
	b = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	bi = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = bi
	bj = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = bj
	fR = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = fR
	bk = bj & 4294967295
	if bk == 72 {
		goto Y
	}
	fS = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = fS
	fT = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = fT
	Fn9115(m, a+5504, a+2096)
	b = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	bl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = bl
	bm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = bl
	Fn10116(m, a+2080)
	b = m.M
Y:
	kL = *(*float64)(unsafe.Add(b, uint32(a)+3408))
	aB = base.I32_trunc_sat_f64_u(kL)
	P = d + aB
	aC = a + 2512
	aD = a + 2560
	aE = int32(*(*uint8)(unsafe.Add(b, _consts[45])))
	aF = a + 2784
	aG = a + 2752
	aH = a + 2864
	aI = a + 2832
	aJ = a + 2688
	aK = a + 2656
	bn = bk
	f = 0
Z:
	if base.I32_wrap_i64(bn) != 72 {
		goto aa
	}
	aL = *(*int32)(unsafe.Add(b, uint32(P)))
	if aL <= f {
		goto b
	}
	if uint32(aL) <= uint32(f) {
		goto c
	}
	dK = *(*int32)(unsafe.Add(b, uint32(P)+8))
	if uint32(dK) <= uint32(f) {
		goto c
	}
	dL = *(*int32)(unsafe.Add(b, uint32(P)+4))
	l = *(*int64)(unsafe.Add(b, uint32(d+dL+f<<3)))
	if l == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(l) {
		goto ab
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = l
d:
	bI = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = bI
	gQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = gQ
	if base.I32_wrap_i64(bI) != 0 {
		goto ac
	}
	*(*float64)(unsafe.Add(b, uint32(a)+3008)) = base.F64_convert_i32_u(aB)
	bJ = 72
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = bJ
	gR = *(*int64)(unsafe.Add(b, uint32(a)+3008))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = gR
	Fn9424(m, a+3344, a+1568, f)
	b = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
ac:
	A = f + 1
e:
	bK = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = bK
	ai = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = aj
	dt = *(*float64)(unsafe.Add(b, uint32(a)+3360))
	k = base.I32_wrap_i64(aj)
	if uint32(k+-80) < 12 {
		al = ai
		goto G
	}
	bL = 0
	if k == 72 {
		J = bL
		goto H
	}
	if k == 195 {
		J = bL
		goto H
	}
	gS = *(*int64)(unsafe.Add(b, uint32(a)+3360))
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = gS
	gT = *(*int64)(unsafe.Add(b, uint32(a)+3368))
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = gT
	Fn9115(m, a+5504, a+1552)
	b = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = bM
	Fn10116(m, a+1536)
	b = m.M
	kQ = *(*float64)(unsafe.Add(b, uint32(a)+3344))
	aO = base.I32_trunc_sat_f64_u(kQ)
	ak = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	bO = ak & 4294967295
	if bO != 0 {
		goto I
	}
	if aO != 0 {
		goto I
	}
	J = ak
H:
	if k != 72 {
		al = J
		goto G
	}
	aP = base.I32_trunc_sat_f64_u(dt)
	R = d + aP
	ec = *(*int32)(unsafe.Add(b, uint32(R)))
	if ec == 0 {
		goto f
	}
	ed = *(*int32)(unsafe.Add(b, uint32(R)+8))
	if ed == 0 {
		goto f
	}
	ee = *(*int32)(unsafe.Add(b, uint32(R)+4))
	o = *(*int64)(unsafe.Add(b, uint32(d+ee)))
	if o == 0 {
		goto f
	}
	if 18444492273895866367 < uint64(o) {
		goto ad
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = o
g:
	bU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = bU
	g8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = g8
	if base.I32_wrap_i64(bU) != 0 {
		goto ae
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2976)) = base.F64_convert_i32_u(aP)
	bV = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = bV
	g9 = *(*int64)(unsafe.Add(b, uint32(a)+2976))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = g9
	Fn9424(m, a+3280, a+1520, 0)
	b = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
ae:
	ha = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = ha
	hb = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = hb
	am = J
J:
	bW = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+3296))
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = bX
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = bX
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = bW
	if k != 72 {
		goto af
	}
	aQ = base.I32_trunc_sat_f64_u(dt)
	S = d + aQ
	ek = *(*int32)(unsafe.Add(b, uint32(S)))
	if uint32(ek) < 2 {
		goto h
	}
	el = *(*int32)(unsafe.Add(b, uint32(S)+8))
	if uint32(el) <= 1 {
		goto h
	}
	em = *(*int32)(unsafe.Add(b, uint32(S)+4))
	p = *(*int64)(unsafe.Add(b, uint32(d+em)+8))
	if p == 0 {
		goto h
	}
	if 18444492273895866367 < uint64(p) {
		goto ag
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = p
i:
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = b3
	hk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = hk
	if base.I32_wrap_i64(b3) != 0 {
		goto ah
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2928)) = base.F64_convert_i32_u(aQ)
	b4 = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = b4
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = b4
	hl = *(*int64)(unsafe.Add(b, uint32(a)+2928))
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = hl
	Fn9424(m, a+3248, a+1344, 1)
	b = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
ah:
	hm = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = hm
	hn = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = hn
K:
	ho = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = ho
	hp = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = hp
	aR = 0
	b5 = am
ai:
	hq = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = hq
	hr = *(*int64)(unsafe.Add(b, uint32(a)+3296))
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = hr
	if b5 != 0 {
		goto aj
	}
	if aR == 0 {
		goto ak
	}
aj:
	Fn10117(m)
	b = m.M
	hs = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = hs
	ht = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = ht
	Fn9116(m, a+5504, a+1328)
	b = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
ak:
	er = *(*int32)(unsafe.Add(b, uint32(a)+3448))
	if er != 72 {
		goto al
	}
	kR = *(*float64)(unsafe.Add(b, uint32(a)+3440))
	es = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(kR))+12))
	if es == 0 {
		goto am
	}
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = b6
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = b6
	Fn10157(m, a+3216, a+1200, 111680, 4666776)
	b = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	hu = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = hu
	hv = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = hv
	hw = *(*int64)(unsafe.Add(b, uint32(a)+3336))
	if hw&4294967167 != 67 {
		goto an
	}
	hx = *(*int64)(unsafe.Add(b, uint32(a)+3336))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = hx
	hy = *(*int64)(unsafe.Add(b, uint32(a)+3328))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = hy
ao:
	hB = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = hB
	hC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = hC
	hD = *(*int64)(unsafe.Add(b, uint32(a)+3296))
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = hD
	hE = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = hE
	Fn10157(m, a+3168, a+1168, 139696, 4666848)
	b = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	hF = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	if hF&4294967167 != 67 {
		goto ap
	}
	hG = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = hG
	hH = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = hH
aq:
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = b8
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = b9
	hK = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(aI))) = hK
	hL = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(aI)+8)) = hL
	*(*int64)(unsafe.Add(b, uint32(aH))) = b9
	*(*int64)(unsafe.Add(b, uint32(aH)+8)) = b8
	an = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = 4693603757865304064
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = 4687606746569506816
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = 4693603826584780800
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = an
	Fn10143(m, a+3136, 5, a+2816)
	b = m.M
	hM = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = hM
	hN = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = hN
	hO = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = hO
	hP = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = hP
	hQ = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = hQ
	hR = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = hR
	Fn9870(m, a+5504, a+1136, a+1120, a+1104)
	b = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
	hS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = hS
	hT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = hT
ar:
	ii = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = ii
	ij = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = ij
as:
	iI = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = iI
	iJ = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = iJ
	Fn10157(m, a+5504, a+992, 622760, 4666992)
	b = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = ck
	iK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = iK
	switch base.I32_wrap_i64(ck) + -11 {
	case 0:
		goto at
	case 1:
		goto au
	default:
	}
	iT = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = iT
	iU = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = iU
	Fn10157(m, a+5504, a+944, 293344, 4667064)
	b = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	iV = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = iV
	iW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = iW
L:
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = 0
	cl = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = cl
	iX = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	if iX != cl {
		goto av
	}
	kS = *(*float64)(unsafe.Add(b, uint32(a)+3248))
	if base.F64_gt(kS, float64(0)) != 0 {
		goto M
	}
N:
	jV = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = jV
	jW = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = jW
	Fn10157(m, a+5504, a+640, 623648, 4667208)
	b = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = aq
	cT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = cT
	cU = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = cU
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = cU
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = cT
	a2 = 0
	cV = aq & 4294967295
	if cV == 72 {
		V = a2
		goto aw
	}
	jX = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = jX
	jY = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = jY
	Fn9115(m, a+5504, a+624)
	b = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = cW
	cX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = cX
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = cX
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = cW
	Fn10116(m, a+608)
	b = m.M
	kW = *(*float64)(unsafe.Add(b, uint32(a)+3232))
	V = base.I32_trunc_sat_f64_u(kW)
aw:
	W = d + V
	kX = *(*float64)(unsafe.Add(b, uint32(a)+3248))
	a3 = base.I32_trunc_sat_f64_u(kX)
	X = d + a3
	g = a2
ax:
	if cV != 72 {
		goto ay
	}
	a4 = *(*int32)(unsafe.Add(b, uint32(X)))
	if a4 <= g {
		goto j
	}
	if uint32(a4) <= uint32(g) {
		goto k
	}
	fb = *(*int32)(unsafe.Add(b, uint32(X)+8))
	if uint32(fb) <= uint32(g) {
		goto k
	}
	fc = *(*int32)(unsafe.Add(b, uint32(X)+4))
	s = *(*int64)(unsafe.Add(b, uint32(d+fc+g<<3)))
	if s == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(s) {
		goto az
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = s
l:
	dh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = dh
	kD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = kD
	if base.I32_wrap_i64(dh) != 0 {
		goto aA
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2400)) = base.F64_convert_i32_u(a3)
	di = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = di
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = di
	kE = *(*int64)(unsafe.Add(b, uint32(a)+2400))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = kE
	Fn9424(m, a+5504, a+240, g)
	b = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	kF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = kF
	kG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = kG
aA:
	G = g + 1
	y = a + 3184
m:
	av = *(*int64)(unsafe.Add(b, uint32(y)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = av
	aw = *(*int64)(unsafe.Add(b, uint32(y)))
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+3184)) = z
	fG = *(*int32)(unsafe.Add(b, uint32(i)))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aw
	Fn1981(m, a+5504, fG, a+224)
	b = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	dj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = dj
	dk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = dk
	O = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = O
	kH = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = kH
	kI = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = kI
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = dj
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = dk
	Fn9870(m, a+5504, a+208, a+192, a+176)
	b = m.M
	fI = m.ExcPending
	if fI == 0 {
		g = G
		goto ax
	}
a:
	return
aB:
	dm = *(*float64)(unsafe.Add(b, uint32(a)+3408))
	az = base.B2i32(H != 7) | base.B2i32(base.I32_trunc_sat_f64_u(dm) != 0)
	if az != 0 {
		goto aC
	}
	bg = 1
aD:
	if az != 0 {
		goto aE
	}
	dn = float64(0)
aF:
	ab = bg
	do = dn
	goto W
F:
	fJ = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = fJ
	fK = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = fK
	Fn10157(m, a+3392, a+2160, 444304, 4666560)
	b = m.M
	dE = m.ExcPending
	if dE != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+3400))
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = H
	fL = *(*int64)(unsafe.Add(b, uint32(a)+3392))
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = fL
	if base.B2i32(H == 0) == 0 {
		goto aB
	}
	goto V
aC:
	bg = H
	goto aD
aE:
	dn = dm
	goto aF
c:
	bH = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = bH
	goto d
b:
	f0 = *(*int64)(unsafe.Add(b, uint32(a)+3400))
	if f0 != 0 {
		goto aG
	}
	kN = *(*float64)(unsafe.Add(b, uint32(a)+3392))
	if base.I32_trunc_sat_f64_u(kN) == 0 {
		goto aH
	}
aG:
	Fn10117(m)
	b = m.M
	f1 = *(*int64)(unsafe.Add(b, uint32(a)+3392))
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = f1
	f2 = *(*int64)(unsafe.Add(b, uint32(a)+3400))
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = f2
	Fn9116(m, a+5504, a+2032)
	b = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
aH:
	dS = 0
	dT = *(*int32)(unsafe.Add(b, _consts[6]))
	dU = Fn10113(m, dT+7309, j)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+3424)) = base.F64_convert_i32_u(dU)
	kO = *(*float64)(unsafe.Add(b, uint32(a)+3440))
	dV = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(kO))+12))
	if dV == dS {
		goto aI
	}
	bq = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = bq
	br = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = br
	bs = 4681419794640011264
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = bs
	bt = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = bt
	Fn9303(m, a+3376, a+2016, a+2000, -2005222134)
	b = m.M
	dW = m.ExcPending
	if dW != 0 {
		goto a
	}
	f3 = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = f3
	f4 = *(*int64)(unsafe.Add(b, uint32(a)+3376))
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = f4
	f5 = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = f5
	f6 = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = f6
	f7 = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = f7
	f8 = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = f8
	Fn9870(m, a+3408, a+1984, a+1968, a+1952)
	b = m.M
	dX = m.ExcPending
	if dX != 0 {
		goto a
	}
aJ:
	aN = *(*int32)(unsafe.Add(b, uint32(a)+3416))
	if aN == 81 {
		goto aK
	}
	if aN != 72 {
		goto aL
	}
	kP = *(*float64)(unsafe.Add(b, uint32(a)+3408))
	dZ = *(*int32)(unsafe.Add(b, uint32(d+base.I32_trunc_sat_f64_u(kP))+12))
	if dZ == 0 {
		goto aM
	}
	gd = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = gd
	ge = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = ge
	Fn10157(m, a+5504, a+1760, 97264, 4688088)
	b = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = ac
	bu = 4681420894151639040
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = bu
	bv = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = ac
	gf = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = gf
	gg = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = gg
	Fn9870(m, a+5504, a+1744, a+1728, a+1712)
	b = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	gh = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = gh
	gi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = gi
aN:
	gn = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = gn
	gp = *(*int64)(unsafe.Add(b, uint32(a)+3376))
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = gp
O:
	d9 = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if d9 == 0 {
		goto aO
	}
	gK = *(*int64)(unsafe.Add(b, uint32(a)+3400))
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = gK
	gL = *(*int64)(unsafe.Add(b, uint32(a)+3392))
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = gL
	gM = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = gM
	gN = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = gN
	Fn10004(m, l0, a+1600, a+1584)
	b = m.M
aP:
	m.G0 = a + 5520
	return
aa:
	fU = *(*int64)(unsafe.Add(b, uint32(a)+3392))
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = fU
	fV = *(*int64)(unsafe.Add(b, uint32(a)+3400))
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = fV
	Fn9207(m, a+5504, a+2064)
	b = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	fW = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = fW
	fX = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = fX
	kM = *(*float64)(unsafe.Add(b, uint32(a)+3392))
	Q = d + base.I32_trunc_sat_f64_u(kM)
	dN = *(*int32)(unsafe.Add(b, uint32(Q)))
	if uint32(dN) < 3 {
		goto n
	}
	dO = *(*int32)(unsafe.Add(b, uint32(Q)+8))
	if uint32(dO) <= 2 {
		goto n
	}
	dP = *(*int32)(unsafe.Add(b, uint32(Q)+4))
	n = *(*int64)(unsafe.Add(b, uint32(d+dP)+16))
	if n == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(n) {
		goto aQ
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = n
o:
	bp = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	if 1 < uint64(bp+-1) {
		goto aR
	}
	dp = *(*float64)(unsafe.Add(b, uint32(a)+2992))
	dq = float64(0)
	if base.F64_gt(dp, dq)|base.F64_lt(dp, dq) != 1 {
		A = f
		goto e
	}
	goto b
ab:
	if l&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto d
n:
	bo = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = bo
	goto o
aQ:
	if n&4398046511104 != 0 {
		aM = a + 2992
		*(*int64)(unsafe.Add(b, uint32(aM)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aM))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2992)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto o
aR:
	if bp == 0 {
		A = f
		goto e
	}
	fY = *(*int64)(unsafe.Add(b, uint32(a)+3000))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = fY
	fZ = *(*int64)(unsafe.Add(b, uint32(a)+2992))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = fZ
	dQ = Fn10003(m, a+2048)
	b = m.M
	if dQ == 0 {
		A = f
		goto e
	}
	goto b
aI:
	I = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = I
	f9 = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = f9
	ga = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = ga
	gb = *(*int64)(unsafe.Add(b, uint32(a)+3424))
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = gb
	gc = *(*int64)(unsafe.Add(b, uint32(a)+3432))
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = gc
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = I
	Fn8733(m, a+3408, a+1936, a+1920, a+1904)
	b = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	goto aJ
P:
	gI = *(*int64)(unsafe.Add(b, uint32(a)+3384))
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = gI
	gJ = *(*int64)(unsafe.Add(b, uint32(a)+3376))
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = gJ
	goto O
p:
	bF = 4681420894151639040
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = bF
	bG = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = bG
	gE = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = gE
	gF = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = gF
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = bG
	Fn9179(m, a+5504, a+1792, a+1776)
	b = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	gG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = gG
	gH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = gH
	goto P
aL:
	bB = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = bB
	bC = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = bB
	Fn10157(m, a+5504, a+1664, 97264, 6270432)
	b = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = ag
	bD = 4681420894151639040
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = bD
	bE = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = ag
	gA = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = gA
	gB = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = gB
	Fn9870(m, a+5504, a+1648, a+1632, a+1616)
	b = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	gC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = gC
	gD = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = gD
	goto O
aK:
	gq = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = gq
	gr = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = gr
	Fn8778(m, a+2224, a+1888)
	b = m.M
	by = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	if 1 < uint64(by+-1) {
		goto aS
	}
	dr = *(*float64)(unsafe.Add(b, uint32(a)+2224))
	ds = float64(0)
	if base.F64_gt(dr, ds)|base.F64_lt(dr, ds) == 1 {
		goto Q
	}
	goto p
aM:
	bw = 4681420894151639040
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = bw
	bx = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = bx
	gj = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = gj
	gk = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = gk
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = bx
	Fn9192(m, a+5504, a+1696, a+1680)
	b = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	gl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = gl
	gm = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = gm
	goto aN
Q:
	gu = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = gu
	gv = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = gv
	Fn10157(m, a+5504, a+1856, 97264, 4688160)
	b = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = ae
	bz = 4681420894151639040
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = bz
	bA = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = ae
	gw = *(*int64)(unsafe.Add(b, uint32(a)+3408))
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = gw
	gx = *(*int64)(unsafe.Add(b, uint32(a)+3416))
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = gx
	Fn9870(m, a+5504, a+1840, a+1824, a+1808)
	b = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	gy = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = gy
	gz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = gz
	goto P
aS:
	if by == 0 {
		goto p
	}
	gs = *(*int64)(unsafe.Add(b, uint32(a)+2232))
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = gs
	gt = *(*int64)(unsafe.Add(b, uint32(a)+2224))
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = gt
	d3 = Fn10003(m, a+1872)
	b = m.M
	if d3 == 0 {
		goto p
	}
	goto Q
aO:
	gO = *(*int64)(unsafe.Add(b, uint32(a)+3400))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = gO
	gP = *(*int64)(unsafe.Add(b, uint32(a)+3392))
	*(*int64)(unsafe.Add(b, uint32(l0))) = gP
	goto aP
f:
	bT = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = bT
	goto g
I:
	g0 = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = g0
	g1 = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = g1
	Fn9207(m, a+3312, a+1504)
	b = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	g2 = *(*int64)(unsafe.Add(b, uint32(a)+3320))
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = g2
	g3 = *(*int64)(unsafe.Add(b, uint32(a)+3312))
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = g3
	g4 = *(*int64)(unsafe.Add(b, uint32(a)+3344))
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = g4
	g5 = *(*int64)(unsafe.Add(b, uint32(a)+3352))
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = g5
	Fn9207(m, a+5504, a+1488)
	b = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	g6 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = g6
	g7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = g7
	aR = base.B2i32(bO == 0) | base.B2i32(aO != 0)
	b5 = ak
	goto ai
G:
	if k&-129 != 67 {
		goto aT
	}
	bP = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = bP
	gU = *(*int64)(unsafe.Add(b, uint32(a)+3360))
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = gU
	gV = *(*int64)(unsafe.Add(b, uint32(a)+3368))
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = gV
	bQ = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = bP
	Fn9060(m, a+3296, a+1440, a+1424)
	b = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	am = al
	goto J
ad:
	if o&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto g
aT:
	bR = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = bR
	bS = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = bS
	gW = *(*int64)(unsafe.Add(b, uint32(a)+3360))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = gW
	gX = *(*int64)(unsafe.Add(b, uint32(a)+3368))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = gX
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = bS
	Fn9878(m, a+5504, a+1472, a+1456)
	b = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	gY = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = gY
	gZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = gZ
	am = al
	goto J
h:
	b2 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = b2
	goto i
af:
	if k&-129 != 67 {
		goto aU
	}
	bY = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = bY
	bZ = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = bZ
	hc = *(*int64)(unsafe.Add(b, uint32(a)+3360))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = hc
	hd = *(*int64)(unsafe.Add(b, uint32(a)+3368))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = hd
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = bZ
	Fn9060(m, a+5504, a+1376, a+1360)
	b = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	he = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = he
	hf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = hf
	goto K
ag:
	if p&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto i
aU:
	b0 = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = b0
	b1 = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = b1
	hg = *(*int64)(unsafe.Add(b, uint32(a)+3360))
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = hg
	hh = *(*int64)(unsafe.Add(b, uint32(a)+3368))
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = hh
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = b1
	Fn9878(m, a+5504, a+1408, a+1392)
	b = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	hi = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = hi
	hj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = hj
	goto K
al:
	ce = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = ce
	cf = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = ce
	Fn10157(m, a+5504, a+1312, 111680, 6268344)
	b = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = cg
	ch = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = cg
	ik = *(*int64)(unsafe.Add(b, uint32(a)+3336))
	if ik&4294967167 != 67 {
		goto aV
	}
	il = *(*int64)(unsafe.Add(b, uint32(a)+3336))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = il
	im = *(*int64)(unsafe.Add(b, uint32(a)+3328))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = im
aW:
	ip = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = ip
	iq = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = iq
	ir = *(*int64)(unsafe.Add(b, uint32(a)+3296))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = ir
	is = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = is
	Fn10157(m, a+3072, a+1280, 139696, 6268416)
	b = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	it = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	if it&4294967167 != 67 {
		goto aX
	}
	iu = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = iu
	iv = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = iv
aY:
	ci = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = ci
	cj = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = cj
	iy = *(*int64)(unsafe.Add(b, uint32(a)+3088))
	*(*int64)(unsafe.Add(b, uint32(aK))) = iy
	iz = *(*int64)(unsafe.Add(b, uint32(a)+3096))
	*(*int64)(unsafe.Add(b, uint32(aK)+8)) = iz
	*(*int64)(unsafe.Add(b, uint32(aJ))) = cj
	*(*int64)(unsafe.Add(b, uint32(aJ)+8)) = ci
	ap = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = 4693603757865304064
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = 4687606746569506816
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = 4693603826584780800
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = ap
	Fn10143(m, a+3024, 5, a+2640)
	b = m.M
	iA = *(*int64)(unsafe.Add(b, uint32(a)+3136))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = iA
	iB = *(*int64)(unsafe.Add(b, uint32(a)+3144))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = iB
	iC = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = iC
	iD = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = iD
	iE = *(*int64)(unsafe.Add(b, uint32(a)+3024))
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = iE
	iF = *(*int64)(unsafe.Add(b, uint32(a)+3032))
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = iF
	Fn9870(m, a+5504, a+1248, a+1232, a+1216)
	b = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	iG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = iG
	iH = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = iH
	goto as
am:
	hU = *(*int64)(unsafe.Add(b, uint32(a)+3336))
	if hU&4294967167 != 67 {
		goto aZ
	}
	hV = *(*int64)(unsafe.Add(b, uint32(a)+3336))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = hV
	hW = *(*int64)(unsafe.Add(b, uint32(a)+3328))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = hW
a0:
	hZ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = hZ
	h0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = h0
	h1 = *(*int64)(unsafe.Add(b, uint32(a)+3296))
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = h1
	h2 = *(*int64)(unsafe.Add(b, uint32(a)+3304))
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = h2
	Fn10157(m, a+5504, a+1072, 139696, 4666920)
	b = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	ca = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = ca
	h3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = h3
	if ca&4294967167 != 67 {
		goto a1
	}
	h4 = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = h4
	h5 = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = h5
a2:
	cb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = cc
	h8 = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(aG))) = h8
	h9 = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(aG)+8)) = h9
	*(*int64)(unsafe.Add(b, uint32(aF))) = cc
	*(*int64)(unsafe.Add(b, uint32(aF)+8)) = cb
	ao = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = 4693603757865304064
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = 4687606746569506816
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = 4693603826584780800
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = ao
	Fn10143(m, a+3184, 5, a+2736)
	b = m.M
	B = Fn10049(m, aE, 72)
	b = m.M
	C = d + B
	*(*int64)(unsafe.Add(b, uint32(C)+8)) = 2
	*(*int32)(unsafe.Add(b, uint32(C)+4)) = B + 16
	aS = 0
	*(*int32)(unsafe.Add(b, uint32(C))) = aS
	ia = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = ia
	ib = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = ib
	Fn10109(m, B, aS, a+1040)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(C))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2720)) = base.F64_convert_i32_u(B)
	cd = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = cd
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = cd
	ic = *(*int64)(unsafe.Add(b, uint32(a)+3440))
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = ic
	id = *(*int64)(unsafe.Add(b, uint32(a)+3448))
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = id
	ie = *(*int64)(unsafe.Add(b, uint32(a)+2720))
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = ie
	Fn9301(m, a+5504, a+1024, a+1008)
	b = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	ig = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = ig
	ih = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = ih
	goto ar
an:
	hz = *(*int64)(unsafe.Add(b, uint32(a)+3336))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = hz
	hA = *(*int64)(unsafe.Add(b, uint32(a)+3328))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = hA
	Fn9072(m, a+5504, a+1184)
	b = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	goto ao
ap:
	hI = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = hI
	hJ = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = hJ
	Fn9072(m, a+5504, a+1152)
	b = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
	goto aq
aZ:
	hX = *(*int64)(unsafe.Add(b, uint32(a)+3336))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = hX
	hY = *(*int64)(unsafe.Add(b, uint32(a)+3328))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = hY
	Fn9072(m, a+5504, a+1088)
	b = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	goto a0
a1:
	h6 = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = h6
	h7 = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = h7
	Fn9072(m, a+5504, a+1056)
	b = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	goto a2
aV:
	in = *(*int64)(unsafe.Add(b, uint32(a)+3336))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = in
	io = *(*int64)(unsafe.Add(b, uint32(a)+3328))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = io
	Fn9072(m, a+5504, a+1296)
	b = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
	goto aW
aX:
	iw = *(*int64)(unsafe.Add(b, uint32(a)+3080))
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = iw
	ix = *(*int64)(unsafe.Add(b, uint32(a)+3072))
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = ix
	Fn9072(m, a+5504, a+1264)
	b = m.M
	eF = m.ExcPending
	if eF != 0 {
		goto a
	}
	goto aY
at:
	iP = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = iP
	iQ = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = iQ
	Fn8796(m, a+5504, a+976)
	b = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	iR = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = iR
	iS = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = iS
	goto L
au:
	iL = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = iL
	iM = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = iM
	Fn8760(m, a+5504, a+960)
	b = m.M
	eI = m.ExcPending
	if eI != 0 {
		goto a
	}
	iN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = iN
	iO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = iO
	goto L
M:
	aT = Fn10115(m, 623624)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3120)) = base.F64_convert_i32_u(aT)
	i2 = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = i2
	i3 = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = i3
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = 72
	Fn10157(m, a+3232, a+896, 622760, 4667136)
	b = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	cm = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = cm
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = cm
	cn = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = cn
	i4 = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = i4
	co = cn & 4294967295
	if co == 72 {
		goto a3
	}
	i5 = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = i5
	i6 = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = i6
	Fn9115(m, a+3200, a+880)
	b = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
	i7 = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = i7
	i8 = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = i8
	Fn10116(m, a+864)
	b = m.M
a3:
	aU = d + aT
	kT = *(*float64)(unsafe.Add(b, uint32(a)+3216))
	aV = base.I32_trunc_sat_f64_u(kT)
	T = d + aV
	e = 0
R:
	if co != 72 {
		goto a4
	}
	aW = *(*int32)(unsafe.Add(b, uint32(T)))
	if aW <= e {
		goto q
	}
	if uint32(aW) <= uint32(e) {
		goto r
	}
	eP = *(*int32)(unsafe.Add(b, uint32(T)+8))
	if uint32(eP) <= uint32(e) {
		goto r
	}
	eQ = *(*int32)(unsafe.Add(b, uint32(T)+4))
	q = *(*int64)(unsafe.Add(b, uint32(d+eQ+e<<3)))
	if q == 0 {
		goto r
	}
	if 18444492273895866367 < uint64(q) {
		goto a5
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = q
s:
	cC = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = cC
	ju = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = ju
	if base.I32_wrap_i64(cC) != 0 {
		goto a6
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2624)) = base.F64_convert_i32_u(aV)
	cD = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = cD
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = cD
	jv = *(*int64)(unsafe.Add(b, uint32(a)+2624))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = jv
	Fn9424(m, a+3152, a+160, e)
	b = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
a6:
	w = e + 1
t:
	cE = *(*int64)(unsafe.Add(b, uint32(a)+3160))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = cE
	cF = *(*int64)(unsafe.Add(b, uint32(a)+3152))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = cF
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = cE
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = cF
	e3 = *(*int32)(unsafe.Add(b, uint32(aU)+12))
	if e3 == 0 {
		goto a7
	}
	cG = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = cG
	cH = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = cH
	cI = 4682411004372451328
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = cI
	cJ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = cJ
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = cH
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = cG
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = cI
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = cJ
	Fn9303(m, a+3104, a+144, a+128, -378767545)
	b = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	jw = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	if jw&4294967167 != 67 {
		goto a8
	}
	jx = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = jx
	jy = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = jy
a9:
	cK = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = cK
	cL = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = cL
	*(*int64)(unsafe.Add(b, uint32(aD))) = cL
	*(*int64)(unsafe.Add(b, uint32(aD)+8)) = cK
	cM = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = cM
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = 4693603757865304064
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = cM
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = 0
	aY = a + 5504
	Fn10143(m, aY, 3, a+2544)
	b = m.M
	cN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = cN
	cO = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = cO
	jB = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = jB
	jC = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = jC
	jD = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = jD
	jE = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = jE
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = cO
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = cN
	Fn9870(m, aY, a+96, a+80, a+64)
	b = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	jF = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = jF
	jG = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = jG
	e = w
	goto R
av:
	iY = *(*int64)(unsafe.Add(b, uint32(a)+3256))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = iY
	iZ = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = iZ
	i0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = i0
	i1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = i1
	eL = Fn10149(m, a+928, a+912)
	b = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	if eL != 1 {
		goto N
	}
	goto M
r:
	cB = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = cB
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = cB
	goto s
q:
	jf = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	if jf != 0 {
		goto ba
	}
	kV = *(*float64)(unsafe.Add(b, uint32(a)+3200))
	if base.I32_trunc_sat_f64_u(kV) == 0 {
		goto bb
	}
ba:
	Fn10117(m)
	b = m.M
	jg = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = jg
	jh = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = jh
	Fn9116(m, a+5504, a+816)
	b = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
bb:
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+3232)) = z
	eX = *(*int32)(unsafe.Add(b, uint32(aU)+12))
	if eX == 0 {
		goto bc
	}
	cr = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = cr
	cs = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = cs
	ct = 4681420344395825152
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = ct
	cu = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = cu
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = cs
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = cr
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = ct
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = cu
	Fn9303(m, a+5504, a+800, a+784, -2121884290)
	b = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	cv = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = cv
	cw = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = cw
	cx = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = cx
	cy = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = cy
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = cx
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = cy
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = cw
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = cv
	ji = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = ji
	jj = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = jj
	Fn9870(m, a+5504, a+768, a+752, a+736)
	b = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	jk = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = jk
	jl = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = jl
bd:
	K = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = K
	jq = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = jq
	jr = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = jr
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = K
	js = *(*int64)(unsafe.Add(b, uint32(a)+3216))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = js
	jt = *(*int64)(unsafe.Add(b, uint32(a)+3224))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = jt
	Fn9870(m, a+5504, a+688, a+672, a+656)
	b = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	goto N
a4:
	i9 = *(*int64)(unsafe.Add(b, uint32(a)+3200))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = i9
	ja = *(*int64)(unsafe.Add(b, uint32(a)+3208))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = ja
	Fn9207(m, a+5504, a+848)
	b = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	jb = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = jb
	jc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = jc
	kU = *(*float64)(unsafe.Add(b, uint32(a)+3200))
	U = d + base.I32_trunc_sat_f64_u(kU)
	eS = *(*int32)(unsafe.Add(b, uint32(U)))
	if uint32(eS) < 3 {
		goto u
	}
	eT = *(*int32)(unsafe.Add(b, uint32(U)+8))
	if uint32(eT) <= 2 {
		goto u
	}
	eU = *(*int32)(unsafe.Add(b, uint32(U)+4))
	r = *(*int64)(unsafe.Add(b, uint32(d+eU)+16))
	if r == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(r) {
		goto be
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = r
v:
	cq = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	if 1 < uint64(cq+-1) {
		goto bf
	}
	du = *(*float64)(unsafe.Add(b, uint32(a)+2608))
	dv = float64(0)
	if base.F64_gt(du, dv)|base.F64_lt(du, dv) != 1 {
		w = e
		goto t
	}
	goto q
a5:
	if q&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto s
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto s
u:
	cp = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = cp
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = cp
	goto v
be:
	if r&4398046511104 != 0 {
		aX = a + 2608
		*(*int64)(unsafe.Add(b, uint32(aX)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(aX))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2608)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto v
bf:
	if cq == 0 {
		w = e
		goto t
	}
	jd = *(*int64)(unsafe.Add(b, uint32(a)+2616))
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = jd
	je = *(*int64)(unsafe.Add(b, uint32(a)+2608))
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = je
	eV = Fn10003(m, a+832)
	b = m.M
	if eV == 0 {
		w = e
		goto t
	}
	goto q
bc:
	cz = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = cz
	cA = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = cA
	jm = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = jm
	jn = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = jn
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = cz
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = cA
	Fn9192(m, a+5504, a+720, a+704)
	b = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	jo = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = jo
	jp = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = jp
	goto bd
a7:
	jH = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	if jH&4294967167 != 67 {
		goto bg
	}
	jI = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = jI
	jJ = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = jJ
bh:
	cP = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = cP
	cQ = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = cQ
	*(*int64)(unsafe.Add(b, uint32(aC))) = cQ
	*(*int64)(unsafe.Add(b, uint32(aC)+8)) = cP
	cR = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = cR
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = 4693603757865304064
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = cR
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = 0
	aZ = a + 5504
	Fn10143(m, aZ, 3, a+2496)
	b = m.M
	jM = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = jM
	jN = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = jN
	D = Fn10049(m, aE, 72)
	b = m.M
	E = d + D
	*(*int64)(unsafe.Add(b, uint32(E)+8)) = 2
	a0 = 16
	*(*int32)(unsafe.Add(b, uint32(E)+4)) = D + a0
	a1 = 0
	*(*int32)(unsafe.Add(b, uint32(E))) = a1
	jO = *(*int64)(unsafe.Add(b, uint32(a)+3112))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = jO
	jP = *(*int64)(unsafe.Add(b, uint32(a)+3104))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = jP
	Fn10109(m, D, a1, a+32)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(E))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+2480)) = base.F64_convert_i32_u(D)
	cS = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = cS
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = cS
	jQ = *(*int64)(unsafe.Add(b, uint32(a)+3120))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = jQ
	jR = *(*int64)(unsafe.Add(b, uint32(a)+3128))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = jR
	jS = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a))) = jS
	Fn9301(m, aZ, a+a0, a)
	b = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	jT = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = jT
	jU = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = jU
	e = w
	goto R
a8:
	jz = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = jz
	jA = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = jA
	Fn9072(m, a+5504, a+112)
	b = m.M
	e5 = m.ExcPending
	if e5 != 0 {
		goto a
	}
	goto a9
bg:
	jK = *(*int64)(unsafe.Add(b, uint32(a)+3176))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = jK
	jL = *(*int64)(unsafe.Add(b, uint32(a)+3168))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = jL
	Fn9072(m, a+5504, a+48)
	b = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	goto bh
k:
	dg = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = dg
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = dg
	goto l
j:
	j5 = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	if j5 != 0 {
		goto bi
	}
	if V == 0 {
		goto bj
	}
bi:
	Fn10117(m)
	b = m.M
	j6 = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = j6
	j7 = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = j7
	Fn9116(m, a+5504, a+560)
	b = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
bj:
	j8 = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = j8
	j9 = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = j9
	Fn10157(m, a+5504, a+544, 622176, 4668576)
	b = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = ar
	c0 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = c0
	c1 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = c1
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = c1
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = c0
	a7 = 0
	c2 = ar & 4294967295
	if c2 == 72 {
		Y = a7
		goto bk
	}
	ka = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = ka
	kb = *(*int64)(unsafe.Add(b, uint32(a)+3288))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = kb
	Fn9115(m, a+5504, a+528)
	b = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = c3
	c4 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = c4
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = c4
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = c3
	Fn10116(m, a+512)
	b = m.M
	kY = *(*float64)(unsafe.Add(b, uint32(a)+3232))
	Y = base.I32_trunc_sat_f64_u(kY)
bk:
	Z = d + Y
	kZ = *(*float64)(unsafe.Add(b, uint32(a)+3248))
	a8 = base.I32_trunc_sat_f64_u(kZ)
	aa = d + a8
	h = a7
bl:
	if c2 != 72 {
		goto bm
	}
	a9 = *(*int32)(unsafe.Add(b, uint32(aa)))
	if a9 <= h {
		goto w
	}
	if uint32(a9) <= uint32(h) {
		goto x
	}
	fl = *(*int32)(unsafe.Add(b, uint32(aa)+8))
	if uint32(fl) <= uint32(h) {
		goto x
	}
	fm = *(*int32)(unsafe.Add(b, uint32(aa)+4))
	u = *(*int64)(unsafe.Add(b, uint32(d+fm+h<<3)))
	if u == 0 {
		goto x
	}
	if 18444492273895866367 < uint64(u) {
		goto bn
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = u
y:
	dc = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = dc
	kx = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = kx
	if base.I32_wrap_i64(dc) != 0 {
		goto bo
	}
	*(*float64)(unsafe.Add(b, uint32(a)+2352)) = base.F64_convert_i32_u(a8)
	dd = 72
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = dd
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = dd
	ky = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ky
	Fn9424(m, a+5504, a+320, h)
	b = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	kz = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = kz
	kA = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = kA
bo:
	F = h + 1
	x = a + 3184
z:
	at = *(*int64)(unsafe.Add(b, uint32(x)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = at
	au = *(*int64)(unsafe.Add(b, uint32(x)))
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+3184)) = z
	fC = *(*int32)(unsafe.Add(b, uint32(i)))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = au
	Fn1980(m, a+5504, fC, a+304)
	b = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = de
	df = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = df
	N = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = N
	kB = *(*int64)(unsafe.Add(b, uint32(a)+3184))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = kB
	kC = *(*int64)(unsafe.Add(b, uint32(a)+3192))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = kC
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = de
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = df
	Fn9870(m, a+5504, a+288, a+272, a+256)
	b = m.M
	fE = m.ExcPending
	if fE != 0 {
		goto a
	}
	h = F
	goto bl
ay:
	jZ = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = jZ
	j0 = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = j0
	Fn9207(m, a+5504, a+592)
	b = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	j1 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = j1
	j2 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = j2
	fe = *(*int32)(unsafe.Add(b, uint32(W)))
	if uint32(fe) < 3 {
		goto A
	}
	ff = *(*int32)(unsafe.Add(b, uint32(W)+8))
	if uint32(ff) <= 2 {
		goto A
	}
	fg = *(*int32)(unsafe.Add(b, uint32(W)+4))
	t = *(*int64)(unsafe.Add(b, uint32(d+fg)+16))
	if t == 0 {
		goto A
	}
	if 18444492273895866367 < uint64(t) {
		goto bp
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = t
B:
	cZ = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	if 1 < uint64(cZ+-1) {
		goto bq
	}
	dw = *(*float64)(unsafe.Add(b, uint32(a)+2384))
	dx = float64(0)
	if base.F64_gt(dw, dx)|base.F64_lt(dw, dx) != 1 {
		G = g
		y = a + 3152
		goto m
	}
	goto j
az:
	if s&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto l
A:
	cY = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = cY
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = cY
	goto B
bp:
	if t&4398046511104 != 0 {
		a5 = a + 2384
		*(*int64)(unsafe.Add(b, uint32(a5)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(a5))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto B
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2384)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto B
bq:
	a6 = a + 3152
	if cZ == 0 {
		G = g
		y = a6
		goto m
	}
	j3 = *(*int64)(unsafe.Add(b, uint32(a)+2392))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = j3
	j4 = *(*int64)(unsafe.Add(b, uint32(a)+2384))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = j4
	fh = Fn10003(m, a+576)
	b = m.M
	if fh == 0 {
		G = g
		y = a6
		goto m
	}
	goto j
x:
	db = 0
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = db
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = db
	goto y
w:
	ki = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	if ki != 0 {
		goto br
	}
	if Y == 0 {
		goto bs
	}
br:
	Fn10117(m)
	b = m.M
	kj = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = kj
	kk = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = kk
	Fn9116(m, a+5504, a+464)
	b = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
bs:
	kl = *(*int64)(unsafe.Add(b, uint32(a)+3264))
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = kl
	km = *(*int64)(unsafe.Add(b, uint32(a)+3272))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = km
	Fn10157(m, a+5504, a+448, 622144, 4688016)
	b = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = c7
	c8 = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = c8
	fu = *(*int32)(unsafe.Add(b, uint32(i)))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = c7
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = c8
	Fn1982(m, a+3056, fu, a+432)
	b = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	kn = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = kn
	ko = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = ko
	Fn8719(m, a+5504, a+416)
	b = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	k0 = *(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	if base.F64_eq(k0, float64(0)) != 0 {
		goto bt
	}
	as = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = as
	kp = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = kp
	if as == 0 {
		goto S
	}
	if as != 7 {
		goto bu
	}
	k1 = *(*float64)(unsafe.Add(b, uint32(a)+3280))
	if base.I32_trunc_sat_f64_u(k1) == 0 {
		goto S
	}
bu:
	fx = Fn10113(m, aA+7308, j)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+3248)) = base.F64_convert_i32_u(fx)
	c9 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = c9
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = c9
	kq = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = kq
	kr = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = kr
	ks = *(*int64)(unsafe.Add(b, uint32(a)+3248))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = ks
	Fn9892(m, a+5504, a+352, a+336)
	b = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
T:
	kw = int64(*(*uint32)(unsafe.Add(b, uint32(a)+3416)))
	bn = kw
	f = A
	goto Z
bm:
	kc = *(*int64)(unsafe.Add(b, uint32(a)+3232))
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = kc
	kd = *(*int64)(unsafe.Add(b, uint32(a)+3240))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = kd
	Fn9207(m, a+5504, a+496)
	b = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	ke = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = ke
	kf = *(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = kf
	fo = *(*int32)(unsafe.Add(b, uint32(Z)))
	if uint32(fo) < 3 {
		goto C
	}
	fp = *(*int32)(unsafe.Add(b, uint32(Z)+8))
	if uint32(fp) <= 2 {
		goto C
	}
	fq = *(*int32)(unsafe.Add(b, uint32(Z)+4))
	v = *(*int64)(unsafe.Add(b, uint32(d+fq)+16))
	if v == 0 {
		goto C
	}
	if 18444492273895866367 < uint64(v) {
		goto bv
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = v
D:
	c6 = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	if 1 < uint64(c6+-1) {
		goto bw
	}
	dy = *(*float64)(unsafe.Add(b, uint32(a)+2336))
	dz = float64(0)
	if base.F64_gt(dy, dz)|base.F64_lt(dy, dz) != 1 {
		F = h
		x = a + 3152
		goto z
	}
	goto w
bn:
	if u&4398046511104 != 0 {
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = 4
		*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto y
	}
	*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto y
C:
	c5 = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = c5
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = c5
	goto D
bv:
	if v&4398046511104 != 0 {
		ba = a + 2336
		*(*int64)(unsafe.Add(b, uint32(ba)+8)) = 4
		*(*float64)(unsafe.Add(b, uint32(ba))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto D
	}
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(b, uint32(a)+2336)) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto D
bw:
	bb = a + 3152
	if c6 == 0 {
		F = h
		x = bb
		goto z
	}
	kg = *(*int64)(unsafe.Add(b, uint32(a)+2344))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = kg
	kh = *(*int64)(unsafe.Add(b, uint32(a)+2336))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = kh
	fr = Fn10003(m, a+480)
	b = m.M
	if fr == 0 {
		F = h
		x = bb
		goto z
	}
	goto w
S:
	Fn10017(m, 42, 97192)
	b = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	*(*float64)(unsafe.Add(b, uint32(a)+3280)) = z
	da = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = da
	L = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = da
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = L
	kt = *(*int64)(unsafe.Add(b, uint32(a)+3056))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = kt
	ku = *(*int64)(unsafe.Add(b, uint32(a)+3064))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = ku
	kv = *(*int64)(unsafe.Add(b, uint32(a)+3280))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = kv
	Fn9870(m, a+5504, a+400, a+384, a+368)
	b = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	goto T
	goto T
}
func Fn5657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var dm, b, dn, do, dp, dq, dr, d, o, C, F, ds, i, as, dt, du int32
	var dv, dw, dx, dy, dz, at, au, f, dA, av, Y, aw, ax, e, ay, dB int32
	var dC, az, dD, Z, dE, dF, dG, aA, dH, dI, dJ, dK, dL, dM, aB, D int32
	var G, dN, j, aC, dO, dP, dQ, dR, aD, dS, dT, dU, aE, aF, dV, dW int32
	var dX, dY, dZ, d0, aG, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb int32
	var ec, ed, ee, ef, aH, eg, eh, aI, y, aJ, ei, ej, ek, el, em, aK int32
	var en, eo, aL, z, aM, ep, eq, er, es, et, eu, ev, ew, ex, ey, aN int32
	var ez, eA, eB, aO, g, aP, eC, aQ, eD, eE, eF, eG, eH, eI, H, I int32
	var aR, eJ, eK, eL, eM, eN, eO, k, eP, eQ, eR, eS, eT, eU, eV, l int32
	var n, eW, aa, eX, eY, eZ, aS, e0, e1, e2, e3, ab, e4, e5, e6, aT int32
	var e7, e8, e9, fa, fb, fc, fd, ac, fe, ff, fg, aU, fh, fi, fj, aV int32
	var A, aW, fk, fl, fm, ad, fn, fo, fp, aX, fq, fr, fs, aY, B, aZ int32
	var ft, fu, J, K, a0, fv, a1, fw, fx, fy, fz, a2, fA, a3, h, a4 int32
	var fB, a5, fC, fD, fE, fF, fG, L, N, a6, a7, fH, fI, fJ, fK int32
	var c, fL, fM, a8, a9, ba, fN, fO, fP, fQ, fR, bb, fS, fT, fU, fV int64
	var fW, fX, fY, fZ, bc, bd, f0, f1, be, f2, bf, bg, bh, f3, f4, f5 int64
	var f6, p, f7, f8, f9, ga, q, bi, bj, gb, gc, gd, ge, gf, gg, gh int64
	var bk, bl, gi, gj, bm, gk, gl, gm, gn, bn, gp, gq, gr, gs, gt, bo int64
	var gu, gv, gw, gx, gy, gz, bp, bq, gA, gB, br, bs, gC, gD, O, gE int64
	var gF, gG, bt, bu, bv, gH, gI, gJ, gK, gL, gM, gN, P, gO, gP, gQ int64
	var gR, gS, gT, bw, bx, ae, af, by, bz, gU, gV, bA, bB, gW, gX, gY int64
	var gZ, g0, bC, g1, g2, bD, bE, ag, ah, bF, bG, g3, g4, g5, g6, bH int64
	var bI, bJ, bK, g7, g8, g9, ha, hb, hc, bL, hd, he, hf, hg, hh, hi int64
	var hj, hk, hl, hm, hn, bM, r, bN, bO, ho, bP, hp, hq, hr, bQ, bR int64
	var bS, hs, ht, hu, hv, bT, hw, hx, hy, hz, hA, bU, s, bV, bW, hB int64
	var bX, hC, hD, hE, bY, bZ, b0, b1, hF, hG, hH, hI, b2, hJ, hK, hL int64
	var hM, hN, b3, b4, b5, b6, hO, hP, hQ, hR, hS, hT, hU, hV, b7, hW int64
	var hX, hY, b8, t, b9, ca, hZ, cb, h0, h1, h2, cc, cd, ce, cf, E int64
	var h3, Q, h4, h5, h6, h7, h8, cg, h9, ia, ib, ic, id, ai, aj, ie int64
	var ig, ih, ii, ij, ik, il, im, ch, in, io, ip, iq, ir, is, it, ci int64
	var cj, iu, iv, iw, ix, iy, iz, ck, cl, iA, cm, iB, ak, al, cn, iC int64
	var iD, iE, iF, iG, iH, iI, iJ, co, cp, iK, iL, iM, iN, iO, iP, iQ int64
	var iR, iS, iT, iU, iV, R, u, cq, cr, iW, iX, iY, iZ, cs, ct, i0 int64
	var i1, i2, i3, cu, cv, i4, cw, i5, i6, i7, cx, cy, i8, i9, v, cz int64
	var cA, ja, jb, jc, jd, cB, cC, je, jf, jg, jh, cD, cE, ji, cF, jj int64
	var jk, jl, jm, jn, jo, jp, jq, jr, cG, js, jt, cH, cI, cJ, cK, ju int64
	var jv, w, jw, am, cL, jx, jy, an, cM, cN, jz, jA, jB, jC, cO, cP int64
	var jD, jE, jF, jG, jH, jI, cQ, jJ, jK, jL, jM, jN, jO, jP, jQ, jR int64
	var jS, jT, jU, jV, x, cR, cS, jW, jX, jY, jZ, cT, cU, j0, j1, j2 int64
	var j3, cV, cW, j4, cX, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf int64
	var cY, kg, kh, ki, kj, kk, cZ, kl, km, kn, ko, kp, S, kq, kr, ks int64
	var c0, c1, c2, kt, ku, kv, kw, kx, c3, c4, c5, ky, kz, kA, kB, T int64
	var U, kC, c6, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP int64
	var c7, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4 int64
	var k5, V, k6, k7, c8, c9, W, k8, k9, da, db, la, dc, dd, lb, lc float64
	var de, df, ld, le, lf, lg, lh, dg, dh, li, lj, lk, ll, lm, ln, lo float64
	var lp, ao, ap, lq, lr, ls, lt, di, lu, lv, lw, dj, dk, lx, dl, ly float64
	var aq, lz, lA, lB, lC, lD, lE, lF, ar, X, lG, lH float64
	_ = eW
	dm = m.G0
	b = dm - 5584
	m.G0 = b
	if 33030144 <= uint32(b+3536) {
		goto w
	}
	dn = *(*int32)(unsafe.Add(a, _consts[36]))
	if uint32(dn-(b+3536)) < 131073 {
		goto w
	}
	Fn8678(m, b+3536)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
w:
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
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = c
	fL = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = fM
	Fn10157(m, b+3520, b+2368, 704872, 5390808)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	dq = *(*int32)(unsafe.Add(a, uint32(b)+3528))
	if dq != 7 {
		goto x
	}
	k5 = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	if base.I32_trunc_sat_f64_u(k5) != 0 {
		goto x
	}
	a8 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3144)) = a8
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3136)) = a9
	*(*int64)(unsafe.Add(a, uint32(b))) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a8
	Fn5616(m, l0, l1, b)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
c:
	m.G0 = b + 5584
	return
a:
	return
h:
	Fn10017(m, 42, 243456)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = 37
	V = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+3520)) = V
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	o = d + l1
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(o)+1120)))
	k6 = *(*float64)(unsafe.Add(a, uint32(o)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = k6
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = ba
	fN = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = fN
	C = b + 3120
	F = b + 2352
	ds = m.G0
	i = ds - 48
	m.G0 = i
	as = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if as == 6 {
		goto T
	}
	if as != 33 {
		goto U
	}
	fO = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = fP
	Fn8721(m, i+32, i+16)
	a = m.M
	fQ = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i))) = fR
	Fn8779(m, C, i)
	a = m.M
y:
	m.G0 = i + 48
	bb = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	if 1 < uint64(bb+-1) {
		goto V
	}
	c8 = *(*float64)(unsafe.Add(a, uint32(b)+3120))
	c9 = float64(0)
	if base.F64_gt(c8, c9)|base.F64_lt(c8, c9) == 1 {
		goto z
	}
	goto h
T:
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 2
	dt = *(*int32)(unsafe.Add(a, _consts[0]))
	k7 = *(*float64)(unsafe.Add(a, uint32(F)))
	du = *(*int32)(unsafe.Add(a, uint32(dt+base.I32_trunc_sat_f64_u(k7))))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(du)+uint32(_consts[46]))))
	*(*float64)(unsafe.Add(a, uint32(C))) = base.F64_convert_i32_u(int32(uint32(dv)>>4) & 1)
	goto y
U:
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(C))) = 0
	goto y
z:
	Fn9120(m, b+3472, 4)
	a = m.M
	fU = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = fV
	Fn10157(m, b+3456, b+2320, 376, 5390880)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	fW = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = fZ
	Fn9306(m, b+3104, b+2304, b+2288)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3096)) = -2251799813685248
	bc = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = bd
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = bd
	Fn9895(m, b+3504, b+2272, b+2256, b+2240, 0, b+3096)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	at = 0
	au = Fn10106(m, at, 2)
	a = m.M
	f = d + au
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	W = base.F64_convert_i32_u(au)
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = W
	be = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = be
	f2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = f2
	bf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = bf
	bg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = bg
	bh = be & 4294967295
	if bh == bg {
		goto W
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = f4
	Fn9115(m, b+3488, b+2224)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = f6
	Fn10116(m, b+2208)
	a = m.M
W:
	k8 = *(*float64)(unsafe.Add(a, uint32(b)+3520))
	av = base.I32_trunc_sat_f64_u(k8)
	Y = d + av
	aw = b + 2760
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	e = 0
b:
	if bh != 72 {
		goto X
	}
	ay = *(*int32)(unsafe.Add(a, uint32(Y)))
	if ay <= e {
		goto i
	}
	if uint32(ay) <= uint32(e) {
		goto j
	}
	dB = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if uint32(dB) <= uint32(e) {
		goto j
	}
	dC = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	p = *(*int64)(unsafe.Add(a, uint32(d+dC+e<<3)))
	if p == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(p) {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = p
k:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = cl
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = iA
	if base.I32_wrap_i64(cl) != 0 {
		goto Z
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3080)) = base.F64_convert_i32_u(av)
	cm = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3088)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cm
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3080))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = iB
	Fn9424(m, b+3424, b+1040, e)
	a = m.M
	eO = m.ExcPending
	if eO != 0 {
		goto a
	}
Z:
	k = e + 1
l:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = 37
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = al
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = ak
	cn = int64(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[47]))))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = cn
	lt = *(*float64)(unsafe.Add(a, uint32(o)+uint32(_consts[48])))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = lt
	if cn != 9 {
		goto aa
	}
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = iD
	Fn10157(m, b+3360, b+928, 3152, 5390952)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto a
	}
	iE = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = iE
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = iF
	Fn10157(m, b+3344, b+912, 3152, 5391024)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = iJ
	Fn9603(m, b+3104, b+896, b+880)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
ab:
	R = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	di = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	*(*float64)(unsafe.Add(a, uint32(b)+3392)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+3400)) = R
	if R == 0 {
		e = k
		goto b
	}
	l = base.I32_trunc_sat_f64_u(di)
	if R != 7 {
		goto ac
	}
	if l == 0 {
		e = k
		goto b
	}
ac:
	n = base.I32_wrap_i64(R)
	eW = base.B2i32(n != 72)
	if n != 72 {
		goto ad
	}
	aa = d + l
	eX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(eX) < 2 {
		goto m
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if uint32(eY) <= 1 {
		goto m
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	u = *(*int64)(unsafe.Add(a, uint32(d+eZ)+8))
	if u == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(u) {
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = u
n:
	cv = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = cv
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = i4
	if base.I32_wrap_i64(cv) != 0 {
		goto af
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3048)) = base.F64_convert_i32_u(l)
	cw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3056)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cw
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3048))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = i5
	Fn9424(m, b+3376, b+800, 1)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
af:
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = i7
A:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	if cx == 0 {
		e = k
		goto b
	}
	if cx != 7 {
		goto ag
	}
	lu = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	if base.I32_trunc_sat_f64_u(lu) == 0 {
		e = k
		goto b
	}
ag:
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = V
	cy = int64(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[49]))))
	lv = *(*float64)(unsafe.Add(a, uint32(o)+uint32(_consts[50])))
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = lv
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cy
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = i8
	Fn10157(m, b+3104, b+784, 217808, 5391096)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = i9
	lw = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = lw
	if n != 72 {
		goto ah
	}
	ab = d + l
	e4 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(e4) < 2 {
		goto o
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if uint32(e5) <= 1 {
		goto o
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	v = *(*int64)(unsafe.Add(a, uint32(d+e6)+8))
	if v == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(v) {
		goto ai
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = v
p:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = cE
	ji = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = ji
	if base.I32_wrap_i64(cE) != 0 {
		goto aj
	}
	*(*float64)(unsafe.Add(a, uint32(b)+3000)) = base.F64_convert_i32_u(l)
	cF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3008)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cF
	jj = *(*int64)(unsafe.Add(a, uint32(b)+3000))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = jj
	Fn9424(m, b+3328, b+704, 1)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
aj:
	jk = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = jl
B:
	jm = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+3344))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = jr
	Fn9870(m, b+2952, b+688, b+672, b+656)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	if 1 < uint64(cG+-1) {
		goto ak
	}
	dj = *(*float64)(unsafe.Add(a, uint32(b)+2952))
	dk = float64(0)
	if base.F64_gt(dj, dk)|base.F64_lt(dj, dk) == 1 {
		goto C
	}
D:
	S = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = S
	kq = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = kq
	if S == 0 {
		goto al
	}
	lF = *(*float64)(unsafe.Add(a, uint32(b)+3328))
	a1 = base.I32_trunc_sat_f64_u(lF)
	if S != 7 {
		goto E
	}
	if a1 != 0 {
		goto E
	}
al:
	Fn10017(m, 42, 97192)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	if bb == 0 {
		goto h
	}
	fS = *(*int64)(unsafe.Add(a, uint32(b)+3128))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+3120))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = fT
	dw = Fn10003(m, b+2336)
	a = m.M
	if dw == 0 {
		goto h
	}
	goto z
j:
	ck = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = ck
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = ck
	goto k
i:
	gd = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	if gd != 0 {
		goto am
	}
	la = *(*float64)(unsafe.Add(a, uint32(b)+3488))
	if base.I32_trunc_sat_f64_u(la) == 0 {
		goto an
	}
am:
	Fn10117(m)
	a = m.M
	ge = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = gf
	Fn9116(m, b+3104, b+2160)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
an:
	gg = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = gh
	Fn10157(m, b+3104, b+2144, 609056, 5391456)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	bk = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3528)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3520)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = bk
	gi = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = gj
	Fn9881(m, b+2696, b+2128, b+2112)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	bm = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	if 1 < uint64(bm+-1) {
		goto ao
	}
	dc = *(*float64)(unsafe.Add(a, uint32(b)+2696))
	dd = float64(0)
	if base.F64_gt(dc, dd)|base.F64_lt(dc, dd) == 1 {
		goto F
	}
G:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(aB) < 2 {
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+3488)) = V
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(o)+1120)))
	lb = *(*float64)(unsafe.Add(a, uint32(o)+1112))
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = lb
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = bn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = gp
	D = b + 2680
	G = b + 1856
	dN = m.G0
	j = dN - 48
	m.G0 = j
	aC = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if aC == 6 {
		goto aq
	}
	if aC != 33 {
		goto ar
	}
	gq = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = gr
	Fn8721(m, j+32, j+16)
	a = m.M
	gs = *(*int64)(unsafe.Add(a, uint32(j)+40))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(j))) = gt
	Fn8779(m, D, j)
	a = m.M
H:
	m.G0 = j + 48
	bo = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	if 1 < uint64(bo+-1) {
		goto as
	}
	de = *(*float64)(unsafe.Add(a, uint32(b)+2680))
	df = float64(0)
	if base.F64_gt(de, df)|base.F64_lt(de, df) == 1 {
		goto I
	}
J:
	Fn10017(m, 42, 243456)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = f8
	Fn9207(m, b+3104, b+2192)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = ga
	k9 = *(*float64)(unsafe.Add(a, uint32(b)+3488))
	Z = d + base.I32_trunc_sat_f64_u(k9)
	dE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(dE) < 3 {
		goto q
	}
	dF = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if uint32(dF) <= 2 {
		goto q
	}
	dG = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	q = *(*int64)(unsafe.Add(a, uint32(d+dG)+16))
	if q == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(q) {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = q
r:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	if 1 < uint64(bj+-1) {
		goto au
	}
	da = *(*float64)(unsafe.Add(a, uint32(b)+3064))
	db = float64(0)
	if base.F64_gt(da, db)|base.F64_lt(da, db) != 1 {
		k = e
		goto l
	}
	goto i
Y:
	if p&4398046511104 != 0 {
		az = b + 3104
		*(*int64)(unsafe.Add(a, uint32(az)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(az))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto k
q:
	bi = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+3064)) = bi
	goto r
at:
	if q&4398046511104 != 0 {
		aA = b + 3064
		*(*int64)(unsafe.Add(a, uint32(aA)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aA))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3072)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3064)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto r
au:
	if bj == 0 {
		k = e
		goto l
	}
	gb = *(*int64)(unsafe.Add(a, uint32(b)+3072))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+3064))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = gc
	dH = Fn10003(m, b+2176)
	a = m.M
	if dH == 0 {
		k = e
		goto l
	}
	goto i
F:
	gm = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = gn
	Fn5617(m, l0, l1, b+2080)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	goto c
ao:
	if bm == 0 {
		goto G
	}
	gk = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+2096)) = gl
	dL = Fn10003(m, b+2096)
	a = m.M
	if dL == 0 {
		goto G
	}
	goto F
s:
	hR = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	if hR&4294967167 != 67 {
		goto av
	}
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = hT
aw:
	b7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+2544)) = 4672774884466622464
	hW = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = hW
	lp = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	*(*float64)(unsafe.Add(a, uint32(b)+2528)) = lp
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = 4694304559089057792
	Fn10143(m, b+3104, 3, b+2512)
	a = m.M
	hX = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = hY
	ew = *(*int32)(unsafe.Add(a, uint32(f)))
	if ew == 0 {
		goto ax
	}
	ex = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ex != 0 {
		goto ay
	}
ax:
	b8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = b8
d:
	ca = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = ca
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = hZ
	if base.I32_wrap_i64(ca) != 0 {
		goto az
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = W
	cb = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cb
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = h0
	Fn9424(m, b+3104, b+1312, 0)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = h2
az:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = cc
	Fn10157(m, b+3104, b+1296, 181432, 5392032)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = ce
	Fn10157(m, b+3104, b+1280, 128032, 5392104)
	a = m.M
	eB = m.ExcPending
	if eB != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = E
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = h3
	if E == 0 {
		goto aA
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	if E != 7 {
		Q = E
		ap = ao
		goto K
	}
	if base.I32_trunc_sat_f64_u(ao) != 0 {
		Q = E
		ap = ao
		goto K
	}
aA:
	Q = 7
	ap = float64(0)
K:
	*(*float64)(unsafe.Add(a, uint32(b)+3296)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = Q
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = h4
	aO = 5
	Fn9120(m, b+3104, aO)
	a = m.M
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = h6
	lq = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	g = d + base.I32_trunc_sat_f64_u(lq)
	aP = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(aP)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4694304146772197376
	lr = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = lr
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 4694303528296906752
	*(*uint8)(unsafe.Add(a, uint32(g)+17)) = uint8(h7)
	*(*uint8)(unsafe.Add(a, uint32(g)+18)) = uint8(aP)
	ls = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	*(*float64)(unsafe.Add(a, uint32(g)+48)) = ls
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*uint8)(unsafe.Add(a, uint32(g)+19)) = uint8(h8)
	eC = 7
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(eC)
	*(*int64)(unsafe.Add(a, uint32(g)+56)) = 0
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(aO)
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	if aQ != 0 {
		goto aB
	}
	eD = Fn10115(m, 705216)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2480)) = base.F64_convert_i32_u(eD)
	cg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cg
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2480))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ib
	Fn9394(m, b+3104, b+1264, 2465160, b+1248)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
aC:
	if base.I32_wrap_i64(O) != 72 {
		goto aD
	}
	eF = *(*int32)(unsafe.Add(a, uint32(d+aE)+12))
	if eF == 0 {
		goto aE
	}
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = id
	Fn10157(m, b+3104, b+1168, 111680, 5392176)
	a = m.M
	eG = m.ExcPending
	if eG != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3240)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3232)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ai
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = ii
	Fn9870(m, b+3104, b+1152, b+1136, b+1120)
	a = m.M
	eH = m.ExcPending
	if eH != 0 {
		goto a
	}
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = ik
L:
	iy = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = iz
	Fn5617(m, l0, l1, b+1056)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	goto c
M:
	lo = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = hQ
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = lo
	goto s
t:
	b5 = 4687098222441660416
	*(*int64)(unsafe.Add(a, uint32(b)+2576)) = b5
	b6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = b6
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = hP
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = b6
	Fn9179(m, b+3104, b+1520, b+1504)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	goto M
N:
	Fn10017(m, 42, 97192)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	if aB != 1 {
		goto aF
	}
	hb = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = hc
	Fn10157(m, b+3104, b+2048, 704872, 5392248)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = bL
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = hd
	if base.I32_wrap_i64(bL) != 9 {
		goto aG
	}
	he = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = hf
	Fn8799(m, b+3104, b+2016)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	hg = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = hh
aH:
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = hn
	ed = *(*int32)(unsafe.Add(a, uint32(f)))
	if ed == 0 {
		goto aI
	}
	ee = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ee != 0 {
		goto aJ
	}
aI:
	bM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = bM
e:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = bO
	ho = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = ho
	if base.I32_wrap_i64(bO) != 0 {
		goto aK
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = W
	bP = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = bP
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = hp
	Fn9424(m, b+3104, b+2000, 0)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	hq = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = hr
aK:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = bQ
	Fn10157(m, b+3104, b+1984, 264552, 5392392)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = bS
	hs = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = hs
	li = *(*float64)(unsafe.Add(a, uint32(b)+3376))
	aI = 2
	Fn9120(m, b+3104, aI)
	a = m.M
	ht = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = hu
	lj = *(*float64)(unsafe.Add(a, uint32(b)+3360))
	y = d + base.I32_trunc_sat_f64_u(lj)
	lk = *(*float64)(unsafe.Add(a, uint32(b)+3456))
	*(*float64)(unsafe.Add(a, uint32(y)+24)) = lk
	hv = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*uint8)(unsafe.Add(a, uint32(y)+16)) = uint8(hv)
	*(*uint8)(unsafe.Add(a, uint32(y)+17)) = uint8(bS)
	*(*float64)(unsafe.Add(a, uint32(y)+32)) = li
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(aI)
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	if aJ != 0 {
		goto aL
	}
	ei = Fn10115(m, 705272)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = base.F64_convert_i32_u(ei)
	bT = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bT
	hw = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = hy
	Fn9394(m, b+3104, b+1968, 2465232, b+1952)
	a = m.M
	ej = m.ExcPending
	if ej != 0 {
		goto a
	}
aM:
	hz = *(*int64)(unsafe.Add(a, uint32(b)+3368))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = hA
	ek = *(*int32)(unsafe.Add(a, uint32(f)))
	if ek == 0 {
		goto aN
	}
	el = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if el != 0 {
		goto aO
	}
aN:
	bU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = bU
f:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = bW
	hB = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = hB
	if base.I32_wrap_i64(bW) != 0 {
		goto aP
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2416)) = W
	bX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = bX
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2416))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = hC
	Fn9424(m, b+3104, b+1936, 0)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = hE
aP:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bY
	Fn10157(m, b+3104, b+1920, 181432, 5392464)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = b0
	aL = 2
	Fn9120(m, b+3104, aL)
	a = m.M
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = hG
	ll = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	z = d + base.I32_trunc_sat_f64_u(ll)
	lm = *(*float64)(unsafe.Add(a, uint32(b)+3344))
	*(*float64)(unsafe.Add(a, uint32(z)+24)) = lm
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3352))
	*(*uint8)(unsafe.Add(a, uint32(z)+16)) = uint8(hH)
	ln = *(*float64)(unsafe.Add(a, uint32(b)+3296))
	*(*float64)(unsafe.Add(a, uint32(z)+32)) = ln
	hI = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*uint8)(unsafe.Add(a, uint32(z)+17)) = uint8(hI)
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(aL)
	aM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
	if aM != 0 {
		goto aQ
	}
	ep = Fn10115(m, 705304)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2400)) = base.F64_convert_i32_u(ep)
	b2 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = b2
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2400))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = hL
	Fn9394(m, b+3104, b+1904, 2465304, b+1888)
	a = m.M
	eq = m.ExcPending
	if eq != 0 {
		goto a
	}
aR:
	hM = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = hN
	Fn5616(m, l0, l1, b+1872)
	a = m.M
	er = m.ExcPending
	if er != 0 {
		goto a
	}
	goto c
aq:
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 2
	dO = *(*int32)(unsafe.Add(a, _consts[0]))
	lc = *(*float64)(unsafe.Add(a, uint32(G)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO+base.I32_trunc_sat_f64_u(lc))))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(dP)+uint32(_consts[46]))))
	*(*float64)(unsafe.Add(a, uint32(D))) = base.F64_convert_i32_u(int32(uint32(dQ)>>4) & 1)
	goto H
ar:
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(D))) = 0
	goto H
I:
	aD = b + 3104
	Fn9120(m, aD, 4)
	a = m.M
	gw = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3456)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = gz
	Fn10157(m, aD, b+1824, 376, 5391528)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	bp = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = bq
	gA = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = gB
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bp
	Fn9306(m, b+3104, b+1808, b+1792)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2672)) = -2251799813685248
	br = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+3480))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = bs
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gD
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bs
	Fn9895(m, b+3168, b+1776, b+1760, b+1744, 0, b+2672)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+3176))
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = O
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3168))
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = gE
	if O == 0 {
		goto N
	}
	ld = *(*float64)(unsafe.Add(a, uint32(b)+3488))
	aE = base.I32_trunc_sat_f64_u(ld)
	if O != 7 {
		goto aS
	}
	if aE == 0 {
		goto N
	}
aS:
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = gG
	aF = 0
	dV = *(*int32)(unsafe.Add(a, _consts[6]))
	dW = Fn10113(m, dV+8509, aF)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = base.F64_convert_i32_u(dW)
	le = *(*float64)(unsafe.Add(a, uint32(b)+3472))
	dX = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(le))+12))
	if dX == aF {
		goto aT
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bt
	Fn10157(m, b+3104, b+1728, 97256, 5391816)
	a = m.M
	dY = m.ExcPending
	if dY != 0 {
		goto a
	}
	lf = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	*(*float64)(unsafe.Add(a, uint32(b)+3360)) = lf
	bv = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bv
	gH = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+3360))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gL
	Fn9870(m, b+3104, b+1712, b+1696, b+1680)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	gM = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = gN
aU:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+3432))
	if aG == 81 {
		goto aV
	}
	if aG != 72 {
		goto aW
	}
	lg = *(*float64)(unsafe.Add(a, uint32(b)+3424))
	d1 = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(lg))+12))
	if d1 == 0 {
		goto aX
	}
	bw = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bw
	Fn10157(m, b+3104, b+1488, 97264, 5391888)
	a = m.M
	d2 = m.ExcPending
	if d2 != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = ae
	by = 4687098222441660416
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = by
	bz = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ae
	gU = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = gV
	Fn9870(m, b+3104, b+1472, b+1456, b+1440)
	a = m.M
	d3 = m.ExcPending
	if d3 != 0 {
		goto a
	}
aY:
	lh = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = gY
	*(*float64)(unsafe.Add(a, uint32(b)+3376)) = lh
	goto s
as:
	if bo == 0 {
		goto J
	}
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = gv
	dR = Fn10003(m, b+1840)
	a = m.M
	if dR == 0 {
		goto J
	}
	goto I
aT:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2656)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+2664)) = P
	gO = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = gR
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = P
	Fn8733(m, b+3104, b+1664, b+1648, b+1632)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = gT
	goto aU
aW:
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = g6
	Fn10157(m, b+3104, b+1392, 97264, 6288144)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = bI
	bJ = 4687098222441660416
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = bJ
	bK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = bH
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = g8
	Fn9870(m, b+3104, b+1376, b+1360, b+1344)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3384)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3376)) = ha
	goto s
aV:
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = g0
	Fn8778(m, b+2608, b+1616)
	a = m.M
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	if 1 < uint64(bC+-1) {
		goto aZ
	}
	dg = *(*float64)(unsafe.Add(a, uint32(b)+2608))
	dh = float64(0)
	if base.F64_gt(dg, dh)|base.F64_lt(dg, dh) == 1 {
		goto O
	}
	goto t
aX:
	bA = 4687098222441660416
	*(*int64)(unsafe.Add(a, uint32(b)+2624)) = bA
	bB = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2632)) = bB
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = gX
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = bB
	Fn9192(m, b+3104, b+1424, b+1408)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	goto aY
O:
	bD = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+3368)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+3360)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bD
	Fn10157(m, b+3104, b+1584, 97264, 5391960)
	a = m.M
	d6 = m.ExcPending
	if d6 != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = ag
	bF = 4687098222441660416
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = bF
	bG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = ag
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+3432))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = g4
	Fn9870(m, b+3104, b+1568, b+1552, b+1536)
	a = m.M
	d7 = m.ExcPending
	if d7 != 0 {
		goto a
	}
	goto M
aZ:
	if bC == 0 {
		goto t
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2616))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2608))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = g2
	d5 = Fn10003(m, b+1600)
	a = m.M
	if d5 == 0 {
		goto t
	}
	goto O
aF:
	b3 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = b3
	b4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = b3
	Fn5616(m, l0, l1, b+2064)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	goto c
aG:
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = hj
	Fn10157(m, b+3104, b+2032, 46288, 5392320)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3472)) = hl
	goto aH
aJ:
	ef = *(*int32)(unsafe.Add(a, uint32(f)+4))
	r = *(*int64)(unsafe.Add(a, uint32(d+ef)))
	if r == 0 {
		bN = 0
		*(*int64)(unsafe.Add(a, uint32(b)+3112)) = bN
		*(*int64)(unsafe.Add(a, uint32(b)+3104)) = bN
		goto e
	}
	if !(18444492273895866367 < uint64(r)) {
		*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+3104)) = r
		goto e
	}
	if r&4398046511104 != 0 {
		aH = b + 3104
		*(*int64)(unsafe.Add(a, uint32(aH)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aH))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto e
aL:
	*(*uint16)(unsafe.Add(a, uint32(y)+6)) = uint16(aJ)
	goto aM
aO:
	em = *(*int32)(unsafe.Add(a, uint32(f)+4))
	s = *(*int64)(unsafe.Add(a, uint32(d+em)))
	if s == 0 {
		bV = 0
		*(*int64)(unsafe.Add(a, uint32(b)+3112)) = bV
		*(*int64)(unsafe.Add(a, uint32(b)+3104)) = bV
		goto f
	}
	if !(18444492273895866367 < uint64(s)) {
		*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+3104)) = s
		goto f
	}
	if s&4398046511104 != 0 {
		aK = b + 3104
		*(*int64)(unsafe.Add(a, uint32(aK)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aK))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto f
aQ:
	*(*uint16)(unsafe.Add(a, uint32(z)+6)) = uint16(aM)
	goto aR
av:
	hU = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = hV
	Fn9072(m, b+3104, b+1328)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	goto aw
ay:
	ey = *(*int32)(unsafe.Add(a, uint32(f)+4))
	t = *(*int64)(unsafe.Add(a, uint32(d+ey)))
	if t == 0 {
		b9 = 0
		*(*int64)(unsafe.Add(a, uint32(b)+3112)) = b9
		*(*int64)(unsafe.Add(a, uint32(b)+3104)) = b9
		goto d
	}
	if !(18444492273895866367 < uint64(t)) {
		*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+3104)) = t
		goto d
	}
	if t&4398046511104 != 0 {
		aN = b + 3104
		*(*int64)(unsafe.Add(a, uint32(aN)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aN))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto d
aB:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(aQ)
	goto aC
aD:
	is = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = it
	Fn10157(m, b+3104, b+1232, 111680, 6288216)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3160)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3152)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ci
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ix
	Fn9870(m, b+3104, b+1216, b+1200, b+1184)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	goto L
aE:
	eI = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	H = Fn10049(m, eI, 72)
	a = m.M
	I = d + H
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = H + 16
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(I))) = aR
	il = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = im
	Fn10109(m, H, aR, b+1104)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2464)) = base.F64_convert_i32_u(H)
	ch = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = ch
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ch
	in = *(*int64)(unsafe.Add(a, uint32(b)+3488))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+3496))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2464))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ip
	Fn9301(m, b+3104, b+1088, b+1072)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3248)) = ir
	goto L
aa:
	co = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = co
	Fn10157(m, b+3312, b+1024, 45176, 6287856)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	iK = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+3464))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = iN
	Fn10157(m, b+3280, b+1008, 3152, 6287928)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	iO = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = iP
	Fn10157(m, b+3264, b+992, 3152, 6288000)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3376))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3384))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = iV
	Fn9870(m, b+3104, b+976, b+960, b+944)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	goto ab
m:
	cu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = cu
	goto n
ad:
	if n&-129 != 67 {
		goto a0
	}
	cq = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3032)) = cq
	cr = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3040)) = cr
	iW = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = iX
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cr
	Fn9060(m, b+3104, b+832, b+816)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = iZ
	goto A
ae:
	if u&4398046511104 != 0 {
		aS = b + 3104
		*(*int64)(unsafe.Add(a, uint32(aS)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aS))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto n
a0:
	cs = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+3016)) = cs
	ct = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3024)) = ct
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = i1
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ct
	Fn9878(m, b+3104, b+864, b+848)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3424)) = i3
	goto A
o:
	cD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = cD
	goto p
ah:
	if n&-129 != 67 {
		goto a1
	}
	cz = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2984)) = cz
	cA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2992)) = cA
	ja = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = jb
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cA
	Fn9060(m, b+3104, b+736, b+720)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	jc = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = jd
	goto B
ai:
	if v&4398046511104 != 0 {
		aT = b + 3104
		*(*int64)(unsafe.Add(a, uint32(aT)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aT))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto p
a1:
	cB = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2968)) = cB
	cC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2976)) = cC
	je = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = jf
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cC
	Fn9878(m, b+3104, b+768, b+752)
	a = m.M
	e8 = m.ExcPending
	if e8 != 0 {
		goto a
	}
	jg = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3352)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3344)) = jh
	goto B
C:
	fc = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if fc == 0 {
		goto a2
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = cI
	cJ = 4682411004372451328
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = cJ
	cK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2944)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cK
	Fn9303(m, b+3296, b+624, b+608, -378767545)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	ju = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = jv
	if n != 72 {
		goto a3
	}
	ac = d + l
	fe = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(fe) < 2 {
		goto g
	}
	ff = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if uint32(ff) < 2 {
		goto g
	}
	fg = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	w = *(*int64)(unsafe.Add(a, uint32(d+fg)+8))
	if w == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(w) {
		goto a4
	}
	an = 1
	aq = base.F64_reinterpret_i64(w)
P:
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = an
	*(*float64)(unsafe.Add(a, uint32(b)+3264)) = aq
Q:
	lz = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	jH = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	aV = 2
	Fn9120(m, b+3248, aV)
	a = m.M
	lA = *(*float64)(unsafe.Add(a, uint32(b)+3248))
	A = d + base.I32_trunc_sat_f64_u(lA)
	lB = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	*(*float64)(unsafe.Add(a, uint32(A)+24)) = lB
	jI = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*uint8)(unsafe.Add(a, uint32(A)+16)) = uint8(jI)
	*(*uint8)(unsafe.Add(a, uint32(A)+17)) = uint8(jH)
	*(*float64)(unsafe.Add(a, uint32(A)+32)) = lz
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(aV)
	aW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	if aW != 0 {
		goto a5
	}
	fk = Fn10115(m, 704896)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2872)) = base.F64_convert_i32_u(fk)
	cQ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cQ
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = jL
	Fn9394(m, b+3104, b+512, 2464944, b+496)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
a6:
	jM = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = jM
	jN = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+3312))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+3248))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(b)+3256))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = jR
	Fn9870(m, b+3104, b+480, b+464, b+448)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	jS = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = jT
	e = k
	goto b
ak:
	if cG == 0 {
		goto D
	}
	js = *(*int64)(unsafe.Add(a, uint32(b)+2960))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+2952))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = jt
	fb = Fn10003(m, b+640)
	a = m.M
	if fb == 0 {
		goto D
	}
	goto C
a2:
	jU = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = jV
	if n != 72 {
		goto a7
	}
	ad = d + l
	fn = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(fn) < 2 {
		goto u
	}
	fo = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if uint32(fo) <= 1 {
		goto u
	}
	fp = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	x = *(*int64)(unsafe.Add(a, uint32(d+fp)+8))
	if x == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(x) {
		goto a8
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = x
v:
	cW = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = cW
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = j4
	if base.I32_wrap_i64(cW) != 0 {
		goto a9
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2856)) = base.F64_convert_i32_u(l)
	cX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cX
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = j5
	Fn9424(m, b+3104, b+368, 1)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = j7
a9:
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+3280))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = j9
R:
	ka = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = kb
	aY = 2
	Fn9120(m, b+3104, aY)
	a = m.M
	kc = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = kd
	lC = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	B = d + base.I32_trunc_sat_f64_u(lC)
	lD = *(*float64)(unsafe.Add(a, uint32(b)+3312))
	*(*float64)(unsafe.Add(a, uint32(B)+24)) = lD
	ke = *(*int64)(unsafe.Add(a, uint32(b)+3320))
	*(*uint8)(unsafe.Add(a, uint32(B)+16)) = uint8(ke)
	lE = *(*float64)(unsafe.Add(a, uint32(b)+3280))
	*(*float64)(unsafe.Add(a, uint32(B)+32)) = lE
	kf = *(*int64)(unsafe.Add(a, uint32(b)+3288))
	*(*uint8)(unsafe.Add(a, uint32(B)+17)) = uint8(kf)
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(aY)
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	if aZ != 0 {
		goto ba
	}
	ft = Fn10115(m, 704928)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2808)) = base.F64_convert_i32_u(ft)
	cY = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cY
	kg = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = kh
	ki = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ki
	Fn9394(m, b+3104, b+352, 2465016, b+336)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
bb:
	J = Fn10049(m, ax, 72)
	a = m.M
	K = d + J
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = J + 16
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = a0
	kj = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+3264))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = kk
	Fn10109(m, J, a0, b+320)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2792)) = base.F64_convert_i32_u(J)
	cZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cZ
	kl = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(b)+3448))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = kn
	Fn9301(m, b+3104, b+304, b+288)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	ko = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3336)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3328)) = kp
	e = k
	goto b
a3:
	if n&-129 != 67 {
		goto bc
	}
	cM = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = cM
	cN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = cN
	jz = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = jA
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cN
	Fn9060(m, b+3104, b+560, b+544)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	jB = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = jC
	goto Q
g:
	*(*float64)(unsafe.Add(a, uint32(b)+2920)) = base.F64_convert_i32_u(l)
	cL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cL
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = jx
	Fn9424(m, b+3104, b+528, 1)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	jy = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	ly = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	an = jy
	aq = ly
	goto P
a4:
	if w&4398046511104 == 0 {
		goto bd
	}
	aU = b + 3104
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aU))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
	jw = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	lx = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	am = jw
	dl = lx
be:
	if base.I32_wrap_i64(am) != 0 {
		an = am
		aq = dl
		goto P
	}
	goto g
bd:
	am = int64(uint64(w)>>43) & 255
	dl = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto be
bc:
	cO = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = cO
	cP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = cP
	jD = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = jE
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cP
	Fn9878(m, b+3104, b+592, b+576)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	jF = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = jG
	goto Q
a5:
	*(*uint16)(unsafe.Add(a, uint32(A)+6)) = uint16(aW)
	goto a6
u:
	cV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = cV
	goto v
a7:
	if n&-129 != 67 {
		goto bf
	}
	cR = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = cR
	cS = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = cS
	jW = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = jX
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cS
	Fn9060(m, b+3104, b+400, b+384)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	jY = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = jZ
	goto R
a8:
	if x&4398046511104 != 0 {
		aX = b + 3104
		*(*int64)(unsafe.Add(a, uint32(aX)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aX))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3104)) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto v
bf:
	cT = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = cT
	cU = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = cU
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+3392))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+3400))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j1
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cU
	Fn9878(m, b+3104, b+432, b+416)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = j3
	goto R
ba:
	*(*uint16)(unsafe.Add(a, uint32(B)+6)) = uint16(aZ)
	goto bb
E:
	kr = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ks
	Fn10157(m, b+3104, b+272, 3152, 5391168)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3320)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3312)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c0
	Fn10157(m, b+3104, b+256, 3152, 5391240)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3304)) = c2
	kt = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3296)) = kt
	if c2&4294967167 != 67 {
		goto bg
	}
	ku = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+3112)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+3104)) = kv
bh:
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3288)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3280)) = c4
	*(*int64)(unsafe.Add(a, uint32(aw))) = c4
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = c3
	c5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = 4694303390857953280
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = 4687006138342834176
	a2 = b + 3104
	Fn10143(m, a2, 3, b+2744)
	a = m.M
	ky = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3272)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3264)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = kB
	Fn10157(m, a2, b+224, 128032, 5391312)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	if T == 0 {
		goto bi
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+3104))
	if T != 7 {
		U = T
		X = ar
		goto S
	}
	if base.I32_trunc_sat_f64_u(ar) != 0 {
		U = T
		X = ar
		goto S
	}
bi:
	U = 7
	X = float64(0)
S:
	*(*int64)(unsafe.Add(a, uint32(b)+3256)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+3248)) = X
	a3 = 5
	Fn9120(m, b+3232, a3)
	a = m.M
	lG = *(*float64)(unsafe.Add(a, uint32(b)+3232))
	h = d + base.I32_trunc_sat_f64_u(lG)
	a4 = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(a4)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4694302772382662656
	lH = *(*float64)(unsafe.Add(a, uint32(b)+3264))
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = lH
	kC = *(*int64)(unsafe.Add(a, uint32(b)+3272))
	*(*uint8)(unsafe.Add(a, uint32(h)+19)) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(h)+17)) = uint8(kC)
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(a4)
	fB = 7
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(fB)
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = 4694303528296906752
	*(*float64)(unsafe.Add(a, uint32(h)+48)) = X
	*(*int64)(unsafe.Add(a, uint32(h)+56)) = 0
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(a3)
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	if a5 != 0 {
		goto bj
	}
	fC = Fn10115(m, 705064)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+2728)) = base.F64_convert_i32_u(fC)
	c6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c6
	kD = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = kF
	Fn9394(m, b+3104, b+208, 2465088, b+192)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
bk:
	if base.I32_wrap_i64(S) != 72 {
		goto bl
	}
	fE = *(*int32)(unsafe.Add(a, uint32(d+a1)+12))
	if fE == 0 {
		goto bm
	}
	kG = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kH
	Fn10157(m, b+3184, b+112, 111680, 5391384)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	kI = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kL
	kM = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kN
	Fn9870(m, b+3200, b+96, b+80, b+64)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
bn:
	kV = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+3224)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+3216)) = kW
	e = k
	goto b
bg:
	kw = *(*int64)(unsafe.Add(a, uint32(b)+3304))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+3296))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = kx
	Fn9072(m, b+3104, b+240)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	goto bh
bj:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(a5)
	goto bk
bl:
	kX = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = kY
	Fn10157(m, b+3152, b+176, 111680, 6288072)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+3160))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+3152))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+3504))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+3512))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k4
	Fn9870(m, b+3216, b+160, b+144, b+128)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	e = k
	goto b
bm:
	L = Fn10049(m, ax, 72)
	a = m.M
	N = d + L
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 2
	a6 = 16
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = L + a6
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = a7
	kO = *(*int64)(unsafe.Add(a, uint32(b)+3240))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+3232))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = kP
	Fn10109(m, L, a7, b+48)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+2712)) = base.F64_convert_i32_u(L)
	c7 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c7
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+3328))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+3336))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kS
	Fn9301(m, b+3104, b+32, b+a6)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	kT = *(*int64)(unsafe.Add(a, uint32(b)+3112))
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+3104))
	*(*int64)(unsafe.Add(a, uint32(b)+3200)) = kU
	goto bn
}
func Fn5760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d6, b, d7, d8, d9, ea, eb, ec, ed, d, aR, ad, g, aS, ee, ef int32
	var aT, eg, ae, eh, ei, ej, aU, ek, el, em, en, eo, ep, aV, af, aW int32
	var e, aX, eq, er, aY, es, ag, et, eu, ev, aZ, a0, ew, ex, ey, ez int32
	var eA, eB, h, a1, ah, i, a2, eC, eD, a3, eE, ai, eF, eG, eH, a4 int32
	var a5, eI, eJ, eK, eL, J, K, L, eM, a6, aj, F, eN, eO, eP, a7 int32
	var a8, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, a9, e0, ba, e1, e2 int32
	var e3, bb, ak, f, bc, e4, e5, bd, e6, al, e7, e8, e9, be, bf, fa int32
	var fb, fc, N, k, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, O, l int32
	var o, fn, bg, bh, am, fo, fp, fq, bi, fr, fs, ft, bj, an, fu, fv int32
	var fw, bk, fx, fy, fz, fA, fB, bl, fC, bm, ao, fD, fE, fF, fG, fH int32
	var fI, fJ, P, U, bn, fK, fL, fM, fN, fO, fP, fQ, fR, Q, V, bo int32
	var fS, fT, fU, fV, fW, fX, R, S, fY, bp, ap, G, fZ, f0, f1, bq int32
	var br, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, bs, gc, bt, gd, ge int32
	var gf, bu, aq, j, bv, gg, gh, bw, gi, ar, gj, gk, gl, bx, gm, gn int32
	var gp, T, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz int32
	var c, gA, gB, gC, gD, by, bz, gE, gF, gG, gH, gI, W, as, p, gJ int64
	var gK, gL, gM, q, bA, bB, gN, gO, gP, gQ, gR, gS, gT, gU, gV, bC int64
	var bD, gW, gX, bE, bF, gY, bG, gZ, g0, bH, bI, r, g1, g2, s, bJ int64
	var bK, g3, g4, g5, g6, g7, g8, g9, bL, bM, bN, ha, bO, bP, hb, hc int64
	var bQ, bR, t, hd, he, hf, hg, u, bS, bT, hh, hi, hj, hk, hl, hm int64
	var hn, bU, bV, bW, ho, bX, hp, hq, hr, bY, at, au, bZ, hs, ht, b0 int64
	var b1, av, b2, X, v, aw, b3, b4, hu, hv, hw, hx, hy, hz, hA, hB int64
	var hC, hD, b5, b6, hE, hF, hG, hH, b7, b8, hI, hJ, hK, hL, b9, ca int64
	var hM, hN, hO, hP, cb, cc, hQ, cd, hR, hS, hT, hU, hV, w, ce, cf int64
	var hW, cg, hX, hY, hZ, h0, h1, ax, h2, h3, ch, h4, h5, h6, h7, ay int64
	var ci, cj, ck, h8, h9, cl, cm, x, ia, ib, ic, id, y, cn, co, ie int64
	var ig, ih, ii, ij, cp, cq, ik, cr, il, im, in, Y, cs, io, ip, az int64
	var iq, ir, is, aA, ct, aB, it, iu, iv, cu, cv, iw, ix, cw, iy, iz int64
	var iA, iB, iC, iD, cx, cy, iE, cz, iF, iG, cA, aC, cB, iH, iI, cC int64
	var cD, aD, cE, Z, z, iJ, aE, cF, iK, iL, aF, aG, cG, cH, iM, iN int64
	var iO, iP, cI, cJ, iQ, iR, iS, iT, aH, cK, cL, A, cM, cN, iU, iV int64
	var cO, cP, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, cQ, aI, i7 int64
	var cR, i8, cS, i9, cT, cU, cV, ja, jb, cW, cX, jc, jd, je, jf, jg int64
	var jh, ji, jj, jk, jl, cY, jm, jn, cZ, c0, c1, c2, jo, jp, jq, jr int64
	var js, jt, ju, jv, c3, jw, c4, c5, jx, jy, jz, jA, jB, jC, jD, jE int64
	var jF, jG, c6, jH, jI, c7, c8, c9, da, jJ, jK, db, dc, jL, jM, jN int64
	var jO, jP, jQ, dd, jR, de, df, jS, jT, jU, jV, jW, jX, jY, jZ, dg int64
	var dh, j0, di, j1, dj, aJ, aK, dk, j2, j3, dl, dm, aL, dn, aa, B int64
	var aM, do, j4, j5, dp, j6, j7, j8, j9, ka, kb, dq, dr, kc, kd, ke int64
	var kf, ds, dt, kg, kh, ki, kj, du, dv, kk, kl, km, kn, dw, dx, ko int64
	var dy, kp, kq, kr, C, dz, dA, ks, dB, kt, ku, kv, aN, kw, kx, dC int64
	var ky, kz, kA, kB, aO, dD, dE, dF, kC, kD, kE, kF, H, D, kG, kH int64
	var kI, kJ, E, dG, dH, kK, kL, kM, kN, kO, dI, dJ, kP, dK, kQ, ab int64
	var dL, kR, kS, dM, dN, kT, kU, kV, kW, kX, kY, kZ, k0, dO, dP, n int64
	var k1, k2, k3, k4 int64
	var k5, k6, ac, aP, k7, dQ, dR, k8, k9, la, dS, dT, lb, lc, ld, dU float64
	var dV, le, lf, lg, lh, li, dW, dX, lj, lk, ll, lm, ln, dY, lo, lp float64
	var dZ, lq, aQ, lr, ls, d0, d1, d2, lt, lu, lv, lw, lx, I, ly, d3 float64
	var d4, lz, lA, d5 float64
	d6 = m.G0
	b = d6 - 4992
	m.G0 = b
	if 33030144 <= uint32(b+2944) {
		goto T
	}
	d7 = *(*int32)(unsafe.Add(a, _consts[36]))
	if uint32(d7-(b+2944)) < 131073 {
		goto T
	}
	Fn8678(m, b+2944)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
T:
	c = 0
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
	gA = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = gB
	Fn10157(m, b+2928, b+2064, 127048, 5130888)
	a = m.M
	d9 = m.ExcPending
	if d9 != 0 {
		goto a
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+2048)) = gD
	Fn10157(m, b+2912, b+2048, 622128, 5130960)
	a = m.M
	ea = m.ExcPending
	if ea != 0 {
		goto a
	}
	by = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = by
	k5 = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	bz = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2920)))
	if bz == 72 {
		goto ap
	}
	gE = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = gF
	Fn9115(m, b+2896, b+2032)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = gH
	Fn10116(m, b+2016)
	a = m.M
ap:
	ec = 0
	ed = *(*int32)(unsafe.Add(a, _consts[6]))
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	aR = base.I32_trunc_sat_f64_u(k5)
	ad = d + aR
	k6 = *(*float64)(unsafe.Add(a, uint32(b)+2672))
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	ac = k6
	W = gI
	as = 0
	aP = float64(0)
	g = ec
U:
	if bz != 72 {
		goto aq
	}
	aS = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aS <= g {
		goto f
	}
	if uint32(aS) <= uint32(g) {
		goto g
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if uint32(ee) <= uint32(g) {
		goto g
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	p = *(*int64)(unsafe.Add(a, uint32(d+ef+g<<3)))
	if p == 0 {
		goto g
	}
	if 18444492273895866367 < uint64(p) {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = p
h:
	dh = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = dh
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = j0
	if base.I32_wrap_i64(dh) != 0 {
		goto as
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2576)) = base.F64_convert_i32_u(aR)
	di = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2584)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = di
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+2576))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = j1
	Fn9424(m, b+2848, b+528, g)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
as:
	R = g + 1
i:
	dj = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = dj
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = aK
	S = base.I32_wrap_i64(aK)
	if uint32(S+-80) < 12 {
		aM = aJ
		goto V
	}
	lv = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	dk = 0
	if S == 72 {
		aa = dk
		goto W
	}
	if S == 195 {
		aa = dk
		goto W
	}
	j2 = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = j3
	Fn9115(m, b+2592, b+512)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	dl = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = dl
	Fn10116(m, b+496)
	a = m.M
	lw = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	bp = base.I32_trunc_sat_f64_u(lw)
	aL = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	dn = aL & 4294967295
	if dn != 0 {
		goto X
	}
	if bp != 0 {
		goto X
	}
	aa = aL
W:
	if S != 72 {
		aM = aa
		goto V
	}
	ap = base.I32_trunc_sat_f64_u(lv)
	G = d + ap
	fZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if fZ == 0 {
		goto j
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if f0 == 0 {
		goto j
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	B = *(*int64)(unsafe.Add(a, uint32(d+f1)))
	if B == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(B) {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = B
k:
	dx = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = dx
	ko = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = ko
	if base.I32_wrap_i64(dx) != 0 {
		goto au
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2544)) = base.F64_convert_i32_u(ap)
	dy = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2552)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = dy
	kp = *(*int64)(unsafe.Add(a, uint32(b)+2544))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = kp
	Fn9424(m, b+2816, b+480, 0)
	a = m.M
	f8 = m.ExcPending
	if f8 != 0 {
		goto a
	}
au:
	kq = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = kr
	f9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(f9) < 2 {
		goto l
	}
	ga = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if uint32(ga) <= 1 {
		goto l
	}
	gb = *(*int32)(unsafe.Add(a, uint32(G)+4))
	C = *(*int64)(unsafe.Add(a, uint32(d+gb)+8))
	if C == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(C) {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = C
m:
	dA = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = dA
	ks = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = ks
	if base.I32_wrap_i64(dA) != 0 {
		goto aw
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2496)) = base.F64_convert_i32_u(ap)
	dB = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2504)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dB
	kt = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = kt
	Fn9424(m, b+2800, b+464, 1)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
aw:
	ku = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = kv
	aN = aa
Y:
	kw = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = kx
	bt = 0
	dC = aN
ax:
	if dC != 0 {
		goto ay
	}
	if bt == 0 {
		goto az
	}
ay:
	Fn10117(m)
	a = m.M
	ky = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = kz
	Fn9116(m, b+2592, b+288)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
az:
	kA = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = kB
	Fn10157(m, b+2592, b+272, 622176, 5131032)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	aO = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = aO
	dD = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = dD
	dE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = dD
	dF = aO & 4294967295
	if dF == 72 {
		goto aA
	}
	kC = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = kC
	kD = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = kD
	Fn9115(m, b+2784, b+256)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	kE = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = kF
	Fn10116(m, b+240)
	a = m.M
aA:
	lx = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	bu = base.I32_trunc_sat_f64_u(lx)
	aq = d + bu
	j = 0
	H = as
	I = aP
Z:
	if dF != 72 {
		goto aB
	}
	bv = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bv <= j {
		goto n
	}
	if uint32(bv) <= uint32(j) {
		goto o
	}
	gg = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if uint32(gg) <= uint32(j) {
		goto o
	}
	gh = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	D = *(*int64)(unsafe.Add(a, uint32(d+gh+j<<3)))
	if D == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(D) {
		goto aC
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = D
p:
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = dJ
	kP = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = kP
	if base.I32_wrap_i64(dJ) != 0 {
		goto aD
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2448)) = base.F64_convert_i32_u(bu)
	dK = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2456)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dK
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = kQ
	Fn9424(m, b+2736, b+176, j)
	a = m.M
	gp = m.ExcPending
	if gp != 0 {
		goto a
	}
aD:
	T = j + 1
q:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = ab
	dL = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = ab
	if ab == 0 {
		goto aa
	}
	if ab != 7 {
		goto aE
	}
	lA = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	if base.I32_trunc_sat_f64_u(lA) == 0 {
		goto aa
	}
aE:
	kR = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = kR
	kS = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = kS
	Fn10157(m, b+2592, b+160, 3152, 5131104)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	dM = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dN
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dM
	Fn10157(m, b+2720, b+144, 139696, 5131176)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
	kT = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = kU
	gs = Fn10129(m, b+128, 98512, 12)
	a = m.M
	if gs != 0 {
		goto aF
	}
	kV = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = kV
	kW = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kW
	Fn10157(m, b+2704, b+112, 139696, 5131248)
	a = m.M
	gt = m.ExcPending
	if gt != 0 {
		goto a
	}
	kX = *(*int64)(unsafe.Add(a, uint32(b)+2712))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = kX
	kY = *(*int64)(unsafe.Add(a, uint32(b)+2704))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kY
	gu = Fn10129(m, b+96, 98552, 18)
	a = m.M
	if gu == 0 {
		j = T
		goto Z
	}
aF:
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k0
	Fn10157(m, b+2592, b+80, 597000, 5131320)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dP
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dO
	Fn10157(m, b+2688, b+64, 596928, 5131392)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto a
	}
	if H == 6 {
		d5 = I
		goto aG
	}
	gx = Fn10113(m, ed+7769, l2)
	a = m.M
	d5 = base.F64_convert_i32_u(gx)
aG:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2424)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2416)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2400)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2408)) = n
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+2672))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+2680))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k2
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+2688))
	*(*int64)(unsafe.Add(a, uint32(b))) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+2696))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k4
	Fn5760(m, b+2592, b+48, l2, b+32, b+16, b)
	a = m.M
	gy = m.ExcPending
	if gy == 0 {
		j = T
		H = 6
		I = d5
		goto Z
	}
a:
	return
aH:
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = W
	Fn10017(m, 42, 96968)
	a = m.M
	gz = m.ExcPending
	if gz != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = dg
	goto h
f:
	*(*float64)(unsafe.Add(a, uint32(b)+2672)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+2680)) = W
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	if gP != 0 {
		goto aI
	}
	k8 = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	if base.I32_trunc_sat_f64_u(k8) == 0 {
		goto aJ
	}
aI:
	Fn10117(m)
	a = m.M
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = gR
	Fn9116(m, b+2592, b+1968)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
aJ:
	gS = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = gT
	Fn5759(m, b+2928, l2, b+1952)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	gU = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = gV
	Fn10157(m, b+2592, b+1936, 676440, 5132760)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	bC = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bC
	gW = *(*int64)(unsafe.Add(a, uint32(b)+2928))
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+2936))
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = gX
	Fn9881(m, b+2656, b+1920, b+1904)
	a = m.M
	eo = m.ExcPending
	if eo != 0 {
		goto a
	}
	bE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = bF
	gY = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = gY
	bG = bF & 4294967295
	if bG == 72 {
		goto aK
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = g0
	Fn9115(m, b+2592, b+1888)
	a = m.M
	ep = m.ExcPending
	if ep != 0 {
		goto a
	}
	bH = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = bH
	Fn10116(m, b+1872)
	a = m.M
aK:
	k9 = *(*float64)(unsafe.Add(a, uint32(b)+2928))
	aV = base.I32_trunc_sat_f64_u(k9)
	af = d + aV
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	e = 0
b:
	if bG != 72 {
		goto aL
	}
	aX = *(*int32)(unsafe.Add(a, uint32(af)))
	if aX <= e {
		goto r
	}
	if uint32(aX) <= uint32(e) {
		goto s
	}
	eq = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if uint32(eq) <= uint32(e) {
		goto s
	}
	er = *(*int32)(unsafe.Add(a, uint32(af)+4))
	r = *(*int64)(unsafe.Add(a, uint32(d+er+e<<3)))
	if r == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(r) {
		goto aM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = r
t:
	cy = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = cy
	iE = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = iE
	if base.I32_wrap_i64(cy) != 0 {
		goto aN
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = base.F64_convert_i32_u(aV)
	cz = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = cz
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cz
	iF = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = iF
	Fn9424(m, b+2880, b+1200, e)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
aN:
	O = b + 2880
	l = e + 1
u:
	iG = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = iG
	cA = *(*int64)(unsafe.Add(a, uint32(O)+8))
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = cA
	dY = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	o = base.I32_wrap_i64(cA)
	if uint32(o+-80) < 12 {
		aG = aC
		goto ab
	}
	cB = 0
	if o == 72 {
		Z = cB
		goto ac
	}
	if o == 195 {
		Z = cB
		goto ac
	}
	iH = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = iI
	Fn9115(m, b+2592, b+1184)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cC
	Fn10116(m, b+1168)
	a = m.M
	lo = *(*float64)(unsafe.Add(a, uint32(b)+2880))
	bg = base.I32_trunc_sat_f64_u(lo)
	aD = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	cE = aD & 4294967295
	if cE != 0 {
		goto ad
	}
	if bg != 0 {
		goto ad
	}
	Z = aD
ac:
	if o != 72 {
		aG = Z
		goto ab
	}
	bh = base.I32_trunc_sat_f64_u(dY)
	am = d + bh
	fo = *(*int32)(unsafe.Add(a, uint32(am)))
	if fo == 0 {
		goto e
	}
	fp = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if fp == 0 {
		goto e
	}
	fq = *(*int32)(unsafe.Add(a, uint32(am)+4))
	z = *(*int64)(unsafe.Add(a, uint32(d+fq)))
	if z == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(z) {
		goto aO
	}
	aF = 1
	aQ = base.F64_reinterpret_i64(z)
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = aF
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = aQ
	aH = Z
af:
	cK = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = cK
	if o != 72 {
		goto aP
	}
	bj = base.I32_trunc_sat_f64_u(dY)
	an = d + bj
	fu = *(*int32)(unsafe.Add(a, uint32(an)))
	if uint32(fu) < 2 {
		goto v
	}
	fv = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if uint32(fv) <= 1 {
		goto v
	}
	fw = *(*int32)(unsafe.Add(a, uint32(an)+4))
	A = *(*int64)(unsafe.Add(a, uint32(d+fw)+8))
	if A == 0 {
		goto v
	}
	if 18444492273895866367 < uint64(A) {
		goto aQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = A
w:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = aI
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = i7
	if base.I32_wrap_i64(aI) != 0 {
		cT = aI
		goto aR
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = base.F64_convert_i32_u(bj)
	cR = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cR
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = i8
	Fn9424(m, b+2592, b+976, 1)
	a = m.M
	fB = m.ExcPending
	if fB != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = cS
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = i9
	cT = cS
aR:
	ls = *(*float64)(unsafe.Add(a, uint32(b)+2832))
	d0 = ls
	cU = cT
aS:
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = cU
	*(*float64)(unsafe.Add(a, uint32(b)+2848)) = d0
	bl = 0
	cV = aH
aT:
	if cV != 0 {
		goto aU
	}
	if bl == 0 {
		goto aV
	}
aU:
	Fn10117(m)
	a = m.M
	ja = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ja
	jb = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = jb
	Fn9116(m, b+2592, b+960)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
aV:
	d1 = *(*float64)(unsafe.Add(a, uint32(b)+2640))
	cW = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	d2 = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	cX = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	if cX != 1 {
		goto aW
	}
	if cW != 1 {
		goto c
	}
	if base.F64_eq(d1, d2) != 0 {
		e = l
		goto b
	}
c:
	jk = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = jl
	Fn10157(m, b+2592, b+880, 244576, 5132832)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	cY = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = cY
	lt = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = lt
	jm = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = jn
	Fn10157(m, b+2592, b+864, 244576, 5132904)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cZ
	Fn10157(m, b+2592, b+848, 128016, 5132976)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = c1
	jo = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = jp
	Fn10157(m, b+2768, b+832, 244576, 5133048)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	jq = *(*int64)(unsafe.Add(a, uint32(b)+2776))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+2768))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = jr
	Fn10157(m, b+2752, b+816, 128016, 5133120)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	P = Fn10049(m, aW, 72)
	a = m.M
	U = d + P
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = P + 16
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(U))) = bn
	js = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = jt
	Fn10109(m, P, bn, b+800)
	a = m.M
	ju = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ju
	jv = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = jv
	Fn10109(m, P, 1, b+784)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = base.F64_convert_i32_u(P)
	c3 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = c3
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c3
	jw = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = jw
	Fn8762(m, b+2592, b+768)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c4
	Fn3492(m, b+2592, l2, b+752)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	jx = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = jy
	if base.I32_wrap_i64(cY) == 0 {
		goto aX
	}
	jz = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = jz
	jA = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = jB
	jC = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = jC
	Fn9166(m, b+2592, b+736, 128016, b+720, 5133192, 1)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	jD = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = jG
	Fn10157(m, b+2592, b+704, 244576, 5133264)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = c6
	lu = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	*(*float64)(unsafe.Add(a, uint32(b)+2832)) = lu
	jH = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = jH
	jI = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = jI
	Fn10157(m, b+2592, b+688, 244576, 5133336)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = c7
	Fn10157(m, b+2592, b+672, 128040, 5133408)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = c9
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = jK
	Fn10157(m, b+2592, b+656, 244576, 5133480)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	db = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = db
	Fn10157(m, b+2592, b+640, 128040, 5133552)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	jL = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = jL
	jM = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = jM
	Q = Fn10049(m, aW, 72)
	a = m.M
	V = d + Q
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = Q + 16
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(V))) = bo
	jN = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = jO
	Fn10109(m, Q, bo, b+624)
	a = m.M
	jP = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = jQ
	Fn10109(m, Q, 1, b+608)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = base.F64_convert_i32_u(Q)
	dd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = dd
	jR = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = jR
	Fn8761(m, b+2592, b+592)
	a = m.M
	fS = m.ExcPending
	if fS != 0 {
		goto a
	}
	de = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = de
	df = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = de
	Fn3492(m, b+2592, l2, b+576)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	jS = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = jS
	jT = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = jT
	if base.I32_wrap_i64(c6) == 0 {
		goto aY
	}
	jU = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = jX
	Fn9166(m, b+2592, b+560, 128040, b+544, 5133624, 1)
	a = m.M
	fU = m.ExcPending
	if fU != 0 {
		goto a
	}
	jY = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = jZ
	e = l
	goto b
aq:
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = gK
	Fn9207(m, b+2592, b+2000)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	gL = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = gM
	k7 = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	ae = d + base.I32_trunc_sat_f64_u(k7)
	eh = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(eh) < 3 {
		goto x
	}
	ei = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if uint32(ei) <= 2 {
		goto x
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	q = *(*int64)(unsafe.Add(a, uint32(d+ej)+16))
	if q == 0 {
		goto x
	}
	if 18444492273895866367 < uint64(q) {
		goto aZ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = q
y:
	bB = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	if 1 < uint64(bB+-1) {
		goto a0
	}
	dQ = *(*float64)(unsafe.Add(a, uint32(b)+2560))
	dR = float64(0)
	if base.F64_gt(dQ, dR)|base.F64_lt(dQ, dR) != 1 {
		R = g
		goto i
	}
	goto f
ar:
	if p&4398046511104 != 0 {
		aT = b + 2592
		*(*int64)(unsafe.Add(a, uint32(aT)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aT))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto h
x:
	bA = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+2560)) = bA
	goto y
aZ:
	if q&4398046511104 != 0 {
		aU = b + 2560
		*(*int64)(unsafe.Add(a, uint32(aU)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aU))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2568)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2560)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto y
a0:
	if bB == 0 {
		R = g
		goto i
	}
	gN = *(*int64)(unsafe.Add(a, uint32(b)+2568))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2560))
	*(*int64)(unsafe.Add(a, uint32(b)+1984)) = gO
	ek = Fn10003(m, b+1984)
	a = m.M
	if ek == 0 {
		R = g
		goto i
	}
	goto f
aY:
	Fn10017(m, 42, 96824)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	Fn10017(m, 42, 96824)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = cx
	goto t
r:
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	if g5 != 0 {
		goto a1
	}
	lb = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	if base.I32_trunc_sat_f64_u(lb) == 0 {
		goto a2
	}
a1:
	Fn10117(m)
	a = m.M
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = g7
	Fn9116(m, b+2592, b+1824)
	a = m.M
	ex = m.ExcPending
	if ex != 0 {
		goto a
	}
a2:
	g8 = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = g9
	Fn10157(m, b+2592, b+1808, 127048, 5133696)
	a = m.M
	ey = m.ExcPending
	if ey != 0 {
		goto a
	}
	bL = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2936)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2928)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = bL
	Fn10157(m, b+2592, b+1792, 622128, 5133768)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	bN = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2920)) = bN
	ha = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2912)) = ha
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = bO
	lc = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	bP = bN & 4294967295
	if bP == 72 {
		goto a3
	}
	hb = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = hc
	Fn9115(m, b+2592, b+1776)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2904)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2896)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = bQ
	Fn10116(m, b+1760)
	a = m.M
a3:
	eB = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = base.I32_trunc_sat_f64_u(lc)
	ah = h + a1
	i = eB
ag:
	if bP != 72 {
		goto a4
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if a2 <= i {
		goto z
	}
	if uint32(a2) <= uint32(i) {
		goto A
	}
	eC = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if uint32(eC) <= uint32(i) {
		goto A
	}
	eD = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	t = *(*int64)(unsafe.Add(a, uint32(h+eD+i<<3)))
	if t == 0 {
		goto A
	}
	if 18444492273895866367 < uint64(t) {
		goto a5
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = t
B:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = bW
	ho = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = ho
	if base.I32_wrap_i64(bW) != 0 {
		goto a6
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = base.F64_convert_i32_u(a1)
	bX = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bX
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = hp
	Fn9424(m, b+2592, b+1696, i)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = hr
a6:
	J = i + 1
	K = b + 2848
C:
	bY = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(b)+2864)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+2880)) = bY
	at = *(*int64)(unsafe.Add(a, uint32(K)+8))
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+2872)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+2888)) = at
	L = base.I32_wrap_i64(at)
	if uint32(L+-80) < 12 {
		aw = au
		goto ah
	}
	lf = *(*float64)(unsafe.Add(a, uint32(b)+2864))
	bZ = 0
	if L == 72 {
		X = bZ
		goto ai
	}
	if L == 195 {
		X = bZ
		goto ai
	}
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ht
	Fn9115(m, b+2592, b+1680)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = b0
	Fn10116(m, b+1664)
	a = m.M
	lg = *(*float64)(unsafe.Add(a, uint32(b)+2848))
	a6 = base.I32_trunc_sat_f64_u(lg)
	av = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	b2 = av & 4294967295
	if b2 != 0 {
		goto aj
	}
	if a6 != 0 {
		goto aj
	}
	X = av
ai:
	if L != 72 {
		aw = X
		goto ah
	}
	aj = base.I32_trunc_sat_f64_u(lf)
	F = h + aj
	eN = *(*int32)(unsafe.Add(a, uint32(F)))
	if eN == 0 {
		goto D
	}
	eO = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if eO == 0 {
		goto D
	}
	eP = *(*int32)(unsafe.Add(a, uint32(F)+4))
	v = *(*int64)(unsafe.Add(a, uint32(h+eP)))
	if v == 0 {
		goto D
	}
	if 18444492273895866367 < uint64(v) {
		goto a7
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = v
E:
	cc = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = cc
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = hQ
	if base.I32_wrap_i64(cc) != 0 {
		goto a8
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = base.F64_convert_i32_u(aj)
	cd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cd
	hR = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = hR
	Fn9424(m, b+2592, b+1648, 0)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	hS = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = hT
a8:
	hU = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = hV
	eX = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(eX) < 2 {
		goto F
	}
	eY = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(eY) <= 1 {
		goto F
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	w = *(*int64)(unsafe.Add(a, uint32(h+eZ)+8))
	if w == 0 {
		goto F
	}
	if 18444492273895866367 < uint64(w) {
		goto a9
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = w
G:
	cf = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = cf
	hW = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = hW
	if base.I32_wrap_i64(cf) != 0 {
		goto ba
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = base.F64_convert_i32_u(aj)
	cg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cg
	hX = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = hX
	Fn9424(m, b+2592, b+1632, 1)
	a = m.M
	e0 = m.ExcPending
	if e0 != 0 {
		goto a
	}
	hY = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = hZ
ba:
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+2808))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+2800))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = h1
	ax = X
ak:
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = h3
	ba = 0
	ch = ax
bb:
	if ch != 0 {
		goto bc
	}
	if ba == 0 {
		goto bd
	}
bc:
	Fn10117(m)
	a = m.M
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = h5
	Fn9116(m, b+2592, b+1456)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
bd:
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+2832))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+2840))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = h7
	Fn10157(m, b+2592, b+1440, 622176, 5133840)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = ay
	ci = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = ci
	cj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+2808)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+2800)) = ci
	ck = ay & 4294967295
	if ck == 72 {
		goto be
	}
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+2816))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+2824))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = h9
	Fn9115(m, b+2592, b+1424)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2792)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2784)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = cl
	Fn10116(m, b+1408)
	a = m.M
be:
	lh = *(*float64)(unsafe.Add(a, uint32(b)+2800))
	bb = base.I32_trunc_sat_f64_u(lh)
	ak = h + bb
	f = 0
d:
	if ck != 72 {
		goto bf
	}
	bc = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bc <= f {
		goto H
	}
	if uint32(bc) <= uint32(f) {
		goto I
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if uint32(e4) <= uint32(f) {
		goto I
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	x = *(*int64)(unsafe.Add(a, uint32(h+e5+f<<3)))
	if x == 0 {
		goto I
	}
	if 18444492273895866367 < uint64(x) {
		goto bg
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = x
J:
	cq = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = cq
	ik = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = ik
	if base.I32_wrap_i64(cq) != 0 {
		goto bh
	}
	*(*float64)(unsafe.Add(a, uint32(b)+2096)) = base.F64_convert_i32_u(bb)
	cr = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2104)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cr
	il = *(*int64)(unsafe.Add(a, uint32(b)+2096))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = il
	Fn9424(m, b+2592, b+1344, f)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	im = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = in
bh:
	N = b + 2736
	k = f + 1
K:
	Y = *(*int64)(unsafe.Add(a, uint32(N)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2760)) = Y
	cs = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(b)+2752)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+2768)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+2776)) = Y
	if Y == 0 {
		goto al
	}
	if Y != 7 {
		goto bi
	}
	lk = *(*float64)(unsafe.Add(a, uint32(b)+2752))
	if base.I32_trunc_sat_f64_u(lk) == 0 {
		goto al
	}
bi:
	io = *(*int64)(unsafe.Add(a, uint32(b)+2752))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+2760))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = ip
	Fn10157(m, b+2592, b+1328, 594632, 5133912)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = az
	iq = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = iq
	if az == 0 {
		goto am
	}
	if az != 7 {
		goto bj
	}
	ll = *(*float64)(unsafe.Add(a, uint32(b)+2736))
	if base.I32_trunc_sat_f64_u(ll) == 0 {
		goto am
	}
bj:
	ir = *(*int64)(unsafe.Add(a, uint32(b)+2736))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(b)+2744))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = is
	Fn10157(m, b+2592, b+1312, 183536, 5133984)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2728)) = aA
	ct = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2720)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = aA
	Fn10157(m, b+2592, b+1296, 268120, 5134056)
	a = m.M
	ff = m.ExcPending
	if ff != 0 {
		goto a
	}
	aB = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2712)) = aB
	it = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2704)) = it
	if aB == 0 {
		f = k
		goto d
	}
	if aB != 7 {
		goto bk
	}
	lm = *(*float64)(unsafe.Add(a, uint32(b)+2704))
	if base.I32_trunc_sat_f64_u(lm) == 0 {
		f = k
		goto d
	}
bk:
	iu = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = iv
	Fn10157(m, b+2592, b+1280, 268120, 5134128)
	a = m.M
	fg = m.ExcPending
	if fg != 0 {
		goto a
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = cv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+2656))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+2664))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = ix
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = cv
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = cu
	Fn9900(m, b+2624, b+1264, b+1248)
	a = m.M
	fh = m.ExcPending
	if fh != 0 {
		goto a
	}
	cw = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	if cw == 0 {
		f = k
		goto d
	}
	if cw != 7 {
		goto bl
	}
	ln = *(*float64)(unsafe.Add(a, uint32(b)+2624))
	if base.I32_trunc_sat_f64_u(ln) == 0 {
		f = k
		goto d
	}
bl:
	if aA&4294967295 == 0 {
		goto bm
	}
	iy = *(*int64)(unsafe.Add(a, uint32(b)+2720))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+2728))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+2624))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+2632))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = iB
	Fn9166(m, b+2592, b+1232, 268120, b+1216, 5134200, 1)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	iC = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2696)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2688)) = iD
	f = k
	goto d
aL:
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+2920))
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+2912))
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = g2
	Fn9207(m, b+2608, b+1856)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	la = *(*float64)(unsafe.Add(a, uint32(b)+2912))
	ag = d + base.I32_trunc_sat_f64_u(la)
	et = *(*int32)(unsafe.Add(a, uint32(ag)))
	if uint32(et) < 3 {
		goto L
	}
	eu = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if uint32(eu) <= 2 {
		goto L
	}
	ev = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	s = *(*int64)(unsafe.Add(a, uint32(d+ev)+16))
	if s == 0 {
		goto L
	}
	if 18444492273895866367 < uint64(s) {
		goto bn
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = s
M:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	if 1 < uint64(bK+-1) {
		goto bo
	}
	dS = *(*float64)(unsafe.Add(a, uint32(b)+2368))
	dT = float64(0)
	if base.F64_gt(dS, dT)|base.F64_lt(dS, dT) != 1 {
		O = b + 2608
		l = e
		goto u
	}
	goto r
aM:
	if r&4398046511104 != 0 {
		aY = b + 2592
		*(*int64)(unsafe.Add(a, uint32(aY)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aY))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto t
L:
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = bJ
	goto M
bn:
	if s&4398046511104 != 0 {
		aZ = b + 2368
		*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aZ))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(s)), float64(2.251799813685248e+15))
		goto M
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2368)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto M
bo:
	a0 = b + 2608
	if bK == 0 {
		O = a0
		l = e
		goto u
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+2376))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+2368))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = g4
	ew = Fn10003(m, b+1840)
	a = m.M
	if ew == 0 {
		O = a0
		l = e
		goto u
	}
	goto r
bm:
	Fn10017(m, 42, 96824)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
am:
	Fn10017(m, 42, 96968)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	Fn10017(m, 42, 96968)
	a = m.M
	fj = m.ExcPending
	if fj != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = bV
	goto B
z:
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	if hj != 0 {
		goto bq
	}
	le = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	if base.I32_trunc_sat_f64_u(le) == 0 {
		goto br
	}
bq:
	Fn10117(m)
	a = m.M
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = hl
	Fn9116(m, b+2592, b+1712)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
br:
	eK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if eK == 0 {
		goto bs
	}
	hm = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hn
bt:
	m.G0 = b + 4992
	return
a4:
	hd = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = he
	Fn9207(m, b+2592, b+1744)
	a = m.M
	eE = m.ExcPending
	if eE != 0 {
		goto a
	}
	hf = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = hg
	ld = *(*float64)(unsafe.Add(a, uint32(b)+2896))
	ai = h + base.I32_trunc_sat_f64_u(ld)
	eF = *(*int32)(unsafe.Add(a, uint32(ai)))
	if uint32(eF) < 3 {
		goto N
	}
	eG = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if uint32(eG) <= 2 {
		goto N
	}
	eH = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	u = *(*int64)(unsafe.Add(a, uint32(h+eH)+16))
	if u == 0 {
		goto N
	}
	if 18444492273895866367 < uint64(u) {
		goto bu
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = u
O:
	bT = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	if 1 < uint64(bT+-1) {
		goto bv
	}
	dU = *(*float64)(unsafe.Add(a, uint32(b)+2208))
	dV = float64(0)
	if base.F64_gt(dU, dV)|base.F64_lt(dU, dV) != 1 {
		J = i
		K = b + 2608
		goto C
	}
	goto z
a5:
	if t&4398046511104 != 0 {
		a3 = b + 2592
		*(*int64)(unsafe.Add(a, uint32(a3)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a3))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(t)), float64(2.251799813685248e+15))
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto B
N:
	bS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = bS
	goto O
bu:
	if u&4398046511104 != 0 {
		a4 = b + 2208
		*(*int64)(unsafe.Add(a, uint32(a4)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a4))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(u)), float64(2.251799813685248e+15))
		goto O
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto O
bv:
	a5 = b + 2608
	if bT == 0 {
		J = i
		K = a5
		goto C
	}
	hh = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = hi
	eI = Fn10003(m, b+1728)
	a = m.M
	if eI == 0 {
		J = i
		K = a5
		goto C
	}
	goto z
bs:
	bU = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bU
	*(*int64)(unsafe.Add(a, uint32(l0))) = bU
	goto bt
D:
	cb = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = cb
	goto E
an:
	if a8 != 67 {
		goto bw
	}
	b7 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2128)) = b7
	b8 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = b8
	hI = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = hJ
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = b8
	Fn9060(m, b+2592, b+1488, b+1472)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	hK = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = hL
	ax = aw
	goto ak
bx:
	b5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = b5
	b6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = b6
	hE = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = hF
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = b6
	Fn9060(m, b+2592, b+1552, b+1536)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	hG = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = hH
	goto an
aj:
	hy = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = hz
	Fn9207(m, b+2592, b+1616)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto a
	}
	hA = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = hB
	Fn9207(m, b+2592, b+1600)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto a
	}
	hC = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = hD
	ba = base.B2i32(b2 == 0) | base.B2i32(a6 != 0)
	ch = av
	goto bb
ah:
	a8 = L & -129
	if a8 == 67 {
		goto bx
	}
	b3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = b3
	b4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = b4
	hu = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = hv
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = b4
	Fn9878(m, b+2592, b+1584, b+1568)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	hw = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = hx
	goto an
a7:
	if v&4398046511104 != 0 {
		a7 = b + 2592
		*(*int64)(unsafe.Add(a, uint32(a7)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a7))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(v)), float64(2.251799813685248e+15))
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto E
bw:
	b9 = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2112)) = b9
	ca = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = ca
	hM = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = hN
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = ca
	Fn9878(m, b+2592, b+1520, b+1504)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	hO = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = hP
	ax = aw
	goto ak
F:
	ce = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = ce
	goto G
a9:
	if w&4398046511104 != 0 {
		a9 = b + 2592
		*(*int64)(unsafe.Add(a, uint32(a9)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a9))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(w)), float64(2.251799813685248e+15))
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto G
I:
	cp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = cp
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = cp
	goto J
H:
	ih = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	if ih != 0 {
		goto by
	}
	lj = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	if base.I32_trunc_sat_f64_u(lj) == 0 {
		i = J
		goto ag
	}
by:
	Fn10117(m)
	a = m.M
	ii = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ij
	Fn9116(m, b+2592, b+1360)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	i = J
	goto ag
bf:
	ia = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = ib
	Fn9207(m, b+2592, b+1392)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	ic = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2616)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2608)) = id
	li = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	al = h + base.I32_trunc_sat_f64_u(li)
	e7 = *(*int32)(unsafe.Add(a, uint32(al)))
	if uint32(e7) < 3 {
		goto P
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if uint32(e8) <= 2 {
		goto P
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	y = *(*int64)(unsafe.Add(a, uint32(h+e9)+16))
	if y == 0 {
		goto P
	}
	if 18444492273895866367 < uint64(y) {
		goto bz
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = y
Q:
	co = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	if 1 < uint64(co+-1) {
		goto bA
	}
	dW = *(*float64)(unsafe.Add(a, uint32(b)+2080))
	dX = float64(0)
	if base.F64_gt(dW, dX)|base.F64_lt(dW, dX) != 1 {
		N = b + 2608
		k = f
		goto K
	}
	goto H
bg:
	if x&4398046511104 != 0 {
		bd = b + 2592
		*(*int64)(unsafe.Add(a, uint32(bd)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bd))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(x)), float64(2.251799813685248e+15))
		goto J
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = int64(uint64(x)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = base.F64_convert_i32_u(base.I32_wrap_i64(x))
	goto J
P:
	cn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+2080)) = cn
	goto Q
bz:
	if y&4398046511104 != 0 {
		be = b + 2080
		*(*int64)(unsafe.Add(a, uint32(be)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(be))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(y)), float64(2.251799813685248e+15))
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = int64(uint64(y)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = base.F64_convert_i32_u(base.I32_wrap_i64(y))
	goto Q
bA:
	bf = b + 2608
	if co == 0 {
		N = bf
		k = f
		goto K
	}
	ie = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ig
	fa = Fn10003(m, b+1376)
	a = m.M
	if fa == 0 {
		N = bf
		k = f
		goto K
	}
	goto H
al:
	goto bp
v:
	cQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = cQ
	goto w
ad:
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = i0
	Fn9207(m, b+2864, b+1136)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+2648)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+2640)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+2880))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+2888))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = i4
	Fn9207(m, b+2592, b+1120)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = i6
	bl = base.B2i32(cE == 0) | base.B2i32(bg != 0)
	cV = aD
	goto aT
ab:
	if o&-129 != 67 {
		goto bB
	}
	cG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = cG
	cH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = cH
	iM = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = iN
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cH
	Fn9060(m, b+2592, b+1072, b+1056)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	iO = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = iP
	aH = aG
	goto af
e:
	*(*float64)(unsafe.Add(a, uint32(b)+2352)) = base.F64_convert_i32_u(bh)
	cF = 72
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cF
	iK = *(*int64)(unsafe.Add(a, uint32(b)+2352))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = iK
	Fn9424(m, b+2592, b+1152, 0)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	iL = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	lq = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	aF = iL
	aQ = lq
	goto ae
aO:
	if z&4398046511104 == 0 {
		goto bC
	}
	bi = b + 2592
	*(*int64)(unsafe.Add(a, uint32(bi)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(bi))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(z)), float64(2.251799813685248e+15))
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	lp = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	aE = iJ
	dZ = lp
bD:
	if base.I32_wrap_i64(aE) != 0 {
		aF = aE
		aQ = dZ
		goto ae
	}
	goto e
bC:
	aE = int64(uint64(z)>>43) & 255
	dZ = base.F64_convert_i32_u(base.I32_wrap_i64(z))
	goto bD
bB:
	cI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2320)) = cI
	cJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = cJ
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = iR
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cJ
	Fn9878(m, b+2592, b+1104, b+1088)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	iS = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2856)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2848)) = iT
	aH = aG
	goto af
aP:
	if o&-129 != 67 {
		goto bE
	}
	cM = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = cM
	cN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = cN
	iU = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = iV
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = cN
	Fn9060(m, b+2592, b+1008, b+992)
	a = m.M
	fx = m.ExcPending
	if fx != 0 {
		goto a
	}
bF:
	iY = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	lr = *(*float64)(unsafe.Add(a, uint32(b)+2592))
	d0 = lr
	cU = iY
	goto aS
aQ:
	if A&4398046511104 != 0 {
		bk = b + 2592
		*(*int64)(unsafe.Add(a, uint32(bk)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bk))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(A)), float64(2.251799813685248e+15))
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = int64(uint64(A)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = base.F64_convert_i32_u(base.I32_wrap_i64(A))
	goto w
bE:
	cO = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = cO
	cP = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = cP
	iW = *(*int64)(unsafe.Add(a, uint32(b)+2896))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+2904))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = iX
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cP
	Fn9878(m, b+2592, b+1040, b+1024)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	goto bF
aW:
	bm = base.I32_wrap_i64(cW)
	ao = base.I32_wrap_i64(cX)
	if ao&-129 != 67 {
		goto bG
	}
	if bm&-129 == 67 {
		goto bH
	}
bG:
	if ao != bm {
		goto c
	}
	if ao == 4 {
		goto bI
	}
	if base.I32_trunc_sat_f64_u(d1) != base.I32_trunc_sat_f64_u(d2) {
		goto c
	}
	e = l
	goto b
bH:
	jg = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = jj
	fE = Fn10130(m, b+912, b+896)
	a = m.M
	if fE != 0 {
		e = l
		goto b
	}
	goto c
bI:
	jc = *(*int64)(unsafe.Add(a, uint32(b)+2648))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+2640))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = jf
	fD = Fn10146(m, b+944, b+928)
	a = m.M
	if fD == 0 {
		e = l
		goto b
	}
	goto c
j:
	dw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = dw
	goto k
ao:
	if br != 67 {
		goto bJ
	}
	ds = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2480)) = ds
	dt = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2488)) = dt
	kg = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = kh
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dt
	Fn9060(m, b+2592, b+320, b+304)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	ki = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = kj
	aN = aM
	goto Y
bK:
	dq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2528)) = dq
	dr = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2536)) = dr
	kc = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = kd
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dr
	Fn9060(m, b+2592, b+384, b+368)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	ke = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = kf
	goto ao
X:
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = j7
	Fn9207(m, b+2592, b+448)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	j8 = *(*int64)(unsafe.Add(a, uint32(b)+2848))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j8
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+2856))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = j9
	Fn9207(m, b+2592, b+432)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	ka = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2840)) = ka
	kb = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2832)) = kb
	bt = base.B2i32(dn == 0) | base.B2i32(bp != 0)
	dC = aL
	goto ax
V:
	br = S & -129
	if br == 67 {
		goto bK
	}
	do = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2520)) = do
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = j5
	dp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2512)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = do
	Fn9878(m, b+2832, b+416, b+400)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	goto ao
at:
	if B&4398046511104 != 0 {
		bq = b + 2592
		*(*int64)(unsafe.Add(a, uint32(bq)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bq))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(B)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = int64(uint64(B)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = base.F64_convert_i32_u(base.I32_wrap_i64(B))
	goto k
bJ:
	du = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+2464)) = du
	dv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2472)) = dv
	kk = *(*int64)(unsafe.Add(a, uint32(b)+2864))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+2872))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = kl
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dv
	Fn9878(m, b+2592, b+352, b+336)
	a = m.M
	f7 = m.ExcPending
	if f7 != 0 {
		goto a
	}
	km = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2824)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2816)) = kn
	aN = aM
	goto Y
l:
	dz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = dz
	goto m
av:
	if C&4398046511104 != 0 {
		bs = b + 2592
		*(*int64)(unsafe.Add(a, uint32(bs)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bs))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(C)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = int64(uint64(C)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = base.F64_convert_i32_u(base.I32_wrap_i64(C))
	goto m
o:
	dI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+2592)) = dI
	goto p
n:
	kM = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	if kM != 0 {
		goto bL
	}
	lz = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	if base.I32_trunc_sat_f64_u(lz) == 0 {
		ac = I
		W = H
		as = H
		aP = I
		g = R
		goto U
	}
bL:
	Fn10117(m)
	a = m.M
	kN = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = kO
	Fn9116(m, b+2592, b+192)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto a
	}
	ac = I
	W = H
	as = H
	aP = I
	g = R
	goto U
aB:
	kG = *(*int64)(unsafe.Add(a, uint32(b)+2784))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = kG
	kH = *(*int64)(unsafe.Add(a, uint32(b)+2792))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = kH
	Fn9207(m, b+2592, b+224)
	a = m.M
	gi = m.ExcPending
	if gi != 0 {
		goto a
	}
	kI = *(*int64)(unsafe.Add(a, uint32(b)+2600))
	*(*int64)(unsafe.Add(a, uint32(b)+2744)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+2592))
	*(*int64)(unsafe.Add(a, uint32(b)+2736)) = kJ
	ly = *(*float64)(unsafe.Add(a, uint32(b)+2784))
	ar = d + base.I32_trunc_sat_f64_u(ly)
	gj = *(*int32)(unsafe.Add(a, uint32(ar)))
	if uint32(gj) < 3 {
		goto R
	}
	gk = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if uint32(gk) <= 2 {
		goto R
	}
	gl = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	E = *(*int64)(unsafe.Add(a, uint32(d+gl)+16))
	if E == 0 {
		goto R
	}
	if 18444492273895866367 < uint64(E) {
		goto bM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = E
S:
	dH = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	if 1 < uint64(dH+-1) {
		goto bN
	}
	d3 = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	d4 = float64(0)
	if base.F64_gt(d3, d4)|base.F64_lt(d3, d4) != 1 {
		T = j
		goto q
	}
	goto n
aC:
	if D&4398046511104 != 0 {
		bw = b + 2592
		*(*int64)(unsafe.Add(a, uint32(bw)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bw))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(D)), float64(2.251799813685248e+15))
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2600)) = int64(uint64(D)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2592)) = base.F64_convert_i32_u(base.I32_wrap_i64(D))
	goto p
R:
	dG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+2432)) = dG
	goto S
bM:
	if E&4398046511104 != 0 {
		bx = b + 2432
		*(*int64)(unsafe.Add(a, uint32(bx)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bx))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(E)), float64(2.251799813685248e+15))
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2440)) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2432)) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto S
bN:
	if dH == 0 {
		T = j
		goto q
	}
	kK = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = kL
	gm = Fn10003(m, b+208)
	a = m.M
	if gm == 0 {
		T = j
		goto q
	}
	goto n
aa:
	goto aH
}
func Fn9451(m *base.Module, l0 int32, l1 float64) float64 {
	var a float64
	if l0 != 0 {
		a = base.F64_neg(l1)
	} else {
		a = l1
	}
	return base.F64_mul(l1, a)
}

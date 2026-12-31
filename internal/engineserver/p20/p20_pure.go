package p20

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p19"
	"math"
	"unsafe"
)

func Fn35(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var dy, b, dz, dA, dB, dC, dD, a1, x, dE, dF, c, a2, aa, dG, dH int32
	var dI, a3, a4, a5, a6, ab, dJ, ac, ad, dK, dL, dM, dN, dO, dP, C int32
	var dQ, dR, a7, y, dS, dT, d, a8, ae, dU, dV, dW, a9, ba, bb, bc int32
	var af, dX, ag, ah, dY, dZ, D, d0, d1, ai, z, d2, d3, e, bd, aj int32
	var d4, d5, d6, be, bf, bg, bh, ak, d7, al, am, d8, d9, ea, eb, ec int32
	var ed, E, ee, ef, bi, bj, bk, bl, an, L, eg, eh, ei, F, N, bm int32
	var ej, bn, ek, ao, bo, bp, el, em, bq, en, br, bs, bt, bu, ap, O int32
	var eo, ep, eq, G, P, bv, er, bw, es, aq, bx, by, et, eu, bz, ev int32
	var ar, bA, ew, bB, bC, as, Q, ex, ey, ez, eA, R, eB, eC, S, bD int32
	var bE, bF, bG, j, eD, eE, bH, eF, eG, o, eH, H, at, bI, au, eI int32
	var eJ, eK, av, aw, ax, eL, eM, bJ, bK, eN, I, ay, eO, i, bL, eP int32
	var bM, az, eQ, eR, eS, eT, eU, eV, aA, eW, eX, eY, T, bN, eZ, bO int32
	var bP, aB, U, e0, e1, e2, e3, V, e4, e5, W, bQ, bR, bS, e6, e7 int32
	var e8, bT, e9, aC, bU, bV, fa, fb, fc, fd, aD, fe, ff, fg, X, fh int32
	var fi, aE, A, fj, fk, f, bW, aF, fl, fm, fn, bX, bY, bZ, b0, aG int32
	var fo, aH, aI, fp, fq, fr, fs, ft, fu, J, fv, fw, b1, B, fx, fy int32
	var g, b2, aJ, fz, fA, fB, b3, b4, b5, b6, aK, fC, aL, aM, fD, fE int32
	var K, fF, fG, fH, fI, fJ, fK, fL, fM, fN int32
	var h, b7, fO, fP, fQ, b8, r, b9, ca, fR, fS, fT, fU, fV, cb, cc int64
	var cd, fW, fX, fY, fZ, ce, s, cf, cg, f0, f1, f2, f3, f4, ch, f5 int64
	var f6, f7, f8, ci, cj, ck, cl, cm, cn, co, f9, ga, cp, t, cq, cr int64
	var gb, gc, gd, ge, gf, cs, ct, gg, gh, gi, gj, gk, gl, gm, cu, cv int64
	var cw, cx, cy, Y, cz, p, cA, gn, gp, gq, gr, gs, cB, cC, cD, cE int64
	var cF, Z, cG, q, cH, gt, gu, gv, cI, cJ, cK, cL, gw, cM, gx, gy int64
	var gz, gA, gB, cN, u, cO, cP, cQ, cR, gC, gD, aN, gE, gF, gG, gH int64
	var gI, gJ, cS, cT, cU, cV, cW, aO, cX, cY, gK, gL, cZ, c0, c1, c2 int64
	var aP, aQ, gM, gN, gO, gP, c3, gQ, gR, aR, gS, gT, c4, gU, gV, c5 int64
	var gW, gX, gY, c6, v, c7, c8, gZ, g0, g1, g2, g3, c9, g4, g5, g6 int64
	var g7, g8, g9, da, w, db, dc, ha, hb, hc, hd, he, dd, hf, hg, hh int64
	var hi, hj, hk, aS, aT, de, df, dg, hl, hm, hn, ho, hp, hq, hr, dh int64
	var hs, ht, di, dj, aU, aV, hu, hv, hw, hx, hy, hz, dk int64
	var hA, hB, hC, hD, hE, hF, dl, aW, hG, hH, hI, aX, dm, k, l, dn float64
	var n, hJ, hK, do, dp, dq, dr, aY, ds, dt, du, dv, aZ, hL, hM, hN float64
	var a0, hO, hP, hQ, dw, dx, hR float64
	dy = m.G0
	b = dy - 3456
	m.G0 = b
	if 33030144 <= uint32(b+1408) {
		goto w
	}
	dz = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(dz-(b+1408)) < 131073 {
		goto w
	}
	Fn390(m, b+1408)
	a = m.M
	dA = m.ExcPending
	if dA != 0 {
		goto a
	}
w:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = h
	dB = Fn690(m)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(dB)
	b7 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = b7
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fO
	Fn1867(m, b+1376, b+896, 67600, 1052544)
	a = m.M
	dD = m.ExcPending
	if dD != 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+1384))
	switch a1 {
	case 0:
		goto N
	case 1:
		goto O
	case 2:
		goto P
	case 3, 4, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto Q
	case 5:
		goto R
	case 6:
		goto S
	case 33:
		goto T
	case 67:
		goto x
	default:
	}
	if a1 == 195 {
		goto x
	}
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4665148671816368128
b:
	fU = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fV
	a4 = b + 864
	a5 = 7664
	a6 = 6
	cb = *(*int64)(unsafe.Add(a, uint32(a4)+8))
	if cb&-129 == 67 {
		goto U
	}
	C = 0
d:
	if C == 0 {
		goto y
	}
	cc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = cc
	cd = 4679381849837928448
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cd
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cc
	Fn1041(m, b+1344, b+848, -199021106)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = fX
	Fn1867(m, b+1328, b+832, 67648, 1064568)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+1336))
	if a7 != 33 {
		goto V
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fZ
	y = b + 1184
	dS = 0
	dT = m.G0
	d = dT - 48
	m.G0 = d
	a8 = *(*int32)(unsafe.Add(a, _consts[1]))
	hD = *(*float64)(unsafe.Add(a, uint32(b+816)))
	ae = a8 + base.I32_trunc_sat_f64_u(hD)
	dU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if dU == dS {
		goto W
	}
	dV = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if dV != 0 {
		goto X
	}
W:
	ce = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = ce
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = ce
e:
	cg = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cg
	f0 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = f0
	a9 = base.I32_wrap_i64(cg)
	if a9 == 33 {
		goto Y
	}
	if a9 != 6 {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(y))) = 4665131079630323712
z:
	m.G0 = d + 48
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = f4
	ba = b + 800
	bb = 7648
	bc = 8
	ch = *(*int64)(unsafe.Add(a, uint32(ba)+8))
	if ch&-129 == 67 {
		goto aa
	}
	D = 0
f:
	aW = base.F64_convert_i32_s(D)
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = aW
	if base.F64_eq(aW, float64(0)) != 0 {
		goto y
	}
	ci = 4679381849837928448
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ci
	cj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cj
	Fn1041(m, b+1168, b+784, -199021106)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	ck = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ck
	Fn1867(m, b+1168, b+768, 67648, 1064640)
	a = m.M
	d1 = m.ExcPending
	if d1 != 0 {
		goto a
	}
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = cm
	co = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ai = base.I32_wrap_i64(co)
	if ai != 33 {
		goto ac
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ga
	z = b + 1136
	d2 = 0
	d3 = m.G0
	e = d3 - 48
	m.G0 = e
	bd = *(*int32)(unsafe.Add(a, _consts[1]))
	hG = *(*float64)(unsafe.Add(a, uint32(b+752)))
	aj = bd + base.I32_trunc_sat_f64_u(hG)
	d4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if d4 == d2 {
		goto ad
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if d5 != 0 {
		goto ae
	}
ad:
	cp = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = cp
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = cp
g:
	cr = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cr
	gb = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = gb
	be = base.I32_wrap_i64(cr)
	if be == 33 {
		goto af
	}
	if be != 6 {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(z))) = 4665131079630323712
A:
	m.G0 = e + 48
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = gf
	bf = b + 736
	bg = 7664
	bh = 6
	cs = *(*int64)(unsafe.Add(a, uint32(bf)+8))
	if cs&-129 == 67 {
		goto ah
	}
	E = 0
h:
	aX = base.F64_convert_i32_s(E)
ai:
	ct = co & 4294967295
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = aX
	dm = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(aX, float64(0)) != 0 {
		goto p
	}
	if ct != 7 {
		goto aj
	}
	if base.I32_trunc_sat_f64_u(dm) == 0 {
		goto p
	}
aj:
	gg = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = gh
	Fn1867(m, b+1168, b+720, 344, 1064712)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	gi = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	if gi&4294967167 != 67 {
		goto p
	}
	gj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = gk
	Fn1867(m, b+1264, b+704, 344, 1064784)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, _consts[1]))
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	bk = 72
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(bj<<1)+uint32(_consts[3]))))
	an = bj * 12
	L = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[4])))
	eg = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[5])))
	if uint32(eg) <= uint32(L) {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[4]))) = L + bl
	eh = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(eh+int32(uint32(L)>>4)))) = uint8(bk)
	F = L
al:
	N = bi + F
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = F + 16
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	gl = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = gm
	bm = b + 688
	k = *(*float64)(unsafe.Add(a, uint32(bm)))
	cu = *(*int64)(unsafe.Add(a, uint32(bm)+8))
	cv = cu + -1
	if 3 < uint64(cv) {
		goto q
	}
	switch base.I32_wrap_i64(cv) {
	default:
	case 1, 2:
		goto q
	case 3:
		goto am
	}
	cw = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(cw) {
		goto an
	}
	cx = cw
ao:
	Y = cx
B:
	el = 0
	em = *(*int32)(unsafe.Add(a, _consts[1]))
	bq = em + F
	*(*int32)(unsafe.Add(a, uint32(bq))) = 1
	if Y == 0 {
		goto ap
	}
	cz = Y
aq:
	*(*int64)(unsafe.Add(a, uint32(bq+el)+16)) = cz
	*(*int32)(unsafe.Add(a, uint32(N))) = 1
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(F)
	cA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = p
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cA
	gq = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = gq
	Fn579(m, b+1168, b+672, b+656, b+640, b+624)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	ar = bi
ar:
	dn = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cI
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = dn
	bA = b + 1248
	ew = 4
	bB = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(bB<<1)+uint32(_consts[3]))))
	as = bB * 12
	Q = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[4])))
	ex = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[5])))
	if uint32(ex) <= uint32(Q) {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[4]))) = Q + bC
	ey = *(*int32)(unsafe.Add(a, _consts[6]))
	ez = 7
	*(*uint8)(unsafe.Add(a, uint32(ey+int32(uint32(Q)>>4)))) = uint8(ez)
	R = Q
at:
	*(*int64)(unsafe.Add(a, uint32(bA)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bA))) = base.F64_convert_i32_u(R)
	eB = 0
	eC = *(*int32)(unsafe.Add(a, _consts[1]))
	S = eC + R
	*(*uint16)(unsafe.Add(a, uint32(S)+2)) = uint16(ew)
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(eB)
	*(*int64)(unsafe.Add(a, uint32(S)+4)) = 65536
	bD = R + 16
	bE = 2147483647
	if uint32(bD) < uint32(bE) {
		goto au
	}
	bF = bE
av:
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = bF
	n = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	bG = base.I32_trunc_sat_f64_u(n)
	j = ar + bG
	*(*uint8)(unsafe.Add(a, uint32(j)+18)) = uint8(cI)
	eD = 514
	*(*uint16)(unsafe.Add(a, uint32(j)+16)) = uint16(eD)
	*(*uint8)(unsafe.Add(a, uint32(j)+19)) = uint8(ct)
	cJ = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = cJ
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = cJ
	*(*float64)(unsafe.Add(a, uint32(j)+40)) = dn
	*(*float64)(unsafe.Add(a, uint32(j)+48)) = dm
	eE = 4
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(eE)
	bH = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[8])))
	if bH != 0 {
		goto aw
	}
	eF = 0
	eG = m.G0
	o = eG - 32
	m.G0 = o
	eH = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[9])))
	at = Fn1828(m, H, H)
	a = m.M
	bI = H << 3
	if bI == eF {
		goto ax
	}
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	eI = *(*int32)(unsafe.Add(a, uint32(au+at)+4))
	base.MemoryCopy(m, au+eI, au+67728, bI)
ax:
	if H < 1 {
		goto ay
	}
	eJ = 0
	eK = *(*int32)(unsafe.Add(a, _consts[1]))
	av = 67728
	aw = eJ
	ax = eK
az:
	cK = *(*int64)(unsafe.Add(a, uint32(ax+av)))
	if cK&-8796093022208 != -1618481116086272 {
		bJ = ax
		goto aA
	}
	eL = Fn1837(m, base.I32_wrap_i64(cK))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(o)+16)) = base.F64_convert_i32_u(eL)
	cL = 72
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = cL
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = cL
	gw = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(o))) = gw
	Fn1834(m, at, aw, o)
	a = m.M
	eM = *(*int32)(unsafe.Add(a, _consts[1]))
	bJ = eM
aA:
	bK = aw + 1
	if H != bK {
		av = av + 8
		aw = bK
		ax = bJ
		goto az
	}
ay:
	m.G0 = o + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(at)
	cM = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cM
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gz
	Fn721(m, b+1168, b+528, 1052616, b+512)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
aB:
	gA = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gB
	I = b + 1008
	ay = b + 496
	eO = m.G0
	i = eO - 48
	m.G0 = i
	bL = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if bL == 6 {
		goto aC
	}
	if bL != 33 {
		goto aD
	}
	eP = 0
	bM = *(*int32)(unsafe.Add(a, _consts[1]))
	hJ = *(*float64)(unsafe.Add(a, uint32(ay)))
	az = bM + base.I32_trunc_sat_f64_u(hJ)
	eQ = *(*int32)(unsafe.Add(a, uint32(az)))
	if eQ == eP {
		goto aE
	}
	eR = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if eR != 0 {
		goto aF
	}
aE:
	cN = 0
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = cN
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = cN
i:
	cP = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = cQ
	*(*int64)(unsafe.Add(a, uint32(i))) = cQ
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = cP
	Fn726(m, I, i)
	a = m.M
C:
	m.G0 = i + 48
	cR = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	if 1 < uint64(cR+-1) {
		goto aG
	}
	do = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	dp = float64(0)
	if base.F64_gt(do, dp)|base.F64_lt(do, dp) == 1 {
		goto D
	}
E:
	Fn1758(m, 42, 67760)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
x:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4642648265865560064
	goto b
T:
	fP = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fQ
	x = b + 1360
	dE = 0
	dF = m.G0
	c = dF - 48
	m.G0 = c
	a2 = *(*int32)(unsafe.Add(a, _consts[1]))
	hA = *(*float64)(unsafe.Add(a, uint32(b+880)))
	aa = a2 + base.I32_trunc_sat_f64_u(hA)
	dG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if dG == dE {
		goto aH
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if dH != 0 {
		goto aI
	}
aH:
	b8 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = b8
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = b8
j:
	ca = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ca
	fR = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fR
	a3 = base.I32_wrap_i64(ca)
	if a3 == 33 {
		goto aJ
	}
	if a3 != 6 {
		goto aK
	}
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(x))) = 4665131079630323712
F:
	m.G0 = c + 48
	goto b
R:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4679384048861184000
	goto b
S:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4665131079630323712
	goto b
N:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4657900691166068736
	goto b
P:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4679382949349556224
	goto b
O:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = 4658340495817179136
	goto b
aI:
	dI = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	r = *(*int64)(unsafe.Add(a, uint32(a2+dI)))
	if r == 0 {
		b9 = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = b9
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = b9
		goto j
	}
	if !(18444492273895866367 < uint64(r)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = r
		goto j
	}
	if r&4398046511104 != 0 {
		Fn1739(m, c+32, r)
		a = m.M
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto j
aK:
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(x))) = 4665148671816368128
	goto F
aJ:
	fS = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fT
	Fn732(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 195
	hB = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(hB))
	goto F
c:
	m.G0 = b + 3456
	return
k:
	hs = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hs
	ht = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ht
	Fn1867(m, b+1392, b+160, 67864, 1065360)
	a = m.M
	fJ = m.ExcPending
	if fJ != 0 {
		goto a
	}
	di = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = di
	Fn1867(m, b+1168, b+144, 67664, 1065432)
	a = m.M
	fK = m.ExcPending
	if fK != 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aU
	hu = *(*int64)(unsafe.Add(a, uint32(b)+1400))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hv
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aU
	hw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hx
	Fn1159(m, b+1168, b+128, b+112, b+96)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	fM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if fM == 0 {
		goto aL
	}
	hy = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hz
	goto c
y:
	gU = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gU
	gV = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gV
	Fn1867(m, b+1168, b+272, 67816, 1065000)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = c5
	gW = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = gW
	aE = base.I32_wrap_i64(c5)
	if aE != 33 {
		goto aM
	}
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gY
	A = b + 944
	fj = 0
	fk = m.G0
	f = fk - 48
	m.G0 = f
	bW = *(*int32)(unsafe.Add(a, _consts[1]))
	hL = *(*float64)(unsafe.Add(a, uint32(b+256)))
	aF = bW + base.I32_trunc_sat_f64_u(hL)
	fl = *(*int32)(unsafe.Add(a, uint32(aF)))
	if fl == fj {
		goto aN
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if fm != 0 {
		goto aO
	}
aN:
	c6 = 0
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = c6
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = c6
l:
	c8 = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = c8
	gZ = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = gZ
	bX = base.I32_wrap_i64(c8)
	if bX == 33 {
		goto aP
	}
	if bX != 6 {
		goto aQ
	}
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(A))) = 4665131079630323712
G:
	m.G0 = f + 48
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g3
	bY = b + 240
	bZ = 7664
	b0 = 6
	c9 = *(*int64)(unsafe.Add(a, uint32(bY)+8))
	if c9&-129 == 67 {
		goto aR
	}
	J = 0
m:
	a0 = base.F64_convert_i32_s(J)
aS:
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = a0
	if base.F64_eq(a0, float64(0)) != 0 {
		goto k
	}
	g4 = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g4
	g5 = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g5
	Fn1867(m, b+1312, b+224, 67816, 1065072)
	a = m.M
	fv = m.ExcPending
	if fv != 0 {
		goto a
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g7
	Fn1867(m, b+1280, b+208, 67832, 1065144)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+1288))
	if b1 != 33 {
		goto aT
	}
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g9
	B = b + 928
	fx = 0
	fy = m.G0
	g = fy - 48
	m.G0 = g
	b2 = *(*int32)(unsafe.Add(a, _consts[1]))
	hO = *(*float64)(unsafe.Add(a, uint32(b+192)))
	aJ = b2 + base.I32_trunc_sat_f64_u(hO)
	fz = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if fz == fx {
		goto aU
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if fA != 0 {
		goto aV
	}
aU:
	da = 0
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = da
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = da
n:
	dc = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = dc
	ha = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ha
	b3 = base.I32_wrap_i64(dc)
	if b3 == 33 {
		goto aW
	}
	if b3 != 6 {
		goto aX
	}
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(B))) = 4665131079630323712
H:
	m.G0 = g + 48
	hd = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = he
	b4 = b + 176
	b5 = 7648
	b6 = 8
	dd = *(*int64)(unsafe.Add(a, uint32(b4)+8))
	if dd&-129 == 67 {
		goto aY
	}
	K = 0
o:
	dx = base.F64_convert_i32_s(K)
aZ:
	if base.F64_eq(dx, float64(0)) != 0 {
		goto k
	}
	hj = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hj
	hk = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hk
	Fn1867(m, b+1168, b+80, 67816, 1065216)
	a = m.M
	fF = m.ExcPending
	if fF != 0 {
		goto a
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aS
	Fn1867(m, b+1168, b+64, 67832, 1065288)
	a = m.M
	fG = m.ExcPending
	if fG != 0 {
		goto a
	}
	hR = *(*float64)(unsafe.Add(a, uint32(b)+1168))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = hR
	de = 4679398342512345088
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = de
	df = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dg
	hl = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = hp
	Fn1166(m, b+1168, b+48, b+32, b+16, b)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	fI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if fI == 0 {
		goto a0
	}
	hq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hr
	goto c
U:
	hC = *(*float64)(unsafe.Add(a, uint32(a4)))
	ab = base.I32_trunc_sat_f64_u(hC)
	if a5 == ab {
		C = 1
		goto d
	}
	dJ = 0
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = ac + ab
	dK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if dK != a6 {
		goto a1
	}
	if cb == 195 {
		goto a2
	}
	dL = Fn1848(m, a5, ab, a6)
	a = m.M
	C = dL
	goto d
a1:
	C = dJ
	goto d
a2:
	dM = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	dN = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[12])))
	dO = *(*int32)(unsafe.Add(a, uint32(ad+6)))
	dP = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[13])))
	C = base.B2i32(dM == dN) & base.B2i32(dO == dP)
	goto d
V:
	if a7 == 6 {
		goto a3
	}
	dl = float64(0)
a4:
	aW = dl
	goto ab
X:
	dW = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	s = *(*int64)(unsafe.Add(a, uint32(a8+dW)))
	if s == 0 {
		cf = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = cf
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = cf
		goto e
	}
	if !(18444492273895866367 < uint64(s)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = s
		goto e
	}
	if s&4398046511104 != 0 {
		Fn1739(m, d+32, s)
		a = m.M
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(s)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(s))
	goto e
Z:
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(y))) = 4665148671816368128
	goto z
Y:
	f1 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = f2
	Fn732(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 195
	hE = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(y))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(hE))
	goto z
aa:
	hF = *(*float64)(unsafe.Add(a, uint32(ba)))
	af = base.I32_trunc_sat_f64_u(hF)
	if bb == af {
		D = 1
		goto f
	}
	dX = 0
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = ag + af
	dY = *(*int32)(unsafe.Add(a, uint32(ah)))
	if dY != bc {
		goto a5
	}
	if ch == 195 {
		goto a6
	}
	dZ = Fn1848(m, bb, af, bc)
	a = m.M
	D = dZ
	goto f
a5:
	D = dX
	goto f
a6:
	f5 = *(*int64)(unsafe.Add(a, uint32(ah+4)))
	f6 = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[14])))
	f7 = *(*int64)(unsafe.Add(a, uint32(ah+4)))
	f8 = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[14])))
	D = base.B2i32(f5 == f6) & base.B2i32(f7 == f8)
	goto f
a3:
	dl = float64(1)
	goto a4
ac:
	aX = base.F64_convert_i32_u(base.B2i32(2 < uint32(ai&-5)) & base.B2i32(ai&-129 != 67))
	goto ai
ae:
	d6 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	t = *(*int64)(unsafe.Add(a, uint32(bd+d6)))
	if t == 0 {
		cq = 0
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = cq
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = cq
		goto g
	}
	if !(18444492273895866367 < uint64(t)) {
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = t
		goto g
	}
	if t&4398046511104 != 0 {
		Fn1739(m, e+32, t)
		a = m.M
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto g
ag:
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(z))) = 4665148671816368128
	goto A
af:
	gc = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = gd
	Fn732(m, e+32, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 195
	hH = *(*float64)(unsafe.Add(a, uint32(e)+32))
	*(*float64)(unsafe.Add(a, uint32(z))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(hH))
	goto A
ah:
	hI = *(*float64)(unsafe.Add(a, uint32(bf)))
	ak = base.I32_trunc_sat_f64_u(hI)
	if bg == ak {
		E = 1
		goto h
	}
	d7 = 0
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	am = al + ak
	d8 = *(*int32)(unsafe.Add(a, uint32(am)))
	if d8 != bh {
		goto a7
	}
	if cs == 195 {
		goto a8
	}
	d9 = Fn1848(m, bg, ak, bh)
	a = m.M
	E = d9
	goto h
a7:
	E = d7
	goto h
a8:
	ea = *(*int32)(unsafe.Add(a, uint32(am+4)))
	eb = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[12])))
	ec = *(*int32)(unsafe.Add(a, uint32(am+6)))
	ed = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[13])))
	E = base.B2i32(ea == eb) & base.B2i32(ec == ed)
	goto h
p:
	br = *(*int32)(unsafe.Add(a, _consts[1]))
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	bt = 72
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(bs<<1)+uint32(_consts[3]))))
	ap = bs * 12
	O = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[4])))
	eo = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[5])))
	if uint32(eo) <= uint32(O) {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[4]))) = O + bu
	ep = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(ep+int32(uint32(O)>>4)))) = uint8(bt)
	G = O
ba:
	P = br + G
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = G + 16
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	gr = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = gs
	bv = b + 608
	l = *(*float64)(unsafe.Add(a, uint32(bv)))
	cB = *(*int64)(unsafe.Add(a, uint32(bv)+8))
	cC = cB + -1
	if 3 < uint64(cC) {
		goto r
	}
	switch base.I32_wrap_i64(cC) {
	default:
	case 1, 2:
		goto r
	case 3:
		goto bb
	}
	cD = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(cD) {
		goto bc
	}
	cE = cD
bd:
	Z = cE
I:
	et = 0
	eu = *(*int32)(unsafe.Add(a, _consts[1]))
	bz = eu + G
	*(*int32)(unsafe.Add(a, uint32(bz))) = 1
	if Z == 0 {
		goto be
	}
	cG = Z
bf:
	*(*int64)(unsafe.Add(a, uint32(bz+et)+16)) = cG
	*(*int32)(unsafe.Add(a, uint32(P))) = 1
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(G)
	cH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = q
	gt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	gu = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cH
	gv = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = gv
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = gt
	Fn579(m, b+1168, b+592, b+576, b+560, b+544)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	ar = br
	goto ar
ak:
	ei = Fn1760(m, bl, bk)
	a = m.M
	F = ei
	goto al
q:
	Y = cu<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto B
am:
	if base.F64_ge(k, float64(0)) == 0 {
		goto bg
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto q
	}
bg:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto J
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto J
	}
	bp = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
bh:
	Y = base.I64_extend_i32_u(bp) | -2212217395085312
	goto B
an:
	cx = 9221120237041090560
	goto ao
J:
	ej = 0
	bn = Fn1738(m, ej, 4)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, _consts[1]))
	ao = bn + ek
	cy = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = cy
	*(*int32)(unsafe.Add(a, uint32(ao))) = base.F64_lt(k, float64(0))
	if uint64(cy) < 4294967296 {
		goto bi
	}
	bo = 2
bj:
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = bo
	bp = bn
	goto bh
bi:
	bo = 1
	goto bj
ap:
	cz = -2243003720663040
	goto aq
a9:
	eq = Fn1760(m, bu, bt)
	a = m.M
	G = eq
	goto ba
r:
	Z = cB<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto I
bb:
	if base.F64_ge(l, float64(0)) == 0 {
		goto bk
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto r
	}
bk:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto K
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto K
	}
	by = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
bl:
	Z = base.I64_extend_i32_u(by) | -2212217395085312
	goto I
bc:
	cE = 9221120237041090560
	goto bd
K:
	er = 0
	bw = Fn1738(m, er, 4)
	a = m.M
	es = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = bw + es
	cF = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = cF
	*(*int32)(unsafe.Add(a, uint32(aq))) = base.F64_lt(l, float64(0))
	if uint64(cF) < 4294967296 {
		goto bm
	}
	bx = 2
bn:
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = bx
	by = bw
	goto bl
bm:
	bx = 1
	goto bn
be:
	cG = -2243003720663040
	goto bf
as:
	eA = Fn1760(m, bC, 7)
	a = m.M
	R = eA
	goto at
au:
	bF = bD
	goto av
aw:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(bH)
	goto aB
aC:
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 2
	eT = *(*int32)(unsafe.Add(a, _consts[1]))
	hK = *(*float64)(unsafe.Add(a, uint32(ay)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT+base.I32_trunc_sat_f64_u(hK))))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(eU)+uint32(_consts[15]))))
	*(*float64)(unsafe.Add(a, uint32(I))) = base.F64_convert_i32_u(int32(uint32(eV)>>4) & 1)
	goto C
aD:
	*(*int64)(unsafe.Add(a, uint32(I)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(I))) = 0
	goto C
aF:
	eS = *(*int32)(unsafe.Add(a, uint32(az)+4))
	u = *(*int64)(unsafe.Add(a, uint32(bM+eS)))
	if u == 0 {
		cO = 0
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = cO
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = cO
		goto i
	}
	if !(18444492273895866367 < uint64(u)) {
		*(*int64)(unsafe.Add(a, uint32(i)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(i)+32)) = u
		goto i
	}
	if u&4398046511104 != 0 {
		Fn1739(m, i+32, u)
		a = m.M
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = int64(uint64(u)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(i)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	goto i
D:
	bN = b + 1232
	eZ = 4
	bO = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(bO<<1)+uint32(_consts[3]))))
	aB = bO * 12
	U = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[4])))
	e0 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[5])))
	if uint32(e0) <= uint32(U) {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[4]))) = U + bP
	e1 = *(*int32)(unsafe.Add(a, _consts[6]))
	e2 = 7
	*(*uint8)(unsafe.Add(a, uint32(e1+int32(uint32(U)>>4)))) = uint8(e2)
	V = U
bp:
	*(*int64)(unsafe.Add(a, uint32(bN)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bN))) = base.F64_convert_i32_u(V)
	e4 = 0
	e5 = *(*int32)(unsafe.Add(a, _consts[1]))
	W = e5 + V
	*(*uint16)(unsafe.Add(a, uint32(W)+2)) = uint16(eZ)
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(e4)
	*(*int64)(unsafe.Add(a, uint32(W)+4)) = 65536
	bQ = V + 16
	bR = 2147483647
	if uint32(bQ) < uint32(bR) {
		goto bq
	}
	bS = bR
br:
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bS
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gF
	Fn1867(m, b+1216, b+464, 328, 1064856)
	a = m.M
	e6 = m.ExcPending
	if e6 != 0 {
		goto a
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gJ
	Fn816(m, b+1168, b+448, b+432)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = -536561674287024
	cS = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	cT = cS + -1
	if 3 < uint64(cT) {
		goto s
	}
	switch base.I32_wrap_i64(cT) {
	default:
	case 1, 2:
		goto s
	case 3:
		goto bs
	}
	cU = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(cU) {
		goto bt
	}
	cV = cU
bu:
	aO = cV
L:
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aO
	cX = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cY
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gL
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cY
	Fn1195(m, b+1296, b+416, b+400, b+384, 2, b+992)
	a = m.M
	fa = m.ExcPending
	if fa != 0 {
		goto a
	}
	cZ = 4679381849837928448
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cZ
	c0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c0
	Fn1041(m, b+1168, b+368, -199021106)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c2
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c1
	Fn1867(m, b+1168, b+352, 67792, 1064928)
	a = m.M
	fc = m.ExcPending
	if fc != 0 {
		goto a
	}
	aP = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aP
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gP
	Fn1159(m, b+960, b+336, b+320, b+304)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if 1 < uint64(c3+-1) {
		goto bv
	}
	ds = *(*float64)(unsafe.Add(a, uint32(b)+960))
	dt = float64(0)
	if base.F64_gt(ds, dt)|base.F64_lt(ds, dt) != 1 {
		goto t
	}
	goto k
aG:
	if cR == 0 {
		goto E
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1008))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gD
	aA = b + 480
	aN = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	if aN != 1 {
		goto bw
	}
	dq = *(*float64)(unsafe.Add(a, uint32(aA)))
	dr = float64(0)
	T = base.F64_gt(dq, dr) | base.F64_lt(dq, dr)
u:
	if T == 0 {
		goto E
	}
	goto D
bw:
	aY = *(*float64)(unsafe.Add(a, uint32(aA)))
	if aN&-129 == 67 {
		eW = 0
		eX = *(*int32)(unsafe.Add(a, _consts[1]))
		eY = *(*int32)(unsafe.Add(a, uint32(eX+base.I32_trunc_sat_f64_u(aY))))
		T = base.B2i32(eY != eW)
		goto u
	}
	if aN == 4 {
		T = base.F64_ne(aY, float64(0))
		goto u
	}
	T = base.B2i32(base.I32_trunc_sat_f64_u(aY) != 0)
	goto u
bo:
	e3 = Fn1760(m, bP, 7)
	a = m.M
	V = e3
	goto bp
bq:
	bS = bQ
	goto br
s:
	aO = cS<<43 | base.I64_extend_i32_u(bG) | -2251799813685248
	goto L
bs:
	if base.F64_ge(n, float64(0)) == 0 {
		goto bx
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto s
	}
bx:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto M
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto M
	}
	bV = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
by:
	aO = base.I64_extend_i32_u(bV) | -2212217395085312
	goto L
bt:
	cV = 9221120237041090560
	goto bu
M:
	e8 = 0
	bT = Fn1738(m, e8, 4)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, _consts[1]))
	aC = bT + e9
	cW = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = cW
	*(*int32)(unsafe.Add(a, uint32(aC))) = base.F64_lt(n, float64(0))
	if uint64(cW) < 4294967296 {
		goto bz
	}
	bU = 2
bA:
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = bU
	bV = bT
	goto by
bz:
	bU = 1
	goto bA
t:
	fh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if fh == 0 {
		goto bB
	}
	gS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = gT
	goto c
bv:
	if c3 == 0 {
		goto t
	}
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gR
	aD = b + 288
	aR = *(*int64)(unsafe.Add(a, uint32(aD)+8))
	if aR != 1 {
		goto bC
	}
	du = *(*float64)(unsafe.Add(a, uint32(aD)))
	dv = float64(0)
	X = base.F64_gt(du, dv) | base.F64_lt(du, dv)
v:
	if X != 0 {
		goto k
	}
	goto t
bC:
	aZ = *(*float64)(unsafe.Add(a, uint32(aD)))
	if aR&-129 == 67 {
		fe = 0
		ff = *(*int32)(unsafe.Add(a, _consts[1]))
		fg = *(*int32)(unsafe.Add(a, uint32(ff+base.I32_trunc_sat_f64_u(aZ))))
		X = base.B2i32(fg != fe)
		goto v
	}
	if aR == 4 {
		X = base.F64_ne(aZ, float64(0))
		goto v
	}
	X = base.B2i32(base.I32_trunc_sat_f64_u(aZ) != 0)
	goto v
bB:
	c4 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c4
	*(*int64)(unsafe.Add(a, uint32(l0))) = c4
	goto c
aM:
	a0 = base.F64_convert_i32_u(base.B2i32(2 < uint32(aE&-5)) & base.B2i32(aE&-129 != 67))
	goto aS
aO:
	fn = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	v = *(*int64)(unsafe.Add(a, uint32(bW+fn)))
	if v == 0 {
		c7 = 0
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = c7
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = c7
		goto l
	}
	if !(18444492273895866367 < uint64(v)) {
		*(*int64)(unsafe.Add(a, uint32(f)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(f)+32)) = v
		goto l
	}
	if v&4398046511104 != 0 {
		Fn1739(m, f+32, v)
		a = m.M
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = int64(uint64(v)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(f)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	goto l
aQ:
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(A))) = 4665148671816368128
	goto G
aP:
	g0 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = g1
	Fn732(m, f+32, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 195
	hM = *(*float64)(unsafe.Add(a, uint32(f)+32))
	*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(hM))
	goto G
aR:
	hN = *(*float64)(unsafe.Add(a, uint32(bY)))
	aG = base.I32_trunc_sat_f64_u(hN)
	if bZ == aG {
		J = 1
		goto m
	}
	fo = 0
	aH = *(*int32)(unsafe.Add(a, _consts[1]))
	aI = aH + aG
	fp = *(*int32)(unsafe.Add(a, uint32(aI)))
	if fp != b0 {
		goto bD
	}
	if c9 == 195 {
		goto bE
	}
	fq = Fn1848(m, bZ, aG, b0)
	a = m.M
	J = fq
	goto m
bD:
	J = fo
	goto m
bE:
	fr = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	fs = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[12])))
	ft = *(*int32)(unsafe.Add(a, uint32(aI+6)))
	fu = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[13])))
	J = base.B2i32(fr == fs) & base.B2i32(ft == fu)
	goto m
aT:
	if b1 == 6 {
		goto bF
	}
	dw = float64(0)
bG:
	dx = dw
	goto aZ
aV:
	fB = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	w = *(*int64)(unsafe.Add(a, uint32(b2+fB)))
	if w == 0 {
		db = 0
		*(*int64)(unsafe.Add(a, uint32(g)+40)) = db
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = db
		goto n
	}
	if !(18444492273895866367 < uint64(w)) {
		*(*int64)(unsafe.Add(a, uint32(g)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(g)+32)) = w
		goto n
	}
	if w&4398046511104 != 0 {
		Fn1739(m, g+32, w)
		a = m.M
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = int64(uint64(w)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(w))
	goto n
aX:
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(B))) = 4665148671816368128
	goto H
aW:
	hb = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = hc
	Fn732(m, g+32, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 195
	hP = *(*float64)(unsafe.Add(a, uint32(g)+32))
	*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(hP))
	goto H
aY:
	hQ = *(*float64)(unsafe.Add(a, uint32(b4)))
	aK = base.I32_trunc_sat_f64_u(hQ)
	if b5 == aK {
		K = 1
		goto o
	}
	fC = 0
	aL = *(*int32)(unsafe.Add(a, _consts[1]))
	aM = aL + aK
	fD = *(*int32)(unsafe.Add(a, uint32(aM)))
	if fD != b6 {
		goto bH
	}
	if dd == 195 {
		goto bI
	}
	fE = Fn1848(m, b5, aK, b6)
	a = m.M
	K = fE
	goto o
bH:
	K = fC
	goto o
bI:
	hf = *(*int64)(unsafe.Add(a, uint32(aM+4)))
	hg = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[14])))
	hh = *(*int64)(unsafe.Add(a, uint32(aM+4)))
	hi = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[14])))
	K = base.B2i32(hf == hg) & base.B2i32(hh == hi)
	goto o
bF:
	dw = float64(1)
	goto bG
a0:
	dh = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dh
	*(*int64)(unsafe.Add(a, uint32(l0))) = dh
	goto c
aL:
	dk = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dk
	*(*int64)(unsafe.Add(a, uint32(l0))) = dk
	goto c
}
func Fn163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var a0, b, a1, a2, a3, a4, a5, a6, g, f, a7, a8, a9, ba, bb, bc int32
	var bd, be, Q, bf, R, S, w, q, bg, bh, bi, bj, r, bk, bl, s int32
	var T, U, V, d, bm, bn, W, bo, bp, i, bq, o, x, X, y, br int32
	var bs, bt, z, A, B, bu, bv, Y, Z, bw, bx, aa, by, bz, bA, bB int32
	var bC, bD, bE, C, ab, j, ac, D, bF, bG, bH, ad, bI, bJ, bK, bL int32
	var bM, E, ae, k, af, F, bN, bO, bP, ag, bQ, bR, bS, bT, ah, ai int32
	var G, t, bU, bV, bW, p, u, aj, bX, ak, bY, H, al, am, bZ, b0 int32
	var an, b1, b2, b3, b4, b5, I, b6, b7, b8, b9 int32
	var c, ca, cb, cc, ao, ap, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm int64
	var cn, co, cp, cq, cr, cs, ct, cu, cv, cw, aq, cx, cy, cz, cA, cB int64
	var cC, cD, cE, cF, cG, ar, as, cH, at, cI, cJ, cK, cL, cM, cN, cO int64
	var au, cP, cQ, av, aw, cR, cS, cT, cU, cV, cW, ax, ay, l, cX, J int64
	var az, cY, cZ, K, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db int64
	var dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, n, do, L, aA int64
	var dp, dq, N, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD int64
	var dE, dF, dG, dH, dI, aB, aC, aD, aE, aF, v, aG, aH, dJ, dK, dL int64
	var dM, dN, dO, dP, aI, dQ, dR, dS, dT, dU, dV, dW, dX, dY, aJ, aK int64
	var dZ, d0, aL, aM, aN, aO, aP, d1, d2, d3, aQ int64
	var d4, d5, d6, d7, d8, aR, d9, ea, eb, ec, ed, e, aS, aT, aU, ee float64
	var aV, ef, aW, eg, O, aX, eh, aY, ei, P, h, ej, aZ float64
	a0 = m.G0
	b = a0 - 3216
	m.G0 = b
	if 33030144 <= uint32(b+1136) {
		goto i
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(a1-(b+1136)) < 131073 {
		goto i
	}
	Fn390(m, b+1136)
	a = m.M
	a2 = m.ExcPending
	if a2 != 0 {
		goto a
	}
i:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c
	ca = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cb
	Fn1867(m, b+3200, b+800, 82576, 1118136)
	a = m.M
	a3 = m.ExcPending
	if a3 != 0 {
		goto a
	}
	cc = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	if cc != 1 {
		goto d
	}
	d4 = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	if base.F64_ne(d4, float64(0)) != 0 {
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if a4 == 0 {
		goto s
	}
	ao = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = ao
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ap
	cd = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ap
	Fn529(m, b+3200, b+784, 82576, b+768, 1118208, 1)
	a = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	cf = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = cg
	Fn1867(m, b+3200, b+752, 67200, 1118280)
	a = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = ch
	d5 = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = d5
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	f = g + l1
	ci = int64(*(*uint8)(unsafe.Add(a, uint32(f)+560)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ci
	d6 = *(*float64)(unsafe.Add(a, uint32(f)+552))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = d6
	cj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ck
	Fn1867(m, b+1088, b+736, 67200, 1118352)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	cl = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cm
	Fn1867(m, b+3200, b+720, 80928, 1118424)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	d7 = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	Fn1867(m, b+3200, b+704, 71168, 1118496)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	cq = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	d8 = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	Fn1867(m, b+1072, b+688, 71272, 1118568)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cw
	Fn1867(m, b+3200, b+672, 71256, 1118640)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = aq
	aR = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = aR
	cx = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cy
	Fn1867(m, b+1024, b+656, 71592, 1118712)
	a = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = cA
	d9 = *(*float64)(unsafe.Add(a, uint32(b)+1024))
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	Fn1867(m, b+3200, b+640, 84528, 1118784)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = cD
	ea = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	cE = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	Fn1867(m, b+1008, b+624, 71536, 1118856)
	a = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	eb = *(*float64)(unsafe.Add(a, uint32(b)+1008))
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1016))
	Q = b + 992
	bf = 16
	R = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[3]))))
	w = R * 12
	q = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[4])))
	bg = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[5])))
	if uint32(bg) <= uint32(q) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[4]))) = q + S
	bh = *(*int32)(unsafe.Add(a, _consts[6]))
	bi = 7
	*(*uint8)(unsafe.Add(a, uint32(bh+int32(uint32(q)>>4)))) = uint8(bi)
	r = q
u:
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(Q))) = base.F64_convert_i32_u(r)
	bk = 0
	bl = *(*int32)(unsafe.Add(a, _consts[1]))
	s = bl + r
	*(*uint16)(unsafe.Add(a, uint32(s)+2)) = uint16(bf)
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(bk)
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = 65536
	T = r + 16
	U = 2147483647
	if uint32(T) < uint32(U) {
		goto v
	}
	V = U
w:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = V
	ec = *(*float64)(unsafe.Add(a, uint32(b)+992))
	d = g + base.I32_trunc_sat_f64_u(ec)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4679635837023944704
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4679651230186733568
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = d7
	bm = 50115
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(bm)
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = d8
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(cp)
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(cs)
	ed = *(*float64)(unsafe.Add(a, uint32(b)+1056))
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = ed
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*uint8)(unsafe.Add(a, uint32(d)+23)) = uint8(cE)
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(cG)
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(aq)
	*(*uint8)(unsafe.Add(a, uint32(d)+22)) = uint8(cB)
	*(*uint8)(unsafe.Add(a, uint32(d)+88)) = uint8(cF)
	*(*float64)(unsafe.Add(a, uint32(d)+64)) = aR
	*(*float64)(unsafe.Add(a, uint32(d)+72)) = d9
	*(*float64)(unsafe.Add(a, uint32(d)+80)) = ea
	*(*float64)(unsafe.Add(a, uint32(d)+96)) = eb
	bn = 9
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(bn)
	W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[17])))
	if W != 0 {
		goto x
	}
	bo = 0
	bp = m.G0
	i = bp - 32
	m.G0 = i
	bq = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[18])))
	x = Fn1828(m, o, o)
	a = m.M
	X = o << 3
	if X == bo {
		goto y
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	br = *(*int32)(unsafe.Add(a, uint32(y+x)+4))
	base.MemoryCopy(m, y+br, y+84560, X)
y:
	if o < 1 {
		goto z
	}
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[1]))
	z = 84560
	A = bs
	B = bt
A:
	ar = *(*int64)(unsafe.Add(a, uint32(B+z)))
	if ar&-8796093022208 != -1618481116086272 {
		Y = B
		goto B
	}
	bu = Fn1837(m, base.I32_wrap_i64(ar))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(i)+16)) = base.F64_convert_i32_u(bu)
	as = 72
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = as
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = as
	cH = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(i))) = cH
	Fn1834(m, x, A, i)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = bv
B:
	Z = A + 1
	if o != Z {
		z = z + 8
		A = Z
		B = Y
		goto A
	}
z:
	m.G0 = i + 32
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = base.F64_convert_i32_u(x)
	at = 72
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = at
	cI = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = cK
	Fn721(m, b+3200, b+608, 1055280, b+592)
	a = m.M
	bw = m.ExcPending
	if bw != 0 {
		goto a
	}
C:
	cL = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cO
	Fn222(m, b+3200, l1, b+576, b+560)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	e = float64(0)
e:
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l4))) = e
	au = int64(*(*uint8)(unsafe.Add(a, uint32(f)+560)))
	aS = *(*float64)(unsafe.Add(a, uint32(f)+552))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = au
	if au != 72 {
		goto D
	}
	by = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(aS))))
	aU = base.F64_convert_i32_u(by)
E:
	if base.F64_lt(e, aU) != 0 {
		goto j
	}
F:
	aZ = *(*float64)(unsafe.Add(a, uint32(f)+552))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = aZ
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f)+560)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = base.I64_extend_i32_u(I)
	if I == 72 {
		goto G
	}
	if I == 0 {
		goto H
	}
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aJ
	aK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aK
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = d0
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = aK
	Fn529(m, b+3200, b+448, 304, b+432, 1119000, 1)
	a = m.M
	b6 = m.ExcPending
	if b6 != 0 {
		goto a
	}
d:
	b9 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if b9 == 0 {
		goto I
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d3
J:
	m.G0 = b + 3216
	return
a:
	return
s:
	Fn1758(m, 42, 67216)
	a = m.M
	b5 = m.ExcPending
	if b5 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bj = Fn1760(m, S, 7)
	a = m.M
	r = bj
	goto u
v:
	V = T
	goto w
x:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(W)
	goto C
j:
	bC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bC != 72 {
		goto K
	}
	ee = *(*float64)(unsafe.Add(a, uint32(l3)))
	bD = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(ee))+12))
	if bD == 0 {
		goto L
	}
	cV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cW
	Fn1867(m, b+3200, b+320, 68168, 1118928)
	a = m.M
	bE = m.ExcPending
	if bE != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ax
	aV = *(*float64)(unsafe.Add(a, uint32(f)+552))
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = aV
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f)+560)))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = base.I64_extend_i32_u(C)
	if C != 72 {
		goto M
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto k
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto k
	}
	j = base.I32_trunc_sat_f64_u(e)
N:
	if 2147483646 < uint32(j) {
		goto l
	}
	if base.F64_ne(e, base.F64_convert_i32_u(j)) != 0 {
		goto l
	}
	ac = base.I32_trunc_sat_f64_u(aV)
	D = g + ac
	bF = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(bF) <= uint32(j) {
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(bG) <= uint32(j) {
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(D)+4))
	l = *(*int64)(unsafe.Add(a, uint32(g+bH+j<<3)))
	if l == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(l) {
		goto O
	}
	K = 1
	O = base.F64_reinterpret_i64(l)
m:
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = O
f:
	di = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dl = *(*int64)(unsafe.Add(a, uint32(l3)))
	dm = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+1032))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dk
	Fn1159(m, b+3200, b+192, b+176, b+160)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	e = base.F64_add(e, float64(1))
	goto e
P:
	cR = *(*int64)(unsafe.Add(a, uint32(b)+3192))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+3184))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cU
	bA = Fn1862(m, b+528, b+512)
	a = m.M
	bB = m.ExcPending
	if bB != 0 {
		goto a
	}
	if bA != -1 {
		goto F
	}
	goto j
D:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = cQ
	Fn1167(m, b+3200, b+544)
	a = m.M
	bz = m.ExcPending
	if bz != 0 {
		goto a
	}
	aT = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	av = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*float64)(unsafe.Add(a, uint32(b)+3184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+3208)) = av
	*(*float64)(unsafe.Add(a, uint32(b)+3200)) = aT
	aw = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3192)) = aw
	if av != aw {
		goto P
	}
	aU = aT
	goto E
K:
	dM = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = dN
	Fn1867(m, b+3200, b+416, 68168, 1262424)
	a = m.M
	b2 = m.ExcPending
	if b2 != 0 {
		goto a
	}
	dO = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dP
	ej = *(*float64)(unsafe.Add(a, uint32(f)+552))
	*(*float64)(unsafe.Add(a, uint32(b)+976)) = ej
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(f)+560)))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aI
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+976))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dS
	Fn1160(m, b+960, b+400, b+384)
	a = m.M
	b3 = m.ExcPending
	if b3 != 0 {
		goto a
	}
	dT = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+1000))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dW = *(*int64)(unsafe.Add(a, uint32(l3)))
	dX = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dY
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dW
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dV
	Fn1159(m, b+3200, b+368, b+352, b+336)
	a = m.M
	b4 = m.ExcPending
	if b4 != 0 {
		goto a
	}
	e = base.F64_add(e, float64(1))
	goto e
L:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f)+560)))
	aX = *(*float64)(unsafe.Add(a, uint32(f)+552))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = base.I64_extend_i32_u(E)
	if E != 72 {
		goto Q
	}
	if base.F64_gt(e, float64(-1)) == 0 {
		goto n
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto n
	}
	k = base.I32_trunc_sat_f64_u(e)
R:
	if 2147483646 < uint32(k) {
		goto o
	}
	if base.F64_ne(e, base.F64_convert_i32_u(k)) != 0 {
		goto o
	}
	af = base.I32_trunc_sat_f64_u(aX)
	F = g + af
	bN = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(bN) <= uint32(k) {
		goto c
	}
	bO = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(bO) <= uint32(k) {
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(F)+4))
	n = *(*int64)(unsafe.Add(a, uint32(g+bP+k<<3)))
	if n == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(n) {
		goto S
	}
	N = 1
	P = base.F64_reinterpret_i64(n)
p:
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = P
g:
	ah = 72
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(aa<<1)+uint32(_consts[3]))))
	G = aa * 12
	t = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[4])))
	bU = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[5])))
	if uint32(bU) <= uint32(t) {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[4]))) = t + ai
	bV = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(bV+int32(uint32(t)>>4)))) = uint8(ah)
	p = t
U:
	u = g + p
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = p + 16
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1064))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dI
	aj = b + 32
	h = *(*float64)(unsafe.Add(a, uint32(aj)))
	aB = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	aC = aB + -1
	if 3 < uint64(aC) {
		goto h
	}
	switch base.I32_wrap_i64(aC) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto V
	}
	aD = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(aD) {
		goto W
	}
	aE = aD
X:
	v = aE
q:
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[1]))
	an = b0 + p
	*(*int32)(unsafe.Add(a, uint32(an))) = 1
	if v == 0 {
		goto Y
	}
	aG = v
Z:
	*(*int64)(unsafe.Add(a, uint32(an+bZ)+16)) = aG
	*(*int32)(unsafe.Add(a, uint32(u))) = 1
	aH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aH
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(p)
	dJ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	dK = *(*int64)(unsafe.Add(a, uint32(l3)))
	dL = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b))) = dL
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dJ
	Fn804(m, b+3200, b+16, b)
	a = m.M
	b1 = m.ExcPending
	if b1 != 0 {
		goto a
	}
	e = base.F64_add(e, float64(1))
	goto e
M:
	if C&127 != 67 {
		goto aa
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c9
	Fn584(m, b+3200, b+272, b+256)
	a = m.M
	bK = m.ExcPending
	if bK != 0 {
		goto a
	}
	da = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = da
	db = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = db
	goto f
k:
	if base.F64_gt(e, float64(0)) != 0 {
		goto ab
	}
	ab = 0
ac:
	j = ab
	goto N
ab:
	ab = -1
	goto ac
l:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c3
	Fn1160(m, b+3200, b+240, b+224)
	a = m.M
	bJ = m.ExcPending
	if bJ != 0 {
		goto a
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = c5
	goto f
b:
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_u(ac)
	az = 72
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = az
	cY = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cY
	Fn1040(m, b+3200, b+208, j)
	a = m.M
	bI = m.ExcPending
	if bI != 0 {
		goto a
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	eg = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	K = cZ
	O = eg
	goto m
O:
	if l&4398046511104 == 0 {
		goto ad
	}
	ad = b + 3200
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ad))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
	cX = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	ef = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	J = cX
	aW = ef
ae:
	if base.I32_wrap_i64(J) != 0 {
		K = J
		O = aW
		goto m
	}
	goto b
ad:
	J = int64(uint64(l)>>43) & 255
	aW = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto ae
aa:
	dc = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = df
	Fn1160(m, b+3200, b+304, b+288)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	dg = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dh
	goto f
Q:
	if E&127 != 67 {
		goto af
	}
	dv = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dy
	Fn584(m, b+3200, b+112, b+96)
	a = m.M
	bS = m.ExcPending
	if bS != 0 {
		goto a
	}
	dz = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dA
	goto g
n:
	if base.F64_gt(e, float64(0)) != 0 {
		goto ag
	}
	ae = 0
ah:
	k = ae
	goto R
ag:
	ae = -1
	goto ah
o:
	dr = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = du
	Fn1160(m, b+1056, b+80, b+64)
	a = m.M
	bR = m.ExcPending
	if bR != 0 {
		goto a
	}
	goto g
c:
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(af)
	aA = 72
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aA
	dp = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dp
	Fn1040(m, b+3200, b+48, k)
	a = m.M
	bQ = m.ExcPending
	if bQ != 0 {
		goto a
	}
	dq = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	ei = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	N = dq
	P = ei
	goto p
S:
	if n&4398046511104 == 0 {
		goto ai
	}
	ag = b + 3200
	*(*int64)(unsafe.Add(a, uint32(ag)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(ag))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
	do = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	eh = *(*float64)(unsafe.Add(a, uint32(b)+3200))
	L = do
	aY = eh
aj:
	if base.I32_wrap_i64(L) != 0 {
		N = L
		P = aY
		goto p
	}
	goto c
ai:
	L = int64(uint64(n)>>43) & 255
	aY = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto aj
af:
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dE
	Fn1160(m, b+3200, b+144, b+128)
	a = m.M
	bT = m.ExcPending
	if bT != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+3208))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+3200))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dG
	goto g
T:
	bW = Fn1760(m, ai, ah)
	a = m.M
	p = bW
	goto U
h:
	v = aB<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto q
V:
	if base.F64_ge(h, float64(0)) == 0 {
		goto ak
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto h
	}
ak:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto r
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto r
	}
	am = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
al:
	v = base.I64_extend_i32_u(am) | -2212217395085312
	goto q
W:
	aE = 9221120237041090560
	goto X
r:
	bX = 0
	ak = Fn1738(m, bX, 4)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, _consts[1]))
	H = ak + bY
	aF = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(H))) = base.F64_lt(h, float64(0))
	if uint64(aF) < 4294967296 {
		goto am
	}
	al = 2
an:
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = al
	am = ak
	goto al
am:
	al = 1
	goto an
Y:
	aG = -2243003720663040
	goto Z
H:
	Fn1758(m, 42, 67216)
	a = m.M
	b8 = m.ExcPending
	if b8 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aZ))
	aL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aL
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aM
	aN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aN
	aO = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aO
	aP = 2
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aO
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aP
	d1 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d1
	Fn610(m, b+3200, b+496, b+480, b+464)
	a = m.M
	b7 = m.ExcPending
	if b7 != 0 {
		goto a
	}
	goto d
I:
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint32(l0))) = aQ
	goto J
}
func Fn448(m *base.Module) {
	a := m.M
	var gw, b, bs, bt, aI, T, gx, gy, gz, gA, e, gB, bu, gC, bv, gD int32
	var bw, gE, bx, by, aJ, U, gF, gG, gH, gI, V, gJ, gK, W, bz, bA int32
	var bB, gL, f, F, gM, gN, v, gO, O, aK, bC, aL, gP, gQ, gR, aM int32
	var aN, aO, gS, gT, bD, bE, gU, bF, d, bG, gV, bH, bI, bJ, gW, bK int32
	var bL, bM, gX, bN, bO, bP, gY, bQ, bR, bS, gZ, bT, bU, bV, g0, bW int32
	var bX, bY, g1, bZ, b0, b1, g2, b2, b3, b4, g3, b5, b6, b7, g4, b8 int32
	var b9, g5, ca, cb, aP, X, g6, g7, g8, g9, Y, ha, hb, Z, cc, cd int32
	var ce, c, hc, hd, he, hf, w, hg, P, aQ, cf, aR, hh, hi, hj, aS int32
	var aT, aU, hk, hl, cg, ch, hm, hn, ho, hp, x, hq, Q, R, ci, aV int32
	var hr, hs, ht, aW, aX, aY, hu, hv, cj, ck, aa, B, hw, g, cl, aZ int32
	var hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, cm, hK, cn int32
	var co, hL, hM, hN, hO, hP, cp, cq, a0, ab, hQ, hR, hS, hT, G, hU int32
	var cr, hV, cs, hW, ct, hX, cu, hY, cv, cw, hZ, cx, cy, a1, ac, h0 int32
	var h1, h2, h3, ad, h4, h5, ae, cz, cA, cB, C, h6, cC, h7, h8, y int32
	var h9, S, a2, cD, a3, ia, ib, ic, a4, a5, a6, id, ie, cE, cF, ig int32
	var ih, ii, ij, ik, il, cG, cH, im, cI, in, io, ip, iq, cJ, cK, a7 int32
	var af, ir, is, it, iu, z, cL, iv, ag, iw, cM, cN, a8, ah, ix, iy int32
	var iz, iA, H, cO, iB, ai, cP, iC, cQ, iD, a9, cR, cS, iE, iF, cT int32
	var cU, iG, cV, iH, ba, cW, cX, iI, cY, iJ, cZ, c0, bb, aj, iK, iL int32
	var iM, iN, I, c1, iO, ak, c2, iP, c3, iQ, bc, c4, c5, iR, iS, c6 int32
	var c7, iT, c8, iU, bd, c9, da, iV, db, iW, dc, dd, be, al, iX, iY int32
	var iZ, i0, J, de, i1, am, df, i2, dg, i3, bf, dh, di, i4, i5, dj int32
	var dk, i6, dl, i7, bg, dm, dn, i8, do, dp, dq, dr, bh, an, i9, ja int32
	var jb, jc, K, ds, jd, ao, dt, je, du, jf, bi, dv, dw, jg, jh, dx int32
	var dy, ji, dz, jj, bj, dA, dB, jk, dC, jl, jm, jn, jo, jp, jq, dD int32
	var dE, dF, bk, ap, jr, js, jt, D, aq, dG, ju, dH, jv, bl, dI, dJ int32
	var jw, jx, dK, dL, jy, dM, jz, bm, dN, dO, jA, dP, dQ, jB, dR, jC int32
	var bn, dS, dT, jD, dU, jE, dV, dW, dX, bo, ar, jF, jG, jH, L, as int32
	var dY, jI, dZ, jJ, bp, d0, d1, jK, jL, d2, d3, jM, d4, jN, bq, d5 int32
	var d6, jO, d7, jP int32
	var jQ, d8, d9, ea, eb, ec, jR, ed, jS, jT, jU, jV, h, i, j, k float64
	var l, n, o, p, q, r, s, t, u float64
	var at, ee, ef, jW, eg, jX, jY, jZ, j0, j1, eh, ei, j2, ej, j3, j4 int64
	var j5, j6, j7, ek, el, j8, em, E, en, eo, ep, j9, ka, br, kb, kc int64
	var kd, ke, kf, kg, kh, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks int64
	var eq, er, es, kt, et, ku, kv, kw, kx, ky, kz, kA, kB, kC, N, eu int64
	var ev, ew, ex, ey, kD, kE, kF, kG, ez, eA, eB, kH, kI, kJ, eC, eD int64
	var eE, eF, kK, kL, eG, eH, eI, eJ, eK, au, eL, eM, eN, eO, eP, eQ int64
	var eR, eS, av, eT, eU, kM, kN, kO, eV, eW, eX, eY, eZ, aw, e0, e1 int64
	var e2, e3, e4, e5, e6, e7, ax, e8, e9, kP, kQ, kR, fa, fb, fc, fd int64
	var fe, ay, ff, fg, fh, fi, fj, fk, fl, fm, az, fn, fo, kS, kT, kU int64
	var fp, fq, fr, fs, ft, aA, fu, fv, fw, fx, fy, fz, fA, fB, aB, fC int64
	var aC, kV, fD, fE, fF, fG, kW, kX, kY, A, fH, fI, fJ, fK, fL, kZ int64
	var fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, aD, fW, fX, fY, fZ, f0 int64
	var f1, f2, f3, aE, f4, f5, f6, f7, f8, f9, ga, gb, aF, gc, gd, k0 int64
	var k1, k2, ge, gf, gg, gh, gi, gj, gk, aG, gl, gm, gn, gp, gq, gr int64
	var gs, gt, aH, gu, gv, k3, k4, k5 int64
	_, _, _, _, _, _, _, _, _ = hn, hG, hH, ii, ij, jm, jn, jp, jq
	gw = m.G0
	b = gw - 1376
	m.G0 = b
	bs = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(bs<<1)+uint32(_consts[3]))))
	aI = bs * 12
	T = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[4])))
	gx = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[5])))
	if uint32(gx) <= uint32(T) {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[4]))) = T + bt
	gy = *(*int32)(unsafe.Add(a, _consts[6]))
	gz = 37
	*(*uint8)(unsafe.Add(a, uint32(gy+int32(uint32(T)>>4)))) = uint8(gz)
	e = T
R:
	gB = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(gB+e))) = 0
	bu = 0
	gC = *(*int32)(unsafe.Add(a, _consts[1]))
	bv = gC + e + bu
	*(*int64)(unsafe.Add(a, uint32(bv)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(bv)+16)) = uint8(bu)
	gD = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(gD+e)+4)) = 1
	bw = b + 1360
	gE = 4
	bx = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	by = int32(*(*uint16)(unsafe.Add(a, uint32(bx<<1)+uint32(_consts[3]))))
	aJ = bx * 12
	U = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[4])))
	gF = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[5])))
	if uint32(gF) <= uint32(U) {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[4]))) = U + by
	gG = *(*int32)(unsafe.Add(a, _consts[6]))
	gH = 7
	*(*uint8)(unsafe.Add(a, uint32(gG+int32(uint32(U)>>4)))) = uint8(gH)
	V = U
T:
	*(*int64)(unsafe.Add(a, uint32(bw)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(bw))) = base.F64_convert_i32_u(V)
	gJ = 0
	gK = *(*int32)(unsafe.Add(a, _consts[1]))
	W = gK + V
	*(*uint16)(unsafe.Add(a, uint32(W)+2)) = uint16(gE)
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(gJ)
	*(*int64)(unsafe.Add(a, uint32(W)+4)) = 65536
	bz = V + 16
	bA = 2147483647
	if uint32(bz) < uint32(bA) {
		goto U
	}
	bB = bA
V:
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bB
	gL = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	jQ = *(*float64)(unsafe.Add(a, uint32(b)+1360))
	F = f + base.I32_trunc_sat_f64_u(jQ)
	at = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(F)+32)) = at
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = at
	*(*int64)(unsafe.Add(a, uint32(F)+40)) = at
	*(*int64)(unsafe.Add(a, uint32(F)+48)) = at
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 33686018
	gM = 4
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(gM)
	gN = m.G0
	v = gN - 32
	m.G0 = v
	gO = *(*int32)(unsafe.Add(a, _consts[1]))
	O = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[20])))
	aK = Fn1828(m, O, O)
	a = m.M
	bC = O << 3
	if bC == gL {
		goto W
	}
	aL = *(*int32)(unsafe.Add(a, _consts[1]))
	gP = *(*int32)(unsafe.Add(a, uint32(aL+aK)+4))
	base.MemoryCopy(m, aL+gP, aL+63664, bC)
W:
	if O < 1 {
		goto X
	}
	gQ = 0
	gR = *(*int32)(unsafe.Add(a, _consts[1]))
	aM = 63664
	aN = gQ
	aO = gR
Y:
	ee = *(*int64)(unsafe.Add(a, uint32(aO+aM)))
	if ee&-8796093022208 != -1618481116086272 {
		bD = aO
		goto Z
	}
	gS = Fn1837(m, base.I32_wrap_i64(ee))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(v)+16)) = base.F64_convert_i32_u(gS)
	ef = 72
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = ef
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = ef
	jW = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(v))) = jW
	Fn1834(m, aK, aN, v)
	a = m.M
	gT = *(*int32)(unsafe.Add(a, _consts[1]))
	bD = gT
Z:
	bE = aN + 1
	if O != bE {
		aM = aM + 8
		aN = bE
		aO = bD
		goto Y
	}
X:
	m.G0 = v + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(aK)
	eg = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = eg
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = eg
	jX = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = jX
	jY = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = jZ
	Fn721(m, b+1344, b+784, 1049648, b+768)
	a = m.M
	gU = m.ExcPending
	if gU != 0 {
		goto a
	}
	bF = 0
	j0 = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, _consts[21])) = j0
	j1 = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, _consts[22])) = j1
	d = *(*int32)(unsafe.Add(a, _consts[23]))
	bG = Fn1738(m, bF, 6)
	a = m.M
	gV = *(*int32)(unsafe.Add(a, _consts[1]))
	bH = bG + gV
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(bH))) = d + 23
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 6
	d8 = base.F64_convert_i32_u(bG)
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = d8
	bI = 0
	bJ = Fn1738(m, bI, 6)
	a = m.M
	gW = *(*int32)(unsafe.Add(a, _consts[1]))
	bK = bJ + gW
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(bK))) = d + 28
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 6
	d9 = base.F64_convert_i32_u(bJ)
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = d9
	bL = 0
	bM = Fn1738(m, bL, 6)
	a = m.M
	gX = *(*int32)(unsafe.Add(a, _consts[1]))
	bN = bM + gX
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(bN))) = d + 29
	bO = 0
	bP = Fn1738(m, bO, 6)
	a = m.M
	gY = *(*int32)(unsafe.Add(a, _consts[1]))
	bQ = bP + gY
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(bQ))) = d + 30
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 6
	ea = base.F64_convert_i32_u(bP)
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = ea
	bR = 0
	bS = Fn1738(m, bR, 6)
	a = m.M
	gZ = *(*int32)(unsafe.Add(a, _consts[1]))
	bT = bS + gZ
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(bT))) = d + 31
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 6
	eb = base.F64_convert_i32_u(bS)
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = eb
	bU = 0
	bV = Fn1738(m, bU, 6)
	a = m.M
	g0 = *(*int32)(unsafe.Add(a, _consts[1]))
	bW = bV + g0
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = bU
	*(*int32)(unsafe.Add(a, uint32(bW))) = d + 32
	bX = 0
	bY = Fn1738(m, bX, 6)
	a = m.M
	g1 = *(*int32)(unsafe.Add(a, _consts[1]))
	bZ = bY + g1
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(bZ))) = d + 33
	b0 = 0
	b1 = Fn1738(m, b0, 6)
	a = m.M
	g2 = *(*int32)(unsafe.Add(a, _consts[1]))
	b2 = b1 + g2
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(b2))) = d + 34
	b3 = 0
	b4 = Fn1738(m, b3, 6)
	a = m.M
	g3 = *(*int32)(unsafe.Add(a, _consts[1]))
	b5 = b4 + g3
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(b5))) = d + 36
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 6
	ec = base.F64_convert_i32_u(b4)
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = ec
	b6 = 0
	b7 = Fn1738(m, b6, 6)
	a = m.M
	g4 = *(*int32)(unsafe.Add(a, _consts[1]))
	b8 = b7 + g4
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(b8))) = d + 37
	b9 = b + 1280
	g5 = 16
	ca = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(ca<<1)+uint32(_consts[3]))))
	aP = ca * 12
	X = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[4])))
	g6 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[5])))
	if uint32(g6) <= uint32(X) {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[4]))) = X + cb
	g7 = *(*int32)(unsafe.Add(a, _consts[6]))
	g8 = 7
	*(*uint8)(unsafe.Add(a, uint32(g7+int32(uint32(X)>>4)))) = uint8(g8)
	Y = X
ab:
	*(*int64)(unsafe.Add(a, uint32(b9)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(b9))) = base.F64_convert_i32_u(Y)
	ha = 0
	hb = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = hb + Y
	*(*uint16)(unsafe.Add(a, uint32(Z)+2)) = uint16(g5)
	*(*uint16)(unsafe.Add(a, uint32(Z))) = uint16(ha)
	*(*int64)(unsafe.Add(a, uint32(Z)+4)) = 65536
	cc = Y + 16
	cd = 2147483647
	if uint32(cc) < uint32(cd) {
		goto ac
	}
	ce = cd
ad:
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = ce
	jR = *(*float64)(unsafe.Add(a, uint32(b)+1280))
	c = f + base.I32_trunc_sat_f64_u(jR)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d9
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = d8
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = base.F64_convert_i32_u(bM)
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = ea
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = eb
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = base.F64_convert_i32_u(bV)
	*(*float64)(unsafe.Add(a, uint32(c)+72)) = base.F64_convert_i32_u(bY)
	*(*float64)(unsafe.Add(a, uint32(c)+80)) = base.F64_convert_i32_u(b1)
	*(*float64)(unsafe.Add(a, uint32(c)+96)) = ec
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 434041037028460038
	*(*float64)(unsafe.Add(a, uint32(c)+104)) = base.F64_convert_i32_u(b7)
	hc = 1542
	*(*uint16)(unsafe.Add(a, uint32(c)+88)) = uint16(hc)
	hd = 10
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(hd)
	he = 0
	hf = m.G0
	w = hf - 32
	m.G0 = w
	hg = *(*int32)(unsafe.Add(a, _consts[1]))
	P = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[24])))
	aQ = Fn1828(m, P, P)
	a = m.M
	cf = P << 3
	if cf == he {
		goto ae
	}
	aR = *(*int32)(unsafe.Add(a, _consts[1]))
	hh = *(*int32)(unsafe.Add(a, uint32(aR+aQ)+4))
	base.MemoryCopy(m, aR+hh, aR+64256, cf)
ae:
	if P < 1 {
		goto af
	}
	hi = 0
	hj = *(*int32)(unsafe.Add(a, _consts[1]))
	aS = 64256
	aT = hi
	aU = hj
ag:
	eh = *(*int64)(unsafe.Add(a, uint32(aU+aS)))
	if eh&-8796093022208 != -1618481116086272 {
		cg = aU
		goto ah
	}
	hk = Fn1837(m, base.I32_wrap_i64(eh))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(w)+16)) = base.F64_convert_i32_u(hk)
	ei = 72
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = ei
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = ei
	j2 = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(w))) = j2
	Fn1834(m, aQ, aT, w)
	a = m.M
	hl = *(*int32)(unsafe.Add(a, _consts[1]))
	cg = hl
ah:
	ch = aT + 1
	if P != ch {
		aS = aS + 8
		aT = ch
		aU = cg
		goto ag
	}
af:
	m.G0 = w + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(aQ)
	ej = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ej
	j3 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = j4
	j5 = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = j5
	Fn721(m, b+1232, b+752, 1049648, b+736)
	a = m.M
	hm = m.ExcPending
	if hm != 0 {
		goto a
	}
	hn = 8
	*(*int64)(unsafe.Add(a, _consts[25])) = 6
	ho = 0
	*(*int64)(unsafe.Add(a, _consts[26])) = 4679298286954217472
	j6 = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, _consts[27])) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, _consts[28])) = j7
	hp = m.G0
	x = hp - 32
	m.G0 = x
	hq = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[29])))
	R = Fn1828(m, Q, Q)
	a = m.M
	ci = Q << 3
	if ci == ho {
		goto ai
	}
	aV = *(*int32)(unsafe.Add(a, _consts[1]))
	hr = *(*int32)(unsafe.Add(a, uint32(aV+R)+4))
	base.MemoryCopy(m, aV+hr, aV+64432, ci)
ai:
	if Q < 1 {
		goto aj
	}
	hs = 0
	ht = *(*int32)(unsafe.Add(a, _consts[1]))
	aW = 64432
	aX = hs
	aY = ht
ak:
	ek = *(*int64)(unsafe.Add(a, uint32(aY+aW)))
	if ek&-8796093022208 != -1618481116086272 {
		cj = aY
		goto al
	}
	hu = Fn1837(m, base.I32_wrap_i64(ek))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(x)+16)) = base.F64_convert_i32_u(hu)
	el = 72
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = el
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = el
	j8 = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(x))) = j8
	Fn1834(m, R, aX, x)
	a = m.M
	hv = *(*int32)(unsafe.Add(a, _consts[1]))
	cj = hv
al:
	ck = aX + 1
	if Q != ck {
		aW = aW + 8
		aX = ck
		aY = cj
		goto ak
	}
aj:
	m.G0 = x + 32
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 72
	ed = base.F64_convert_i32_u(R)
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = ed
	aa = f + e
	B = 0
am:
	hw = *(*int32)(unsafe.Add(a, uint32(f+R)))
	if hw <= B {
		goto an
	}
	g = b + 1232
	cl = *(*int32)(unsafe.Add(a, _consts[1]))
	aZ = cl + R
	hx = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if uint32(hx) <= uint32(B) {
		goto ao
	}
	hy = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	if uint32(B) < uint32(hy) {
		goto ap
	}
ao:
	em = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = em
	*(*int64)(unsafe.Add(a, uint32(g))) = em
b:
	eo = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	if base.I32_wrap_i64(eo) != 0 {
		br = eo
		goto aq
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = ed
	ep = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ep
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = j9
	Fn1040(m, b+1232, b+144, B)
	a = m.M
	hA = m.ExcPending
	if hA != 0 {
		goto a
	}
	ka = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	br = ka
aq:
	jS = *(*float64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, _consts[30])) = br
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = jS
	kb = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, _consts[31])) = kb
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = br
	hB = Fn665(m)
	a = m.M
	hC = m.ExcPending
	if hC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(hB)
	hD = *(*int32)(unsafe.Add(a, _consts[30]))
	if hD != 1 {
		goto ar
	}
	kc = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = kd
	ke = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ke
	kf = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = kf
	Fn789(m, b+1312, b+96, b+80)
	a = m.M
	hE = m.ExcPending
	if hE != 0 {
		goto a
	}
as:
	hG = 0
	km = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, _consts[32])) = km
	hH = 8
	kn = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, _consts[33])) = kn
	jT = *(*float64)(unsafe.Add(a, _consts[32]))
	*(*float64)(unsafe.Add(a, uint32(aa)+8)) = jT
	ko = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*uint8)(unsafe.Add(a, uint32(aa)+16)) = uint8(ko)
	hI = *(*int32)(unsafe.Add(a, _consts[33]))
	if uint32(hI) < 3 {
		goto c
	}
	hJ = 0
	cm = *(*int32)(unsafe.Add(a, _consts[34]))
	if cm == hJ {
		goto c
	}
	if uint32(e) < uint32(cm) {
		goto at
	}
	hK = *(*int32)(unsafe.Add(a, _consts[35]))
	cn = int32(uint32(e) >> 5)
	co = hK + cn&134217472 + cn&224
	kp = *(*int64)(unsafe.Add(a, uint32(co)))
	kq = *(*int64)(unsafe.Add(a, uint32(co)+16))
	if kp&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&(kq^-1) == 0 {
		goto c
	}
at:
	hL = *(*int32)(unsafe.Add(a, _consts[36]))
	hM = 1
	*(*uint8)(unsafe.Add(a, uint32(hL+int32(uint32(e)>>9)))) = uint8(hM)
c:
	hN = Fn665(m)
	a = m.M
	hO = m.ExcPending
	if hO != 0 {
		goto a
	}
	kr = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = kr
	ks = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = ks
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(hN)
	jU = *(*float64)(unsafe.Add(a, uint32(aa)+8))
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+16)))
	cp = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(cp<<1)+uint32(_consts[3]))))
	a0 = cp * 12
	ab = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[4])))
	hQ = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[5])))
	if uint32(hQ) <= uint32(ab) {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[4]))) = ab + cq
	hR = *(*int32)(unsafe.Add(a, _consts[6]))
	hS = 37
	*(*uint8)(unsafe.Add(a, uint32(hR+int32(uint32(ab)>>4)))) = uint8(hS)
	G = ab
av:
	hU = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(hU+G))) = e
	cr = 0
	hV = *(*int32)(unsafe.Add(a, _consts[1]))
	cs = hV + G + cr
	*(*int64)(unsafe.Add(a, uint32(cs)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(cs)+16)) = uint8(cr)
	hW = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(hW+G)+4)) = 1
	ct = f + G
	*(*uint8)(unsafe.Add(a, uint32(ct)+16)) = uint8(hP)
	*(*float64)(unsafe.Add(a, uint32(ct)+8)) = jU
	hX = 0
	cu = Fn1738(m, hX, 6)
	a = m.M
	hY = *(*int32)(unsafe.Add(a, _consts[1]))
	cv = cu + hY
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(cv))) = d + 40
	cw = b + 1296
	hZ = 4
	cx = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(cx<<1)+uint32(_consts[3]))))
	a1 = cx * 12
	ac = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[4])))
	h0 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[5])))
	if uint32(h0) <= uint32(ac) {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[4]))) = ac + cy
	h1 = *(*int32)(unsafe.Add(a, _consts[6]))
	h2 = 7
	*(*uint8)(unsafe.Add(a, uint32(h1+int32(uint32(ac)>>4)))) = uint8(h2)
	ad = ac
ax:
	*(*int64)(unsafe.Add(a, uint32(cw)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(cw))) = base.F64_convert_i32_u(ad)
	h4 = 0
	h5 = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = h5 + ad
	*(*uint16)(unsafe.Add(a, uint32(ae)+2)) = uint16(hZ)
	*(*uint16)(unsafe.Add(a, uint32(ae))) = uint16(h4)
	*(*int64)(unsafe.Add(a, uint32(ae)+4)) = 65536
	cz = ad + 16
	cA = 2147483647
	if uint32(cz) < uint32(cA) {
		goto ay
	}
	cB = cA
az:
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = cB
	jV = *(*float64)(unsafe.Add(a, uint32(b)+1296))
	C = f + base.I32_trunc_sat_f64_u(jV)
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = 33686022
	eq = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(C)+32)) = eq
	*(*float64)(unsafe.Add(a, uint32(C)+24)) = base.F64_convert_i32_u(cu)
	*(*int64)(unsafe.Add(a, uint32(C)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(C)+48)) = eq
	h6 = 4
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(h6)
	cC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[37])))
	if cC != 0 {
		goto aA
	}
	h7 = 0
	h8 = m.G0
	y = h8 - 32
	m.G0 = y
	h9 = *(*int32)(unsafe.Add(a, _consts[1]))
	S = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[38])))
	a2 = Fn1828(m, S, S)
	a = m.M
	cD = S << 3
	if cD == h7 {
		goto aB
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[1]))
	ia = *(*int32)(unsafe.Add(a, uint32(a3+a2)+4))
	base.MemoryCopy(m, a3+ia, a3+64480, cD)
aB:
	if S < 1 {
		goto aC
	}
	ib = 0
	ic = *(*int32)(unsafe.Add(a, _consts[1]))
	a4 = 64480
	a5 = ib
	a6 = ic
aD:
	er = *(*int64)(unsafe.Add(a, uint32(a6+a4)))
	if er&-8796093022208 != -1618481116086272 {
		cE = a6
		goto aE
	}
	id = Fn1837(m, base.I32_wrap_i64(er))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(y)+16)) = base.F64_convert_i32_u(id)
	es = 72
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = es
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = es
	kt = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(y))) = kt
	Fn1834(m, a2, a5, y)
	a = m.M
	ie = *(*int32)(unsafe.Add(a, _consts[1]))
	cE = ie
aE:
	cF = a5 + 1
	if S != cF {
		a4 = a4 + 8
		a5 = cF
		a6 = cE
		goto aD
	}
aC:
	m.G0 = y + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(a2)
	et = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = et
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = et
	ku = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = kw
	Fn721(m, b+1232, b+64, 1050088, b+48)
	a = m.M
	ig = m.ExcPending
	if ig != 0 {
		goto a
	}
aF:
	kx = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b))) = kB
	kC = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = kC
	Fn808(m, b+1232, b+32, b+16, b)
	a = m.M
	ih = m.ExcPending
	if ih != 0 {
		goto a
	}
	B = B + 1
	goto am
Q:
	gA = Fn1760(m, bt, 37)
	a = m.M
	e = gA
	goto R
S:
	gI = Fn1760(m, by, 7)
	a = m.M
	V = gI
	goto T
U:
	bB = bz
	goto V
a:
	return
aa:
	g9 = Fn1760(m, cb, 7)
	a = m.M
	Y = g9
	goto ab
ac:
	ce = cc
	goto ad
an:
	ii = 8
	N = 6
	*(*int64)(unsafe.Add(a, _consts[39])) = N
	ij = 0
	*(*int64)(unsafe.Add(a, _consts[40])) = 4679299936221659136
	*(*int64)(unsafe.Add(a, _consts[41])) = N
	*(*int64)(unsafe.Add(a, _consts[42])) = 4679301585489100800
	*(*int64)(unsafe.Add(a, _consts[43])) = N
	*(*int64)(unsafe.Add(a, _consts[44])) = 4679302135244914688
	*(*int64)(unsafe.Add(a, _consts[45])) = N
	*(*int64)(unsafe.Add(a, _consts[46])) = 4679302685000728576
	eu = 4681892034884141056
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = N
	ev = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = ev
	ew = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ew
	Fn807(m, b+1344, b+720, b+704, 132808088)
	a = m.M
	ik = m.ExcPending
	if ik != 0 {
		goto a
	}
	ex = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = ex
	ey = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ey
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ex
	kD = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = kG
	Fn498(m, b+1232, b+688, b+672, b+656, 0)
	a = m.M
	il = m.ExcPending
	if il != 0 {
		goto a
	}
	cG = 0
	cH = Fn1738(m, cG, 6)
	a = m.M
	im = *(*int32)(unsafe.Add(a, _consts[1]))
	cI = cH + im
	*(*int32)(unsafe.Add(a, uint32(cI)+4)) = cG
	*(*int32)(unsafe.Add(a, uint32(cI))) = d + 48
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(cH)
	ez = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ez
	eA = 4679026707582156800
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = eA
	eB = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = eA
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = eB
	kH = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = kJ
	Fn708(m, b+1232, b+640, b+624, b+608)
	a = m.M
	in = m.ExcPending
	if in != 0 {
		goto a
	}
	eC = 4679307632803053568
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = eC
	eD = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = eD
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = eD
	Fn440(m, b+1232, b+592)
	a = m.M
	io = m.ExcPending
	if io != 0 {
		goto a
	}
	eE = 4679128962163539968
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = eE
	eF = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = eE
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = eF
	Fn441(m, b+1232, b+576)
	a = m.M
	ip = m.ExcPending
	if ip != 0 {
		goto a
	}
	iq = 4
	cJ = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(cJ<<1)+uint32(_consts[3]))))
	a7 = cJ * 12
	af = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[4])))
	ir = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[5])))
	if uint32(ir) <= uint32(af) {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[4]))) = af + cK
	is = *(*int32)(unsafe.Add(a, _consts[6]))
	it = 72
	*(*uint8)(unsafe.Add(a, uint32(is+int32(uint32(af)>>4)))) = uint8(it)
	z = af
aH:
	cL = 0
	iv = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = iv + z
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = cL
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = iq
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = z + 16
	*(*int32)(unsafe.Add(a, uint32(ag))) = cL
	iw = 2
	cM = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(cM<<1)+uint32(_consts[3]))))
	a8 = cM * 12
	ah = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[4])))
	ix = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[5])))
	if uint32(ix) <= uint32(ah) {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[4]))) = ah + cN
	iy = *(*int32)(unsafe.Add(a, _consts[6]))
	iz = 72
	*(*uint8)(unsafe.Add(a, uint32(iy+int32(uint32(ah)>>4)))) = uint8(iz)
	H = ah
aJ:
	cO = 0
	iB = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = iB + H
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = cO
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = iw
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = H + 16
	*(*int32)(unsafe.Add(a, uint32(ai))) = cO
	kK = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = kK
	kL = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = kL
	cP = b + 560
	h = *(*float64)(unsafe.Add(a, uint32(cP)))
	eG = *(*int64)(unsafe.Add(a, uint32(cP)+8))
	eH = eG + -1
	if 3 < uint64(eH) {
		goto d
	}
	switch base.I32_wrap_i64(eH) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto aK
	}
	eI = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(eI) {
		goto aL
	}
	eJ = eI
aM:
	au = eJ
q:
	iE = 0
	iF = *(*int32)(unsafe.Add(a, _consts[1]))
	cT = iF + H
	*(*int32)(unsafe.Add(a, uint32(cT))) = 1
	if au == 0 {
		goto aN
	}
	eL = au
aO:
	*(*int64)(unsafe.Add(a, uint32(cT+iE)+16)) = eL
	eM = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = eM
	eN = 4678991523210067968
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = eM
	cU = b + 544
	i = *(*float64)(unsafe.Add(a, uint32(cU)))
	eO = *(*int64)(unsafe.Add(a, uint32(cU)+8))
	eP = eO + -1
	if 3 < uint64(eP) {
		goto e
	}
	switch base.I32_wrap_i64(eP) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto aP
	}
	eQ = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(eQ) {
		goto aQ
	}
	eR = eQ
aR:
	av = eR
r:
	iI = *(*int32)(unsafe.Add(a, _consts[1]))
	cY = iI + H
	*(*int32)(unsafe.Add(a, uint32(cY))) = 2
	if av == 0 {
		goto aS
	}
	eT = av
aT:
	*(*int64)(unsafe.Add(a, uint32(cY+8)+16)) = eT
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(H)
	eU = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = eU
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = eU
	kM = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = kM
	Fn1834(m, z, 0, b+528)
	a = m.M
	iJ = 2
	cZ = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(cZ<<1)+uint32(_consts[3]))))
	bb = cZ * 12
	aj = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[4])))
	iK = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[5])))
	if uint32(iK) <= uint32(aj) {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[4]))) = aj + c0
	iL = *(*int32)(unsafe.Add(a, _consts[6]))
	iM = 72
	*(*uint8)(unsafe.Add(a, uint32(iL+int32(uint32(aj)>>4)))) = uint8(iM)
	I = aj
aV:
	c1 = 0
	iO = *(*int32)(unsafe.Add(a, _consts[1]))
	ak = iO + I
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = c1
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = iJ
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = I + 16
	*(*int32)(unsafe.Add(a, uint32(ak))) = c1
	kN = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = kN
	kO = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = kO
	c2 = b + 512
	j = *(*float64)(unsafe.Add(a, uint32(c2)))
	eV = *(*int64)(unsafe.Add(a, uint32(c2)+8))
	eW = eV + -1
	if 3 < uint64(eW) {
		goto f
	}
	switch base.I32_wrap_i64(eW) {
	default:
	case 1, 2:
		goto f
	case 3:
		goto aW
	}
	eX = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(eX) {
		goto aX
	}
	eY = eX
aY:
	aw = eY
s:
	iR = 0
	iS = *(*int32)(unsafe.Add(a, _consts[1]))
	c6 = iS + I
	*(*int32)(unsafe.Add(a, uint32(c6))) = 1
	if aw == 0 {
		goto aZ
	}
	e0 = aw
a0:
	*(*int64)(unsafe.Add(a, uint32(c6+iR)+16)) = e0
	e1 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = e1
	e2 = 4679137758256562176
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e2
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e1
	c7 = b + 496
	k = *(*float64)(unsafe.Add(a, uint32(c7)))
	e3 = *(*int64)(unsafe.Add(a, uint32(c7)+8))
	e4 = e3 + -1
	if 3 < uint64(e4) {
		goto g
	}
	switch base.I32_wrap_i64(e4) {
	default:
	case 1, 2:
		goto g
	case 3:
		goto a1
	}
	e5 = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(e5) {
		goto a2
	}
	e6 = e5
a3:
	ax = e6
t:
	iV = *(*int32)(unsafe.Add(a, _consts[1]))
	db = iV + I
	*(*int32)(unsafe.Add(a, uint32(db))) = 2
	if ax == 0 {
		goto a4
	}
	e8 = ax
a5:
	*(*int64)(unsafe.Add(a, uint32(db+8)+16)) = e8
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(I)
	e9 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = e9
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e9
	kP = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = kP
	Fn1834(m, z, 1, b+480)
	a = m.M
	iW = 2
	dc = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(dc<<1)+uint32(_consts[3]))))
	be = dc * 12
	al = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[4])))
	iX = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[5])))
	if uint32(iX) <= uint32(al) {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[4]))) = al + dd
	iY = *(*int32)(unsafe.Add(a, _consts[6]))
	iZ = 72
	*(*uint8)(unsafe.Add(a, uint32(iY+int32(uint32(al)>>4)))) = uint8(iZ)
	J = al
a7:
	de = 0
	i1 = *(*int32)(unsafe.Add(a, _consts[1]))
	am = i1 + J
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = de
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = iW
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = J + 16
	*(*int32)(unsafe.Add(a, uint32(am))) = de
	kQ = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = kQ
	kR = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = kR
	df = b + 464
	l = *(*float64)(unsafe.Add(a, uint32(df)))
	fa = *(*int64)(unsafe.Add(a, uint32(df)+8))
	fb = fa + -1
	if 3 < uint64(fb) {
		goto h
	}
	switch base.I32_wrap_i64(fb) {
	default:
	case 1, 2:
		goto h
	case 3:
		goto a8
	}
	fc = base.I64_reinterpret_f64(l)
	if 18444492273895866367 < uint64(fc) {
		goto a9
	}
	fd = fc
ba:
	ay = fd
u:
	i4 = 0
	i5 = *(*int32)(unsafe.Add(a, _consts[1]))
	dj = i5 + J
	*(*int32)(unsafe.Add(a, uint32(dj))) = 1
	if ay == 0 {
		goto bb
	}
	ff = ay
bc:
	*(*int64)(unsafe.Add(a, uint32(dj+i4)+16)) = ff
	fg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fg
	fh = 4679144355326328832
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fh
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fg
	dk = b + 448
	n = *(*float64)(unsafe.Add(a, uint32(dk)))
	fi = *(*int64)(unsafe.Add(a, uint32(dk)+8))
	fj = fi + -1
	if 3 < uint64(fj) {
		goto i
	}
	switch base.I32_wrap_i64(fj) {
	default:
	case 1, 2:
		goto i
	case 3:
		goto bd
	}
	fk = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(fk) {
		goto be
	}
	fl = fk
bf:
	az = fl
v:
	i8 = *(*int32)(unsafe.Add(a, _consts[1]))
	do = i8 + J
	*(*int32)(unsafe.Add(a, uint32(do))) = 2
	if az == 0 {
		goto bg
	}
	fn = az
bh:
	*(*int64)(unsafe.Add(a, uint32(do+8)+16)) = fn
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(J)
	fo = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = fo
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fo
	kS = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = kS
	dp = 2
	Fn1834(m, z, dp, b+432)
	a = m.M
	dq = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(dq<<1)+uint32(_consts[3]))))
	bh = dq * 12
	an = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[4])))
	i9 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[5])))
	if uint32(i9) <= uint32(an) {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[4]))) = an + dr
	ja = *(*int32)(unsafe.Add(a, _consts[6]))
	jb = 72
	*(*uint8)(unsafe.Add(a, uint32(ja+int32(uint32(an)>>4)))) = uint8(jb)
	K = an
bj:
	ds = 0
	jd = *(*int32)(unsafe.Add(a, _consts[1]))
	ao = jd + K
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = ds
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = dp
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = K + 16
	*(*int32)(unsafe.Add(a, uint32(ao))) = ds
	kT = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = kT
	kU = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = kU
	dt = b + 416
	o = *(*float64)(unsafe.Add(a, uint32(dt)))
	fp = *(*int64)(unsafe.Add(a, uint32(dt)+8))
	fq = fp + -1
	if 3 < uint64(fq) {
		goto j
	}
	switch base.I32_wrap_i64(fq) {
	default:
	case 1, 2:
		goto j
	case 3:
		goto bk
	}
	fr = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(fr) {
		goto bl
	}
	fs = fr
bm:
	aA = fs
w:
	jg = 0
	jh = *(*int32)(unsafe.Add(a, _consts[1]))
	dx = jh + K
	*(*int32)(unsafe.Add(a, uint32(dx))) = 1
	if aA == 0 {
		goto bn
	}
	fu = aA
bo:
	*(*int64)(unsafe.Add(a, uint32(dx+jg)+16)) = fu
	fv = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = fv
	fw = 4679146554349584384
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = fv
	dy = b + 400
	p = *(*float64)(unsafe.Add(a, uint32(dy)))
	fx = *(*int64)(unsafe.Add(a, uint32(dy)+8))
	fy = fx + -1
	if 3 < uint64(fy) {
		goto k
	}
	switch base.I32_wrap_i64(fy) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto bp
	}
	fz = base.I64_reinterpret_f64(p)
	if 18444492273895866367 < uint64(fz) {
		goto bq
	}
	fA = fz
br:
	aB = fA
x:
	jk = *(*int32)(unsafe.Add(a, _consts[1]))
	dC = jk + K
	*(*int32)(unsafe.Add(a, uint32(dC))) = 2
	if aB == 0 {
		goto bs
	}
	fC = aB
bt:
	*(*int64)(unsafe.Add(a, uint32(dC+8)+16)) = fC
	*(*float64)(unsafe.Add(a, uint32(b)+992)) = base.F64_convert_i32_u(K)
	aC = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aC
	kV = *(*int64)(unsafe.Add(a, uint32(b)+992))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = kV
	Fn1834(m, z, 3, b+384)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(z)
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = aC
	fD = 4678102018303197184
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = fD
	fE = 6
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = fE
	fF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = fF
	fG = 7
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aC
	kW = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = kW
	Fn474(m, b+1232, b+368, b+352, b+336)
	a = m.M
	jl = m.ExcPending
	if jl != 0 {
		goto a
	}
	jm = 8
	kX = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, _consts[56])) = kX
	jn = 0
	kY = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, _consts[57])) = kY
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = A
	fH = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fH
	fI = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = A
	fJ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = A
	fK = 2
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = fH
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = fI
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fK
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = A
	Fn1166(m, b+1232, b+320, b+304, b+288, b+272)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	jp = 8
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, _consts[58])) = fL
	jq = 0
	kZ = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, _consts[59])) = kZ
	fM = 1
	*(*int64)(unsafe.Add(a, _consts[60])) = fM
	fN = -4616189618054758400
	*(*int64)(unsafe.Add(a, _consts[61])) = fN
	*(*int64)(unsafe.Add(a, _consts[62])) = fM
	*(*int64)(unsafe.Add(a, _consts[63])) = fN
	*(*uint32)(unsafe.Add(a, _consts[64])) = uint32(fL)
	dD = 72
	dE = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(dE<<1)+uint32(_consts[3]))))
	bk = dE * 12
	ap = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[4])))
	jr = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[5])))
	if uint32(jr) <= uint32(ap) {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[4]))) = ap + dF
	js = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(js+int32(uint32(ap)>>4)))) = uint8(dD)
	D = ap
bv:
	aq = f + D
	fO = 3
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = fO
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = D + 16
	*(*int32)(unsafe.Add(a, uint32(aq))) = 0
	fP = 4679155350442606592
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fP
	fQ = 195
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fQ
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = fQ
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = fP
	dG = b + 256
	q = *(*float64)(unsafe.Add(a, uint32(dG)))
	fR = *(*int64)(unsafe.Add(a, uint32(dG)+8))
	fS = fR + -1
	if uint64(fO) < uint64(fS) {
		goto l
	}
	switch base.I32_wrap_i64(fS) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto bw
	}
	fT = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(fT) {
		goto bx
	}
	fU = fT
by:
	aD = fU
y:
	jw = 0
	jx = *(*int32)(unsafe.Add(a, _consts[1]))
	dK = jx + D
	*(*int32)(unsafe.Add(a, uint32(dK))) = 1
	if aD == 0 {
		goto bz
	}
	fW = aD
bA:
	*(*int64)(unsafe.Add(a, uint32(dK+jw)+16)) = fW
	fX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = fX
	fY = 4679115768024006656
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fX
	dL = b + 240
	r = *(*float64)(unsafe.Add(a, uint32(dL)))
	fZ = *(*int64)(unsafe.Add(a, uint32(dL)+8))
	f0 = fZ + -1
	if 3 < uint64(f0) {
		goto m
	}
	switch base.I32_wrap_i64(f0) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto bB
	}
	f1 = base.I64_reinterpret_f64(r)
	if 18444492273895866367 < uint64(f1) {
		goto bC
	}
	f2 = f1
bD:
	aE = f2
z:
	jA = *(*int32)(unsafe.Add(a, _consts[1]))
	dP = jA + D
	*(*int32)(unsafe.Add(a, uint32(dP))) = 2
	if aE == 0 {
		goto bE
	}
	f4 = aE
bF:
	*(*int64)(unsafe.Add(a, uint32(dP+8)+16)) = f4
	f5 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = f5
	f6 = 4679156449954234368
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f6
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f5
	dQ = b + 224
	s = *(*float64)(unsafe.Add(a, uint32(dQ)))
	f7 = *(*int64)(unsafe.Add(a, uint32(dQ)+8))
	f8 = f7 + -1
	if 3 < uint64(f8) {
		goto n
	}
	switch base.I32_wrap_i64(f8) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto bG
	}
	f9 = base.I64_reinterpret_f64(s)
	if 18444492273895866367 < uint64(f9) {
		goto bH
	}
	ga = f9
bI:
	aF = ga
A:
	jD = *(*int32)(unsafe.Add(a, _consts[1]))
	dU = jD + D
	*(*int32)(unsafe.Add(a, uint32(dU))) = 3
	if aF == 0 {
		goto bJ
	}
	gc = aF
bK:
	*(*int64)(unsafe.Add(a, uint32(dU+16)+16)) = gc
	*(*int32)(unsafe.Add(a, uint32(aq))) = 3
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(D)
	gd = 72
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = gd
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gd
	k0 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k0
	Fn442(m, b+1232, b+208)
	a = m.M
	jE = m.ExcPending
	if jE != 0 {
		goto a
	}
	k1 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, _consts[66])) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, _consts[67])) = k2
	dV = 72
	dW = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(dW<<1)+uint32(_consts[3]))))
	bo = dW * 12
	ar = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[4])))
	jF = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[5])))
	if uint32(jF) <= uint32(ar) {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[4]))) = ar + dX
	jG = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(jG+int32(uint32(ar)>>4)))) = uint8(dV)
	L = ar
bM:
	as = f + L
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = L + 16
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	ge = 4679155350442606592
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ge
	gf = 195
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ge
	dY = b + 192
	t = *(*float64)(unsafe.Add(a, uint32(dY)))
	gg = *(*int64)(unsafe.Add(a, uint32(dY)+8))
	gh = gg + -1
	if 3 < uint64(gh) {
		goto o
	}
	switch base.I32_wrap_i64(gh) {
	default:
	case 1, 2:
		goto o
	case 3:
		goto bN
	}
	gi = base.I64_reinterpret_f64(t)
	if 18444492273895866367 < uint64(gi) {
		goto bO
	}
	gj = gi
bP:
	aG = gj
B:
	jK = 0
	jL = *(*int32)(unsafe.Add(a, _consts[1]))
	d2 = jL + L
	*(*int32)(unsafe.Add(a, uint32(d2))) = 1
	if aG == 0 {
		goto bQ
	}
	gl = aG
bR:
	*(*int64)(unsafe.Add(a, uint32(d2+jK)+16)) = gl
	gm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = gm
	gn = 4679159748489117696
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = gn
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = gm
	d3 = b + 176
	u = *(*float64)(unsafe.Add(a, uint32(d3)))
	gp = *(*int64)(unsafe.Add(a, uint32(d3)+8))
	gq = gp + -1
	if 3 < uint64(gq) {
		goto p
	}
	switch base.I32_wrap_i64(gq) {
	default:
	case 1, 2:
		goto p
	case 3:
		goto bS
	}
	gr = base.I64_reinterpret_f64(u)
	if 18444492273895866367 < uint64(gr) {
		goto bT
	}
	gs = gr
bU:
	aH = gs
C:
	jO = *(*int32)(unsafe.Add(a, _consts[1]))
	d7 = jO + L
	*(*int32)(unsafe.Add(a, uint32(d7))) = 2
	if aH == 0 {
		goto bV
	}
	gu = aH
bW:
	*(*int64)(unsafe.Add(a, uint32(d7+8)+16)) = gu
	*(*int32)(unsafe.Add(a, uint32(as))) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(L)
	gv = 72
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = gv
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gv
	k3 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = k3
	Fn442(m, b+1232, b+160)
	a = m.M
	jP = m.ExcPending
	if jP != 0 {
		goto a
	}
	k4 = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, _consts[68])) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, _consts[69])) = k5
	m.G0 = b + 1376
	return
ap:
	hz = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	E = *(*int64)(unsafe.Add(a, uint32(cl+hz+B<<3)))
	if E == 0 {
		en = 0
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = en
		*(*int64)(unsafe.Add(a, uint32(g))) = en
		goto b
	}
	if !(18444492273895866367 < uint64(E)) {
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(g))) = E
		goto b
	}
	if E&4398046511104 != 0 {
		Fn1739(m, g, E)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(E)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_convert_i32_u(base.I32_wrap_i64(E))
	goto b
ar:
	kg = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = kh
	ki = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ki
	kj = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = kj
	Fn789(m, b+1232, b+128, b+112)
	a = m.M
	hF = m.ExcPending
	if hF != 0 {
		goto a
	}
	kk = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = kl
	goto as
au:
	hT = Fn1760(m, cq, 37)
	a = m.M
	G = hT
	goto av
aw:
	h3 = Fn1760(m, cy, 7)
	a = m.M
	ad = h3
	goto ax
ay:
	cB = cz
	goto az
aA:
	*(*uint16)(unsafe.Add(a, uint32(C)+6)) = uint16(cC)
	goto aF
aG:
	iu = Fn1760(m, cK, 72)
	a = m.M
	z = iu
	goto aH
aI:
	iA = Fn1760(m, cN, 72)
	a = m.M
	H = iA
	goto aJ
d:
	au = eG<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto q
aK:
	if base.F64_ge(h, float64(0)) == 0 {
		goto bX
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto d
	}
bX:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto D
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto D
	}
	cS = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
bY:
	au = base.I64_extend_i32_u(cS) | -2212217395085312
	goto q
aL:
	eJ = 9221120237041090560
	goto aM
D:
	iC = 0
	cQ = Fn1738(m, iC, 4)
	a = m.M
	iD = *(*int32)(unsafe.Add(a, _consts[1]))
	a9 = cQ + iD
	eK = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(a9)+8)) = eK
	*(*int32)(unsafe.Add(a, uint32(a9))) = base.F64_lt(h, float64(0))
	if uint64(eK) < 4294967296 {
		goto bZ
	}
	cR = 2
b0:
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = cR
	cS = cQ
	goto bY
bZ:
	cR = 1
	goto b0
aN:
	eL = -2243003720663040
	goto aO
e:
	av = eO<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto r
aP:
	if base.F64_ge(i, float64(0)) == 0 {
		goto b1
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto e
	}
b1:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto E
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto E
	}
	cX = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
b2:
	av = base.I64_extend_i32_u(cX) | -2212217395085312
	goto r
aQ:
	eR = 9221120237041090560
	goto aR
E:
	iG = 0
	cV = Fn1738(m, iG, 4)
	a = m.M
	iH = *(*int32)(unsafe.Add(a, _consts[1]))
	ba = cV + iH
	eS = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(ba)+8)) = eS
	*(*int32)(unsafe.Add(a, uint32(ba))) = base.F64_lt(i, float64(0))
	if uint64(eS) < 4294967296 {
		goto b3
	}
	cW = 2
b4:
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = cW
	cX = cV
	goto b2
b3:
	cW = 1
	goto b4
aS:
	eT = -2243003720663040
	goto aT
aU:
	iN = Fn1760(m, c0, 72)
	a = m.M
	I = iN
	goto aV
f:
	aw = eV<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto s
aW:
	if base.F64_ge(j, float64(0)) == 0 {
		goto b5
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto f
	}
b5:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto F
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto F
	}
	c5 = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
b6:
	aw = base.I64_extend_i32_u(c5) | -2212217395085312
	goto s
aX:
	eY = 9221120237041090560
	goto aY
F:
	iP = 0
	c3 = Fn1738(m, iP, 4)
	a = m.M
	iQ = *(*int32)(unsafe.Add(a, _consts[1]))
	bc = c3 + iQ
	eZ = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(bc)+8)) = eZ
	*(*int32)(unsafe.Add(a, uint32(bc))) = base.F64_lt(j, float64(0))
	if uint64(eZ) < 4294967296 {
		goto b7
	}
	c4 = 2
b8:
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = c4
	c5 = c3
	goto b6
b7:
	c4 = 1
	goto b8
aZ:
	e0 = -2243003720663040
	goto a0
g:
	ax = e3<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
	goto t
a1:
	if base.F64_ge(k, float64(0)) == 0 {
		goto b9
	}
	if base.F64_lt(k, float64(4.294967296e+09)) != 0 {
		goto g
	}
b9:
	if base.F64_ge(k, float64(2.251799813685248e+15)) == 0 {
		goto G
	}
	if base.F64_lt(k, float64(2.251804108652544e+15)) == 0 {
		goto G
	}
	da = base.I32_trunc_sat_f64_u(base.F64_add(k, float64(-2.251799813685248e+15)))
ca:
	ax = base.I64_extend_i32_u(da) | -2212217395085312
	goto t
a2:
	e6 = 9221120237041090560
	goto a3
G:
	iT = 0
	c8 = Fn1738(m, iT, 4)
	a = m.M
	iU = *(*int32)(unsafe.Add(a, _consts[1]))
	bd = c8 + iU
	e7 = base.I64_trunc_sat_f64_u(base.F64_abs(k))
	*(*int64)(unsafe.Add(a, uint32(bd)+8)) = e7
	*(*int32)(unsafe.Add(a, uint32(bd))) = base.F64_lt(k, float64(0))
	if uint64(e7) < 4294967296 {
		goto cb
	}
	c9 = 2
cc:
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = c9
	da = c8
	goto ca
cb:
	c9 = 1
	goto cc
a4:
	e8 = -2243003720663040
	goto a5
a6:
	i0 = Fn1760(m, dd, 72)
	a = m.M
	J = i0
	goto a7
h:
	ay = fa<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(l)) | -2251799813685248
	goto u
a8:
	if base.F64_ge(l, float64(0)) == 0 {
		goto cd
	}
	if base.F64_lt(l, float64(4.294967296e+09)) != 0 {
		goto h
	}
cd:
	if base.F64_ge(l, float64(2.251799813685248e+15)) == 0 {
		goto H
	}
	if base.F64_lt(l, float64(2.251804108652544e+15)) == 0 {
		goto H
	}
	di = base.I32_trunc_sat_f64_u(base.F64_add(l, float64(-2.251799813685248e+15)))
ce:
	ay = base.I64_extend_i32_u(di) | -2212217395085312
	goto u
a9:
	fd = 9221120237041090560
	goto ba
H:
	i2 = 0
	dg = Fn1738(m, i2, 4)
	a = m.M
	i3 = *(*int32)(unsafe.Add(a, _consts[1]))
	bf = dg + i3
	fe = base.I64_trunc_sat_f64_u(base.F64_abs(l))
	*(*int64)(unsafe.Add(a, uint32(bf)+8)) = fe
	*(*int32)(unsafe.Add(a, uint32(bf))) = base.F64_lt(l, float64(0))
	if uint64(fe) < 4294967296 {
		goto cf
	}
	dh = 2
cg:
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = dh
	di = dg
	goto ce
cf:
	dh = 1
	goto cg
bb:
	ff = -2243003720663040
	goto bc
i:
	az = fi<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto v
bd:
	if base.F64_ge(n, float64(0)) == 0 {
		goto ch
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto i
	}
ch:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto I
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto I
	}
	dn = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
ci:
	az = base.I64_extend_i32_u(dn) | -2212217395085312
	goto v
be:
	fl = 9221120237041090560
	goto bf
I:
	i6 = 0
	dl = Fn1738(m, i6, 4)
	a = m.M
	i7 = *(*int32)(unsafe.Add(a, _consts[1]))
	bg = dl + i7
	fm = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(bg)+8)) = fm
	*(*int32)(unsafe.Add(a, uint32(bg))) = base.F64_lt(n, float64(0))
	if uint64(fm) < 4294967296 {
		goto cj
	}
	dm = 2
ck:
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = dm
	dn = dl
	goto ci
cj:
	dm = 1
	goto ck
bg:
	fn = -2243003720663040
	goto bh
bi:
	jc = Fn1760(m, dr, 72)
	a = m.M
	K = jc
	goto bj
j:
	aA = fp<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto w
bk:
	if base.F64_ge(o, float64(0)) == 0 {
		goto cl
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto j
	}
cl:
	if base.F64_ge(o, float64(2.251799813685248e+15)) == 0 {
		goto J
	}
	if base.F64_lt(o, float64(2.251804108652544e+15)) == 0 {
		goto J
	}
	dw = base.I32_trunc_sat_f64_u(base.F64_add(o, float64(-2.251799813685248e+15)))
cm:
	aA = base.I64_extend_i32_u(dw) | -2212217395085312
	goto w
bl:
	fs = 9221120237041090560
	goto bm
J:
	je = 0
	du = Fn1738(m, je, 4)
	a = m.M
	jf = *(*int32)(unsafe.Add(a, _consts[1]))
	bi = du + jf
	ft = base.I64_trunc_sat_f64_u(base.F64_abs(o))
	*(*int64)(unsafe.Add(a, uint32(bi)+8)) = ft
	*(*int32)(unsafe.Add(a, uint32(bi))) = base.F64_lt(o, float64(0))
	if uint64(ft) < 4294967296 {
		goto cn
	}
	dv = 2
co:
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = dv
	dw = du
	goto cm
cn:
	dv = 1
	goto co
bn:
	fu = -2243003720663040
	goto bo
k:
	aB = fx<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(p)) | -2251799813685248
	goto x
bp:
	if base.F64_ge(p, float64(0)) == 0 {
		goto cp
	}
	if base.F64_lt(p, float64(4.294967296e+09)) != 0 {
		goto k
	}
cp:
	if base.F64_ge(p, float64(2.251799813685248e+15)) == 0 {
		goto K
	}
	if base.F64_lt(p, float64(2.251804108652544e+15)) == 0 {
		goto K
	}
	dB = base.I32_trunc_sat_f64_u(base.F64_add(p, float64(-2.251799813685248e+15)))
cq:
	aB = base.I64_extend_i32_u(dB) | -2212217395085312
	goto x
bq:
	fA = 9221120237041090560
	goto br
K:
	ji = 0
	dz = Fn1738(m, ji, 4)
	a = m.M
	jj = *(*int32)(unsafe.Add(a, _consts[1]))
	bj = dz + jj
	fB = base.I64_trunc_sat_f64_u(base.F64_abs(p))
	*(*int64)(unsafe.Add(a, uint32(bj)+8)) = fB
	*(*int32)(unsafe.Add(a, uint32(bj))) = base.F64_lt(p, float64(0))
	if uint64(fB) < 4294967296 {
		goto cr
	}
	dA = 2
cs:
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = dA
	dB = dz
	goto cq
cr:
	dA = 1
	goto cs
bs:
	fC = -2243003720663040
	goto bt
bu:
	jt = Fn1760(m, dF, dD)
	a = m.M
	D = jt
	goto bv
l:
	aD = fR<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(q)) | -2251799813685248
	goto y
bw:
	if base.F64_ge(q, float64(0)) == 0 {
		goto ct
	}
	if base.F64_lt(q, float64(4.294967296e+09)) != 0 {
		goto l
	}
ct:
	if base.F64_ge(q, float64(2.251799813685248e+15)) == 0 {
		goto L
	}
	if base.F64_lt(q, float64(2.251804108652544e+15)) == 0 {
		goto L
	}
	dJ = base.I32_trunc_sat_f64_u(base.F64_add(q, float64(-2.251799813685248e+15)))
cu:
	aD = base.I64_extend_i32_u(dJ) | -2212217395085312
	goto y
bx:
	fU = 9221120237041090560
	goto by
L:
	ju = 0
	dH = Fn1738(m, ju, 4)
	a = m.M
	jv = *(*int32)(unsafe.Add(a, _consts[1]))
	bl = dH + jv
	fV = base.I64_trunc_sat_f64_u(base.F64_abs(q))
	*(*int64)(unsafe.Add(a, uint32(bl)+8)) = fV
	*(*int32)(unsafe.Add(a, uint32(bl))) = base.F64_lt(q, float64(0))
	if uint64(fV) < 4294967296 {
		goto cv
	}
	dI = 2
cw:
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = dI
	dJ = dH
	goto cu
cv:
	dI = 1
	goto cw
bz:
	fW = -2243003720663040
	goto bA
m:
	aE = fZ<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(r)) | -2251799813685248
	goto z
bB:
	if base.F64_ge(r, float64(0)) == 0 {
		goto cx
	}
	if base.F64_lt(r, float64(4.294967296e+09)) != 0 {
		goto m
	}
cx:
	if base.F64_ge(r, float64(2.251799813685248e+15)) == 0 {
		goto M
	}
	if base.F64_lt(r, float64(2.251804108652544e+15)) == 0 {
		goto M
	}
	dO = base.I32_trunc_sat_f64_u(base.F64_add(r, float64(-2.251799813685248e+15)))
cy:
	aE = base.I64_extend_i32_u(dO) | -2212217395085312
	goto z
bC:
	f2 = 9221120237041090560
	goto bD
M:
	jy = 0
	dM = Fn1738(m, jy, 4)
	a = m.M
	jz = *(*int32)(unsafe.Add(a, _consts[1]))
	bm = dM + jz
	f3 = base.I64_trunc_sat_f64_u(base.F64_abs(r))
	*(*int64)(unsafe.Add(a, uint32(bm)+8)) = f3
	*(*int32)(unsafe.Add(a, uint32(bm))) = base.F64_lt(r, float64(0))
	if uint64(f3) < 4294967296 {
		goto cz
	}
	dN = 2
cA:
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = dN
	dO = dM
	goto cy
cz:
	dN = 1
	goto cA
bE:
	f4 = -2243003720663040
	goto bF
n:
	aF = f7<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(s)) | -2251799813685248
	goto A
bG:
	if base.F64_ge(s, float64(0)) == 0 {
		goto cB
	}
	if base.F64_lt(s, float64(4.294967296e+09)) != 0 {
		goto n
	}
cB:
	if base.F64_ge(s, float64(2.251799813685248e+15)) == 0 {
		goto N
	}
	if base.F64_lt(s, float64(2.251804108652544e+15)) == 0 {
		goto N
	}
	dT = base.I32_trunc_sat_f64_u(base.F64_add(s, float64(-2.251799813685248e+15)))
cC:
	aF = base.I64_extend_i32_u(dT) | -2212217395085312
	goto A
bH:
	ga = 9221120237041090560
	goto bI
N:
	jB = 0
	dR = Fn1738(m, jB, 4)
	a = m.M
	jC = *(*int32)(unsafe.Add(a, _consts[1]))
	bn = dR + jC
	gb = base.I64_trunc_sat_f64_u(base.F64_abs(s))
	*(*int64)(unsafe.Add(a, uint32(bn)+8)) = gb
	*(*int32)(unsafe.Add(a, uint32(bn))) = base.F64_lt(s, float64(0))
	if uint64(gb) < 4294967296 {
		goto cD
	}
	dS = 2
cE:
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = dS
	dT = dR
	goto cC
cD:
	dS = 1
	goto cE
bJ:
	gc = -2243003720663040
	goto bK
bL:
	jH = Fn1760(m, dX, dV)
	a = m.M
	L = jH
	goto bM
o:
	aG = gg<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(t)) | -2251799813685248
	goto B
bN:
	if base.F64_ge(t, float64(0)) == 0 {
		goto cF
	}
	if base.F64_lt(t, float64(4.294967296e+09)) != 0 {
		goto o
	}
cF:
	if base.F64_ge(t, float64(2.251799813685248e+15)) == 0 {
		goto O
	}
	if base.F64_lt(t, float64(2.251804108652544e+15)) == 0 {
		goto O
	}
	d1 = base.I32_trunc_sat_f64_u(base.F64_add(t, float64(-2.251799813685248e+15)))
cG:
	aG = base.I64_extend_i32_u(d1) | -2212217395085312
	goto B
bO:
	gj = 9221120237041090560
	goto bP
O:
	jI = 0
	dZ = Fn1738(m, jI, 4)
	a = m.M
	jJ = *(*int32)(unsafe.Add(a, _consts[1]))
	bp = dZ + jJ
	gk = base.I64_trunc_sat_f64_u(base.F64_abs(t))
	*(*int64)(unsafe.Add(a, uint32(bp)+8)) = gk
	*(*int32)(unsafe.Add(a, uint32(bp))) = base.F64_lt(t, float64(0))
	if uint64(gk) < 4294967296 {
		goto cH
	}
	d0 = 2
cI:
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = d0
	d1 = dZ
	goto cG
cH:
	d0 = 1
	goto cI
bQ:
	gl = -2243003720663040
	goto bR
p:
	aH = gp<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(u)) | -2251799813685248
	goto C
bS:
	if base.F64_ge(u, float64(0)) == 0 {
		goto cJ
	}
	if base.F64_lt(u, float64(4.294967296e+09)) != 0 {
		goto p
	}
cJ:
	if base.F64_ge(u, float64(2.251799813685248e+15)) == 0 {
		goto P
	}
	if base.F64_lt(u, float64(2.251804108652544e+15)) == 0 {
		goto P
	}
	d6 = base.I32_trunc_sat_f64_u(base.F64_add(u, float64(-2.251799813685248e+15)))
cK:
	aH = base.I64_extend_i32_u(d6) | -2212217395085312
	goto C
bT:
	gs = 9221120237041090560
	goto bU
P:
	jM = 0
	d4 = Fn1738(m, jM, 4)
	a = m.M
	jN = *(*int32)(unsafe.Add(a, _consts[1]))
	bq = d4 + jN
	gt = base.I64_trunc_sat_f64_u(base.F64_abs(u))
	*(*int64)(unsafe.Add(a, uint32(bq)+8)) = gt
	*(*int32)(unsafe.Add(a, uint32(bq))) = base.F64_lt(u, float64(0))
	if uint64(gt) < 4294967296 {
		goto cL
	}
	d5 = 2
cM:
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = d5
	d6 = d4
	goto cK
cL:
	d5 = 1
	goto cM
bV:
	gu = -2243003720663040
	goto bW
}
func Fn474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, ac, ad, bJ, bK, ae, bL, bM, af, ag, bN, bO, bP, bQ, bR, bS int64
	var ah, ai, bT, bU, aj, ak, bV, al, am, bW, bX, bY, bZ, b0, b1, an int64
	var b2, b3, b4, j, b5, b6, k, ao, ap, b7, b8, E, b9, aq, l, ar int64
	var ca, cb, cc, cd, as, ce, cf, cg, at, n, au, av, ch, ci, cj, ck int64
	var o, aw, ax, cl, cm, cn, co, ay, az, cp, cq, cr, cs, ct, cu, aA int64
	var aB, cv, cw, cx, cy, aC, cz, cA, aD, aE, aF, aG, p, aH, aI, aJ int64
	var cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, aK, aL, cL, cM, cN, cO int64
	var cP, cQ, aM, aN, cR, cS, cT, cU, aO, cV, cW, aP, aQ, aR, aS, q int64
	var aT, aU, aV, cX, cY, cZ, c0, c1, c2, aW, c3, c4, F, aX, aY, c5 int64
	var c6, c7, c8, c9, da int64
	var db, b, aZ, a0, G, w, dc, dd, de, df, r, dg, a1, x, a2, a3 int32
	var a4, H, y, dh, di, dj, dk, s, dl, a5, z, a6, a7, A, I, t int32
	var dm, dn, do, dp, dq, dr, a8, f, a9, ba, bb, d, B, bc, bd, be int32
	var ds, bf, bg, dt, bh, bi, du, dv, dw, bj, dx, dy, J, dz, dA, dB int32
	var K, dC, dD, bk, dE, dF, dG, dH, L, bl, dI, dJ, dK, N, dL, dM int32
	var bm, g, bn, dN, dO, O, h, bo, dP, dQ, bp, dR, P, dS, dT, dU int32
	var bq, Q, dV, dW, dX, C, dY, dZ, e, br, R, d0, d1, d2, d3, d4 int32
	var u, i, v, bs, S, d5, d6, d7, bt, d8, bu, T, d9, ea, eb, bv int32
	var ec, ed, ee, ef, eg, U, eh, ei, ej, bw, ek, el, em, en, V, eo int32
	var ep, eq, bx, er, es, et, eu, ev, W, ew, ex, ey, D, ez, X, by int32
	var eA int32
	var Y, Z, bz, eB, eC, eD, bA, eE, eF, eG, bB, bC, bD, bE, aa, eH float64
	var eI, eJ, bF, bG, bH, bI, ab, eK, eL float64
	_, _, _ = dL, dY, d3
	c = 0
	db = m.G0
	b = db - 976
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
	ac = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if ac == c {
		goto K
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ<<1)+uint32(_consts[3]))))
	G = aZ * 12
	w = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[4])))
	dc = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[5])))
	if uint32(dc) <= uint32(w) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[4]))) = w + a0
	dd = *(*int32)(unsafe.Add(a, _consts[6]))
	de = 72
	*(*uint8)(unsafe.Add(a, uint32(dd+int32(uint32(w)>>4)))) = uint8(de)
	r = w
M:
	dg = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[1]))
	x = a1 + r
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = dg
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 4
	a2 = r + 16
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	base.MemoryFill(m, a1+a2, int32(0), int32(32))
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(a3<<1)+uint32(_consts[3]))))
	H = a3 * 12
	y = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[4])))
	dh = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[5])))
	if uint32(dh) <= uint32(y) {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[4]))) = y + a4
	di = *(*int32)(unsafe.Add(a, _consts[6]))
	dj = 72
	*(*uint8)(unsafe.Add(a, uint32(di+int32(uint32(y)>>4)))) = uint8(dj)
	s = y
O:
	dl = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[1]))
	z = a5 + s
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = dl
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 4
	a6 = s + 16
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	base.MemoryFill(m, a5+a6, int32(0), int32(32))
	a7 = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(a7<<1)+uint32(_consts[3]))))
	I = a7 * 12
	t = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[4])))
	dm = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[5])))
	if uint32(dm) <= uint32(t) {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[4]))) = t + A
	dn = *(*int32)(unsafe.Add(a, _consts[6]))
	do = -2
	*(*uint8)(unsafe.Add(a, uint32(dn+int32(uint32(t)>>4)))) = uint8(do)
	if A == 0 {
		a8 = t
		goto y
	}
	dp = 0
	dq = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, dq+t, dp, A)
	f = t
Q:
	if -1 < r {
		bb = r
		goto R
	}
	Y = base.F64_convert_i32_u(r)
	if base.F64_lt(Y, float64(0)) != 0 {
		goto S
	}
	a9 = 2147483647
T:
	if base.F64_ne(Y, Y) != 0 {
		goto U
	}
	ba = a9
V:
	bb = ba
R:
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	B = d + f
	*(*int32)(unsafe.Add(a, uint32(B))) = bb
	if -1 < s {
		be = s
		goto W
	}
	Z = base.F64_convert_i32_u(s)
	if base.F64_lt(Z, float64(0)) != 0 {
		goto X
	}
	bc = 2147483647
Y:
	if base.F64_ne(Z, Z) != 0 {
		goto Z
	}
	bd = bc
aa:
	be = bd
W:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = be
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = 12
	bz = base.F64_convert_i32_u(f)
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = bz
	if f == 0 {
		goto b
	}
	ds = 0
	bf = *(*int32)(unsafe.Add(a, _consts[34]))
	if bf == ds {
		goto b
	}
	bg = int32(uint32(f) >> 4)
	if uint32(f) < uint32(bf) {
		goto ab
	}
	dt = *(*int32)(unsafe.Add(a, _consts[35]))
	bh = int32(uint32(f) >> 5)
	bi = dt + bh&134217472 + bh&224
	bJ = *(*int64)(unsafe.Add(a, uint32(bi)))
	bK = *(*int64)(unsafe.Add(a, uint32(bi)+16))
	if bJ&(int64(1)<<(uint(base.I64_extend_i32_u(bg))%64))&(bK^-1) == 0 {
		goto ac
	}
ab:
	du = *(*int32)(unsafe.Add(a, _consts[36]))
	dv = 1
	*(*uint8)(unsafe.Add(a, uint32(du+int32(uint32(f)>>9)))) = uint8(dv)
ac:
	dw = *(*int32)(unsafe.Add(a, _consts[6]))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(dw+bg))))
	if bj == 12 {
		goto b
	}
	if bj == 246 {
		goto b
	}
	dx = 12
	dy = *(*int32)(unsafe.Add(a, _consts[70]))
	J = int32(uint32(f) >> 13)
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(dy+J))))
	switch dz + -1 {
	case 0:
		goto ad
	case 1:
		goto ae
	default:
	}
b:
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if ae == 0 {
		goto d
	}
	if ae != 7 {
		goto af
	}
	eB = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(eB) == 0 {
		goto d
	}
af:
	if ac != 6 {
		goto ag
	}
	eC = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(eC) == 57256 {
		goto e
	}
ag:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bM
	af = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = af
	ag = 195
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = ag
	bN = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ag
	Fn807(m, b+960, b+608, b+592, 132808088)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+968))
	if L&-129 == 67 {
		goto e
	}
	if L < 6 {
		goto e
	}
	eD = *(*float64)(unsafe.Add(a, uint32(b)+960))
	bl = 0
	if base.B2i32(L != 7)|base.B2i32(base.I32_trunc_sat_f64_u(eD) != bl) == bl {
		goto e
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bS
	Fn816(m, b+928, b+576, b+560)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
e:
	ah = 4663635743816548352
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ah
	ai = 195
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ai
	bT = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ai
	Fn789(m, b+960, b+544, b+528)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if base.I32_wrap_i64(aj) != 6 {
		goto ah
	}
	bA = *(*float64)(unsafe.Add(a, uint32(b)+960))
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	bV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bV
	al = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = al
	am = ak & 4294967295
	if am == 72 {
		goto ai
	}
	bW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bX
	Fn469(m, b+896, b+512)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	bY = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bZ
	N = b + 496
	dL = 0
	dM = m.G0
	bm = 48
	g = dM - bm
	m.G0 = g
	eE = *(*float64)(unsafe.Add(a, uint32(N)))
	b0 = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = b0
	b1 = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = b1
	bn = base.I32_trunc_sat_f64_u(eE)
	Fn1834(m, bn, 4, g+16)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, _consts[73]))
	dO = *(*int32)(unsafe.Add(a, _consts[74]))
	*(*float64)(unsafe.Add(a, uint32(g)+32)) = base.F64_convert_i32_s(dN - dO)
	an = 1
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = an
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = an
	b2 = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(g))) = b2
	Fn1834(m, bn, 5, g)
	a = m.M
	b3 = *(*int64)(unsafe.Add(a, uint32(N)+8))
	*(*int64)(unsafe.Add(a, _consts[71])) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, _consts[72])) = b4
	m.G0 = g + bm
ai:
	eF = *(*float64)(unsafe.Add(a, uint32(l0)))
	O = d + base.I32_trunc_sat_f64_u(eF)
	h = 0
z:
	if am != 72 {
		goto aj
	}
	bo = *(*int32)(unsafe.Add(a, uint32(O)))
	if bo <= h {
		goto i
	}
	if uint32(bo) <= uint32(h) {
		goto j
	}
	dP = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if uint32(dP) <= uint32(h) {
		goto j
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	j = *(*int64)(unsafe.Add(a, uint32(d+dQ+h<<3)))
	if j == 0 {
		goto j
	}
	if 18444492273895866367 < uint64(j) {
		goto ak
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = j
k:
	ce = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cf
	u = h + 1
l:
	cg = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = cg
	at = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = at
	i = base.I32_wrap_i64(at)
	if i&-129 == 67 {
		goto m
	}
	if i < 6 {
		goto m
	}
	eJ = *(*float64)(unsafe.Add(a, uint32(b)+880))
	v = base.I32_trunc_sat_f64_u(eJ)
	if base.B2i32(i == 7)&base.B2i32(v == 0) != 0 {
		goto m
	}
	if base.I32_trunc_sat_f64_u(bA) != 57984 {
		goto al
	}
	bs = i + -67
	switch bs {
	case 0:
		goto A
	case 1, 2, 3, 4:
		goto am
	case 5:
		goto an
	default:
	}
	if i == 195 {
		goto A
	}
am:
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = au
	av = 1
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = av
	ch = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = av
	Fn789(m, b+960, b+208, b+192)
	a = m.M
	d8 = m.ExcPending
	if d8 != 0 {
		goto a
	}
	cj = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ck
ao:
	cP = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cQ
	switch bs {
	case 0:
		goto B
	case 1, 2, 3, 4:
		goto ap
	case 5:
		goto C
	default:
	}
	if i == 195 {
		goto B
	}
ap:
	aM = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aM
	aN = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = aN
	cR = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cS
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aN
	Fn789(m, b+960, b+144, b+128)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	cT = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cU
D:
	er = *(*int32)(unsafe.Add(a, uint32(b)+920))
	if er != 12 {
		goto aq
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cY
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c2
	Fn843(m, b+960, b+112, b+96, b+80)
	a = m.M
	es = m.ExcPending
	if es != 0 {
		goto a
	}
	h = u
	goto z
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 12
	*(*float64)(unsafe.Add(a, uint32(l0))) = bz
	aW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(aW+-1) {
		goto ar
	}
	bF = *(*float64)(unsafe.Add(a, uint32(l1)))
	bG = float64(0)
	if base.F64_gt(bF, bG)|base.F64_lt(bF, bG) == 1 {
		goto E
	}
c:
	m.G0 = b + 976
	return
K:
	Fn1758(m, 42, 7680)
	a = m.M
	ev = m.ExcPending
	if ev != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	df = Fn1760(m, a0, 72)
	a = m.M
	r = df
	goto M
N:
	dk = Fn1760(m, a4, 72)
	a = m.M
	s = dk
	goto O
y:
	f = a8
	goto Q
P:
	dr = Fn1760(m, A, 0)
	a = m.M
	a8 = dr
	goto y
S:
	a9 = -2147483648
	goto T
U:
	ba = 0
	goto V
X:
	bc = -2147483648
	goto Y
Z:
	bd = 0
	goto aa
F:
	dG = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(dG+int32(uint32(f)>>4)))) = uint8(dx)
	goto b
ae:
	if f&8191 != 0 {
		goto b
	}
	goto F
ad:
	dA = 0
	dB = *(*int32)(unsafe.Add(a, _consts[75]))
	K = dB + J*12
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(K)+2)))
	if dC&8 == dA {
		bk = J
		goto as
	}
	dD = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bk = dD
as:
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	dF = base.I32_rem_u_s(f-bk<<13, dE)
	if dF == 0 {
		goto F
	}
	goto b
a:
	return
ah:
	Fn1758(m, 42, 7720)
	a = m.M
	eu = m.ExcPending
	if eu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	Fn1758(m, 42, 7792)
	a = m.M
	et = m.ExcPending
	if et != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	as = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = as
	goto k
i:
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if b9 != 0 {
		goto at
	}
	eH = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.I32_trunc_sat_f64_u(eH) == 0 {
		goto d
	}
at:
	dY = 0
	dZ = m.G0
	e = dZ - 16
	m.G0 = e
	br = *(*int32)(unsafe.Add(a, _consts[1]))
	eI = *(*float64)(unsafe.Add(a, _consts[72]))
	R = br + base.I32_trunc_sat_f64_u(eI)
	d0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(d0) < 5 {
		goto au
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if 4 < uint32(d1) {
		goto av
	}
au:
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(e))) = aq
f:
	d3 = 0
	ca = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, _consts[71])) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, _consts[72])) = cb
	m.G0 = e + 16
	cc = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cd
	Fn839(m, b+960, b+448)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
	goto d
aj:
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b6
	Fn613(m, b+864, b+480)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
	eG = *(*float64)(unsafe.Add(a, uint32(b)+896))
	P = d + base.I32_trunc_sat_f64_u(eG)
	dS = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(dS) < 3 {
		goto n
	}
	dT = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if uint32(dT) <= 2 {
		goto n
	}
	dU = *(*int32)(unsafe.Add(a, uint32(P)+4))
	k = *(*int64)(unsafe.Add(a, uint32(d+dU)+16))
	if k == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(k) {
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = k
o:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if 1 < uint64(ap+-1) {
		goto ax
	}
	bB = *(*float64)(unsafe.Add(a, uint32(b)+752))
	bC = float64(0)
	if base.F64_gt(bB, bC)|base.F64_lt(bB, bC) != 1 {
		u = h
		goto l
	}
	goto i
ak:
	if j&4398046511104 != 0 {
		bp = b + 960
		*(*int64)(unsafe.Add(a, uint32(bp)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bp))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto k
n:
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = ao
	goto o
aw:
	if k&4398046511104 != 0 {
		bq = b + 752
		*(*int64)(unsafe.Add(a, uint32(bq)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bq))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto o
ax:
	if ap == 0 {
		u = h
		goto l
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b8
	Q = b + 464
	E = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	if E != 1 {
		goto ay
	}
	bD = *(*float64)(unsafe.Add(a, uint32(Q)))
	bE = float64(0)
	C = base.F64_gt(bD, bE) | base.F64_lt(bD, bE)
p:
	if C == 0 {
		u = h
		goto l
	}
	goto i
ay:
	aa = *(*float64)(unsafe.Add(a, uint32(Q)))
	if E&-129 == 67 {
		dV = 0
		dW = *(*int32)(unsafe.Add(a, _consts[1]))
		dX = *(*int32)(unsafe.Add(a, uint32(dW+base.I32_trunc_sat_f64_u(aa))))
		C = base.B2i32(dX != dV)
		goto p
	}
	if E == 4 {
		C = base.F64_ne(aa, float64(0))
		goto p
	}
	C = base.B2i32(base.I32_trunc_sat_f64_u(aa) != 0)
	goto p
av:
	d2 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	l = *(*int64)(unsafe.Add(a, uint32(br+d2)+32))
	if l == 0 {
		ar = 0
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = ar
		*(*int64)(unsafe.Add(a, uint32(e))) = ar
		goto f
	}
	if !(18444492273895866367 < uint64(l)) {
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(e))) = l
		goto f
	}
	if l&4398046511104 != 0 {
		Fn1739(m, e, l)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto f
C:
	V = d + v
	eo = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(eo) < 2 {
		goto q
	}
	ep = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if uint32(ep) <= 1 {
		goto q
	}
	eq = *(*int32)(unsafe.Add(a, uint32(V)+4))
	q = *(*int64)(unsafe.Add(a, uint32(d+eq)+8))
	if q == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(q) {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = q
r:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aV
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aU
	goto D
g:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = aR
	goto C
s:
	aQ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aQ
	goto g
A:
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aK
	aL = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aL
	cL = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cM
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aL
	Fn584(m, b+960, b+240, b+224)
	a = m.M
	el = m.ExcPending
	if el != 0 {
		goto a
	}
	cN = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cO
	goto ao
t:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+920))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = cI
	Fn1166(m, b+960, b+304, b+288, b+272, b+256)
	a = m.M
	ek = m.ExcPending
	if ek != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = cK
	h = u
	goto z
G:
	U = d + v
	eh = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(eh) < 2 {
		goto u
	}
	ei = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if uint32(ei) <= 1 {
		goto u
	}
	ej = *(*int32)(unsafe.Add(a, uint32(U)+4))
	p = *(*int64)(unsafe.Add(a, uint32(d+ej)+8))
	if p == 0 {
		goto u
	}
	if 18444492273895866367 < uint64(p) {
		goto aA
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = p
v:
	aI = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = aI
	goto t
h:
	aF = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aF
	goto G
w:
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aE
	goto h
H:
	ct = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = cu
	switch bu {
	case 0:
		goto I
	case 1, 2, 3, 4:
		goto aB
	case 5:
		goto G
	default:
	}
	if i == 195 {
		goto I
	}
aB:
	aA = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aA
	aB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aB
	cv = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aB
	Fn789(m, b+960, b+336, b+320)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	cx = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cy
	goto t
J:
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ay
	az = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = az
	cp = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = az
	Fn584(m, b+960, b+432, b+416)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = cs
	goto H
m:
	Fn1758(m, 42, 7760)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
al:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aj
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = bA
	bu = i + -67
	switch bu {
	case 0:
		goto J
	case 1, 2, 3, 4:
		goto aC
	case 5:
		goto aD
	default:
	}
	if i == 195 {
		goto J
	}
aC:
	aw = 0
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = aw
	ax = 1
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ax
	cl = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ax
	Fn789(m, b+960, b+400, b+384)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	cn = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = co
	goto H
an:
	S = d + v
	d5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if d5 == 0 {
		goto s
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if d6 == 0 {
		goto s
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	n = *(*int64)(unsafe.Add(a, uint32(d+d7)))
	if n == 0 {
		goto s
	}
	if !(18444492273895866367 < uint64(n)) {
		*(*int64)(unsafe.Add(a, uint32(b)+968)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+960)) = n
		goto g
	}
	if n&4398046511104 != 0 {
		bt = b + 960
		*(*int64)(unsafe.Add(a, uint32(bt)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bt))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto g
aD:
	T = d + v
	d9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if d9 == 0 {
		goto w
	}
	ea = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if ea == 0 {
		goto w
	}
	eb = *(*int32)(unsafe.Add(a, uint32(T)+4))
	o = *(*int64)(unsafe.Add(a, uint32(d+eb)))
	if o == 0 {
		goto w
	}
	if !(18444492273895866367 < uint64(o)) {
		*(*int64)(unsafe.Add(a, uint32(b)+968)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+960)) = o
		goto h
	}
	if o&4398046511104 != 0 {
		bv = b + 960
		*(*int64)(unsafe.Add(a, uint32(bv)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bv))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto h
I:
	aC = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aC
	cz = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cA
	aD = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aD
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = aC
	Fn584(m, b+800, b+368, b+352)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	goto t
u:
	aH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aH
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aH
	goto v
aA:
	if p&4398046511104 != 0 {
		bw = b + 960
		*(*int64)(unsafe.Add(a, uint32(bw)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bw))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto v
B:
	aO = 1
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aO
	cV = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cW
	aP = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aO
	Fn584(m, b+832, b+176, b+160)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	goto D
q:
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aT
	goto r
az:
	if q&4398046511104 != 0 {
		bx = b + 960
		*(*int64)(unsafe.Add(a, uint32(bx)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bx))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto r
E:
	eK = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(eK) == 57256 {
		goto c
	}
	aX = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = aX
	aY = 195
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aY
	c5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aY
	Fn807(m, b+960, b+48, b+32, 132808088)
	a = m.M
	ez = m.ExcPending
	if ez != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+968))
	if X&-129 == 67 {
		goto c
	}
	if X < 6 {
		goto c
	}
	eL = *(*float64)(unsafe.Add(a, uint32(b)+960))
	by = 0
	if base.B2i32(X != 7)|base.B2i32(base.I32_trunc_sat_f64_u(eL) != by) == by {
		goto c
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b))) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = da
	Fn816(m, b+928, b+16, b)
	a = m.M
	eA = m.ExcPending
	if eA != 0 {
		goto a
	}
	goto c
ar:
	if aW == 0 {
		goto c
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c4
	W = b + 64
	F = *(*int64)(unsafe.Add(a, uint32(W)+8))
	if F != 1 {
		goto aE
	}
	bH = *(*float64)(unsafe.Add(a, uint32(W)))
	bI = float64(0)
	D = base.F64_gt(bH, bI) | base.F64_lt(bH, bI)
x:
	if D == 0 {
		goto c
	}
	goto E
aE:
	ab = *(*float64)(unsafe.Add(a, uint32(W)))
	if F&-129 == 67 {
		ew = 0
		ex = *(*int32)(unsafe.Add(a, _consts[1]))
		ey = *(*int32)(unsafe.Add(a, uint32(ex+base.I32_trunc_sat_f64_u(ab))))
		D = base.B2i32(ey != ew)
		goto x
	}
	if F == 4 {
		D = base.F64_ne(ab, float64(0))
		goto x
	}
	D = base.B2i32(base.I32_trunc_sat_f64_u(ab) != 0)
	goto x
}
func Fn500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, aa, aO, aP, cZ, c0, c1, p, c2, c3, c4, c5, d, c6, ab, c7 int64
	var aQ, ac, c8, c9, da, db, dc, dd, de, df, aR, dg, dh, aS, aT, di int64
	var dj, aU, aV, dk, dl, aW, dm, dn, aX, aY, do, dp, aZ, a0, dq, dr int64
	var ds, dt, a1, a2, du, dv, a3, dw, dx, a4, dy, dz, dA, dB, dC, ad int64
	var a5, dD, dE, dF, dG, dH, dI, ae, dJ, B, dK, dL, dM, dN, a6, dO int64
	var dP, a7, dQ, dR, dS, a8, a9, ba, bb, bc, bd, be, C, bf, bg, bh int64
	var dT, dU, dV, dW, dX, dY, dZ, d0, d1, af, bi, bj, d2, d3, d4, d5 int64
	var d6, d7, d8, d9 int64
	var ea, b, eb, bk, ec, bl, ag, bm, l, D, ah, bn, bo, bp, bq, ai int32
	var aj, q, br, bs, bt, bu, bv, E, r, ak, bw, bx, by, al, am, bz int32
	var bA, bB, bC, bD, an, bE, F, bF, ed, bG, ao, G, ee, bH, ap, bI int32
	var bJ, s, bK, bL, k, c, H, aq, ef, bM, ar, eg, eh, ei, ej, ek int32
	var el, em, bN, e, t, en, as, u, bO, bP, bQ, bR, I, bS, eo, ep int32
	var bT, bU, v, at, eq, bV, er, bW, bX, es, bY, J, et, au, av, K int32
	var bZ, b0, eu, L, aw, N, ev, b1, w, b2, b3, ew, b4, b5, ex, b6 int32
	var ax, ey, ez, b7, ay, b8, b9, x, ca, eA, eB, az, aA, aB, eC, cb int32
	var eD, n, eE, cc, eF, eG, eH, O, aC, eI, eJ, cd, ce, cf, cg, ch int32
	var P, eK, aD, aE, eL, ci, cj, eM, Q, ck, eN, cl, cm, eO, cn, co int32
	var aF, aG, eP, y, cp, cq, cr, cs, ct, eQ, eR, cu, cv, eS, cw, cx int32
	var cy, eT, cz, eU, eV, eW, cA, eX, eY, aH, cB, aI, eZ, e0, e1, e2 int32
	var cC, e3, cD, cE, aJ, R, e4, e5, e6, e7, S, e8, e9, T, cF, cG int32
	var cH, z, U, fa, cI, cJ, fb, cK, fc, aK, cL, cM, cN, fd, fe, cO int32
	var ff, cP, cQ, aL, V, fg, fh, fi, fj, W, fk, fl, X, cR, cS, cT int32
	var i, f, fm, fn, fo, cU, fp, fq, fr int32
	var aM, fs, Y, ft, fu, cV, cW, cX, fv, aN, j, fw, A, o, fx, fy float64
	var cY, fz, Z, fA, fB, fC, fD, fE, fF, g, fG, fH float64
	h = 0
	ea = m.G0
	b = ea - 864
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = h
	aM = *(*float64)(unsafe.Add(a, uint32(l2)))
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(aa) != 7 {
		Y = aM
		p = aa
		goto l
	}
	if base.I32_trunc_sat_f64_u(aM) == 0 {
		Y = aM
		p = aa
		goto l
	}
	aO = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aO
	aP = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aP
	cZ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cZ
	c0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = aO
	Fn795(m, b+832, b+656, b+640)
	a = m.M
	eb = m.ExcPending
	if eb != 0 {
		goto a
	}
	fs = *(*float64)(unsafe.Add(a, uint32(b)+832))
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+840))
	Y = fs
	p = c1
l:
	bk = base.I32_wrap_i64(p)
	if bk != 5 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = Y
m:
	d = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = d
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(l2))) = c6
	bl = base.I32_wrap_i64(d)
	if bl == 5 {
		k = 0
		goto n
	}
	ft = *(*float64)(unsafe.Add(a, uint32(l2)))
	ag = base.I32_trunc_sat_f64_u(ft)
	bm = 2147483647
	if uint32(ag) < uint32(bm) {
		goto B
	}
	l = bm
C:
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = *(*int32)(unsafe.Add(a, uint32(D+ag)))
	if bl != 67 {
		goto D
	}
	bn = 1
	bo = ah << (uint(bn) % 32)
	if bn <= bo {
		goto E
	}
	s = 374761393
g:
	bK = (int32(uint32(s)>>15) ^ s) * -2048144777
	bL = (int32(uint32(bK)>>13) ^ bK) * -1028477379
	k = int32(uint32(bL)>>16) ^ bL
n:
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ab
	c7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c7
	if ab == 0 {
		goto e
	}
	aQ = d & 4294967295
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	fu = *(*float64)(unsafe.Add(a, uint32(b)+800))
	cV = fu
	ac = ab
F:
	H = base.I32_trunc_sat_f64_u(cV)
	if ac != 7 {
		goto G
	}
	if H == 0 {
		goto e
	}
G:
	aq = base.I32_wrap_i64(ac)
	switch aq + -33 {
	case 0:
		goto H
	default:
	case 3:
		goto I
	}
J:
	do = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = dp
	Fn797(m, b+848, b+432)
	a = m.M
	em = m.ExcPending
	if em != 0 {
		goto a
	}
	aN = *(*float64)(unsafe.Add(a, uint32(b)+848))
	bN = base.I32_trunc_sat_f64_u(aN)
	if bN == 0 {
		goto b
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	j = *(*float64)(unsafe.Add(a, uint32(l2)))
	e = c + bN
	t = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if t != 0 {
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aZ
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = aN
	en = *(*int32)(unsafe.Add(a, uint32(e)))
	as = en * 20
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bO = as + u
	if aQ != 5 {
		goto L
	}
	if as < 1 {
		goto b
	}
	bP = base.I32_trunc_sat_f64_u(j)
	bQ = 2147483647
	if uint32(bP) < uint32(bQ) {
		goto M
	}
	bR = bQ
N:
	I = u
O:
	bS = c + I
	eo = *(*int32)(unsafe.Add(a, uint32(bS+4)))
	if eo != bR {
		goto P
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(bS+18))))
	if ep&255 == 5 {
		n = I
		goto d
	}
P:
	bT = I + 20
	if bT < bO {
		I = bT
		goto O
	}
b:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ad
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = a5
	cz = base.I32_wrap_i64(ad)
	if cz == 7 {
		goto o
	}
	if cz != 33 {
		goto Q
	}
	dD = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dE
	Fn799(m, b+832, b+256)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	dF = *(*int64)(unsafe.Add(a, uint32(b)+840))
	fx = *(*float64)(unsafe.Add(a, uint32(b)+832))
	cY = fx
	ae = dF
R:
	if base.I32_wrap_i64(ae) != 0 {
		Z = cY
		B = ae
		goto S
	}
T:
	Fn714(m, b+848, aq)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	dJ = *(*int64)(unsafe.Add(a, uint32(b)+856))
	fz = *(*float64)(unsafe.Add(a, uint32(b)+848))
	Z = fz
	B = dJ
S:
	if base.I32_trunc_sat_f64_u(Z) == H {
		goto e
	}
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = B
	if B != 0 {
		cV = Z
		ac = B
		goto F
	}
e:
	aH = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if aH&-129 == 67 {
		goto p
	}
	if aH < 6 {
		goto p
	}
	fA = *(*float64)(unsafe.Add(a, uint32(l4)))
	cB = 0
	if base.B2i32(aH == 7)&base.B2i32(base.I32_trunc_sat_f64_u(fA) == cB) == cB {
		goto U
	}
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
c:
	m.G0 = b + 864
	return
a:
	return
A:
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = Y
	if bk&-129 == 67 {
		c2 = *(*int64)(unsafe.Add(a, uint32(b)+856))
		*(*int64)(unsafe.Add(a, uint32(b)+840)) = c2
		c3 = *(*int64)(unsafe.Add(a, uint32(b)+848))
		*(*int64)(unsafe.Add(a, uint32(b)+832)) = c3
		goto m
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = c5
	Fn694(m, b+832, b+624)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
	goto m
B:
	l = ag
	goto C
D:
	an = l + ah
	if ah < 4 {
		ao = 374761393
		G = l
		goto V
	}
	bE = 374761393
	F = l
W:
	bF = F + 4
	ed = *(*int32)(unsafe.Add(a, uint32(D+4+F)))
	bG = base.I32_rotl(ed*-1028477379+bE, int32(17)) * 668265263
	if F+8 <= an {
		bE = bG
		F = bF
		goto W
	}
	ao = bG
	G = bF
V:
	if an == G {
		ap = ao
		goto X
	}
	ee = *(*int32)(unsafe.Add(a, uint32(D+G)+4))
	bH = -1
	ap = base.I32_rotl(ee&int32(int64(bH<<(uint((an-G)<<3)%32))^int64(bH))*-1028477379+ao, int32(17)) * 668265263
X:
	bI = (int32(uint32(ap)>>15) ^ ap) * -2048144777
	bJ = (int32(uint32(bI)>>13) ^ bI) * -1028477379
	k = int32(uint32(bJ)>>16) ^ bJ
	goto n
E:
	bp = bo + l
	bq = 0
	ai = bq
	aj = 374761393
	q = l + 2
	br = bq
Y:
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(D+q+2))))
	bt = int32(int64(bs&255<<(uint(ai)%32)) | int64(br))
	bu = ai + 8
	if bu != 32 {
		E = bu
		r = aj
		ak = bt
		goto Z
	}
	bv = 0
	E = bv
	r = base.I32_rotl(bt*-1028477379+aj, int32(17)) * 668265263
	ak = bv
Z:
	bw = int32(uint32(bs) >> 8)
	if bw == 0 {
		al = E
		am = ak
		goto aa
	}
	bx = int32(int64(bw<<(uint(E)%32)) | int64(ak))
	by = E + 8
	if by == 32 {
		goto ab
	}
	al = by
	am = bx
aa:
	if bp <= q {
		goto ac
	}
	bB = al
	bC = r
	bD = am
ad:
	ai = bB
	aj = bC
	q = q + 2
	br = bD
	goto Y
ac:
	if al == 0 {
		s = r
		goto g
	}
	s = base.I32_rotl(am*-1028477379+r, int32(17)) * 668265263
	goto g
ab:
	bz = base.I32_rotl(bx*-1028477379+r, int32(17)) * 668265263
	bA = 0
	if q < bp {
		bB = bA
		bC = bz
		bD = bA
		goto ad
	}
	s = bz
	goto g
h:
	Fn1758(m, 42, 38264)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	aR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cW = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = 0
	bM = *(*int32)(unsafe.Add(a, uint32(c+H)))
	dg = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dh
	ar = Fn609(m, b+608)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	if ar == -1 {
		goto ae
	}
	if bM <= ar {
		goto f
	}
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(H)
	cX = base.F64_convert_i32_s(ar)
	if aq != 195 {
		goto af
	}
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = cX
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aS
	aT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aT
	di = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aT
	dj = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = dj
	Fn584(m, b+736, b+560, b+544)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
i:
	el = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if el != 0 {
		goto ag
	}
	fv = *(*float64)(unsafe.Add(a, uint32(b)+736))
	if base.I32_trunc_sat_f64_u(fv) == 0 {
		goto J
	}
ag:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
H:
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = da
	db = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = df
	Fn800(m, l0, b+496, b+480, b+464, b+448)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	goto c
f:
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aY
	goto i
ae:
	if base.I32_wrap_i64(aR) != 195 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aR
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = cW
	ej = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(cW))))
	if ej != 6 {
		goto f
	}
	aW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aW
	dm = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dn
	aX = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aW
	ek = Fn1850(m, b+528, b+512)
	a = m.M
	if ek == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_s(bM)
	goto i
af:
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = cX
	aU = 67
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aU
	aV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aV
	dk = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aV
	dl = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = dl
	Fn584(m, b+736, b+592, b+576)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	goto i
q:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aZ
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = aN
	cq = cp & 65535
	if cq != 0 {
		goto ah
	}
	cr = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cs = y * 20
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(c+cr+cs+16))))
	if ct&1 == 0 {
		cv = ct
		goto r
	}
	cw = cs + 8
	cx = cr
ai:
	cy = *(*int32)(unsafe.Add(a, uint32(c+cw+cx)+4))
	if cy != 0 {
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
j:
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	y = aG + -1
	cp = eP
	goto q
s:
	if aF == 0 {
		goto b
	}
	aG = aF
	goto j
t:
	if base.F64_lt(o, float64(0)) != 0 {
		goto ak
	}
	cn = 2147483647
al:
	if base.F64_ne(o, o) != 0 {
		goto am
	}
	co = cn
an:
	aF = co
	goto s
K:
	if aQ != 5 {
		goto ao
	}
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if cc == 0 {
		goto b
	}
	eF = 0
	eG = *(*int32)(unsafe.Add(a, _consts[76]))
	eH = *(*int32)(unsafe.Add(a, uint32(c+eG+t*24)+8))
	O = c + 17 + eH
	aC = eF
ap:
	eI = *(*int32)(unsafe.Add(a, uint32(O+-5)))
	if eI != base.I32_trunc_sat_f64_u(j) {
		goto aq
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if eJ&255 == 5 {
		y = aC
		cp = t
		goto q
	}
aq:
	cd = aC + 1
	if cc != cd {
		O = O + 12
		aC = cd
		goto ap
	}
	goto b
d:
	if n == 0 {
		goto b
	}
	eE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	o = base.F64_add(base.F64_div(base.F64_convert_i32_s(n-eE), float64(20)), float64(1))
	if base.F64_gt(o, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(o, float64(2.147483648e+09)) == 0 {
		goto t
	}
	aF = base.I32_trunc_sat_f64_s(o)
	goto s
L:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bU&8 != 0 {
		goto ar
	}
	if as < 1 {
		goto b
	}
	v = u
as:
	at = c + v
	eq = *(*int32)(unsafe.Add(a, uint32(at)))
	if eq != k {
		goto at
	}
	bV = *(*int32)(unsafe.Add(a, uint32(at+4)))
	if bV == base.I32_trunc_sat_f64_u(j) {
		n = v
		goto d
	}
	a0 = int64(*(*uint8)(unsafe.Add(a, uint32(at+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_s(bV)
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = a0
	dq = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = dr
	er = Fn1850(m, b+336, b+320)
	a = m.M
	if er != 0 {
		n = v
		goto d
	}
at:
	bW = v + 20
	if bW < bO {
		v = bW
		goto as
	}
	goto b
M:
	bR = bP
	goto N
ar:
	if bU&32 == 0 {
		goto au
	}
	ds = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dt
	bX = b + 848
	es = 0
	bY = *(*int32)(unsafe.Add(a, _consts[1]))
	fw = *(*float64)(unsafe.Add(a, uint32(b+384)))
	J = bY + base.I32_trunc_sat_f64_u(fw)
	et = *(*int32)(unsafe.Add(a, uint32(J)+12))
	au = bY + et
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au)+19)))
	K = av & 31
	bZ = *(*int32)(unsafe.Add(a, uint32(J)))
	b0 = int32(1) << (uint(av) % 32)
	if b0 < 16 {
		L = es
		goto u
	}
	if 15 < uint32(K) {
		goto av
	}
	A = base.F64_convert_i32_u(int32(5) << (uint(K) % 32))
aw:
	if base.F64_gt(A, float64(-2.147483649e+09)) == 0 {
		goto v
	}
	if base.F64_lt(A, float64(2.147483648e+09)) == 0 {
		goto v
	}
	L = base.I32_trunc_sat_f64_s(A)
u:
	aw = int32(int64(au) + int64(int32(20)<<(uint(av)%32)))
	if L == 0 {
		goto ax
	}
	base.MemoryFill(m, aw, int32(0), L)
ax:
	if bZ < 1 {
		goto ay
	}
	N = 0
az:
	ev = *(*int32)(unsafe.Add(a, uint32(au+N*20)))
	b1 = ev
aA:
	w = b1 & int32(int64(int32(2)<<(uint(K)%32))+int64(int32(-1)))
	if b0 < 32769 {
		goto aB
	}
	b2 = 2
	b3 = aw + int32(uint32(w)>>(uint(b2)%32))*20 + w<<(uint(b2)%32)&12
	ew = *(*int32)(unsafe.Add(a, uint32(b3)))
	if ew != 0 {
		goto w
	}
	b4 = N + 1
	*(*int32)(unsafe.Add(a, uint32(b3))) = b4
	ax = b4
aC:
	if ax != bZ {
		N = ax
		goto az
	}
ay:
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(bX))) = a1
	*(*int64)(unsafe.Add(a, uint32(bX)+8)) = a1
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	ez = ey & 223
	*(*uint8)(unsafe.Add(a, uint32(J)+4)) = uint8(ez)
au:
	b7 = c + u
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+19)))
	b8 = int32(int64(b7) + int64(int32(20)<<(uint(ay)%32)))
	b9 = k
aD:
	x = b9 & int32(int64(int32(2)<<(uint(ay)%32))+int64(int32(-1)))
	if int32(1)<<(uint(ay)%32) < 32769 {
		goto aE
	}
	ca = 2
	eA = *(*int32)(unsafe.Add(a, uint32(b8+int32(uint32(x)>>(uint(ca)%32))*20+x<<(uint(ca)%32)&12)))
	az = eA
aF:
	if az == 0 {
		goto b
	}
	aA = u + -20 + az*20
	aB = c + aA
	eC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if eC != k {
		goto aG
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if cb == base.I32_trunc_sat_f64_u(j) {
		n = aA
		goto d
	}
	a2 = int64(*(*uint8)(unsafe.Add(a, uint32(aB)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_s(cb)
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = a2
	du = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dv
	eD = Fn1850(m, b+368, b+352)
	a = m.M
	if eD != 0 {
		n = aA
		goto d
	}
aG:
	b9 = x + 1
	goto aD
v:
	eu = Fn1747(m, A)
	a = m.M
	L = eu
	goto u
av:
	A = base.F64_convert_i32_s(int32(10) << (uint(K) % 32))
	goto aw
aH:
	b6 = N + 1
	*(*uint16)(unsafe.Add(a, uint32(b5))) = uint16(b6)
	ax = b6
	goto aC
w:
	b1 = w + 1
	goto aA
aB:
	b5 = aw + w>>3*20 + w<<1&14
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(b5))))
	if ex == 0 {
		goto aH
	}
	goto w
aE:
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(b8+x>>3*20+x<<1&14))))
	az = eB
	goto aF
ao:
	if t == 1 {
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, _consts[76]))
	cf = t * 24
	cg = ce + cf
	ch = c + cg
	P = int32(*(*uint16)(unsafe.Add(a, uint32(ch)+6)))
	if 11 < uint32(P) {
		goto aI
	}
	if P == 0 {
		goto b
	}
	eK = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	aD = c + eK + 8
	aE = 0
aJ:
	eL = *(*int32)(unsafe.Add(a, uint32(aD)))
	if eL == k {
		goto aK
	}
	ci = aE + 1
	if P != ci {
		aD = aD + 12
		aE = ci
		goto aJ
	}
	goto b
x:
	eN = *(*int32)(unsafe.Add(a, uint32(c+ck+cf)+8))
	cl = c + eN + Q*12
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	if cm == base.I32_trunc_sat_f64_u(j) {
		aG = Q
		goto j
	}
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(cl+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_s(cm)
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = a3
	dw = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dx
	eO = Fn1850(m, b+416, b+400)
	a = m.M
	if eO == 0 {
		goto b
	}
	aG = Q
	goto j
aK:
	Q = aE + 1
	ck = ce
	goto x
aI:
	cj = Fn942(m, cg, P, k)
	a = m.M
	if cj == 0 {
		goto b
	}
	eM = *(*int32)(unsafe.Add(a, _consts[76]))
	Q = cj
	ck = eM
	goto x
ak:
	cn = -2147483648
	goto al
am:
	co = 0
	goto an
aL:
	eS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cw = y<<3 + y&-8 + 8
	cx = eS
	goto ai
r:
	if cv&8 != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
ah:
	eQ = *(*int32)(unsafe.Add(a, _consts[76]))
	eR = *(*int32)(unsafe.Add(a, uint32(c+eQ+cq*24)+8))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(c+eR+y*12+16))))
	if cu&1 != 0 {
		goto aL
	}
	cv = cu
	goto r
aj:
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_u(cy)
	a4 = 6
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = a4
	dy = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dC
	Fn1159(m, b+848, b+304, b+288, b+272)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto c
o:
	fy = *(*float64)(unsafe.Add(a, uint32(b)+848))
	cA = c + base.I32_trunc_sat_f64_u(fy)
	dI = int64(*(*uint8)(unsafe.Add(a, uint32(cA)+5)))
	eX = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	cY = base.F64_convert_i32_s(eX)
	ae = dI
	goto R
Q:
	dG = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dH
	Fn797(m, b+848, b+240)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	eW = *(*int32)(unsafe.Add(a, uint32(b)+856))
	if eW != 7 {
		goto T
	}
	goto o
U:
	aI = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if aI&-129 == 67 {
		goto h
	}
	if aI < 6 {
		goto h
	}
	fB = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.B2i32(aI == 7)&base.B2i32(base.I32_trunc_sat_f64_u(fB) == 0) != 0 {
		goto h
	}
	dK = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dN
	Fn809(m, b+768, b+224, b+208)
	a = m.M
	eZ = m.ExcPending
	if eZ != 0 {
		goto a
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+776))
	if e0 != 0 {
		goto aM
	}
	fC = *(*float64)(unsafe.Add(a, uint32(b)+768))
	if base.I32_trunc_sat_f64_u(fC) == 0 {
		goto aN
	}
aM:
	a6 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = a6
	dO = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dP
	a7 = 4663574171165392896
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a6
	Fn807(m, b+784, b+192, b+176, 1217607948)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+792))
	if e2 != 2 {
		goto aO
	}
	fD = *(*float64)(unsafe.Add(a, uint32(b)+784))
	if base.I32_trunc_sat_f64_u(fD) == 1 {
		goto aP
	}
aO:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
aN:
	fG = *(*float64)(unsafe.Add(a, uint32(l3)))
	d1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cO = b + 752
	ff = 4
	cP = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(cP<<1)+uint32(_consts[3]))))
	aL = cP * 12
	V = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[4])))
	fg = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[5])))
	if uint32(fg) <= uint32(V) {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[4]))) = V + cQ
	fh = *(*int32)(unsafe.Add(a, _consts[6]))
	fi = 7
	*(*uint8)(unsafe.Add(a, uint32(fh+int32(uint32(V)>>4)))) = uint8(fi)
	W = V
aR:
	*(*int64)(unsafe.Add(a, uint32(cO)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(cO))) = base.F64_convert_i32_u(W)
	fk = 0
	fl = *(*int32)(unsafe.Add(a, _consts[1]))
	X = fl + W
	*(*uint16)(unsafe.Add(a, uint32(X)+2)) = uint16(ff)
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(fk)
	*(*int64)(unsafe.Add(a, uint32(X)+4)) = 65536
	cR = W + 16
	cS = 2147483647
	if uint32(cR) < uint32(cS) {
		goto aS
	}
	cT = cS
aT:
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = cT
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	fH = *(*float64)(unsafe.Add(a, uint32(b)+752))
	f = i + base.I32_trunc_sat_f64_u(fH)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(d1)
	fm = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+17)) = uint8(fm)
	fn = 514
	*(*uint16)(unsafe.Add(a, uint32(f)+18)) = uint16(fn)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = fG
	af = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = af
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = af
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = af
	fo = 4
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(fo)
	cU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[77])))
	if cU != 0 {
		goto aU
	}
	*(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[78]))) = -536561674348424
	*(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[79]))) = -536561674348440
	*(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[80]))) = -536561674348456
	*(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[81]))) = -536561674350296
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[82]))) = 4
	*(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[83]))) = 4506210967486468
	bi = 4697256953968066560
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bi
	bj = 72
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bj
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d3
	Fn721(m, b+848, b+64, 1049064, b+48)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
aV:
	d4 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d5
	d6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b))) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d9
	Fn494(m, l0, b+32, b+16, b)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	goto c
aP:
	dQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = dR
	fE = *(*float64)(unsafe.Add(a, uint32(l3)))
	dS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	cC = b + 752
	e3 = 2
	cD = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(cD<<1)+uint32(_consts[3]))))
	aJ = cD * 12
	R = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[4])))
	e4 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[5])))
	if uint32(e4) <= uint32(R) {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[4]))) = R + cE
	e5 = *(*int32)(unsafe.Add(a, _consts[6]))
	e6 = 7
	*(*uint8)(unsafe.Add(a, uint32(e5+int32(uint32(R)>>4)))) = uint8(e6)
	S = R
aX:
	*(*int64)(unsafe.Add(a, uint32(cC)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(cC))) = base.F64_convert_i32_u(S)
	e8 = 0
	e9 = *(*int32)(unsafe.Add(a, _consts[1]))
	T = e9 + S
	*(*uint16)(unsafe.Add(a, uint32(T)+2)) = uint16(e3)
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(e8)
	*(*int64)(unsafe.Add(a, uint32(T)+4)) = 65536
	cF = S + 16
	cG = 2147483647
	if uint32(cF) < uint32(cG) {
		goto aY
	}
	cH = cG
aZ:
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = cH
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	fF = *(*float64)(unsafe.Add(a, uint32(b)+752))
	U = z + base.I32_trunc_sat_f64_u(fF)
	*(*uint8)(unsafe.Add(a, uint32(U)+16)) = uint8(dS)
	*(*float64)(unsafe.Add(a, uint32(U)+24)) = fE
	fa = 1
	*(*uint16)(unsafe.Add(a, uint32(U))) = uint16(fa)
	cI = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[84])))
	if cI != 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[85]))) = 2
	*(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[86]))) = 4506073528532992
	a8 = 4661551069770285056
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a8
	a9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = a9
	cJ = b + 160
	g = *(*float64)(unsafe.Add(a, uint32(cJ)))
	ba = *(*int64)(unsafe.Add(a, uint32(cJ)+8))
	bb = ba + -1
	if 3 < uint64(bb) {
		goto k
	}
	switch base.I32_wrap_i64(bb) {
	default:
	case 1, 2:
		goto k
	case 3:
		goto a1
	}
	bc = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(bc) {
		goto a2
	}
	bd = bc
a3:
	C = bd
y:
	cN = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[86]))) = 1
	if C == 0 {
		goto a4
	}
	bf = C
a5:
	*(*int64)(unsafe.Add(a, uint32(cN)+uint32(_consts[87]))) = bf
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[86]))) = 1
	bg = 4697256816529113088
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bg
	bh = 72
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bh
	dT = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dU
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bg
	Fn721(m, b+848, b+144, 1048992, b+128)
	a = m.M
	fd = m.ExcPending
	if fd != 0 {
		goto a
	}
a6:
	dV = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dW
	dX = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d0
	Fn494(m, l0, b+112, b+96, b+80)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	goto c
aW:
	e7 = Fn1760(m, cE, 7)
	a = m.M
	S = e7
	goto aX
aY:
	cH = cF
	goto aZ
a0:
	*(*uint16)(unsafe.Add(a, uint32(U)+6)) = uint16(cI)
	goto a6
k:
	C = ba<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto y
a1:
	if base.F64_ge(g, float64(0)) == 0 {
		goto a7
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto k
	}
a7:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto z
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto z
	}
	cM = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
a8:
	C = base.I64_extend_i32_u(cM) | -2212217395085312
	goto y
a2:
	bd = 9221120237041090560
	goto a3
z:
	fb = 0
	cK = Fn1738(m, fb, 4)
	a = m.M
	fc = *(*int32)(unsafe.Add(a, _consts[1]))
	aK = cK + fc
	be = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(aK)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(aK))) = base.F64_lt(g, float64(0))
	if uint64(be) < 4294967296 {
		goto a9
	}
	cL = 2
ba:
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = cL
	cM = cK
	goto a8
a9:
	cL = 1
	goto ba
a4:
	bf = -2243003720663040
	goto a5
aQ:
	fj = Fn1760(m, cQ, 7)
	a = m.M
	W = fj
	goto aR
aS:
	cT = cR
	goto aT
aU:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(cU)
	goto aV
}
func Fn587(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, a4, g, fa, fb, fc, fd, fe, ci, ff, fg, fh, cj, ck, fi, fj int64
	var cl, fk, fl, cm, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, cn, fw int64
	var fx, co, a5, fy, fz, cp, cq, a6, cr, a7, cs, ct, ad, cu, cv, cw int64
	var fA, fB, fC, cx, a8, fD, fE, cy, cz, a9, cA, ba, cB, cC, ae, cD int64
	var cE, cF, fF, cG, cH, cI, fG, cJ, fH, fI, fJ, fK, fL, fM, fN, fO int64
	var fP, fQ, cK, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, cL, bb, f1 int64
	var f2, cM, cN, bc, cO, bd, cP, cQ, af, cR, cS, cT, f3, f4, f5, cU int64
	var be, f6, f7, cV, cW, bf, cX, bg, cY, cZ, ag, c0, c1, c2, f8, c3 int64
	var n, c4, f9, ga, gb, gc, gd, c5, ge, gf, gg, gh, c6, bh, gi, gj int64
	var c7, c8, bi, c9, bj, da, db, ah, dc, dd, de, gk, gl, gm, df, bk int64
	var gn, gp, dg, dh, bl, di, bm, dj, dk, ai, dl, dm, dn, gq, do, o int64
	var dp, gr, gs, gt, gu, gv, dq, gw, gx, gy, gz, L int64
	var gA, b, bn, gB, dr, gC, gD, gE, ds, dt, gF, du, aj, gG, ak, al int32
	var dv, N, dw, dx, O, bo, gH, bp, bq, gI, dy, dz, gJ, gK, gL, gM int32
	var c, br, bs, dA, dB, gN, dC, am, gO, an, ao, dD, P, dE, dF, Q int32
	var bt, gP, bu, bv, gQ, dG, f, dH, dI, bw, dJ, dK, bx, by, ap, dL int32
	var aq, ar, dM, gR, dN, dO, bz, as, gS, gT, gU, gV, h, dP, dQ, at int32
	var dR, dS, dT, au, gW, w, R, gX, gY, gZ, bA, g0, av, bB, x, g1 int32
	var g2, g3, g4, g5, bC, g6, g7, g8, g9, dU, aw, bD, y, ha, hb, hc int32
	var hd, he, z, S, hf, hg, hh, bE, hi, ax, bF, A, hj, hk, hl, hm int32
	var hn, bG, ho, hp, hq, hr, T, dV, ay, bH, az, dW, B, hs, bI, ht int32
	var dX, dY, aA, hu, dZ, d0, hv, d1, aB, hw, aC, aD, d2, U, d3, d4 int32
	var V, bJ, hx, bK, bL, hy, d5, bM, hz, bN, aE, C, d6, d7, hA, D int32
	var W, hB, hC, hD, bO, hE, d8, bP, aF, hF, hG, d9, hH, hI, hJ, hK int32
	var ea, eb, bQ, aG, hL, hM, hN, ec, hO, E, X, hP, hQ, hR, bR, hS int32
	var ed, bS, aH, hT, hU, ee, hV, hW, hX, hY, F, ef, eg, bT, p, Y int32
	var eh, q, Z, hZ, h0, h1, ei, h2, ej, bU, aI, ek, el, h3, h4, em int32
	var en, eo, h5, G, aa, h6, h7, h8, bV, h9, ep, bW, aJ, ia, ib, eq int32
	var ic, id, ie, ig, er, es, bX, aK, ih, ii, ij, et, ik, H, ab, il int32
	var im, in, bY, io, eu, bZ, aL, ip, iq, ev, ir, is, it, iu, I, ew int32
	var ex, ey, b0, b1, ez, aM, r, s, b2, eA, b3, aN, aO, aP, iv, eB int32
	var iw, eC, ix, iy, b4, b5, b6, b7, eD, iz, eE, eF, t, u, iA, iB int32
	var iC, eG, iD, eH, b8, v, iE, eI, eJ, b9, ca, eK, aQ, aR, aS, iF int32
	var eL, iG, eM, iH, iI, cb, cc, cd, ce, eN, iJ, eO, eP, eQ, eR int32
	var iK, eS, aT, iL, aU, i, eT, iM, J, cf, eU, eV, aV, eW, eX, d float64
	var eY, iN, aW, iO, aX, j, k, K, cg, eZ, aY, e0, ch, iP, aZ, iQ float64
	var a0, l, e1, a1, e2, e3, e4, e5, a2, iR, e6, e7, e8, a3, iS, iT float64
	var e9, ac float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gY, g6, g9, hg, ho, hr, hC, hH, hK, hQ, hV, hY, h7, ic, ig, im
	_, _ = ir, iu
	e = 0
	gA = m.G0
	b = gA - 528
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	a4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a4 == e {
		goto u
	}
	if a4 != 7 {
		goto Z
	}
	iK = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(iK) == 0 {
		goto u
	}
Z:
	bn = base.I32_wrap_i64(a4)
	if uint32(bn+-1) < 2 {
		goto v
	}
	if bn == 195 {
		goto v
	}
	if bn != 67 {
		goto aa
	}
v:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	fa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = fb
	Fn896(m, b+480, b+320, b+304, b+288)
	a = m.M
	gB = m.ExcPending
	if gB != 0 {
		goto a
	}
ab:
	fe = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fe
	ci = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ci
	eS = *(*float64)(unsafe.Add(a, uint32(b)+464))
	dr = base.I32_wrap_i64(ci)
	if dr != 72 {
		goto ac
	}
	gC = *(*int32)(unsafe.Add(a, _consts[1]))
	gD = *(*int32)(unsafe.Add(a, uint32(gC+base.I32_trunc_sat_f64_u(eS))))
	d = base.F64_convert_i32_u(gD)
b:
	cm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = 4674799085373358080
	gL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if gL == 0 {
		goto ad
	}
	fm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if fm&4294967167 != 67 {
		goto ae
	}
	fn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fo
af:
	fr = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fs
ad:
	eY = float64(0)
	if base.F64_eq(d, eY) != 0 {
		L = cm
		ac = eY
		goto c
	}
	if base.F64_gt(d, float64(2.147483647e+09)) != 0 {
		goto ag
	}
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	iN = *(*float64)(unsafe.Add(a, uint32(b)+448))
	br = base.I32_trunc_sat_f64_u(iN)
	bs = c + br
	dA = *(*int32)(unsafe.Add(a, uint32(bs)))
	if dA != -1 {
		f = dA
		goto ah
	}
	ft = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fu
	dB = b + 192
	aW = float64(0)
	gN = 0
	dC = *(*int32)(unsafe.Add(a, _consts[1]))
	iO = *(*float64)(unsafe.Add(a, uint32(dB)))
	am = dC + base.I32_trunc_sat_f64_u(iO)
	gO = *(*int32)(unsafe.Add(a, uint32(am)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(dC+(gO-an)+-4)))
	if ao < gN {
		j = aW
		goto d
	}
	dD = *(*int32)(unsafe.Add(a, uint32(am)))
	if -1 < dD {
		bv = dD
		goto w
	}
	fv = *(*int64)(unsafe.Add(a, uint32(dB)+8))
	P = base.I32_wrap_i64(fv)
	if 83 <= P {
		goto ai
	}
	Q = 1
j:
	bt = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if -1 < bt {
		goto aj
	}
	if ao < an {
		j = aW
		goto d
	}
	aX = base.F64_floor(base.F64_div(base.F64_convert_i32_s(ao-an), base.F64_convert_i32_u(Q)))
	if base.F64_gt(aX, float64(-2.147483649e+09)) == 0 {
		goto x
	}
	if base.F64_lt(aX, float64(2.147483648e+09)) == 0 {
		goto x
	}
	bu = base.I32_trunc_sat_f64_s(aX)
ak:
	if bu < 0 {
		j = aW
		goto d
	}
	bv = bu
w:
	j = base.F64_convert_i32_u(bv)
d:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto y
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto y
	}
	dG = base.I32_trunc_sat_f64_s(j)
al:
	f = dG
ah:
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 1
	if base.F64_gt(d, float64(1)) != 0 {
		goto am
	}
	k = float64(0)
an:
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = k
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto z
	}
	bw = base.I32_trunc_sat_f64_s(k)
ao:
	cn = int64(*(*uint32)(unsafe.Add(a, uint32(b)+456)))
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto A
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto A
	}
	bx = base.I32_trunc_sat_f64_s(d)
ap:
	by = 0
	if by < bx {
		goto aq
	}
	ap = by
ar:
	dL = 4
	if dL < ap {
		goto as
	}
	aq = dL
at:
	if 16777217 <= ap {
		goto au
	}
	ar = aq << 3
	dM = ar + 16
	if uint32(dM) < 8193 {
		goto av
	}
	gR = Fn1760(m, dM, 72)
	a = m.M
	h = gR
B:
	dP = 0
	dQ = *(*int32)(unsafe.Add(a, _consts[1]))
	at = dQ + h
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = dP
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = aq
	dR = h + 16
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = dR
	*(*int32)(unsafe.Add(a, uint32(at))) = by
	if ar == dP {
		goto aw
	}
	base.MemoryFill(m, dQ+dR, int32(0), ar)
aw:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(h)
	K = base.F64_mul(d, float64(4))
	if base.F64_gt(K, float64(-2.147483649e+09)) == 0 {
		goto C
	}
	if base.F64_lt(K, float64(2.147483648e+09)) == 0 {
		goto C
	}
	au = base.I32_trunc_sat_f64_s(K)
ax:
	if uint32(au) < 8193 {
		goto ay
	}
	gW = m.G0
	w = gW - 32
	m.G0 = w
	R = au
D:
	gX = *(*int32)(unsafe.Add(a, _consts[34]))
	if gX != 0 {
		goto az
	}
	Fn1762(m)
	a = m.M
	goto D
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	*(*float64)(unsafe.Add(a, uint32(l0))) = ac
	m.G0 = b + 528
	return
aA:
	em = C << 1
	en = em + 6
	if uint32(en) < 8193 {
		goto aB
	}
	eo = 67
	h5 = m.G0
	G = h5 - 32
	m.G0 = G
	aa = en
E:
	h6 = *(*int32)(unsafe.Add(a, _consts[34]))
	if h6 != 0 {
		goto aC
	}
	Fn1762(m)
	a = m.M
	goto E
u:
	Fn1758(m, 42, 5200)
	a = m.M
	h4 = m.ExcPending
	if h4 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	fc = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fd
	goto ab
a:
	return
ac:
	if 11 < uint32(dr+-80) {
		goto aD
	}
	gE = *(*int32)(unsafe.Add(a, _consts[1]))
	ds = *(*int32)(unsafe.Add(a, uint32(gE+base.I32_trunc_sat_f64_u(eS))))
	if ds != -1 {
		dz = ds
		goto aE
	}
	ff = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = fg
	dt = b + 224
	aT = float64(0)
	gF = 0
	du = *(*int32)(unsafe.Add(a, _consts[1]))
	iL = *(*float64)(unsafe.Add(a, uint32(dt)))
	aj = du + base.I32_trunc_sat_f64_u(iL)
	gG = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	al = *(*int32)(unsafe.Add(a, uint32(du+(gG-ak)+-4)))
	if al < gF {
		i = aT
		goto e
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if -1 < dv {
		bq = dv
		goto F
	}
	fh = *(*int64)(unsafe.Add(a, uint32(dt)+8))
	N = base.I32_wrap_i64(fh)
	if 83 <= N {
		goto aF
	}
	O = 1
k:
	bo = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if -1 < bo {
		goto aG
	}
	if al < ak {
		i = aT
		goto e
	}
	aU = base.F64_floor(base.F64_div(base.F64_convert_i32_s(al-ak), base.F64_convert_i32_u(O)))
	if base.F64_gt(aU, float64(-2.147483649e+09)) == 0 {
		goto G
	}
	if base.F64_lt(aU, float64(2.147483648e+09)) == 0 {
		goto G
	}
	bp = base.I32_trunc_sat_f64_s(aU)
aH:
	if bp < 0 {
		i = aT
		goto e
	}
	bq = bp
F:
	i = base.F64_convert_i32_u(bq)
e:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto H
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto H
	}
	dy = base.I32_trunc_sat_f64_s(i)
aI:
	dz = dy
aE:
	d = base.F64_convert_i32_s(dz)
	goto b
aD:
	cj = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cj
	ck = 195
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ck
	fi = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = fj
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ck
	Fn789(m, b+512, b+272, b+256)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	eT = *(*float64)(unsafe.Add(a, uint32(b)+512))
	cl = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cl
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = eT
	if base.I32_wrap_i64(cl) == 1 {
		J = eT
		goto aJ
	}
	fk = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = fl
	Fn477(m, b+512, b+240)
	a = m.M
	gK = m.ExcPending
	if gK != 0 {
		goto a
	}
	iM = *(*float64)(unsafe.Add(a, uint32(b)+512))
	J = iM
aJ:
	cf = float64(0)
	if base.F64_gt(J, cf)|base.F64_lt(J, cf) != 1 {
		d = cf
		goto b
	}
	if base.F64_eq(base.F64_abs(J), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		aV = J
		goto aK
	}
	eU = float64(0)
	eV = base.F64_trunc(J)
	if base.F64_eq(eV, eU) != 0 {
		d = eU
		goto b
	}
	aV = eV
aK:
	eW = float64(0)
	if base.F64_le(aV, eW) != 0 {
		d = eW
		goto b
	}
	eX = float64(9.007199254740991e+15)
	if base.F64_gt(aV, eX) != 0 {
		d = eX
		goto b
	}
	d = aV
	goto b
aF:
	if !(85 <= uint32(N)) {
		O = 2
		goto k
	}
	if !(87 <= uint32(N)) {
		O = 4
		goto k
	}
	if N == 90 {
		goto aL
	}
	dw = 8
aM:
	if N == 89 {
		goto aN
	}
	dx = dw
aO:
	O = dx
	goto k
aL:
	dw = 4
	goto aM
aN:
	dx = 2
	goto aO
G:
	gH = Fn1747(m, aU)
	a = m.M
	bp = gH
	goto aH
aG:
	if bo*O+ak <= al {
		bq = bo
		goto F
	}
	i = aT
	goto e
H:
	gI = Fn1747(m, i)
	a = m.M
	dy = gI
	goto aI
ae:
	fp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = fq
	Fn694(m, b+512, b+208)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	goto af
ag:
	Fn1758(m, 45, 33232)
	a = m.M
	h3 = m.ExcPending
	if h3 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	if !(85 <= uint32(P)) {
		Q = 2
		goto j
	}
	if !(87 <= uint32(P)) {
		Q = 4
		goto j
	}
	if P == 90 {
		goto aP
	}
	dE = 8
aQ:
	if P == 89 {
		goto aR
	}
	dF = dE
aS:
	Q = dF
	goto j
aP:
	dE = 4
	goto aQ
aR:
	dF = 2
	goto aS
x:
	gP = Fn1747(m, aX)
	a = m.M
	bu = gP
	goto ak
aj:
	if bt*Q+an <= ao {
		bv = bt
		goto w
	}
	j = aW
	goto d
y:
	gQ = Fn1747(m, j)
	a = m.M
	dG = gQ
	goto al
am:
	k = base.F64_mul(base.F64_add(d, float64(-1)), base.F64_convert_i32_s(f))
	goto an
z:
	if base.F64_lt(k, float64(0)) != 0 {
		goto aT
	}
	dH = 2147483647
aU:
	if base.F64_ne(k, k) != 0 {
		goto aV
	}
	dI = dH
aW:
	bw = dI
	goto ao
aT:
	dH = -2147483648
	goto aU
aV:
	dI = 0
	goto aW
A:
	if base.F64_lt(d, float64(0)) != 0 {
		goto aX
	}
	dJ = 2147483647
aY:
	if base.F64_ne(d, d) != 0 {
		goto aZ
	}
	dK = dJ
a0:
	bx = dK
	goto ap
aX:
	dJ = -2147483648
	goto aY
aZ:
	dK = 0
	goto a0
aq:
	ap = bx
	goto ar
as:
	aq = ap
	goto at
au:
	Fn1827(m, base.I64_extend_i32_u(aq))
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ar+23)>>3))+uint32(_consts[88]))))
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(dN<<1)+uint32(_consts[3]))))
	bz = dN * 12
	as = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[4])))
	gS = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[5])))
	if !(uint32(gS) <= uint32(as)) {
		*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[4]))) = as + dO
		gT = *(*int32)(unsafe.Add(a, _consts[6]))
		gU = 72
		*(*uint8)(unsafe.Add(a, uint32(gT+int32(uint32(as)>>4)))) = uint8(gU)
		h = as
		goto B
	}
	gV = Fn1760(m, dO, 72)
	a = m.M
	h = gV
	goto B
C:
	if base.F64_lt(K, float64(0)) != 0 {
		goto a1
	}
	dS = 2147483647
a2:
	if base.F64_ne(K, K) != 0 {
		goto a3
	}
	dT = dS
a4:
	au = dT
	goto ax
a1:
	dS = -2147483648
	goto a2
a3:
	dT = 0
	goto a4
f:
	if cn == 195 {
		goto a5
	}
	cg = float64(0)
a6:
	dV = 2147483647
	if uint32(T) < uint32(dV) {
		goto a7
	}
	ay = dV
a8:
	if base.F64_gt(d, float64(0)) == 0 {
		e3 = cg
		C = bw
		goto a9
	}
	bH = 0
	eZ = float64(0)
	aY = cg
	az = bw
ba:
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = eZ
	cG = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cH
	cI = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cG
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cI
	fG = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = fG
	dW = bH + 1
	if dW < bH {
		goto bb
	}
	B = dW
bc:
	Fn792(m, b+512, b+176, b+160)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto a
	}
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	bI = base.I32_wrap_i64(cJ)
	if bI != 0 {
		goto bd
	}
	bN = 0
	a1 = aY
	aE = az
I:
	*(*int32)(unsafe.Add(a, uint32(c+ay+B<<2+-4))) = bN
	e2 = base.F64_convert_i32_s(B)
	if base.F64_gt(d, e2) != 0 {
		bH = B
		eZ = e2
		aY = a1
		az = aE
		goto ba
	}
	e3 = a1
	C = aE
a9:
	if base.F64_eq(e3, float64(0)) != 0 {
		goto aA
	}
	d6 = C + 6
	if uint32(d6) < 8193 {
		goto be
	}
	d7 = 195
	hA = m.G0
	D = hA - 32
	m.G0 = D
	W = d6
J:
	hB = *(*int32)(unsafe.Add(a, _consts[34]))
	if hB != 0 {
		goto bf
	}
	Fn1762(m)
	a = m.M
	goto J
ay:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(au+7)>>3))+uint32(_consts[88]))))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(dU<<1)+uint32(_consts[3]))))
	bD = dU * 12
	y = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[4])))
	ha = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[5])))
	if uint32(ha) <= uint32(y) {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[4]))) = y + aw
	hb = 0
	hc = *(*int32)(unsafe.Add(a, _consts[6]))
	hd = 254
	*(*uint8)(unsafe.Add(a, uint32(hc+int32(uint32(y)>>4)))) = uint8(hd)
	if aw == hb {
		T = y
		goto f
	}
	base.MemoryFill(m, c+y, int32(0), aw)
	T = y
	goto f
bh:
	T = bC
	goto f
bi:
	g6 = 0
	g7 = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(w+16))) = g7
	*(*int32)(unsafe.Add(a, uint32(w))) = R
	fA = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = int64(uint64(fA) >> 20)
	g8 = *(*int32)(unsafe.Add(a, _consts[91]))
	g9 = Fn1732(m, g8, 33561946, w)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = w + 32
	goto bh
bj:
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[4]))) = x + av
	g2 = *(*int32)(unsafe.Add(a, _consts[6]))
	g3 = -2
	*(*uint8)(unsafe.Add(a, uint32(g2+int32(uint32(x)>>4)))) = uint8(g3)
	if av == 0 {
		bC = x
		goto l
	}
	g4 = 0
	g5 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, g5+x, g4, av)
	bC = x
	goto l
az:
	gY = 0
	fw = *(*int64)(unsafe.Add(a, _consts[92]))
	fx = *(*int64)(unsafe.Add(a, _consts[93]))
	co = fw + fx
	a5 = int64(*(*uint32)(unsafe.Add(a, _consts[94])))
	fy = *(*int64)(unsafe.Add(a, _consts[95]))
	if fy < 51 {
		a7 = a5
		goto bk
	}
	fz = *(*int64)(unsafe.Add(a, _consts[96]))
	cp = fz << 1
	cq = 134217728
	if cp < cq {
		goto bl
	}
	a6 = cq
bm:
	if a5 < a6 {
		goto bn
	}
	cr = a5
bo:
	a7 = cr
bk:
	cs = 134217728
	ct = int64(*(*uint32)(unsafe.Add(a, _consts[89])))
	if uint64(ct) < uint64(cs) {
		goto bp
	}
	ad = 0
bq:
	cu = 1048576
	if uint64(cu) < uint64(ad) {
		goto br
	}
	cv = cu
bs:
	if uint64(ad) < uint64(a7) {
		goto bt
	}
	cw = a7
bu:
	if co < cw {
		goto bv
	}
	*(*int64)(unsafe.Add(a, _consts[92])) = 0
	Fn1781(m, co)
	a = m.M
bv:
	if uint32(R) < 8193 {
		goto bw
	}
	gZ = Fn1782(m, R, 0)
	a = m.M
	bC = gZ
	goto l
bl:
	a6 = cp
	goto bm
bn:
	cr = a6
	goto bo
bp:
	ad = int64(uint64(cs-ct) >> 2)
	goto bq
br:
	cv = ad
	goto bs
bt:
	cw = cv
	goto bu
bw:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(R+7)>>3))+uint32(_consts[88]))))
	g0 = Fn1780(m, bA)
	a = m.M
	if g0 == 0 {
		goto bi
	}
	av = int32(*(*uint16)(unsafe.Add(a, uint32(bA<<1)+uint32(_consts[3]))))
	bB = bA * 12
	x = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[4])))
	g1 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[5])))
	if uint32(g1) <= uint32(x) {
		R = av
		goto D
	}
	goto bj
bg:
	he = m.G0
	z = he - 32
	m.G0 = z
	S = aw
K:
	hf = *(*int32)(unsafe.Add(a, _consts[34]))
	if hf != 0 {
		goto bx
	}
	Fn1762(m)
	a = m.M
	goto K
by:
	T = bG
	goto f
bz:
	ho = 0
	hp = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(z+16))) = hp
	*(*int32)(unsafe.Add(a, uint32(z))) = S
	fF = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = int64(uint64(fF) >> 20)
	hq = *(*int32)(unsafe.Add(a, _consts[91]))
	hr = Fn1732(m, hq, 33561946, z)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = z + 32
	goto by
bA:
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[4]))) = A + ax
	hk = *(*int32)(unsafe.Add(a, _consts[6]))
	hl = -2
	*(*uint8)(unsafe.Add(a, uint32(hk+int32(uint32(A)>>4)))) = uint8(hl)
	if ax == 0 {
		bG = A
		goto m
	}
	hm = 0
	hn = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, hn+A, hm, ax)
	bG = A
	goto m
bx:
	hg = 0
	fB = *(*int64)(unsafe.Add(a, _consts[92]))
	fC = *(*int64)(unsafe.Add(a, _consts[93]))
	cx = fB + fC
	a8 = int64(*(*uint32)(unsafe.Add(a, _consts[94])))
	fD = *(*int64)(unsafe.Add(a, _consts[95]))
	if fD < 51 {
		ba = a8
		goto bB
	}
	fE = *(*int64)(unsafe.Add(a, _consts[96]))
	cy = fE << 1
	cz = 134217728
	if cy < cz {
		goto bC
	}
	a9 = cz
bD:
	if a8 < a9 {
		goto bE
	}
	cA = a8
bF:
	ba = cA
bB:
	cB = 134217728
	cC = int64(*(*uint32)(unsafe.Add(a, _consts[89])))
	if uint64(cC) < uint64(cB) {
		goto bG
	}
	ae = 0
bH:
	cD = 1048576
	if uint64(cD) < uint64(ae) {
		goto bI
	}
	cE = cD
bJ:
	if uint64(ae) < uint64(ba) {
		goto bK
	}
	cF = ba
bL:
	if cx < cF {
		goto bM
	}
	*(*int64)(unsafe.Add(a, _consts[92])) = 0
	Fn1781(m, cx)
	a = m.M
bM:
	if uint32(S) < 8193 {
		goto bN
	}
	hh = Fn1782(m, S, 0)
	a = m.M
	bG = hh
	goto m
bC:
	a9 = cy
	goto bD
bE:
	cA = a9
	goto bF
bG:
	ae = int64(uint64(cB-cC) >> 2)
	goto bH
bI:
	cE = ae
	goto bJ
bK:
	cF = cE
	goto bL
bN:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(S+7)>>3))+uint32(_consts[88]))))
	hi = Fn1780(m, bE)
	a = m.M
	if hi == 0 {
		goto bz
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(bE<<1)+uint32(_consts[3]))))
	bF = bE * 12
	A = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[4])))
	hj = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[5])))
	if uint32(hj) <= uint32(A) {
		S = ax
		goto K
	}
	goto bA
a5:
	cg = float64(1)
	goto a6
a7:
	ay = T
	goto a8
bb:
	B = 2147483647
	goto bc
bd:
	e0 = *(*float64)(unsafe.Add(a, uint32(b)+512))
	if base.B2i32(base.I32_trunc_sat_f64_u(e0) != 0)|base.B2i32(bI != 7) == 0 {
		bN = 0
		a1 = aY
		aE = az
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cJ
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = e0
	if bI&-129 != 67 {
		goto bO
	}
	fH = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = fI
bP:
	fL = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = fM
	dX = B + -1
	ch = base.F64_convert_i32_s(dX)
	if 0 < B {
		aA = dX
		goto bQ
	}
	if base.F64_gt(ch, float64(0)) != 0 {
		goto bR
	}
	dY = 0
bS:
	aA = dY
bQ:
	if 2147483646 < uint32(aA) {
		goto L
	}
	if base.F64_ne(ch, base.F64_convert_i32_u(aA)) != 0 {
		goto L
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fO
	Fn1834(m, h, aA, b+80)
	a = m.M
	fP = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fQ
bT:
	iP = *(*float64)(unsafe.Add(a, uint32(b)+384))
	dZ = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(iP))))
	if dZ != -1 {
		bM = dZ
		goto bU
	}
	fW = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fX
	d0 = b + 64
	aZ = float64(0)
	hv = 0
	d1 = *(*int32)(unsafe.Add(a, _consts[1]))
	iQ = *(*float64)(unsafe.Add(a, uint32(d0)))
	aB = d1 + base.I32_trunc_sat_f64_u(iQ)
	hw = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(d1+(hw-aC)+-4)))
	if aD < hv {
		l = aZ
		goto g
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if -1 < d2 {
		bL = d2
		goto M
	}
	fY = *(*int64)(unsafe.Add(a, uint32(d0)+8))
	U = base.I32_wrap_i64(fY)
	if 83 <= U {
		goto bV
	}
	V = 1
n:
	bJ = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	if -1 < bJ {
		goto bW
	}
	if aD < aC {
		l = aZ
		goto g
	}
	a0 = base.F64_floor(base.F64_div(base.F64_convert_i32_s(aD-aC), base.F64_convert_i32_u(V)))
	if base.F64_gt(a0, float64(-2.147483649e+09)) == 0 {
		goto N
	}
	if base.F64_lt(a0, float64(2.147483648e+09)) == 0 {
		goto N
	}
	bK = base.I32_trunc_sat_f64_s(a0)
bX:
	if bK < 0 {
		l = aZ
		goto g
	}
	bL = bK
M:
	l = base.F64_convert_i32_u(bL)
g:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto O
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto O
	}
	d5 = base.I32_trunc_sat_f64_s(l)
bY:
	bM = d5
bU:
	hz = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if hz == 195 {
		goto bZ
	}
	e1 = float64(0)
b0:
	bN = bM
	a1 = e1
	aE = bM + az
	goto I
bO:
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = fK
	Fn694(m, b+496, b+144)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto a
	}
	goto bP
bR:
	dY = -1
	goto bS
L:
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = ch
	cK = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = cK
	fR = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cK
	fT = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fV
	Fn794(m, b+432, b+128, b+112, b+96)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto a
	}
	goto bT
bV:
	if !(85 <= uint32(U)) {
		V = 2
		goto n
	}
	if !(87 <= uint32(U)) {
		V = 4
		goto n
	}
	if U == 90 {
		goto b1
	}
	d3 = 8
b2:
	if U == 89 {
		goto b3
	}
	d4 = d3
b4:
	V = d4
	goto n
b1:
	d3 = 4
	goto b2
b3:
	d4 = 2
	goto b4
N:
	hx = Fn1747(m, a0)
	a = m.M
	bK = hx
	goto bX
bW:
	if bJ*V+aC <= aD {
		bL = bJ
		goto M
	}
	l = aZ
	goto g
O:
	hy = Fn1747(m, l)
	a = m.M
	d5 = hy
	goto bY
bZ:
	e1 = aY
	goto b0
o:
	*(*int32)(unsafe.Add(a, uint32(c+F))) = C
	e4 = float64(0)
	e5 = base.F64_convert_i32_u(F)
	c3 = 195
	if base.F64_gt(d, e4) == 0 {
		L = c3
		ac = e5
		goto c
	}
	ef = 2147483647
	if uint32(F) < uint32(ef) {
		goto b5
	}
	eg = ef
b6:
	bT = c + h
	p = 0
	a2 = e4
	Y = eg
b7:
	if p < 1 {
		goto b8
	}
	if f == 0 {
		goto b9
	}
	base.MemoryCopy(m, c+Y+4, bs+4, f)
b9:
	q = p
	Z = Y + f
P:
	if 2147483646 < uint32(q) {
		goto Q
	}
	if base.F64_ne(a2, base.F64_convert_i32_u(q)) != 0 {
		goto Q
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bT)))
	if uint32(hZ) <= uint32(q) {
		goto p
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	if uint32(h0) <= uint32(q) {
		goto p
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	n = *(*int64)(unsafe.Add(a, uint32(c+h1+q<<3)))
	if n == 0 {
		goto p
	}
	if 18444492273895866367 < uint64(n) {
		goto ca
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = n
q:
	ge = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gf
cb:
	ej = p + 1
	if ej < p {
		goto cc
	}
	bU = ej
cd:
	aI = *(*int32)(unsafe.Add(a, uint32(c+ay+p<<2)))
	if aI == 0 {
		el = Z
		goto ce
	}
	if aI == 0 {
		goto cf
	}
	ek = 4
	iR = *(*float64)(unsafe.Add(a, uint32(b)+432))
	base.MemoryCopy(m, c+Z+ek, c+base.I32_trunc_sat_f64_u(iR)+ek, aI)
cf:
	el = aI + Z
ce:
	e6 = base.F64_convert_i32_s(bU)
	if base.F64_gt(d, e6) != 0 {
		p = bU
		a2 = e6
		Y = el
		goto b7
	}
	L = c3
	ac = e5
	goto c
be:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(C+13)>>3))+uint32(_consts[88]))))
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(ea<<1)+uint32(_consts[3]))))
	bQ = ea * 12
	aG = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[4])))
	hL = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[5])))
	if uint32(hL) <= uint32(aG) {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[4]))) = aG + eb
	hM = *(*int32)(unsafe.Add(a, _consts[6]))
	hN = 195
	*(*uint8)(unsafe.Add(a, uint32(hM+int32(uint32(aG)>>4)))) = uint8(hN)
	F = aG
	goto o
ch:
	F = d9
	goto o
ci:
	hH = 0
	hI = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(D+16))) = hI
	*(*int32)(unsafe.Add(a, uint32(D))) = W
	f3 = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = int64(uint64(f3) >> 20)
	hJ = *(*int32)(unsafe.Add(a, _consts[91]))
	hK = Fn1732(m, hJ, 33561946, D)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	m.G0 = D + 32
	goto ch
cj:
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[4]))) = aF + d8
	hG = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(hG+int32(uint32(aF)>>4)))) = uint8(d7)
	d9 = aF
	goto R
bf:
	hC = 0
	fZ = *(*int64)(unsafe.Add(a, _consts[92]))
	f0 = *(*int64)(unsafe.Add(a, _consts[93]))
	cL = fZ + f0
	bb = int64(*(*uint32)(unsafe.Add(a, _consts[94])))
	f1 = *(*int64)(unsafe.Add(a, _consts[95]))
	if f1 < 51 {
		bd = bb
		goto ck
	}
	f2 = *(*int64)(unsafe.Add(a, _consts[96]))
	cM = f2 << 1
	cN = 134217728
	if cM < cN {
		goto cl
	}
	bc = cN
cm:
	if bb < bc {
		goto cn
	}
	cO = bb
co:
	bd = cO
ck:
	cP = 134217728
	cQ = int64(*(*uint32)(unsafe.Add(a, _consts[89])))
	if uint64(cQ) < uint64(cP) {
		goto cp
	}
	af = 0
cq:
	cR = 1048576
	if uint64(cR) < uint64(af) {
		goto cr
	}
	cS = cR
cs:
	if uint64(af) < uint64(bd) {
		goto ct
	}
	cT = bd
cu:
	if cL < cT {
		goto cv
	}
	*(*int64)(unsafe.Add(a, _consts[92])) = 0
	Fn1781(m, cL)
	a = m.M
cv:
	if uint32(W) < 8193 {
		goto cw
	}
	hD = Fn1782(m, W, d7)
	a = m.M
	d9 = hD
	goto R
cl:
	bc = cM
	goto cm
cn:
	cO = bc
	goto co
cp:
	af = int64(uint64(cP-cQ) >> 2)
	goto cq
cr:
	cS = af
	goto cs
ct:
	cT = cS
	goto cu
cw:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(W+7)>>3))+uint32(_consts[88]))))
	hE = Fn1780(m, bO)
	a = m.M
	if hE == 0 {
		goto ci
	}
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(bO<<1)+uint32(_consts[3]))))
	bP = bO * 12
	aF = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[4])))
	hF = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[5])))
	if uint32(hF) <= uint32(aF) {
		W = d8
		goto J
	}
	goto cj
cg:
	ec = 195
	hO = m.G0
	E = hO - 32
	m.G0 = E
	X = eb
S:
	hP = *(*int32)(unsafe.Add(a, _consts[34]))
	if hP != 0 {
		goto cx
	}
	Fn1762(m)
	a = m.M
	goto S
cy:
	F = ee
	goto o
cz:
	hV = 0
	hW = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(E+16))) = hW
	*(*int32)(unsafe.Add(a, uint32(E))) = X
	f8 = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = int64(uint64(f8) >> 20)
	hX = *(*int32)(unsafe.Add(a, _consts[91]))
	hY = Fn1732(m, hX, 33561946, E)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	m.G0 = E + 32
	goto cy
cA:
	*(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[4]))) = aH + ed
	hU = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(hU+int32(uint32(aH)>>4)))) = uint8(ec)
	ee = aH
	goto T
cx:
	hQ = 0
	f4 = *(*int64)(unsafe.Add(a, _consts[92]))
	f5 = *(*int64)(unsafe.Add(a, _consts[93]))
	cU = f4 + f5
	be = int64(*(*uint32)(unsafe.Add(a, _consts[94])))
	f6 = *(*int64)(unsafe.Add(a, _consts[95]))
	if f6 < 51 {
		bg = be
		goto cB
	}
	f7 = *(*int64)(unsafe.Add(a, _consts[96]))
	cV = f7 << 1
	cW = 134217728
	if cV < cW {
		goto cC
	}
	bf = cW
cD:
	if be < bf {
		goto cE
	}
	cX = be
cF:
	bg = cX
cB:
	cY = 134217728
	cZ = int64(*(*uint32)(unsafe.Add(a, _consts[89])))
	if uint64(cZ) < uint64(cY) {
		goto cG
	}
	ag = 0
cH:
	c0 = 1048576
	if uint64(c0) < uint64(ag) {
		goto cI
	}
	c1 = c0
cJ:
	if uint64(ag) < uint64(bg) {
		goto cK
	}
	c2 = bg
cL:
	if cU < c2 {
		goto cM
	}
	*(*int64)(unsafe.Add(a, _consts[92])) = 0
	Fn1781(m, cU)
	a = m.M
cM:
	if uint32(X) < 8193 {
		goto cN
	}
	hR = Fn1782(m, X, ec)
	a = m.M
	ee = hR
	goto T
cC:
	bf = cV
	goto cD
cE:
	cX = bf
	goto cF
cG:
	ag = int64(uint64(cY-cZ) >> 2)
	goto cH
cI:
	c1 = ag
	goto cJ
cK:
	c2 = c1
	goto cL
cN:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(X+7)>>3))+uint32(_consts[88]))))
	hS = Fn1780(m, bR)
	a = m.M
	if hS == 0 {
		goto cz
	}
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(bR<<1)+uint32(_consts[3]))))
	bS = bR * 12
	aH = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[4])))
	hT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[5])))
	if uint32(hT) <= uint32(aH) {
		X = ed
		goto S
	}
	goto cA
b5:
	eg = F
	goto b6
b8:
	if -1 < p {
		q = 0
		Z = Y
		goto P
	}
	if base.F64_gt(a2, float64(0)) != 0 {
		goto cO
	}
	eh = 0
cP:
	q = eh
	Z = Y
	goto P
cO:
	eh = -1
	goto cP
p:
	c5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c5
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c5
	goto q
Q:
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = a2
	c4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c4
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c4
	gb = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b))) = gb
	Fn789(m, b+512, b+16, b)
	a = m.M
	h2 = m.ExcPending
	if h2 != 0 {
		goto a
	}
	gc = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gd
	goto cb
ca:
	if n&4398046511104 != 0 {
		ei = b + 512
		*(*int64)(unsafe.Add(a, uint32(ei)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(ei))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto q
cc:
	bU = 2147483647
	goto cd
r:
	*(*int32)(unsafe.Add(a, uint32(c+I))) = C
	e7 = float64(0)
	e8 = base.F64_convert_i32_u(I)
	do = 67
	if base.F64_gt(d, e7) == 0 {
		L = do
		ac = e8
		goto c
	}
	ew = 2147483647
	if uint32(I) < uint32(ew) {
		goto cQ
	}
	ex = ew
cR:
	ey = f & 3
	b0 = c + h
	b1 = f << 1
	ez = 4
	aM = c + ez
	a3 = e7
	r = 0
	s = ex
cS:
	if r < 1 {
		goto cT
	}
	if cn != 195 {
		goto cU
	}
	if f < 1 {
		goto h
	}
	if uint32(f) < 4 {
		b5 = 0
		goto cV
	}
	b2 = s
	eA = 0
	b3 = br
cW:
	aN = c + b2
	aO = 4
	aP = c + b3
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(aP+aO))))
	*(*uint16)(unsafe.Add(a, uint32(aN+aO))) = uint16(iv)
	eB = 6
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(aP+5))))
	*(*uint16)(unsafe.Add(a, uint32(aN+eB))) = uint16(iw)
	eC = 8
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(aP+eB))))
	*(*uint16)(unsafe.Add(a, uint32(aN+eC))) = uint16(ix)
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(aP+7))))
	*(*uint16)(unsafe.Add(a, uint32(aN+10))) = uint16(iy)
	b4 = eA + aO
	if f&2147483644 != b4 {
		b2 = b2 + eC
		eA = b4
		b3 = b3 + aO
		goto cW
	}
	if ey == 0 {
		goto h
	}
	b5 = b4
cV:
	b6 = aM + br + b5
	b7 = aM + (s + b5<<1)
	eD = ey
cX:
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	*(*uint16)(unsafe.Add(a, uint32(b7))) = uint16(iz)
	eE = eD + -1
	if eE != 0 {
		b6 = b6 + 1
		b7 = b7 + 2
		eD = eE
		goto cX
	}
h:
	t = r
	u = s + b1
U:
	if 2147483646 < uint32(t) {
		goto V
	}
	if base.F64_ne(a3, base.F64_convert_i32_u(t)) != 0 {
		goto V
	}
	iA = *(*int32)(unsafe.Add(a, uint32(b0)))
	if uint32(iA) <= uint32(t) {
		goto s
	}
	iB = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	if uint32(iB) <= uint32(t) {
		goto s
	}
	iC = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	o = *(*int64)(unsafe.Add(a, uint32(c+iC+t<<3)))
	if o == 0 {
		goto s
	}
	if 18444492273895866367 < uint64(o) {
		goto cY
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = o
t:
	gw = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gx
cZ:
	gy = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gz
	eH = r + 1
	if eH < r {
		goto c0
	}
	b8 = eH
c1:
	v = *(*int32)(unsafe.Add(a, uint32(c+ay+r<<2)))
	if v == 0 {
		eR = u
		goto c2
	}
	iE = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if iE != 195 {
		goto c3
	}
	if v < 1 {
		goto i
	}
	eI = v & 3
	iS = *(*float64)(unsafe.Add(a, uint32(b)+384))
	eJ = base.I32_trunc_sat_f64_u(iS)
	if uint32(v) < 4 {
		cc = 0
		goto c4
	}
	b9 = eJ
	ca = u
	eK = 0
c5:
	aQ = c + ca
	aR = 4
	aS = c + b9
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(aS+aR))))
	*(*uint16)(unsafe.Add(a, uint32(aQ+aR))) = uint16(iF)
	eL = 6
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(aS+5))))
	*(*uint16)(unsafe.Add(a, uint32(aQ+eL))) = uint16(iG)
	eM = 8
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(aS+eL))))
	*(*uint16)(unsafe.Add(a, uint32(aQ+eM))) = uint16(iH)
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(aS+7))))
	*(*uint16)(unsafe.Add(a, uint32(aQ+10))) = uint16(iI)
	cb = eK + aR
	if v&2147483644 != cb {
		b9 = b9 + aR
		ca = ca + eM
		eK = cb
		goto c5
	}
	if eI == 0 {
		goto i
	}
	cc = cb
c4:
	cd = aM + (cc + eJ)
	ce = aM + (u + cc<<1)
	eN = eI
c6:
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(cd))))
	*(*uint16)(unsafe.Add(a, uint32(ce))) = uint16(iJ)
	eO = eN + -1
	if eO != 0 {
		cd = cd + 1
		ce = ce + 2
		eN = eO
		goto c6
	}
i:
	eR = v<<1 + u
c2:
	e9 = base.F64_convert_i32_s(b8)
	if base.F64_gt(d, e9) != 0 {
		a3 = e9
		r = b8
		s = eR
		goto cS
	}
	L = do
	ac = e8
	goto c
aB:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(em+13)>>3))+uint32(_consts[88]))))
	es = int32(*(*uint16)(unsafe.Add(a, uint32(er<<1)+uint32(_consts[3]))))
	bX = er * 12
	aK = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[4])))
	ih = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[5])))
	if uint32(ih) <= uint32(aK) {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[4]))) = aK + es
	ii = *(*int32)(unsafe.Add(a, _consts[6]))
	ij = 67
	*(*uint8)(unsafe.Add(a, uint32(ii+int32(uint32(aK)>>4)))) = uint8(ij)
	I = aK
	goto r
c8:
	I = eq
	goto r
c9:
	ic = 0
	id = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(G+16))) = id
	*(*int32)(unsafe.Add(a, uint32(G))) = aa
	gk = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = int64(uint64(gk) >> 20)
	ie = *(*int32)(unsafe.Add(a, _consts[91]))
	ig = Fn1732(m, ie, 33561946, G)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.G0 = G + 32
	goto c8
da:
	*(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[4]))) = aJ + ep
	ib = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(ib+int32(uint32(aJ)>>4)))) = uint8(eo)
	eq = aJ
	goto W
aC:
	h7 = 0
	gg = *(*int64)(unsafe.Add(a, _consts[92]))
	gh = *(*int64)(unsafe.Add(a, _consts[93]))
	c6 = gg + gh
	bh = int64(*(*uint32)(unsafe.Add(a, _consts[94])))
	gi = *(*int64)(unsafe.Add(a, _consts[95]))
	if gi < 51 {
		bj = bh
		goto db
	}
	gj = *(*int64)(unsafe.Add(a, _consts[96]))
	c7 = gj << 1
	c8 = 134217728
	if c7 < c8 {
		goto dc
	}
	bi = c8
dd:
	if bh < bi {
		goto de
	}
	c9 = bh
df:
	bj = c9
db:
	da = 134217728
	db = int64(*(*uint32)(unsafe.Add(a, _consts[89])))
	if uint64(db) < uint64(da) {
		goto dg
	}
	ah = 0
dh:
	dc = 1048576
	if uint64(dc) < uint64(ah) {
		goto di
	}
	dd = dc
dj:
	if uint64(ah) < uint64(bj) {
		goto dk
	}
	de = bj
dl:
	if c6 < de {
		goto dm
	}
	*(*int64)(unsafe.Add(a, _consts[92])) = 0
	Fn1781(m, c6)
	a = m.M
dm:
	if uint32(aa) < 8193 {
		goto dn
	}
	h8 = Fn1782(m, aa, eo)
	a = m.M
	eq = h8
	goto W
dc:
	bi = c7
	goto dd
de:
	c9 = bi
	goto df
dg:
	ah = int64(uint64(da-db) >> 2)
	goto dh
di:
	dd = ah
	goto dj
dk:
	de = dd
	goto dl
dn:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aa+7)>>3))+uint32(_consts[88]))))
	h9 = Fn1780(m, bV)
	a = m.M
	if h9 == 0 {
		goto c9
	}
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(bV<<1)+uint32(_consts[3]))))
	bW = bV * 12
	aJ = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[4])))
	ia = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[5])))
	if uint32(ia) <= uint32(aJ) {
		aa = ep
		goto E
	}
	goto da
c7:
	et = 67
	ik = m.G0
	H = ik - 32
	m.G0 = H
	ab = es
X:
	il = *(*int32)(unsafe.Add(a, _consts[34]))
	if il != 0 {
		goto do
	}
	Fn1762(m)
	a = m.M
	goto X
dp:
	I = ev
	goto r
dq:
	ir = 0
	is = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(H+16))) = is
	*(*int32)(unsafe.Add(a, uint32(H))) = ab
	gq = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = int64(uint64(gq) >> 20)
	it = *(*int32)(unsafe.Add(a, _consts[91]))
	iu = Fn1732(m, it, 33561946, H)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	m.G0 = H + 32
	goto dp
dr:
	*(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[4]))) = aL + eu
	iq = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(iq+int32(uint32(aL)>>4)))) = uint8(et)
	ev = aL
	goto Y
do:
	im = 0
	gl = *(*int64)(unsafe.Add(a, _consts[92]))
	gm = *(*int64)(unsafe.Add(a, _consts[93]))
	df = gl + gm
	bk = int64(*(*uint32)(unsafe.Add(a, _consts[94])))
	gn = *(*int64)(unsafe.Add(a, _consts[95]))
	if gn < 51 {
		bm = bk
		goto ds
	}
	gp = *(*int64)(unsafe.Add(a, _consts[96]))
	dg = gp << 1
	dh = 134217728
	if dg < dh {
		goto dt
	}
	bl = dh
du:
	if bk < bl {
		goto dv
	}
	di = bk
dw:
	bm = di
ds:
	dj = 134217728
	dk = int64(*(*uint32)(unsafe.Add(a, _consts[89])))
	if uint64(dk) < uint64(dj) {
		goto dx
	}
	ai = 0
dy:
	dl = 1048576
	if uint64(dl) < uint64(ai) {
		goto dz
	}
	dm = dl
dA:
	if uint64(ai) < uint64(bm) {
		goto dB
	}
	dn = bm
dC:
	if df < dn {
		goto dD
	}
	*(*int64)(unsafe.Add(a, _consts[92])) = 0
	Fn1781(m, df)
	a = m.M
dD:
	if uint32(ab) < 8193 {
		goto dE
	}
	in = Fn1782(m, ab, et)
	a = m.M
	ev = in
	goto Y
dt:
	bl = dg
	goto du
dv:
	di = bl
	goto dw
dx:
	ai = int64(uint64(dj-dk) >> 2)
	goto dy
dz:
	dm = ai
	goto dA
dB:
	dn = dm
	goto dC
dE:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ab+7)>>3))+uint32(_consts[88]))))
	io = Fn1780(m, bY)
	a = m.M
	if io == 0 {
		goto dq
	}
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(bY<<1)+uint32(_consts[3]))))
	bZ = bY * 12
	aL = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[4])))
	ip = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[5])))
	if uint32(ip) <= uint32(aL) {
		ab = eu
		goto X
	}
	goto dr
cQ:
	ex = I
	goto cR
cT:
	if -1 < r {
		t = 0
		u = s
		goto U
	}
	if base.F64_gt(a3, float64(0)) != 0 {
		goto dF
	}
	eF = 0
dG:
	t = eF
	u = s
	goto U
cU:
	if b1 == 0 {
		goto h
	}
	base.MemoryCopy(m, c+s+4, bs+ez, b1)
	goto h
dF:
	eF = -1
	goto dG
s:
	dq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = dq
	goto t
V:
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = a3
	dp = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dp
	gr = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gs
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dp
	gt = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gt
	Fn789(m, b+512, b+48, b+32)
	a = m.M
	iD = m.ExcPending
	if iD != 0 {
		goto a
	}
	gu = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gv
	goto cZ
cY:
	if o&4398046511104 != 0 {
		eG = b + 512
		*(*int64)(unsafe.Add(a, uint32(eG)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(eG))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+512)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto t
c0:
	b8 = 2147483647
	goto c1
c3:
	eP = v << 1
	if eP == 0 {
		goto i
	}
	eQ = 4
	iT = *(*float64)(unsafe.Add(a, uint32(b)+384))
	base.MemoryCopy(m, c+u+eQ, c+base.I32_trunc_sat_f64_u(iT)+eQ, eP)
	goto i
}
func Fn803(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aE, cj, ck, cl, cm, n, aF, aG, cn, co, o, cp, cq, cr, cs, aH int64
	var aI, ct, cu, p, aJ, aK, cv, cw, q, cx, cy, cz, cA, aL, cB, cC int64
	var cD, ac, cE, cF, cG, r, aM, aN, cH, cI, s, cJ, cK, cL, cM, aO int64
	var aP, cN, cO, aQ, cP, cQ, aR, aS, aT, cR, cS, aU, aV, cT, cU, aW int64
	var cV, cW, aX, aY, cX, cY, aZ, cZ, c0, c1, c2, c3, t, a0, c4, a1 int64
	var c5, c6, c7, c8, a2, a3, c9, da, a4, a5 int64
	var db, b, ad, e, dc, a6, dd, de, df, a7, dg, dh, di, dj, a8, G int32
	var dk, H, I, a9, u, ba, bb, v, ae, bc, bd, af, ag, be, bf, bg int32
	var dl, bh, dm, f, dn, bi, J, do, dp, dq, bj, ah, dr, ds, dt, du int32
	var dv, bk, bl, bm, ai, dw, dx, dy, dz, dA, dB, dC, bn, aj, bo, k int32
	var K, ak, bp, bq, br, bs, al, bt, w, am, bu, bv, bw, bx, L, an int32
	var x, by, bz, bA, ao, ap, bB, bC, bD, bE, bF, aq, N, bG, bH, dD int32
	var bI, O, ar, dE, bJ, as, bK, bL, y, bM, bN, z, bO, g, at, dF int32
	var au, A, bP, bQ, bR, bS, P, bT, dG, dH, bU, bV, B, av, dI, bW int32
	var dJ, bX, bY, dK, bZ, Q, dL, aw, ax, R, b0, b1, dM, S, ay, T int32
	var dN, b2, C, b3, b4, dO, b5, b6, dP, b7, az, dQ, dR, b8, aA, b9 int32
	var ca, D, cb, dS, dT, aB, aC, aD, dU, cc, dV, h, d, dW, dX, dY int32
	var i, cd, dZ, d0, d1, ce, d2, cf, d3, d4, d5, d6, d7 int32
	var d8, U, d9, V, ea, W, eb, X, Y, ec, j, Z, ed, l, c, aa float64
	var ee, ab, cg, ef, ch, eg, eh, ci, E, ei, F, ej float64
	_ = dZ
	aE = 0
	db = m.G0
	b = db - 576
	m.G0 = b
	cj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aE
	d8 = *(*float64)(unsafe.Add(a, uint32(b)+448))
	ad = base.I32_trunc_sat_f64_u(d8)
	if ad == 0 {
		goto E
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if e != 33 {
		goto F
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+464))
	n = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if base.I32_wrap_i64(n) != 7 {
		V = U
		o = n
		goto m
	}
	if base.I32_trunc_sat_f64_u(U) == 0 {
		V = U
		o = n
		goto m
	}
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	aF = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	aG = 195
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aG
	cn = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cn
	Fn795(m, b+528, b+64, b+48)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	d9 = *(*float64)(unsafe.Add(a, uint32(b)+528))
	co = *(*int64)(unsafe.Add(a, uint32(b)+536))
	V = d9
	o = co
m:
	a6 = base.I32_wrap_i64(o)
	if a6 != 5 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = V
n:
	aH = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = aI
	ct = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cu
	*(*int64)(unsafe.Add(a, uint32(b))) = aI
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	Fn811(m, b+560, b+16, b)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	ea = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.F64_eq(ea, float64(0)) != 0 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
b:
	m.G0 = b + 576
	return
o:
	c0 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = c3
	bn = *(*int32)(unsafe.Add(a, uint32(b)+472))
	if bn == 5 {
		z = 0
		goto p
	}
	eh = *(*float64)(unsafe.Add(a, uint32(b)+464))
	aj = base.I32_trunc_sat_f64_u(eh)
	bo = 2147483647
	if uint32(aj) < uint32(bo) {
		goto I
	}
	k = bo
J:
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	ak = *(*int32)(unsafe.Add(a, uint32(K+aj)))
	if bn != 67 {
		goto K
	}
	bp = 1
	bq = ak << (uint(bp) % 32)
	if bp <= bq {
		goto L
	}
	y = 374761393
h:
	bM = (int32(uint32(y)>>15) ^ y) * -2048144777
	bN = (int32(uint32(bM)>>13) ^ bM) * -1028477379
	z = int32(uint32(bN)>>16) ^ bN
p:
	ci = *(*float64)(unsafe.Add(a, uint32(b)+512))
	bO = base.I32_trunc_sat_f64_u(ci)
	if bO == 0 {
		goto d
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+504))
	E = *(*float64)(unsafe.Add(a, uint32(b)+496))
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = ci
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = a0
	c4 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c4
	Fn503(m, b+560, b+176)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	at = g + bO
	dF = *(*int32)(unsafe.Add(a, uint32(at)))
	au = dF * 20
	A = *(*int32)(unsafe.Add(a, uint32(at)+12))
	bP = au + A
	if base.I32_wrap_i64(t) != 5 {
		goto M
	}
	if au < 1 {
		goto d
	}
	bQ = base.I32_trunc_sat_f64_u(E)
	bR = 2147483647
	if uint32(bQ) < uint32(bR) {
		goto N
	}
	bS = bR
O:
	P = A
P:
	bT = g + P
	dG = *(*int32)(unsafe.Add(a, uint32(bT+4)))
	if dG != bS {
		goto Q
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(bT+18))))
	if dH&255 == 5 {
		h = P
		goto e
	}
Q:
	bU = P + 20
	if bU < bP {
		P = bU
		goto P
	}
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
c:
	cX = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cY
	Fn797(m, b+560, b+192)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = aZ
	cZ = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = cZ
	if base.I32_wrap_i64(aZ) == 7 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
i:
	cO = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	cg = *(*float64)(unsafe.Add(a, uint32(l2)))
	ef = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = 0
	bk = *(*int32)(unsafe.Add(a, _consts[1]))
	bl = base.I32_trunc_sat_f64_u(ef)
	bm = *(*int32)(unsafe.Add(a, uint32(bk+bl)))
	cP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cQ
	ai = Fn609(m, b+432)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	if ai == -1 {
		goto R
	}
	if ai < bm {
		goto S
	}
	aR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aR
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aR
f:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if dB != 0 {
		goto T
	}
	eg = *(*float64)(unsafe.Add(a, uint32(b)+480))
	if base.I32_trunc_sat_f64_u(eg) == 0 {
		goto c
	}
T:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
E:
	Fn1758(m, 42, 3136)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	if 11 < uint32(e+-80) {
		goto U
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+464))
	p = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if base.I32_wrap_i64(p) != 7 {
		X = W
		q = p
		goto q
	}
	if base.I32_trunc_sat_f64_u(W) == 0 {
		X = W
		q = p
		goto q
	}
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	aJ = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aJ
	aK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aK
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aK
	cv = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = cv
	Fn795(m, b+528, b+256, b+240)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	eb = *(*float64)(unsafe.Add(a, uint32(b)+528))
	cw = *(*int64)(unsafe.Add(a, uint32(b)+536))
	X = eb
	q = cw
q:
	a7 = base.I32_wrap_i64(q)
	if a7 != 5 {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = X
r:
	aL = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aL
	cB = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cB
	if aL&4294967167 != 67 {
		goto c
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cD
	Fn1071(m, b+560, b+208)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+568))
	if base.I32_wrap_i64(ac) != 1 {
		goto c
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+560))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ac
	if ac == 1 {
		j = Y
		goto W
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cF
	Fn489(m, b+560, b+80)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	ec = *(*float64)(unsafe.Add(a, uint32(b)+560))
	j = ec
W:
	if base.F64_gt(j, float64(0)) == 0 {
		goto s
	}
	if base.F64_le(j, float64(2.147483647e+09)) == 0 {
		goto s
	}
	if base.F64_eq(j, base.F64_trunc(j)) != 0 {
		goto X
	}
s:
	if base.F64_ne(base.F64_sub(j, base.F64_trunc(j)), float64(0)) != 0 {
		goto t
	}
X:
	Z = float64(0)
	dj = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[1]))
	ed = *(*float64)(unsafe.Add(a, uint32(l1)))
	G = a8 + base.I32_trunc_sat_f64_u(ed)
	dk = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+8))
	I = *(*int32)(unsafe.Add(a, uint32(a8+(dk-H)+-4)))
	if I < dj {
		c = Z
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if -1 < a9 {
		ag = a9
		goto u
	}
	cG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	u = base.I32_wrap_i64(cG)
	if 83 <= u {
		goto Y
	}
	v = 1
j:
	ae = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if -1 < ae {
		goto Z
	}
	if I < H {
		c = Z
		goto g
	}
	l = base.F64_floor(base.F64_div(base.F64_convert_i32_s(I-H), base.F64_convert_i32_u(v)))
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto v
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto v
	}
	af = base.I32_trunc_sat_f64_s(l)
aa:
	if af < 0 {
		c = Z
		goto g
	}
	ag = af
u:
	c = base.F64_convert_i32_u(ag)
g:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto w
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto w
	}
	bg = base.I32_trunc_sat_f64_s(c)
ab:
	if base.F64_ge(Y, float64(0)) == 0 {
		goto t
	}
	if base.F64_lt(Y, base.F64_convert_i32_s(bg)) != 0 {
		goto ac
	}
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
a:
	return
G:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = V
	if a6&-129 == 67 {
		cp = *(*int64)(unsafe.Add(a, uint32(b)+568))
		*(*int64)(unsafe.Add(a, uint32(b)+552)) = cp
		cq = *(*int64)(unsafe.Add(a, uint32(b)+560))
		*(*int64)(unsafe.Add(a, uint32(b)+544)) = cq
		goto n
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cs
	Fn694(m, b+544, b+32)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	goto n
H:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
U:
	if 66 < e {
		goto ad
	}
	if e == 7 {
		goto o
	}
	if e != 36 {
		goto c
	}
	goto i
V:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = X
	if a7&-129 == 67 {
		cx = *(*int64)(unsafe.Add(a, uint32(b)+568))
		*(*int64)(unsafe.Add(a, uint32(b)+552)) = cx
		cy = *(*int64)(unsafe.Add(a, uint32(b)+560))
		*(*int64)(unsafe.Add(a, uint32(b)+544)) = cy
		goto r
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = cA
	Fn694(m, b+544, b+224)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	goto r
ac:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
Y:
	if !(85 <= uint32(u)) {
		v = 2
		goto j
	}
	if !(87 <= uint32(u)) {
		v = 4
		goto j
	}
	if u == 90 {
		goto ae
	}
	ba = 8
af:
	if u == 89 {
		goto ag
	}
	bb = ba
ah:
	v = bb
	goto j
ae:
	ba = 4
	goto af
ag:
	bb = 2
	goto ah
v:
	if base.F64_lt(l, float64(0)) != 0 {
		goto ai
	}
	bc = 2147483647
aj:
	if base.F64_ne(l, l) != 0 {
		goto ak
	}
	bd = bc
al:
	af = bd
	goto aa
Z:
	if ae*v+H <= I {
		ag = ae
		goto u
	}
	c = Z
	goto g
ai:
	bc = -2147483648
	goto aj
ak:
	bd = 0
	goto al
w:
	if base.F64_lt(c, float64(0)) != 0 {
		goto am
	}
	be = 2147483647
an:
	if base.F64_ne(c, c) != 0 {
		goto ao
	}
	bf = be
ap:
	bg = bf
	goto ab
am:
	be = -2147483648
	goto an
ao:
	bf = 0
	goto ap
ad:
	switch e + -67 {
	case 0:
		goto i
	case 1, 2, 3, 4:
		goto c
	case 5:
		goto aq
	default:
	}
	if e == 195 {
		goto i
	}
	goto c
aq:
	aa = *(*float64)(unsafe.Add(a, uint32(b)+464))
	r = *(*int64)(unsafe.Add(a, uint32(b)+472))
	if base.I32_wrap_i64(r) != 7 {
		ab = aa
		s = r
		goto x
	}
	if base.I32_trunc_sat_f64_u(aa) == 0 {
		ab = aa
		s = r
		goto x
	}
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = r
	aM = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aM
	aN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aM
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aN
	cH = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cH
	Fn795(m, b+528, b+320, b+304)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	ee = *(*float64)(unsafe.Add(a, uint32(b)+528))
	cI = *(*int64)(unsafe.Add(a, uint32(b)+536))
	ab = ee
	s = cI
x:
	bh = base.I32_wrap_i64(s)
	if bh != 5 {
		goto ar
	}
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = ab
y:
	aO = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aO
	f = Fn609(m, b+272)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	if f == -1 {
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, _consts[1]))
	J = bi + ad
	do = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(do) <= uint32(f) {
		goto k
	}
	dp = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if uint32(dp) <= uint32(f) {
		goto k
	}
	dq = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cN = *(*int64)(unsafe.Add(a, uint32(bi+dq+f<<3)))
	if cN == 0 {
		goto k
	}
	bj = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = bj + ad
	dr = *(*int32)(unsafe.Add(a, uint32(ah)))
	if uint32(dr) <= uint32(f) {
		goto z
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if uint32(ds) <= uint32(f) {
		goto z
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	*(*int64)(unsafe.Add(a, uint32(bj+dt+f<<3))) = 0
z:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = ab
	if bh&-129 == 67 {
		cJ = *(*int64)(unsafe.Add(a, uint32(b)+568))
		*(*int64)(unsafe.Add(a, uint32(b)+552)) = cJ
		cK = *(*int64)(unsafe.Add(a, uint32(b)+560))
		*(*int64)(unsafe.Add(a, uint32(b)+544)) = cK
		goto y
	}
	cL = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cM
	Fn694(m, b+544, b+288)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	goto y
k:
	du = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if du != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
R:
	if base.I32_wrap_i64(aQ) != 195 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = aQ
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = cg
	dz = *(*int32)(unsafe.Add(a, uint32(bk+base.I32_trunc_sat_f64_u(cg))))
	if dz != 6 {
		goto l
	}
	aW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aW
	cV = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cW
	aX = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = aW
	dA = Fn1850(m, b+352, b+336)
	a = m.M
	if dA == 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = base.F64_convert_i32_s(bm)
	goto f
S:
	*(*float64)(unsafe.Add(a, uint32(b)+528)) = base.F64_convert_i32_u(bl)
	ch = base.F64_convert_i32_s(ai)
	if cO != 195 {
		goto as
	}
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = ch
	aS = 195
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aS
	aT = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aT
	cR = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = cR
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aS
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = aT
	cS = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cS
	Fn584(m, b+480, b+384, b+368)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	goto f
as:
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = ch
	aU = 67
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = aU
	aV = 1
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = aV
	cT = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cT
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = aU
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = aV
	cU = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cU
	Fn584(m, b+480, b+416, b+400)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	goto f
l:
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = aY
	goto f
I:
	k = aj
	goto J
K:
	aq = k + ak
	if ak < 4 {
		O = k
		ar = 374761393
		goto at
	}
	N = k
	bG = 374761393
au:
	bH = N + 4
	dD = *(*int32)(unsafe.Add(a, uint32(K+4+N)))
	bI = base.I32_rotl(dD*-1028477379+bG, int32(17)) * 668265263
	if N+8 <= aq {
		N = bH
		bG = bI
		goto au
	}
	O = bH
	ar = bI
at:
	if aq == O {
		as = ar
		goto av
	}
	dE = *(*int32)(unsafe.Add(a, uint32(K+O)+4))
	bJ = -1
	as = base.I32_rotl(dE&int32(int64(bJ<<(uint((aq-O)<<3)%32))^int64(bJ))*-1028477379+ar, int32(17)) * 668265263
av:
	bK = (int32(uint32(as)>>15) ^ as) * -2048144777
	bL = (int32(uint32(bK)>>13) ^ bK) * -1028477379
	z = int32(uint32(bL)>>16) ^ bL
	goto p
L:
	br = bq + k
	bs = 0
	al = bs
	bt = bs
	w = k + 2
	am = 374761393
aw:
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(K+w+2))))
	bv = int32(int64(bu&255<<(uint(al)%32)) | int64(bt))
	bw = al + 8
	if bw != 32 {
		L = bw
		an = bv
		x = am
		goto ax
	}
	bx = 0
	L = bx
	an = bx
	x = base.I32_rotl(bv*-1028477379+am, int32(17)) * 668265263
ax:
	by = int32(uint32(bu) >> 8)
	if by == 0 {
		ao = L
		ap = an
		goto ay
	}
	bz = int32(int64(by<<(uint(L)%32)) | int64(an))
	bA = L + 8
	if bA == 32 {
		goto az
	}
	ao = bA
	ap = bz
ay:
	if br <= w {
		goto aA
	}
	bD = ao
	bE = ap
	bF = x
aB:
	al = bD
	bt = bE
	w = w + 2
	am = bF
	goto aw
aA:
	if ao == 0 {
		y = x
		goto h
	}
	y = base.I32_rotl(ap*-1028477379+x, int32(17)) * 668265263
	goto h
az:
	bB = base.I32_rotl(bz*-1028477379+x, int32(17)) * 668265263
	bC = 0
	if w < br {
		bD = bC
		bE = bC
		bF = bB
		goto aB
	}
	y = bB
	goto h
aC:
	d = g + h
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if dW&2 != 0 {
		goto aD
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
e:
	if h != 0 {
		goto aC
	}
	goto d
M:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(at)+4)))
	if bV&8 != 0 {
		goto aE
	}
	if au < 1 {
		goto d
	}
	B = A
aF:
	av = g + B
	dI = *(*int32)(unsafe.Add(a, uint32(av)))
	if dI != z {
		goto aG
	}
	bW = *(*int32)(unsafe.Add(a, uint32(av+4)))
	if bW == base.I32_trunc_sat_f64_u(E) {
		h = B
		goto e
	}
	a1 = int64(*(*uint8)(unsafe.Add(a, uint32(av+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_s(bW)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a1
	c5 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c6
	dJ = Fn1850(m, b+112, b+96)
	a = m.M
	if dJ != 0 {
		h = B
		goto e
	}
aG:
	bX = B + 20
	if bX < bP {
		B = bX
		goto aF
	}
	goto d
N:
	bS = bQ
	goto O
aE:
	if bV&32 == 0 {
		goto aH
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c8
	bY = b + 560
	dK = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[1]))
	ei = *(*float64)(unsafe.Add(a, uint32(b+160)))
	Q = bZ + base.I32_trunc_sat_f64_u(ei)
	dL = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	aw = bZ + dL
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+19)))
	R = ax & 31
	b0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	b1 = int32(1) << (uint(ax) % 32)
	if b1 < 16 {
		S = dK
		goto A
	}
	if 15 < uint32(R) {
		goto aI
	}
	F = base.F64_convert_i32_u(int32(5) << (uint(R) % 32))
aJ:
	if base.F64_gt(F, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(F, float64(2.147483648e+09)) == 0 {
		goto B
	}
	S = base.I32_trunc_sat_f64_s(F)
A:
	ay = int32(int64(aw) + int64(int32(20)<<(uint(ax)%32)))
	if S == 0 {
		goto aK
	}
	base.MemoryFill(m, ay, int32(0), S)
aK:
	if b0 < 1 {
		goto aL
	}
	T = 0
aM:
	dN = *(*int32)(unsafe.Add(a, uint32(aw+T*20)))
	b2 = dN
aN:
	C = b2 & int32(int64(int32(2)<<(uint(R)%32))+int64(int32(-1)))
	if b1 < 32769 {
		goto aO
	}
	b3 = 2
	b4 = ay + int32(uint32(C)>>(uint(b3)%32))*20 + C<<(uint(b3)%32)&12
	dO = *(*int32)(unsafe.Add(a, uint32(b4)))
	if dO != 0 {
		goto C
	}
	b5 = T + 1
	*(*int32)(unsafe.Add(a, uint32(b4))) = b5
	az = b5
aP:
	if az != b0 {
		T = az
		goto aM
	}
aL:
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(bY))) = a2
	*(*int64)(unsafe.Add(a, uint32(bY)+8)) = a2
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	dR = dQ & 223
	*(*uint8)(unsafe.Add(a, uint32(Q)+4)) = uint8(dR)
aH:
	b8 = g + A
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+19)))
	b9 = int32(int64(b8) + int64(int32(20)<<(uint(aA)%32)))
	ca = z
aQ:
	D = ca & int32(int64(int32(2)<<(uint(aA)%32))+int64(int32(-1)))
	if int32(1)<<(uint(aA)%32) < 32769 {
		goto aR
	}
	cb = 2
	dS = *(*int32)(unsafe.Add(a, uint32(b9+int32(uint32(D)>>(uint(cb)%32))*20+D<<(uint(cb)%32)&12)))
	aB = dS
aS:
	if aB == 0 {
		goto d
	}
	aC = A + -20 + aB*20
	aD = g + aC
	dU = *(*int32)(unsafe.Add(a, uint32(aD)))
	if dU != z {
		goto aT
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if cc == base.I32_trunc_sat_f64_u(E) {
		h = aC
		goto e
	}
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(aD)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = base.F64_convert_i32_s(cc)
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = a3
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = da
	dV = Fn1850(m, b+144, b+128)
	a = m.M
	if dV != 0 {
		h = aC
		goto e
	}
aT:
	ca = D + 1
	goto aQ
B:
	dM = Fn1747(m, F)
	a = m.M
	S = dM
	goto A
aI:
	F = base.F64_convert_i32_s(int32(10) << (uint(R) % 32))
	goto aJ
aU:
	b7 = T + 1
	*(*uint16)(unsafe.Add(a, uint32(b6))) = uint16(b7)
	az = b7
	goto aP
C:
	b2 = C + 1
	goto aN
aO:
	b6 = ay + C>>3*20 + C<<1&14
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(b6))))
	if dP == 0 {
		goto aU
	}
	goto C
aR:
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(b9+D>>3*20+D<<1&14))))
	aB = dT
	goto aS
aD:
	dX = 0
	dY = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[97])) = dY + 1
	ej = *(*float64)(unsafe.Add(a, uint32(b)+448))
	i = g + base.I32_trunc_sat_f64_u(ej)
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if cd&16 == dX {
		ce = cd
		goto aV
	}
	dZ = 0
	d0 = *(*int32)(unsafe.Add(a, _consts[98]))
	*(*int32)(unsafe.Add(a, _consts[98])) = d0 + 1
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	ce = d1
aV:
	if ce&8 != 0 {
		goto D
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(i)))
	cf = d2 + -1
	d3 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if h != cf*20+d3 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(d)+15)) = 0
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = a4
	*(*int64)(unsafe.Add(a, uint32(d))) = a4
	*(*int32)(unsafe.Add(a, uint32(i))) = cf
aW:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
D:
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = a5
	*(*int64)(unsafe.Add(a, uint32(d))) = a5
	d4 = 5
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(d4)
	d5 = 16
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(d5)
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	d7 = d6 | 128
	*(*uint8)(unsafe.Add(a, uint32(i)+4)) = uint8(d7)
	goto aW
}
func Fn840(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, ea, bU, bV, bW, bX, eb, ec, ed, ar, bc, ak, bY, bZ, b0, b1 int64
	var b2, b3, b4, b5, b6, b7, b8, bd, be, bf, bg, b9, ca, bh, bi, aC int64
	var bj, cb, bk, cc, as, bl, al, cd, ce, cf, cg, ch, ci, cj, ck, cl int64
	var cm, cn, bm, bn, bo, bp, co, cp, bq, br, aD, bs, cq, bt, cr, am int64
	var ee, ef, eg, aa, eh, ei, bu, ej, ek, bv, el, em, en, eo, ep, eq int64
	var er, es, cs, et, ct, eu int64
	var ev, b, bw, cu, aE, ew, ab, ex, cv, cw, N, cx, cy, cz, cA, R int32
	var z, d, n, bx, ae, aF, by, cB, O, cC, cD, V, ey, cE, cF, ez int32
	var cG, aG, at, cH, cI, aH, bz, au, cJ, cK, cL, T, aI, cM, cN, bA int32
	var aJ, U, an, eA, cO, cP, X, eB, cQ, cR, av, aK, bB, ao, eC, eD int32
	var eE, eF, eG, eH, cS, eI, eJ, cT, cU, bC, eK, cV, cW, eL, ac, aL int32
	var bD, cX, cY, cZ, ap, c0, eM, c1, aM, bE, c2, c3, c4, aN, c5, c6 int32
	var c7, c8, bF, aO, aP, c9, da, bG, db, dc, aQ, aw, ax, eN, dd, de int32
	var aR, o, i, A, p, bH, eO, df, aS, bI, dg, dh, di, aT, dj, dk int32
	var dl, dm, bJ, aU, aV, dn, do, bK, dp, dq, aW, eP, eQ, dr, eR, eS int32
	var ds, eT, eU, dt, eV, eW int32
	var eX, aq, W, aX, J, B, K, G, L, H, q, I, F, r, C, s float64
	var t, u, du, bL, dv, S, Y, dw, dx, dy, dz, Z, af, ag, eY, bM float64
	var bN, dA, dB, bO, dC, dD, aY, aZ, a0, ah, ad, a1, dE, dF, a2, dG float64
	var dH, a3, bP, dI, dJ, eZ, a4, dK, dL, dM, bQ, a5, dN, dO, dP, dQ float64
	var bR, Q, a6, dR, dS, a7, dT, dU, ay, D, E, v, w, x, y, j float64
	var g, h, c, k, l, f, e, dV, dW, az, aA, ai, bS, a8, dX, dY float64
	var aB, dZ, a9, ba, bb, e0, e1, d0, d1, d2, e2, e3, d3, d4, d5, d6 float64
	var bT, d7, aj, d8, e4, d9 float64
	_, _ = ey, ez
	P = 0
	ev = m.G0
	b = ev - 368
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = P
	eX = *(*float64)(unsafe.Add(a, uint32(l1)))
	bw = base.I32_trunc_sat_f64_u(eX)
	cu = 2147483647
	if uint32(bw) < uint32(cu) {
		goto Q
	}
	aE = cu
R:
	ew = 0
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	ex = *(*int32)(unsafe.Add(a, uint32(ab+bw)))
	aq = base.F64_add(base.F64_convert_i32_u(aE), base.F64_convert_i32_s(ex))
	if base.F64_gt(aq, float64(-2.147483649e+09)) == ew {
		goto m
	}
	if base.F64_lt(aq, float64(2.147483648e+09)) == 0 {
		goto m
	}
	N = base.I32_trunc_sat_f64_s(aq)
S:
	if N <= aE {
		goto n
	}
	cx = ab + 4
	cy = -1
	cz = ab + 5
	W = float64(0)
	aX = float64(1)
	cA = 0
	R = aE
	J = W
	B = W
	K = W
	G = W
	L = aX
	H = W
	z = cy
	d = cA
	q = W
	I = W
	F = W
	r = W
	C = W
	n = cA
	s = aX
	t = aX
	u = aX
T:
	bx = ab + R
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+4)))
	if 9 < uint32((ae+-48)&255) {
		goto U
	}
	du = float64(32)
	if N <= R {
		O = R
		S = float64(0)
		Y = du
		goto o
	}
	aF = R
	bL = float64(0)
V:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(cx+aF))))
	if uint32((by+-58)&255) < 246 {
		goto W
	}
	dv = base.F64_add(base.F64_mul(bL, float64(10)), base.F64_convert_i32_u(by+-48))
	cB = aF + 1
	if N != cB {
		aF = cB
		bL = dv
		goto V
	}
	O = N
	S = dv
	Y = du
o:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = Y
	if base.F64_gt(Y, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(Y, float64(2.147483648e+09)) == 0 {
		goto p
	}
	V = base.I32_trunc_sat_f64_s(Y)
X:
	if V != 58 {
		goto Y
	}
	if uint32(d) < 3 {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
b:
	m.G0 = b + 368
	return
m:
	if base.F64_lt(aq, float64(0)) != 0 {
		goto aa
	}
	cv = 2147483647
ab:
	if base.F64_ne(aq, aq) != 0 {
		goto ac
	}
	cw = cv
ad:
	N = cw
	goto S
Q:
	aE = bw
	goto R
aa:
	cv = -2147483648
	goto ab
ac:
	cw = 0
	goto ad
ae:
	bH = base.F64_lt(e, float64(1)) | base.F64_gt(e, float64(31))
	if base.F64_gt(k, float64(0)) == 0 {
		goto af
	}
	if bH != 0 {
		goto ag
	}
	dV = f
ah:
	if bH != 0 {
		goto ai
	}
	dW = e
aj:
	az = dW
	aA = k
	ai = dV
q:
	if base.F64_lt(ai, float64(50)) == 0 {
		goto ak
	}
	bS = base.F64_add(ai, float64(2000))
r:
	if base.F64_gt(az, float64(31)) != 0 {
		goto g
	}
	if base.F64_lt(aA, float64(1)) != 0 {
		goto g
	}
	if base.F64_gt(aA, float64(12)) != 0 {
		goto g
	}
	if base.F64_lt(az, float64(1)) == 0 {
		goto al
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto b
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto b
am:
	if p != 0 {
		goto ae
	}
	goto n
a:
	if o < N {
		R = o
		J = D
		B = E
		K = v
		G = w
		L = x
		H = y
		z = i
		d = A
		q = j
		I = g
		F = h
		r = c
		C = k
		n = p
		s = l
		t = f
		u = e
		goto T
	}
	goto am
U:
	T = ae | 32
	if 25 < uint32((T+-97)&255) {
		goto an
	}
	if N <= R {
		aJ = 0
		U = R
		goto s
	}
	aI = R
ao:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(cx+aI))))
	cN = base.B2i32(uint32((cM|32+-123)&255) < 230)
	if uint32((cM|32+-123)&255) < 230 {
		aJ = cN
		U = aI
		goto s
	}
	bA = aI + 1
	if bA < N {
		aI = bA
		goto ao
	}
	aJ = cN
	U = bA
s:
	an = U - R
	if an < 2 {
		ah = float64(0)
		goto ap
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+5)))
	ah = base.F64_convert_i32_u(eA | 32)
ap:
	if base.F64_gt(ah, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(ah, float64(2.147483648e+09)) == 0 {
		goto t
	}
	X = base.I32_trunc_sat_f64_s(ah)
aq:
	if an < 3 {
		ad = float64(0)
		goto ar
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+6)))
	ad = base.F64_convert_i32_u(eB | 32)
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ad
	if base.F64_gt(ad, float64(-2.147483649e+09)) == 0 {
		goto u
	}
	if base.F64_lt(ad, float64(2.147483648e+09)) == 0 {
		goto u
	}
	av = base.I32_trunc_sat_f64_s(ad)
as:
	aK = 2
	a1 = float64(0)
	bB = -36
at:
	ao = ab + bB
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[99]))))
	if av == eC {
		goto au
	}
	dE = a1
av:
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[100]))))
	if X == eD {
		goto aw
	}
	dF = a1
ax:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[101]))))
	if eE == T {
		goto ay
	}
	a2 = a1
az:
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[102]))))
	if av == eF {
		goto aA
	}
	dG = a2
aB:
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[103]))))
	if X == eG {
		goto aC
	}
	dH = a2
aD:
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[104]))))
	if eH == T {
		goto aE
	}
	a3 = a2
aF:
	cS = bB + 6
	if cS != 0 {
		aK = aK + 2
		a1 = a3
		bB = cS
		goto at
	}
	if base.F64_gt(a3, float64(0)) == 0 {
		goto aG
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(ab+U)+4)))
	o = U + aJ&base.B2i32(eI == 45)
	D = J
	E = B
	v = K
	w = G
	x = L
	y = H
	i = z
	A = d
	j = q
	g = I
	h = F
	c = r
	k = a3
	p = n
	l = s
	f = t
	e = u
	goto a
W:
	O = aF
	S = bL
	Y = base.F64_convert_i32_u(by)
	goto o
p:
	if base.F64_lt(Y, float64(0)) != 0 {
		goto aH
	}
	cC = 2147483647
aI:
	if base.F64_ne(Y, Y) != 0 {
		goto aJ
	}
	cD = cC
aK:
	V = cD
	goto X
aH:
	cC = -2147483648
	goto aI
aJ:
	cD = 0
	goto aK
Y:
	Z = float64(1)
	if base.F64_eq(B, float64(0)) != 0 {
		goto aL
	}
	o = O
	D = Z
	E = float64(0)
	v = S
	w = G
	x = L
	y = H
	i = z
	A = d
	j = q
	g = I
	h = F
	c = r
	k = C
	p = n
	l = s
	f = t
	e = u
	goto a
Z:
	if d != 0 {
		goto aM
	}
	dw = S
aN:
	if d != 0 {
		goto aO
	}
	dx = F
aP:
	ey = base.B2i32(d == 2)
	if d == 2 {
		goto aQ
	}
	dy = dx
aR:
	cE = O + 1
	if cE < O {
		goto aS
	}
	cF = cE
aT:
	if d == 2 {
		goto aU
	}
	dz = I
aV:
	o = cF
	D = float64(1)
	E = B
	v = K
	w = G
	x = L
	y = H
	i = z
	A = d + 1
	j = q
	g = dz
	h = dy
	c = dw
	k = C
	p = n
	l = s
	f = t
	e = u
	goto a
aM:
	dw = r
	goto aN
aO:
	dx = S
	goto aP
aQ:
	dy = F
	goto aR
aS:
	cF = 2147483647
	goto aT
aU:
	dz = S
	goto aV
aL:
	if base.B2i32(uint32(d+-1) < 2)&base.F64_lt(S, float64(60)) == 0 {
		goto aW
	}
	ez = base.B2i32(d == 1)
	if d == 1 {
		goto aX
	}
	af = S
aY:
	if d == 1 {
		goto aZ
	}
	ag = F
a0:
	if d != 2 {
		goto v
	}
	if V != 46 {
		goto v
	}
	cG = O + 1
	if cG < O {
		goto a1
	}
	aG = cG
a2:
	if N <= aG {
		goto w
	}
	ea = *(*int64)(unsafe.Add(a, uint32(b)+312))
	eY = *(*float64)(unsafe.Add(a, uint32(b)+304))
	at = aG
	bM = float64(100)
	bN = q
	bU = ea
	dA = eY
a3:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(ab+at)+4)))
	if uint32((cH+-58)&255) < 246 {
		bz = at
		dC = bN
		bW = bU
		dD = dA
		goto a4
	}
	dB = base.F64_add(base.F64_mul(base.F64_convert_i32_u(cH+-48), bM), bN)
	bO = base.F64_div(bM, float64(10))
	bV = 1
	cI = at + 1
	if cI < at {
		goto a5
	}
	aH = cI
a6:
	if aH < N {
		at = aH
		bM = base.F64_floor(bO)
		bN = dB
		bU = bV
		dA = bO
		goto a3
	}
	bz = aH
	dC = dB
	bW = bV
	dD = bO
a4:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bW
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = dD
	if bz == aG {
		goto w
	}
	o = bz
	D = Z
	E = B
	v = K
	w = G
	x = L
	y = H
	i = z
	A = 4
	j = dC
	g = af
	h = ag
	c = r
	k = C
	p = n
	l = s
	f = t
	e = u
	goto a
aW:
	switch n {
	case 0:
		aY = s
		aZ = t
		a0 = S
		goto h
	case 1:
		goto a7
	case 2:
		goto a8
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto b
aX:
	af = I
	goto aY
aZ:
	ag = S
	goto a0
v:
	au = 4
	if V < 33 {
		o = O
		D = Z
		E = B
		v = K
		w = G
		x = L
		y = H
		i = z
		A = au
		j = q
		g = af
		h = ag
		c = r
		k = C
		p = n
		l = s
		f = t
		e = u
		goto a
	}
	if 121 < V {
		goto a9
	}
	switch V + -43 {
	case 0, 2:
		o = O
		D = Z
		E = B
		v = K
		w = G
		x = L
		y = H
		i = z
		A = au
		j = q
		g = af
		h = ag
		c = r
		k = C
		p = n
		l = s
		f = t
		e = u
		goto a
	case 1:
		goto i
	default:
	}
	if V != 90 {
		goto i
	}
	o = O
	D = Z
	E = B
	v = K
	w = G
	x = L
	y = H
	i = z
	A = au
	j = q
	g = af
	h = ag
	c = r
	k = C
	p = n
	l = s
	f = t
	e = u
	goto a
w:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto b
a1:
	aG = 2147483647
	goto a2
a5:
	aH = 2147483647
	goto a6
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto b
a9:
	if V == 122 {
		o = O
		D = Z
		E = B
		v = K
		w = G
		x = L
		y = H
		i = z
		A = au
		j = q
		g = af
		h = ag
		c = r
		k = C
		p = n
		l = s
		f = t
		e = u
		goto a
	}
	if V == 160 {
		o = O
		D = Z
		E = B
		v = K
		w = G
		x = L
		y = H
		i = z
		A = au
		j = q
		g = af
		h = ag
		c = r
		k = C
		p = n
		l = s
		f = t
		e = u
		goto a
	}
	goto i
h:
	cJ = n + 1
	if V == 45 {
		goto ba
	}
	o = O
	D = Z
	E = B
	v = K
	w = G
	x = L
	y = H
	i = z
	A = d
	j = q
	g = I
	h = F
	c = r
	k = C
	p = cJ
	l = aY
	f = aZ
	e = a0
	goto a
a7:
	aY = s
	aZ = S
	a0 = u
	goto h
a8:
	aY = S
	aZ = t
	a0 = u
	goto h
ba:
	cK = O + 1
	if cK < O {
		goto bb
	}
	cL = cK
bc:
	o = cL
	D = Z
	E = B
	v = K
	w = G
	x = L
	y = H
	i = z
	A = d
	j = q
	g = I
	h = F
	c = r
	k = C
	p = cJ
	l = aY
	f = aZ
	e = a0
	goto a
bb:
	cL = 2147483647
	goto bc
an:
	ac = R + 1
	switch ae + -43 {
	case 0, 2:
		goto bd
	default:
	}
	if base.F64_eq(J, float64(0)) != 0 {
		goto x
	}
	if ae != 41 {
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto b
t:
	if base.F64_lt(ah, float64(0)) != 0 {
		goto be
	}
	cO = 2147483647
bf:
	if base.F64_ne(ah, ah) != 0 {
		goto bg
	}
	cP = cO
bh:
	X = cP
	goto aq
be:
	cO = -2147483648
	goto bf
bg:
	cP = 0
	goto bh
u:
	if base.F64_lt(ad, float64(0)) != 0 {
		goto bi
	}
	cQ = 2147483647
bj:
	if base.F64_ne(ad, ad) != 0 {
		goto bk
	}
	cR = cQ
bl:
	av = cR
	goto as
bi:
	cQ = -2147483648
	goto bj
bk:
	cR = 0
	goto bl
au:
	dE = base.F64_convert_i32_u(aK + -1)
	goto av
aw:
	dF = dE
	goto ax
ay:
	a2 = dF
	goto az
aA:
	dG = base.F64_convert_i32_u(aK)
	goto aB
aC:
	dH = dG
	goto aD
aE:
	a3 = dH
	goto aF
aG:
	eJ = base.B2i32(T == 112)
	if d < 1 {
		goto d
	}
	if base.B2i32(T == 97)|eJ == 0 {
		goto d
	}
	if an != 2 {
		goto d
	}
	if X != 109 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	if T == 112 {
		goto bm
	}
	bP = float64(0)
bn:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = bP
	o = U
	D = J
	E = B
	v = K
	w = G
	x = L
	y = H
	i = base.I32_trunc_sat_f64_s(bP)
	A = d
	j = q
	g = I
	h = F
	c = r
	k = C
	p = n
	l = s
	f = t
	e = u
	goto a
d:
	switch T + -99 {
	case 0:
		goto bo
	default:
	case 2:
		goto bp
	case 10:
		dJ = float64(7)
		goto bq
	}
	if T == 112 {
		goto br
	}
	dI = float64(0)
bs:
	dJ = dI
bq:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = dJ
	bX = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bX
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bX
	eb = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eb
bt:
	ec = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ec
	ed = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ed
	eZ = *(*float64)(unsafe.Add(a, uint32(b)+304))
	a4 = eZ
bu:
	cT = 116
	cU = base.B2i32(av == cT)
	bC = base.B2i32(an == 3)
	eK = base.B2i32(X == 100)
	cV = cU & (bC & ((base.B2i32(X == 115) | eK) & base.F64_ne(a4, float64(0))))
	cW = 1
	if cV|(base.B2i32(T == 103)&bC&base.B2i32(X == 109)&cU|(base.B2i32(T == 122)&base.B2i32(an == cW)|base.B2i32(T == 117)&base.B2i32(X == cT)&(base.B2i32(an == 2)|bC&base.B2i32(av == 99)))) != cW {
		goto y
	}
	if base.I32_trunc_sat_f64_s(J)&1 == 0 {
		goto y
	}
	if cV != 0 {
		goto bv
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = 4607182418800017408
	dK = float64(0)
	dL = float64(1)
	o = U
	D = J
	E = B
	v = dK
	w = dK
	x = dL
	y = dL
	i = z
	A = d
	j = q
	g = I
	h = F
	c = r
	k = C
	p = n
	l = s
	f = t
	e = u
	goto a
bm:
	bP = float64(1)
	goto bn
bo:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = 4618441417868443648
	goto bt
bp:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = 4617315517961601024
	a4 = float64(5)
	goto bu
br:
	dI = float64(8)
	goto bs
y:
	if base.F64_eq(J, float64(0)) != 0 {
		goto bw
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto b
bv:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	dM = float64(-1)
	if X == 100 {
		goto bx
	}
	bQ = a4
by:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = bQ
	o = U
	D = J
	E = B
	v = float64(0)
	w = bQ
	x = dM
	y = float64(1)
	i = z
	A = d
	j = q
	g = I
	h = F
	c = r
	k = C
	p = n
	l = s
	f = t
	e = u
	goto a
bx:
	bQ = base.F64_add(a4, dM)
	goto by
bw:
	if aJ == 0 {
		o = U
		D = J
		E = B
		v = K
		w = G
		x = L
		y = H
		i = z
		A = d
		j = q
		g = I
		h = F
		c = r
		k = C
		p = n
		l = s
		f = t
		e = u
		goto a
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(ab+U)+4)))
	if 9 < uint32((eL+-48)&255) {
		o = U
		D = J
		E = B
		v = K
		w = G
		x = L
		y = H
		i = z
		A = d
		j = q
		g = I
		h = F
		c = r
		k = C
		p = n
		l = s
		f = t
		e = u
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto b
z:
	o = aw + 2
	D = J
	E = B
	v = K
	w = G
	x = L
	y = H
	i = z
	A = d
	j = q
	g = I
	h = F
	c = r
	k = C
	p = n
	l = s
	f = t
	e = u
	goto a
bz:
	o = cZ
	D = J
	E = float64(1)
	v = float64(0)
	w = a5
	x = bR
	y = dQ
	i = z
	A = d
	j = q
	g = I
	h = F
	c = r
	k = C
	p = n
	l = s
	f = t
	e = u
	goto a
bd:
	if d != 0 {
		goto A
	}
	if base.F64_eq(H, float64(0)) != 0 {
		goto B
	}
	if base.F64_ne(G, float64(0)) != 0 {
		goto B
	}
	if base.F64_eq(K, float64(0)) != 0 {
		goto A
	}
B:
	if base.F64_ne(J, float64(0)) != 0 {
		goto bA
	}
	o = ac
	D = J
	E = B
	v = K
	w = G
	x = L
	y = H
	i = z
	A = 0
	j = q
	g = I
	h = F
	c = r
	k = C
	p = n
	l = s
	f = t
	e = u
	goto a
A:
	if N <= ac {
		cY = ac
		dO = float64(0)
		goto bB
	}
	aL = R
	a5 = float64(0)
bC:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(cz+aL))))
	if uint32((bD+-58)&255) < 246 {
		goto bD
	}
	dN = base.F64_add(base.F64_mul(a5, float64(10)), base.F64_convert_i32_u(bD+-48))
	cX = aL + 1
	if N+cy != cX {
		aL = cX
		a5 = dN
		goto bC
	}
	cY = N
	dO = dN
bB:
	if ae == 45 {
		goto bE
	}
	dP = float64(1)
bF:
	ap = cY
	Q = dO
	a6 = dP
bG:
	c0 = ap - ac
	if 1 < uint32(c0+-3) {
		goto bH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	dR = base.F64_div(Q, float64(100))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = dR
	dS = base.F64_floor(dR)
	if base.F64_gt(Q, float64(0)) == 0 {
		goto j
	}
	if base.F64_le(Q, float64(2.147483647e+09)) == 0 {
		goto j
	}
	if base.F64_ne(Q, base.F64_trunc(Q)) != 0 {
		goto j
	}
	eM = base.I32_rem_s(base.I32_trunc_sat_f64_s(Q), int32(100))
	o = ap
	D = J
	E = B
	v = base.F64_convert_i32_s(eM)
	w = dS
	x = a6
	y = float64(1)
	i = z
	A = d
	j = q
	g = I
	h = F
	c = r
	k = C
	p = n
	l = s
	f = t
	e = u
	goto a
bA:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto b
bD:
	dQ = float64(1)
	if ae == 45 {
		goto bI
	}
	bR = dQ
bJ:
	cZ = aL + 1
	if bD == 58 {
		goto bz
	}
	ap = cZ
	Q = a5
	a6 = bR
	goto bG
bE:
	dP = float64(-1)
	goto bF
bI:
	bR = float64(-1)
	goto bJ
bH:
	if ap == ac {
		goto C
	}
	if 5 <= c0 {
		goto C
	}
	o = ap
	D = J
	E = B
	v = float64(0)
	w = Q
	x = a6
	y = float64(1)
	i = z
	A = d
	j = q
	g = I
	h = F
	c = r
	k = C
	p = n
	l = s
	f = t
	e = u
	goto a
j:
	a7 = float64(100)
	ar = base.I64_reinterpret_f64(a7)
	bc = ar << 1
	if bc == 0 {
		goto D
	}
	if base.F64_ne(a7, a7) != 0 {
		goto D
	}
	ak = base.I64_reinterpret_f64(Q)
	c1 = 2047
	aM = base.I32_wrap_i64(int64(uint64(ak)>>52)) & c1
	if aM != c1 {
		goto bK
	}
D:
	dT = base.F64_mul(Q, a7)
	ay = base.F64_div(dT, dT)
e:
	o = ap
	D = J
	E = B
	v = ay
	w = dS
	x = a6
	y = float64(1)
	i = z
	A = d
	j = q
	g = I
	h = F
	c = r
	k = C
	p = n
	l = s
	f = t
	e = u
	goto a
bK:
	bY = ak << 1
	if uint64(bc) < uint64(bY) {
		goto bL
	}
	if bY == bc {
		goto bM
	}
	dU = Q
bN:
	ay = dU
	goto e
bL:
	bE = base.I32_wrap_i64(int64(uint64(ar)>>52)) & 2047
	if aM != 0 {
		goto bO
	}
	c2 = 0
	bZ = ak << 12
	if bZ < 0 {
		aN = c2
		goto bP
	}
	b0 = bZ
	c3 = c2
bQ:
	c4 = c3 + -1
	b1 = b0 << 1
	if -1 < b1 {
		b0 = b1
		c3 = c4
		goto bQ
	}
	aN = c4
bP:
	b2 = ak << (uint(base.I64_extend_i32_u(1-aN)) % 64)
	if bE != 0 {
		b4 = b2
		c5 = aN
		goto E
	}
	b5 = b2
	c6 = aN
bR:
	b6 = ar << 12
	if 0 <= b6 {
		goto bS
	}
	bF = 0
bT:
	bd = ar << (uint(base.I64_extend_i32_u(1-bF)) % 64)
	be = b5
	aO = c6
	aP = bF
bU:
	if aO <= aP {
		bh = be
		bG = aO
		goto F
	}
	bf = be
	c9 = aO
bV:
	bg = bf - bd
	if bg <= -1 {
		b9 = bf
		goto G
	}
	if bg != 0 {
		b9 = bg
		goto G
	}
	ay = base.F64_mul(Q, float64(0))
	goto e
bM:
	dU = base.F64_mul(Q, float64(0))
	goto bN
E:
	bd = ar&4503599627370495 | 4503599627370496
	be = b4
	aO = c5
	aP = bE
	goto bU
bO:
	b3 = ak&4503599627370495 | 4503599627370496
	if bE == 0 {
		b5 = b3
		c6 = aM
		goto bR
	}
	b4 = b3
	c5 = aM
	goto E
bS:
	b7 = b6
	c7 = 0
bW:
	c8 = c7 + -1
	b8 = b7 << 1
	if -1 < b8 {
		b7 = b8
		c7 = c8
		goto bW
	}
	bF = c8
	goto bT
F:
	bi = bh - bd
	if bi <= -1 {
		aC = bh
		goto H
	}
	if bi != 0 {
		aC = bi
		goto H
	}
	ay = base.F64_mul(Q, float64(0))
	goto e
bX:
	bh = ca
	bG = aP
	goto F
G:
	ca = b9 << 1
	da = c9 + -1
	if aP < da {
		bf = ca
		c9 = da
		goto bV
	}
	goto bX
H:
	if 4503599627370495 < uint64(aC) {
		bk = aC
		aQ = bG
		goto bY
	}
	bj = aC
	db = bG
bZ:
	dc = db + -1
	cb = bj << 1
	if uint64(bj) < 2251799813685248 {
		bj = cb
		db = dc
		goto bZ
	}
	bk = cb
	aQ = dc
bY:
	if aQ <= 0 {
		goto b0
	}
	cc = bk + -4503599627370496 | base.I64_extend_i32_u(aQ)<<52
b1:
	ay = base.F64_reinterpret_i64(cc | ak&int64(-9223372036854775807-1))
	goto e
b0:
	cc = int64(uint64(bk) >> (uint(base.I64_extend_i32_u(1-aQ)) % 64))
	goto b1
C:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto b
x:
	if ae != 40 {
		o = ac
		D = J
		E = B
		v = K
		w = G
		x = L
		y = H
		i = z
		A = d
		j = q
		g = I
		h = F
		c = r
		k = C
		p = n
		l = s
		f = t
		e = u
		goto a
	}
	if !(ac < N) {
		o = ac
		D = J
		E = B
		v = K
		w = G
		x = L
		y = H
		i = z
		A = d
		j = q
		g = I
		h = F
		c = r
		k = C
		p = n
		l = s
		f = t
		e = u
		goto a
	}
	aw = R
	ax = 1
b2:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(cz+aw))))
	switch eN + -40 {
	case 0:
		goto b3
	case 1:
		goto b4
	default:
		aR = ax
	}
I:
	if N <= aw+2 {
		goto z
	}
	if aR <= 0 {
		goto z
	}
	aw = aw + 1
	ax = aR
	goto b2
b4:
	aR = ax + -1
	goto I
b3:
	dd = ax + 1
	if dd < ax {
		goto b5
	}
	de = dd
b6:
	aR = de
	goto I
b5:
	de = 2147483647
	goto b6
af:
	if bH == 0 {
		goto b7
	}
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	az = l
	aA = f
	ai = e
	goto q
ag:
	dV = e
	goto ah
ai:
	dW = f
	goto aj
b7:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = e
	az = f
	aA = e
	ai = l
	goto q
ak:
	if base.F64_lt(ai, float64(100)) == 0 {
		bS = ai
		goto r
	}
	bS = base.F64_add(ai, float64(1900))
	goto r
al:
	if i < 0 {
		a9 = c
		goto J
	}
	if base.F64_gt(c, float64(12)) == 0 {
		goto b8
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto b
J:
	if base.F64_gt(base.F64_add(base.F64_add(h, g), j), float64(0))&base.F64_eq(a9, float64(24)) != 0 {
		goto k
	}
	if base.F64_gt(g, float64(59)) != 0 {
		goto k
	}
	if base.F64_gt(h, float64(59)) != 0 {
		goto k
	}
	if base.F64_gt(a9, float64(24)) == 0 {
		goto b9
	}
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto b
b8:
	if base.F64_gt(c, float64(0)) == 0 {
		goto l
	}
	if base.F64_le(c, float64(2.147483647e+09)) == 0 {
		goto l
	}
	if base.F64_ne(c, base.F64_trunc(c)) != 0 {
		goto l
	}
	eO = base.I32_rem_s(base.I32_trunc_sat_f64_s(c), int32(12))
	dZ = base.F64_convert_i32_s(eO)
ca:
	a9 = base.F64_add(dZ, base.F64_convert_i32_s(i*12))
	goto J
l:
	a8 = float64(12)
	as = base.I64_reinterpret_f64(a8)
	bl = as << 1
	if bl == 0 {
		goto K
	}
	if base.F64_ne(a8, a8) != 0 {
		goto K
	}
	al = base.I64_reinterpret_f64(c)
	df = 2047
	aS = base.I32_wrap_i64(int64(uint64(al)>>52)) & df
	if aS != df {
		goto cb
	}
K:
	dX = base.F64_mul(c, a8)
	aB = base.F64_div(dX, dX)
f:
	dZ = aB
	goto ca
cb:
	cd = al << 1
	if uint64(bl) < uint64(cd) {
		goto cc
	}
	if cd == bl {
		goto cd
	}
	dY = c
ce:
	aB = dY
	goto f
cc:
	bI = base.I32_wrap_i64(int64(uint64(as)>>52)) & 2047
	if aS != 0 {
		goto cf
	}
	dg = 0
	ce = al << 12
	if ce < 0 {
		aT = dg
		goto cg
	}
	cf = ce
	dh = dg
ch:
	di = dh + -1
	cg = cf << 1
	if -1 < cg {
		cf = cg
		dh = di
		goto ch
	}
	aT = di
cg:
	ch = al << (uint(base.I64_extend_i32_u(1-aT)) % 64)
	if bI != 0 {
		cj = ch
		dj = aT
		goto L
	}
	ck = ch
	dk = aT
ci:
	cl = as << 12
	if 0 <= cl {
		goto cj
	}
	bJ = 0
ck:
	bm = as << (uint(base.I64_extend_i32_u(1-bJ)) % 64)
	bn = ck
	aU = dk
	aV = bJ
cl:
	if aU <= aV {
		bq = bn
		bK = aU
		goto M
	}
	bo = bn
	dn = aU
cm:
	bp = bo - bm
	if bp <= -1 {
		co = bo
		goto N
	}
	if bp != 0 {
		co = bp
		goto N
	}
	aB = base.F64_mul(c, float64(0))
	goto f
cd:
	dY = base.F64_mul(c, float64(0))
	goto ce
L:
	bm = as&4503599627370495 | 4503599627370496
	bn = cj
	aU = dj
	aV = bI
	goto cl
cf:
	ci = al&4503599627370495 | 4503599627370496
	if bI == 0 {
		ck = ci
		dk = aS
		goto ci
	}
	cj = ci
	dj = aS
	goto L
cj:
	cm = cl
	dl = 0
cn:
	dm = dl + -1
	cn = cm << 1
	if -1 < cn {
		cm = cn
		dl = dm
		goto cn
	}
	bJ = dm
	goto ck
M:
	br = bq - bm
	if br <= -1 {
		aD = bq
		goto O
	}
	if br != 0 {
		aD = br
		goto O
	}
	aB = base.F64_mul(c, float64(0))
	goto f
co:
	bq = cp
	bK = aV
	goto M
N:
	cp = co << 1
	do = dn + -1
	if aV < do {
		bo = cp
		dn = do
		goto cm
	}
	goto co
O:
	if 4503599627370495 < uint64(aD) {
		bt = aD
		aW = bK
		goto cp
	}
	bs = aD
	dp = bK
cq:
	dq = dp + -1
	cq = bs << 1
	if uint64(bs) < 2251799813685248 {
		bs = cq
		dp = dq
		goto cq
	}
	bt = cq
	aW = dq
cp:
	if aW <= 0 {
		goto cr
	}
	cr = bt + -4503599627370496 | base.I64_extend_i32_u(aW)<<52
cs:
	aB = base.F64_reinterpret_i64(cr | al&int64(-9223372036854775807-1))
	goto f
cr:
	cr = int64(uint64(bt) >> (uint(base.I64_extend_i32_u(1-aW)) % 64))
	goto cs
b9:
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = bS
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = az
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_add(aA, float64(-1))
	am = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = am
	ee = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eg
	Fn574(m, b+352, b+192, b+176, b+160)
	a = m.M
	eP = m.ExcPending
	if eP != 0 {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = a9
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = h
	aa = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aa
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aa
	eh = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ei
	ba = *(*float64)(unsafe.Add(a, uint32(b)+352))
	bu = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aa
	ej = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	ek = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ek
	Fn970(m, b+352, b+144, b+128, b+112, b+96)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto c
	}
	bv = *(*int64)(unsafe.Add(a, uint32(b)+360))
	bb = *(*float64)(unsafe.Add(a, uint32(b)+352))
	dr = 1
	if base.I32_wrap_i64(bu) != dr {
		ds = dr
		goto ct
	}
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bu
	if bu != 1 {
		goto cu
	}
	d0 = ba
	d1 = ba
cv:
	d2 = base.F64_sub(d1, d0)
	ds = base.F64_ne(d2, d2)
ct:
	if base.I32_wrap_i64(bv) != 1 {
		dt = 1
		goto cw
	}
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = bb
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = bv
	if bv != 1 {
		goto cx
	}
	d3 = bb
	d4 = bb
cy:
	d5 = base.F64_sub(d4, d3)
	dt = base.F64_ne(d5, d5)
cw:
	d6 = math.Float64frombits(uint64(0x7ff8000000000000))
	if dt|ds != 0 {
		aj = d6
		goto P
	}
	bT = base.F64_add(base.F64_mul(ba, float64(8.64e+07)), bb)
	d7 = base.F64_sub(bT, bT)
	if base.F64_ne(d7, d7) != 0 {
		aj = d6
		goto P
	}
	aj = bT
P:
	if base.F64_ne(y, float64(0)) != 0 {
		goto cz
	}
	d8 = base.F64_sub(aj, aj)
	if base.F64_eq(d8, d8) != 0 {
		goto cA
	}
	d9 = math.Float64frombits(uint64(0x7ff8000000000000))
cB:
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = d9
	cs = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cs
	et = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = et
	Fn841(m, l0, b+16)
	a = m.M
	eV = m.ExcPending
	if eV == 0 {
		goto b
	}
c:
	return
cu:
	el = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = el
	em = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = em
	Fn489(m, b+352, b+80)
	a = m.M
	eR = m.ExcPending
	if eR != 0 {
		goto c
	}
	en = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = en
	eo = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = eo
	e0 = *(*float64)(unsafe.Add(a, uint32(b)+352))
	Fn489(m, b+336, b+64)
	a = m.M
	eS = m.ExcPending
	if eS != 0 {
		goto c
	}
	e1 = *(*float64)(unsafe.Add(a, uint32(b)+336))
	d0 = e1
	d1 = e0
	goto cv
cx:
	ep = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ep
	eq = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eq
	Fn489(m, b+352, b+48)
	a = m.M
	eT = m.ExcPending
	if eT != 0 {
		goto c
	}
	er = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = er
	es = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = es
	e2 = *(*float64)(unsafe.Add(a, uint32(b)+352))
	Fn489(m, b+336, b+32)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto c
	}
	e3 = *(*float64)(unsafe.Add(a, uint32(b)+336))
	d3 = e3
	d4 = e2
	goto cy
cz:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_add(aj, base.F64_mul(base.F64_mul(x, base.F64_add(base.F64_mul(w, float64(60)), v)), float64(-60000)))
	ct = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ct
	eu = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = eu
	Fn841(m, l0, b)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto c
	}
	goto b
cA:
	e4 = Fn1753(m, aj, 0)
	a = m.M
	d9 = base.F64_sub(aj, e4)
	goto cB
}
func Fn849(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, h, bl, x, Q, ak, i, al, bm, bn, am, an, bo, bp, R, ao int64
	var bq, br, bs, bt, bu, bv, bw, bx, by, bz, ap, aq, ar, n, as, j int64
	var bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, at, bO int64
	var bP, bQ, bR, o, bS, bT, au, bU, bV, bW, bX, bY, av, B, bZ, b0 int64
	var b1, b2, aw, b3, b4, ax, b5, b6, S, b7, b8, b9, ca, cb, cc, k int64
	var ay, cd, ce, cf, cg, ch, az, ci, cj, ck, cl, cm, cn, co, cp, aA int64
	var cq, cr, cs, ct, cu, aB, aC, cv, cw, aD, cx int64
	var cy, b, d, p, cz, cA, cB, aE, cC, cD, cE, aF, cF, C, cG, cH int32
	var cI, e, aG, l, aH, cJ, D, E, aI, aJ, y, T, aK, aL, U, aM int32
	var aN, aO, F, aP, aQ, V, G, cK, cL, cM, cN, q, cO, aR, H, aS int32
	var cP, W, aT, r, cQ, cR, cS, aU, cT, cU, cV, X, aV, cW, cX, aW int32
	var cY, cZ, c0, Y, aX, c1, Z, c2, c3, c4, I, c5, c6, c7, J, c8 int32
	var c9, aY, aZ, z, da, A, s, a0, t, db, dc, dd, a1, de, df, aa int32
	var a2, dg, dh, a3, di, dj, K, dk, dl, a4, a5, a6, a7, L, a8, ab int32
	var dm, a9, dn, do, dp, dq, dr, ds, dt, du, dv, dw int32
	var dx, dy, N, ac, ba, dz, dA, dB, O, u, f, bb, ad, dC, ae, bc float64
	var af, ag, g, ah, bd, dD, be, bf, bg, bh, ai, dE, v, aj, bi, w float64
	var dF, dG, P, dH, dI, bj, bk float64
	c = 0
	cy = m.G0
	b = cy - 912
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = c
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	dx = *(*float64)(unsafe.Add(a, uint32(l1)))
	p = d + base.I32_trunc_sat_f64_u(dx)
	cz = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(cz) < 2 {
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(cA) < 2 {
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	h = *(*int64)(unsafe.Add(a, uint32(d+cB)+8))
	if h == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(h) {
		goto G
	}
	ac = base.F64_reinterpret_i64(h)
	Q = 1
q:
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = Q
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = ac
	cC = *(*int32)(unsafe.Add(a, uint32(p)))
	if cC == 0 {
		goto H
	}
	cD = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if cD != 0 {
		goto I
	}
H:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ak
c:
	bm = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = bn
	am = 4675562146443034624
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = am
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = an
	bo = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = an
	Fn723(m, b+896, b+608, b+592)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	ba = *(*float64)(unsafe.Add(a, uint32(b)+896))
	R = *(*int64)(unsafe.Add(a, uint32(b)+904))
	ao = R & 4294967295
	if ao != 0 {
		goto r
	}
	if base.I32_trunc_sat_f64_u(ba) != 0 {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if C&-129 == 67 {
		goto g
	}
	if C < 6 {
		goto g
	}
	dz = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.B2i32(C == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dz) == 0) != 0 {
		goto g
	}
	if C != 33 {
		goto J
	}
	bq = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b))) = br
	Fn849(m, b+896, b)
	a = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
K:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	dA = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(dA))
L:
	m.G0 = b + 912
	return
b:
	Fn1758(m, 42, 7248)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	if h&4398046511104 == 0 {
		goto M
	}
	aE = b + 896
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(aE))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
	bl = *(*int64)(unsafe.Add(a, uint32(b)+904))
	dy = *(*float64)(unsafe.Add(a, uint32(b)+896))
	N = dy
	x = bl
N:
	if x == 0 {
		goto b
	}
	if x != 7 {
		ac = N
		Q = x
		goto q
	}
	if base.I32_trunc_sat_f64_u(N) == 0 {
		goto b
	}
	ac = N
	Q = x
	goto q
M:
	N = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	x = int64(uint64(h)>>43) & 255
	goto N
I:
	cE = *(*int32)(unsafe.Add(a, uint32(p)+4))
	i = *(*int64)(unsafe.Add(a, uint32(d+cE)))
	if i == 0 {
		al = 0
		*(*int64)(unsafe.Add(a, uint32(b)+904)) = al
		*(*int64)(unsafe.Add(a, uint32(b)+896)) = al
		goto c
	}
	if !(18444492273895866367 < uint64(i)) {
		*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+896)) = i
		goto c
	}
	if i&4398046511104 != 0 {
		aF = b + 896
		*(*int64)(unsafe.Add(a, uint32(aF)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto c
a:
	return
g:
	Fn1758(m, 42, 31784)
	a = m.M
	dv = m.ExcPending
	if dv != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	Fn1758(m, 42, 47696)
	a = m.M
	du = m.ExcPending
	if du != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn1758(m, 42, 47768)
	a = m.M
	dt = m.ExcPending
	if dt != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	Fn1758(m, 42, 47816)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn1758(m, 42, 47888)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn1758(m, 42, 31784)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
R:
	Fn1758(m, 42, 48104)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn1758(m, 42, 48024)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	Fn1758(m, 42, 47944)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if ao != 6 {
		goto O
	}
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = R
	bu = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = by
	Fn1159(m, b+784, b+576, b+560, b+544)
	a = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	bz = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bz
	ap = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ap
	e = base.I32_wrap_i64(ap)
	if e&-129 == 67 {
		goto h
	}
	if e < 6 {
		goto h
	}
	dB = *(*float64)(unsafe.Add(a, uint32(b)+800))
	aG = base.I32_trunc_sat_f64_u(dB)
	if base.B2i32(e == 7)&base.B2i32(aG == 0) != 0 {
		goto h
	}
	l = d + aG
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	if aH != -1 {
		F = aH
		goto s
	}
	O = float64(0)
	cJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	D = *(*int32)(unsafe.Add(a, uint32(l)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d+(cJ-D)+-4)))
	if E < 0 {
		f = O
		goto d
	}
	if 83 <= uint32(e) {
		goto U
	}
	y = 1
j:
	T = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if -1 < T {
		goto V
	}
	if E < D {
		f = O
		goto d
	}
	u = base.F64_floor(base.F64_div(base.F64_convert_i32_s(E-D), base.F64_convert_i32_u(y)))
	if base.F64_gt(u, float64(-2.147483649e+09)) == 0 {
		goto t
	}
	if base.F64_lt(u, float64(2.147483648e+09)) == 0 {
		goto t
	}
	U = base.I32_trunc_sat_f64_s(u)
W:
	if U < 0 {
		f = O
		goto d
	}
	aM = U
X:
	f = base.F64_convert_i32_u(aM)
d:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto u
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto u
	}
	F = base.I32_trunc_sat_f64_s(f)
s:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
	bb = base.F64_convert_i32_s(F)
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = bb
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(aP<<1)+uint32(_consts[3]))))
	V = aP * 12
	G = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[4])))
	cK = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[5])))
	if uint32(cK) <= uint32(G) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[4]))) = G + aQ
	cL = *(*int32)(unsafe.Add(a, _consts[6]))
	cM = 72
	*(*uint8)(unsafe.Add(a, uint32(cL+int32(uint32(G)>>4)))) = uint8(cM)
	q = G
Z:
	cO = 0
	aR = *(*int32)(unsafe.Add(a, _consts[1]))
	H = aR + q
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = cO
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 4
	aS = q + 16
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	base.MemoryFill(m, aR+aS, int32(0), int32(32))
	aq = 4678110814396219392
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = aq
	ar = 6
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ar
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = n
	as = 7
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = n
	ad = float64(0)
	Fn988(m, b+896, b+528, b+512, b+496)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	dC = *(*float64)(unsafe.Add(a, uint32(b)+896))
	W = base.I32_trunc_sat_f64_u(dC)
	ae = base.F64_convert_i32_u(W)
	bc = float64(0)
	if F != 0 {
		goto aa
	}
	af = bc
ab:
	if base.F64_lt(af, float64(0)) != 0 {
		goto ac
	}
	ag = af
ad:
	if base.F64_gt(ag, float64(0)) == 0 {
		goto ae
	}
	g = float64(0)
af:
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = g
	switch e + -67 {
	case 0:
		goto v
	case 1, 2, 3, 4:
		goto ag
	case 5:
		goto ah
	default:
	}
	if e == 195 {
		goto v
	}
ag:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = bH
	Fn789(m, b+896, b+416, b+400)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	bI = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bJ
w:
	ah = *(*float64)(unsafe.Add(a, uint32(b)+768))
	o = *(*int64)(unsafe.Add(a, uint32(b)+776))
	X = base.I32_wrap_i64(o)
	if X == 5 {
		goto x
	}
	if X == 67 {
		goto x
	}
	if X != 195 {
		goto P
	}
x:
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = 11
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = ah
	aV = *(*int32)(unsafe.Add(a, uint32(d+W)+8))
	if aV == 0 {
		goto y
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bT
	cW = Fn699(m, b+384)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_s(cW)
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = au
	bU = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bY
	aW = Fn700(m, b+368, b+352, b+336)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	if aW == -1 {
		goto y
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(d+aV+aW<<2)))
	if cZ != 0 {
		goto Q
	}
y:
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = ae
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = ah
	av = 11
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = o
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = B
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = b0
	Fn843(m, b+880, b+320, b+304, b+288)
	a = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = o
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = b1
	Fn1842(m, b+896, q, b+272)
	a = m.M
	bd = base.F64_add(g, float64(1))
	if base.F64_lt(bd, ag) != 0 {
		g = bd
		goto af
	}
ae:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if Y&-129 == 67 {
		w = ad
		goto k
	}
	if Y < 6 {
		w = ad
		goto k
	}
	dD = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.B2i32(Y == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dD) == 0) != 0 {
		w = ad
		goto k
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = b2
	aw = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = aw
	aX = base.I32_wrap_i64(aw)
	if aX == 7 {
		goto z
	}
	if aX != 33 {
		goto ai
	}
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = b4
	Fn501(m, b+896, b+256)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+904))
	if 1 < uint64(ax+-1) {
		goto aj
	}
	be = *(*float64)(unsafe.Add(a, uint32(b)+896))
	bf = float64(0)
	v = base.F64_convert_i32_u(base.F64_gt(be, bf) | base.F64_lt(be, bf) ^ 1)
e:
	aj = float64(0)
	if base.F64_gt(v, aj)|base.F64_lt(v, aj) != 0 {
		goto ak
	}
	bi = float64(1)
al:
	w = bi
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)+824))
	if J&-129 == 67 {
		goto i
	}
	if J < 6 {
		goto i
	}
	dF = *(*float64)(unsafe.Add(a, uint32(b)+816))
	if base.B2i32(J == 7)&base.B2i32(base.I32_trunc_sat_f64_u(dF) == 0) != 0 {
		goto i
	}
	if J != 33 {
		goto am
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ca
	Fn849(m, b+896, b+192)
	a = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
an:
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 72
	dG = *(*float64)(unsafe.Add(a, uint32(b)+896))
	aY = base.I32_trunc_sat_f64_u(dG)
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(aY)
	aZ = *(*int32)(unsafe.Add(a, uint32(d+q)))
	z = d + aY
	da = *(*int32)(unsafe.Add(a, uint32(z)))
	if da == 0 {
		a9 = aZ
		goto ao
	}
	A = 0
	P = float64(0)
	s = aZ
ap:
	if -1 < A {
		t = A
		goto aq
	}
	if base.F64_gt(P, float64(0)) != 0 {
		goto ar
	}
	a0 = 0
as:
	t = a0
aq:
	if 2147483646 < uint32(t) {
		goto A
	}
	if base.F64_ne(P, base.F64_convert_i32_u(t)) != 0 {
		goto A
	}
	db = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(db) <= uint32(t) {
		goto l
	}
	dc = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(dc) <= uint32(t) {
		goto l
	}
	dd = *(*int32)(unsafe.Add(a, uint32(z)+4))
	k = *(*int64)(unsafe.Add(a, uint32(d+dd+t<<3)))
	if k == 0 {
		goto l
	}
	if 18444492273895866367 < uint64(k) {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = k
m:
	ci = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cj
au:
	ck = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cn
	Fn809(m, b+720, b+144, b+128)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = 11
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = ae
	aa = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(d+W)+8))
	if a2 == aa {
		K = aa
		goto B
	}
	co = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cp
	dg = Fn699(m, b+112)
	a = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_s(dg)
	aA = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aA
	cq = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+888))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cu
	a3 = Fn700(m, b+96, b+80, b+64)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	if a3 == -1 {
		K = aa
		goto B
	}
	dj = *(*int32)(unsafe.Add(a, uint32(d+a2+a3<<2)))
	K = base.B2i32(dj != 0)
B:
	aB = 4663609355537481728
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = aB
	aC = 195
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = aC
	cv = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aC
	Fn807(m, b+896, b+48, b+32, 378559351)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = aD
	cx = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = cx
	if base.I32_wrap_i64(aD) != 2 {
		goto n
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+728))
	dH = *(*float64)(unsafe.Add(a, uint32(b)+720))
	if dl|base.I32_trunc_sat_f64_u(dH) == 0 {
		goto n
	}
	dI = *(*float64)(unsafe.Add(a, uint32(b)+784))
	if base.I32_trunc_sat_f64_u(dI) != 0 {
		goto n
	}
	if K == 0 {
		goto T
	}
	a4 = -2147483648
	if s == a4 {
		goto av
	}
	a5 = s + -1
aw:
	L = a5
C:
	a8 = A + 1
	if a8 < A {
		goto ax
	}
	ab = a8
ay:
	bj = base.F64_convert_i32_s(ab)
	dm = *(*int32)(unsafe.Add(a, uint32(z)))
	if base.F64_lt(bj, base.F64_convert_i32_u(dm)) != 0 {
		A = ab
		P = bj
		s = L
		goto ap
	}
	a9 = L
ao:
	bk = float64(0)
	if base.F64_gt(w, bk)|base.F64_lt(w, bk) != 0 {
		goto az
	}
	if a9 != 0 {
		goto R
	}
az:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(q)
	goto L
J:
	bs = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bt
	Fn814(m, b+896, b+16, 3)
	a = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	goto K
U:
	if !(85 <= uint32(e)) {
		y = 2
		goto j
	}
	if !(87 <= uint32(e)) {
		y = 4
		goto j
	}
	if e == 90 {
		goto aA
	}
	aI = 8
aB:
	if e == 89 {
		goto aC
	}
	aJ = aI
aD:
	y = aJ
	goto j
aA:
	aI = 4
	goto aB
aC:
	aJ = 2
	goto aD
t:
	if base.F64_lt(u, float64(0)) != 0 {
		goto aE
	}
	aK = 2147483647
aF:
	if base.F64_ne(u, u) != 0 {
		goto aG
	}
	aL = aK
aH:
	U = aL
	goto W
V:
	if T*y+D <= E {
		aM = T
		goto X
	}
	f = O
	goto d
aE:
	aK = -2147483648
	goto aF
aG:
	aL = 0
	goto aH
u:
	if base.F64_lt(f, float64(0)) != 0 {
		goto aI
	}
	aN = 2147483647
aJ:
	if base.F64_ne(f, f) != 0 {
		goto aK
	}
	aO = aN
aL:
	F = aO
	goto s
aI:
	aN = -2147483648
	goto aJ
aK:
	aO = 0
	goto aL
Y:
	cN = Fn1760(m, aQ, 72)
	a = m.M
	q = cN
	goto Z
aa:
	af = bb
	goto ab
ac:
	ag = bc
	goto ad
D:
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = bR
	goto w
f:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = bP
	goto D
o:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = at
	goto f
v:
	bK = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = bN
	Fn584(m, b+768, b+480, b+464)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	goto w
ah:
	if base.F64_gt(g, float64(-1)) == 0 {
		goto E
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto E
	}
	r = base.I32_trunc_sat_f64_u(g)
aM:
	if 2147483646 < uint32(r) {
		goto F
	}
	if base.F64_ne(g, base.F64_convert_i32_u(r)) != 0 {
		goto F
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(cQ) <= uint32(r) {
		goto o
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(cR) <= uint32(r) {
		goto o
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l)+4))
	j = *(*int64)(unsafe.Add(a, uint32(d+cS+r<<3)))
	if j == 0 {
		goto o
	}
	if 18444492273895866367 < uint64(j) {
		goto aN
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = j
	goto f
E:
	if base.F64_gt(g, float64(0)) != 0 {
		goto aO
	}
	aT = 0
aP:
	r = aT
	goto aM
aO:
	aT = -1
	goto aP
F:
	bA = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = bD
	Fn789(m, b+752, b+448, b+432)
	a = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	goto D
aN:
	if j&4398046511104 != 0 {
		aU = b + 896
		*(*int64)(unsafe.Add(a, uint32(aU)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(aU))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto f
z:
	dE = *(*float64)(unsafe.Add(a, uint32(b)+880))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(dE))+4)))
	v = base.F64_convert_i32_u(c7 & 1)
	goto e
ai:
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = b8
	Fn797(m, b+880, b+224)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+888))
	if c6 != 7 {
		v = float64(0)
		goto e
	}
	goto z
aj:
	if base.B2i32(ax == 0) != 0 {
		v = base.F64_convert_i32_u(int32(1))
		goto e
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = b6
	Z = b + 240
	S = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	if S != 1 {
		goto aQ
	}
	bg = *(*float64)(unsafe.Add(a, uint32(Z)))
	bh = float64(0)
	I = base.F64_gt(bg, bh) | base.F64_lt(bg, bh)
p:
	v = base.F64_convert_i32_u(base.B2i32(I == 0))
	goto e
aQ:
	ai = *(*float64)(unsafe.Add(a, uint32(Z)))
	if S&-129 == 67 {
		c2 = 0
		c3 = *(*int32)(unsafe.Add(a, _consts[1]))
		c4 = *(*int32)(unsafe.Add(a, uint32(c3+base.I32_trunc_sat_f64_u(ai))))
		I = base.B2i32(c4 != c2)
		goto p
	}
	if S == 4 {
		I = base.F64_ne(ai, float64(0))
		goto p
	}
	I = base.B2i32(base.I32_trunc_sat_f64_u(ai) != 0)
	goto p
ak:
	bi = aj
	goto al
am:
	cb = *(*int64)(unsafe.Add(a, uint32(b)+824))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = cc
	Fn814(m, b+896, b+208, 3)
	a = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	goto an
ar:
	a0 = -1
	goto as
l:
	az = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = az
	goto m
A:
	*(*float64)(unsafe.Add(a, uint32(b)+640)) = P
	ay = 1
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ay
	cd = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ce
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ay
	cf = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cf
	Fn789(m, b+896, b+176, b+160)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	cg = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = ch
	goto au
at:
	if k&4398046511104 != 0 {
		a1 = b + 896
		*(*int64)(unsafe.Add(a, uint32(a1)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(a1))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto m
n:
	if base.F64_ne(w, float64(0)) != 0 {
		L = s
		goto C
	}
	if K == 0 {
		goto S
	}
	a6 = -2147483648
	if s == a6 {
		goto aR
	}
	a7 = s + -1
aS:
	L = a7
	goto C
av:
	a5 = a4
	goto aw
aR:
	a7 = a6
	goto aS
ax:
	ab = 2147483647
	goto ay
}
func Fn875(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, D, T, a0, a1, a2, a3, a4, a5, a6, a7, a8, U, a9, ba, V int64
	var bb, bc, bd, be, W, X, bf, bg, bh, bi, bj, bk, bl, Y, Z, bm int64
	var bn, bo, bp, bq, br, E, bs, bt, bu, F, bv, bw, bx, by, bz, bA int64
	var aa, ab, bB, bC, bD, bE, bF, bG, bH, bI, G, ac, g, ad, ae, af int64
	var ag, bJ, bK, ah, bL, ai, bM, bN, bO, bP, H, bQ, bR, bS, aj, ak int64
	var bT, bU, bV, al, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, am int64
	var an, ao, b7, b8, b9, ca int64
	var cb, b, I, cc, ap, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, J int32
	var cn, co, cp, q, cq, f, cr, aq, cs, ct, ar, as, K, r, cu, cv int32
	var cw, cx, h, cy, at, s, au, cz, L, cA, cB, cC, av, cD, cE, cF int32
	var t, aw, cG, u, v, n, ax, ay, o, N, az, aA, O, aB, aC, aD int32
	var P, cH, aE, cI, cJ, cK, cL, aF, w, cM, p, aG, aH, aI, cN, aJ int32
	var cO, cP, aK, aL, cQ, cR, cS, Q, cT, aM, aN, cU, cV int32
	var aO, cW, cX, cY, aP, aQ, aR, aS, R, cZ, x, aT, y, i, e, c0 float64
	var c1, c2, j, S, aU, aV, z, aW, aX, k, c3, A, l, c4, c5, B float64
	var aY, aZ, C, c6, c float64
	d = 0
	cb = m.G0
	b = cb - 720
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = d
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	I = base.I32_wrap_i64(D)
	if I&-129 == 67 {
		goto h
	}
	if I < 6 {
		goto h
	}
	T = D & 4294967295
	aO = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(T == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aO) == 0) != 0 {
		goto h
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if a0&4294967167 != 67 {
		goto x
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = a2
y:
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = a6
	if I != 9 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = aO
	if T != 9 {
		goto c
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = a8
	Fn993(m, b+704, b+496)
	a = m.M
	cW = *(*float64)(unsafe.Add(a, uint32(b)+704))
	ap = base.I32_trunc_sat_f64_u(cW)
	if ap == 0 {
		goto z
	}
	cd = *(*int32)(unsafe.Add(a, _consts[1]))
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(cd+ap))))
	if ce != 0 {
		goto c
	}
z:
	U = 195
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = U
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ba
	V = 4674204249582731264
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = U
	Fn832(m, b+688, b+480, b+464)
	a = m.M
	cf = m.ExcPending
	if cf != 0 {
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if cg != 6 {
		goto c
	}
	cX = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.I32_trunc_sat_f64_u(cX) != 62544 {
		goto c
	}
	bb = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b))) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = be
	Fn857(m, l0, b+16, b)
	a = m.M
	ch = m.ExcPending
	if ch != 0 {
		goto a
	}
i:
	m.G0 = b + 720
	return
h:
	Fn1758(m, 42, 38104)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	a3 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = a4
	Fn694(m, b+704, b+512)
	a = m.M
	cc = m.ExcPending
	if cc == 0 {
		goto y
	}
a:
	return
c:
	W = 195
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = W
	X = 4674752905884991488
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = X
	bf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = W
	Fn832(m, b+608, b+448, b+432)
	a = m.M
	ci = m.ExcPending
	if ci != 0 {
		goto a
	}
	bh = *(*int64)(unsafe.Add(a, uint32(b)+616))
	if bh&4294967167 != 67 {
		goto A
	}
	bi = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bj
B:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Y
	Fn619(m, b+704, b+400, 103)
	a = m.M
	ck = m.ExcPending
	if ck != 0 {
		goto a
	}
	cY = *(*float64)(unsafe.Add(a, uint32(b)+704))
	if base.F64_ne(cY, float64(0)) != 0 {
		goto C
	}
	bm = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bp
	Fn535(m, l0, b+48, b+32)
	a = m.M
	cl = m.ExcPending
	if cl != 0 {
		goto a
	}
	goto i
A:
	bk = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bl
	Fn694(m, b+704, b+416)
	a = m.M
	cj = m.ExcPending
	if cj != 0 {
		goto a
	}
	goto B
C:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = br
	Fn619(m, b+704, b+384, 117)
	a = m.M
	cm = m.ExcPending
	if cm != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = E
	bs = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bs
	if 1 < uint64(E+-1) {
		goto D
	}
	aP = *(*float64)(unsafe.Add(a, uint32(b)+608))
	aQ = float64(0)
	if base.F64_gt(aP, aQ)|base.F64_lt(aP, aQ) != 1 {
		goto j
	}
n:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cr != 9 {
		goto o
	}
	cZ = *(*float64)(unsafe.Add(a, uint32(l1)))
	aq = f + base.I32_trunc_sat_f64_u(cZ)
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+20)))
	if cs != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = 0
E:
	ar = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(ar<<1)+uint32(_consts[3]))))
	K = ar * 12
	r = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[4])))
	cu = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[5])))
	if uint32(cu) <= uint32(r) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[4]))) = r + as
	cv = *(*int32)(unsafe.Add(a, _consts[6]))
	cw = 72
	*(*uint8)(unsafe.Add(a, uint32(cv+int32(uint32(r)>>4)))) = uint8(cw)
	h = r
G:
	cy = 0
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	s = at + h
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = cy
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 4
	au = h + 16
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	base.MemoryFill(m, at+au, int32(0), int32(32))
d:
	bF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = bI
	Fn535(m, b+704, b+288, b+272)
	a = m.M
	cz = m.ExcPending
	if cz != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+704))
	G = *(*int64)(unsafe.Add(a, uint32(b)+712))
	ac = G & 4294967295
	if ac != 7 {
		goto H
	}
	if base.I32_trunc_sat_f64_u(x) == 0 {
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = x
p:
	ag = 1
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ag
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = bK
	ah = 0
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ag
	Fn789(m, b+528, b+256, b+240)
	a = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
J:
	bL = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bL
	ai = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ai
	if ai&4294967167 != 67 {
		goto K
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bN
L:
	H = *(*int64)(unsafe.Add(a, uint32(b)+712))
	aT = *(*float64)(unsafe.Add(a, uint32(b)+704))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = H
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bQ
	Fn1842(m, b+704, h, b+208)
	a = m.M
	t = f + base.I32_trunc_sat_f64_u(aT)
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	if aw != -1 {
		P = aw
		goto q
	}
	y = float64(0)
	cG = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+8))
	v = *(*int32)(unsafe.Add(a, uint32(f+(cG-u)+-4)))
	if v < 0 {
		e = y
		goto e
	}
	n = base.I32_wrap_i64(H)
	if 83 <= n {
		goto M
	}
	o = 1
k:
	N = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if -1 < N {
		goto N
	}
	if v < u {
		e = y
		goto e
	}
	i = base.F64_floor(base.F64_div(base.F64_convert_i32_s(v-u), base.F64_convert_i32_u(o)))
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto r
	}
	O = base.I32_trunc_sat_f64_s(i)
O:
	if O < 0 {
		e = y
		goto e
	}
	aB = O
P:
	e = base.F64_convert_i32_u(aB)
e:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto s
	}
	P = base.I32_trunc_sat_f64_s(e)
q:
	if P != 0 {
		goto d
	}
	bR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bS
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cH != 9 {
		goto t
	}
	c0 = *(*float64)(unsafe.Add(a, uint32(l1)))
	aE = f + base.I32_trunc_sat_f64_u(c0)
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+20)))
	if cI != 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	cJ = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(cJ)
Q:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bV
	al = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = al
	if base.I32_wrap_i64(al) != 1 {
		goto R
	}
	c1 = *(*float64)(unsafe.Add(a, uint32(b)+576))
	j = c1
S:
	S = float64(0)
	if base.F64_gt(j, S)|base.F64_lt(j, S) != 1 {
		k = S
		goto f
	}
	if base.F64_eq(base.F64_abs(j), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		z = j
		goto T
	}
	aU = float64(0)
	aV = base.F64_trunc(j)
	if base.F64_eq(aV, aU) != 0 {
		k = aU
		goto f
	}
	z = aV
T:
	aW = float64(0)
	if base.F64_le(z, aW) != 0 {
		k = aW
		goto f
	}
	aX = float64(9.007199254740991e+15)
	if base.F64_gt(z, aX) != 0 {
		k = aX
		goto f
	}
	k = z
f:
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+704)) = k
	c3 = *(*float64)(unsafe.Add(a, uint32(b)+592))
	if base.F64_ne(c3, float64(0)) != 0 {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_add(k, float64(1))
V:
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = b6
	am = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = am
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cS != 9 {
		goto b
	}
	c6 = *(*float64)(unsafe.Add(a, uint32(l1)))
	Q = f + base.I32_trunc_sat_f64_u(c6)
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+20)))
	if cT != 0 {
		goto b
	}
	if am&4294967295 != 1 {
		goto b
	}
	c = *(*float64)(unsafe.Add(a, uint32(b)+560))
	if base.F64_ne(c, base.F64_trunc(c)) != 0 {
		goto b
	}
	if base.F64_gt(c, float64(2.147483647e+09)) != 0 {
		goto b
	}
	if base.F64_lt(c, float64(-2.147483648e+09)) != 0 {
		goto b
	}
	if base.F64_ne(c, float64(0)) != 0 {
		goto W
	}
	if base.F64_lt(base.F64_div(float64(1), c), float64(0)) != 0 {
		goto b
	}
W:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto u
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = base.I32_trunc_sat_f64_s(c)
	goto d
j:
	bv = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bw
	Fn619(m, b+704, b+352, 118)
	a = m.M
	cq = m.ExcPending
	if cq != 0 {
		goto a
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = by
	goto n
D:
	if E == 0 {
		goto j
	}
	bt = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = bu
	J = b + 368
	F = *(*int64)(unsafe.Add(a, uint32(J)+8))
	if F != 1 {
		goto X
	}
	aR = *(*float64)(unsafe.Add(a, uint32(J)))
	aS = float64(0)
	q = base.F64_gt(aR, aS) | base.F64_lt(aR, aS)
l:
	if q != 0 {
		goto n
	}
	goto j
X:
	R = *(*float64)(unsafe.Add(a, uint32(J)))
	if F&-129 == 67 {
		cn = 0
		co = *(*int32)(unsafe.Add(a, _consts[1]))
		cp = *(*int32)(unsafe.Add(a, uint32(co+base.I32_trunc_sat_f64_u(R))))
		q = base.B2i32(cp != cn)
		goto l
	}
	if F == 4 {
		q = base.F64_ne(R, float64(0))
		goto l
	}
	q = base.B2i32(base.I32_trunc_sat_f64_u(R) != 0)
	goto l
o:
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aa
	ab = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ab
	bB = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = aa
	bD = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = bE
	Fn794(m, b+688, b+336, b+320, b+304)
	a = m.M
	ct = m.ExcPending
	if ct != 0 {
		goto a
	}
	goto E
F:
	cx = Fn1760(m, as, 72)
	a = m.M
	h = cx
	goto G
g:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ae
	goto J
v:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = ad
	goto g
I:
	cD = *(*int32)(unsafe.Add(a, uint32(f+h)))
	if cD != 0 {
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto i
H:
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = x
	if ac != 72 {
		goto p
	}
	L = f + base.I32_trunc_sat_f64_u(x)
	cA = *(*int32)(unsafe.Add(a, uint32(L)))
	if cA == 0 {
		goto p
	}
	cB = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if cB == 0 {
		goto v
	}
	cC = *(*int32)(unsafe.Add(a, uint32(L)+4))
	g = *(*int64)(unsafe.Add(a, uint32(f+cC)))
	if g == 0 {
		goto v
	}
	if !(18444492273895866367 < uint64(g)) {
		*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+688)) = g
		goto g
	}
	if g&4398046511104 != 0 {
		av = b + 688
		*(*int64)(unsafe.Add(a, uint32(av)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(av))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto g
Y:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(h)
	goto i
K:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+608))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bP
	Fn694(m, b+704, b+224)
	a = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	goto L
M:
	if !(85 <= uint32(n)) {
		o = 2
		goto k
	}
	if !(87 <= uint32(n)) {
		o = 4
		goto k
	}
	if n == 90 {
		goto Z
	}
	ax = 8
aa:
	if n == 89 {
		goto ab
	}
	ay = ax
ac:
	o = ay
	goto k
Z:
	ax = 4
	goto aa
ab:
	ay = 2
	goto ac
r:
	if base.F64_lt(i, float64(0)) != 0 {
		goto ad
	}
	az = 2147483647
ae:
	if base.F64_ne(i, i) != 0 {
		goto af
	}
	aA = az
ag:
	O = aA
	goto O
N:
	if N*o+u <= v {
		aB = N
		goto P
	}
	e = y
	goto e
ad:
	az = -2147483648
	goto ae
af:
	aA = 0
	goto ag
s:
	if base.F64_lt(e, float64(0)) != 0 {
		goto ah
	}
	aC = 2147483647
ai:
	if base.F64_ne(e, e) != 0 {
		goto aj
	}
	aD = aC
ak:
	P = aD
	goto q
ah:
	aC = -2147483648
	goto ai
aj:
	aD = 0
	goto ak
t:
	aj = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = aj
	ak = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ak
	bT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aj
	Fn789(m, b+688, b+192, b+176)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	goto Q
R:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bX
	Fn477(m, b+704, b+160)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+704))
	j = c2
	goto S
U:
	bY = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b3
	aF = b + 688
	w = b + 144
	cM = m.G0
	p = cM - 16
	m.G0 = p
	A = *(*float64)(unsafe.Add(a, uint32(b+128)))
	l = base.F64_add(A, float64(1))
	c4 = *(*float64)(unsafe.Add(a, uint32(b+112)))
	if base.F64_eq(c4, float64(0)) != 0 {
		C = l
		goto m
	}
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	c5 = *(*float64)(unsafe.Add(a, uint32(w)))
	aH = base.I32_trunc_sat_f64_u(c5)
	aI = *(*int32)(unsafe.Add(a, uint32(aG+aH)))
	if aI != -1 {
		aJ = aI
		goto al
	}
	b4 = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(p))) = b5
	cN = Fn580(m, p)
	a = m.M
	aJ = cN
al:
	if base.F64_ge(l, base.F64_convert_i32_s(aJ)) != 0 {
		C = l
		goto m
	}
	cO = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if cO != 67 {
		C = l
		goto m
	}
	B = base.F64_add(base.F64_add(A, A), base.F64_convert_i32_u(aH))
	if base.F64_gt(B, float64(-2.147483649e+09)) == 0 {
		goto w
	}
	if base.F64_lt(B, float64(2.147483648e+09)) == 0 {
		goto w
	}
	aK = base.I32_trunc_sat_f64_s(B)
am:
	aL = aG + aK
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(aL)+6)))
	if uint32((cQ+8192)&65535) < 64512 {
		goto an
	}
	aY = base.F64_add(A, float64(2))
ao:
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(aL)+4)))
	if cR&64512 != 55296 {
		goto ap
	}
	aZ = aY
aq:
	C = aZ
m:
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(aF))) = C
	m.G0 = p + 16
	goto V
w:
	cP = Fn1747(m, B)
	a = m.M
	aK = cP
	goto am
an:
	aY = l
	goto ao
ap:
	aZ = l
	goto aq
b:
	an = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = an
	ao = 4643774165772402688
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = ao
	b7 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = an
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ca
	Fn794(m, b+688, b+96, b+80, b+64)
	a = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	goto d
u:
	if base.F64_lt(c, float64(0)) != 0 {
		goto ar
	}
	aM = 2147483647
as:
	if base.F64_ne(c, c) != 0 {
		goto at
	}
	aN = aM
au:
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aN
	goto d
ar:
	aM = -2147483648
	goto as
at:
	aN = 0
	goto au
}
func Fn877(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bz, bA, dq, dr, ds, dt, du, ap, dv, dw, dx, bB, aq, dy, dz, bC int64
	var bD, ar, bE, as, bF, bG, H, bH, bI, bJ, dA, dB, dC, bK, at, dD int64
	var dE, bL, bM, au, bN, av, bO, bP, I, bQ, bR, bS, dF, bT, J, dG int64
	var dH, dI, dJ, k, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV int64
	var dW, aw, bU, dX, dY, dZ, d0, bV, d1, d2, d3, bW, bX, bY, ax, d4 int64
	var d5, d6, d7, K, d8, d9, ea, eb, bZ, ec, ed, ee, ef, eg, eh, ei int64
	var ej, ek, b0, el, em, en, L, eo, ep, eq, er, b1, es, N, et, eu int64
	var ev, ew, b2, ex, ey, ez, b3, b4, eA, eB, eC, eD, l, b5, eE, eF int64
	var b6, eG, eH, eI, O, eJ, eK, eL, eM, b7, eN, P, eO, eP, eQ, eR int64
	var b8, eS int64
	var eT, b, b9, eU, eV, eW, n, ay, o, ca, cb, cc, eX, p, y, eY int32
	var eZ, e0, az, e1, cd, aA, Q, e2, e3, ce, e4, e5, e6, e7, cf, cg int32
	var aB, R, e8, e9, fa, ch, fb, q, z, fc, fd, fe, aC, ff, ci, aD int32
	var S, fg, fh, cj, fi, fj, fk, fl, r, ck, cl, aE, aF, T, U, V int32
	var fm, cm, fn, cn, fo, fp, aG, aH, co, aI, aJ, cp, fq, cq, s, cr int32
	var fr, cs, fs, ct, ft, cu, cv, aK, W, fu, fv, fw, fx, c, fy, cw int32
	var X, cx, cy, fz, Y, Z, aL, aM, aN, cz, cA, fA, cB, fB, aO, aa int32
	var ab, aP, aQ, aR, cC, cD, fC, fD, aS, fE, cE, fF, aT, cF, cG, cH int32
	var fG, fH, ac, ad, aU, aV, aW, cI, cJ, fI, cK, fJ, aX, ae, aY, h int32
	var i, cL, fK, af, ag, A, cM, cN, B, aZ, cO, cP, a0, cQ, cR, cS int32
	var e, cT, cU, a1, a2, a3, fL, cV, a4, cW, fM, fN, fO, fP, fQ, cX int32
	var cY, cZ, a5, a6, C, ah, a7, fR, fS, c0, t, ai, a8, a9, ba, c1 int32
	var c2, fT, fU, bb, fV, bc, bd, c3, be, fW, bf, bg, c4, c5, c6, c7 int32
	var c8, D, E, F, G, bh, fX, fY, fZ, f0, c9, da, db, f1, dc, dd int32
	var bi, f2, de, u, aj, bj, bk, bl, df, dg, f3, f4, bm, f5, dh, bn int32
	var di, bo, ak, bp, f6, f, dj, v, al, bq, br, bs, dk, dl, f7, f8 int32
	var bt, f9 int32
	var ga, gb, gc, bu, bv, bw, dm, bx, dn, by, do, am, g, w, gd, ge float64
	var an, x, d, gf, gg, gh, j, gi, gj, dp, gk, gl, gm, gn, ao, gp float64
	var gq, gr, gs float64
	_, _, _, _, _, _ = eZ, e4, e7, fd, fi, fl
	bz = 0
	eT = m.G0
	b = eT - 976
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	b9 = base.I32_wrap_i64(bA)
	switch b9 {
	case 0:
		goto N
	case 1, 2, 3, 4, 5, 6:
		goto p
	case 7:
		goto O
	default:
	}
	if b9 == 67 {
		J = bA
		goto g
	}
p:
	dq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if dq&4294967167 != 67 {
		goto P
	}
	dr = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = ds
Q:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = ap
	dv = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(l1))) = dv
	if base.I32_wrap_i64(ap) != 195 {
		J = ap
		goto g
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	gb = *(*float64)(unsafe.Add(a, uint32(l1)))
	ay = base.I32_trunc_sat_f64_u(gb)
	o = *(*int32)(unsafe.Add(a, uint32(n+ay)))
	ca = o << 1
	cb = ca + 6
	if uint32(cb) < 8193 {
		goto R
	}
	cc = 67
	eX = m.G0
	p = eX - 32
	m.G0 = p
	y = cb
q:
	eY = *(*int32)(unsafe.Add(a, _consts[34]))
	if eY != 0 {
		goto S
	}
	Fn1762(m)
	a = m.M
	goto q
g:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s&-129 == 67 {
		goto c
	}
	if s < 6 {
		goto c
	}
	gc = *(*float64)(unsafe.Add(a, uint32(l2)))
	cr = 0
	if base.B2i32(s != 7)|base.B2i32(base.I32_trunc_sat_f64_u(gc) != cr) == cr {
		goto c
	}
	dG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = dG
	dH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dH
	dI = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = dI
	dJ = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dJ
	Fn832(m, b+960, b+688, b+672)
	a = m.M
	fr = m.ExcPending
	if fr != 0 {
		goto a
	}
	bu = *(*float64)(unsafe.Add(a, uint32(b)+960))
	k = *(*int64)(unsafe.Add(a, uint32(b)+968))
	if k == 1 {
		goto h
	}
	if base.I32_wrap_i64(k) != 6 {
		goto T
	}
	cs = base.I32_trunc_sat_f64_u(bu)
	if cs != 62528 {
		ct = cs
		goto r
	}
	dK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dO
	dP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dP
	Fn785(m, l0, b+96, b+80, b+64)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
i:
	m.G0 = b + 976
	return
O:
	ga = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ga) != 0 {
		goto p
	}
	Fn1758(m, 42, 38912)
	a = m.M
	eV = m.ExcPending
	if eV != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	Fn1758(m, 42, 38912)
	a = m.M
	eU = m.ExcPending
	if eU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
P:
	dt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = du
	Fn694(m, b+960, b+704)
	a = m.M
	eW = m.ExcPending
	if eW != 0 {
		goto a
	}
	goto Q
j:
	*(*int32)(unsafe.Add(a, uint32(n+r))) = o
	if o == 0 {
		goto s
	}
	ck = o & 3
	if uint32(o) < 4 {
		aH = 0
		goto U
	}
	cl = 0
	aE = r
	aF = ay
V:
	T = n + aE
	U = 4
	V = n + aF
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(V+U))))
	*(*uint16)(unsafe.Add(a, uint32(T+U))) = uint16(fm)
	cm = 6
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(V+5))))
	*(*uint16)(unsafe.Add(a, uint32(T+cm))) = uint16(fn)
	cn = 8
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(V+cm))))
	*(*uint16)(unsafe.Add(a, uint32(T+cn))) = uint16(fo)
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(V+7))))
	*(*uint16)(unsafe.Add(a, uint32(T+10))) = uint16(fp)
	aG = cl + U
	if o&-4 != aG {
		cl = aG
		aE = aE + cn
		aF = aF + U
		goto V
	}
	if ck == 0 {
		goto s
	}
	aH = aG
U:
	co = 4
	aI = aH + ay + n + co
	aJ = r + aH<<1 + n + co
	cp = ck
W:
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	*(*uint16)(unsafe.Add(a, uint32(aJ))) = uint16(fq)
	cq = cp + -1
	if cq != 0 {
		aI = aI + 1
		aJ = aJ + 2
		cp = cq
		goto W
	}
s:
	bT = 67
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = bT
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(r)
	J = bT
	goto g
R:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ca+13)>>3))+uint32(_consts[88]))))
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(cf<<1)+uint32(_consts[3]))))
	aB = cf * 12
	R = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[4])))
	e8 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[5])))
	if uint32(e8) <= uint32(R) {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[4]))) = R + cg
	e9 = *(*int32)(unsafe.Add(a, _consts[6]))
	fa = 67
	*(*uint8)(unsafe.Add(a, uint32(e9+int32(uint32(R)>>4)))) = uint8(fa)
	r = R
	goto j
Y:
	r = ce
	goto j
Z:
	e4 = 0
	e5 = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(p+16))) = e5
	*(*int32)(unsafe.Add(a, uint32(p))) = y
	dA = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = int64(uint64(dA) >> 20)
	e6 = *(*int32)(unsafe.Add(a, _consts[91]))
	e7 = Fn1732(m, e6, 33561946, p)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.G0 = p + 32
	goto Y
aa:
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[4]))) = Q + cd
	e3 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(e3+int32(uint32(Q)>>4)))) = uint8(cc)
	ce = Q
	goto t
S:
	eZ = 0
	dw = *(*int64)(unsafe.Add(a, _consts[92]))
	dx = *(*int64)(unsafe.Add(a, _consts[93]))
	bB = dw + dx
	aq = int64(*(*uint32)(unsafe.Add(a, _consts[94])))
	dy = *(*int64)(unsafe.Add(a, _consts[95]))
	if dy < 51 {
		as = aq
		goto ab
	}
	dz = *(*int64)(unsafe.Add(a, _consts[96]))
	bC = dz << 1
	bD = 134217728
	if bC < bD {
		goto ac
	}
	ar = bD
ad:
	if aq < ar {
		goto ae
	}
	bE = aq
af:
	as = bE
ab:
	bF = 134217728
	bG = int64(*(*uint32)(unsafe.Add(a, _consts[89])))
	if uint64(bG) < uint64(bF) {
		goto ag
	}
	H = 0
ah:
	bH = 1048576
	if uint64(bH) < uint64(H) {
		goto ai
	}
	bI = bH
aj:
	if uint64(H) < uint64(as) {
		goto ak
	}
	bJ = as
al:
	if bB < bJ {
		goto am
	}
	*(*int64)(unsafe.Add(a, _consts[92])) = 0
	Fn1781(m, bB)
	a = m.M
am:
	if uint32(y) < 8193 {
		goto an
	}
	e0 = Fn1782(m, y, cc)
	a = m.M
	ce = e0
	goto t
ac:
	ar = bC
	goto ad
ae:
	bE = ar
	goto af
ag:
	H = int64(uint64(bF-bG) >> 2)
	goto ah
ai:
	bI = H
	goto aj
ak:
	bJ = bI
	goto al
an:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(y+7)>>3))+uint32(_consts[88]))))
	e1 = Fn1780(m, az)
	a = m.M
	if e1 == 0 {
		goto Z
	}
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(az<<1)+uint32(_consts[3]))))
	aA = az * 12
	Q = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[4])))
	e2 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[5])))
	if uint32(e2) <= uint32(Q) {
		y = cd
		goto q
	}
	goto aa
X:
	ch = 67
	fb = m.G0
	q = fb - 32
	m.G0 = q
	z = cg
u:
	fc = *(*int32)(unsafe.Add(a, _consts[34]))
	if fc != 0 {
		goto ao
	}
	Fn1762(m)
	a = m.M
	goto u
ap:
	r = cj
	goto j
aq:
	fi = 0
	fj = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(q+16))) = fj
	*(*int32)(unsafe.Add(a, uint32(q))) = z
	dF = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = int64(uint64(dF) >> 20)
	fk = *(*int32)(unsafe.Add(a, _consts[91]))
	fl = Fn1732(m, fk, 33561946, q)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.G0 = q + 32
	goto ap
ar:
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[4]))) = S + ci
	fh = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(fh+int32(uint32(S)>>4)))) = uint8(ch)
	cj = S
	goto v
ao:
	fd = 0
	dB = *(*int64)(unsafe.Add(a, _consts[92]))
	dC = *(*int64)(unsafe.Add(a, _consts[93]))
	bK = dB + dC
	at = int64(*(*uint32)(unsafe.Add(a, _consts[94])))
	dD = *(*int64)(unsafe.Add(a, _consts[95]))
	if dD < 51 {
		av = at
		goto as
	}
	dE = *(*int64)(unsafe.Add(a, _consts[96]))
	bL = dE << 1
	bM = 134217728
	if bL < bM {
		goto at
	}
	au = bM
au:
	if at < au {
		goto av
	}
	bN = at
aw:
	av = bN
as:
	bO = 134217728
	bP = int64(*(*uint32)(unsafe.Add(a, _consts[89])))
	if uint64(bP) < uint64(bO) {
		goto ax
	}
	I = 0
ay:
	bQ = 1048576
	if uint64(bQ) < uint64(I) {
		goto az
	}
	bR = bQ
aA:
	if uint64(I) < uint64(av) {
		goto aB
	}
	bS = av
aC:
	if bK < bS {
		goto aD
	}
	*(*int64)(unsafe.Add(a, _consts[92])) = 0
	Fn1781(m, bK)
	a = m.M
aD:
	if uint32(z) < 8193 {
		goto aE
	}
	fe = Fn1782(m, z, ch)
	a = m.M
	cj = fe
	goto v
at:
	au = bL
	goto au
av:
	bN = au
	goto aw
ax:
	I = int64(uint64(bO-bP) >> 2)
	goto ay
az:
	bR = I
	goto aA
aB:
	bS = bR
	goto aC
aE:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(z+7)>>3))+uint32(_consts[88]))))
	ff = Fn1780(m, aC)
	a = m.M
	if ff == 0 {
		goto aq
	}
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(aC<<1)+uint32(_consts[3]))))
	aD = aC * 12
	S = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[4])))
	fg = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[5])))
	if uint32(fg) <= uint32(S) {
		z = ci
		goto u
	}
	goto ar
aF:
	Fn1758(m, 42, 38976)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cu = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(cu<<1)+uint32(_consts[3]))))
	aK = cu * 12
	W = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[4])))
	fu = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[5])))
	if uint32(fu) <= uint32(W) {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[4]))) = W + cv
	fv = *(*int32)(unsafe.Add(a, _consts[6]))
	fw = 72
	*(*uint8)(unsafe.Add(a, uint32(fv+int32(uint32(W)>>4)))) = uint8(fw)
	c = W
aH:
	fy = 0
	cw = *(*int32)(unsafe.Add(a, _consts[1]))
	X = cw + c
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = fy
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = 4
	cx = c + 16
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = cx
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	base.MemoryFill(m, cw+cx, int32(0), int32(32))
	bv = base.F64_convert_i32_u(c)
	bw = *(*float64)(unsafe.Add(a, uint32(l3)))
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	bU = aw & 4294967295
	if bU != 0 {
		goto aI
	}
	cy = base.I32_trunc_sat_f64_u(bw)
	if cy == 0 {
		goto aJ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aw
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = bw
	if cy == 0 {
		goto aK
	}
aL:
	dZ = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = d0
	Fn477(m, b+960, b+656)
	a = m.M
	fz = m.ExcPending
	if fz != 0 {
		goto a
	}
aM:
	dm = *(*float64)(unsafe.Add(a, uint32(b)+960))
	if 9218868437227405311 < base.I64_reinterpret_f64(dm)&9223372036854775807 {
		am = float64(0)
		goto aN
	}
	bx = base.F64_trunc(dm)
	dn = float64(4.294967296e+09)
	by = base.F64_copysign(base.F64_sub(bx, base.F64_mul(base.F64_trunc(base.F64_mul(bx, float64(2.3283064365386963e-10))), dn)), bx)
	if base.F64_lt(by, float64(0)) != 0 {
		goto aO
	}
	do = by
aP:
	am = do
aN:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l3))) = am
	if s != 0 {
		w = am
		goto w
	}
	if base.F64_ne(am, float64(0)) != 0 {
		goto k
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	aL = Z + c
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if uint32(aM) <= uint32(Y) {
		aO = Z
		goto x
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if uint32(aN) <= uint32(Y) {
		aO = Z
		goto x
	}
	if uint32(aM) < uint32(aN) {
		goto aQ
	}
	cz = aN
aR:
	cA = (cz - Y) << 3
	if cA == 0 {
		goto aS
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	cB = 0
	base.MemoryFill(m, Z+fA+cB, cB, cA)
aS:
	fB = *(*int32)(unsafe.Add(a, _consts[1]))
	aO = fB
x:
	*(*int32)(unsafe.Add(a, uint32(aO+c))) = Y
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
d:
	*(*float64)(unsafe.Add(a, uint32(l0))) = bv
	goto i
h:
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = k
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dW
	Fn1166(m, l0, b+48, b+32, b+16, b)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	goto i
r:
	if k != 7 {
		goto h
	}
	if ct == 0 {
		goto c
	}
	goto h
T:
	if k == 0 {
		goto c
	}
	ct = base.I32_trunc_sat_f64_u(bu)
	goto r
aG:
	fx = Fn1760(m, cv, 72)
	a = m.M
	c = fx
	goto aH
y:
	d6 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = d6
	d7 = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(l2))) = d7
	if base.F64_ne(w, float64(0)) != 0 {
		goto aT
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	aU = ad + c
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if uint32(aV) <= uint32(ac) {
		aX = ad
		goto z
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if uint32(aW) <= uint32(ac) {
		aX = ad
		goto z
	}
	if uint32(aV) < uint32(aW) {
		goto aU
	}
	cI = aW
aV:
	cJ = (cI - ac) << 3
	if cJ == 0 {
		goto aW
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	cK = 0
	base.MemoryFill(m, ad+fI+cK, cK, cJ)
aW:
	fJ = *(*int32)(unsafe.Add(a, _consts[1]))
	aX = fJ
z:
	*(*int32)(unsafe.Add(a, uint32(aX+c))) = ac
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto d
aX:
	d4 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = d5
	Fn694(m, b+960, b+640)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	goto y
l:
	cH = *(*int32)(unsafe.Add(a, _consts[1]))
	fG = *(*int32)(unsafe.Add(a, uint32(cH+c)+4))
	*(*int64)(unsafe.Add(a, uint32(cH+fG))) = ax
	*(*float64)(unsafe.Add(a, uint32(l0))) = bv
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto i
m:
	ax = J<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto l
aY:
	if base.F64_ge(g, float64(0)) == 0 {
		goto aZ
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto m
	}
aZ:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto A
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto A
	}
	cG = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
a0:
	ax = base.I64_extend_i32_u(cG) | -2212217395085312
	goto l
a1:
	bW = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(bW) {
		goto a2
	}
	bX = bW
a3:
	ax = bX
	goto l
w:
	d1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d1&4294967167 != 67 {
		goto aX
	}
	d2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = d3
	goto y
k:
	aa = 1
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	aP = ab + c
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if uint32(aQ) <= uint32(aa) {
		aS = ab
		goto B
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if uint32(aR) <= uint32(aa) {
		aS = ab
		goto B
	}
	if uint32(aQ) < uint32(aR) {
		goto a4
	}
	cC = aR
a5:
	cD = (cC - aa) << 3
	if cD == 0 {
		goto a6
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	base.MemoryFill(m, ab+fC+8, int32(0), cD)
a6:
	fD = *(*int32)(unsafe.Add(a, _consts[1]))
	aS = fD
B:
	*(*int32)(unsafe.Add(a, uint32(aS+c))) = aa
	g = *(*float64)(unsafe.Add(a, uint32(l1)))
	bV = J + -1
	if 3 < uint64(bV) {
		goto m
	}
	switch base.I32_wrap_i64(bV) {
	default:
		goto a1
	case 1, 2:
		goto m
	case 3:
		goto aY
	}
C:
	w = float64(4.294967295e+09)
	goto w
aJ:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4751297606873776128
	if s == 0 {
		goto k
	}
	goto C
aK:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4751297606873776128
	if s != 0 {
		goto C
	}
	goto k
aI:
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = aw
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = bw
	if bU != 1 {
		goto aL
	}
	dX = *(*int64)(unsafe.Add(a, uint32(b)+952))
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = dY
	goto aM
aO:
	do = base.F64_add(by, dn)
	goto aP
aQ:
	cz = aM
	goto aR
a4:
	cC = aQ
	goto a5
a2:
	bX = 9221120237041090560
	goto a3
A:
	fE = 0
	cE = Fn1738(m, fE, 4)
	a = m.M
	fF = *(*int32)(unsafe.Add(a, _consts[1]))
	aT = cE + fF
	bY = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(aT)+8)) = bY
	*(*int32)(unsafe.Add(a, uint32(aT))) = base.F64_lt(g, float64(0))
	if uint64(bY) < 4294967296 {
		goto a7
	}
	cF = 2
a8:
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = cF
	cG = cE
	goto a0
a7:
	cF = 1
	goto a8
aT:
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	gd = *(*float64)(unsafe.Add(a, uint32(l1)))
	aY = ae + base.I32_trunc_sat_f64_u(gd)
	h = *(*int32)(unsafe.Add(a, uint32(aY)))
	ge = *(*float64)(unsafe.Add(a, uint32(l2)))
	i = ae + base.I32_trunc_sat_f64_u(ge)
	cL = *(*int32)(unsafe.Add(a, uint32(i)))
	if cL != -1 {
		e = cL
		goto D
	}
	an = float64(0)
	fK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	af = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(ae+(fK-af)+-4)))
	if ag < 0 {
		d = an
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 83 <= A {
		goto a9
	}
	B = 1
n:
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if -1 < aZ {
		goto ba
	}
	if ag < af {
		d = an
		goto e
	}
	x = base.F64_floor(base.F64_div(base.F64_convert_i32_s(ag-af), base.F64_convert_i32_u(B)))
	if base.F64_gt(x, float64(-2.147483649e+09)) == 0 {
		goto E
	}
	if base.F64_lt(x, float64(2.147483648e+09)) == 0 {
		goto E
	}
	a0 = base.I32_trunc_sat_f64_s(x)
bb:
	if a0 < 0 {
		d = an
		goto e
	}
	cQ = a0
bc:
	d = base.F64_convert_i32_u(cQ)
e:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto F
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto F
	}
	e = base.I32_trunc_sat_f64_s(d)
D:
	switch e {
	case 0:
		goto bd
	case 1:
		goto be
	default:
	}
	if e <= h {
		goto bf
	}
	ey = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ez
	Fn1842(m, b+960, c, b+112)
	a = m.M
	gm = *(*float64)(unsafe.Add(a, uint32(b)+960))
	f = base.I32_trunc_sat_f64_s(gm)
b:
	dj = 0
	if dj < f {
		goto bg
	}
	v = dj
bh:
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	bq = al + c
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	if uint32(br) <= uint32(v) {
		bt = al
		goto G
	}
	bs = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	if uint32(bs) <= uint32(v) {
		bt = al
		goto G
	}
	if uint32(br) < uint32(bs) {
		goto bi
	}
	dk = bs
bj:
	dl = (dk - v) << 3
	if dl == 0 {
		goto bk
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	base.MemoryFill(m, al+f7+v<<3, int32(0), dl)
bk:
	f8 = *(*int32)(unsafe.Add(a, _consts[1]))
	bt = f8
G:
	*(*int32)(unsafe.Add(a, uint32(bt+c))) = v
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto d
aU:
	cI = aV
	goto aV
a9:
	if !(85 <= uint32(A)) {
		B = 2
		goto n
	}
	if !(87 <= uint32(A)) {
		B = 4
		goto n
	}
	if A == 90 {
		goto bl
	}
	cM = 8
bm:
	if A == 89 {
		goto bn
	}
	cN = cM
bo:
	B = cN
	goto n
bl:
	cM = 4
	goto bm
bn:
	cN = 2
	goto bo
E:
	if base.F64_lt(x, float64(0)) != 0 {
		goto bp
	}
	cO = 2147483647
bq:
	if base.F64_ne(x, x) != 0 {
		goto br
	}
	cP = cO
bs:
	a0 = cP
	goto bb
ba:
	if aZ*B+af <= ag {
		cQ = aZ
		goto bc
	}
	d = an
	goto e
bp:
	cO = -2147483648
	goto bq
br:
	cP = 0
	goto bs
F:
	if base.F64_lt(d, float64(0)) != 0 {
		goto bt
	}
	cR = 2147483647
bu:
	if base.F64_ne(d, d) != 0 {
		goto bv
	}
	cS = cR
bw:
	e = cS
	goto D
bt:
	cR = -2147483648
	goto bu
bv:
	cS = 0
	goto bw
be:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = 0
	cW = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cW == 67 {
		goto bx
	}
	if cW != 195 {
		goto by
	}
	fM = *(*int32)(unsafe.Add(a, uint32(i)))
	if fM < 1 {
		goto bz
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	j = base.F64_convert_i32_u(fN)
bA:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto H
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto H
	}
	cZ = base.I32_trunc_sat_f64_s(j)
bB:
	if 1 <= h {
		goto bC
	}
	be = 0
	dp = float64(0)
bD:
	if base.F64_gt(w, base.F64_convert_i32_s(be)) == 0 {
		f = be
		goto b
	}
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+864)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = N
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_s(h)
	et = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	eu = *(*int64)(unsafe.Add(a, uint32(l1)))
	ev = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = N
	ew = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = ew
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = eu
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = et
	Fn634(m, b+960, b+400, b+384, b+368)
	a = m.M
	fW = m.ExcPending
	if fW != 0 {
		goto a
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	gk = *(*float64)(unsafe.Add(a, uint32(b)+960))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = b2
	ex = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ex
	Fn1842(m, b+960, c, b+352)
	a = m.M
	gl = *(*float64)(unsafe.Add(a, uint32(b)+960))
	f = base.I32_trunc_sat_f64_s(gl)
	goto b
bd:
	cT = 0
	if h < 1 {
		f = cT
		goto b
	}
	if base.F64_gt(w, float64(0)) == 0 {
		f = cT
		goto b
	}
	cU = 0
	a1 = cU
	a2 = cU
bE:
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_convert_i32_u(a1)
	a3 = a1 + 1
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = base.F64_convert_i32_u(a3)
	d8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = d9
	ea = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = ea
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = K
	eb = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = eb
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = K
	Fn634(m, b+960, b+624, b+608, b+592)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+968))
	gf = *(*float64)(unsafe.Add(a, uint32(b)+960))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bZ
	ec = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ec
	Fn1842(m, b+960, c, b+576)
	a = m.M
	if h <= a3 {
		goto bF
	}
	cV = a2 + 1
	if cV < a2 {
		goto bG
	}
	a4 = cV
bH:
	if base.F64_gt(w, base.F64_convert_i32_s(a4)) != 0 {
		a1 = a3
		a2 = a4
		goto bE
	}
bF:
	gg = *(*float64)(unsafe.Add(a, uint32(b)+960))
	f = base.I32_trunc_sat_f64_s(gg)
	goto b
bG:
	a4 = 2147483647
	goto bH
I:
	gh = *(*float64)(unsafe.Add(a, uint32(b)+960))
	j = gh
	goto bA
bx:
	eh = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = eh
	ei = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = ej
	ek = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ek
	Fn577(m, b+960, b+560, b+544)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	goto I
by:
	Fn1758(m, 42, 38976)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	ed = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = ed
	ee = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ee
	ef = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ef
	eg = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = eg
	Fn996(m, b+960, b+528, b+512)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	goto I
H:
	if base.F64_lt(j, float64(0)) != 0 {
		goto bI
	}
	cX = 2147483647
bJ:
	if base.F64_ne(j, j) != 0 {
		goto bK
	}
	cY = cX
bL:
	cZ = cY
	goto bB
bI:
	cX = -2147483648
	goto bJ
bK:
	cY = 0
	goto bL
bC:
	a5 = 0
	a6 = aY + 4
	C = a5
	ah = a5
	a7 = a5
bM:
	fR = int32(*(*uint16)(unsafe.Add(a, uint32(a6))))
	if cZ != fR {
		bc = C
		bd = a7
		goto J
	}
	*(*float64)(unsafe.Add(a, uint32(b)+912)) = base.F64_convert_i32_s(C)
	b0 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b0
	el = *(*int64)(unsafe.Add(a, uint32(b)+912))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = el
	em = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = em
	en = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = en
	fS = Fn1861(m, b+496, b+480)
	a = m.M
	if 1 < uint32(fS) {
		goto bN
	}
	c0 = 0
	if c0 < C {
		goto bO
	}
	t = c0
bP:
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	a8 = ai + c
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if uint32(a9) <= uint32(t) {
		bb = ai
		goto K
	}
	ba = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	if uint32(ba) <= uint32(t) {
		bb = ai
		goto K
	}
	if uint32(a9) < uint32(ba) {
		goto bQ
	}
	c1 = ba
bR:
	c2 = (c1 - t) << 3
	if c2 == 0 {
		goto bS
	}
	fT = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	base.MemoryFill(m, ai+fT+t<<3, int32(0), c2)
bS:
	fU = *(*int32)(unsafe.Add(a, _consts[1]))
	bb = fU
K:
	*(*int32)(unsafe.Add(a, uint32(bb+c))) = t
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto d
bT:
	be = bc
	dp = base.F64_convert_i32_s(bd)
	goto bD
J:
	c3 = ah + 1
	if c3 < h {
		a6 = a6 + 2
		C = bc
		ah = c3
		a7 = bd
		goto bM
	}
	goto bT
bN:
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_s(a7)
	*(*float64)(unsafe.Add(a, uint32(b)+880)) = base.F64_convert_i32_u(ah)
	eo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ep = *(*int64)(unsafe.Add(a, uint32(l1)))
	eq = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = eq
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = L
	er = *(*int64)(unsafe.Add(a, uint32(b)+880))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = er
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ep
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = eo
	Fn634(m, b+960, b+464, b+448, b+432)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	gi = *(*float64)(unsafe.Add(a, uint32(b)+960))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = gi
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = b1
	es = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = es
	Fn1842(m, b+960, c, b+416)
	a = m.M
	gj = *(*float64)(unsafe.Add(a, uint32(b)+960))
	bc = base.I32_trunc_sat_f64_s(gj)
	bd = ah + 1
	goto J
bO:
	t = C
	goto bP
bQ:
	c1 = a9
	goto bR
bf:
	bf = 0
	bg = h - e
	if bg < bf {
		ak = bf
		bp = bf
		goto o
	}
	c4 = 1
	if c4 < e {
		goto bU
	}
	c5 = c4
bV:
	c6 = 4
	c7 = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	D = c7
	E = c7
bW:
	F = E
bX:
	if 1 <= e {
		goto bY
	}
	bi = E
bZ:
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_convert_i32_s(D)
	b6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = b6
	eG = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = eG
	eH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = eI
	f2 = Fn1861(m, b+272, b+256)
	a = m.M
	if 1 < uint32(f2) {
		goto b0
	}
	de = 0
	if de < D {
		goto b1
	}
	u = de
b2:
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	bj = aj + c
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if uint32(bk) <= uint32(u) {
		bm = aj
		goto L
	}
	bl = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	if uint32(bl) <= uint32(u) {
		bm = aj
		goto L
	}
	if uint32(bk) < uint32(bl) {
		goto b3
	}
	df = bl
b4:
	dg = (df - u) << 3
	if dg == 0 {
		goto b5
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	base.MemoryFill(m, aj+f3+u<<3, int32(0), dg)
b5:
	f4 = *(*int32)(unsafe.Add(a, _consts[1]))
	bm = f4
L:
	*(*int32)(unsafe.Add(a, uint32(bm+c))) = u
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	goto d
o:
	if base.F64_gt(w, base.F64_convert_i32_s(ak)) == 0 {
		f = ak
		goto b
	}
	P = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = P
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_s(bp)
	*(*float64)(unsafe.Add(a, uint32(b)+720)) = base.F64_convert_i32_s(h)
	eO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	eP = *(*int64)(unsafe.Add(a, uint32(l1)))
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = eQ
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	eR = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = eR
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = eP
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = eO
	Fn634(m, b+960, b+176, b+160, b+144)
	a = m.M
	f6 = m.ExcPending
	if f6 != 0 {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	gr = *(*float64)(unsafe.Add(a, uint32(b)+960))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b8
	eS = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = eS
	Fn1842(m, b+960, c, b+128)
	a = m.M
	gs = *(*float64)(unsafe.Add(a, uint32(b)+960))
	f = base.I32_trunc_sat_f64_s(gs)
	goto b
bU:
	c5 = e
	goto bV
b6:
	ak = D
	bp = E
	goto o
f:
	di = F + 1
	if di < F {
		goto b7
	}
	bo = di
b8:
	if bo <= bg {
		F = bo
		goto bX
	}
	goto b6
bY:
	if base.B2i32(c8|128 == 195) == 0 {
		goto aF
	}
	G = 0
	bh = aY + c6 + F<<1
b9:
	fX = int32(*(*uint16)(unsafe.Add(a, uint32(bh))))
	if c8 != 195 {
		goto ca
	}
	b3 = 1
	fY = *(*int32)(unsafe.Add(a, uint32(i)))
	if fY <= G {
		l = b3
		ao = math.Float64frombits(uint64(0x7ff8000000000000))
		goto M
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(i+c6+G))))
	l = b3
	ao = base.F64_convert_i32_u(fZ)
M:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = ao
	c9 = fX & 65535
	*(*float64)(unsafe.Add(a, uint32(b)+960)) = base.F64_convert_i32_u(c9)
	b5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = b5
	eE = *(*int64)(unsafe.Add(a, uint32(b)+928))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = eE
	eF = *(*int64)(unsafe.Add(a, uint32(b)+960))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = eF
	da = Fn1863(m, b+304, b+288)
	a = m.M
	if da != 2 {
		dc = da
		goto cb
	}
	if base.I32_wrap_i64(l) == 2 {
		goto f
	}
	if l&4294967167 != 67 {
		goto f
	}
	if c9 != 0 {
		goto f
	}
	db = base.I32_trunc_sat_f64_u(ao)
	if db == 0 {
		goto cc
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(ae+db)))
	dc = base.B2i32(f1 == 0)
cb:
	if dc == 0 {
		goto f
	}
cc:
	dd = G + 1
	if c5 != dd {
		G = dd
		bh = bh + 2
		goto b9
	}
	bi = F
	goto bZ
ca:
	b4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = b4
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(G)
	eA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	eB = *(*int64)(unsafe.Add(a, uint32(l2)))
	eC = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = eC
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = eB
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = eA
	Fn577(m, b+960, b+336, b+320)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	eD = *(*int64)(unsafe.Add(a, uint32(b)+968))
	gn = *(*float64)(unsafe.Add(a, uint32(b)+960))
	l = eD
	ao = gn
	goto M
b0:
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+928)) = bv
	O = 1
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = O
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_convert_i32_s(E)
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = base.F64_convert_i32_s(bi)
	eJ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = eL
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = O
	eM = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = O
	Fn634(m, b+960, b+240, b+224, b+208)
	a = m.M
	f5 = m.ExcPending
	if f5 != 0 {
		goto a
	}
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+968))
	gp = *(*float64)(unsafe.Add(a, uint32(b)+960))
	*(*float64)(unsafe.Add(a, uint32(b)+944)) = gp
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = b7
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = b7
	eN = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = eN
	Fn1842(m, b+960, c, b+192)
	a = m.M
	gq = *(*float64)(unsafe.Add(a, uint32(b)+960))
	dh = base.I32_trunc_sat_f64_s(gq)
	bn = bi + e
	if bn <= bg {
		D = dh
		E = bn
		goto bW
	}
	ak = dh
	bp = bn
	goto o
b1:
	u = D
	goto b2
b3:
	df = bk
	goto b4
b7:
	bo = 2147483647
	goto b8
bg:
	v = f
	goto bh
bi:
	dk = br
	goto bj
}
func Fn891(m *base.Module) int32 {
	b := m.M
	var a2, a, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br int32
	var x, y, z, A, B, c, bs, bt, bu, bv, C, D, E, d, F, bw int64
	var bx, G, H, I, e, J, by, bz, K, L, N, O, f, bA, bB, P int64
	var Q, R, S, g, bC, bD, T, U, V, W, h, bE, bF, X, Y, Z int64
	var aa, i, bG, bH, ab, ac, ad, ae, j, bI, bJ, af, ag, ah, ai, k int64
	var bK, bL, aj, ak, al, am, l, bM, bN, an, ao, ap, aq, n, bO, bP int64
	var ar, as, at, au, o, bQ, bR, av, aw, ax, ay, p, bS, bT, az, aA int64
	var aB, aC, q, bU, bV, aD, aE, aF, aG, r, bW, bX, aH, aI, aJ, aK int64
	var s, bY, bZ, aL, b0, b1, b2, b3, b4, aM, aN, aO, aP, t, b5, b6 int64
	var aQ, aR, aS, aT, u, b7, b8, aU, aV, aW, aX, v, b9, ca, aY, aZ int64
	var a0, a1, w, cb, cc int64
	a2 = m.G0
	a = a2 - 2368
	m.G0 = a
	x = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = x
	a3 = *(*int32)(unsafe.Add(b, _consts[107]))
	if a3 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[107])) = 1
	y = 4678109714884591616
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = y
	z = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = z
	Fn797(m, a+2352, a+1328)
	b = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	A = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = A
	B = 4678817800372879360
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = B
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = c
	bs = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = bs
	bt = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = bt
	bu = *(*int64)(unsafe.Add(b, _consts[108]))
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = bu
	bv = *(*int64)(unsafe.Add(b, _consts[109]))
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = bv
	Fn649(m, a+2288, a+1312, a+1296, a+1280, a+1264, 3)
	b = m.M
	a5 = m.ExcPending
	if a5 != 0 {
		goto a
	}
	C = 4674239433954820096
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = C
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = D
	E = 4678818899884507136
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = E
	d = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = d
	F = 4678819999396134912
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = d
	bw = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = bw
	bx = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = bx
	Fn649(m, a+2288, a+1248, a+1232, a+1216, a+1200, 3)
	b = m.M
	a6 = m.ExcPending
	if a6 != 0 {
		goto a
	}
	G = 4676350496280150016
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = G
	H = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = H
	I = 4678815601349623808
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = I
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = e
	J = 4678816700861251584
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = e
	by = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = by
	bz = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = bz
	Fn649(m, a+2288, a+1184, a+1168, a+1152, a+1136, 3)
	b = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	K = 4676351595791777792
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = K
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = L
	N = 4678821098907762688
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = N
	O = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = O
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = O
	bA = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = bA
	bB = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = f
	Fn649(m, a+2288, a+1120, a+1104, a+1088, a+1072, 3)
	b = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	P = 4676353794815033344
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = P
	Q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = Q
	R = 4678822198419390464
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = R
	S = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = S
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = g
	bC = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = bC
	bD = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = bD
	Fn649(m, a+2288, a+1056, a+1040, a+1024, a+1008, 3)
	b = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	T = 4676355993838288896
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = T
	U = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = U
	V = 4678823297931018240
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = V
	W = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = W
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = h
	bE = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = bE
	bF = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = bF
	Fn649(m, a+2288, a+992, a+976, a+960, a+944, 3)
	b = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	X = 4676358192861544448
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = X
	Y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = Y
	Z = 4678843089140318208
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = Z
	aa = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = aa
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = i
	bG = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = bG
	bH = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = bH
	Fn649(m, a+2288, a+928, a+912, a+896, a+880, 3)
	b = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	ab = 4676360391884800000
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = ab
	ac = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = ac
	ad = 4678805705744973824
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = ad
	ae = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = ae
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = j
	bI = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bI
	bJ = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bJ
	Fn649(m, a+2288, a+864, a+848, a+832, a+816, 3)
	b = m.M
	bc = m.ExcPending
	if bc != 0 {
		goto a
	}
	af = 4676361491396427776
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = af
	ag = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = ag
	ah = 4678806805256601600
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = ah
	ai = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = ai
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = k
	bK = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = bK
	bL = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = bL
	Fn649(m, a+2288, a+800, a+784, a+768, a+752, 3)
	b = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	aj = 4676362590908055552
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = aj
	ak = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = ak
	al = 4678807904768229376
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = al
	am = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = am
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = l
	bM = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bM
	bN = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = bN
	Fn649(m, a+2288, a+736, a+720, a+704, a+688, 3)
	b = m.M
	be = m.ExcPending
	if be != 0 {
		goto a
	}
	an = 4676363690419683328
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = an
	ao = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = ao
	ap = 4678809004279857152
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = ap
	aq = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = aq
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = n
	bO = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bO
	bP = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = bP
	Fn649(m, a+2288, a+672, a+656, a+640, a+624, 3)
	b = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto a
	}
	ar = 4676364789931311104
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = ar
	as = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = as
	at = 4678810103791484928
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = at
	au = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = au
	o = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = o
	bQ = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = bQ
	bR = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = bR
	Fn649(m, a+2288, a+608, a+592, a+576, a+560, 3)
	b = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto a
	}
	av = 4676365889442938880
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = av
	aw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = aw
	ax = 4678811203303112704
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = ax
	ay = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = ay
	p = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = p
	bS = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bS
	bT = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bT
	Fn649(m, a+2288, a+544, a+528, a+512, a+496, 3)
	b = m.M
	bh = m.ExcPending
	if bh != 0 {
		goto a
	}
	az = 4676366988954566656
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = az
	aA = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = aA
	aB = 4678812302814740480
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = aB
	aC = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = aC
	q = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = q
	bU = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bU
	bV = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = bV
	Fn649(m, a+2288, a+480, a+464, a+448, a+432, 3)
	b = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	aD = 4676368088466194432
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = aD
	aE = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = aE
	aF = 4678813402326368256
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = aF
	aG = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = aG
	r = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = r
	bW = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = bW
	bX = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = bX
	Fn649(m, a+2288, a+416, a+400, a+384, a+368, 3)
	b = m.M
	bj = m.ExcPending
	if bj != 0 {
		goto a
	}
	aH = 4676369187977822208
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = aH
	aI = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = aI
	aJ = 4678814501837996032
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = aJ
	aK = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = aK
	s = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = s
	bY = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = bY
	bZ = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = bZ
	Fn649(m, a+2288, a+352, a+336, a+320, a+304, 3)
	b = m.M
	bk = m.ExcPending
	if bk != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = 4644477853214179328
	bl = Fn689(m)
	b = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+1536)) = base.F64_convert_i32_u(bl)
	aL = 7
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = aL
	b0 = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = b0
	b1 = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = b1
	b2 = *(*int64)(unsafe.Add(b, uint32(a)+1552))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = b2
	b3 = *(*int64)(unsafe.Add(b, uint32(a)+1560))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = b3
	b4 = *(*int64)(unsafe.Add(b, uint32(a)+1536))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = b4
	Fn498(m, a+2288, a+288, a+272, a+256, 0)
	b = m.M
	bn = m.ExcPending
	if bn != 0 {
		goto a
	}
	aM = 4676370287489449984
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = aM
	aN = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = aN
	aO = 4678821098907762688
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = aO
	aP = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = aP
	t = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = t
	b5 = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = b5
	b6 = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = b6
	Fn649(m, a+2288, a+240, a+224, a+208, a+192, 3)
	b = m.M
	bo = m.ExcPending
	if bo != 0 {
		goto a
	}
	aQ = 4676371387001077760
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = aQ
	aR = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = aR
	aS = 4678822198419390464
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = aS
	aT = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = aT
	u = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = u
	b7 = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = b7
	b8 = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = b8
	Fn649(m, a+2288, a+176, a+160, a+144, a+128, 3)
	b = m.M
	bp = m.ExcPending
	if bp != 0 {
		goto a
	}
	aU = 4676372486512705536
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = aU
	aV = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = aV
	aW = 4678823297931018240
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = aW
	aX = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = aX
	v = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = v
	b9 = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = b9
	ca = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ca
	Fn649(m, a+2288, a+112, a+96, a+80, a+64, 3)
	b = m.M
	bq = m.ExcPending
	if bq != 0 {
		goto a
	}
	aY = 4676373586024333312
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = aY
	aZ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = aZ
	a0 = 4678843089140318208
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = a0
	a1 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = a1
	w = 0
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = a1
	*(*int64)(unsafe.Add(b, uint32(a))) = w
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = w
	cb = *(*int64)(unsafe.Add(b, uint32(a)+2352))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = cb
	cc = *(*int64)(unsafe.Add(b, uint32(a)+2360))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = cc
	Fn649(m, a+2288, a+48, a+32, a+16, a, 3)
	b = m.M
	br = m.ExcPending
	if br != 0 {
		goto a
	}
b:
	m.G0 = a + 2368
	return 57312
a:
	return 0
}
func Fn983(m *base.Module) {
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn994(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, K, k, bD, bE, bF, bG, af, ag, bH, bI, bJ, bK, ah, bL, bM int64
	var bN, bO, bP, ai, bQ, bR, bS, bT, bU, bV, bW, bX, bY, aj, bZ, b0 int64
	var b1, b2, b3, L, ak, al, b4, b5, b6, b7, b8, b9, ca, am, cb, cc int64
	var cd, an, ao, ap, ce, aq, cf, cg, ch, ci, cj, ck, cl, cm, cn, co int64
	var cp, cq, cr, ar, as, at, cs, ct, cu, au, cv, cw, cx, av, aw, cy int64
	var cz, cA, cB, cC, cD, cE, cF, ax, cG, cH, cI, cJ, cK, l, ay, az int64
	var aA, cL, cM, cN, cO, aB, cP, cQ, cR, cS, cT int64
	var cU, b, N, cV, cW, cX, cY, j, aC, z, n, cZ, c0, c1, c2, i int32
	var c3, h, aD, aE, aF, O, aG, aH, A, B, c4, c5, aI, aJ, aK, c6 int32
	var p, P, c7, c8, aL, aM, Q, w, aN, aO, q, aP, aQ, o, aR, aS int32
	var aT, aU, aV, aW, aX, aY, C, c9, aZ, da, a0, a1, db, a2, a3, dc int32
	var dd, de, a4, df, dg, R, dh, di, dj, S, dk, dl, a5, dm, dn, do int32
	var a6, a7, a8, a9, dp, ba, dq, bb, bc, dr, bd, be, ds, dt, du, bf int32
	var dv, dw, T, dx, dy, dz, U, dA, dB, bg, dC, dD, dE, bh, r, D int32
	var V, W, X, bi, bj, dF, dG, Y, dH, dI, dJ, dK, dL, dM, dN, dO int32
	var dP, dQ, dR, dS, dT, dU, dV, E, Z, dW, dX, dY, bk, dZ, bl, d0 int32
	var d1, d2, e, d3, d4, s, aa, bm, bn, F, G, bo, c, d5, d6, d7 float64
	var t, ab, bp, bq, x, br, bs, ac, bt, f, y, g, d8, d9, ea, eb float64
	var u, v, H, bu, ec, bv, bw, I, bx, ed, by, bz, J, bA, ee, bB float64
	var bC, ad, ae float64
	d = 0
	cU = m.G0
	b = cU - 912
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = d
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if K == d {
		goto k
	}
	d1 = *(*float64)(unsafe.Add(a, uint32(l4)))
	if K != 7 {
		goto A
	}
	d2 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(d2) == 0 {
		goto k
	}
A:
	N = base.I32_wrap_i64(K)
	if uint32(N+-1) < 2 {
		goto l
	}
	if N == 195 {
		goto l
	}
	if N != 67 {
		goto B
	}
l:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = k
	bD = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = bE
	Fn896(m, b+704, b+688, b+672, b+656)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
C:
	af = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = ag
	Fn790(m, b+896, b+640)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 1
	e = *(*float64)(unsafe.Add(a, uint32(b)+896))
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = e
	cX = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if cX != 1 {
		goto D
	}
	d3 = *(*float64)(unsafe.Add(a, uint32(l2)))
	s = d3
E:
	aa = float64(0)
	if base.F64_gt(s, aa)|base.F64_lt(s, aa) != 1 {
		G = aa
		goto m
	}
	if base.F64_eq(base.F64_abs(s), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		F = s
		goto F
	}
	bm = float64(0)
	bn = base.F64_trunc(s)
	if base.F64_eq(bn, bm) != 0 {
		G = bm
		goto m
	}
	F = bn
F:
	if base.F64_lt(F, float64(0)) != 0 {
		goto G
	}
	G = F
m:
	if base.F64_gt(G, e) == 0 {
		c = G
		goto g
	}
	c = e
g:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	aC = base.I32_trunc_sat_f64_u(d1)
	z = j + aC
	n = *(*int32)(unsafe.Add(a, uint32(z)))
	d5 = *(*float64)(unsafe.Add(a, uint32(l5)))
	cZ = *(*int32)(unsafe.Add(a, uint32(j+base.I32_trunc_sat_f64_u(d5))))
	switch cZ {
	case 0:
		f = float64(0)
		goto n
	case 1:
		goto H
	default:
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if c0 != 1 {
		goto I
	}
	d6 = *(*float64)(unsafe.Add(a, uint32(l3)))
	t = d6
J:
	ab = float64(0)
	if base.F64_gt(t, ab)|base.F64_lt(t, ab) != 1 {
		x = ab
		goto h
	}
	if base.F64_ne(base.F64_abs(t), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto K
	}
	x = t
h:
	br = base.F64_sub(e, c)
	bs = float64(0)
	if base.F64_lt(x, bs) != 0 {
		goto L
	}
	ac = x
M:
	if base.F64_gt(ac, br) != 0 {
		goto N
	}
	bt = ac
O:
	f = bt
n:
	y = base.F64_convert_i32_s(n)
	g = base.F64_sub(base.F64_add(e, y), f)
	if base.F64_gt(g, float64(9.007199254740991e+15)) != 0 {
		goto P
	}
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = f
	ah = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ah
	bL = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ah
	bN = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bN
	Fn513(m, b+800, b+592, b+576)
	a = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	if base.F64_le(g, float64(2.147483647e+09)) == 0 {
		goto d
	}
	bO = int64(*(*uint32)(unsafe.Add(a, uint32(b)+872)))
	if bO != 72 {
		goto d
	}
	bP = int64(*(*uint32)(unsafe.Add(a, uint32(b)+808)))
	if bP != 72 {
		goto d
	}
	d8 = *(*float64)(unsafe.Add(a, uint32(b)+800))
	i = base.I32_trunc_sat_f64_u(d8)
	c3 = *(*int32)(unsafe.Add(a, uint32(j+i)+12))
	if c3 != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = 72
	ai = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ai
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = e
	d9 = *(*float64)(unsafe.Add(a, uint32(b)+864))
	h = base.I32_trunc_sat_f64_u(d9)
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = c
	aD = base.F64_gt(c, float64(-2.147483649e+09)) & base.F64_lt(c, float64(2.147483648e+09))
	if aD != 1 {
		goto Q
	}
	O = base.I32_trunc_sat_f64_s(c)
R:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto o
	}
	A = base.I32_trunc_sat_f64_s(e)
S:
	ea = *(*float64)(unsafe.Add(a, uint32(b)+848))
	B = j + base.I32_trunc_sat_f64_u(ea)
	c4 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if c4 < A {
		goto d
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = bR
	Fn802(m, b+896, b+560)
	a = m.M
	eb = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.F64_ne(eb, float64(0)) != 0 {
		goto T
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(b)+856))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bT
	Fn823(m, b+896, b+544)
	a = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.F64_gt(u, float64(-2.147483649e+09)) == 0 {
		goto p
	}
	if base.F64_lt(u, float64(2.147483648e+09)) == 0 {
		goto p
	}
	aK = base.I32_trunc_sat_f64_s(u)
U:
	if A <= O {
		w = 1
		goto f
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(B)))
	p = O
V:
	P = 0
	if uint32(c6) <= uint32(p) {
		w = P
		goto f
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(c7) <= uint32(p) {
		w = P
		goto f
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bU = *(*int64)(unsafe.Add(a, uint32(j+c8+p<<3)))
	if bU == 0 {
		w = P
		goto f
	}
	aL = 1
	aM = p + aL
	if aM < p {
		goto W
	}
	Q = aM
X:
	if Q < A {
		p = Q
		goto V
	}
	w = aL
f:
	if w&aK == 0 {
		goto d
	}
T:
	if aD == 0 {
		goto Y
	}
	q = base.I32_trunc_sat_f64_s(c)
Z:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto q
	}
	o = base.I32_trunc_sat_f64_s(f)
aa:
	v = base.F64_sub(base.F64_sub(e, base.F64_convert_i32_s(q)), base.F64_convert_i32_s(o))
	if base.F64_gt(v, float64(-2.147483649e+09)) == 0 {
		goto r
	}
	if base.F64_lt(v, float64(2.147483648e+09)) == 0 {
		goto r
	}
	aT = base.I32_trunc_sat_f64_s(v)
ab:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto s
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto s
	}
	aW = base.I32_trunc_sat_f64_s(g)
ac:
	aX = Fn1833(m, h, aW)
	a = m.M
	aY = 2147483647
	if uint32(aX) < uint32(aY) {
		goto ad
	}
	C = aY
ae:
	if o < 1 {
		goto b
	}
	c9 = Fn1833(m, i, o)
	a = m.M
	aZ = o << 3
	if aZ == 0 {
		goto af
	}
	base.MemoryCopy(m, j+c9, j+C+q<<3, aZ)
af:
	if i == 0 {
		goto b
	}
	da = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[34]))
	if a0 == da {
		goto b
	}
	a1 = int32(uint32(i) >> 4)
	if uint32(i) < uint32(a0) {
		goto ag
	}
	db = *(*int32)(unsafe.Add(a, _consts[35]))
	a2 = int32(uint32(i) >> 5)
	a3 = db + a2&134217472 + a2&224
	bV = *(*int64)(unsafe.Add(a, uint32(a3)))
	bW = *(*int64)(unsafe.Add(a, uint32(a3)+16))
	if bV&(int64(1)<<(uint(base.I64_extend_i32_u(a1))%64))&(bW^-1) == 0 {
		goto ah
	}
ag:
	dc = *(*int32)(unsafe.Add(a, _consts[36]))
	dd = 1
	*(*uint8)(unsafe.Add(a, uint32(dc+int32(uint32(i)>>9)))) = uint8(dd)
ah:
	de = *(*int32)(unsafe.Add(a, _consts[6]))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(de+a1))))
	if a4 == 72 {
		goto b
	}
	if a4 == 246 {
		goto b
	}
	df = 72
	dg = *(*int32)(unsafe.Add(a, _consts[70]))
	R = int32(uint32(i) >> 13)
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(dg+R))))
	switch dh + -1 {
	case 0:
		goto ai
	case 1:
		goto aj
	default:
	}
b:
	if n == o {
		goto t
	}
	a6 = aT << 3
	if a6 == 0 {
		goto t
	}
	a7 = j + C
	a8 = 3
	base.MemoryCopy(m, a7+(q+n)<<(uint(a8)%32), a7+(o+q)<<(uint(a8)%32), a6)
t:
	if n < 1 {
		goto u
	}
	a9 = 0
	dp = Fn1833(m, aC, a9)
	a = m.M
	ba = n << 3
	if ba == a9 {
		goto u
	}
	base.MemoryCopy(m, j+C+q<<3, j+dp, ba)
u:
	if h == 0 {
		goto c
	}
	dq = 0
	bb = *(*int32)(unsafe.Add(a, _consts[34]))
	if bb == dq {
		goto c
	}
	bc = int32(uint32(h) >> 4)
	if uint32(h) < uint32(bb) {
		goto ak
	}
	dr = *(*int32)(unsafe.Add(a, _consts[35]))
	bd = int32(uint32(h) >> 5)
	be = dr + bd&134217472 + bd&224
	bX = *(*int64)(unsafe.Add(a, uint32(be)))
	bY = *(*int64)(unsafe.Add(a, uint32(be)+16))
	if bX&(int64(1)<<(uint(base.I64_extend_i32_u(bc))%64))&(bY^-1) == 0 {
		goto al
	}
ak:
	ds = *(*int32)(unsafe.Add(a, _consts[36]))
	dt = 1
	*(*uint8)(unsafe.Add(a, uint32(ds+int32(uint32(h)>>9)))) = uint8(dt)
al:
	du = *(*int32)(unsafe.Add(a, _consts[6]))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(du+bc))))
	if bf == 72 {
		goto c
	}
	if bf == 246 {
		goto c
	}
	dv = 72
	dw = *(*int32)(unsafe.Add(a, _consts[70]))
	T = int32(uint32(h) >> 13)
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(dw+T))))
	switch dx + -1 {
	case 0:
		goto am
	case 1:
		goto an
	default:
	}
c:
	if base.F64_gt(g, float64(-1)) == 0 {
		goto v
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto v
	}
	r = base.I32_trunc_sat_f64_u(g)
ao:
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	V = D + h
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(W) <= uint32(r) {
		Y = D
		goto w
	}
	X = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if uint32(X) <= uint32(r) {
		Y = D
		goto w
	}
	if uint32(W) < uint32(X) {
		goto ap
	}
	bi = X
aq:
	bj = (bi - r) << 3
	if bj == 0 {
		goto ar
	}
	dF = *(*int32)(unsafe.Add(a, uint32(V)+4))
	base.MemoryFill(m, D+dF+r<<3, int32(0), bj)
ar:
	dG = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = dG
w:
	*(*int32)(unsafe.Add(a, uint32(Y+h))) = r
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(i)
as:
	m.G0 = b + 912
	return
e:
	if n < 1 {
		goto at
	}
	E = 0
	Z = j
	ae = float64(0)
au:
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = cJ
	cK = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = base.F64_add(c, ae)
	dW = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(dW) <= uint32(E) {
		goto i
	}
	dX = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(dX) <= uint32(E) {
		goto i
	}
	dY = *(*int32)(unsafe.Add(a, uint32(z)+4))
	l = *(*int64)(unsafe.Add(a, uint32(Z+dY)))
	if l == 0 {
		goto i
	}
	if 18444492273895866367 < uint64(l) {
		goto av
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = l
j:
	az = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = aA
	cL = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cL
	cM = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cM
	cN = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cN
	cO = *(*int64)(unsafe.Add(a, uint32(b)+840))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cO
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aA
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = az
	Fn805(m, b+896, b+64, b+48, b+32)
	a = m.M
	dZ = m.ExcPending
	if dZ != 0 {
		goto a
	}
	bl = E + 1
	if n != bl {
		E = bl
		Z = Z + 8
		ae = base.F64_add(ae, float64(1))
		goto au
	}
at:
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = g
	aB = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = aB
	cP = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	cR = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b))) = cR
	Fn991(m, b+896, b+16, b)
	a = m.M
	d0 = m.ExcPending
	if d0 != 0 {
		goto a
	}
	cS = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(l0))) = cT
	goto as
x:
	if base.F64_gt(e, g) == 0 {
		goto e
	}
	bC = e
aw:
	ad = base.F64_add(bC, float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = ad
	ax = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = ax
	cG = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ax
	cI = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cI
	Fn510(m, b+896, b+96, b+80)
	a = m.M
	dV = m.ExcPending
	if dV != 0 {
		goto a
	}
	if base.F64_gt(ad, g) != 0 {
		bC = ad
		goto aw
	}
	goto e
P:
	Fn1758(m, 42, 37744)
	a = m.M
	dU = m.ExcPending
	if dU != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn1758(m, 42, 5200)
	a = m.M
	dT = m.ExcPending
	if dT != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bF = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = bG
	goto C
a:
	return
D:
	bH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = bI
	Fn477(m, b+896, b+624)
	a = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	d4 = *(*float64)(unsafe.Add(a, uint32(b)+896))
	s = d4
	goto E
G:
	bo = base.F64_add(e, F)
	if base.F64_lt(bo, float64(0)) == 0 {
		c = bo
		goto g
	}
	c = float64(0)
	goto g
H:
	f = base.F64_sub(e, c)
	goto n
I:
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = bK
	Fn477(m, b+896, b+608)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	d7 = *(*float64)(unsafe.Add(a, uint32(b)+896))
	t = d7
	goto J
K:
	bp = float64(0)
	bq = base.F64_trunc(t)
	if base.F64_eq(bq, bp) != 0 {
		x = bp
		goto h
	}
	x = bq
	goto h
L:
	ac = bs
	goto M
N:
	bt = br
	goto O
d:
	if base.F64_gt(f, float64(0)) == 0 {
		goto ax
	}
	H = float64(0)
ay:
	bu = base.F64_add(c, H)
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bu
	aj = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = aj
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = aj
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b1
	Fn791(m, b+896, b+528, b+512)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	ec = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.F64_eq(ec, float64(0)) != 0 {
		goto az
	}
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bu
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = b3
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = H
	ak = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = L
	b4 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b4
	Fn792(m, b+736, b+496, b+480)
	a = m.M
	dI = m.ExcPending
	if dI != 0 {
		goto a
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ca
	Fn793(m, b+896, b+464, b+448, b+432)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
az:
	bv = base.F64_add(H, float64(1))
	if base.F64_lt(bv, f) != 0 {
		H = bv
		goto ay
	}
ax:
	am = 1
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = am
	cb = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = am
	*(*float64)(unsafe.Add(a, uint32(b)+848)) = f
	cd = *(*int64)(unsafe.Add(a, uint32(b)+848))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = cd
	Fn991(m, b+896, b+416, b+400)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	if base.F64_gt(f, y) == 0 {
		goto aA
	}
	bw = base.F64_sub(e, f)
	if base.F64_lt(c, bw) == 0 {
		goto x
	}
	I = c
aB:
	bx = base.F64_add(f, I)
	*(*float64)(unsafe.Add(a, uint32(b)+816)) = bx
	an = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ao
	ap = 1
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ap
	ce = *(*int64)(unsafe.Add(a, uint32(b)+816))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ce
	Fn791(m, b+896, b+240, b+224)
	a = m.M
	dL = m.ExcPending
	if dL != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = base.F64_add(I, y)
	ed = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.F64_eq(ed, float64(0)) != 0 {
		goto aC
	}
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = bx
	aq = 1
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = aq
	cf = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cg
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aq
	ch = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ch
	Fn792(m, b+720, b+176, b+160)
	a = m.M
	dM = m.ExcPending
	if dM != 0 {
		goto a
	}
	ci = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cn
	Fn805(m, b+896, b+144, b+128, b+112)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
aD:
	by = base.F64_add(I, float64(1))
	if base.F64_lt(by, bw) != 0 {
		I = by
		goto aB
	}
	goto x
Q:
	if base.F64_lt(c, float64(0)) != 0 {
		goto aE
	}
	aE = 2147483647
aF:
	if base.F64_ne(c, c) != 0 {
		goto aG
	}
	aF = aE
aH:
	O = aF
	goto R
aE:
	aE = -2147483648
	goto aF
aG:
	aF = 0
	goto aH
o:
	if base.F64_lt(e, float64(0)) != 0 {
		goto aI
	}
	aG = 2147483647
aJ:
	if base.F64_ne(e, e) != 0 {
		goto aK
	}
	aH = aG
aL:
	A = aH
	goto S
aI:
	aG = -2147483648
	goto aJ
aK:
	aH = 0
	goto aL
p:
	if base.F64_lt(u, float64(0)) != 0 {
		goto aM
	}
	aI = 2147483647
aN:
	if base.F64_ne(u, u) != 0 {
		goto aO
	}
	aJ = aI
aP:
	aK = aJ
	goto U
aM:
	aI = -2147483648
	goto aN
aO:
	aJ = 0
	goto aP
W:
	Q = 2147483647
	goto X
Y:
	if base.F64_lt(c, float64(0)) != 0 {
		goto aQ
	}
	aN = 2147483647
aR:
	if base.F64_ne(c, c) != 0 {
		goto aS
	}
	aO = aN
aT:
	q = aO
	goto Z
aQ:
	aN = -2147483648
	goto aR
aS:
	aO = 0
	goto aT
q:
	if base.F64_lt(f, float64(0)) != 0 {
		goto aU
	}
	aP = 2147483647
aV:
	if base.F64_ne(f, f) != 0 {
		goto aW
	}
	aQ = aP
aX:
	o = aQ
	goto aa
aU:
	aP = -2147483648
	goto aV
aW:
	aQ = 0
	goto aX
r:
	if base.F64_lt(v, float64(0)) != 0 {
		goto aY
	}
	aR = 2147483647
aZ:
	if base.F64_ne(v, v) != 0 {
		goto a0
	}
	aS = aR
a1:
	aT = aS
	goto ab
aY:
	aR = -2147483648
	goto aZ
a0:
	aS = 0
	goto a1
s:
	if base.F64_lt(g, float64(0)) != 0 {
		goto a2
	}
	aU = 2147483647
a3:
	if base.F64_ne(g, g) != 0 {
		goto a4
	}
	aV = aU
a5:
	aW = aV
	goto ac
a2:
	aU = -2147483648
	goto a3
a4:
	aV = 0
	goto a5
ad:
	C = aX
	goto ae
y:
	do = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(do+int32(uint32(i)>>4)))) = uint8(df)
	goto b
aj:
	if i&8191 != 0 {
		goto b
	}
	goto y
ai:
	di = 0
	dj = *(*int32)(unsafe.Add(a, _consts[75]))
	S = dj + R*12
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(S)+2)))
	if dk&8 == di {
		a5 = R
		goto a6
	}
	dl = *(*int32)(unsafe.Add(a, uint32(S)+8))
	a5 = dl
a6:
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	dn = base.I32_rem_u_s(i-a5<<13, dm)
	if dn == 0 {
		goto y
	}
	goto b
z:
	dE = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(dE+int32(uint32(h)>>4)))) = uint8(dv)
	goto c
an:
	if h&8191 != 0 {
		goto c
	}
	goto z
am:
	dy = 0
	dz = *(*int32)(unsafe.Add(a, _consts[75]))
	U = dz + T*12
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(U)+2)))
	if dA&8 == dy {
		bg = T
		goto a7
	}
	dB = *(*int32)(unsafe.Add(a, uint32(U)+8))
	bg = dB
a7:
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	dD = base.I32_rem_u_s(h-bg<<13, dC)
	if dD == 0 {
		goto z
	}
	goto c
v:
	if base.F64_gt(g, float64(0)) != 0 {
		goto a8
	}
	bh = 0
a9:
	r = bh
	goto ao
a8:
	bh = -1
	goto a9
ap:
	bi = W
	goto aq
aA:
	if base.F64_lt(f, y) == 0 {
		goto e
	}
	bz = base.F64_sub(e, f)
	if base.F64_gt(bz, c) == 0 {
		goto e
	}
	J = bz
ba:
	bA = base.F64_add(base.F64_add(f, J), float64(-1))
	*(*float64)(unsafe.Add(a, uint32(b)+832)) = bA
	ar = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = as
	at = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = at
	cs = *(*int64)(unsafe.Add(a, uint32(b)+832))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = cs
	Fn791(m, b+896, b+384, b+368)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = base.F64_add(base.F64_add(J, y), float64(-1))
	ct = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = cu
	ee = *(*float64)(unsafe.Add(a, uint32(b)+896))
	if base.F64_eq(ee, float64(0)) != 0 {
		goto bb
	}
	*(*float64)(unsafe.Add(a, uint32(b)+752)) = bA
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = au
	cv = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = au
	cx = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = cx
	Fn792(m, b+896, b+320, b+304)
	a = m.M
	dQ = m.ExcPending
	if dQ != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+904))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+896))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = aw
	cy = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	Fn805(m, b+896, b+288, b+272, b+256)
	a = m.M
	dR = m.ExcPending
	if dR != 0 {
		goto a
	}
bc:
	bB = base.F64_add(J, float64(-1))
	if base.F64_gt(bB, c) != 0 {
		J = bB
		goto ba
	}
	goto e
aC:
	co = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = cr
	Fn510(m, b+896, b+208, b+192)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	goto aD
bb:
	cC = *(*int64)(unsafe.Add(a, uint32(b)+864))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+872))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cF
	Fn510(m, b+896, b+352, b+336)
	a = m.M
	dS = m.ExcPending
	if dS != 0 {
		goto a
	}
	goto bc
i:
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = ay
	goto j
av:
	if l&4398046511104 != 0 {
		bk = b + 896
		*(*int64)(unsafe.Add(a, uint32(bk)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(bk))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+896)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto j
}
func Fn1193(m *base.Module) {
	a := m.M
	var ar, b, as, at, w, au, x, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var aE, aF, c, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, aY, aZ, D, E, C, y, a0, a1, a2, a3, z int32
	var a4, F, a5, G, a6, a7, a8, a9, ba, bb int32
	var h, H, I, bc, bd, i, J, K, be, bf, j, L, N, bg, bh, k int64
	var O, P, bi, bj, l, Q, R, bk, bl, n, S, T, bm, bn, o, U int64
	var V, bo, bp, A, d, e, W, X, Y, bq, br, p, Z, aa, bs, bt int64
	var q, ab, ac, ad, f, bu, bv, ae, af, bw, bx, r, ag, ah, B, g int64
	var by, bz, ai, bA, bB, bC, s, aj, ak, bD, bE, t, al, am, bF, bG int64
	var u, an, ao, bH, bI, v, ap, aq, bJ, bK int64
	_, _, _, _, _, _, _, _, _, _, _, _ = aw, ay, aC, aE, aH, aJ, aL, aN, aR, aT, aV, aX
	ar = m.G0
	b = ar - 3696
	m.G0 = b
	if 33030144 <= uint32(b+1648) {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(as-(b+1648)) < 131073 {
		goto b
	}
	Fn390(m, b+1648)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
b:
	w = 0
	*(*int32)(unsafe.Add(a, _consts[98])) = w
	*(*int32)(unsafe.Add(a, _consts[76])) = w
	*(*int32)(unsafe.Add(a, _consts[110])) = w
	*(*int32)(unsafe.Add(a, _consts[111])) = w
	*(*int32)(unsafe.Add(a, _consts[112])) = w
	*(*int32)(unsafe.Add(a, _consts[113])) = w
	*(*int32)(unsafe.Add(a, _consts[114])) = w
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = h
	H = 4658287719259045888
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = H
	I = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = H
	Fn693(m, b+1632, b+800, b+784, b+768)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto a
	}
	x = 0
	bc = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[54])) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[55])) = bd
	*(*int32)(unsafe.Add(a, _consts[115])) = x
	*(*int32)(unsafe.Add(a, _consts[116])) = x
	*(*int32)(unsafe.Add(a, _consts[117])) = x
	*(*int32)(unsafe.Add(a, _consts[118])) = x
	*(*int32)(unsafe.Add(a, _consts[97])) = x
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = i
	J = 4661357555723796480
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = J
	K = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = J
	Fn693(m, b+1632, b+752, b+736, b+720)
	a = m.M
	av = m.ExcPending
	if av != 0 {
		goto a
	}
	aw = 0
	be = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[48])) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[49])) = bf
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = j
	L = 4678987125163556864
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = L
	N = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = L
	Fn693(m, b+1632, b+704, b+688, b+672)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	ay = 0
	bg = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[119])) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[120])) = bh
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = k
	O = 4662729746235260928
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = O
	P = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = O
	Fn693(m, b+1632, b+656, b+640, b+624)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	aA = 0
	bi = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[121])) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[122])) = bj
	*(*int32)(unsafe.Add(a, _consts[123])) = aA
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = l
	Q = 4663336676653793280
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = Q
	R = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = Q
	Fn693(m, b+1632, b+608, b+592, b+576)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	aC = 0
	bk = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[109])) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[108])) = bl
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = n
	S = 4679134459721678848
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = S
	T = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = S
	Fn693(m, b+1632, b+560, b+544, b+528)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = 0
	bm = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[50])) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[51])) = bn
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = o
	U = 4679141056791445504
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = U
	V = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = U
	Fn693(m, b+1632, b+512, b+496, b+480)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
	c = 0
	bo = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[52])) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[53])) = bp
	A = 2
	*(*int64)(unsafe.Add(a, _consts[124])) = A
	d = 0
	*(*int64)(unsafe.Add(a, _consts[125])) = d
	e = 1
	*(*int64)(unsafe.Add(a, _consts[126])) = e
	*(*int64)(unsafe.Add(a, _consts[127])) = d
	*(*int64)(unsafe.Add(a, _consts[128])) = A
	*(*int64)(unsafe.Add(a, _consts[129])) = d
	*(*int64)(unsafe.Add(a, _consts[130])) = e
	*(*int64)(unsafe.Add(a, _consts[131])) = d
	*(*int64)(unsafe.Add(a, _consts[132])) = d
	*(*int64)(unsafe.Add(a, _consts[133])) = e
	*(*int64)(unsafe.Add(a, _consts[134])) = d
	*(*int64)(unsafe.Add(a, _consts[135])) = e
	*(*int32)(unsafe.Add(a, _consts[136])) = c
	*(*int32)(unsafe.Add(a, _consts[137])) = c
	*(*int32)(unsafe.Add(a, _consts[138])) = c
	*(*int32)(unsafe.Add(a, _consts[139])) = c
	*(*int32)(unsafe.Add(a, _consts[140])) = c
	*(*int32)(unsafe.Add(a, _consts[141])) = c
	*(*int32)(unsafe.Add(a, _consts[142])) = c
	*(*int32)(unsafe.Add(a, _consts[143])) = c
	*(*int32)(unsafe.Add(a, _consts[144])) = c
	*(*int32)(unsafe.Add(a, _consts[145])) = c
	*(*int64)(unsafe.Add(a, _consts[146])) = e
	*(*int64)(unsafe.Add(a, _consts[147])) = d
	*(*int64)(unsafe.Add(a, _consts[148])) = e
	*(*int64)(unsafe.Add(a, _consts[149])) = d
	*(*int64)(unsafe.Add(a, _consts[150])) = e
	*(*int64)(unsafe.Add(a, _consts[151])) = d
	*(*int64)(unsafe.Add(a, _consts[152])) = e
	*(*int64)(unsafe.Add(a, _consts[153])) = d
	*(*int64)(unsafe.Add(a, _consts[154])) = e
	*(*int64)(unsafe.Add(a, _consts[155])) = d
	*(*int32)(unsafe.Add(a, _consts[156])) = c
	*(*int32)(unsafe.Add(a, _consts[157])) = c
	*(*int32)(unsafe.Add(a, _consts[158])) = c
	*(*int32)(unsafe.Add(a, _consts[159])) = c
	*(*int32)(unsafe.Add(a, _consts[160])) = c
	*(*int32)(unsafe.Add(a, _consts[161])) = 1
	*(*int64)(unsafe.Add(a, _consts[162])) = e
	*(*int64)(unsafe.Add(a, _consts[163])) = d
	*(*int32)(unsafe.Add(a, _consts[164])) = c
	*(*int32)(unsafe.Add(a, _consts[165])) = c
	*(*int64)(unsafe.Add(a, _consts[166])) = e
	*(*int64)(unsafe.Add(a, _consts[167])) = d
	*(*int64)(unsafe.Add(a, _consts[168])) = e
	*(*int64)(unsafe.Add(a, _consts[169])) = d
	*(*int32)(unsafe.Add(a, _consts[170])) = c
	*(*int32)(unsafe.Add(a, _consts[171])) = c
	*(*int64)(unsafe.Add(a, _consts[172])) = e
	*(*int64)(unsafe.Add(a, _consts[173])) = d
	*(*int32)(unsafe.Add(a, _consts[174])) = c
	*(*int32)(unsafe.Add(a, _consts[175])) = c
	*(*int64)(unsafe.Add(a, _consts[176])) = e
	*(*int64)(unsafe.Add(a, _consts[177])) = d
	*(*int64)(unsafe.Add(a, _consts[178])) = e
	*(*int64)(unsafe.Add(a, _consts[179])) = d
	*(*int64)(unsafe.Add(a, _consts[180])) = e
	*(*int64)(unsafe.Add(a, _consts[181])) = d
	*(*int32)(unsafe.Add(a, _consts[182])) = c
	*(*int64)(unsafe.Add(a, _consts[183])) = A
	*(*int64)(unsafe.Add(a, _consts[184])) = d
	*(*int64)(unsafe.Add(a, _consts[185])) = e
	*(*int64)(unsafe.Add(a, _consts[186])) = d
	*(*int64)(unsafe.Add(a, _consts[187])) = A
	*(*int64)(unsafe.Add(a, _consts[188])) = d
	*(*int64)(unsafe.Add(a, _consts[189])) = e
	*(*int64)(unsafe.Add(a, _consts[190])) = d
	*(*int32)(unsafe.Add(a, _consts[191])) = c
	*(*int32)(unsafe.Add(a, _consts[192])) = c
	*(*int32)(unsafe.Add(a, _consts[193])) = c
	*(*int32)(unsafe.Add(a, _consts[194])) = c
	*(*int64)(unsafe.Add(a, _consts[195])) = e
	*(*int64)(unsafe.Add(a, _consts[196])) = d
	*(*int32)(unsafe.Add(a, _consts[197])) = c
	*(*int32)(unsafe.Add(a, _consts[198])) = c
	*(*int32)(unsafe.Add(a, _consts[199])) = c
	*(*int64)(unsafe.Add(a, _consts[200])) = e
	*(*int64)(unsafe.Add(a, _consts[201])) = d
	*(*int32)(unsafe.Add(a, _consts[202])) = c
	*(*int64)(unsafe.Add(a, _consts[203])) = e
	*(*int64)(unsafe.Add(a, _consts[204])) = d
	*(*int64)(unsafe.Add(a, _consts[205])) = e
	*(*int64)(unsafe.Add(a, _consts[206])) = d
	*(*int32)(unsafe.Add(a, _consts[207])) = c
	*(*int32)(unsafe.Add(a, _consts[208])) = c
	*(*int32)(unsafe.Add(a, _consts[209])) = c
	*(*int32)(unsafe.Add(a, _consts[210])) = c
	*(*int64)(unsafe.Add(a, _consts[211])) = 72
	*(*int64)(unsafe.Add(a, _consts[212])) = 4697255029822717952
	W = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = W
	X = 4678102018303197184
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = X
	Y = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = d
	Fn474(m, b+1632, b+464, b+448, b+432)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	aH = 0
	bq = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[213])) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[214])) = br
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = p
	Z = 4674569287443152896
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = Z
	aa = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = Z
	Fn693(m, b+1632, b+416, b+400, b+384)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	aJ = 0
	*(*int32)(unsafe.Add(a, _consts[215])) = -1
	bs = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[216])) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[217])) = bt
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = q
	ab = 4674900240443113472
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = ab
	ac = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = ab
	Fn693(m, b+1632, b+368, b+352, b+336)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	aL = 0
	ad = 1
	*(*int64)(unsafe.Add(a, _consts[218])) = ad
	f = 0
	*(*int64)(unsafe.Add(a, _consts[219])) = f
	*(*int64)(unsafe.Add(a, _consts[220])) = ad
	*(*int64)(unsafe.Add(a, _consts[221])) = f
	*(*int64)(unsafe.Add(a, _consts[222])) = f
	*(*int64)(unsafe.Add(a, _consts[223])) = f
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[106])) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[105])) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = f
	ae = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = ae
	af = 4676113001768550400
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = af
	Fn693(m, b+1632, b+320, b+304, b+288)
	a = m.M
	aM = m.ExcPending
	if aM != 0 {
		goto a
	}
	aN = 0
	bw = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[224])) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[225])) = bx
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = r
	ag = 4676203161722028032
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = ag
	ah = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ag
	Fn693(m, b+1632, b+272, b+256, b+240)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	aP = 0
	B = 195
	*(*int64)(unsafe.Add(a, _consts[226])) = B
	g = 0
	*(*int64)(unsafe.Add(a, _consts[227])) = g
	*(*int64)(unsafe.Add(a, _consts[228])) = B
	*(*int64)(unsafe.Add(a, _consts[229])) = g
	*(*int64)(unsafe.Add(a, _consts[230])) = 1
	*(*int64)(unsafe.Add(a, _consts[231])) = g
	by = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[232])) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[233])) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = g
	*(*int32)(unsafe.Add(a, _consts[234])) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = B
	ai = 4676388979187122176
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = ai
	bA = *(*int64)(unsafe.Add(a, uint32(b)+1048))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ai
	Fn693(m, b+1632, b+224, b+208, b+192)
	a = m.M
	aQ = m.ExcPending
	if aQ != 0 {
		goto a
	}
	aR = 0
	bB = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[235])) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[236])) = bC
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = s
	aj = 4676394476745261056
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = aj
	ak = 195
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aj
	Fn693(m, b+1632, b+176, b+160, b+144)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto a
	}
	aT = 0
	bD = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[237])) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[238])) = bE
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = t
	al = 4676408770396422144
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = al
	am = 195
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	Fn693(m, b+1632, b+128, b+112, b+96)
	a = m.M
	aU = m.ExcPending
	if aU != 0 {
		goto a
	}
	aV = 0
	bF = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[239])) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[240])) = bG
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = u
	an = 4676414267954561024
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = an
	ao = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an
	Fn693(m, b+1632, b+80, b+64, b+48)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	aX = 0
	bH = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[241])) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[242])) = bI
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = v
	ap = 4676419765512699904
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ap
	aq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	Fn693(m, b+1632, b+32, b+16, b)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	aZ = 0
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, _consts[243])) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, _consts[244])) = bK
	D = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[3]))))
	C = D * 12
	y = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[4])))
	a0 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[5])))
	if uint32(a0) <= uint32(y) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[4]))) = y + E
	a1 = *(*int32)(unsafe.Add(a, _consts[6]))
	a2 = 37
	*(*uint8)(unsafe.Add(a, uint32(a1+int32(uint32(y)>>4)))) = uint8(a2)
	z = y
d:
	a4 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(a4+z))) = aZ
	F = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[1]))
	G = a5 + z + F
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(G)+16)) = uint8(F)
	a6 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(a6+z)+4)) = 1
	Fn447(m)
	a = m.M
	a7 = m.ExcPending
	if a7 != 0 {
		goto a
	}
	Fn448(m)
	a = m.M
	a8 = m.ExcPending
	if a8 != 0 {
		goto a
	}
	Fn449(m)
	a = m.M
	a9 = m.ExcPending
	if a9 != 0 {
		goto a
	}
	Fn66(m)
	a = m.M
	ba = m.ExcPending
	if ba != 0 {
		goto a
	}
	Fn848(m, b+1632)
	a = m.M
	bb = m.ExcPending
	if bb == 0 {
		m.G0 = b + 3696
		return
	}
a:
	return
c:
	a3 = Fn1760(m, E, 37)
	a = m.M
	z = a3
	goto d
}
func Fn1893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ah, et, b, bi, bj, bk, bl, B, h, i, C, bm, ai, bn, bo, K int32
	var aj, L, bp, eu, ev, bq, N, br, ak, ew, e, bs, bt, bu, D, al int32
	var O, P, bv, bw, am, an, bx, f, by, ao, bz, bA, bB, bC, d, bD int32
	var Q, R, bE, bF, S, bG, bH, k, bI, bJ, ap, bK, bL, bM, E, bN int32
	var bO, bP, bQ, bR, ex, bS, bT, aq, T, ar, as, bU, bV, F, bW, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, at, au, b5, b6, b7, b8, b9, av, ca int32
	var ey, G, r, cb, cc, v, cd, ce, cf, ez, eA, eB, eC, aw, cg, ch int32
	var ci, cj, ck, ax, cl, cm, eD, cn, co, cp, ay, cq, cr, cs, ct, eE int32
	var az, cu, aA, eF, aB, aC, cv, U, eG, V, W, cw, cx, aD, aE, cy int32
	var l, cz, cA, aF, cB, cC, cD, cE, cF, cG, c, n, aG, cH, aH, eH int32
	var X, Y, Z, cI, eI, eJ, cJ, aa, ab, aI, ac, cK, cL, cM, aJ, t int32
	var cN, ad, aK, cO, ae, cP, cQ, cR, cS, aL, cT, cU, cV, cW, cX, aM int32
	var w, cY, cZ, c0, c1, c2, x, aN, c3, c4, aO, c5, c6, c7, c8, aP int32
	var c9, da, db, dc, dd, aQ, y, de, df, dg, dh, di, aR, z, dj, dk int32
	var dl, dm, H, dn, do, aS, dp, dq int32
	var dr, ds, dt, du, dv, dw, eK, eL, eM, eN, aT, dx, eO, eP, dy, dz float64
	var dA, dB, dC, aU, aV, dD, dE, dF, eQ, dG, dH, eR, aW, aX, dI, eS float64
	var o, aY, s, dJ, A, dK, dL, g, dM, eT, eU, eV, eW, aZ, dN, eX float64
	var eY, dO, a0, j, u, dP, a1, dQ, dR, dS, eZ, e0, e1, e2, e3, e4 float64
	var e5, e6, a2, dT, dU, e7, e8, dV, a3, dW, e9, dX, a4, dY, fa, fb float64
	var fc, fd, dZ, I, d0, fe, a5, d1, ff, fg, fh, fi, a6, d2, d3, fj float64
	var d4, af, d5, d6, fk, d7, a7, d8, fl, fm, fn, fo, d9, ag, ea, a8 float64
	var a9, eb, ba, ec, bb, ed, ee, bc, bd, fp, be, ef, bf, eg, fq, eh float64
	var J, ei, fr, fs float64
	var ej, p, bg, ek, el, em, en, q, bh, eo, ep, eq, er, es int64
	ah = 0
	et = m.G0
	b = et - 560
	m.G0 = b
	bi = l2 + -3
	bj = 24
	bk = base.I32_div_s(base.I32_extend16_s(bi), bj)
	bl = base.I32_extend16_s(int32(uint32(base.I32_extend16_s(bi-bk*bj))>>15) + bk)
	if ah < bl {
		goto r
	}
	B = ah
s:
	h = B*-24 + l2
	i = *(*int32)(unsafe.Add(a, uint32(l4<<2)+uint32(_consts[245])))
	C = l3 + -1
	bm = i + C
	if bm < 0 {
		goto i
	}
	ai = B - C
	if bm == 0 {
		br = ah
		ak = ai
		goto t
	}
	bn = i + l3
	bo = 2
	K = b + 80
	aj = 0
	L = B<<(uint(bo)%32) - l3<<(uint(bo)%32) + 33722560
u:
	dr = float64(0)
	bp = ai + aj
	if bp <= -1 {
		ds = dr
		goto v
	}
	eu = *(*int32)(unsafe.Add(a, uint32(L+-4)))
	ds = base.F64_convert_i32_s(eu)
v:
	*(*float64)(unsafe.Add(a, uint32(K))) = ds
	if bp < -1 {
		dt = dr
		goto w
	}
	ev = *(*int32)(unsafe.Add(a, uint32(L)))
	dt = base.F64_convert_i32_s(ev)
w:
	bq = 8
	*(*float64)(unsafe.Add(a, uint32(K+bq))) = dt
	N = aj + 2
	if bn&-2 != N {
		K = K + 16
		aj = N
		L = L + bq
		goto u
	}
	if bn&1 == 0 {
		goto i
	}
	br = N
	ak = ai + N
t:
	if 0 <= ak {
		goto x
	}
	du = float64(0)
y:
	*(*float64)(unsafe.Add(a, uint32(b+80+br<<3))) = du
i:
	e = h + -24
	bs = 0
	if bs < i {
		goto z
	}
	bt = bs
A:
	bu = 0
	D = bu
	al = l3<<3 + (b + 80) + -16
B:
	dv = float64(0)
	if C != 0 {
		goto C
	}
	an = 0
	dx = dv
D:
	bx = 3
	eO = *(*float64)(unsafe.Add(a, uint32(l0+an<<(uint(bx)%32))))
	eP = *(*float64)(unsafe.Add(a, uint32(b+80+(D+C-an)<<(uint(bx)%32))))
	dy = base.F64_add(dx, base.F64_mul(eO, eP))
E:
	*(*float64)(unsafe.Add(a, uint32(b+400+D<<3))) = dy
	if base.B2i32(D == bt) == 0 {
		D = D + 1
		al = al + 8
		goto B
	}
	f = 24 - h
	by = -998 - h
	if f < by {
		goto F
	}
	ao = by
G:
	ej = 1
	if h < -1051 {
		goto H
	}
	dz = base.F64_reinterpret_i64(int64(uint64(int64(base.Ui64(int64(4503599627370496))>>(uint(base.I64_extend_i32_u(ao+-1))%64))+ej)>>(uint(ej)%64)) & (base.I64_extend_i32_u(base.B2i32(ao == 53)) ^ -1))
I:
	if -999 < h {
		goto J
	}
	dA = dz
K:
	if 1047 < h {
		goto L
	}
	dB = base.F64_reinterpret_i64(base.I64_extend_i32_u(e)<<52 + 4607182418800017408)
M:
	if h < 24 {
		goto N
	}
	dC = dB
O:
	if e == 1 {
		goto P
	}
	bz = 4194303
Q:
	bA = 48 - h
	bB = b + -4
	bC = 2
	d = i
R:
	bD = d << 3
	aU = *(*float64)(unsafe.Add(a, uint32(b+400+bD)))
	if d == 0 {
		o = aU
		goto j
	}
	if d != 1 {
		goto S
	}
	bG = d
	bH = 0
	aX = aU
T:
	dI = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(aX, float64(5.960464477539063e-08))))
	*(*int32)(unsafe.Add(a, uint32(b+bH<<2))) = base.I32_trunc_sat_f64_s(base.F64_add(aX, base.F64_mul(dI, float64(-1.6777216e+07))))
	eS = *(*float64)(unsafe.Add(a, uint32(b+400+bG<<3+-8)))
	o = base.F64_add(eS, dI)
j:
	if base.F64_ne(o, o) != 0 {
		aY = o
		goto e
	}
	p = base.I64_reinterpret_f64(o)
	if 9218868437227405312 <= uint64(p&9223372036854775807) {
		aY = o
		goto e
	}
	bg = p & int64(-9223372036854775807-1)
	ek = p << 1
	el = int64(uint64(ek) >> 53)
	if el == 0 {
		goto U
	}
	k = base.I32_wrap_i64(el)
V:
	if e < 0 {
		goto W
	}
	if e <= 2046-k {
		goto X
	}
	s = base.F64_copysign(math.Float64frombits(uint64(0x7ff0000000000000)), o)
a:
	dJ = base.F64_add(s, base.F64_mul(base.F64_floor(base.F64_mul(s, float64(0.125))), float64(-8)))
	E = base.I32_trunc_sat_f64_s(dJ)
	A = base.F64_sub(dJ, base.F64_convert_i32_s(E))
	bN = base.B2i32(24 < h)
	if bN == 0 {
		goto Y
	}
	bO = b + d<<2 + -4
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = bP >> (uint(bA) % 32)
	bR = bP - bQ<<(uint(bA)%32)
	*(*int32)(unsafe.Add(a, uint32(bO))) = bR
	aq = bQ + E
	T = bR >> (uint(47-h) % 32)
Z:
	if T < 1 {
		g = A
		G = aq
		r = T
		goto c
	}
	ar = aq + 1
	as = T
aa:
	bU = 0
	if d == 1 {
		b5 = bU
		b6 = bU
		goto ab
	}
	bV = 0
	F = b
	bW = bV
	bX = bV
ac:
	bY = *(*int32)(unsafe.Add(a, uint32(F)))
	if bW == 0 {
		goto ad
	}
	bZ = 16777215
ae:
	*(*int32)(unsafe.Add(a, uint32(F))) = bZ - bY
	b0 = 0
af:
	b1 = F + 4
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if b0 != 0 {
		goto ag
	}
	b3 = 16777215
ah:
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - b2
	b4 = 0
	at = 1
ai:
	au = bX + 2
	if d&-2 != au {
		F = F + 8
		bW = at
		bX = au
		goto ac
	}
	if d&1 == 0 {
		av = b4
		goto k
	}
	b5 = at
	b6 = au
ab:
	b7 = b + b6<<2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if b5 == 0 {
		goto aj
	}
	b9 = 16777215
ak:
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - b8
	av = 0
k:
	if bN == 0 {
		goto al
	}
	ca = b + d<<2 + -4
	ey = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = ey & bz
al:
	if as != 2 {
		g = A
		G = ar
		r = as
		goto c
	}
	dK = base.F64_sub(float64(1), A)
	if av != 0 {
		goto am
	}
	dL = base.F64_sub(dK, dC)
an:
	g = dL
	G = ar
	r = 2
c:
	if base.F64_ne(g, float64(0)) != 0 {
		goto ao
	}
	if d <= i {
		goto l
	}
	cb = d - i
	cc = cb & 3
	if 4294967292 < uint32(i-d) {
		cj = 0
		ck = d
		goto ap
	}
	v = b + -16 + d<<2
	cd = 0
	ce = cb & -4
	cf = d
aq:
	ez = *(*int32)(unsafe.Add(a, uint32(v)))
	eA = *(*int32)(unsafe.Add(a, uint32(v+4)))
	eB = *(*int32)(unsafe.Add(a, uint32(v+8)))
	eC = *(*int32)(unsafe.Add(a, uint32(v+12)))
	aw = ez | (eA | (eB | (eC | cd)))
	cg = -4
	ch = cf + cg
	ci = ce + cg
	if ci != 0 {
		v = v + -16
		cd = aw
		ce = ci
		cf = ch
		goto aq
	}
	if cc == 0 {
		cp = aw
		goto ar
	}
	cj = aw
	ck = ch
ap:
	ax = bB + ck<<2
	cl = cj
	cm = cc
as:
	eD = *(*int32)(unsafe.Add(a, uint32(ax)))
	cn = eD | cl
	co = cm + -1
	if co != 0 {
		ax = ax + -4
		cl = cn
		cm = co
		goto as
	}
	cp = cn
ar:
	if cp == 0 {
		goto l
	}
	ay = b + d<<2 + -4
	cq = d
	cr = e
at:
	cs = cq + -1
	ct = cr + -24
	eE = *(*int32)(unsafe.Add(a, uint32(ay)))
	if eE == 0 {
		ay = ay + -4
		cq = cs
		cr = ct
		goto at
	}
	c = cs
	n = ct
m:
	if n < 0 {
		goto au
	}
	if uint32(n) <= 1023 {
		goto av
	}
	u = math.Float64frombits(uint64(0x7ff0000000000000))
d:
	if c < 0 {
		goto aw
	}
	if c&1 == 0 {
		goto ax
	}
	X = c
	dP = u
ay:
	if c == 0 {
		goto az
	}
	Y = X<<3 + (b + 400) + -8
	Z = X<<2 + b + -4
	cI = X + 1
	a1 = dP
aA:
	dQ = float64(5.960464477539063e-08)
	dR = base.F64_mul(a1, dQ)
	eI = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*float64)(unsafe.Add(a, uint32(Y))) = base.F64_mul(dR, base.F64_convert_i32_s(eI))
	eJ = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	*(*float64)(unsafe.Add(a, uint32(Y+8))) = base.F64_mul(a1, base.F64_convert_i32_s(eJ))
	cJ = cI + -2
	if cJ != 0 {
		Y = Y + -16
		Z = Z + -8
		cI = cJ
		a1 = base.F64_mul(dR, dQ)
		goto aA
	}
az:
	aa = c
	ab = b + 400 + c<<3
aB:
	aI = c - aa
	if i < aI {
		goto aC
	}
	ac = aI
aD:
	if 0 <= ac {
		goto aE
	}
	a3 = float64(0)
n:
	*(*float64)(unsafe.Add(a, uint32(b+240+aI<<3))) = a3
	if 0 < aa {
		aa = aa + -1
		ab = ab + -8
		goto aB
	}
aw:
	switch l4 {
	default:
	case 1, 2:
		goto aF
	case 3:
		goto aG
	}
	if 0 <= c {
		goto aH
	}
	ag = float64(0)
o:
	if r != 0 {
		goto aI
	}
	ea = ag
aJ:
	*(*float64)(unsafe.Add(a, uint32(l1))) = ea
f:
	m.G0 = b + 560
	return G & 7
r:
	B = bl
	goto s
x:
	ew = *(*int32)(unsafe.Add(a, uint32(ak<<2)+uint32(_consts[246])))
	du = base.F64_convert_i32_s(ew)
	goto y
z:
	bt = i
	goto A
C:
	O = al
	P = l0
	bv = 0
	dw = dv
aK:
	eK = *(*float64)(unsafe.Add(a, uint32(P)))
	bw = 8
	eL = *(*float64)(unsafe.Add(a, uint32(O+bw)))
	eM = *(*float64)(unsafe.Add(a, uint32(P+bw)))
	eN = *(*float64)(unsafe.Add(a, uint32(O)))
	aT = base.F64_add(base.F64_add(dw, base.F64_mul(eK, eL)), base.F64_mul(eM, eN))
	am = bv + -2
	if bu-l3&-2 != am {
		O = O + -16
		P = P + 16
		bv = am
		dw = aT
		goto aK
	}
	if l3&1 == 0 {
		dy = aT
		goto E
	}
	an = 0 - am
	dx = aT
	goto D
F:
	ao = f
	goto G
H:
	dz = float64(0)
	goto I
J:
	dA = base.F64_reinterpret_i64(4607182418800017408 - base.I64_extend_i32_u(f)<<52)
	goto K
L:
	dB = math.Float64frombits(uint64(0x7ff0000000000000))
	goto M
N:
	dC = dA
	goto O
P:
	bz = 8388607
	goto Q
ao:
	if base.F64_ne(g, g) != 0 {
		a0 = g
		goto g
	}
	q = base.I64_reinterpret_f64(g)
	if 9218868437227405312 <= uint64(q&9223372036854775807) {
		a0 = g
		goto g
	}
	bh = q & int64(-9223372036854775807-1)
	eo = q << 1
	ep = int64(uint64(eo) >> 53)
	if ep == 0 {
		goto aL
	}
	l = base.I32_wrap_i64(ep)
aM:
	if f < 0 {
		goto aN
	}
	if f <= 2046-l {
		goto aO
	}
	j = base.F64_copysign(math.Float64frombits(uint64(0x7ff0000000000000)), g)
b:
	if base.F64_ge(j, float64(1.6777216e+07)) == 0 {
		goto aP
	}
	cE = d + 1
	cF = 2
	cG = base.I32_trunc_sat_f64_s(base.F64_mul(j, float64(5.960464477539063e-08)))
	*(*int32)(unsafe.Add(a, uint32(b+cE<<(uint(cF)%32)))) = cG
	*(*int32)(unsafe.Add(a, uint32(b+d<<(uint(cF)%32)))) = base.I32_trunc_sat_f64_s(base.F64_add(j, base.F64_mul(base.F64_convert_i32_s(cG), float64(-1.6777216e+07))))
	c = cE
	n = h
	goto m
S:
	Q = b + 384 + bD
	R = b
	bE = 0
	aV = aU
aQ:
	dD = float64(5.960464477539063e-08)
	dE = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(aV, dD)))
	dF = float64(1.6777216e+07)
	*(*int32)(unsafe.Add(a, uint32(R))) = base.I32_trunc_sat_f64_s(base.F64_sub(aV, base.F64_mul(dE, dF)))
	bF = 8
	eQ = *(*float64)(unsafe.Add(a, uint32(Q+bF)))
	dG = base.F64_add(eQ, dE)
	dH = base.F64_convert_i32_s(base.I32_trunc_sat_f64_s(base.F64_mul(dG, dD)))
	*(*int32)(unsafe.Add(a, uint32(R+4))) = base.I32_trunc_sat_f64_s(base.F64_sub(dG, base.F64_mul(dH, dF)))
	eR = *(*float64)(unsafe.Add(a, uint32(Q)))
	aW = base.F64_add(eR, dH)
	S = bE + 2
	if d&-2 != S {
		Q = Q + -16
		R = R + bF
		bE = S
		aV = aW
		goto aQ
	}
	if d&1 == 0 {
		o = aW
		goto j
	}
	bG = d - S
	bH = S
	aX = aW
	goto T
aR:
	s = base.F64_reinterpret_i64(p - base.I64_extend_i32_u(ap)<<52)
	goto a
e:
	s = aY
	goto a
U:
	k = 11 - base.I32_wrap_i64(base.I64_clz(ek))
	goto V
W:
	bJ = 0
	ap = bJ - e
	if bJ-k < e {
		goto aR
	}
	if -52-k <= e {
		goto aS
	}
	s = base.F64_reinterpret_i64(bg)
	goto a
X:
	bI = k + e
	if !(0 < bI) {
		s = base.F64_reinterpret_i64(p<<(uint(base.I64_extend_i32_u(e))%64) | bg)
		goto a
	}
	if !(0 < k) {
		s = base.F64_reinterpret_i64(p<<(uint(base.I64_extend_i32_u(1-k))%64)&4503599627370495 | base.I64_extend_i32_u(bI)<<52 | bg)
		goto a
	}
	s = base.F64_reinterpret_i64(base.I64_extend_i32_u(e)<<52 + p)
	goto a
aS:
	if 0 < k {
		goto aT
	}
	em = 0
aU:
	bK = 1 - (e + k)
	if ap < bK {
		goto aV
	}
	bL = bK
aW:
	bM = bL + -1
	en = 1
	aY = base.F64_copysign(base.F64_reinterpret_i64(int64(uint64(int64(uint64(em|p&4503599627370495)>>(uint(base.I64_extend_i32_u(bM))%64))+en)>>(uint(en)%64))&(base.I64_extend_i32_u(base.B2i32(base.I64_ctz(p) == base.I64_extend_i32_u(bM&63)))^-1)), o)
	goto e
aT:
	em = 4503599627370496
	goto aU
aV:
	bL = ap
	goto aW
Y:
	if e == 0 {
		ex = *(*int32)(unsafe.Add(a, uint32(b+d<<2+-4)))
		aq = E
		T = ex >> 23
		goto Z
	}
	bS = 0
	if base.F64_ge(A, float64(0.5)) == bS {
		g = A
		G = E
		r = bS
		goto c
	}
	bT = E + 1
	if d != 0 {
		ar = bT
		as = 2
		goto aa
	}
	g = base.F64_sub(float64(1), A)
	G = bT
	r = 2
	goto c
ad:
	if bY != 0 {
		bZ = 16777216
		goto ae
	}
	b0 = 1
	goto af
aX:
	b4 = 1
	at = 0
	goto ai
ag:
	if b2 == 0 {
		goto aX
	}
	b3 = 16777216
	goto ah
aY:
	av = 1
	goto k
aj:
	if b8 == 0 {
		goto aY
	}
	b9 = 16777216
	goto ak
am:
	dL = dK
	goto an
l:
	az = bB + i<<(uint(bC)%32)
	cu = d
aZ:
	aA = cu + 1
	eF = *(*int32)(unsafe.Add(a, uint32(az)))
	if eF == 0 {
		az = az + -4
		cu = aA
		goto aZ
	}
	aB = d
	aC = b + 72 + (l3+d)<<3
a0:
	cv = aB + l3
	U = aB + 1
	eG = *(*int32)(unsafe.Add(a, uint32(B<<(uint(bC)%32)+33722552+U<<2)))
	*(*float64)(unsafe.Add(a, uint32(b+80+cv<<3))) = base.F64_convert_i32_s(eG)
	if C != 0 {
		goto a1
	}
	aE = 0
	dN = float64(0)
a2:
	cy = 3
	eX = *(*float64)(unsafe.Add(a, uint32(l0+aE<<(uint(cy)%32))))
	eY = *(*float64)(unsafe.Add(a, uint32(b+80+(cv-aE)<<(uint(cy)%32))))
	dO = base.F64_add(dN, base.F64_mul(eX, eY))
a3:
	*(*float64)(unsafe.Add(a, uint32(b+400+U<<3))) = dO
	if uint32(U) < uint32(aA) {
		aB = U
		aC = aC + 8
		goto a0
	}
	d = aA
	goto R
a1:
	V = aC
	W = l0
	cw = 0
	dM = float64(0)
a4:
	eT = *(*float64)(unsafe.Add(a, uint32(W)))
	cx = 8
	eU = *(*float64)(unsafe.Add(a, uint32(V+cx)))
	eV = *(*float64)(unsafe.Add(a, uint32(W+cx)))
	eW = *(*float64)(unsafe.Add(a, uint32(V)))
	aZ = base.F64_add(base.F64_add(dM, base.F64_mul(eT, eU)), base.F64_mul(eV, eW))
	aD = cw + -2
	if 0-l3&-2 != aD {
		V = V + -16
		W = W + 16
		cw = aD
		dM = aZ
		goto a4
	}
	if l3&1 == 0 {
		dO = aZ
		goto a3
	}
	aE = 0 - aD
	dN = aZ
	goto a2
aP:
	*(*int32)(unsafe.Add(a, uint32(b+d<<2))) = base.I32_trunc_sat_f64_s(j)
	c = d
	n = e
	goto m
a5:
	j = base.F64_reinterpret_i64(q - base.I64_extend_i32_u(aF)<<52)
	goto b
g:
	j = a0
	goto b
aL:
	l = 11 - base.I32_wrap_i64(base.I64_clz(eo))
	goto aM
aN:
	cA = 0
	aF = cA - f
	if cA-l < f {
		goto a5
	}
	if -52-l <= f {
		goto a6
	}
	j = base.F64_reinterpret_i64(bh)
	goto b
aO:
	cz = l + f
	if !(0 < cz) {
		j = base.F64_reinterpret_i64(q<<(uint(base.I64_extend_i32_u(f))%64) | bh)
		goto b
	}
	if !(0 < l) {
		j = base.F64_reinterpret_i64(q<<(uint(base.I64_extend_i32_u(1-l))%64)&4503599627370495 | base.I64_extend_i32_u(cz)<<52 | bh)
		goto b
	}
	j = base.F64_reinterpret_i64(base.I64_extend_i32_u(f)<<52 + q)
	goto b
a6:
	if 0 < l {
		goto a7
	}
	eq = 0
a8:
	cB = 1 - (f + l)
	if aF < cB {
		goto a9
	}
	cC = cB
ba:
	cD = cC + -1
	er = 1
	a0 = base.F64_copysign(base.F64_reinterpret_i64(int64(uint64(int64(uint64(eq|q&4503599627370495)>>(uint(base.I64_extend_i32_u(cD))%64))+er)>>(uint(er)%64))&(base.I64_extend_i32_u(base.B2i32(base.I64_ctz(q) == base.I64_extend_i32_u(cD&63)))^-1)), g)
	goto g
a7:
	eq = 4503599627370496
	goto a8
a9:
	cC = aF
	goto ba
au:
	aG = 0 - n
	if 4294966273 < uint32(n) {
		goto bb
	}
	if 4294966221 <= uint32(n) {
		goto bc
	}
	u = float64(0)
	goto d
av:
	u = base.F64_reinterpret_i64(base.I64_extend_i32_u(n)<<52 + 4607182418800017408)
	goto d
bc:
	cH = -1022 - n
	if aG < cH {
		goto bd
	}
	aH = cH
be:
	es = 1
	u = base.F64_reinterpret_i64(int64(uint64(int64(base.Ui64(int64(4503599627370496))>>(uint(base.I64_extend_i32_u(aH+-1))%64))+es)>>(uint(es)%64)) & (base.I64_extend_i32_u(base.B2i32(aH == 53)) ^ -1))
	goto d
bb:
	u = base.F64_reinterpret_i64(4607182418800017408 - base.I64_extend_i32_u(aG)<<52)
	goto d
bd:
	aH = aG
	goto be
ax:
	eH = *(*int32)(unsafe.Add(a, uint32(b+c<<2)))
	*(*float64)(unsafe.Add(a, uint32(b+400+c<<3))) = base.F64_mul(u, base.F64_convert_i32_s(eH))
	X = c + -1
	dP = base.F64_mul(u, float64(5.960464477539063e-08))
	goto ay
aE:
	cK = ac + 1
	cL = 3
	cM = cK & cL
	if uint32(cL) <= uint32(ac) {
		goto bf
	}
	cO = 0
	dT = float64(0)
bg:
	ae = cO << 3
	cP = cM
	dU = dT
bh:
	e7 = *(*float64)(unsafe.Add(a, uint32(ae)+uint32(_consts[247])))
	e8 = *(*float64)(unsafe.Add(a, uint32(ab+ae)))
	dV = base.F64_add(dU, base.F64_mul(e7, e8))
	cQ = cP + -1
	if cQ != 0 {
		ae = ae + 8
		cP = cQ
		dU = dV
		goto bh
	}
	a3 = dV
	goto n
aC:
	ac = i
	goto aD
bf:
	aJ = 0
	t = aJ
	cN = aJ
	dS = float64(0)
bi:
	eZ = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[247])))
	ad = ab + t
	e0 = *(*float64)(unsafe.Add(a, uint32(ad)))
	e1 = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[248])))
	e2 = *(*float64)(unsafe.Add(a, uint32(ad+8)))
	e3 = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[249])))
	e4 = *(*float64)(unsafe.Add(a, uint32(ad+16)))
	e5 = *(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[250])))
	e6 = *(*float64)(unsafe.Add(a, uint32(ad+24)))
	a2 = base.F64_add(base.F64_add(base.F64_add(base.F64_add(dS, base.F64_mul(eZ, e0)), base.F64_mul(e1, e2)), base.F64_mul(e3, e4)), base.F64_mul(e5, e6))
	aK = cN + -4
	if aJ-cK&-4 != aK {
		t = t + 32
		cN = aK
		dS = a2
		goto bi
	}
	if cM == 0 {
		a3 = a2
		goto n
	}
	cO = 0 - aK
	dT = a2
	goto bg
aG:
	a8 = float64(0)
	if c < 1 {
		J = a8
		goto h
	}
	dg = b + 240 + c<<3
	a9 = *(*float64)(unsafe.Add(a, uint32(dg)))
	if c&1 != 0 {
		goto bj
	}
	aR = c
	ec = a9
bk:
	if c == 1 {
		J = a8
		goto h
	}
	z = aR<<3 + (b + 240) + -16
	dj = aR + 2
	bb = ec
bl:
	ed = *(*float64)(unsafe.Add(a, uint32(z)))
	dk = z + 8
	ee = *(*float64)(unsafe.Add(a, uint32(dk)))
	bc = base.F64_add(ee, bb)
	bd = base.F64_add(ed, bc)
	*(*float64)(unsafe.Add(a, uint32(z))) = bd
	*(*float64)(unsafe.Add(a, uint32(z+16))) = base.F64_add(bb, base.F64_sub(ee, bc))
	*(*float64)(unsafe.Add(a, uint32(dk))) = base.F64_add(bc, base.F64_sub(ed, bd))
	dl = dj + -2
	if 2 < dl {
		z = z + -16
		dj = dl
		bb = bd
		goto bl
	}
	if c == 1 {
		J = a8
		goto h
	}
	dm = b + 240 + c<<3
	fp = *(*float64)(unsafe.Add(a, uint32(dm)))
	H = dm + -8
	dn = c + 1
	be = fp
bm:
	ef = *(*float64)(unsafe.Add(a, uint32(H)))
	bf = base.F64_add(ef, be)
	*(*float64)(unsafe.Add(a, uint32(H))) = bf
	*(*float64)(unsafe.Add(a, uint32(H+8))) = base.F64_add(be, base.F64_sub(ef, bf))
	do = dn + -1
	if 2 < uint32(do) {
		H = H + -8
		dn = do
		be = bf
		goto bm
	}
	aS = b + 240 + c<<3
	dp = c + 1
	eg = float64(0)
bn:
	fq = *(*float64)(unsafe.Add(a, uint32(aS)))
	eh = base.F64_add(eg, fq)
	dq = dp + -1
	if 2 < uint32(dq) {
		aS = aS + -8
		dp = dq
		eg = eh
		goto bn
	}
	J = eh
h:
	ei = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if r != 0 {
		goto bo
	}
	*(*float64)(unsafe.Add(a, uint32(l1))) = ei
	*(*float64)(unsafe.Add(a, uint32(l1)+16)) = J
	fr = *(*float64)(unsafe.Add(a, uint32(b)+248))
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = fr
	goto f
aF:
	if 0 <= c {
		goto bp
	}
	I = float64(0)
p:
	if r != 0 {
		goto bq
	}
	d0 = I
br:
	*(*float64)(unsafe.Add(a, uint32(l1))) = d0
	fe = *(*float64)(unsafe.Add(a, uint32(b)+240))
	a5 = base.F64_sub(fe, I)
	c0 = 1
	if c < c0 {
		af = a5
		goto q
	}
	c1 = 3
	c2 = c & c1
	if uint32(c+-1) < uint32(c1) {
		c4 = c0
		d2 = a5
		goto bs
	}
	x = b + 272
	aN = 0
	d1 = a5
bt:
	ff = *(*float64)(unsafe.Add(a, uint32(x+-24)))
	fg = *(*float64)(unsafe.Add(a, uint32(x+-16)))
	fh = *(*float64)(unsafe.Add(a, uint32(x+-8)))
	fi = *(*float64)(unsafe.Add(a, uint32(x)))
	a6 = base.F64_add(base.F64_add(base.F64_add(base.F64_add(d1, ff), fg), fh), fi)
	c3 = aN + 4
	if c&2147483644 != c3 {
		x = x + 32
		aN = c3
		d1 = a6
		goto bt
	}
	if c2 == 0 {
		af = a6
		goto q
	}
	c4 = aN + 5
	d2 = a6
bs:
	aO = b + 240 + c4<<3
	c5 = c2
	d3 = d2
bu:
	fj = *(*float64)(unsafe.Add(a, uint32(aO)))
	d4 = base.F64_add(d3, fj)
	c6 = c5 + -1
	if c6 != 0 {
		aO = aO + 8
		c5 = c6
		d3 = d4
		goto bu
	}
	af = d4
q:
	if r != 0 {
		goto bv
	}
	d5 = af
bw:
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = d5
	goto f
bp:
	cR = 3
	if c&cR != cR {
		goto bx
	}
	aM = c
	a4 = float64(0)
by:
	if uint32(c) < 3 {
		I = a4
		goto p
	}
	w = aM<<3 + (b + 240) + -24
	cY = aM + 1
	dY = a4
bz:
	fa = *(*float64)(unsafe.Add(a, uint32(w+24)))
	fb = *(*float64)(unsafe.Add(a, uint32(w+16)))
	fc = *(*float64)(unsafe.Add(a, uint32(w+8)))
	fd = *(*float64)(unsafe.Add(a, uint32(w)))
	dZ = base.F64_add(base.F64_add(base.F64_add(base.F64_add(dY, fa), fb), fc), fd)
	cZ = cY + -4
	if cZ != 0 {
		w = w + -32
		cY = cZ
		dY = dZ
		goto bz
	}
	I = dZ
	goto p
bx:
	cS = 3
	aL = b + 240 + c<<(uint(cS)%32)
	cT = c
	cU = (c + 1) & cS
	dW = float64(0)
bA:
	cV = -1
	cW = cT + cV
	e9 = *(*float64)(unsafe.Add(a, uint32(aL)))
	dX = base.F64_add(dW, e9)
	cX = cU + cV
	if cX != 0 {
		aL = aL + -8
		cT = cW
		cU = cX
		dW = dX
		goto bA
	}
	aM = cW
	a4 = dX
	goto by
bq:
	d0 = base.F64_neg(I)
	goto br
bv:
	d5 = base.F64_neg(af)
	goto bw
aH:
	c7 = 3
	if c&c7 != c7 {
		goto bB
	}
	aQ = c
	a7 = float64(0)
bC:
	if uint32(c) < 3 {
		ag = a7
		goto o
	}
	y = aQ<<3 + (b + 240) + -24
	de = aQ + 1
	d8 = a7
bD:
	fl = *(*float64)(unsafe.Add(a, uint32(y+24)))
	fm = *(*float64)(unsafe.Add(a, uint32(y+16)))
	fn = *(*float64)(unsafe.Add(a, uint32(y+8)))
	fo = *(*float64)(unsafe.Add(a, uint32(y)))
	d9 = base.F64_add(base.F64_add(base.F64_add(base.F64_add(d8, fl), fm), fn), fo)
	df = de + -4
	if df != 0 {
		y = y + -32
		de = df
		d8 = d9
		goto bD
	}
	ag = d9
	goto o
bB:
	c8 = 3
	aP = b + 240 + c<<(uint(c8)%32)
	c9 = c
	da = (c + 1) & c8
	d6 = float64(0)
bE:
	db = -1
	dc = c9 + db
	fk = *(*float64)(unsafe.Add(a, uint32(aP)))
	d7 = base.F64_add(d6, fk)
	dd = da + db
	if dd != 0 {
		aP = aP + -8
		c9 = dc
		da = dd
		d6 = d7
		goto bE
	}
	aQ = dc
	a7 = d7
	goto bC
aI:
	ea = base.F64_neg(ag)
	goto aJ
bj:
	dh = c + -1
	di = b + 240 + dh<<3
	eb = *(*float64)(unsafe.Add(a, uint32(di)))
	ba = base.F64_add(eb, a9)
	*(*float64)(unsafe.Add(a, uint32(di))) = ba
	*(*float64)(unsafe.Add(a, uint32(dg))) = base.F64_add(a9, base.F64_sub(eb, ba))
	aR = dh
	ec = ba
	goto bk
bo:
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_neg(ei)
	*(*float64)(unsafe.Add(a, uint32(l1)+16)) = base.F64_neg(J)
	fs = *(*float64)(unsafe.Add(a, uint32(b)+248))
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = base.F64_neg(fs)
	goto f
}

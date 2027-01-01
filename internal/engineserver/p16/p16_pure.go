package p16

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p15"
	"math"
	"unsafe"
)

func Fn298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var cB, b, cC, cD, l, d, I, J, cE, cF, cG, s, K, cH, cI, cJ int32
	var t, cK, cL, L, cM, cN, cO, u, cP, cQ, cR, N, cS, cT, cU, v int32
	var cV, cW, cX, O, cY, cZ, c0, w, c1, c2, c3, aD, P, c4, c5, c6 int32
	var x, Q, c7, c8, c9, y, aE, da, db, dc, R, dd, de, S, df, dg int32
	var dh, di, dj, dk, dl, dm, aF, dn, aG, do, aH, aI, dp, dq, dr, ds int32
	var T, dt, du, dv, z, dw, n, dx, dy, dz, dA, dB, dC, aJ, h, dD int32
	var e, dE, aK, U, dF, aL, dG, dH, dI, dJ, dK, aM, i, dL, f, dM int32
	var aN, V, dN, dO, dP, aO, aP, W, A, dQ, dR, dS, dT, o, dU, aQ int32
	var B, aR, dV, aS, aT, X, C, dW, dX, dY, dZ, D, d0, d1, E, aU int32
	var aV, aW, j, d2, d3, aX, d4, d5, g, d6, p, Y, aY, Z, d7, d8 int32
	var d9, aa, ab, ac, ea, eb, aZ, a0, ec, ed, ee, ef, eg, eh, ei, ej int32
	var c, ek, el, ad, em, k, en, eo, ep, ae, eq, er, es, et, eu, ev int64
	var a1, a2, ew, ex, af, ey, ez, a3, eA, a4, a5, eB, eC, eD, eE, a6 int64
	var eF, eG, ag, eH, eI, a7, a8, eJ, eK, eL, eM, eN, eO, F, a9, eP int64
	var eQ, ah, eR, eS, ba, eT, bb, eU, eV, eW, eX, bc, q, eY, eZ, ai int64
	var bd, aj, e0, e1, ak, be, bf, e2, e3, e4, e5, e6, e7, bg, bh, e8 int64
	var e9, bi, bj, fa, fb, fc, fd, bk, fe, ff, bl, fg, fh, bm, bn, fi int64
	var fj, bo, fk, fl, bp, fm, fn, bq, fo, fp, br, bs, fq, fr, bt, bu int64
	var fs, ft, fu, bv, fv, fw, bw, fx, fy, fz, fA, fB, fC, bx, fD, fE int64
	var fF, fG, fH, by, bz, bA, bB, bC, bD, fI, fJ, fK, fL, bE, bF, fM int64
	var fN, fO, al, bG, G, bH, bI, fP, fQ, bJ, fR, bK, bL, fS, fT, fU int64
	var fV, bM, bN, fW, fX, fY, fZ, f0, f1, bO, bP, f2, f3, f4, f5, bQ int64
	var bR, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, bS, gi, gj int64
	var gk, gl, gm, gn, gp, gq, gr, gs, r, bT, bU, gt, gu, am, gv, gw int64
	var gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, bV, bW, gI, gJ, gK int64
	var gL, gM, gN, gO, gP, gQ, gR, gS, gT, bX, gU, gV, gW, gX, gY, gZ int64
	var g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, bY, bZ, hb, b0, hc int64
	var hd, he, hf, hg, hh, hi, hj, hk, b1, b2, hl, hm, hn, ho, hp, hq int64
	var b3, hr, an, ao, hs, ht, hu, hv, hw, hx, b4 int64
	var ap, b5, aq, b6, b7, ar, hy, as, b8, b9, ca, cb, at, hz, hA, cc float64
	var cd, ce, cf, au, hB, cg, ch, ci, cj, av, ck, cl, cm, cn, aw, hC float64
	var co, ax, cp, cq, ay, H, cr, az, cs, ct, aA, hD, hE, hF, hG, hH float64
	var hI, hJ, hK, cu, hL, cv, aB, cw, cx, cy, cz, cA, aC, hM, hN, hO float64
	var hP, hQ, hR, hS, hT float64
	cB = m.G0
	b = cB - 4144
	m.G0 = b
	if 33030144 <= uint32(b+2080) {
		goto r
	}
	cC = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(cC-(b+2080)) < 131073 {
		goto r
	}
	Fn474(m, b+2080)
	a = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
r:
	c = 0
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
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1920)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1904)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1896)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1888)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1864)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1856)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = c
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	d = l + l1
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1792)))
	ap = *(*float64)(unsafe.Add(a, uint32(d)+1784))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = base.I64_extend_i32_u(I) & 255
	b5 = base.F64_convert_i32_u(l1)
	if 1 < uint32((I+-1)&255) {
		goto H
	}
	aq = float64(0)
	if base.F64_gt(ap, aq)|base.F64_lt(ap, aq) == 1 {
		goto s
	}
	as = aq
	k = 7
t:
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2072)) = k
	en = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+2064)) = en
	if 1 < uint64(k+-1) {
		goto I
	}
	b8 = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	b9 = float64(0)
	if base.F64_gt(b8, b9)|base.F64_lt(b8, b9) == 1 {
		goto u
	}
v:
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1840)))
	hT = *(*float64)(unsafe.Add(a, uint32(d)+1832))
	*(*float64)(unsafe.Add(a, uint32(b)+2048)) = hT
	*(*int64)(unsafe.Add(a, uint32(b)+2056)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b3
	hr = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hr
	Fn2110(m, b+4128, b+48, 76200, 1126080)
	a = m.M
	eh = m.ExcPending
	if eh != 0 {
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = an
	hs = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ht
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = an
	hu = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hv
	Fn1300(m, b+4128, b+32, b+16, b)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
b:
	ej = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ej == 0 {
		goto J
	}
	hw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = hx
K:
	m.G0 = b + 4144
	return
a:
	return
w:
	as = float64(0)
	k = 7
	goto t
s:
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = b5
	em = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1792)))
	hy = *(*float64)(unsafe.Add(a, uint32(d)+1784))
	as = hy
	k = em
	goto t
H:
	if I&255 == 0 {
		goto w
	}
	ek = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = ek
	el = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = el
	J = b + 1440
	ad = *(*int64)(unsafe.Add(a, uint32(J)+8))
	if ad != 1 {
		goto L
	}
	b6 = *(*float64)(unsafe.Add(a, uint32(J)))
	b7 = float64(0)
	s = base.F64_gt(b6, b7) | base.F64_lt(b6, b7)
d:
	if s == 0 {
		goto w
	}
	goto s
L:
	ar = *(*float64)(unsafe.Add(a, uint32(J)))
	if ad&-129 == 67 {
		cE = 0
		cF = *(*int32)(unsafe.Add(a, _consts[0]))
		cG = *(*int32)(unsafe.Add(a, uint32(cF+base.I32_trunc_sat_f64_u(ar))))
		s = base.B2i32(cG != cE)
		goto d
	}
	if ad == 4 {
		s = base.F64_ne(ar, float64(0))
		goto d
	}
	s = base.B2i32(base.I32_trunc_sat_f64_u(ar) != 0)
	goto d
u:
	eq = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = eq
	er = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = er
	Fn2110(m, b+4128, b+1408, 85840, 1088712)
	a = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	es = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = es
	hz = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(b)+2016)) = hz
	et = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = et
	eu = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = eu
	Fn2110(m, b+4128, b+1392, 85864, 1088784)
	a = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	ev = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2008)) = ev
	hA = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(b)+2000)) = hA
	a1 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if a1&4294967167 != 67 {
		goto b
	}
	a2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(a2+-1) {
		goto M
	}
	cc = *(*float64)(unsafe.Add(a, uint32(l4)))
	cd = float64(0)
	if base.F64_gt(cc, cd)|base.F64_lt(cc, cd) == 1 {
		goto x
	}
	goto b
I:
	if k == 0 {
		goto v
	}
	eo = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = ep
	K = b + 1424
	ae = *(*int64)(unsafe.Add(a, uint32(K)+8))
	if ae != 1 {
		goto N
	}
	ca = *(*float64)(unsafe.Add(a, uint32(K)))
	cb = float64(0)
	t = base.F64_gt(ca, cb) | base.F64_lt(ca, cb)
e:
	if t == 0 {
		goto v
	}
	goto u
N:
	at = *(*float64)(unsafe.Add(a, uint32(K)))
	if ae&-129 == 67 {
		cH = 0
		cI = *(*int32)(unsafe.Add(a, _consts[0]))
		cJ = *(*int32)(unsafe.Add(a, uint32(cI+base.I32_trunc_sat_f64_u(at))))
		t = base.B2i32(cJ != cH)
		goto e
	}
	if ae == 4 {
		t = base.F64_ne(at, float64(0))
		goto e
	}
	t = base.B2i32(base.I32_trunc_sat_f64_u(at) != 0)
	goto e
x:
	ey = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = ez
	Fn2110(m, b+4128, b+1360, 85880, 1088856)
	a = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	hB = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = hB
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = a3
	eA = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = eA
	Fn2110(m, b+1968, b+1344, 72264, 1252368)
	a = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = a5
	eB = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = eE
	Fn1300(m, b+2048, b+1328, b+1312, b+1296)
	a = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	if 1 < uint64(a6+-1) {
		goto O
	}
	cg = *(*float64)(unsafe.Add(a, uint32(b)+2048))
	ch = float64(0)
	if base.F64_gt(cg, ch)|base.F64_lt(cg, ch) != 1 {
		goto f
	}
g:
	hp = *(*int64)(unsafe.Add(a, uint32(b)+2064))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+2072))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hq
	Fn299(m, b+4128, l1, b+64)
	a = m.M
	eg = m.ExcPending
	if eg != 0 {
		goto a
	}
	goto b
M:
	if a2 == 0 {
		goto b
	}
	ew = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ew
	ex = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = ex
	L = b + 1376
	af = *(*int64)(unsafe.Add(a, uint32(L)+8))
	if af != 1 {
		goto P
	}
	ce = *(*float64)(unsafe.Add(a, uint32(L)))
	cf = float64(0)
	u = base.F64_gt(ce, cf) | base.F64_lt(ce, cf)
h:
	if u == 0 {
		goto b
	}
	goto x
P:
	au = *(*float64)(unsafe.Add(a, uint32(L)))
	if af&-129 == 67 {
		cM = 0
		cN = *(*int32)(unsafe.Add(a, _consts[0]))
		cO = *(*int32)(unsafe.Add(a, uint32(cN+base.I32_trunc_sat_f64_u(au))))
		u = base.B2i32(cO != cM)
		goto h
	}
	if af == 4 {
		u = base.F64_ne(au, float64(0))
		goto h
	}
	u = base.B2i32(base.I32_trunc_sat_f64_u(au) != 0)
	goto h
f:
	eH = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = eH
	eI = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = eI
	Fn2110(m, b+2032, b+1264, 85880, 1088928)
	a = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	a7 = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = a7
	a8 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = a8
	eJ = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = eJ
	eK = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = eK
	eL = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	eM = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = eM
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = eL
	Fn1303(m, b+4128, b+1248, b+1232, b+1216)
	a = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	eN = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = eN
	eO = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = eO
	Fn2110(m, b+4128, b+1200, 85896, 1089000)
	a = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = F
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+2016)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+2024)) = F
	if 1 < uint64(F+-1) {
		goto Q
	}
	ck = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	cl = float64(0)
	if base.F64_gt(ck, cl)|base.F64_lt(ck, cl) == 1 {
		goto y
	}
z:
	ax = *(*float64)(unsafe.Add(a, uint32(b)+2032))
	q = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = q
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = ax
	if uint64(q+-1) < 2 {
		H = ax
		bd = q
		goto A
	}
	if q == 0 {
		goto i
	}
	eY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = eZ
	P = b + 1120
	ai = *(*int64)(unsafe.Add(a, uint32(P)+8))
	if ai != 1 {
		goto R
	}
	cp = *(*float64)(unsafe.Add(a, uint32(P)))
	cq = float64(0)
	x = base.F64_gt(cp, cq) | base.F64_lt(cp, cq)
j:
	if x == 0 {
		az = ax
		aj = q
		goto B
	}
S:
	aE = base.I32_wrap_i64(a1)
	if aE < 6 {
		goto C
	}
	if (aE|128)&255 == 195 {
		goto C
	}
	be = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = be
	bf = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = bf
	e2 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	e3 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = e3
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = e2
	Fn660(m, b+4128, b+1104, b+1088)
	a = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = e5
T:
	bg = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = bg
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = bg
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = e9
	Fn897(m, b+1952, b+1072, b+1056)
	a = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1936)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = 37
	hD = *(*float64)(unsafe.Add(a, uint32(d)+1800))
	*(*float64)(unsafe.Add(a, uint32(b)+1920)) = hD
	hE = *(*float64)(unsafe.Add(a, uint32(d)+1816))
	*(*float64)(unsafe.Add(a, uint32(b)+1904)) = hE
	bi = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1808)))
	*(*int64)(unsafe.Add(a, uint32(b)+1928)) = bi
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1824)))
	fa = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = fa
	fb = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = fb
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1912)) = bj
	fc = *(*int64)(unsafe.Add(a, uint32(b)+1920))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(b)+1904))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = fd
	Fn1312(m, b+1888, b+1040, b+1024, b+1008)
	a = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+1896))
	if R < 6 {
		goto k
	}
	hF = *(*float64)(unsafe.Add(a, uint32(b)+1888))
	if base.B2i32(R == 7)&base.B2i32(base.I32_trunc_sat_f64_u(hF) == 0) != 0 {
		goto k
	}
	if R|128 == 195 {
		goto k
	}
	bk = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = bk
	fe = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = ff
	bl = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = bk
	Fn660(m, b+1872, b+992, b+976)
	a = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
U:
	bm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = bm
	bn = 4680641890163359744
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = bm
	fi = *(*int64)(unsafe.Add(a, uint32(b)+1872))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = fi
	fj = *(*int64)(unsafe.Add(a, uint32(b)+1880))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = fj
	Fn897(m, b+1856, b+960, b+944)
	a = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+1864))
	if S < 6 {
		goto l
	}
	hG = *(*float64)(unsafe.Add(a, uint32(b)+1856))
	if base.B2i32(S == 7)&base.B2i32(base.I32_trunc_sat_f64_u(hG) == 0) != 0 {
		goto l
	}
	if S|128 == 195 {
		goto l
	}
	bo = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = bo
	fk = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = fl
	bp = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = bo
	Fn660(m, b+1840, b+928, b+912)
	a = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
V:
	bq = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = bq
	fo = *(*int64)(unsafe.Add(a, uint32(b)+1840))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+1848))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = fp
	br = 4680658382837776384
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = br
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = bq
	Fn897(m, b+1984, b+896, b+880)
	a = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	dh = *(*int32)(unsafe.Add(a, uint32(b)+2024))
	if dh == 0 {
		goto W
	}
	bs = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = bs
	fq = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = fr
	bt = 4680640240895918080
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = bt
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = bs
	Fn671(m, b+1824, b+864, b+848, 914141616)
	a = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	bu = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	if base.I32_wrap_i64(bu) != 72 {
		goto X
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = 1
	hH = *(*float64)(unsafe.Add(a, uint32(b)+1984))
	dj = *(*int32)(unsafe.Add(a, uint32(l+base.I32_trunc_sat_f64_u(hH))))
	*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_convert_i32_u(dj)
Y:
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = 1
	hI = *(*float64)(unsafe.Add(a, uint32(b)+1808))
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = base.F64_add(hI, float64(2))
Z:
	fx = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	if fx == 1 {
		aF = b + 1824
		goto aa
	}
	fy = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = fz
	Fn782(m, b+1616, b+784)
	a = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	aF = b + 1616
aa:
	hJ = *(*float64)(unsafe.Add(a, uint32(aF)))
	fA = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	if fA == 1 {
		aG = b + 1792
		goto ab
	}
	fB = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = fC
	Fn782(m, b+1600, b+768)
	a = m.M
	dn = m.ExcPending
	if dn != 0 {
		goto a
	}
	aG = b + 1600
ab:
	hK = *(*float64)(unsafe.Add(a, uint32(aG)))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = base.F64_sub(hJ, hK)
	bx = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = bx
	fD = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = fE
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = bx
	fF = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = fF
	Fn727(m, b+4128, b+752, 85912, b+736, 1089144, 1)
	a = m.M
	do = m.ExcPending
	if do != 0 {
		goto a
	}
	cu = float64(0)
	hL = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if base.F64_ge(hL, cu) != 0 {
		goto ac
	}
	cv = cu
ad:
	aH = base.B2i32(bu == 1)
	aB = cv
ae:
	cw = float64(0)
	if base.F64_gt(aB, cw)|base.F64_lt(aB, cw) != 1 {
		goto i
	}
	aI = aH
af:
	fG = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = fH
	Fn2110(m, b+4128, b+704, 86200, 1089216)
	a = m.M
	dp = m.ExcPending
	if dp != 0 {
		goto a
	}
	by = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = by
	Fn2110(m, b+4128, b+688, 86216, 1089288)
	a = m.M
	dq = m.ExcPending
	if dq != 0 {
		goto a
	}
	bA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = bB
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = bC
	bD = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = bA
	fI = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	fJ = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fI
	Fn1303(m, b+4128, b+672, b+656, b+640)
	a = m.M
	dr = m.ExcPending
	if dr != 0 {
		goto a
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = fL
	Fn2110(m, b+1936, b+624, 86224, 1089360)
	a = m.M
	ds = m.ExcPending
	if ds != 0 {
		goto a
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	if 1 < uint64(bE+-1) {
		goto ag
	}
	bF = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2024)))
	cx = *(*float64)(unsafe.Add(a, uint32(b)+1936))
	cy = float64(0)
	if base.F64_gt(cx, cy)|base.F64_lt(cx, cy) == 1 {
		G = bF
		goto D
	}
	r = bF
c:
	if base.I32_wrap_i64(r) == 0 {
		goto ah
	}
	bT = 4680661681372659712
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = bT
	bU = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = bU
	gt = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = bU
	Fn1097(m, b+4128, b+368, b+352, -222109985, 1089576)
	a = m.M
	dF = m.ExcPending
	if dF != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = am
	gv = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = gv
	aL = base.I32_wrap_i64(am)
	switch aL + -58 {
	case 0, 9:
		goto ai
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto E
	default:
	}
	if aL != 195 {
		goto E
	}
ai:
	gw = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = gz
	Fn644(m, b+4128, b+336, b+320)
	a = m.M
	dG = m.ExcPending
	if dG != 0 {
		goto a
	}
	gA = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = gB
F:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+1816))
	if dI != 58 {
		goto aj
	}
	bV = 4680661681372659712
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = bV
	bW = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = bW
	gI = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gJ
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = bW
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = gL
	Fn638(m, b+4128, b+240, b+224, -222109985, b+208, 1)
	a = m.M
	dJ = m.ExcPending
	if dJ != 0 {
		goto a
	}
	gM = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = gN
ak:
	hQ = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	bX = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = bX
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = hQ
	if base.I32_wrap_i64(bX) == 58 {
		goto al
	}
	gU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gV
am:
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = g5
	goto g
O:
	if a6 == 0 {
		goto f
	}
	eF = *(*int64)(unsafe.Add(a, uint32(b)+2056))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = eF
	eG = *(*int64)(unsafe.Add(a, uint32(b)+2048))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = eG
	N = b + 1280
	ag = *(*int64)(unsafe.Add(a, uint32(N)+8))
	if ag != 1 {
		goto an
	}
	ci = *(*float64)(unsafe.Add(a, uint32(N)))
	cj = float64(0)
	v = base.F64_gt(ci, cj) | base.F64_lt(ci, cj)
m:
	if v != 0 {
		goto g
	}
	goto f
an:
	av = *(*float64)(unsafe.Add(a, uint32(N)))
	if ag&-129 == 67 {
		cS = 0
		cT = *(*int32)(unsafe.Add(a, _consts[0]))
		cU = *(*int32)(unsafe.Add(a, uint32(cT+base.I32_trunc_sat_f64_u(av))))
		v = base.B2i32(cU != cS)
		goto m
	}
	if ag == 4 {
		v = base.F64_ne(av, float64(0))
		goto m
	}
	v = base.B2i32(base.I32_trunc_sat_f64_u(av) != 0)
	goto m
i:
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(aO<<1)+uint32(_consts[5]))))
	W = aO * 12
	A = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[6])))
	dQ = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[7])))
	if uint32(dQ) <= uint32(A) {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[6]))) = A + aP
	dR = *(*int32)(unsafe.Add(a, _consts[8]))
	dS = 72
	*(*uint8)(unsafe.Add(a, uint32(dR+int32(uint32(A)>>4)))) = uint8(dS)
	o = A
ap:
	dU = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	B = aQ + o
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = dU
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 4
	aR = o + 16
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	base.MemoryFill(m, aQ+aR, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(l+o))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+1984)) = base.F64_convert_i32_u(o)
	g6 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = g7
	dV = 2
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(aS<<1)+uint32(_consts[5]))))
	X = aS * 12
	C = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[6])))
	dW = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[7])))
	if uint32(dW) <= uint32(C) {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[6]))) = C + aT
	dX = *(*int32)(unsafe.Add(a, _consts[8]))
	dY = 7
	*(*uint8)(unsafe.Add(a, uint32(dX+int32(uint32(C)>>4)))) = uint8(dY)
	D = C
ar:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = base.F64_convert_i32_u(D)
	d0 = 0
	d1 = *(*int32)(unsafe.Add(a, _consts[0]))
	E = d1 + D
	*(*uint16)(unsafe.Add(a, uint32(E)+2)) = uint16(dV)
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(d0)
	*(*int64)(unsafe.Add(a, uint32(E)+4)) = 65536
	aU = D + 16
	aV = 2147483647
	if uint32(aU) < uint32(aV) {
		goto as
	}
	aW = aV
at:
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aW
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1952)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1960)) = g9
	hR = *(*float64)(unsafe.Add(a, uint32(b)+1952))
	j = l + base.I32_trunc_sat_f64_u(hR)
	hS = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = hS
	ha = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(ha)
	d2 = 195
	*(*uint8)(unsafe.Add(a, uint32(j)+17)) = uint8(d2)
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = 4680774931070320640
	d3 = 2
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(d3)
	aX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[10])))
	if aX != 0 {
		goto au
	}
	d4 = 0
	d5 = m.G0
	g = d5 - 32
	m.G0 = g
	d6 = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[11])))
	Y = Fn2071(m, p, p)
	a = m.M
	aY = p << 3
	if aY == d4 {
		goto av
	}
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	d7 = *(*int32)(unsafe.Add(a, uint32(Z+Y)+4))
	base.MemoryCopy(m, Z+d7, Z+87912, aY)
av:
	if p < 1 {
		goto aw
	}
	d8 = 0
	d9 = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = 87912
	ab = d8
	ac = d9
ax:
	bY = *(*int64)(unsafe.Add(a, uint32(ac+aa)))
	if bY&-8796093022208 != -1618481116086272 {
		aZ = ac
		goto ay
	}
	ea = Fn2080(m, base.I32_wrap_i64(bY))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(g)+16)) = base.F64_convert_i32_u(ea)
	bZ = 72
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bZ
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bZ
	hb = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(g))) = hb
	Fn2077(m, Y, ab, g)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = eb
ay:
	a0 = ab + 1
	if p != a0 {
		aa = aa + 8
		ab = a0
		ac = aZ
		goto ax
	}
aw:
	m.G0 = g + 32
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(Y)
	b0 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = b0
	hc = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = he
	Fn1003(m, b+4128, b+176, 1055160, b+160)
	a = m.M
	ec = m.ExcPending
	if ec != 0 {
		goto a
	}
az:
	hf = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+1952))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+1960))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hi
	Fn244(m, b+4128, l1, b+144, b+128)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	hj = *(*int64)(unsafe.Add(a, uint32(b)+2000))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(b)+2008))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hk
	Fn2110(m, b+4128, b+112, 86224, 1090224)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1944)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1936)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b2
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b1
	hl = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hm
	Fn1320(m, b+4128, b+96, b+80)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	hn = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+2032)) = ho
	goto g
ah:
	Fn2001(m, 42, 72808)
	a = m.M
	dP = m.ExcPending
	if dP != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	Fn2001(m, 42, 72808)
	a = m.M
	dO = m.ExcPending
	if dO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn2001(m, 42, 72808)
	a = m.M
	dN = m.ExcPending
	if dN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = az
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = aj
	if uint64(aj+-1) <= 1 {
		aH = 0
		aB = az
		goto ae
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = e1
	Q = b + 720
	ak = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	if ak != 1 {
		goto aB
	}
	cs = *(*float64)(unsafe.Add(a, uint32(Q)))
	ct = float64(0)
	y = base.F64_gt(cs, ct) | base.F64_lt(cs, ct)
n:
	if y != 0 {
		aI = 0
		goto af
	}
	goto i
A:
	cr = float64(0)
	if base.F64_gt(H, cr)|base.F64_lt(H, cr) == 1 {
		goto S
	}
	az = H
	aj = bd
	goto B
y:
	eR = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = eR
	eS = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = eS
	Fn2110(m, b+4128, b+1168, 85912, 1089072)
	a = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	ba = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = ba
	eT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = eT
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = 0
	bb = 1
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = bb
	if ba != bb {
		goto aC
	}
	hC = *(*float64)(unsafe.Add(a, uint32(b)+1968))
	aD = base.F64_gt(hC, float64(0))
aD:
	bc = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2040)) = bc
	co = base.F64_convert_i32_u(aD)
	*(*float64)(unsafe.Add(a, uint32(b)+2032)) = co
	H = co
	bd = bc
	goto A
Q:
	if F == 0 {
		goto z
	}
	eP = *(*int64)(unsafe.Add(a, uint32(b)+2040))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = eP
	eQ = *(*int64)(unsafe.Add(a, uint32(b)+2032))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = eQ
	O = b + 1184
	ah = *(*int64)(unsafe.Add(a, uint32(O)+8))
	if ah != 1 {
		goto aE
	}
	cm = *(*float64)(unsafe.Add(a, uint32(O)))
	cn = float64(0)
	w = base.F64_gt(cm, cn) | base.F64_lt(cm, cn)
o:
	if w == 0 {
		goto z
	}
	goto y
aE:
	aw = *(*float64)(unsafe.Add(a, uint32(O)))
	if ah&-129 == 67 {
		cY = 0
		cZ = *(*int32)(unsafe.Add(a, _consts[0]))
		c0 = *(*int32)(unsafe.Add(a, uint32(cZ+base.I32_trunc_sat_f64_u(aw))))
		w = base.B2i32(c0 != cY)
		goto o
	}
	if ah == 4 {
		w = base.F64_ne(aw, float64(0))
		goto o
	}
	w = base.B2i32(base.I32_trunc_sat_f64_u(aw) != 0)
	goto o
aC:
	eU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = eU
	eV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = eV
	eW = *(*int64)(unsafe.Add(a, uint32(b)+1968))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(b)+1976))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = eX
	c2 = Fn2105(m, b+1152, b+1136)
	a = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	aD = base.B2i32(c2 == -1)
	goto aD
R:
	ay = *(*float64)(unsafe.Add(a, uint32(P)))
	if ai&-129 == 67 {
		c4 = 0
		c5 = *(*int32)(unsafe.Add(a, _consts[0]))
		c6 = *(*int32)(unsafe.Add(a, uint32(c5+base.I32_trunc_sat_f64_u(ay))))
		x = base.B2i32(c6 != c4)
		goto j
	}
	if ai == 4 {
		x = base.F64_ne(ay, float64(0))
		goto j
	}
	x = base.B2i32(base.I32_trunc_sat_f64_u(ay) != 0)
	goto j
aB:
	aA = *(*float64)(unsafe.Add(a, uint32(Q)))
	if ak&-129 == 67 {
		c7 = 0
		c8 = *(*int32)(unsafe.Add(a, _consts[0]))
		c9 = *(*int32)(unsafe.Add(a, uint32(c8+base.I32_trunc_sat_f64_u(aA))))
		y = base.B2i32(c9 != c7)
		goto n
	}
	if ak == 4 {
		y = base.F64_ne(aA, float64(0))
		goto n
	}
	y = base.B2i32(base.I32_trunc_sat_f64_u(aA) != 0)
	goto n
C:
	e6 = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1976)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+1968)) = e7
	goto T
k:
	fg = *(*int64)(unsafe.Add(a, uint32(b)+1896))
	*(*int64)(unsafe.Add(a, uint32(b)+1880)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+1888))
	*(*int64)(unsafe.Add(a, uint32(b)+1872)) = fh
	goto U
l:
	fm = *(*int64)(unsafe.Add(a, uint32(b)+1864))
	*(*int64)(unsafe.Add(a, uint32(b)+1848)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+1856))
	*(*int64)(unsafe.Add(a, uint32(b)+1840)) = fn
	goto V
aF:
	bv = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = bv
	fv = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = fw
	bw = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = bv
	Fn611(m, b+1792, b+816, b+800)
	a = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	goto Z
X:
	fs = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ft
	Fn1308(m, b+1808, b+832)
	a = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	fu = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	if fu != 1 {
		goto aF
	}
	goto Y
ac:
	cv = float64(1)
	goto ad
D:
	if base.I32_wrap_i64(G) == 0 {
		goto aA
	}
	bH = 4680661681372659712
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = bH
	bI = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = bI
	fP = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = fQ
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bH
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bI
	Fn1097(m, b+4128, b+592, b+576, -222109985, 1089432)
	a = m.M
	dw = m.ExcPending
	if dw != 0 {
		goto a
	}
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1832)) = bJ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1824)) = fR
	n = base.I32_wrap_i64(bJ)
	switch n + -58 {
	case 0, 9:
		goto aG
	case 1, 2, 3, 4, 5, 6, 7, 8:
		goto G
	default:
	}
	if n != 195 {
		goto G
	}
aG:
	bK = 4679818905709969408
	*(*int64)(unsafe.Add(a, uint32(b)+1552)) = bK
	bL = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = bL
	fS = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = fT
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = bL
	Fn644(m, b+4128, b+560, b+544)
	a = m.M
	dx = m.ExcPending
	if dx != 0 {
		goto a
	}
	fU = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = fV
aH:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+1816))
	if dA != 58 {
		goto aI
	}
	bQ = 4680661681372659712
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = bQ
	bR = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = bR
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = bR
	f8 = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = f9
	Fn638(m, b+4128, b+432, b+416, -222109985, b+400, 1)
	a = m.M
	dB = m.ExcPending
	if dB != 0 {
		goto a
	}
	ga = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = gb
aJ:
	hN = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	bS = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = bS
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = hN
	if base.I32_wrap_i64(bS) == 58 {
		goto aK
	}
	gi = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = gj
	r = G
	goto c
ag:
	if bE == 0 {
		fM = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2024)))
		r = fM
		goto c
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b)+1944))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1936))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fO
	T = b + 608
	al = *(*int64)(unsafe.Add(a, uint32(T)+8))
	if al != 1 {
		goto aL
	}
	cz = *(*float64)(unsafe.Add(a, uint32(T)))
	cA = float64(0)
	z = base.F64_gt(cz, cA) | base.F64_lt(cz, cA)
p:
	bG = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2024)))
	if z == 0 {
		r = bG
		goto c
	}
	G = bG
	goto D
aL:
	aC = *(*float64)(unsafe.Add(a, uint32(T)))
	if al&-129 == 67 {
		dt = 0
		du = *(*int32)(unsafe.Add(a, _consts[0]))
		dv = *(*int32)(unsafe.Add(a, uint32(du+base.I32_trunc_sat_f64_u(aC))))
		z = base.B2i32(dv != dt)
		goto p
	}
	if al == 4 {
		z = base.F64_ne(aC, float64(0))
		goto p
	}
	z = base.B2i32(base.I32_trunc_sat_f64_u(aC) != 0)
	goto p
G:
	if n < 6 {
		goto q
	}
	if n != 7 {
		goto aM
	}
	hM = *(*float64)(unsafe.Add(a, uint32(b)+1824))
	if base.I32_trunc_sat_f64_u(hM) == 0 {
		goto q
	}
aM:
	if n|128 == 195 {
		goto q
	}
	bM = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+1536)) = bM
	bN = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = bN
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bM
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bN
	Fn660(m, b+4128, b+528, b+512)
	a = m.M
	dy = m.ExcPending
	if dy != 0 {
		goto a
	}
	fY = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = fZ
aN:
	bO = 4679818905709969408
	*(*int64)(unsafe.Add(a, uint32(b)+1520)) = bO
	bP = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = bP
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = bP
	Fn897(m, b+4128, b+496, b+480)
	a = m.M
	dz = m.ExcPending
	if dz != 0 {
		goto a
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = f5
	goto aH
q:
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = f1
	goto aN
aI:
	gc = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gf
	Fn727(m, b+4128, b+464, 86224, b+448, 1089504, 1)
	a = m.M
	dC = m.ExcPending
	if dC != 0 {
		goto a
	}
	gg = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = gh
	goto aJ
aK:
	gk = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gl
	aJ = b + 1616
	h = b + 384
	dD = m.G0
	e = dD - 32
	m.G0 = e
	dE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dE != 58 {
		U = h
		goto aO
	}
	gm = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(e))) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = gq
	aK = e + 16
	Fn2090(m, aK, e)
	a = m.M
	U = aK
aO:
	gr = *(*int64)(unsafe.Add(a, uint32(U)+8))
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(aJ))) = gs
	m.G0 = e + 32
	r = G
	goto c
E:
	if base.B2i32(am != 1)|(aI^1) == 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+1816)) = 1
		hO = *(*float64)(unsafe.Add(a, uint32(b)+1824))
		hP = *(*float64)(unsafe.Add(a, uint32(b)+1984))
		*(*float64)(unsafe.Add(a, uint32(b)+1808)) = base.F64_add(hO, hP)
		goto F
	}
	gC = *(*int64)(unsafe.Add(a, uint32(b)+1824))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1832))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+1984))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1992))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = gF
	Fn611(m, b+4128, b+304, b+288)
	a = m.M
	dH = m.ExcPending
	if dH != 0 {
		goto a
	}
	gG = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1816)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = gH
	goto F
aj:
	gO = *(*int64)(unsafe.Add(a, uint32(b)+2016))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+2024))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1808))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1816))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = gR
	Fn727(m, b+4128, b+272, 86224, b+256, 1089648, 1)
	a = m.M
	dK = m.ExcPending
	if dK != 0 {
		goto a
	}
	gS = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = gT
	goto ak
al:
	gW = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = gX
	aM = b + 1616
	i = b + 192
	dL = m.G0
	f = dL - 32
	m.G0 = f
	dM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if dM != 58 {
		V = i
		goto aP
	}
	gY = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(f))) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = g1
	aN = f + 16
	Fn2090(m, aN, f)
	a = m.M
	V = aN
aP:
	g2 = *(*int64)(unsafe.Add(a, uint32(V)+8))
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(aM))) = g3
	m.G0 = f + 32
	goto am
ao:
	dT = Fn2003(m, aP, 72)
	a = m.M
	o = dT
	goto ap
aq:
	dZ = Fn2003(m, aT, 7)
	a = m.M
	D = dZ
	goto ar
as:
	aW = aU
	goto at
au:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(aX)
	goto az
J:
	b4 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b4
	*(*int64)(unsafe.Add(a, uint32(l0))) = b4
	goto K
}
func Fn310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var eu, b, ev, ew, e, bM, bN, ab, w, ex, ey, ez, eA, f, eB, x int32
	var bO, bP, eC, bQ, eD, bR, ac, eE, eF, bS, eG, c, eH, bT, eI, bU int32
	var bV, eJ, eK, eL, bW, ad, ae, eM, eN, eO, y, eP, bX, bY, eQ, eR int32
	var bZ, eS, b0, b1, eT, eU, af, eV, eW, eX, z, eY, eZ, b2, e0, b3 int32
	var A, b4, ag, ah, e1, e2, e3, B, b5, b6, b7, e4, e5, b8, i, b9 int32
	var ai, aj, e6, e7, e8, C, ca, cb, cc, e9, fa, cd, D, ce, ak, al int32
	var fb, fc, fd, E, cf, cg, fe, ch, ci, am, an, ff, fg, fh, F, cj int32
	var ck, fi, cl, cm, ao, ap, fj, fk, fl, G, fm, cn, fn, fo, co, l int32
	var aq, ar, fp, fq, fr, H, cp, cq, fs, cr, cs, as, at, ft, fu, fv int32
	var I, ct, cu, fw, cv, cw, au, av, fx, fy, fz, J, cx, cy, fA, fB int32
	var fC, cz, cA, aw, ax, fD, fE, fF, K, fG, cB, fH, fI, r, cC, ay int32
	var az, fJ, fK, fL, L, cD, cE, cF, fM, fN, cG, j, cH, aA, aB, fO int32
	var fP, fQ, N, cI, cJ, cK, fR, fS, cL, O, cM, aC, aD, fT, fU, fV int32
	var P, fW, cN, fX, fY, fZ, cO, f0, cP, f1, f2, f3, cQ, cR, aE, Q int32
	var f4, f5, f6, f7, s, f8, cS, R, cT, cU, f9, cV, cW, aF, S, ga int32
	var gb, gc, gd, T, ge, gf, U, cX, cY, cZ, k, gg, gh, c0, gi, gj int32
	var h, gk, t, aG, c1, aH, gl, gm, gn, aI, aJ, aK, gp, gq, c2, c3 int32
	var gr, gs, gt, c4, gu, c5, c6, gv, gw, gx, c7, aL, aM, gy, gz, gA int32
	var V, gB, c8, gC, aN, gD, gE, gF, W, gG, aO, gH, gI, gJ, gK, gL int32
	var gM, gN, gO int32
	var d, c9, da, gP, gQ, gR, gS, aP, db, gT, n, gU, gV, gW, gX, aQ int64
	var gY, gZ, aR, dc, g0, g1, aS, g2, g3, aT, dd, g4, g5, aU, g6, g7 int64
	var aV, de, g8, g9, ha, df, hb, hc, hd, he, aW, dg, hf, hg, hh, dh int64
	var hi, hj, hk, hl, aX, di, hm, hn, dj, ho, hp, hq, hr, hs, ht, hu int64
	var hv, hw, hx, hy, hz, hA, aY, dk, hB, hC, hD, dl, hE, hF, hG, hH int64
	var aZ, dm, hI, hJ, hK, dn, hL, hM, hN, hO, a0, do, hP, hQ, dp, X int64
	var hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2, a1, dq, h3, h4 int64
	var dr, h5, h6, a2, h7, h8, a3, ds, h9, ia, u, ib, ic, a4, dt, id int64
	var ie, Y, ig, ih, a5, du, ii, ij, Z, dv, g, dw, dx, dy, dz, dA int64
	var dB, ik, il, im, in, io, ip, iq, dC, dD, o, dE, ir, is, dF, dG int64
	var it, dH, iu, iv, iw, ix, iy, iz, iA, iB, iC, dI, iD, iE, a6, iF int64
	var iG, a7, dJ, iH, iI, p, iJ, iK, a8, dK, iL, iM, iN, iO, iP, iQ int64
	var iR, iS, iT, dL int64
	var iU, a9, dM, dN, dO, ba, iV, v, dP, dQ, dR, bb, bc, bd, dS, dT float64
	var be, iW, iX, bf, bg, bh, dU, dV, bi, iY, iZ, bj, bk, dW, dX, dY float64
	var bl, i0, bm, dZ, d0, d1, bn, i1, bo, d2, d3, d4, bp, i2, i3, i4 float64
	var bq, d5, d6, d7, br, i5, bs, d8, d9, ea, bt, i6, bu, eb, ec, ed float64
	var bv, i7, i8, bw, ee, ef, eg, bx, i9, ja, jb, by, bz, eh, ei, bA float64
	var jc, jd, bB, bC, bD, ej, ek, bE, je, jf, bF, bG, bH, el, em, bI float64
	var jg, jh, bJ, ji, jj, jk, q, en, eo, ep, bK, jl, jm, aa, eq, er float64
	var es, et, bL, jn float64
	eu = m.G0
	b = eu - 3664
	m.G0 = b
	if 33030144 <= uint32(b+1360) {
		goto x
	}
	ev = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(ev-(b+1360)) < 131073 {
		goto x
	}
	Fn474(m, b+1360)
	a = m.M
	ew = m.ExcPending
	if ew != 0 {
		goto a
	}
x:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = d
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
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	bM = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(bM<<1)+uint32(_consts[5]))))
	ab = bM * 12
	w = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[6])))
	ex = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[7])))
	if uint32(ex) <= uint32(w) {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[6]))) = w + bN
	ey = *(*int32)(unsafe.Add(a, _consts[8]))
	ez = 37
	*(*uint8)(unsafe.Add(a, uint32(ey+int32(uint32(w)>>4)))) = uint8(ez)
	f = w
af:
	eB = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(eB+f))) = l1
	x = f + 32
	bO = 0
ag:
	bP = 0
	eC = *(*int32)(unsafe.Add(a, _consts[0]))
	bQ = eC + x
	*(*uint8)(unsafe.Add(a, uint32(bQ+-16))) = uint8(bP)
	c9 = 0
	*(*int64)(unsafe.Add(a, uint32(bQ+-24))) = c9
	eD = *(*int32)(unsafe.Add(a, _consts[0]))
	bR = eD + x
	*(*uint8)(unsafe.Add(a, uint32(bR))) = uint8(bP)
	*(*int64)(unsafe.Add(a, uint32(bR+-8))) = c9
	ac = bO + 2
	if 2 != ac {
		x = x + 32
		bO = ac
		goto ag
	}
	eE = 0
	eF = *(*int32)(unsafe.Add(a, _consts[0]))
	bS = eF + f + ac<<4
	*(*int64)(unsafe.Add(a, uint32(bS)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(bS)+16)) = uint8(eE)
	eG = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(eG+f)+4)) = 3
	c = e + f
	iU = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = iU
	da = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(da)
	if uint32(base.I32_wrap_i64(da)) < 3 {
		goto c
	}
	eH = 0
	bT = *(*int32)(unsafe.Add(a, _consts[13]))
	if bT == eH {
		goto c
	}
	if uint32(f) < uint32(bT) {
		goto ah
	}
	eI = *(*int32)(unsafe.Add(a, _consts[15]))
	bU = int32(uint32(f) >> 5)
	bV = eI + bU&134217472 + bU&224
	gP = *(*int64)(unsafe.Add(a, uint32(bV)))
	gQ = *(*int64)(unsafe.Add(a, uint32(bV)+16))
	if gP&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(f)>>4)))%64))&(gQ^-1) == 0 {
		goto c
	}
ah:
	eJ = *(*int32)(unsafe.Add(a, _consts[14]))
	eK = 1
	*(*uint8)(unsafe.Add(a, uint32(eJ+int32(uint32(f)>>9)))) = uint8(eK)
c:
	eL = *(*int32)(unsafe.Add(a, uint32(c)))
	bW = e + eL
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+16)))
	a9 = *(*float64)(unsafe.Add(a, uint32(bW)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = base.I64_extend_i32_u(ad) & 255
	if 1 < uint32((ad+-1)&255) {
		goto ai
	}
	dM = float64(0)
	if base.F64_gt(a9, dM)|base.F64_lt(a9, dM) != 1 {
		goto d
	}
aj:
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	bY = e + bX
	iV = *(*float64)(unsafe.Add(a, uint32(bY)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = iV
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(bX)
	db = int64(*(*uint8)(unsafe.Add(a, uint32(bY)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = db
	gT = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gT
	Fn2110(m, b+3648, b+1008, 88880, 1139904)
	a = m.M
	eQ = m.ExcPending
	if eQ != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	n = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(n)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = v
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto ak
	}
	eR = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[13]))
	if bZ == eR {
		goto y
	}
	if uint32(f) < uint32(bZ) {
		goto al
	}
	eS = *(*int32)(unsafe.Add(a, _consts[15]))
	b0 = int32(uint32(f) >> 5)
	b1 = eS + b0&134217472 + b0&224
	gU = *(*int64)(unsafe.Add(a, uint32(b1)))
	gV = *(*int64)(unsafe.Add(a, uint32(b1)+16))
	if gU&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(f)>>4)))%64))&(gV^-1) == 0 {
		goto y
	}
al:
	eT = *(*int32)(unsafe.Add(a, _consts[14]))
	eU = 1
	*(*uint8)(unsafe.Add(a, uint32(eT+int32(uint32(f)>>9)))) = uint8(eU)
y:
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = v
am:
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gX
	af = b + 992
	aQ = *(*int64)(unsafe.Add(a, uint32(af)+8))
	if aQ != 1 {
		goto an
	}
	dQ = *(*float64)(unsafe.Add(a, uint32(af)))
	dR = float64(0)
	z = base.F64_gt(dQ, dR) | base.F64_lt(dQ, dR)
e:
	if z == 0 {
		goto b
	}
ao:
	eY = 0
	eZ = *(*int32)(unsafe.Add(a, _consts[16]))
	b2 = Fn1981(m, eY, 6)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, _consts[0]))
	b3 = b2 + e0
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b3))) = eZ + 340
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1312)) = base.F64_convert_i32_u(b2)
b:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	b4 = e + A
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+16)))
	bc = *(*float64)(unsafe.Add(a, uint32(b4)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = base.I64_extend_i32_u(ag) & 255
	if 1 < uint32((ag+-1)&255) {
		goto ap
	}
	bd = float64(0)
	if base.F64_gt(bc, bd)|base.F64_lt(bc, bd) == 1 {
		b6 = A
		goto z
	}
	i = A
	aS = 0
	bf = bd
A:
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(i)
	b9 = e + i
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+16)))
	bg = *(*float64)(unsafe.Add(a, uint32(b9)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = base.I64_extend_i32_u(ai) & 255
	if 1 < uint32((ai+-1)&255) {
		goto aq
	}
	bh = float64(0)
	if base.F64_gt(bg, bh)|base.F64_lt(bg, bh) == 1 {
		cb = i
		goto B
	}
	D = i
	aU = 0
	bj = bh
C:
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(D)
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = aU
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = bj
	ce = e + D
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+16)))
	bk = *(*float64)(unsafe.Add(a, uint32(ce)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = base.I64_extend_i32_u(ak) & 255
	if 1 < uint32((ak+-1)&255) {
		goto ar
	}
	dW = float64(0)
	if base.F64_gt(bk, dW)|base.F64_lt(bk, dW) == 1 {
		goto D
	}
E:
	df = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = df
as:
	hb = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = hc
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = 37
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(ch)
	ci = e + ch
	am = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+16)))
	bm = *(*float64)(unsafe.Add(a, uint32(ci)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = base.I64_extend_i32_u(am) & 255
	if 1 < uint32((am+-1)&255) {
		goto at
	}
	dZ = float64(0)
	if base.F64_gt(bm, dZ)|base.F64_lt(bm, dZ) == 1 {
		goto F
	}
G:
	dh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = dh
au:
	hi = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = hj
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 37
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(cl)
	cm = e + cl
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+16)))
	bo = *(*float64)(unsafe.Add(a, uint32(cm)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = base.I64_extend_i32_u(ao) & 255
	if 1 < uint32((ao+-1)&255) {
		goto av
	}
	d2 = float64(0)
	if base.F64_gt(bo, d2)|base.F64_lt(bo, d2) == 1 {
		goto H
	}
I:
	dj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = dj
aw:
	ho = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hx
	Fn153(m, b+1296, b+816, b+800, b+784, b+768, b+752)
	a = m.M
	fo = m.ExcPending
	if fo != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 37
	co = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(co)
	l = e + co
	hy = int64(*(*uint8)(unsafe.Add(a, uint32(l)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = hy
	i4 = *(*float64)(unsafe.Add(a, uint32(l)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = i4
	bq = *(*float64)(unsafe.Add(a, uint32(l)+8))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = base.I64_extend_i32_u(aq) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = bq
	if 1 < uint32((aq+-1)&255) {
		goto ax
	}
	d5 = float64(0)
	if base.F64_gt(bq, d5)|base.F64_lt(bq, d5) == 1 {
		goto J
	}
K:
	dl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = dl
ay:
	hE = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = hF
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = 37
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = base.F64_convert_i32_u(cr)
	cs = e + cr
	as = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+16)))
	bs = *(*float64)(unsafe.Add(a, uint32(cs)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = base.I64_extend_i32_u(as) & 255
	if 1 < uint32((as+-1)&255) {
		goto az
	}
	d8 = float64(0)
	if base.F64_gt(bs, d8)|base.F64_lt(bs, d8) == 1 {
		goto L
	}
M:
	dn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = dn
aA:
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 37
	cv = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(cv)
	hL = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = hM
	cw = e + cv
	au = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+16)))
	bu = *(*float64)(unsafe.Add(a, uint32(cw)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = base.I64_extend_i32_u(au) & 255
	if 1 < uint32((au+-1)&255) {
		goto aB
	}
	eb = float64(0)
	if base.F64_gt(bu, eb)|base.F64_lt(bu, eb) == 1 {
		goto N
	}
O:
	dp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = dp
aC:
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = X
	fB = *(*int32)(unsafe.Add(a, uint32(l)))
	hR = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = hS
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = X
	hT = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = h0
	Fn225(m, b+1168, fB, b+640, b+624, b+608, b+592, b+576, b+560)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 37
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(cz)
	cA = e + cz
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+16)))
	bw = *(*float64)(unsafe.Add(a, uint32(cA)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = base.I64_extend_i32_u(aw) & 255
	if 1 < uint32((aw+-1)&255) {
		goto aD
	}
	ee = float64(0)
	if base.F64_gt(bw, ee)|base.F64_lt(bw, ee) == 1 {
		goto P
	}
Q:
	dr = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = dr
aE:
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = h6
	Fn295(m, b+3648, b, b+512)
	a = m.M
	fI = m.ExcPending
	if fI != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = 37
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	jb = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = base.F64_convert_i32_u(r)
	cC = e + r
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(cC)+16)))
	by = *(*float64)(unsafe.Add(a, uint32(cC)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = base.I64_extend_i32_u(ay) & 255
	if 1 < uint32((ay+-1)&255) {
		goto aF
	}
	bz = float64(0)
	if base.F64_gt(by, bz)|base.F64_lt(by, bz) == 1 {
		cE = r
		goto R
	}
	j = r
	bB = bz
	u = 0
S:
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = base.F64_convert_i32_u(j)
	cH = e + j
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(cH)+16)))
	bC = *(*float64)(unsafe.Add(a, uint32(cH)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = base.I64_extend_i32_u(aA) & 255
	if 1 < uint32((aA+-1)&255) {
		goto aG
	}
	bD = float64(0)
	if base.F64_gt(bC, bD)|base.F64_lt(bC, bD) == 1 {
		cJ = j
		goto T
	}
	O = j
	bF = bD
	Y = 0
U:
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = base.F64_convert_i32_u(O)
	cM = e + O
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+16)))
	bG = *(*float64)(unsafe.Add(a, uint32(cM)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = bG
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = base.I64_extend_i32_u(aC) & 255
	if 1 < uint32((aC+-1)&255) {
		goto aH
	}
	bH = float64(0)
	if base.F64_gt(bG, bH)|base.F64_lt(bG, bH) == 1 {
		goto V
	}
	bJ = bH
	Z = 0
W:
	fY = 0
	fZ = *(*int32)(unsafe.Add(a, _consts[16]))
	cO = Fn1981(m, fY, 6)
	a = m.M
	f0 = *(*int32)(unsafe.Add(a, _consts[0]))
	cP = cO + f0
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(cP))) = fZ + 341
	dv = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dv
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(cO)
	f1 = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*float64)(unsafe.Add(a, uint32(b)+3440)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+3448)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+3464)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+3456)) = bF
	*(*int64)(unsafe.Add(a, uint32(b)+3480)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+3472)) = bJ
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3488)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3496)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3504)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3512)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+3424)) = jb
	*(*int64)(unsafe.Add(a, uint32(b)+3432)) = a2
	dw = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+3416)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+3408)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(b)+3424))
	*(*int64)(unsafe.Add(a, uint32(b)+3632)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+3640)) = a2
	dz = *(*int64)(unsafe.Add(a, uint32(b)+3440))
	*(*int64)(unsafe.Add(a, uint32(b)+3616)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+3624)) = u
	dA = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+3648)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+3608)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+3600)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dA
	ik = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = il
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = Y
	im = *(*int64)(unsafe.Add(a, uint32(b)+3456))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = im
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = Z
	in = *(*int64)(unsafe.Add(a, uint32(b)+3472))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = in
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = dv
	io = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = io
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	ip = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = iq
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g
	Fn45(m, b+3408, f1, b+400, b+384, b+368, b+352, b+336, b+320, b+304, b+288, b+272, b+256, b+240, b+224)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	dC = 4678802407210090496
	*(*int64)(unsafe.Add(a, uint32(b)+3584)) = dC
	dD = 6
	*(*int64)(unsafe.Add(a, uint32(b)+3592)) = dD
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3568)) = o
	dE = 7
	*(*int64)(unsafe.Add(a, uint32(b)+3576)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+3552)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+3560)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	ir = int64(*(*uint32)(unsafe.Add(a, uint32(b)+3416)))
	Fn753(m, b+3648, b+208, b+192, b+176)
	a = m.M
	f3 = m.ExcPending
	if f3 != 0 {
		goto a
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(cQ<<1)+uint32(_consts[5]))))
	aE = cQ * 12
	Q = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[6])))
	f4 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[7])))
	if uint32(f4) <= uint32(Q) {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[6]))) = Q + cR
	f5 = *(*int32)(unsafe.Add(a, _consts[8]))
	f6 = 72
	*(*uint8)(unsafe.Add(a, uint32(f5+int32(uint32(Q)>>4)))) = uint8(f6)
	s = Q
aJ:
	f8 = 0
	cS = *(*int32)(unsafe.Add(a, _consts[0]))
	R = cS + s
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = f8
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = 4
	cT = s + 16
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = cT
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	base.MemoryFill(m, cS+cT, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(e+s))) = 0
	cU = b + 3632
	f9 = 3
	cV = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(cV<<1)+uint32(_consts[5]))))
	aF = cV * 12
	S = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[6])))
	ga = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[7])))
	if uint32(ga) <= uint32(S) {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[6]))) = S + cW
	gb = *(*int32)(unsafe.Add(a, _consts[8]))
	gc = 7
	*(*uint8)(unsafe.Add(a, uint32(gb+int32(uint32(S)>>4)))) = uint8(gc)
	T = S
aL:
	*(*int64)(unsafe.Add(a, uint32(cU)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(cU))) = base.F64_convert_i32_u(T)
	ge = 0
	gf = *(*int32)(unsafe.Add(a, _consts[0]))
	U = gf + T
	*(*uint16)(unsafe.Add(a, uint32(U)+2)) = uint16(f9)
	*(*uint16)(unsafe.Add(a, uint32(U))) = uint16(ge)
	*(*int64)(unsafe.Add(a, uint32(U)+4)) = 65536
	cX = T + 16
	cY = 2147483647
	if uint32(cX) < uint32(cY) {
		goto aM
	}
	cZ = cY
aN:
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = cZ
	ji = *(*float64)(unsafe.Add(a, uint32(b)+3632))
	k = e + base.I32_trunc_sat_f64_u(ji)
	jj = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = jj
	is = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(is)
	gg = 1864
	*(*uint16)(unsafe.Add(a, uint32(k)+17)) = uint16(gg)
	*(*float64)(unsafe.Add(a, uint32(k)+32)) = base.F64_convert_i32_u(s)
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = 0
	gh = 3
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(gh)
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[17])))
	if c0 != 0 {
		goto aO
	}
	gi = 0
	gj = m.G0
	h = gj - 32
	m.G0 = h
	gk = *(*int32)(unsafe.Add(a, _consts[0]))
	t = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[18])))
	aG = Fn2071(m, t, t)
	a = m.M
	c1 = t << 3
	if c1 == gi {
		goto aP
	}
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	gl = *(*int32)(unsafe.Add(a, uint32(aH+aG)+4))
	base.MemoryCopy(m, aH+gl, aH+105360, c1)
aP:
	if t < 1 {
		goto aQ
	}
	gm = 0
	gn = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = 105360
	aJ = gm
	aK = gn
aR:
	dF = *(*int64)(unsafe.Add(a, uint32(aK+aI)))
	if dF&-8796093022208 != -1618481116086272 {
		c2 = aK
		goto aS
	}
	gp = Fn2080(m, base.I32_wrap_i64(dF))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = base.F64_convert_i32_u(gp)
	dG = 72
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = dG
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = dG
	it = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(h))) = it
	Fn2077(m, aG, aJ, h)
	a = m.M
	gq = *(*int32)(unsafe.Add(a, _consts[0]))
	c2 = gq
aS:
	c3 = aJ + 1
	if t != c3 {
		aI = aI + 8
		aJ = c3
		aK = c2
		goto aR
	}
aQ:
	m.G0 = h + 32
	*(*float64)(unsafe.Add(a, uint32(b)+3536)) = base.F64_convert_i32_u(aG)
	dH = 72
	*(*int64)(unsafe.Add(a, uint32(b)+3544)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dH
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+3536))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iw
	Fn1003(m, b+3520, b+160, 1061496, b+144)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto a
	}
aT:
	if ir == 0 {
		goto aU
	}
	ix = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+3632))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3640))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = iA
	Fn727(m, b+3616, b+128, 88856, b+112, 1231776, 1)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3416))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+3408))
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = iC
	jk = *(*float64)(unsafe.Add(a, uint32(b)+1120))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = jk
	dI = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(dI)
	if uint32(base.I32_wrap_i64(dI)) < 3 {
		goto f
	}
	gt = 0
	c4 = *(*int32)(unsafe.Add(a, _consts[13]))
	if c4 == gt {
		goto f
	}
	if uint32(f) < uint32(c4) {
		goto aV
	}
	gu = *(*int32)(unsafe.Add(a, _consts[15]))
	c5 = int32(uint32(f) >> 5)
	c6 = gu + c5&134217472 + c5&224
	iD = *(*int64)(unsafe.Add(a, uint32(c6)))
	iE = *(*int64)(unsafe.Add(a, uint32(c6)+16))
	if iD&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(f)>>4)))%64))&(iE^-1) == 0 {
		goto f
	}
aV:
	gv = *(*int32)(unsafe.Add(a, _consts[14]))
	gw = 1
	*(*uint8)(unsafe.Add(a, uint32(gv+int32(uint32(f)>>9)))) = uint8(gw)
f:
	gx = *(*int32)(unsafe.Add(a, uint32(c)))
	c7 = e + gx
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+16)))
	q = *(*float64)(unsafe.Add(a, uint32(c7)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = q
	a6 = base.I64_extend_i32_u(aL) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = a6
	if 1 < uint32((aL+-1)&255) {
		goto aW
	}
	en = float64(0)
	if base.F64_gt(q, en)|base.F64_lt(q, en) == 1 {
		goto X
	}
	p = a6
	aa = q
g:
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = p
	if 1 < uint64(p+-1) {
		goto aX
	}
	eq = *(*float64)(unsafe.Add(a, uint32(b)+1344))
	er = float64(0)
	if base.F64_gt(eq, er)|base.F64_lt(eq, er) == 1 {
		goto Y
	}
h:
	gK = *(*int32)(unsafe.Add(a, uint32(c)))
	gL = *(*int32)(unsafe.Add(a, uint32(e+gK)))
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b))) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iR
	Fn307(m, b+3648, gL, b)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	gN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if gN == 0 {
		goto aY
	}
	iS = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = iT
aZ:
	m.G0 = b + 3664
	return
a:
	return
ae:
	eA = Fn2003(m, bN, 37)
	a = m.M
	f = eA
	goto af
d:
	eP = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(eP)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	goto b
ai:
	if ad&255 == 0 {
		goto d
	}
	gR = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = gS
	ae = b + 1024
	aP = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	if aP != 1 {
		goto a0
	}
	dN = *(*float64)(unsafe.Add(a, uint32(ae)))
	dO = float64(0)
	y = base.F64_gt(dN, dO) | base.F64_lt(dN, dO)
i:
	if y != 0 {
		goto aj
	}
	goto d
a0:
	ba = *(*float64)(unsafe.Add(a, uint32(ae)))
	if aP&-129 == 67 {
		eM = 0
		eN = *(*int32)(unsafe.Add(a, _consts[0]))
		eO = *(*int32)(unsafe.Add(a, uint32(eN+base.I32_trunc_sat_f64_u(ba))))
		y = base.B2i32(eO != eM)
		goto i
	}
	if aP == 4 {
		y = base.F64_ne(ba, float64(0))
		goto i
	}
	y = base.B2i32(base.I32_trunc_sat_f64_u(ba) != 0)
	goto i
ak:
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = n
	if 1 < uint64(n+-1) {
		goto a1
	}
	dP = float64(0)
	if base.F64_gt(v, dP)|base.F64_lt(v, dP) == 1 {
		goto ao
	}
	goto b
a1:
	if n == 0 {
		goto b
	}
	goto am
an:
	bb = *(*float64)(unsafe.Add(a, uint32(af)))
	if aQ&-129 == 67 {
		eV = 0
		eW = *(*int32)(unsafe.Add(a, _consts[0]))
		eX = *(*int32)(unsafe.Add(a, uint32(eW+base.I32_trunc_sat_f64_u(bb))))
		z = base.B2i32(eX != eV)
		goto e
	}
	if aQ == 4 {
		z = base.F64_ne(bb, float64(0))
		goto e
	}
	z = base.B2i32(base.I32_trunc_sat_f64_u(bb) != 0)
	goto e
Z:
	i = b8
	aS = 0
	bf = float64(0)
	goto A
z:
	b7 = e + b6
	iW = *(*float64)(unsafe.Add(a, uint32(b7)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = iW
	dc = int64(*(*uint8)(unsafe.Add(a, uint32(b7)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = dc
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = g0
	Fn2110(m, b+3648, b+960, 100680, 1140120)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	iX = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	e5 = *(*int32)(unsafe.Add(a, uint32(c)))
	i = e5
	aS = g1
	bf = iX
	goto A
ap:
	if ag&255 == 0 {
		b8 = A
		goto Z
	}
	gY = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gZ
	ah = b + 976
	aR = *(*int64)(unsafe.Add(a, uint32(ah)+8))
	if aR != 1 {
		goto a2
	}
	dS = *(*float64)(unsafe.Add(a, uint32(ah)))
	dT = float64(0)
	B = base.F64_gt(dS, dT) | base.F64_lt(dS, dT)
j:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if B == 0 {
		b8 = b5
		goto Z
	}
	b6 = b5
	goto z
a2:
	be = *(*float64)(unsafe.Add(a, uint32(ah)))
	if aR&-129 == 67 {
		e1 = 0
		e2 = *(*int32)(unsafe.Add(a, _consts[0]))
		e3 = *(*int32)(unsafe.Add(a, uint32(e2+base.I32_trunc_sat_f64_u(be))))
		B = base.B2i32(e3 != e1)
		goto j
	}
	if aR == 4 {
		B = base.F64_ne(be, float64(0))
		goto j
	}
	B = base.B2i32(base.I32_trunc_sat_f64_u(be) != 0)
	goto j
aa:
	D = cd
	aU = 0
	bj = float64(0)
	goto C
B:
	cc = e + cb
	dd = int64(*(*uint8)(unsafe.Add(a, uint32(cc)+16)))
	iY = *(*float64)(unsafe.Add(a, uint32(cc)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = iY
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = dd
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = g4
	Fn2110(m, b+1248, b+928, 100704, 1140192)
	a = m.M
	e9 = m.ExcPending
	if e9 != 0 {
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(c)))
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	iZ = *(*float64)(unsafe.Add(a, uint32(b)+1248))
	D = fa
	aU = g5
	bj = iZ
	goto C
aq:
	if ai&255 == 0 {
		cd = i
		goto aa
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = g3
	aj = b + 944
	aT = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	if aT != 1 {
		goto a3
	}
	dU = *(*float64)(unsafe.Add(a, uint32(aj)))
	dV = float64(0)
	C = base.F64_gt(dU, dV) | base.F64_lt(dU, dV)
k:
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if C == 0 {
		cd = ca
		goto aa
	}
	cb = ca
	goto B
a3:
	bi = *(*float64)(unsafe.Add(a, uint32(aj)))
	if aT&-129 == 67 {
		e6 = 0
		e7 = *(*int32)(unsafe.Add(a, _consts[0]))
		e8 = *(*int32)(unsafe.Add(a, uint32(e7+base.I32_trunc_sat_f64_u(bi))))
		C = base.B2i32(e8 != e6)
		goto k
	}
	if aT == 4 {
		C = base.F64_ne(bi, float64(0))
		goto k
	}
	C = base.B2i32(base.I32_trunc_sat_f64_u(bi) != 0)
	goto k
D:
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(cf)
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 37
	cg = e + cf
	i0 = *(*float64)(unsafe.Add(a, uint32(cg)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = i0
	de = int64(*(*uint8)(unsafe.Add(a, uint32(cg)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = de
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = g8
	Fn2110(m, b+1200, b+896, 100472, 1140264)
	a = m.M
	fe = m.ExcPending
	if fe != 0 {
		goto a
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = ha
	goto as
ar:
	if ak&255 == 0 {
		goto E
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = g7
	al = b + 912
	aV = *(*int64)(unsafe.Add(a, uint32(al)+8))
	if aV != 1 {
		goto a4
	}
	dX = *(*float64)(unsafe.Add(a, uint32(al)))
	dY = float64(0)
	E = base.F64_gt(dX, dY) | base.F64_lt(dX, dY)
l:
	if E == 0 {
		goto E
	}
	goto D
a4:
	bl = *(*float64)(unsafe.Add(a, uint32(al)))
	if aV&-129 == 67 {
		fb = 0
		fc = *(*int32)(unsafe.Add(a, _consts[0]))
		fd = *(*int32)(unsafe.Add(a, uint32(fc+base.I32_trunc_sat_f64_u(bl))))
		E = base.B2i32(fd != fb)
		goto l
	}
	if aV == 4 {
		E = base.F64_ne(bl, float64(0))
		goto l
	}
	E = base.B2i32(base.I32_trunc_sat_f64_u(bl) != 0)
	goto l
F:
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = 37
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = base.F64_convert_i32_u(cj)
	ck = e + cj
	dg = int64(*(*uint8)(unsafe.Add(a, uint32(ck)+16)))
	i1 = *(*float64)(unsafe.Add(a, uint32(ck)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = i1
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dg
	hf = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hf
	Fn2110(m, b+1152, b+864, 88432, 1140336)
	a = m.M
	fi = m.ExcPending
	if fi != 0 {
		goto a
	}
	hg = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = hh
	goto au
at:
	if am&255 == 0 {
		goto G
	}
	hd = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = he
	an = b + 880
	aW = *(*int64)(unsafe.Add(a, uint32(an)+8))
	if aW != 1 {
		goto a5
	}
	d0 = *(*float64)(unsafe.Add(a, uint32(an)))
	d1 = float64(0)
	F = base.F64_gt(d0, d1) | base.F64_lt(d0, d1)
m:
	if F == 0 {
		goto G
	}
	goto F
a5:
	bn = *(*float64)(unsafe.Add(a, uint32(an)))
	if aW&-129 == 67 {
		ff = 0
		fg = *(*int32)(unsafe.Add(a, _consts[0]))
		fh = *(*int32)(unsafe.Add(a, uint32(fg+base.I32_trunc_sat_f64_u(bn))))
		F = base.B2i32(fh != ff)
		goto m
	}
	if aW == 4 {
		F = base.F64_ne(bn, float64(0))
		goto m
	}
	F = base.B2i32(base.I32_trunc_sat_f64_u(bn) != 0)
	goto m
H:
	fm = *(*int32)(unsafe.Add(a, uint32(c)))
	cn = e + fm
	i2 = *(*float64)(unsafe.Add(a, uint32(cn)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = i2
	di = int64(*(*uint8)(unsafe.Add(a, uint32(cn)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = di
	hm = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hm
	Fn2110(m, b+3648, b+832, 100504, 1140408)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	hn = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = hn
	i3 = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = i3
	goto aw
av:
	if ao&255 == 0 {
		goto I
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hl
	ap = b + 848
	aX = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	if aX != 1 {
		goto a6
	}
	d3 = *(*float64)(unsafe.Add(a, uint32(ap)))
	d4 = float64(0)
	G = base.F64_gt(d3, d4) | base.F64_lt(d3, d4)
n:
	if G == 0 {
		goto I
	}
	goto H
a6:
	bp = *(*float64)(unsafe.Add(a, uint32(ap)))
	if aX&-129 == 67 {
		fj = 0
		fk = *(*int32)(unsafe.Add(a, _consts[0]))
		fl = *(*int32)(unsafe.Add(a, uint32(fk+base.I32_trunc_sat_f64_u(bp))))
		G = base.B2i32(fl != fj)
		goto n
	}
	if aX == 4 {
		G = base.F64_ne(bp, float64(0))
		goto n
	}
	G = base.B2i32(base.I32_trunc_sat_f64_u(bp) != 0)
	goto n
J:
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(cp)
	cq = e + cp
	dk = int64(*(*uint8)(unsafe.Add(a, uint32(cq)+16)))
	i5 = *(*float64)(unsafe.Add(a, uint32(cq)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = i5
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = dk
	hB = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hB
	Fn2110(m, b+1232, b+720, 100704, 1233432)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	hC = *(*int64)(unsafe.Add(a, uint32(b)+1240))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = hD
	goto ay
ax:
	if aq&255 == 0 {
		goto K
	}
	hz = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = hA
	ar = b + 736
	aY = *(*int64)(unsafe.Add(a, uint32(ar)+8))
	if aY != 1 {
		goto a7
	}
	d6 = *(*float64)(unsafe.Add(a, uint32(ar)))
	d7 = float64(0)
	H = base.F64_gt(d6, d7) | base.F64_lt(d6, d7)
o:
	if H == 0 {
		goto K
	}
	goto J
a7:
	br = *(*float64)(unsafe.Add(a, uint32(ar)))
	if aY&-129 == 67 {
		fp = 0
		fq = *(*int32)(unsafe.Add(a, _consts[0]))
		fr = *(*int32)(unsafe.Add(a, uint32(fq+base.I32_trunc_sat_f64_u(br))))
		H = base.B2i32(fr != fp)
		goto o
	}
	if aY == 4 {
		H = base.F64_ne(br, float64(0))
		goto o
	}
	H = base.B2i32(base.I32_trunc_sat_f64_u(br) != 0)
	goto o
L:
	ct = *(*int32)(unsafe.Add(a, uint32(c)))
	cu = e + ct
	dm = int64(*(*uint8)(unsafe.Add(a, uint32(cu)+16)))
	i6 = *(*float64)(unsafe.Add(a, uint32(cu)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = i6
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = base.F64_convert_i32_u(ct)
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dm
	hI = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = hI
	Fn2110(m, b+1184, b+688, 106064, 1233504)
	a = m.M
	fw = m.ExcPending
	if fw != 0 {
		goto a
	}
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = hK
	goto aA
az:
	if as&255 == 0 {
		goto M
	}
	hG = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hH
	at = b + 704
	aZ = *(*int64)(unsafe.Add(a, uint32(at)+8))
	if aZ != 1 {
		goto a8
	}
	d9 = *(*float64)(unsafe.Add(a, uint32(at)))
	ea = float64(0)
	I = base.F64_gt(d9, ea) | base.F64_lt(d9, ea)
p:
	if I == 0 {
		goto M
	}
	goto L
a8:
	bt = *(*float64)(unsafe.Add(a, uint32(at)))
	if aZ&-129 == 67 {
		ft = 0
		fu = *(*int32)(unsafe.Add(a, _consts[0]))
		fv = *(*int32)(unsafe.Add(a, uint32(fu+base.I32_trunc_sat_f64_u(bt))))
		I = base.B2i32(fv != ft)
		goto p
	}
	if aZ == 4 {
		I = base.F64_ne(bt, float64(0))
		goto p
	}
	I = base.B2i32(base.I32_trunc_sat_f64_u(bt) != 0)
	goto p
N:
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 37
	cx = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = base.F64_convert_i32_u(cx)
	cy = e + cx
	do = int64(*(*uint8)(unsafe.Add(a, uint32(cy)+16)))
	i7 = *(*float64)(unsafe.Add(a, uint32(cy)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = i7
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = do
	hP = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hP
	Fn2110(m, b+3648, b+656, 106080, 1233576)
	a = m.M
	fA = m.ExcPending
	if fA != 0 {
		goto a
	}
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = hQ
	i8 = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = i8
	goto aC
aB:
	if au&255 == 0 {
		goto O
	}
	hN = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hO
	av = b + 672
	a0 = *(*int64)(unsafe.Add(a, uint32(av)+8))
	if a0 != 1 {
		goto a9
	}
	ec = *(*float64)(unsafe.Add(a, uint32(av)))
	ed = float64(0)
	J = base.F64_gt(ec, ed) | base.F64_lt(ec, ed)
q:
	if J == 0 {
		goto O
	}
	goto N
a9:
	bv = *(*float64)(unsafe.Add(a, uint32(av)))
	if a0&-129 == 67 {
		fx = 0
		fy = *(*int32)(unsafe.Add(a, _consts[0]))
		fz = *(*int32)(unsafe.Add(a, uint32(fy+base.I32_trunc_sat_f64_u(bv))))
		J = base.B2i32(fz != fx)
		goto q
	}
	if a0 == 4 {
		J = base.F64_ne(bv, float64(0))
		goto q
	}
	J = base.B2i32(base.I32_trunc_sat_f64_u(bv) != 0)
	goto q
P:
	fG = *(*int32)(unsafe.Add(a, uint32(c)))
	cB = e + fG
	i9 = *(*float64)(unsafe.Add(a, uint32(cB)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1104)) = i9
	dq = int64(*(*uint8)(unsafe.Add(a, uint32(cB)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = dq
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = h3
	Fn2110(m, b+3648, b+528, 106176, 1233648)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = h4
	ja = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = ja
	goto aE
aD:
	if aw&255 == 0 {
		goto Q
	}
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = h2
	ax = b + 544
	a1 = *(*int64)(unsafe.Add(a, uint32(ax)+8))
	if a1 != 1 {
		goto ba
	}
	ef = *(*float64)(unsafe.Add(a, uint32(ax)))
	eg = float64(0)
	K = base.F64_gt(ef, eg) | base.F64_lt(ef, eg)
r:
	if K == 0 {
		goto Q
	}
	goto P
ba:
	bx = *(*float64)(unsafe.Add(a, uint32(ax)))
	if a1&-129 == 67 {
		fD = 0
		fE = *(*int32)(unsafe.Add(a, _consts[0]))
		fF = *(*int32)(unsafe.Add(a, uint32(fE+base.I32_trunc_sat_f64_u(bx))))
		K = base.B2i32(fF != fD)
		goto r
	}
	if a1 == 4 {
		K = base.F64_ne(bx, float64(0))
		goto r
	}
	K = base.B2i32(base.I32_trunc_sat_f64_u(bx) != 0)
	goto r
ab:
	j = cG
	bB = float64(0)
	u = 0
	goto S
R:
	cF = e + cE
	jc = *(*float64)(unsafe.Add(a, uint32(cF)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = jc
	ds = int64(*(*uint8)(unsafe.Add(a, uint32(cF)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = ds
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = h9
	Fn2110(m, b+3648, b+480, 89776, 1233720)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	ia = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	jd = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	fN = *(*int32)(unsafe.Add(a, uint32(c)))
	j = fN
	bB = jd
	u = ia
	goto S
aF:
	if ay&255 == 0 {
		cG = r
		goto ab
	}
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = h8
	az = b + 496
	a3 = *(*int64)(unsafe.Add(a, uint32(az)+8))
	if a3 != 1 {
		goto bb
	}
	eh = *(*float64)(unsafe.Add(a, uint32(az)))
	ei = float64(0)
	L = base.F64_gt(eh, ei) | base.F64_lt(eh, ei)
s:
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	if L == 0 {
		cG = cD
		goto ab
	}
	cE = cD
	goto R
bb:
	bA = *(*float64)(unsafe.Add(a, uint32(az)))
	if a3&-129 == 67 {
		fJ = 0
		fK = *(*int32)(unsafe.Add(a, _consts[0]))
		fL = *(*int32)(unsafe.Add(a, uint32(fK+base.I32_trunc_sat_f64_u(bA))))
		L = base.B2i32(fL != fJ)
		goto s
	}
	if a3 == 4 {
		L = base.F64_ne(bA, float64(0))
		goto s
	}
	L = base.B2i32(base.I32_trunc_sat_f64_u(bA) != 0)
	goto s
ac:
	O = cL
	bF = float64(0)
	Y = 0
	goto U
T:
	cK = e + cJ
	je = *(*float64)(unsafe.Add(a, uint32(cK)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1072)) = je
	dt = int64(*(*uint8)(unsafe.Add(a, uint32(cK)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dt
	id = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = id
	Fn2110(m, b+3648, b+448, 89328, 1233792)
	a = m.M
	fR = m.ExcPending
	if fR != 0 {
		goto a
	}
	ie = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	jf = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	fS = *(*int32)(unsafe.Add(a, uint32(c)))
	O = fS
	bF = jf
	Y = ie
	goto U
aG:
	if aA&255 == 0 {
		cL = j
		goto ac
	}
	ib = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ic
	aB = b + 464
	a4 = *(*int64)(unsafe.Add(a, uint32(aB)+8))
	if a4 != 1 {
		goto bc
	}
	ej = *(*float64)(unsafe.Add(a, uint32(aB)))
	ek = float64(0)
	N = base.F64_gt(ej, ek) | base.F64_lt(ej, ek)
t:
	cI = *(*int32)(unsafe.Add(a, uint32(c)))
	if N == 0 {
		cL = cI
		goto ac
	}
	cJ = cI
	goto T
bc:
	bE = *(*float64)(unsafe.Add(a, uint32(aB)))
	if a4&-129 == 67 {
		fO = 0
		fP = *(*int32)(unsafe.Add(a, _consts[0]))
		fQ = *(*int32)(unsafe.Add(a, uint32(fP+base.I32_trunc_sat_f64_u(bE))))
		N = base.B2i32(fQ != fO)
		goto t
	}
	if a4 == 4 {
		N = base.F64_ne(bE, float64(0))
		goto t
	}
	N = base.B2i32(base.I32_trunc_sat_f64_u(bE) != 0)
	goto t
ad:
	bJ = float64(0)
	Z = 0
	goto W
V:
	fW = *(*int32)(unsafe.Add(a, uint32(c)))
	cN = e + fW
	jg = *(*float64)(unsafe.Add(a, uint32(cN)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = jg
	du = int64(*(*uint8)(unsafe.Add(a, uint32(cN)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = du
	ii = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ii
	Fn2110(m, b+3648, b+416, 89304, 1233864)
	a = m.M
	fX = m.ExcPending
	if fX != 0 {
		goto a
	}
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	jh = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	bJ = jh
	Z = ij
	goto W
aH:
	if aC&255 == 0 {
		goto ad
	}
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ih
	aD = b + 432
	a5 = *(*int64)(unsafe.Add(a, uint32(aD)+8))
	if a5 != 1 {
		goto bd
	}
	el = *(*float64)(unsafe.Add(a, uint32(aD)))
	em = float64(0)
	P = base.F64_gt(el, em) | base.F64_lt(el, em)
u:
	if P == 0 {
		goto ad
	}
	goto V
bd:
	bI = *(*float64)(unsafe.Add(a, uint32(aD)))
	if a5&-129 == 67 {
		fT = 0
		fU = *(*int32)(unsafe.Add(a, _consts[0]))
		fV = *(*int32)(unsafe.Add(a, uint32(fU+base.I32_trunc_sat_f64_u(bI))))
		P = base.B2i32(fV != fT)
		goto u
	}
	if a5 == 4 {
		P = base.F64_ne(bI, float64(0))
		goto u
	}
	P = base.B2i32(base.I32_trunc_sat_f64_u(bI) != 0)
	goto u
aI:
	f7 = Fn2003(m, cR, 72)
	a = m.M
	s = f7
	goto aJ
aK:
	gd = Fn2003(m, cW, 7)
	a = m.M
	T = gd
	goto aL
aM:
	cZ = cX
	goto aN
aO:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(c0)
	goto aT
aU:
	Fn2001(m, 42, 72808)
	a = m.M
	gO = m.ExcPending
	if gO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	gB = *(*int32)(unsafe.Add(a, uint32(c)))
	c8 = e + gB
	jl = *(*float64)(unsafe.Add(a, uint32(c8)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = jl
	dJ = int64(*(*uint8)(unsafe.Add(a, uint32(c8)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dJ
	iH = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iH
	Fn2110(m, b+3648, b+80, 106528, 1238544)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	iI = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	jm = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	p = iI
	aa = jm
	goto g
aW:
	if aL&255 == 0 {
		p = 0
		aa = q
		goto g
	}
	iF = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iG
	aM = b + 96
	a7 = *(*int64)(unsafe.Add(a, uint32(aM)+8))
	if a7 != 1 {
		goto be
	}
	eo = *(*float64)(unsafe.Add(a, uint32(aM)))
	ep = float64(0)
	V = base.F64_gt(eo, ep) | base.F64_lt(eo, ep)
v:
	if V == 0 {
		p = a6
		aa = q
		goto g
	}
	goto X
be:
	bK = *(*float64)(unsafe.Add(a, uint32(aM)))
	if a7&-129 == 67 {
		gy = 0
		gz = *(*int32)(unsafe.Add(a, _consts[0]))
		gA = *(*int32)(unsafe.Add(a, uint32(gz+base.I32_trunc_sat_f64_u(bK))))
		V = base.B2i32(gA != gy)
		goto v
	}
	if a7 == 4 {
		V = base.F64_ne(bK, float64(0))
		goto v
	}
	V = base.B2i32(base.I32_trunc_sat_f64_u(bK) != 0)
	goto v
Y:
	gG = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = e + gG
	jn = *(*float64)(unsafe.Add(a, uint32(aO)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = jn
	dK = int64(*(*uint8)(unsafe.Add(a, uint32(aO)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = dK
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iL
	Fn2110(m, b+1264, b+48, 106528, 1239192)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	gI = *(*int32)(unsafe.Add(a, uint32(aO)))
	iM = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+1272))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iP
	Fn380(m, b+3648, gI, b+32, b+16)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	goto h
aX:
	if p == 0 {
		goto h
	}
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iK
	aN = b + 64
	a8 = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	if a8 != 1 {
		goto bf
	}
	es = *(*float64)(unsafe.Add(a, uint32(aN)))
	et = float64(0)
	W = base.F64_gt(es, et) | base.F64_lt(es, et)
w:
	if W == 0 {
		goto h
	}
	goto Y
bf:
	bL = *(*float64)(unsafe.Add(a, uint32(aN)))
	if a8&-129 == 67 {
		gD = 0
		gE = *(*int32)(unsafe.Add(a, _consts[0]))
		gF = *(*int32)(unsafe.Add(a, uint32(gE+base.I32_trunc_sat_f64_u(bL))))
		W = base.B2i32(gF != gD)
		goto w
	}
	if a8 == 4 {
		W = base.F64_ne(bL, float64(0))
		goto w
	}
	W = base.B2i32(base.I32_trunc_sat_f64_u(bL) != 0)
	goto w
aY:
	dL = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dL
	*(*int64)(unsafe.Add(a, uint32(l0))) = dL
	goto aZ
}
func Fn312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var eB, b, eC, eD, e, bI, bJ, Q, p, eE, eF, eG, eH, f, eI, q int32
	var bK, bL, eJ, bM, eK, bN, R, eL, eM, bO, eN, d, eO, bP, eP, bQ int32
	var bR, eQ, eR, eS, bS, eT, bT, bU, eU, eV, eW, r, bV, eX, bW, eY int32
	var eZ, bX, e0, bY, bZ, e1, e2, b0, b1, S, T, e3, e4, e5, s, e6 int32
	var b2, b3, e7, e8, b4, e9, b5, b6, fa, fb, U, fc, fd, fe, t, ff int32
	var b7, fg, b8, l, b9, V, W, fh, fi, fj, u, ca, cb, cc, fk, fl int32
	var cd, g, ce, X, Y, fm, fn, fo, v, cf, cg, ch, fp, fq, ci, w int32
	var cj, Z, aa, fr, fs, ft, x, ck, cl, fu, cm, cn, ab, ac, fv, fw int32
	var fx, y, co, cp, fy, cq, cr, ad, ae, fz, fA, fB, z, cs, ct, fC int32
	var fD, cu, i, af, ag, fE, fF, fG, A, cv, cw, fH, cx, cy, ah, ai int32
	var fI, fJ, fK, B, cz, cA, fL, cB, cC, aj, ak, fM, fN, fO, C, cD int32
	var cE, fP, cF, cG, al, am, fQ, fR, fS, D, cH, cI, fT, fU, fV, cJ int32
	var cK, an, ao, fW, fX, fY, E, cL, cM, fZ, f0, n, cN, ap, aq, f1 int32
	var f2, f3, F, cO, cP, cQ, f4, f5, cR, h, cS, ar, as, f6, f7, f8 int32
	var G, cT, cU, cV, f9, ga, cW, H, cX, at, au, gb, gc, gd, I, ge int32
	var cY, gf, gg, cZ, gh, c0, gi, c1, gj, c2, gk, c3, av, aw, gl, gm int32
	var gn, J, gp, c4, gq, gr, gs, gt, c5, gu, c6, c7, gv, gw, gx, c8 int32
	var ax, ay, gy, gz, gA, K, gB, c9, gC, az, gD, gE, gF, L, gG, aA int32
	var gH, gI, gJ, gK, gL, gM, gN int32
	var c, da, db, gO, gP, dc, gQ, gR, N, dd, de, df, gS, dg, gT, gU int64
	var gV, gW, aB, dh, di, gX, O, gY, gZ, o, g0, g1, aC, g2, g3, aD int64
	var dj, g4, g5, aE, g6, g7, aF, dk, g8, g9, aG, ha, hb, aH, dl, hc int64
	var hd, he, dm, hf, hg, hh, hi, aI, dn, hj, hk, hl, do, hm, hn, ho int64
	var hp, aJ, dp, hq, hr, hs, dq, ht, hu, hv, hw, hx, hy, hz, hA, hB int64
	var hC, dr, hD, hE, hF, aK, ds, hG, hH, hI, dt, hJ, hK, hL, hM, aL int64
	var du, hN, hO, hP, dv, hQ, hR, hS, hT, aM, dw, hU, hV, hW, dx, hX int64
	var hY, hZ, h0, aN, dy, h1, h2, dz, h3, h4, h5, h6, h7, h8, h9, ia int64
	var ib, ic, id, ie, ig, ih, aO, dA, ii, ij, dB, ik, il, im, in, aP int64
	var dC, io, ip, aQ, iq, ir, aR, dD, is, it, aS, iu, iv, aT, dE, iw int64
	var ix, aU, iy, iz, iA, iB, aV, dF, iC, iD, iE, dG, iF, iG, iH, iI int64
	var iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY int64
	var iZ, i0, i1, i2, dH, i3, i4, aW, i5, i6, aX, dI, i7, i8, j, i9 int64
	var ja, aY, dJ, jb, jc, jd, je, jf, jg, jh, ji, jj, dK int64
	var jk, jl, jm, aZ, dL, dM, dN, a0, jn, a1, a2, dO, dP, dQ, dR, a3 float64
	var a4, a5, dS, dT, a6, jo, jp, a7, a8, a9, dU, dV, ba, jq, jr, bb float64
	var bc, dW, dX, dY, bd, js, be, dZ, d0, d1, bf, jt, bg, d2, d3, d4 float64
	var bh, ju, d5, jv, bi, d6, d7, d8, bj, jw, bk, d9, ea, eb, bl, jx float64
	var bm, ec, ed, ee, bn, jy, bo, ef, eg, eh, bp, jz, jA, bq, ei, ej float64
	var ek, br, jB, jC, bs, bt, el, em, bu, jD, jE, bv, bw, bx, en, eo float64
	var by, jF, jG, bz, bA, bB, ep, eq, bC, jH, jI, bD, jJ, jK, bE, er float64
	var es, et, bF, jL, jM, k, eu, ev, ew, bG, jN, jO, P, ex, ey, ez float64
	var eA, bH, jP float64
	eB = m.G0
	b = eB - 3664
	m.G0 = b
	if 33030144 <= uint32(b+1600) {
		goto B
	}
	eC = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(eC-(b+1600)) < 131073 {
		goto B
	}
	Fn474(m, b+1600)
	a = m.M
	eD = m.ExcPending
	if eD != 0 {
		goto a
	}
B:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1568)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = c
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
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	bI = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(bI<<1)+uint32(_consts[5]))))
	Q = bI * 12
	p = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[6])))
	eE = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[7])))
	if uint32(eE) <= uint32(p) {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[6]))) = p + bJ
	eF = *(*int32)(unsafe.Add(a, _consts[8]))
	eG = 37
	*(*uint8)(unsafe.Add(a, uint32(eF+int32(uint32(p)>>4)))) = uint8(eG)
	f = p
ap:
	eI = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(eI+f))) = l1
	q = f + 32
	bK = 0
aq:
	bL = 0
	eJ = *(*int32)(unsafe.Add(a, _consts[0]))
	bM = eJ + q
	*(*uint8)(unsafe.Add(a, uint32(bM+-16))) = uint8(bL)
	da = 0
	*(*int64)(unsafe.Add(a, uint32(bM+-24))) = da
	eK = *(*int32)(unsafe.Add(a, _consts[0]))
	bN = eK + q
	*(*uint8)(unsafe.Add(a, uint32(bN))) = uint8(bL)
	*(*int64)(unsafe.Add(a, uint32(bN+-8))) = da
	R = bK + 2
	if 6 != R {
		q = q + 32
		bK = R
		goto aq
	}
	eL = 0
	eM = *(*int32)(unsafe.Add(a, _consts[0]))
	bO = eM + f + R<<4
	*(*int64)(unsafe.Add(a, uint32(bO)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(bO)+16)) = uint8(eL)
	eN = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(eN+f)+4)) = 7
	d = e + f
	jk = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+88)) = jk
	db = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+96)) = uint8(db)
	if uint32(base.I32_wrap_i64(db)) < 3 {
		goto b
	}
	eO = 0
	bP = *(*int32)(unsafe.Add(a, _consts[13]))
	if bP == eO {
		goto b
	}
	if uint32(f) < uint32(bP) {
		goto ar
	}
	eP = *(*int32)(unsafe.Add(a, _consts[15]))
	bQ = int32(uint32(f) >> 5)
	bR = eP + bQ&134217472 + bQ&224
	gO = *(*int64)(unsafe.Add(a, uint32(bR)))
	gP = *(*int64)(unsafe.Add(a, uint32(bR)+16))
	if gO&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(f)>>4)))%64))&(gP^-1) == 0 {
		goto b
	}
ar:
	eQ = *(*int32)(unsafe.Add(a, _consts[14]))
	eR = 1
	*(*uint8)(unsafe.Add(a, uint32(eQ+int32(uint32(f)>>9)))) = uint8(eR)
b:
	jl = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(d)+104)) = jl
	dc = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+112)) = uint8(dc)
	if uint32(base.I32_wrap_i64(dc)) < 3 {
		goto c
	}
	eS = 0
	bS = *(*int32)(unsafe.Add(a, _consts[13]))
	if bS == eS {
		goto c
	}
	if uint32(f) < uint32(bS) {
		goto as
	}
	eT = *(*int32)(unsafe.Add(a, _consts[15]))
	bT = int32(uint32(f) >> 5)
	bU = eT + bT&134217472 + bT&224
	gQ = *(*int64)(unsafe.Add(a, uint32(bU)))
	gR = *(*int64)(unsafe.Add(a, uint32(bU)+16))
	if gQ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(f)>>4)))%64))&(gR^-1) == 0 {
		goto c
	}
as:
	eU = *(*int32)(unsafe.Add(a, _consts[14]))
	eV = 1
	*(*uint8)(unsafe.Add(a, uint32(eU+int32(uint32(f)>>9)))) = uint8(eV)
c:
	eW = 0
	r = *(*int32)(unsafe.Add(a, _consts[16]))
	bV = Fn1981(m, eW, 6)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, _consts[0]))
	bW = bV + eX
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(bW))) = r + 346
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_u(bV)
	N = 6
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = N
	dd = 4678805705744973824
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = N
	de = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = de
	df = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = N
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gS
	Fn1011(m, b+3648, b+1024, b+1008, b+992)
	a = m.M
	eY = m.ExcPending
	if eY != 0 {
		goto a
	}
	jm = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	dg = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(dg)
	*(*float64)(unsafe.Add(a, uint32(d)+72)) = jm
	if uint32(base.I32_wrap_i64(dg)) < 3 {
		goto d
	}
	eZ = 0
	bX = *(*int32)(unsafe.Add(a, _consts[13]))
	if bX == eZ {
		goto d
	}
	if uint32(f) < uint32(bX) {
		goto at
	}
	e0 = *(*int32)(unsafe.Add(a, _consts[15]))
	bY = int32(uint32(f) >> 5)
	bZ = e0 + bY&134217472 + bY&224
	gT = *(*int64)(unsafe.Add(a, uint32(bZ)))
	gU = *(*int64)(unsafe.Add(a, uint32(bZ)+16))
	if gT&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(f)>>4)))%64))&(gU^-1) == 0 {
		goto d
	}
at:
	e1 = *(*int32)(unsafe.Add(a, _consts[14]))
	e2 = 1
	*(*uint8)(unsafe.Add(a, uint32(e1+int32(uint32(f)>>9)))) = uint8(e2)
d:
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 37
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_u(b0)
	b1 = e + b0
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b1)+16)))
	aZ = *(*float64)(unsafe.Add(a, uint32(b1)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = base.I64_extend_i32_u(S) & 255
	if 1 < uint32((S+-1)&255) {
		goto au
	}
	dL = float64(0)
	if base.F64_gt(aZ, dL)|base.F64_lt(aZ, dL) != 1 {
		goto e
	}
av:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	b3 = e + b2
	jn = *(*float64)(unsafe.Add(a, uint32(b3)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = jn
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(b2)
	di = int64(*(*uint8)(unsafe.Add(a, uint32(b3)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = di
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = gX
	Fn2110(m, b+3648, b+960, 88880, 1239768)
	a = m.M
	e7 = m.ExcPending
	if e7 != 0 {
		goto a
	}
	a1 = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	O = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(O)
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = a1
	if uint32(base.I32_wrap_i64(O)) < 3 {
		o = O
		a2 = a1
		goto C
	}
	e8 = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[13]))
	if b4 == e8 {
		goto D
	}
	if uint32(f) < uint32(b4) {
		goto aw
	}
	e9 = *(*int32)(unsafe.Add(a, _consts[15]))
	b5 = int32(uint32(f) >> 5)
	b6 = e9 + b5&134217472 + b5&224
	gY = *(*int64)(unsafe.Add(a, uint32(b6)))
	gZ = *(*int64)(unsafe.Add(a, uint32(b6)+16))
	if gY&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(f)>>4)))%64))&(gZ^-1) == 0 {
		goto D
	}
aw:
	fa = *(*int32)(unsafe.Add(a, _consts[14]))
	fb = 1
	*(*uint8)(unsafe.Add(a, uint32(fa+int32(uint32(f)>>9)))) = uint8(fb)
D:
	o = O
	a2 = a1
C:
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = o
	if 1 < uint64(o+-1) {
		goto ax
	}
	dO = *(*float64)(unsafe.Add(a, uint32(b)+1584))
	dP = float64(0)
	if base.F64_gt(dO, dP)|base.F64_lt(dO, dP) == 1 {
		goto E
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = 37
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = base.F64_convert_i32_u(l)
	b9 = e + l
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+16)))
	a4 = *(*float64)(unsafe.Add(a, uint32(b9)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = base.I64_extend_i32_u(V) & 255
	if 1 < uint32((V+-1)&255) {
		goto ay
	}
	a5 = float64(0)
	if base.F64_gt(a4, a5)|base.F64_lt(a4, a5) == 1 {
		cb = l
		goto F
	}
	g = l
	aE = 0
	a7 = a5
G:
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = aE
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = base.F64_convert_i32_u(g)
	ce = e + g
	X = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+16)))
	a8 = *(*float64)(unsafe.Add(a, uint32(ce)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = base.I64_extend_i32_u(X) & 255
	if 1 < uint32((X+-1)&255) {
		goto az
	}
	a9 = float64(0)
	if base.F64_gt(a8, a9)|base.F64_lt(a8, a9) == 1 {
		cg = g
		goto H
	}
	w = g
	aG = 0
	bb = a9
I:
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = base.F64_convert_i32_u(w)
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = aG
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = bb
	cj = e + w
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+16)))
	bc = *(*float64)(unsafe.Add(a, uint32(cj)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = bc
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = base.I64_extend_i32_u(Z) & 255
	if 1 < uint32((Z+-1)&255) {
		goto aA
	}
	dW = float64(0)
	if base.F64_gt(bc, dW)|base.F64_lt(bc, dW) == 1 {
		goto J
	}
K:
	dm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = dm
aB:
	hf = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = hg
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = 37
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(cm)
	cn = e + cm
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(cn)+16)))
	be = *(*float64)(unsafe.Add(a, uint32(cn)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = be
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = base.I64_extend_i32_u(ab) & 255
	if 1 < uint32((ab+-1)&255) {
		goto aC
	}
	dZ = float64(0)
	if base.F64_gt(be, dZ)|base.F64_lt(be, dZ) == 1 {
		goto L
	}
M:
	do = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = do
aD:
	hm = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = hn
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = 37
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(cq)
	cr = e + cq
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+16)))
	bg = *(*float64)(unsafe.Add(a, uint32(cr)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = base.I64_extend_i32_u(ad) & 255
	if 1 < uint32((ad+-1)&255) {
		goto aE
	}
	d2 = float64(0)
	if base.F64_gt(bg, d2)|base.F64_lt(bg, d2) == 1 {
		goto N
	}
O:
	dq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dq
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = dq
aF:
	ht = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = hC
	Fn153(m, b+1520, b+768, b+752, b+736, b+720, b+704)
	a = m.M
	fD = m.ExcPending
	if fD != 0 {
		goto a
	}
	dr = 37
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dr
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	d5 = base.F64_convert_i32_u(cu)
	*(*float64)(unsafe.Add(a, uint32(b)+1584)) = d5
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = d5
	i = e + cu
	hD = int64(*(*uint8)(unsafe.Add(a, uint32(i)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = hD
	jv = *(*float64)(unsafe.Add(a, uint32(i)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = jv
	bi = *(*float64)(unsafe.Add(a, uint32(i)+8))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = base.I64_extend_i32_u(af) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = bi
	if 1 < uint32((af+-1)&255) {
		goto aG
	}
	d6 = float64(0)
	if base.F64_gt(bi, d6)|base.F64_lt(bi, d6) == 1 {
		goto P
	}
Q:
	dt = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = dt
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = dt
aH:
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = hK
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = 37
	cx = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = base.F64_convert_i32_u(cx)
	cy = e + cx
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+16)))
	bk = *(*float64)(unsafe.Add(a, uint32(cy)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = base.I64_extend_i32_u(ah) & 255
	if 1 < uint32((ah+-1)&255) {
		goto aI
	}
	d9 = float64(0)
	if base.F64_gt(bk, d9)|base.F64_lt(bk, d9) == 1 {
		goto R
	}
S:
	dv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = dv
aJ:
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = 37
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(cB)
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = hR
	cC = e + cB
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(cC)+16)))
	bm = *(*float64)(unsafe.Add(a, uint32(cC)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = base.I64_extend_i32_u(aj) & 255
	if 1 < uint32((aj+-1)&255) {
		goto aK
	}
	ec = float64(0)
	if base.F64_gt(bm, ec)|base.F64_lt(bm, ec) == 1 {
		goto T
	}
U:
	dx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = dx
aL:
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = 37
	cF = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = base.F64_convert_i32_u(cF)
	hX = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1392)) = hY
	cG = e + cF
	al = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+16)))
	bo = *(*float64)(unsafe.Add(a, uint32(cG)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = base.I64_extend_i32_u(al) & 255
	if 1 < uint32((al+-1)&255) {
		goto aM
	}
	ef = float64(0)
	if base.F64_gt(bo, ef)|base.F64_lt(bo, ef) == 1 {
		goto V
	}
W:
	dz = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = dz
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = dz
aN:
	fU = *(*int32)(unsafe.Add(a, uint32(i)))
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+1512))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ie
	Fn225(m, b+1344, fU, b+560, b+544, b+528, b+512, b+496, b+480)
	a = m.M
	fV = m.ExcPending
	if fV != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = 37
	cJ = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = base.F64_convert_i32_u(cJ)
	cK = e + cJ
	an = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+16)))
	bq = *(*float64)(unsafe.Add(a, uint32(cK)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = base.I64_extend_i32_u(an) & 255
	if 1 < uint32((an+-1)&255) {
		goto aO
	}
	ei = float64(0)
	if base.F64_gt(bq, ei)|base.F64_lt(bq, ei) == 1 {
		goto X
	}
Y:
	dB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = dB
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = dB
aP:
	ik = *(*int64)(unsafe.Add(a, uint32(b)+1304))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+1296))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = il
	Fn295(m, b+1280, b, b+432)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 37
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = base.F64_convert_i32_u(n)
	cN = e + n
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+16)))
	bs = *(*float64)(unsafe.Add(a, uint32(cN)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = bs
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = base.I64_extend_i32_u(ap) & 255
	if 1 < uint32((ap+-1)&255) {
		goto aQ
	}
	bt = float64(0)
	if base.F64_gt(bs, bt)|base.F64_lt(bs, bt) == 1 {
		cP = n
		goto Z
	}
	h = n
	aQ = 0
	bv = bt
aa:
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = aQ
	*(*float64)(unsafe.Add(a, uint32(b)+1248)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = base.F64_convert_i32_u(h)
	cS = e + h
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(cS)+16)))
	bw = *(*float64)(unsafe.Add(a, uint32(cS)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = bw
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = base.I64_extend_i32_u(ar) & 255
	if 1 < uint32((ar+-1)&255) {
		goto aR
	}
	bx = float64(0)
	if base.F64_gt(bw, bx)|base.F64_lt(bw, bx) == 1 {
		cU = h
		goto ab
	}
	H = h
	aS = 0
	bz = bx
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = aS
	*(*float64)(unsafe.Add(a, uint32(b)+1216)) = bz
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = base.F64_convert_i32_u(H)
	cX = e + H
	at = int32(*(*uint8)(unsafe.Add(a, uint32(cX)+16)))
	bA = *(*float64)(unsafe.Add(a, uint32(cX)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = base.I64_extend_i32_u(at) & 255
	if 1 < uint32((at+-1)&255) {
		goto aS
	}
	bB = float64(0)
	if base.F64_gt(bA, bB)|base.F64_lt(bA, bB) == 1 {
		goto ad
	}
	aU = 0
	bD = bB
ae:
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = aU
	*(*float64)(unsafe.Add(a, uint32(b)+1184)) = bD
	iy = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = iy
	jJ = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = jJ
	gg = 0
	cZ = Fn1981(m, gg, 6)
	a = m.M
	gh = *(*int32)(unsafe.Add(a, _consts[0]))
	c0 = cZ + gh
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(c0))) = r + 348
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1152)) = base.F64_convert_i32_u(cZ)
	gi = 0
	c1 = Fn1981(m, gi, 6)
	a = m.M
	gj = *(*int32)(unsafe.Add(a, _consts[0]))
	c2 = c1 + gj
	*(*int32)(unsafe.Add(a, uint32(c2)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(c2))) = r + 351
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(c1)
	iz = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = iz
	jK = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+1120)) = jK
	gk = *(*int32)(unsafe.Add(a, uint32(d)))
	c3 = e + gk
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+16)))
	bE = *(*float64)(unsafe.Add(a, uint32(c3)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = base.I64_extend_i32_u(av) & 255
	if 1 < uint32((av+-1)&255) {
		goto aT
	}
	er = float64(0)
	if base.F64_gt(bE, er)|base.F64_lt(bE, er) == 1 {
		goto af
	}
ag:
	dG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = dG
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = dG
aU:
	gr = *(*int32)(unsafe.Add(a, uint32(i)))
	iF = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+1528))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+1352))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+1288))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+1256))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+1248))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+1224))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+1216))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+1184))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+1192))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+1152))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = iX
	iY = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+1128))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+1120))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i2
	Fn45(m, b+1312, gr, b+288, b+272, b+256, b+240, b+224, b+208, b+192, b+176, b+160, b+144, b+128, b+112)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto a
	}
	jM = *(*float64)(unsafe.Add(a, uint32(b)+1312))
	*(*float64)(unsafe.Add(a, uint32(d)+56)) = jM
	dH = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*uint8)(unsafe.Add(a, uint32(d)+64)) = uint8(dH)
	if uint32(base.I32_wrap_i64(dH)) < 3 {
		goto g
	}
	gt = 0
	c5 = *(*int32)(unsafe.Add(a, _consts[13]))
	if c5 == gt {
		goto g
	}
	if uint32(f) < uint32(c5) {
		goto aV
	}
	gu = *(*int32)(unsafe.Add(a, _consts[15]))
	c6 = int32(uint32(f) >> 5)
	c7 = gu + c6&134217472 + c6&224
	i3 = *(*int64)(unsafe.Add(a, uint32(c7)))
	i4 = *(*int64)(unsafe.Add(a, uint32(c7)+16))
	if i3&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(f)>>4)))%64))&(i4^-1) == 0 {
		goto g
	}
aV:
	gv = *(*int32)(unsafe.Add(a, _consts[14]))
	gw = 1
	*(*uint8)(unsafe.Add(a, uint32(gv+int32(uint32(f)>>9)))) = uint8(gw)
g:
	gx = *(*int32)(unsafe.Add(a, uint32(d)))
	c8 = e + gx
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+16)))
	k = *(*float64)(unsafe.Add(a, uint32(c8)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+3648)) = k
	aW = base.I64_extend_i32_u(ax) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+3656)) = aW
	if 1 < uint32((ax+-1)&255) {
		goto aW
	}
	eu = float64(0)
	if base.F64_gt(k, eu)|base.F64_lt(k, eu) == 1 {
		goto ah
	}
	j = aW
	P = k
h:
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = j
	if 1 < uint64(j+-1) {
		goto aX
	}
	ex = *(*float64)(unsafe.Add(a, uint32(b)+1568))
	ey = float64(0)
	if base.F64_gt(ex, ey)|base.F64_lt(ex, ey) == 1 {
		goto ai
	}
i:
	gK = *(*int32)(unsafe.Add(a, uint32(d)))
	gL = *(*int32)(unsafe.Add(a, uint32(e+gK)))
	jg = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b))) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = jh
	Fn307(m, b+3648, gL, b)
	a = m.M
	gM = m.ExcPending
	if gM != 0 {
		goto a
	}
	gN = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if gN == 0 {
		goto aY
	}
	ji = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = jj
aZ:
	m.G0 = b + 3664
	return
a:
	return
ao:
	eH = Fn2003(m, bJ, 37)
	a = m.M
	f = eH
	goto ap
e:
	e6 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(e6)
	dh = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = dh
	o = dh
	a2 = float64(0)
	goto C
au:
	if S&255 == 0 {
		goto e
	}
	gV = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = gW
	T = b + 976
	aB = *(*int64)(unsafe.Add(a, uint32(T)+8))
	if aB != 1 {
		goto a0
	}
	dM = *(*float64)(unsafe.Add(a, uint32(T)))
	dN = float64(0)
	s = base.F64_gt(dM, dN) | base.F64_lt(dM, dN)
j:
	if s != 0 {
		goto av
	}
	goto e
a0:
	a0 = *(*float64)(unsafe.Add(a, uint32(T)))
	if aB&-129 == 67 {
		e3 = 0
		e4 = *(*int32)(unsafe.Add(a, _consts[0]))
		e5 = *(*int32)(unsafe.Add(a, uint32(e4+base.I32_trunc_sat_f64_u(a0))))
		s = base.B2i32(e5 != e3)
		goto j
	}
	if aB == 4 {
		s = base.F64_ne(a0, float64(0))
		goto j
	}
	s = base.B2i32(base.I32_trunc_sat_f64_u(a0) != 0)
	goto j
E:
	ff = 0
	b7 = Fn1981(m, ff, 6)
	a = m.M
	fg = *(*int32)(unsafe.Add(a, _consts[0]))
	b8 = b7 + fg
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b8))) = r + 347
	*(*int64)(unsafe.Add(a, uint32(b)+1544)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+1536)) = base.F64_convert_i32_u(b7)
	goto f
ax:
	if o == 0 {
		goto f
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+1592))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+1584))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = g1
	U = b + 944
	aC = *(*int64)(unsafe.Add(a, uint32(U)+8))
	if aC != 1 {
		goto a1
	}
	dQ = *(*float64)(unsafe.Add(a, uint32(U)))
	dR = float64(0)
	t = base.F64_gt(dQ, dR) | base.F64_lt(dQ, dR)
k:
	if t == 0 {
		goto f
	}
	goto E
a1:
	a3 = *(*float64)(unsafe.Add(a, uint32(U)))
	if aC&-129 == 67 {
		fc = 0
		fd = *(*int32)(unsafe.Add(a, _consts[0]))
		fe = *(*int32)(unsafe.Add(a, uint32(fd+base.I32_trunc_sat_f64_u(a3))))
		t = base.B2i32(fe != fc)
		goto k
	}
	if aC == 4 {
		t = base.F64_ne(a3, float64(0))
		goto k
	}
	t = base.B2i32(base.I32_trunc_sat_f64_u(a3) != 0)
	goto k
aj:
	g = cd
	aE = 0
	a7 = float64(0)
	goto G
F:
	cc = e + cb
	jo = *(*float64)(unsafe.Add(a, uint32(cc)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = jo
	dj = int64(*(*uint8)(unsafe.Add(a, uint32(cc)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dj
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = dj
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = g4
	Fn2110(m, b+3648, b+912, 100680, 1239984)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	jp = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	fl = *(*int32)(unsafe.Add(a, uint32(d)))
	g = fl
	aE = g5
	a7 = jp
	goto G
ay:
	if V&255 == 0 {
		cd = l
		goto aj
	}
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = g3
	W = b + 928
	aD = *(*int64)(unsafe.Add(a, uint32(W)+8))
	if aD != 1 {
		goto a2
	}
	dS = *(*float64)(unsafe.Add(a, uint32(W)))
	dT = float64(0)
	u = base.F64_gt(dS, dT) | base.F64_lt(dS, dT)
l:
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	if u == 0 {
		cd = ca
		goto aj
	}
	cb = ca
	goto F
a2:
	a6 = *(*float64)(unsafe.Add(a, uint32(W)))
	if aD&-129 == 67 {
		fh = 0
		fi = *(*int32)(unsafe.Add(a, _consts[0]))
		fj = *(*int32)(unsafe.Add(a, uint32(fi+base.I32_trunc_sat_f64_u(a6))))
		u = base.B2i32(fj != fh)
		goto l
	}
	if aD == 4 {
		u = base.F64_ne(a6, float64(0))
		goto l
	}
	u = base.B2i32(base.I32_trunc_sat_f64_u(a6) != 0)
	goto l
ak:
	w = ci
	aG = 0
	bb = float64(0)
	goto I
H:
	ch = e + cg
	dk = int64(*(*uint8)(unsafe.Add(a, uint32(ch)+16)))
	jq = *(*float64)(unsafe.Add(a, uint32(ch)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = jq
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = dk
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = g8
	Fn2110(m, b+1472, b+880, 100704, 1240056)
	a = m.M
	fp = m.ExcPending
	if fp != 0 {
		goto a
	}
	fq = *(*int32)(unsafe.Add(a, uint32(d)))
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	jr = *(*float64)(unsafe.Add(a, uint32(b)+1472))
	w = fq
	aG = g9
	bb = jr
	goto I
az:
	if X&255 == 0 {
		ci = g
		goto ak
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = g7
	Y = b + 896
	aF = *(*int64)(unsafe.Add(a, uint32(Y)+8))
	if aF != 1 {
		goto a3
	}
	dU = *(*float64)(unsafe.Add(a, uint32(Y)))
	dV = float64(0)
	v = base.F64_gt(dU, dV) | base.F64_lt(dU, dV)
m:
	cf = *(*int32)(unsafe.Add(a, uint32(d)))
	if v == 0 {
		ci = cf
		goto ak
	}
	cg = cf
	goto H
a3:
	ba = *(*float64)(unsafe.Add(a, uint32(Y)))
	if aF&-129 == 67 {
		fm = 0
		fn = *(*int32)(unsafe.Add(a, _consts[0]))
		fo = *(*int32)(unsafe.Add(a, uint32(fn+base.I32_trunc_sat_f64_u(ba))))
		v = base.B2i32(fo != fm)
		goto m
	}
	if aF == 4 {
		v = base.F64_ne(ba, float64(0))
		goto m
	}
	v = base.B2i32(base.I32_trunc_sat_f64_u(ba) != 0)
	goto m
J:
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1456)) = base.F64_convert_i32_u(ck)
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = 37
	cl = e + ck
	js = *(*float64)(unsafe.Add(a, uint32(cl)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = js
	dl = int64(*(*uint8)(unsafe.Add(a, uint32(cl)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = dl
	hc = *(*int64)(unsafe.Add(a, uint32(b)+1440))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hc
	Fn2110(m, b+1424, b+848, 100472, 1240128)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	hd = *(*int64)(unsafe.Add(a, uint32(b)+1432))
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = he
	goto aB
aA:
	if Z&255 == 0 {
		goto K
	}
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hb
	aa = b + 864
	aH = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	if aH != 1 {
		goto a4
	}
	dX = *(*float64)(unsafe.Add(a, uint32(aa)))
	dY = float64(0)
	x = base.F64_gt(dX, dY) | base.F64_lt(dX, dY)
n:
	if x == 0 {
		goto K
	}
	goto J
a4:
	bd = *(*float64)(unsafe.Add(a, uint32(aa)))
	if aH&-129 == 67 {
		fr = 0
		fs = *(*int32)(unsafe.Add(a, _consts[0]))
		ft = *(*int32)(unsafe.Add(a, uint32(fs+base.I32_trunc_sat_f64_u(bd))))
		x = base.B2i32(ft != fr)
		goto n
	}
	if aH == 4 {
		x = base.F64_ne(bd, float64(0))
		goto n
	}
	x = base.B2i32(base.I32_trunc_sat_f64_u(bd) != 0)
	goto n
L:
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1408)) = base.F64_convert_i32_u(co)
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = 37
	cp = e + co
	jt = *(*float64)(unsafe.Add(a, uint32(cp)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = jt
	dn = int64(*(*uint8)(unsafe.Add(a, uint32(cp)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = dn
	hj = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = hj
	Fn2110(m, b+1376, b+816, 88432, 1240200)
	a = m.M
	fy = m.ExcPending
	if fy != 0 {
		goto a
	}
	hk = *(*int64)(unsafe.Add(a, uint32(b)+1384))
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+1424)) = hl
	goto aD
aC:
	if ab&255 == 0 {
		goto M
	}
	hh = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hi
	ac = b + 832
	aI = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	if aI != 1 {
		goto a5
	}
	d0 = *(*float64)(unsafe.Add(a, uint32(ac)))
	d1 = float64(0)
	y = base.F64_gt(d0, d1) | base.F64_lt(d0, d1)
o:
	if y == 0 {
		goto M
	}
	goto L
a5:
	bf = *(*float64)(unsafe.Add(a, uint32(ac)))
	if aI&-129 == 67 {
		fv = 0
		fw = *(*int32)(unsafe.Add(a, _consts[0]))
		fx = *(*int32)(unsafe.Add(a, uint32(fw+base.I32_trunc_sat_f64_u(bf))))
		y = base.B2i32(fx != fv)
		goto o
	}
	if aI == 4 {
		y = base.F64_ne(bf, float64(0))
		goto o
	}
	y = base.B2i32(base.I32_trunc_sat_f64_u(bf) != 0)
	goto o
N:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 37
	cs = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = base.F64_convert_i32_u(cs)
	ct = e + cs
	dp = int64(*(*uint8)(unsafe.Add(a, uint32(ct)+16)))
	ju = *(*float64)(unsafe.Add(a, uint32(ct)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = ju
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = dp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+1344))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hq
	Fn2110(m, b+1328, b+784, 100504, 1240272)
	a = m.M
	fC = m.ExcPending
	if fC != 0 {
		goto a
	}
	hr = *(*int64)(unsafe.Add(a, uint32(b)+1336))
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = hs
	goto aF
aE:
	if ad&255 == 0 {
		goto O
	}
	ho = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hp
	ae = b + 800
	aJ = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	if aJ != 1 {
		goto a6
	}
	d3 = *(*float64)(unsafe.Add(a, uint32(ae)))
	d4 = float64(0)
	z = base.F64_gt(d3, d4) | base.F64_lt(d3, d4)
p:
	if z == 0 {
		goto O
	}
	goto N
a6:
	bh = *(*float64)(unsafe.Add(a, uint32(ae)))
	if aJ&-129 == 67 {
		fz = 0
		fA = *(*int32)(unsafe.Add(a, _consts[0]))
		fB = *(*int32)(unsafe.Add(a, uint32(fA+base.I32_trunc_sat_f64_u(bh))))
		z = base.B2i32(fB != fz)
		goto p
	}
	if aJ == 4 {
		z = base.F64_ne(bh, float64(0))
		goto p
	}
	z = base.B2i32(base.I32_trunc_sat_f64_u(bh) != 0)
	goto p
P:
	cv = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1488)) = base.F64_convert_i32_u(cv)
	cw = e + cv
	ds = int64(*(*uint8)(unsafe.Add(a, uint32(cw)+16)))
	jw = *(*float64)(unsafe.Add(a, uint32(cw)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1472)) = jw
	*(*int64)(unsafe.Add(a, uint32(b)+1480)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ds
	hG = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hG
	Fn2110(m, b+1456, b+672, 76968, 1240344)
	a = m.M
	fH = m.ExcPending
	if fH != 0 {
		goto a
	}
	hH = *(*int64)(unsafe.Add(a, uint32(b)+1464))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+1456))
	*(*int64)(unsafe.Add(a, uint32(b)+1504)) = hI
	goto aH
aG:
	if af&255 == 0 {
		goto Q
	}
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = hF
	ag = b + 688
	aK = *(*int64)(unsafe.Add(a, uint32(ag)+8))
	if aK != 1 {
		goto a7
	}
	d7 = *(*float64)(unsafe.Add(a, uint32(ag)))
	d8 = float64(0)
	A = base.F64_gt(d7, d8) | base.F64_lt(d7, d8)
q:
	if A == 0 {
		goto Q
	}
	goto P
a7:
	bj = *(*float64)(unsafe.Add(a, uint32(ag)))
	if aK&-129 == 67 {
		fE = 0
		fF = *(*int32)(unsafe.Add(a, _consts[0]))
		fG = *(*int32)(unsafe.Add(a, uint32(fF+base.I32_trunc_sat_f64_u(bj))))
		A = base.B2i32(fG != fE)
		goto q
	}
	if aK == 4 {
		A = base.F64_ne(bj, float64(0))
		goto q
	}
	A = base.B2i32(base.I32_trunc_sat_f64_u(bj) != 0)
	goto q
R:
	cz = *(*int32)(unsafe.Add(a, uint32(d)))
	cA = e + cz
	du = int64(*(*uint8)(unsafe.Add(a, uint32(cA)+16)))
	jx = *(*float64)(unsafe.Add(a, uint32(cA)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = jx
	*(*float64)(unsafe.Add(a, uint32(b)+1440)) = base.F64_convert_i32_u(cz)
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = du
	hN = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = hN
	Fn2110(m, b+1408, b+640, 100704, 1240416)
	a = m.M
	fL = m.ExcPending
	if fL != 0 {
		goto a
	}
	hO = *(*int64)(unsafe.Add(a, uint32(b)+1416))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+1408))
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = hP
	goto aJ
aI:
	if ah&255 == 0 {
		goto S
	}
	hL = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = hM
	ai = b + 656
	aL = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	if aL != 1 {
		goto a8
	}
	ea = *(*float64)(unsafe.Add(a, uint32(ai)))
	eb = float64(0)
	B = base.F64_gt(ea, eb) | base.F64_lt(ea, eb)
r:
	if B == 0 {
		goto S
	}
	goto R
a8:
	bl = *(*float64)(unsafe.Add(a, uint32(ai)))
	if aL&-129 == 67 {
		fI = 0
		fJ = *(*int32)(unsafe.Add(a, _consts[0]))
		fK = *(*int32)(unsafe.Add(a, uint32(fJ+base.I32_trunc_sat_f64_u(bl))))
		B = base.B2i32(fK != fI)
		goto r
	}
	if aL == 4 {
		B = base.F64_ne(bl, float64(0))
		goto r
	}
	B = base.B2i32(base.I32_trunc_sat_f64_u(bl) != 0)
	goto r
T:
	cD = *(*int32)(unsafe.Add(a, uint32(d)))
	cE = e + cD
	dw = int64(*(*uint8)(unsafe.Add(a, uint32(cE)+16)))
	jy = *(*float64)(unsafe.Add(a, uint32(cE)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1376)) = jy
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(cD)
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = dw
	hU = *(*int64)(unsafe.Add(a, uint32(b)+1376))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = hU
	Fn2110(m, b+1360, b+608, 106064, 1240488)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	hV = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+1360))
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = hW
	goto aL
aK:
	if aj&255 == 0 {
		goto U
	}
	hS = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = hT
	ak = b + 624
	aM = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	if aM != 1 {
		goto a9
	}
	ed = *(*float64)(unsafe.Add(a, uint32(ak)))
	ee = float64(0)
	C = base.F64_gt(ed, ee) | base.F64_lt(ed, ee)
s:
	if C == 0 {
		goto U
	}
	goto T
a9:
	bn = *(*float64)(unsafe.Add(a, uint32(ak)))
	if aM&-129 == 67 {
		fM = 0
		fN = *(*int32)(unsafe.Add(a, _consts[0]))
		fO = *(*int32)(unsafe.Add(a, uint32(fN+base.I32_trunc_sat_f64_u(bn))))
		C = base.B2i32(fO != fM)
		goto s
	}
	if aM == 4 {
		C = base.F64_ne(bn, float64(0))
		goto s
	}
	C = base.B2i32(base.I32_trunc_sat_f64_u(bn) != 0)
	goto s
V:
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = 37
	cH = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1344)) = base.F64_convert_i32_u(cH)
	cI = e + cH
	dy = int64(*(*uint8)(unsafe.Add(a, uint32(cI)+16)))
	jz = *(*float64)(unsafe.Add(a, uint32(cI)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1328)) = jz
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = dy
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = dy
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+1328))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = h1
	Fn2110(m, b+3648, b+576, 106080, 1240560)
	a = m.M
	fT = m.ExcPending
	if fT != 0 {
		goto a
	}
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = h2
	jA = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	*(*float64)(unsafe.Add(a, uint32(b)+1360)) = jA
	goto aN
aM:
	if al&255 == 0 {
		goto W
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = h0
	am = b + 592
	aN = *(*int64)(unsafe.Add(a, uint32(am)+8))
	if aN != 1 {
		goto ba
	}
	eg = *(*float64)(unsafe.Add(a, uint32(am)))
	eh = float64(0)
	D = base.F64_gt(eg, eh) | base.F64_lt(eg, eh)
t:
	if D == 0 {
		goto W
	}
	goto V
ba:
	bp = *(*float64)(unsafe.Add(a, uint32(am)))
	if aN&-129 == 67 {
		fQ = 0
		fR = *(*int32)(unsafe.Add(a, _consts[0]))
		fS = *(*int32)(unsafe.Add(a, uint32(fR+base.I32_trunc_sat_f64_u(bp))))
		D = base.B2i32(fS != fQ)
		goto t
	}
	if aN == 4 {
		D = base.F64_ne(bp, float64(0))
		goto t
	}
	D = base.B2i32(base.I32_trunc_sat_f64_u(bp) != 0)
	goto t
X:
	cL = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*float64)(unsafe.Add(a, uint32(b)+1280)) = base.F64_convert_i32_u(cL)
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 37
	cM = e + cL
	jB = *(*float64)(unsafe.Add(a, uint32(cM)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1264)) = jB
	dA = int64(*(*uint8)(unsafe.Add(a, uint32(cM)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = dA
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = dA
	ii = *(*int64)(unsafe.Add(a, uint32(b)+1264))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = ii
	Fn2110(m, b+3648, b+448, 106176, 1240632)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = ij
	jC = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	*(*float64)(unsafe.Add(a, uint32(b)+1296)) = jC
	goto aP
aO:
	if an&255 == 0 {
		goto Y
	}
	ig = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = ih
	ao = b + 464
	aO = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	if aO != 1 {
		goto bb
	}
	ej = *(*float64)(unsafe.Add(a, uint32(ao)))
	ek = float64(0)
	E = base.F64_gt(ej, ek) | base.F64_lt(ej, ek)
u:
	if E == 0 {
		goto Y
	}
	goto X
bb:
	br = *(*float64)(unsafe.Add(a, uint32(ao)))
	if aO&-129 == 67 {
		fW = 0
		fX = *(*int32)(unsafe.Add(a, _consts[0]))
		fY = *(*int32)(unsafe.Add(a, uint32(fX+base.I32_trunc_sat_f64_u(br))))
		E = base.B2i32(fY != fW)
		goto u
	}
	if aO == 4 {
		E = base.F64_ne(br, float64(0))
		goto u
	}
	E = base.B2i32(base.I32_trunc_sat_f64_u(br) != 0)
	goto u
al:
	h = cR
	aQ = 0
	bv = float64(0)
	goto aa
Z:
	cQ = e + cP
	jD = *(*float64)(unsafe.Add(a, uint32(cQ)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1232)) = jD
	dC = int64(*(*uint8)(unsafe.Add(a, uint32(cQ)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = dC
	io = *(*int64)(unsafe.Add(a, uint32(b)+1232))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = io
	Fn2110(m, b+3648, b+400, 89776, 1240704)
	a = m.M
	f4 = m.ExcPending
	if f4 != 0 {
		goto a
	}
	ip = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	jE = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	f5 = *(*int32)(unsafe.Add(a, uint32(d)))
	h = f5
	aQ = ip
	bv = jE
	goto aa
aQ:
	if ap&255 == 0 {
		cR = n
		goto al
	}
	im = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = in
	aq = b + 416
	aP = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	if aP != 1 {
		goto bc
	}
	el = *(*float64)(unsafe.Add(a, uint32(aq)))
	em = float64(0)
	F = base.F64_gt(el, em) | base.F64_lt(el, em)
v:
	cO = *(*int32)(unsafe.Add(a, uint32(d)))
	if F == 0 {
		cR = cO
		goto al
	}
	cP = cO
	goto Z
bc:
	bu = *(*float64)(unsafe.Add(a, uint32(aq)))
	if aP&-129 == 67 {
		f1 = 0
		f2 = *(*int32)(unsafe.Add(a, _consts[0]))
		f3 = *(*int32)(unsafe.Add(a, uint32(f2+base.I32_trunc_sat_f64_u(bu))))
		F = base.B2i32(f3 != f1)
		goto v
	}
	if aP == 4 {
		F = base.F64_ne(bu, float64(0))
		goto v
	}
	F = base.B2i32(base.I32_trunc_sat_f64_u(bu) != 0)
	goto v
am:
	H = cW
	aS = 0
	bz = float64(0)
	goto ac
ab:
	cV = e + cU
	jF = *(*float64)(unsafe.Add(a, uint32(cV)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1200)) = jF
	dD = int64(*(*uint8)(unsafe.Add(a, uint32(cV)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = dD
	is = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = is
	Fn2110(m, b+3648, b+368, 89328, 1240776)
	a = m.M
	f9 = m.ExcPending
	if f9 != 0 {
		goto a
	}
	it = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	jG = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	ga = *(*int32)(unsafe.Add(a, uint32(d)))
	H = ga
	aS = it
	bz = jG
	goto ac
aR:
	if ar&255 == 0 {
		cW = h
		goto am
	}
	iq = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = ir
	as = b + 384
	aR = *(*int64)(unsafe.Add(a, uint32(as)+8))
	if aR != 1 {
		goto bd
	}
	en = *(*float64)(unsafe.Add(a, uint32(as)))
	eo = float64(0)
	G = base.F64_gt(en, eo) | base.F64_lt(en, eo)
w:
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	if G == 0 {
		cW = cT
		goto am
	}
	cU = cT
	goto ab
bd:
	by = *(*float64)(unsafe.Add(a, uint32(as)))
	if aR&-129 == 67 {
		f6 = 0
		f7 = *(*int32)(unsafe.Add(a, _consts[0]))
		f8 = *(*int32)(unsafe.Add(a, uint32(f7+base.I32_trunc_sat_f64_u(by))))
		G = base.B2i32(f8 != f6)
		goto w
	}
	if aR == 4 {
		G = base.F64_ne(by, float64(0))
		goto w
	}
	G = base.B2i32(base.I32_trunc_sat_f64_u(by) != 0)
	goto w
an:
	aU = 0
	bD = float64(0)
	goto ae
ad:
	ge = *(*int32)(unsafe.Add(a, uint32(d)))
	cY = e + ge
	jH = *(*float64)(unsafe.Add(a, uint32(cY)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = jH
	dE = int64(*(*uint8)(unsafe.Add(a, uint32(cY)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = dE
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = dE
	iw = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iw
	Fn2110(m, b+1152, b+336, 89304, 1240848)
	a = m.M
	gf = m.ExcPending
	if gf != 0 {
		goto a
	}
	ix = *(*int64)(unsafe.Add(a, uint32(b)+1160))
	jI = *(*float64)(unsafe.Add(a, uint32(b)+1152))
	aU = ix
	bD = jI
	goto ae
aS:
	if at&255 == 0 {
		goto an
	}
	iu = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = iv
	au = b + 352
	aT = *(*int64)(unsafe.Add(a, uint32(au)+8))
	if aT != 1 {
		goto be
	}
	ep = *(*float64)(unsafe.Add(a, uint32(au)))
	eq = float64(0)
	I = base.F64_gt(ep, eq) | base.F64_lt(ep, eq)
x:
	if I == 0 {
		goto an
	}
	goto ad
be:
	bC = *(*float64)(unsafe.Add(a, uint32(au)))
	if aT&-129 == 67 {
		gb = 0
		gc = *(*int32)(unsafe.Add(a, _consts[0]))
		gd = *(*int32)(unsafe.Add(a, uint32(gc+base.I32_trunc_sat_f64_u(bC))))
		I = base.B2i32(gd != gb)
		goto x
	}
	if aT == 4 {
		I = base.F64_ne(bC, float64(0))
		goto x
	}
	I = base.B2i32(base.I32_trunc_sat_f64_u(bC) != 0)
	goto x
af:
	gp = *(*int32)(unsafe.Add(a, uint32(d)))
	c4 = e + gp
	jL = *(*float64)(unsafe.Add(a, uint32(c4)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = jL
	dF = int64(*(*uint8)(unsafe.Add(a, uint32(c4)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = dF
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = dF
	iC = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = iC
	Fn2110(m, b+1072, b+304, 100000, 1241208)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto a
	}
	iD = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = iD
	iE = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = iE
	goto aU
aT:
	if av&255 == 0 {
		goto ag
	}
	iA = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = iB
	aw = b + 320
	aV = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	if aV != 1 {
		goto bf
	}
	es = *(*float64)(unsafe.Add(a, uint32(aw)))
	et = float64(0)
	J = base.F64_gt(es, et) | base.F64_lt(es, et)
y:
	if J == 0 {
		goto ag
	}
	goto af
bf:
	bF = *(*float64)(unsafe.Add(a, uint32(aw)))
	if aV&-129 == 67 {
		gl = 0
		gm = *(*int32)(unsafe.Add(a, _consts[0]))
		gn = *(*int32)(unsafe.Add(a, uint32(gm+base.I32_trunc_sat_f64_u(bF))))
		J = base.B2i32(gn != gl)
		goto y
	}
	if aV == 4 {
		J = base.F64_ne(bF, float64(0))
		goto y
	}
	J = base.B2i32(base.I32_trunc_sat_f64_u(bF) != 0)
	goto y
ah:
	gB = *(*int32)(unsafe.Add(a, uint32(d)))
	c9 = e + gB
	jN = *(*float64)(unsafe.Add(a, uint32(c9)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1552)) = jN
	dI = int64(*(*uint8)(unsafe.Add(a, uint32(c9)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1560)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dI
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i7
	Fn2110(m, b+3648, b+80, 106528, 1241280)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto a
	}
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	jO = *(*float64)(unsafe.Add(a, uint32(b)+3648))
	j = i8
	P = jO
	goto h
aW:
	if ax&255 == 0 {
		j = 0
		P = k
		goto h
	}
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3656))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+3648))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i6
	ay = b + 96
	aX = *(*int64)(unsafe.Add(a, uint32(ay)+8))
	if aX != 1 {
		goto bg
	}
	ev = *(*float64)(unsafe.Add(a, uint32(ay)))
	ew = float64(0)
	K = base.F64_gt(ev, ew) | base.F64_lt(ev, ew)
z:
	if K == 0 {
		j = aW
		P = k
		goto h
	}
	goto ah
bg:
	bG = *(*float64)(unsafe.Add(a, uint32(ay)))
	if aX&-129 == 67 {
		gy = 0
		gz = *(*int32)(unsafe.Add(a, _consts[0]))
		gA = *(*int32)(unsafe.Add(a, uint32(gz+base.I32_trunc_sat_f64_u(bG))))
		K = base.B2i32(gA != gy)
		goto z
	}
	if aX == 4 {
		K = base.F64_ne(bG, float64(0))
		goto z
	}
	K = base.B2i32(base.I32_trunc_sat_f64_u(bG) != 0)
	goto z
ai:
	gG = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = e + gG
	jP = *(*float64)(unsafe.Add(a, uint32(aA)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = jP
	dJ = int64(*(*uint8)(unsafe.Add(a, uint32(aA)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = dJ
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dJ
	jb = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jb
	Fn2110(m, b+1488, b+48, 106528, 1241352)
	a = m.M
	gH = m.ExcPending
	if gH != 0 {
		goto a
	}
	gI = *(*int32)(unsafe.Add(a, uint32(aA)))
	jc = *(*int64)(unsafe.Add(a, uint32(b)+1312))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+1320))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(b)+1488))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = je
	jf = *(*int64)(unsafe.Add(a, uint32(b)+1496))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jf
	Fn380(m, b+3648, gI, b+32, b+16)
	a = m.M
	gJ = m.ExcPending
	if gJ != 0 {
		goto a
	}
	goto i
aX:
	if j == 0 {
		goto i
	}
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+1576))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i9
	ja = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ja
	az = b + 64
	aY = *(*int64)(unsafe.Add(a, uint32(az)+8))
	if aY != 1 {
		goto bh
	}
	ez = *(*float64)(unsafe.Add(a, uint32(az)))
	eA = float64(0)
	L = base.F64_gt(ez, eA) | base.F64_lt(ez, eA)
A:
	if L == 0 {
		goto i
	}
	goto ai
bh:
	bH = *(*float64)(unsafe.Add(a, uint32(az)))
	if aY&-129 == 67 {
		gD = 0
		gE = *(*int32)(unsafe.Add(a, _consts[0]))
		gF = *(*int32)(unsafe.Add(a, uint32(gE+base.I32_trunc_sat_f64_u(bH))))
		L = base.B2i32(gF != gD)
		goto A
	}
	if aY == 4 {
		L = base.F64_ne(bH, float64(0))
		goto A
	}
	L = base.B2i32(base.I32_trunc_sat_f64_u(bH) != 0)
	goto A
aY:
	dK = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dK
	*(*int64)(unsafe.Add(a, uint32(l0))) = dK
	goto aZ
}
func Fn366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d2, b, d3, d4, d5, bd, be, bf, bg, al, J, d6, d7, d8, A, K int32
	var bh, d9, bi, ea, am, bj, bk, eb, ec, bl, ed, ee, ef, eg, e, bm int32
	var B, bn, L, eh, ei, ej, ek, el, em, N, en, eo, ep, eq, er, es int32
	var et, bo, an, O, ao, eu, bp, bq, ap, aq, ar, k, l, as, at, ev int32
	var ew, ex, br, ey, ez, eA, eB, eC, au, eD, eE, eF, P, av, eG, eH int32
	var eI, Q, eJ, eK, eL, eM, eN, aw, eO, eP, eQ, R, eR, eS, eT, eU int32
	var u, eV, f, bs, bt, eW, ax, eX, bu, bv, bw, p, eY, eZ, e0, bx int32
	var e1, e2, e3, e4, by, bz, bA, ay, e5, az, aA, e6, e7, C, bB, bC int32
	var bD, aB, e8, bE, bF, e9, fa, aC, aD, aE, bG, bH, bI, bJ, aF, S int32
	var fb, bK, fc, bL, bM, bN, bO, aG, T, fd, fe, ff, D, U, bP, fg int32
	var bQ, fh, aH, bR, bS, fi, fj, bT, fk, fl, bU, fm, fn, fo, fp, fq int32
	var fr, fs, ft, fu, V, v, w, fv, fw, d, bV, aI, fx, fy, fz, bW int32
	var bX, bY, bZ, aJ, fA, aK, aL, fB, fC, E, b0, aM, fD, fE, fF, W int32
	var aN, fG, fH, fI, X, aO, fJ, fK, fL, Y, fM, fN, fO, b1, fP, fQ int32
	var b2, b3, b4, aP, Z, fR, fS, fT, F, aa, b5, fU, b6, fV, aQ, b7 int32
	var b8, fW, fX, b9, fY, fZ, f0, f1, f2, ca, cb, cc, aR, ab, f3, f4 int32
	var f5, G, ac, cd, f6, ce, f7, aS, cf, cg, f8, f9, ch, ga, gb, gc int32
	var gd, ge int32
	var c, ad, gf, ci, cj, gg, gh, ck, cl, cm, cn, co, ae, cp, cq, gi int64
	var gj, gk, gl, gm, gn, gp, cr, cs, gq, gr, gs, gt, gu, gv, aT, ct int64
	var gw, cu, cv, gx, gy, gz, gA, gB, gC, gD, x, q, cw, cx, gE, gF int64
	var gG, gH, gI, gJ, cy, gK, gL, aU, cz, aV, gM, gN, cA, gO, gP, aW int64
	var cB, cC, gQ, gR, cD, gS, gT, gU, gV, gW, cE, cF, gX, gY, gZ, g0 int64
	var g1, g2, g3, g4, cG, cH, g5, g6, g7, g8, g9, ha, hb, hc, cI, cJ int64
	var hd, he, aX, hf, hg, H, cK, hh, hi, hj, hk, hl, r, hm, aY, cL int64
	var hn, ho, aZ, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB int64
	var hC, hD, hE, hF, hG, I, cM, hH, hI, cN, hJ, hK, hL, hM, hN, hO int64
	var cO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, s, n, hZ, h0, h1 int64
	var cP, cQ, cR, cS, cT, af, cU, cV, h2, h3, h4, h5, h6, h7, h8, cW int64
	var cX, cY, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, cZ, il, im int64
	var in, io, ip, c0, c1, iq, ir, is, it, c2, ag, iu, iv, c3, t, c4 int64
	var c5, iw, ix, iy, iz, iA, c6, iB, iC, iD, iE, iF, c7, c8, a0, iG int64
	var iH, iI, a1, a2, iJ, iK, iL, a3, a4, iM, iN, iO, a5, ah, iP, c9 int64
	var da, iQ, iR, iS, iT, iU, iV, db, dc, iW, iX, dd, de, iY, df, iZ int64
	var i0, i1, i2, i3, i4, i5, i6, i7, dg, dh, di, dj, dk, ai, dl, dm int64
	var i8, i9, ja, jb, jc, jd, je, dn, jf, jg, jh, ji, jj, jk, jl, jm int64
	var jn, jo, jp, jq, jr, aj, js, do, dp, jt, ju, jv, jw, dq, dr, ds int64
	var dt, du, ak, dv, dw, jx, jy, jz, jA, jB, dx, jC, jD, jE, jF, jG int64
	var jH, g, jI, jJ, dy, jK, dz, y, jL, dA, dB, dC, dD, a6, jM, z float64
	var dE, dF, dG, dH, a7, jN, dI, dJ, dK, dL, a8, jO, dM, jP, jQ, dN float64
	var jR, a9, jS, jT, jU, o, dO, jV, h, jW, jX, jY, jZ, j0, j1, j2 float64
	var j3, dP, dQ, dR, dS, dT, ba, j4, dU, dV, dW, dX, bb, j5, dY, dZ float64
	var d0, d1, bc, j6, j7, j8, j9, i, ka, kb, j, kc float64
	_, _ = ej, eq
	d2 = m.G0
	b = d2 - 3904
	m.G0 = b
	if 33030144 <= uint32(b+1808) {
		goto D
	}
	d3 = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(d3-(b+1808)) < 131073 {
		goto D
	}
	Fn474(m, b+1808)
	a = m.M
	d4 = m.ExcPending
	if d4 != 0 {
		goto a
	}
D:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+1600)) = c
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ad
	gf = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = gf
	if ad == c {
		goto E
	}
	if ad != 7 {
		goto ad
	}
	jH = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	if base.I32_trunc_sat_f64_u(jH) == 0 {
		goto E
	}
ad:
	ci = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1592)) = ci
	cj = 4681765591046946816
	*(*int64)(unsafe.Add(a, uint32(b)+1584)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+1376)) = cj
	*(*int64)(unsafe.Add(a, uint32(b)+1384)) = ci
	Fn234(m, b+1776, l1, b+1376)
	a = m.M
	d5 = m.ExcPending
	if d5 != 0 {
		goto a
	}
	if base.I32_wrap_i64(ad) != 72 {
		goto ae
	}
	bd = *(*int32)(unsafe.Add(a, _consts[0]))
	be = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	bf = 72
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(be<<1)+uint32(_consts[5]))))
	al = be * 12
	J = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[6])))
	d6 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[7])))
	if uint32(d6) <= uint32(J) {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[6]))) = J + bg
	d7 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(d7+int32(uint32(J)>>4)))) = uint8(bf)
	A = J
ag:
	K = bd + A
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = A + 16
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	gg = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1296)) = gh
	bh = b + 1296
	g = *(*float64)(unsafe.Add(a, uint32(bh)))
	ck = *(*int64)(unsafe.Add(a, uint32(bh)+8))
	cl = ck + -1
	if 3 < uint64(cl) {
		goto l
	}
	switch base.I32_wrap_i64(cl) {
	default:
	case 1, 2:
		goto l
	case 3:
		goto ah
	}
	cm = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(cm) {
		goto ai
	}
	cn = cm
aj:
	ae = cn
F:
	eb = 0
	ec = *(*int32)(unsafe.Add(a, _consts[0]))
	bl = ec + A
	*(*int32)(unsafe.Add(a, uint32(bl))) = 1
	if ae == 0 {
		goto ak
	}
	cp = ae
al:
	*(*int64)(unsafe.Add(a, uint32(bl+eb)+16)) = cp
	*(*int32)(unsafe.Add(a, uint32(K))) = 1
	cq = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1576)) = cq
	*(*float64)(unsafe.Add(a, uint32(b)+1568)) = base.F64_convert_i32_u(A)
	gi = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gj = *(*int64)(unsafe.Add(a, uint32(l2)))
	gk = *(*int64)(unsafe.Add(a, uint32(b)+1568))
	*(*int64)(unsafe.Add(a, uint32(b)+1264)) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = cq
	*(*int64)(unsafe.Add(a, uint32(b)+1280)) = gj
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = gi
	Fn669(m, b+1760, b+1280, b+1264)
	a = m.M
	ed = m.ExcPending
	if ed != 0 {
		goto a
	}
	e = bd
am:
	aT = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = aT
	ct = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = aT
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = ct
	gw = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = gw
	cu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = cu
	bm = 0
	cv = cu & 4294967295
	if cv != aT {
		N = bm
		goto m
	}
	jI = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	B = base.I32_trunc_sat_f64_u(jI)
	bn = e + B
	L = int32(*(*uint16)(unsafe.Add(a, uint32(bn)+6)))
	if L == 0 {
		N = B
		goto m
	}
	gx = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1256)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1248)) = gy
	eh = Fn715(m, b+1248)
	a = m.M
	ei = m.ExcPending
	if ei != 0 {
		goto a
	}
	if eh != 0 {
		N = B
		goto m
	}
	ej = 0
	ek = *(*int32)(unsafe.Add(a, _consts[0]))
	el = *(*int32)(unsafe.Add(a, _consts[21]))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(ek+el+L*24)+22)))
	if em == 0 {
		goto an
	}
	N = B
m:
	gz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1232)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1240)) = gA
	Fn857(m, b+3888, b+1232)
	a = m.M
	en = m.ExcPending
	if en != 0 {
		goto a
	}
	gB = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = gC
	jJ = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	eo = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(jJ))))
	bo = bm
	an = N
	O = 65536
	ao = eo
ao:
	eu = *(*int32)(unsafe.Add(a, _consts[22]))
	dy = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	if ao == 0 {
		dO = dy
		goto ap
	}
	bp = e + l1
	bq = e + an
	jK = *(*float64)(unsafe.Add(a, uint32(l3)))
	ap = base.I32_trunc_sat_f64_u(jK)
	aq = e + ap
	dz = base.F64_convert_i32_u(l1)
	gD = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	k = bo + e + 9
	l = 0
	x = gD
	y = dy
	as = e
aq:
	if O != 65536 {
		goto ar
	}
	jL = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	at = e + base.I32_trunc_sat_f64_u(jL)
	ev = *(*int32)(unsafe.Add(a, uint32(at)))
	if uint32(ev) <= uint32(l) {
		goto n
	}
	ew = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if uint32(ew) <= uint32(l) {
		goto n
	}
	ex = *(*int32)(unsafe.Add(a, uint32(at)+4))
	q = *(*int64)(unsafe.Add(a, uint32(as+ex)))
	if q == 0 {
		goto n
	}
	if 18444492273895866367 < uint64(q) {
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = q
o:
	gE = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gF
at:
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(bq)+6)))
	if O == eA {
		goto e
	}
	if cv != 7 {
		goto au
	}
	eB = *(*int32)(unsafe.Add(a, _consts[22]))
	if eB == eu {
		goto e
	}
au:
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1216)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = gJ
	Fn632(m, b+1552, b+1216, b+1200)
	a = m.M
	eC = m.ExcPending
	if eC != 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	if 1 < uint64(cy+-1) {
		goto av
	}
	dA = *(*float64)(unsafe.Add(a, uint32(b)+1552))
	dB = float64(0)
	if base.F64_gt(dA, dB)|base.F64_lt(dA, dB) == 1 {
		goto e
	}
	n = x
	o = y
c:
	bK = l + 1
	if ao != bK {
		k = k + 12
		l = bK
		x = n
		y = o
		as = as + 8
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = n
	dO = o
ap:
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = dO
	fc = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if fc != 72 {
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_convert_i32_u(l1)
	bL = e + l1
	hZ = int64(*(*uint8)(unsafe.Add(a, uint32(bL)+304)))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = hZ
	jV = *(*float64)(unsafe.Add(a, uint32(bL)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = jV
	bM = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	bN = 72
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(bM<<1)+uint32(_consts[5]))))
	aG = bM * 12
	T = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[6])))
	fd = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[7])))
	if uint32(fd) <= uint32(T) {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[6]))) = T + bO
	fe = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(fe+int32(uint32(T)>>4)))) = uint8(bN)
	D = T
ay:
	U = e + D
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = D + 16
	*(*int32)(unsafe.Add(a, uint32(U))) = 0
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = h1
	bP = b + 640
	h = *(*float64)(unsafe.Add(a, uint32(bP)))
	cP = *(*int64)(unsafe.Add(a, uint32(bP)+8))
	cQ = cP + -1
	if 3 < uint64(cQ) {
		goto p
	}
	switch base.I32_wrap_i64(cQ) {
	default:
	case 1, 2:
		goto p
	case 3:
		goto az
	}
	cR = base.I64_reinterpret_f64(h)
	if 18444492273895866367 < uint64(cR) {
		goto aA
	}
	cS = cR
aB:
	af = cS
G:
	fi = 0
	fj = *(*int32)(unsafe.Add(a, _consts[0]))
	bT = fj + D
	*(*int32)(unsafe.Add(a, uint32(bT))) = 1
	if af == 0 {
		goto aC
	}
	cU = af
aD:
	*(*int64)(unsafe.Add(a, uint32(bT+fi)+16)) = cU
	*(*int32)(unsafe.Add(a, uint32(U))) = 1
	cV = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1512)) = cV
	*(*float64)(unsafe.Add(a, uint32(b)+1504)) = base.F64_convert_i32_u(D)
	h2 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	h3 = *(*int64)(unsafe.Add(a, uint32(l2)))
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+1504))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = h4
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cV
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = h3
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = h2
	Fn669(m, b+1792, b+624, b+608)
	a = m.M
	fk = m.ExcPending
	if fk != 0 {
		goto a
	}
aE:
	ie = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ig
	Fn894(m, b+3888, b+592)
	a = m.M
	fn = m.ExcPending
	if fn != 0 {
		goto a
	}
	jX = *(*float64)(unsafe.Add(a, uint32(b)+3888))
	if base.F64_ne(jX, float64(0)) != 0 {
		goto aF
	}
	V = b + 1744
H:
	c2 = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = c2
	ag = *(*int64)(unsafe.Add(a, uint32(V)+8))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = c2
	v = base.I32_wrap_i64(ag)
	if v != 33 {
		goto aG
	}
	iu = *(*int64)(unsafe.Add(a, uint32(b)+1800))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = iv
	w = b + 1472
	fv = 0
	fw = m.G0
	d = fw - 48
	m.G0 = d
	bV = *(*int32)(unsafe.Add(a, _consts[0]))
	j0 = *(*float64)(unsafe.Add(a, uint32(b+496)))
	aI = bV + base.I32_trunc_sat_f64_u(j0)
	fx = *(*int32)(unsafe.Add(a, uint32(aI)))
	if fx == fv {
		goto aH
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if fy != 0 {
		goto aI
	}
aH:
	c3 = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = c3
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = c3
f:
	c5 = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = c5
	iw = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = iw
	bW = base.I32_wrap_i64(c5)
	if bW == 33 {
		goto aJ
	}
	if bW != 6 {
		goto aK
	}
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(w))) = 4665131079630323712
I:
	m.G0 = d + 48
	iz = *(*int64)(unsafe.Add(a, uint32(b)+1480))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+1472))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = iA
	bX = b + 480
	bY = 7648
	bZ = 8
	c6 = *(*int64)(unsafe.Add(a, uint32(bX)+8))
	if c6&-129 == 67 {
		goto aL
	}
	E = 0
g:
	b0 = base.B2i32(E == 0)
aM:
	*(*float64)(unsafe.Add(a, uint32(b)+1792)) = base.F64_convert_i32_u(b0)
	iF = *(*int64)(unsafe.Add(a, uint32(b)+1792))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = iF
	c7 = 2
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = c7
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = c7
	j3 = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	if base.F64_eq(j3, float64(0)) != 0 {
		goto aN
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = 2
	if v != 5 {
		goto aO
	}
	dP = float64(0)
aP:
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = dP
aN:
	c8 = ag & 4294967295
	a0 = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = a0
	iG = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = iG
	if 1 < uint64(a0+-1) {
		goto aQ
	}
	dQ = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	dR = float64(0)
	if base.F64_gt(dQ, dR)|base.F64_lt(dQ, dR) == 1 {
		goto J
	}
q:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = a2
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = iJ
	if 1 < uint64(a2+-1) {
		goto aR
	}
	dU = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	dV = float64(0)
	if base.F64_gt(dU, dV)|base.F64_lt(dU, dV) == 1 {
		goto K
	}
r:
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = a4
	iM = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = iM
	if 1 < uint64(a4+-1) {
		goto aS
	}
	dY = *(*float64)(unsafe.Add(a, uint32(b)+1712))
	dZ = float64(0)
	if base.F64_gt(dY, dZ)|base.F64_lt(dY, dZ) == 1 {
		goto L
	}
h:
	jm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = jm
	jn = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = jn
	jo = *(*int64)(unsafe.Add(a, uint32(b)+1728))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = jo
	jp = *(*int64)(unsafe.Add(a, uint32(b)+1736))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jr
	Fn232(m, b+3888, l1, b+160, b+144, b+128)
	a = m.M
	f1 = m.ExcPending
	if f1 != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = aj
	js = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = js
	if aj == 0 {
		goto M
	}
	if aj != 7 {
		goto aT
	}
	kb = *(*float64)(unsafe.Add(a, uint32(b)+1792))
	if base.I32_trunc_sat_f64_u(kb) == 0 {
		goto M
	}
aT:
	do = 4681765591046946816
	*(*int64)(unsafe.Add(a, uint32(b)+1408)) = do
	dp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1416)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dp
	Fn235(m, b+3888, l1, b+112)
	a = m.M
	f2 = m.ExcPending
	if f2 != 0 {
		goto a
	}
	jt = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = jt
	ju = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ju
	if base.I32_wrap_i64(aj) != 72 {
		goto aU
	}
	ca = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	cb = 72
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(ca<<1)+uint32(_consts[5]))))
	aR = ca * 12
	ab = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[6])))
	f3 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[7])))
	if uint32(f3) <= uint32(ab) {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[6]))) = ab + cc
	f4 = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(f4+int32(uint32(ab)>>4)))) = uint8(cb)
	G = ab
aW:
	ac = e + G
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = G + 16
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	jv = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = jv
	jw = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = jw
	cd = b + 32
	j = *(*float64)(unsafe.Add(a, uint32(cd)))
	dq = *(*int64)(unsafe.Add(a, uint32(cd)+8))
	dr = dq + -1
	if 3 < uint64(dr) {
		goto s
	}
	switch base.I32_wrap_i64(dr) {
	default:
	case 1, 2:
		goto s
	case 3:
		goto aX
	}
	ds = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(ds) {
		goto aY
	}
	dt = ds
aZ:
	ak = dt
N:
	f8 = 0
	f9 = *(*int32)(unsafe.Add(a, _consts[0]))
	ch = f9 + G
	*(*int32)(unsafe.Add(a, uint32(ch))) = 1
	if ak == 0 {
		goto a0
	}
	dv = ak
a1:
	*(*int64)(unsafe.Add(a, uint32(ch+f8)+16)) = dv
	*(*int32)(unsafe.Add(a, uint32(ac))) = 1
	dw = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1400)) = dw
	*(*float64)(unsafe.Add(a, uint32(b)+1392)) = base.F64_convert_i32_u(G)
	jx = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	jy = *(*int64)(unsafe.Add(a, uint32(l2)))
	jz = *(*int64)(unsafe.Add(a, uint32(b)+1392))
	*(*int64)(unsafe.Add(a, uint32(b))) = jz
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = jy
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jx
	Fn669(m, b+3888, b+16, b)
	a = m.M
	ga = m.ExcPending
	if ga != 0 {
		goto a
	}
a2:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	m.G0 = b + 3904
	return
a:
	return
O:
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = 0
	V = b + 1760
	goto H
E:
	Fn2001(m, 42, 73624)
	a = m.M
	fu = m.ExcPending
	if fu != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	gl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1712)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = gp
	Fn2110(m, b+1696, b+1360, 108584, 1262232)
	a = m.M
	ee = m.ExcPending
	if ee != 0 {
		goto a
	}
	cr = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+1344)) = cs
	*(*int64)(unsafe.Add(a, uint32(b)+1352)) = cr
	gq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	gr = *(*int64)(unsafe.Add(a, uint32(l2)))
	gs = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+1312)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = gt
	*(*int64)(unsafe.Add(a, uint32(b)+1328)) = gr
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = gq
	Fn1300(m, b+3888, b+1344, b+1328, b+1312)
	a = m.M
	ef = m.ExcPending
	if ef != 0 {
		goto a
	}
	gu = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = gv
	eg = *(*int32)(unsafe.Add(a, _consts[0]))
	e = eg
	goto am
af:
	d8 = Fn2003(m, bg, bf)
	a = m.M
	A = d8
	goto ag
l:
	ae = ck<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto F
ah:
	if base.F64_ge(g, float64(0)) == 0 {
		goto a3
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto l
	}
a3:
	if base.F64_ge(g, float64(2.251799813685248e+15)) == 0 {
		goto P
	}
	if base.F64_lt(g, float64(2.251804108652544e+15)) == 0 {
		goto P
	}
	bk = base.I32_trunc_sat_f64_u(base.F64_add(g, float64(-2.251799813685248e+15)))
a4:
	ae = base.I64_extend_i32_u(bk) | -2212217395085312
	goto F
ai:
	cn = 9221120237041090560
	goto aj
P:
	d9 = 0
	bi = Fn1981(m, d9, 4)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, _consts[0]))
	am = bi + ea
	co = base.I64_trunc_sat_f64_u(base.F64_abs(g))
	*(*int64)(unsafe.Add(a, uint32(am)+8)) = co
	*(*int32)(unsafe.Add(a, uint32(am))) = base.F64_lt(g, float64(0))
	if uint64(co) < 4294967296 {
		goto a5
	}
	bj = 2
a6:
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = bj
	bk = bi
	goto a4
a5:
	bj = 1
	goto a6
ak:
	cp = -2243003720663040
	goto al
an:
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(bn))))
	eq = 0
	er = *(*int32)(unsafe.Add(a, _consts[0]))
	es = *(*int32)(unsafe.Add(a, _consts[21]))
	et = *(*int32)(unsafe.Add(a, uint32(er+es+L*24)+8))
	bo = et + 8
	an = B
	O = L
	ao = ep
	goto ao
n:
	cx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = cx
	goto o
ar:
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(k+-1))))
	if ey&4 == 0 {
		n = x
		o = y
		goto c
	}
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(k))))
	if cw == 5 {
		n = x
		o = y
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = cw
	ez = *(*int32)(unsafe.Add(a, uint32(k+-5)))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_u(ez)
	goto at
as:
	if q&4398046511104 != 0 {
		br = b + 3888
		*(*int64)(unsafe.Add(a, uint32(br)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(br))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+3888)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto o
e:
	cz = int64(*(*uint8)(unsafe.Add(a, uint32(bp)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = cz
	jM = *(*float64)(unsafe.Add(a, uint32(bp)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+1696)) = jM
	aV = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	z = *(*float64)(unsafe.Add(a, uint32(b)+1760))
	if cz != 6 {
		goto a7
	}
	gM = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1088)) = gN
	Fn581(m, b+1536, b+1088)
	a = m.M
	cA = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	if 1 < uint64(cA+-1) {
		goto a8
	}
	dE = *(*float64)(unsafe.Add(a, uint32(b)+1536))
	dF = float64(0)
	if base.F64_gt(dE, dF)|base.F64_lt(dE, dF) == 1 {
		goto Q
	}
R:
	cG = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = cH
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = cG
	g5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	g6 = *(*int64)(unsafe.Add(a, uint32(l3)))
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = g8
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = g6
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = g5
	Fn1300(m, b+3888, b+976, b+960, b+944)
	a = m.M
	eN = m.ExcPending
	if eN != 0 {
		goto a
	}
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = ha
a9:
	hb = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = hc
ba:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	if 1 < uint64(cI+-1) {
		goto bb
	}
	dI = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	dJ = float64(0)
	if base.F64_gt(dI, dJ)|base.F64_lt(dI, dJ) == 1 {
		goto S
	}
	s = 37
d:
	n = s
	o = dz
	goto c
av:
	if cy == 0 {
		n = x
		o = y
		goto c
	}
	gK = *(*int64)(unsafe.Add(a, uint32(b)+1560))
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+1552))
	*(*int64)(unsafe.Add(a, uint32(b)+1184)) = gL
	au = b + 1184
	aU = *(*int64)(unsafe.Add(a, uint32(au)+8))
	if aU != 1 {
		goto bc
	}
	dC = *(*float64)(unsafe.Add(a, uint32(au)))
	dD = float64(0)
	P = base.F64_gt(dC, dD) | base.F64_lt(dC, dD)
t:
	if P == 0 {
		n = x
		o = y
		goto c
	}
	goto e
bc:
	a6 = *(*float64)(unsafe.Add(a, uint32(au)))
	if aU&-129 == 67 {
		eD = 0
		eE = *(*int32)(unsafe.Add(a, _consts[0]))
		eF = *(*int32)(unsafe.Add(a, uint32(eE+base.I32_trunc_sat_f64_u(a6))))
		P = base.B2i32(eF != eD)
		goto t
	}
	if aU == 4 {
		P = base.F64_ne(a6, float64(0))
		goto t
	}
	P = base.B2i32(base.I32_trunc_sat_f64_u(a6) != 0)
	goto t
a7:
	cE = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+1168)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = cE
	Fn2110(m, b+1616, b+1168, 72288, 1262304)
	a = m.M
	eL = m.ExcPending
	if eL != 0 {
		goto a
	}
	gX = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+1624))
	*(*int64)(unsafe.Add(a, uint32(b)+1160)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+1616))
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	g2 = *(*int64)(unsafe.Add(a, uint32(l3)))
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = g4
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = g2
	*(*int64)(unsafe.Add(a, uint32(b)+1128)) = g1
	Fn1307(m, b+1680, b+1152, b+1136, b+1120, b+1104)
	a = m.M
	eM = m.ExcPending
	if eM != 0 {
		goto a
	}
	goto ba
Q:
	cB = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = cB
	Fn2110(m, b+3888, b+1056, 72288, 1161648)
	a = m.M
	eJ = m.ExcPending
	if eJ != 0 {
		goto a
	}
	jN = *(*float64)(unsafe.Add(a, uint32(b)+3888))
	*(*float64)(unsafe.Add(a, uint32(b)+1632)) = jN
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+1704))
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+1696))
	*(*int64)(unsafe.Add(a, uint32(b)+1024)) = gR
	cD = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cD
	gS = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+1040)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = gW
	Fn1307(m, b+1664, b+1040, b+1024, b+1008, b+992)
	a = m.M
	eK = m.ExcPending
	if eK != 0 {
		goto a
	}
	goto a9
a8:
	if cA == 0 {
		goto R
	}
	gO = *(*int64)(unsafe.Add(a, uint32(b)+1544))
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+1536))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = gP
	av = b + 1072
	aW = *(*int64)(unsafe.Add(a, uint32(av)+8))
	if aW != 1 {
		goto bd
	}
	dG = *(*float64)(unsafe.Add(a, uint32(av)))
	dH = float64(0)
	Q = base.F64_gt(dG, dH) | base.F64_lt(dG, dH)
u:
	if Q == 0 {
		goto R
	}
	goto Q
bd:
	a7 = *(*float64)(unsafe.Add(a, uint32(av)))
	if aW&-129 == 67 {
		eG = 0
		eH = *(*int32)(unsafe.Add(a, _consts[0]))
		eI = *(*int32)(unsafe.Add(a, uint32(eH+base.I32_trunc_sat_f64_u(a7))))
		Q = base.B2i32(eI != eG)
		goto u
	}
	if aW == 4 {
		Q = base.F64_ne(a7, float64(0))
		goto u
	}
	Q = base.B2i32(base.I32_trunc_sat_f64_u(a7) != 0)
	goto u
S:
	if ar == 72 {
		goto be
	}
	if ar != 7 {
		goto bf
	}
	if an != ap {
		goto b
	}
	eR = int32(*(*uint16)(unsafe.Add(a, uint32(bq)+6)))
	if O != eR {
		goto b
	}
	eS = *(*int32)(unsafe.Add(a, uint32(k+-5)))
	if eS != base.I32_trunc_sat_f64_u(z) {
		goto b
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if base.I32_wrap_i64(aV) != eT {
		goto b
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(k+-1))))
	if eU&1 != 0 {
		goto b
	}
	hf = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = hf
	hg = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = hg
	u = b + 3888
	eV = m.G0
	f = eV - 48
	m.G0 = f
	bs = *(*int32)(unsafe.Add(a, _consts[0]))
	jO = *(*float64)(unsafe.Add(a, uint32(b+864)))
	bt = bs + base.I32_trunc_sat_f64_u(jO)
	eW = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	ax = bs + eW
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(bt)+6)))
	if eX != 0 {
		goto bg
	}
	bu = ax + l*20
	dM = *(*float64)(unsafe.Add(a, uint32(bu)+8))
	H = int64(*(*uint8)(unsafe.Add(a, uint32(bu)+17)))
	if H != 58 {
		goto bh
	}
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = H
	*(*float64)(unsafe.Add(a, uint32(f)+16)) = dM
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = H
	cK = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = cK
	*(*int64)(unsafe.Add(a, uint32(f))) = cK
	Fn2090(m, f+32, f)
	a = m.M
	hh = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = hh
	hi = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(u))) = hi
T:
	m.G0 = f + 48
	hk = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = hl
bi:
	I = 37
	cM = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	if cM == 0 {
		s = I
		goto d
	}
	if cM != 7 {
		goto bj
	}
	jS = *(*float64)(unsafe.Add(a, uint32(b)+1664))
	if base.I32_trunc_sat_f64_u(jS) == 0 {
		s = I
		goto d
	}
bj:
	hH = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = hI
	by = b + 784
	bz = 74728
	bA = 8
	cN = *(*int64)(unsafe.Add(a, uint32(by)+8))
	if cN&-129 == 67 {
		goto bk
	}
	C = 0
i:
	if C != 0 {
		goto bl
	}
	hN = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = hO
	bB = b + 768
	bC = 86264
	bD = 23
	cO = *(*int64)(unsafe.Add(a, uint32(bB)+8))
	if cO&-129 == 67 {
		goto bm
	}
	S = 0
v:
	if S == 0 {
		goto bn
	}
	hP = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1736)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1728)) = hQ
	s = I
	goto d
bb:
	cJ = 37
	if cI == 0 {
		s = cJ
		goto d
	}
	hd = *(*int64)(unsafe.Add(a, uint32(b)+1688))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = hd
	he = *(*int64)(unsafe.Add(a, uint32(b)+1680))
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = he
	aw = b + 928
	aX = *(*int64)(unsafe.Add(a, uint32(aw)+8))
	if aX != 1 {
		goto bo
	}
	dK = *(*float64)(unsafe.Add(a, uint32(aw)))
	dL = float64(0)
	R = base.F64_gt(dK, dL) | base.F64_lt(dK, dL)
w:
	if R == 0 {
		n = cJ
		o = dz
		goto c
	}
	goto S
bo:
	a8 = *(*float64)(unsafe.Add(a, uint32(aw)))
	if aX&-129 == 67 {
		eO = 0
		eP = *(*int32)(unsafe.Add(a, _consts[0]))
		eQ = *(*int32)(unsafe.Add(a, uint32(eP+base.I32_trunc_sat_f64_u(a8))))
		R = base.B2i32(eQ != eO)
		goto w
	}
	if aX == 4 {
		R = base.F64_ne(a8, float64(0))
		goto w
	}
	R = base.B2i32(base.I32_trunc_sat_f64_u(a8) != 0)
	goto w
j:
	hF = *(*int64)(unsafe.Add(a, uint32(b)+1656))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+1648))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = hG
	goto bi
b:
	hz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = hC
	Fn1301(m, b+3888, b+848, b+832)
	a = m.M
	e4 = m.ExcPending
	if e4 != 0 {
		goto a
	}
	hD = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = hE
	goto j
bf:
	if ar&-129 != 67 {
		goto b
	}
	if aV != 1 {
		goto b
	}
	ht = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = hw
	Fn697(m, b+3888, b+816, b+800)
	a = m.M
	e3 = m.ExcPending
	if e3 != 0 {
		goto a
	}
	hx = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = hy
	goto j
be:
	if aV != 1 {
		goto b
	}
	if base.F64_gt(z, float64(-1)) == 0 {
		goto U
	}
	if base.F64_lt(z, float64(4.294967296e+09)) == 0 {
		goto U
	}
	p = base.I32_trunc_sat_f64_u(z)
bp:
	if 2147483646 < uint32(p) {
		goto V
	}
	if base.F64_ne(z, base.F64_convert_i32_u(p)) != 0 {
		goto V
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if uint32(eY) <= uint32(p) {
		goto k
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if uint32(eZ) <= uint32(p) {
		goto k
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	r = *(*int64)(unsafe.Add(a, uint32(e+e0+p<<3)))
	if r == 0 {
		goto k
	}
	if 18444492273895866367 < uint64(r) {
		goto bq
	}
	aZ = 1
	a9 = base.F64_reinterpret_i64(r)
W:
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = aZ
	*(*float64)(unsafe.Add(a, uint32(b)+1648)) = a9
	goto j
bg:
	bv = l << 3
	hj = int64(*(*uint8)(unsafe.Add(a, uint32(ax+l+bv&-64))))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = hj
	jP = *(*float64)(unsafe.Add(a, uint32(ax+bv+l&-8+8)))
	*(*float64)(unsafe.Add(a, uint32(u))) = jP
	goto T
bh:
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = H
	*(*float64)(unsafe.Add(a, uint32(u))) = dM
	goto T
U:
	if base.F64_gt(z, float64(0)) != 0 {
		goto br
	}
	bw = 0
bs:
	p = bw
	goto bp
br:
	bw = -1
	goto bs
V:
	hp = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = hs
	Fn1301(m, b+1648, b+912, b+896)
	a = m.M
	e2 = m.ExcPending
	if e2 != 0 {
		goto a
	}
	goto j
k:
	*(*float64)(unsafe.Add(a, uint32(b)+1520)) = base.F64_convert_i32_u(ap)
	cL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1528)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = cL
	hn = *(*int64)(unsafe.Add(a, uint32(b)+1520))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = hn
	Fn1095(m, b+3888, b+880, p)
	a = m.M
	e1 = m.ExcPending
	if e1 != 0 {
		goto a
	}
	ho = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	jR = *(*float64)(unsafe.Add(a, uint32(b)+3888))
	aZ = ho
	a9 = jR
	goto W
bq:
	if r&4398046511104 == 0 {
		goto bt
	}
	bx = b + 3888
	*(*int64)(unsafe.Add(a, uint32(bx)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(bx))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
	hm = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	jQ = *(*float64)(unsafe.Add(a, uint32(b)+3888))
	aY = hm
	dN = jQ
bu:
	if base.I32_wrap_i64(aY) != 0 {
		aZ = aY
		a9 = dN
		goto W
	}
	goto k
bt:
	aY = int64(uint64(r)>>43) & 255
	dN = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto bu
bl:
	hX = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+1752)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+1744)) = hY
	s = I
	goto d
bk:
	jT = *(*float64)(unsafe.Add(a, uint32(by)))
	ay = base.I32_trunc_sat_f64_u(jT)
	if bz == ay {
		C = 1
		goto i
	}
	e5 = 0
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	aA = az + ay
	e6 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if e6 != bA {
		goto bv
	}
	if cN == 195 {
		goto bw
	}
	e7 = Fn2091(m, bz, ay, bA)
	a = m.M
	C = e7
	goto i
bv:
	C = e5
	goto i
bw:
	hJ = *(*int64)(unsafe.Add(a, uint32(aA+4)))
	hK = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[23])))
	hL = *(*int64)(unsafe.Add(a, uint32(aA+4)))
	hM = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[23])))
	C = base.B2i32(hJ == hK) & base.B2i32(hL == hM)
	goto i
bn:
	hR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = hV
	hW = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = hW
	Fn231(m, b+3888, l1, b+752, b+736, b+720)
	a = m.M
	fb = m.ExcPending
	if fb != 0 {
		goto a
	}
	s = I
	goto d
bm:
	jU = *(*float64)(unsafe.Add(a, uint32(bB)))
	aB = base.I32_trunc_sat_f64_u(jU)
	if bC == aB {
		S = 1
		goto v
	}
	e8 = 0
	bE = *(*int32)(unsafe.Add(a, _consts[0]))
	bF = bE + aB
	e9 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if e9 != bD {
		aF = e8
		goto x
	}
	if cO == 195 {
		goto bx
	}
	fa = Fn2091(m, bC, aB, bD)
	a = m.M
	S = fa
	goto v
x:
	S = aF
	goto v
bx:
	aC = bF + 4
	aD = bE + 86268
	aE = 22
by:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	bI = base.B2i32(bG == bH)
	if bG != bH {
		aF = bI
		goto x
	}
	bJ = 1
	if aE != 0 {
		aC = aC + bJ
		aD = aD + bJ
		aE = aE + -1
		goto by
	}
	aF = bI
	goto x
aw:
	h5 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1640)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1632)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = h8
	Fn2110(m, b+3888, b+704, 108584, 1262376)
	a = m.M
	fl = m.ExcPending
	if fl != 0 {
		goto a
	}
	cW = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = cX
	bU = e + l1
	jW = *(*float64)(unsafe.Add(a, uint32(bU)+296))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = jW
	cY = int64(*(*uint8)(unsafe.Add(a, uint32(bU)+304)))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cX
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cW
	h9 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ia = *(*int64)(unsafe.Add(a, uint32(l2)))
	ib = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = ib
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = ia
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = h9
	Fn1300(m, b+3888, b+688, b+672, b+656)
	a = m.M
	fm = m.ExcPending
	if fm != 0 {
		goto a
	}
	ic = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1800)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1792)) = id
	goto aE
ax:
	ff = Fn2003(m, bO, bN)
	a = m.M
	D = ff
	goto ay
p:
	af = cP<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(h)) | -2251799813685248
	goto G
az:
	if base.F64_ge(h, float64(0)) == 0 {
		goto bz
	}
	if base.F64_lt(h, float64(4.294967296e+09)) != 0 {
		goto p
	}
bz:
	if base.F64_ge(h, float64(2.251799813685248e+15)) == 0 {
		goto X
	}
	if base.F64_lt(h, float64(2.251804108652544e+15)) == 0 {
		goto X
	}
	bS = base.I32_trunc_sat_f64_u(base.F64_add(h, float64(-2.251799813685248e+15)))
bA:
	af = base.I64_extend_i32_u(bS) | -2212217395085312
	goto G
aA:
	cS = 9221120237041090560
	goto aB
X:
	fg = 0
	bQ = Fn1981(m, fg, 4)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = bQ + fh
	cT = base.I64_trunc_sat_f64_u(base.F64_abs(h))
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = cT
	*(*int32)(unsafe.Add(a, uint32(aH))) = base.F64_lt(h, float64(0))
	if uint64(cT) < 4294967296 {
		goto bB
	}
	bR = 2
bC:
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = bR
	bS = bQ
	goto bA
bB:
	bR = 1
	goto bC
aC:
	cU = -2243003720663040
	goto aD
aF:
	fo = *(*int32)(unsafe.Add(a, uint32(b)+1752))
	if fo != 72 {
		goto bD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = 1
	jY = *(*float64)(unsafe.Add(a, uint32(b)+1744))
	fp = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(jY))))
	*(*float64)(unsafe.Add(a, uint32(b)+1776)) = base.F64_convert_i32_u(fp)
bE:
	*(*int64)(unsafe.Add(a, uint32(b)+3888)) = 4611686018427387904
	cZ = 1
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = cZ
	il = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	if il != cZ {
		goto bF
	}
	jZ = *(*float64)(unsafe.Add(a, uint32(b)+1776))
	if base.F64_lt(jZ, float64(2)) != 0 {
		goto Y
	}
	goto O
bD:
	ih = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = ii
	Fn1308(m, b+3888, b+576)
	a = m.M
	fq = m.ExcPending
	if fq != 0 {
		goto a
	}
	ij = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1784)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1776)) = ik
	goto bE
Y:
	c0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1488)) = c0
	c1 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1496)) = c1
	iq = *(*int64)(unsafe.Add(a, uint32(b)+1744))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+1752))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = ir
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = c1
	Fn1301(m, b+3888, b+528, b+512)
	a = m.M
	ft = m.ExcPending
	if ft != 0 {
		goto a
	}
	is = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1760)) = it
	V = b + 1760
	goto H
bF:
	im = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ip
	fr = Fn2105(m, b+560, b+544)
	a = m.M
	fs = m.ExcPending
	if fs != 0 {
		goto a
	}
	if fr != 1 {
		goto O
	}
	goto Y
aG:
	b0 = base.B2i32(v != 6)
	goto aM
aI:
	fz = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	t = *(*int64)(unsafe.Add(a, uint32(bV+fz)))
	if t == 0 {
		c4 = 0
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = c4
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = c4
		goto f
	}
	if !(18444492273895866367 < uint64(t)) {
		*(*int64)(unsafe.Add(a, uint32(d)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = t
		goto f
	}
	if t&4398046511104 != 0 {
		Fn1982(m, d+32, t)
		a = m.M
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = int64(uint64(t)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	goto f
aK:
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(w))) = 4665148671816368128
	goto I
aJ:
	ix = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = iy
	Fn1045(m, d+32, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 195
	j1 = *(*float64)(unsafe.Add(a, uint32(d)+32))
	*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(j1))
	goto I
aL:
	j2 = *(*float64)(unsafe.Add(a, uint32(bX)))
	aJ = base.I32_trunc_sat_f64_u(j2)
	if bY == aJ {
		E = 1
		goto g
	}
	fA = 0
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	aL = aK + aJ
	fB = *(*int32)(unsafe.Add(a, uint32(aL)))
	if fB != bZ {
		goto bG
	}
	if c6 == 195 {
		goto bH
	}
	fC = Fn2091(m, bY, aJ, bZ)
	a = m.M
	E = fC
	goto g
bG:
	E = fA
	goto g
bH:
	iB = *(*int64)(unsafe.Add(a, uint32(aL+4)))
	iC = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[24])))
	iD = *(*int64)(unsafe.Add(a, uint32(aL+4)))
	iE = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[24])))
	E = base.B2i32(iB == iC) & base.B2i32(iD == iE)
	goto g
aO:
	dP = float64(1)
	goto aP
J:
	*(*int64)(unsafe.Add(a, uint32(b)+1768)) = 2
	j4 = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(b)+1760)) = base.F64_convert_i32_u(base.B2i32(c8 != 7) | base.B2i32(base.I32_trunc_sat_f64_u(j4) != 0))
	goto q
aQ:
	if a0 == 0 {
		goto q
	}
	iH = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = iI
	aM = b + 464
	a1 = *(*int64)(unsafe.Add(a, uint32(aM)+8))
	if a1 != 1 {
		goto bI
	}
	dS = *(*float64)(unsafe.Add(a, uint32(aM)))
	dT = float64(0)
	W = base.F64_gt(dS, dT) | base.F64_lt(dS, dT)
y:
	if W == 0 {
		goto q
	}
	goto J
bI:
	ba = *(*float64)(unsafe.Add(a, uint32(aM)))
	if a1&-129 == 67 {
		fD = 0
		fE = *(*int32)(unsafe.Add(a, _consts[0]))
		fF = *(*int32)(unsafe.Add(a, uint32(fE+base.I32_trunc_sat_f64_u(ba))))
		W = base.B2i32(fF != fD)
		goto y
	}
	if a1 == 4 {
		W = base.F64_ne(ba, float64(0))
		goto y
	}
	W = base.B2i32(base.I32_trunc_sat_f64_u(ba) != 0)
	goto y
K:
	*(*int64)(unsafe.Add(a, uint32(b)+1720)) = 2
	j5 = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(b)+1712)) = base.F64_convert_i32_u(base.B2i32(c8 != 0) | base.B2i32(base.I32_trunc_sat_f64_u(j5) != 0))
	goto r
aR:
	if a2 == 0 {
		goto r
	}
	iK = *(*int64)(unsafe.Add(a, uint32(b)+1768))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+1760))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = iL
	aN = b + 448
	a3 = *(*int64)(unsafe.Add(a, uint32(aN)+8))
	if a3 != 1 {
		goto bJ
	}
	dW = *(*float64)(unsafe.Add(a, uint32(aN)))
	dX = float64(0)
	X = base.F64_gt(dW, dX) | base.F64_lt(dW, dX)
z:
	if X == 0 {
		goto r
	}
	goto K
bJ:
	bb = *(*float64)(unsafe.Add(a, uint32(aN)))
	if a3&-129 == 67 {
		fG = 0
		fH = *(*int32)(unsafe.Add(a, _consts[0]))
		fI = *(*int32)(unsafe.Add(a, uint32(fH+base.I32_trunc_sat_f64_u(bb))))
		X = base.B2i32(fI != fG)
		goto z
	}
	if a3 == 4 {
		X = base.F64_ne(bb, float64(0))
		goto z
	}
	X = base.B2i32(base.I32_trunc_sat_f64_u(bb) != 0)
	goto z
M:
	Fn2001(m, 42, 73624)
	a = m.M
	ge = m.ExcPending
	if ge != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Fn2001(m, 42, 73624)
	a = m.M
	gd = m.ExcPending
	if gd != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
L:
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1688)) = ah
	iP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+1680)) = iP
	if ah == 0 {
		goto Z
	}
	if ah != 7 {
		goto bK
	}
	j6 = *(*float64)(unsafe.Add(a, uint32(b)+1680))
	if base.I32_trunc_sat_f64_u(j6) == 0 {
		goto Z
	}
bK:
	if v < 6 {
		goto A
	}
	j7 = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(v == 7)&base.B2i32(base.I32_trunc_sat_f64_u(j7) == 0) != 0 {
		goto A
	}
	if v|128 == 195 {
		goto A
	}
	c9 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = c9
	da = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+1456)) = da
	iQ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	iR = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = iR
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = iQ
	Fn660(m, b+3888, b+416, b+400)
	a = m.M
	fM = m.ExcPending
	if fM != 0 {
		goto a
	}
	iS = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = iT
bL:
	db = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1440)) = db
	dc = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1448)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = dc
	iW = *(*int64)(unsafe.Add(a, uint32(b)+1664))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+1672))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = iX
	Fn897(m, b+3888, b+384, b+368)
	a = m.M
	fN = m.ExcPending
	if fN != 0 {
		goto a
	}
	dd = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1656)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1648)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = dd
	Fn364(m, b+3888, l1, b+352)
	a = m.M
	fO = m.ExcPending
	if fO != 0 {
		goto a
	}
	j8 = *(*float64)(unsafe.Add(a, uint32(b)+3888))
	iY = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+3864)) = iY
	*(*float64)(unsafe.Add(a, uint32(b)+3856)) = j8
	b1 = e + l1
	j9 = *(*float64)(unsafe.Add(a, uint32(b1)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+3888)) = j9
	df = int64(*(*uint8)(unsafe.Add(a, uint32(b1)+160)))
	*(*int64)(unsafe.Add(a, uint32(b)+3896)) = df
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = df
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iZ
	Fn2110(m, b+3872, b+336, 86240, 1089864)
	a = m.M
	fP = m.ExcPending
	if fP != 0 {
		goto a
	}
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+3880))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+3872))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = i2
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+3856))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = i4
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+3864))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i5
	Fn1300(m, b+1632, b+320, b+304, b+288)
	a = m.M
	fQ = m.ExcPending
	if fQ != 0 {
		goto a
	}
	if base.I32_wrap_i64(ah) != 72 {
		goto bM
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	b3 = 72
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(b2<<1)+uint32(_consts[5]))))
	aP = b2 * 12
	Z = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[6])))
	fR = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[7])))
	if uint32(fR) <= uint32(Z) {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[6]))) = Z + b4
	fS = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(fS+int32(uint32(Z)>>4)))) = uint8(b3)
	F = Z
bO:
	aa = e + F
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = F + 16
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i7
	b5 = b + 208
	i = *(*float64)(unsafe.Add(a, uint32(b5)))
	dg = *(*int64)(unsafe.Add(a, uint32(b5)+8))
	dh = dg + -1
	if 3 < uint64(dh) {
		goto B
	}
	switch base.I32_wrap_i64(dh) {
	default:
	case 1, 2:
		goto B
	case 3:
		goto bP
	}
	di = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(di) {
		goto bQ
	}
	dj = di
bR:
	ai = dj
aa:
	fW = 0
	fX = *(*int32)(unsafe.Add(a, _consts[0]))
	b9 = fX + F
	*(*int32)(unsafe.Add(a, uint32(b9))) = 1
	if ai == 0 {
		goto bS
	}
	dl = ai
bT:
	*(*int64)(unsafe.Add(a, uint32(b9+fW)+16)) = dl
	*(*int32)(unsafe.Add(a, uint32(aa))) = 1
	dm = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1432)) = dm
	*(*float64)(unsafe.Add(a, uint32(b)+1424)) = base.F64_convert_i32_u(F)
	i8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	i9 = *(*int64)(unsafe.Add(a, uint32(l2)))
	ja = *(*int64)(unsafe.Add(a, uint32(b)+1424))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ja
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = dm
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i9
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i8
	Fn669(m, b+3888, b+192, b+176)
	a = m.M
	fY = m.ExcPending
	if fY != 0 {
		goto a
	}
	jb = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = jb
	jc = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = jc
	goto h
aS:
	if a4 == 0 {
		goto h
	}
	iN = *(*int64)(unsafe.Add(a, uint32(b)+1720))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = iN
	iO = *(*int64)(unsafe.Add(a, uint32(b)+1712))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = iO
	aO = b + 432
	a5 = *(*int64)(unsafe.Add(a, uint32(aO)+8))
	if a5 != 1 {
		goto bU
	}
	d0 = *(*float64)(unsafe.Add(a, uint32(aO)))
	d1 = float64(0)
	Y = base.F64_gt(d0, d1) | base.F64_lt(d0, d1)
C:
	if Y == 0 {
		goto h
	}
	goto L
bU:
	bc = *(*float64)(unsafe.Add(a, uint32(aO)))
	if a5&-129 == 67 {
		fJ = 0
		fK = *(*int32)(unsafe.Add(a, _consts[0]))
		fL = *(*int32)(unsafe.Add(a, uint32(fK+base.I32_trunc_sat_f64_u(bc))))
		Y = base.B2i32(fL != fJ)
		goto C
	}
	if a5 == 4 {
		Y = base.F64_ne(bc, float64(0))
		goto C
	}
	Y = base.B2i32(base.I32_trunc_sat_f64_u(bc) != 0)
	goto C
A:
	iU = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1672)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+1664)) = iV
	goto bL
bM:
	jd = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = jd
	je = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = je
	Fn2110(m, b+3888, b+272, 108584, 1262448)
	a = m.M
	fZ = m.ExcPending
	if fZ != 0 {
		goto a
	}
	ka = *(*float64)(unsafe.Add(a, uint32(b)+3888))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = ka
	dn = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dn
	jf = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	jh = *(*int64)(unsafe.Add(a, uint32(l2)))
	ji = *(*int64)(unsafe.Add(a, uint32(b)+1632))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+1640))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = jj
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = jh
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = jg
	Fn1300(m, b+3888, b+256, b+240, b+224)
	a = m.M
	f0 = m.ExcPending
	if f0 != 0 {
		goto a
	}
	jk = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1624)) = jk
	jl = *(*int64)(unsafe.Add(a, uint32(b)+3888))
	*(*int64)(unsafe.Add(a, uint32(b)+1616)) = jl
	goto h
bN:
	fT = Fn2003(m, b4, b3)
	a = m.M
	F = fT
	goto bO
B:
	ai = dg<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto aa
bP:
	if base.F64_ge(i, float64(0)) == 0 {
		goto bV
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto B
	}
bV:
	if base.F64_ge(i, float64(2.251799813685248e+15)) == 0 {
		goto ab
	}
	if base.F64_lt(i, float64(2.251804108652544e+15)) == 0 {
		goto ab
	}
	b8 = base.I32_trunc_sat_f64_u(base.F64_add(i, float64(-2.251799813685248e+15)))
bW:
	ai = base.I64_extend_i32_u(b8) | -2212217395085312
	goto aa
bQ:
	dj = 9221120237041090560
	goto bR
ab:
	fU = 0
	b6 = Fn1981(m, fU, 4)
	a = m.M
	fV = *(*int32)(unsafe.Add(a, _consts[0]))
	aQ = b6 + fV
	dk = base.I64_trunc_sat_f64_u(base.F64_abs(i))
	*(*int64)(unsafe.Add(a, uint32(aQ)+8)) = dk
	*(*int32)(unsafe.Add(a, uint32(aQ))) = base.F64_lt(i, float64(0))
	if uint64(dk) < 4294967296 {
		goto bX
	}
	b7 = 2
bY:
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = b7
	b8 = b6
	goto bW
bX:
	b7 = 1
	goto bY
bS:
	dl = -2243003720663040
	goto bT
aU:
	jA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jA
	jB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jB
	Fn2110(m, b+3888, b+96, 108584, 1262520)
	a = m.M
	gb = m.ExcPending
	if gb != 0 {
		goto a
	}
	kc = *(*float64)(unsafe.Add(a, uint32(b)+3888))
	*(*float64)(unsafe.Add(a, uint32(b)+1600)) = kc
	dx = *(*int64)(unsafe.Add(a, uint32(b)+3896))
	*(*int64)(unsafe.Add(a, uint32(b)+1608)) = dx
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dx
	jC = *(*int64)(unsafe.Add(a, uint32(b)+1600))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	jE = *(*int64)(unsafe.Add(a, uint32(l2)))
	jF = *(*int64)(unsafe.Add(a, uint32(b)+1776))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = jF
	jG = *(*int64)(unsafe.Add(a, uint32(b)+1784))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jG
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jE
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = jD
	Fn1300(m, b+3888, b+80, b+64, b+48)
	a = m.M
	gc = m.ExcPending
	if gc != 0 {
		goto a
	}
	goto a2
aV:
	f5 = Fn2003(m, cc, cb)
	a = m.M
	G = f5
	goto aW
s:
	ak = dq<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto N
aX:
	if base.F64_ge(j, float64(0)) == 0 {
		goto bZ
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto s
	}
bZ:
	if base.F64_ge(j, float64(2.251799813685248e+15)) == 0 {
		goto ac
	}
	if base.F64_lt(j, float64(2.251804108652544e+15)) == 0 {
		goto ac
	}
	cg = base.I32_trunc_sat_f64_u(base.F64_add(j, float64(-2.251799813685248e+15)))
b0:
	ak = base.I64_extend_i32_u(cg) | -2212217395085312
	goto N
aY:
	dt = 9221120237041090560
	goto aZ
ac:
	f6 = 0
	ce = Fn1981(m, f6, 4)
	a = m.M
	f7 = *(*int32)(unsafe.Add(a, _consts[0]))
	aS = ce + f7
	du = base.I64_trunc_sat_f64_u(base.F64_abs(j))
	*(*int64)(unsafe.Add(a, uint32(aS)+8)) = du
	*(*int32)(unsafe.Add(a, uint32(aS))) = base.F64_lt(j, float64(0))
	if uint64(du) < 4294967296 {
		goto b1
	}
	cf = 2
b2:
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = cf
	cg = ce
	goto b0
b1:
	cf = 1
	goto b2
a0:
	dv = -2243003720663040
	goto a1
}
func Fn453(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var V, c, d, t, l, n, b, u, e, v, o, h, w, x, y, z int32
	var i, f, W, g, X, A, B, Y, C, Z, D, E, aa, F, ab, G int32
	var H, ac, I, ad, p, J, j, K, L, ae, N, af, O int32
	var k, P, Q, R, q, r, ag, s, S, T, U int64
	V = m.G0
	c = V - 16
	m.G0 = c
	d = l1 - l0
	if uint32(d) <= 7 {
		goto a
	}
	t = 1
	l = int32(uint32(d)>>(uint(t)%32))&2147483646 + l0
	n = l + -1
	if uint32(l+t) < uint32(n) {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = 1
	P = 0
	Q = base.I64_extend_i32_u(d)
	e = (64 - base.I32_wrap_i64(base.I64_clz(Q+-1))) & 65535
	if e <= 63 {
		goto c
	}
	q = 0
	r = k << (uint(base.I64_extend_i32_u(e)) % 64)
b:
	*(*int64)(unsafe.Add(a, uint32(c))) = q
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = r
	if b == 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(c)))
	v = b & 3
	o = n
	s = Q
	h = u + b*n
d:
	w = 0
	S = s<<13 ^ s
	T = int64(uint64(S)>>7) ^ S
	U = T<<17 ^ T
	x = base.I32_wrap_i64(U & (ag + 4294967295))
	if uint32(x) < uint32(d) {
		goto e
	}
	y = d
f:
	z = u + (l0+x-y)*b
	if uint32(b) < 4 {
		J = w
		goto g
	}
	i = 0
h:
	f = h + i
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	g = z + i
	X = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(W)
	A = 1
	B = f + A
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	C = g + A
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(Y)
	D = 2
	E = f + D
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	F = g + D
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(aa)
	G = 3
	H = f + G
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	I = g + G
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(ac)
	p = i + 4
	if b&-4 != p {
		i = p
		goto h
	}
	if v == 0 {
		goto i
	}
	J = p
g:
	j = J
	K = v
j:
	L = h + j
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	N = z + j
	af = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(ae)
	O = K + -1
	if O != 0 {
		j = j + 1
		K = O
		goto j
	}
i:
	if base.B2i32(uint32(l) < uint32(o)) == 0 {
		o = o + 1
		s = U
		h = h + b
		goto d
	}
a:
	m.G0 = c + 16
	return
c:
	if e == 0 {
		q = k
		r = P
		goto b
	}
	R = base.I64_extend_i32_u(e)
	q = k << (uint(R) % 64)
	r = int64(uint64(k)>>(uint(base.I64_extend_i32_u(0-e))%64)) | P<<(uint(R)%64)
	goto b
e:
	y = w
	goto f
}
func Fn538(m *base.Module) {
	a := m.M
	var mg, mh, b, a2, er, es, et, mi, eu, ev, ew, cL, ag, cM, ex, ey int32
	var ez, eA, eB, cN, eC, eD, a3, mj, bq, eE, mk, eF, eG, eH, ah, cO int32
	var cP, eI, eJ, eK, eL, cQ, eM, eN, ai, ml, br, cR, eO, a4, bs, bt int32
	var a5, mm, eP, eQ, mn, eR, mo, cS, eS, mp, cT, bu, a6, eT, eU, a7 int32
	var eV, bv, cU, eW, eX, mq, eY, eZ, e0, mr, ms, mt, e1, bw, cV, e2 int32
	var mu, mv, e3, e4, e5, e6, e7, mw, mx, e8, my, aj, e9, mz, fa, fb int32
	var fc, fd, fe, mA, mB, ff, mC, ak, fg, fh, mD, mE, mF, fi, fj, cW int32
	var mG, fk, fl, fm, fn, fo, mH, mI, fp, mJ, al, fq, fr, mK, mL, mM int32
	var mN, fs, cX, ft, mO, fu, fv, fw, fx, fy, mP, mQ, fz, mR, am, fA int32
	var fB, mS, mT, cY, cZ, c0, mU, mV, mW, mX, mY, mZ, fC, fD, fE, fF int32
	var fG, m0, m1, fH, m2, an, fI, fJ, m3, fK, m4, fL, m5, fM, m6, m7 int32
	var m8, fN, m9, fO, fP, na, nb, nc, nd, fQ, ne, fR, nf, fS, ng, nh int32
	var ni, fT, nj, fU, fV, nk, nl, nm, nn, O, ao, c1, no, ap, fW, fX int32
	var c2, np, fY, fZ, f0, c3, f1, f, nq, nr, c4, c5, ns, nt, f2, f3 int32
	var f4, f5, nu, nv, f6, nw, aq, f7, f8, nx, f9, ny, ga, nz, gb, nA int32
	var nB, nC, gc, nD, gd, ge, nE, nF, nG, nH, gf, nI, gg, nJ, gh, nK int32
	var nL, nM, gi, nN, gj, gk, nO, nP, nQ, nR, nS, gl, bx, c6, gm, gn int32
	var nT, gp, gq, gr, nU, nV, c7, gs, by, c8, gt, gu, nW, gv, gw, gx int32
	var nX, nY, gy, c9, nZ, g, gz, n0, gA, gB, gC, gD, bz, bA, da, gE int32
	var gF, n1, gG, gH, n2, gI, gJ, db, bB, n3, gK, gL, gM, bC, ar, gN int32
	var gO, gP, n4, gQ, gR, n5, dc, gS, gT, gU, gV, n6, n7, gW, dd, de int32
	var gX, as, n8, gY, n9, oa, ob, gZ, oc, od, g0, oe, of, g1, bD, g2 int32
	var og, oh, df, g3, oi, bE, g4, dg, g5, at, dh, oj, au, g6, g7, di int32
	var ok, g8, g9, ha, dj, hb, i, av, dk, ol, aw, hc, hd, dl, om, he int32
	var hf, hg, dm, hh, s, hi, on, bF, hj, dn, bG, hk, oo, op, hl, hm int32
	var hn, ho, hp, oq, or, hq, hr, os, ax, hs, ht, bH, bI, a8, ay, hu int32
	var ot, hv, ou, ov, hw, hx, hy, hz, hA, ow, ox, hB, oy, oz, oA, oB int32
	var oC, do, oD, bJ, oE, hC, hD, hE, hF, hG, oF, oG, hH, oH, az, hI int32
	var w, hJ, oI, bK, oJ, hK, dp, dq, bL, hL, dr, a9, oK, oL, hM, oM int32
	var hN, hO, hP, hQ, hR, oN, oO, hS, oP, aA, hT, hU, oQ, ba, bb, hV int32
	var hW, hX, oR, hY, oS, hZ, oT, oU, oV, h0, oW, h1, h2, oX, oY, oZ int32
	var o0, h3, o1, h4, o2, h5, o3, o4, o5, h6, o6, h7, h8, o7, o8, o9 int32
	var pa, pb, pc, aB, ds, pd, aC, h9, ia, dt, pe, ib, ic, id, du, ie int32
	var bM, aD, dv, pf, aE, ig, ih, dw, pg, ii, ij, ik, dx, il, bN, bO int32
	var aF, dy, ph, aG, im, in, dz, pi, io, ip, iq, dA, ir, D, is, bP int32
	var P, bc, bQ, dB, aH, Q, R, S, aI, aJ, T, U, dC, dD, pj, pk int32
	var pl, pm, pn, po, pp, it, pq, iu, pr, iv, ps, pt, pu, iw, pv, ix int32
	var iy, pw, px, iz, iA, py, iB, pz, iC, pA, pB, pC, iD, pD, iE, iF int32
	var pE, bR, iG, dE, iH, iI, pF, dF, iJ, iK, pG, dG, iL, pH, pI, c int32
	var pJ, pK, pL, bS, iM, pM, pN, pO, pP, dH, pQ, V, aK, aL, aM, aN int32
	var aO, bd, be, iN, pR, bT, dI, bU, bV, bf, aP, aQ, bg, bh, aR, aS int32
	var pS, pT, iO, pU, iP, pV, iQ, pW, pX, pY, iR, pZ, iS, iT, p0, iU int32
	var iV, p1, dJ, iW, p2, iX, p3, dK, iY, p4, p5, d, p6, p7, p8, bW int32
	var iZ, p9, qa, qb, qc, dL, qd, qe, qf, bX, dM, bY, bZ, b0, b1, b2 int32
	var dN, dO, i0, dP, dQ, dR, aT, aU, qg, dS, x, bi, y, z, dT, bj int32
	var A, E, F, B, C, qh, qi, i1, i2, i3, i4, i5, i6, qj, qk, i7 int32
	var ql, i8, b3, qm, qn, qo, qp, qq, qr, qs, i9, qt, ja, qu, jb, qv int32
	var qw, qx, jc, qy, jd, je, qz, jf, qA, qB, qC, jg, dU, jh, qD, dV int32
	var ji, jj, qE, dW, jk, qF, qG, e, qH, qI, qJ, b4, jl, qK, qL, qM int32
	var qN, dX, W, X, aV, Y, Z, aW, aX, jm, qO, b5, bk, bl, jn, qP int32
	var jo, qQ, jp, qR, qS, qT, jq, qU, jr, js, qV, qW, jt, qX, ju, qY int32
	var jv, qZ, q0, q1, jw, q2, jx, jy, q3, q4, q5, q6, jz, q7, jA, q8 int32
	var jB, q9, ra, rb, jC, rc, jD, jE, rd, re, rf, rg, rh, ri, rj, rk int32
	var aY, dY, G, b6, b7, H, aa, ab, I, J, rl, rm, rn, jF, jG, jH int32
	var jI, jJ, ro, rp, jK, jL, rq, dZ, jM, rr, jN, b8, jO, rs, rt, ru int32
	var rv, d0, jP, rw, d1, jQ, jR, K, aZ, L, N, bm, bn, jS, rx, ry int32
	var rz, rA, rB, bo, bp, rC, d2, jT, b9, d3, jU, jV, rD, jW, jX, jY int32
	var rE, jZ, d4, j0, ca, d5, j1, j2, rF, j3, j4, j5, rG, cb, j6, cc int32
	var d6, j7, j8, rH, j9, ka, kb, rI, kc, cd, d7, kd, ke, rJ, kf, kg int32
	var kh, rK, ki, ce, d8, kj, kk, rL, kl, km, kn, rM, ko, cf, d9, kp int32
	var kq, rN, kr, ks, kt, rO, ku, cg, ea, kv, kw, rP, kx, ky, kz, rQ int32
	var kA, ch, eb, kB, kC, rR, kD, kE, kF, rS, kG, ci, ec, kH, kI, rT int32
	var kJ, kK, kL, rU, rV, ed, kM, cj, ee, kN, kO, rW, kP, kQ, kR, rX int32
	var kS, kT, ck, ef, kU, kV, rY, kW, kX, kY, rZ, kZ, cl, eg, k0, k1 int32
	var r0, k2, k3, k4, r1, k5, cm, eh, k6, k7, r2, k8, k9, la, r3, lb int32
	var cn, ei, lc, ld, r4, le, lf, lg, r5 int32
	var r6, co, r7, r8, r9, sa, sb, cp, sc, sd, se, sf, lh, li, j, sg int64
	var sh, si, lj, k, sj, sk, sl, lk, l, sm, sn, so, ll, n, sp, sq int64
	var sr, lm, o, ss, st, su, ln, lo, p, sv, sw, sx, lp, lq, lr, sy int64
	var sz, sA, ls, lt, lu, a0, sB, sC, a1, sD, sE, q, sF, sG, sH, lv int64
	var r, sI, sJ, sK, lw, lx, ly, lz, t, cq, sL, lA, sM, sN, sO, lB int64
	var sP, u, cr, sQ, lC, sR, sS, sT, lD, ac, sU, sV, ad, sW, lE, lF int64
	var v, cs, sX, lG, sY, sZ, s0, lH, ae, s1, s2, af, s3, lI, lJ, h int64
	var lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX int64
	var s4, ct, lY, s5, cu, lZ, s6, cv, l0, s7, cw, l1, s8, cx, l2, s9 float64
	var ta, tb, cy, l3, tc, td, te, cz, l4, l5, l6, cA, l7, cB, l8, cC float64
	var l9, tf, cD, ma, tg, th, ti, tj, tk, ej, tl, cE, ek, tm, el, tn float64
	var cF, em, cG, mb, to, mc, cH, en, tp, eo, tq, cI, ep, md, tr, ts float64
	var tt, cJ, me, tu, mf, cK, eq float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = mL, m4, m9, ne, nj, ny, nD, nI, nN, n0, n7, oR, oW, o1, o6, pq
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = pv, py, pD, pU, pZ, qd, qt, qy, qP, qU, qX, q2, q7, rc, rz
	mg = 0
	mh = m.G0
	b = mh - 752
	m.G0 = b
	a2 = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(a2) < 2 {
		a3 = mg
		goto K
	}
	er = a2 + -1
	es = 3
	et = er & es
	mi = 0
	eu = *(*int32)(unsafe.Add(a, _consts[26]))
	if uint32(a2+-2) < uint32(es) {
		ey = mi
		ez = 1
		goto bc
	}
	ev = 0
	ew = ev
	cL = ev
	ag = eu + 32
bd:
	r6 = *(*int64)(unsafe.Add(a, uint32(ag+-24)))
	co = 0
	r7 = *(*int64)(unsafe.Add(a, uint32(ag+-16)))
	r8 = *(*int64)(unsafe.Add(a, uint32(ag+-8)))
	r9 = *(*int64)(unsafe.Add(a, uint32(ag)))
	cM = ew + base.B2i32(r6 != co) + base.B2i32(r7 != co) + base.B2i32(r8 != co) + base.B2i32(r9 != co)
	ex = cL + 4
	if er&-4 != ex {
		ew = cM
		cL = ex
		ag = ag + 32
		goto bd
	}
	if et == 0 {
		a3 = cM
		goto K
	}
	ey = cM
	ez = cL + 5
bc:
	eA = ey
	eB = et
	cN = eu + ez<<3
be:
	sa = *(*int64)(unsafe.Add(a, uint32(cN)))
	eC = eA + base.B2i32(sa != 0)
	eD = eB + -1
	if eD != 0 {
		eA = eC
		eB = eD
		cN = cN + 8
		goto be
	}
	a3 = eC
K:
	mj = 0
	bq = *(*int32)(unsafe.Add(a, _consts[27]))
	if bq == mj {
		ai = a3
		goto L
	}
	eE = bq & 3
	mk = 0
	eF = *(*int32)(unsafe.Add(a, _consts[28]))
	if uint32(bq) < 4 {
		eI = a3
		eJ = mk
		goto bf
	}
	eG = a3
	eH = 0
	ah = eF
bg:
	sb = *(*int64)(unsafe.Add(a, uint32(ah)))
	cp = 0
	sc = *(*int64)(unsafe.Add(a, uint32(ah+8)))
	sd = *(*int64)(unsafe.Add(a, uint32(ah+16)))
	se = *(*int64)(unsafe.Add(a, uint32(ah+24)))
	cO = eG + base.B2i32(sb != cp) + base.B2i32(sc != cp) + base.B2i32(sd != cp) + base.B2i32(se != cp)
	cP = eH + 4
	if bq&-4 != cP {
		eG = cO
		eH = cP
		ah = ah + 32
		goto bg
	}
	if eE == 0 {
		ai = cO
		goto L
	}
	eI = cO
	eJ = cP
bf:
	eK = eI
	eL = eE
	cQ = eF + eJ<<3
bh:
	sf = *(*int64)(unsafe.Add(a, uint32(cQ)))
	eM = eK + base.B2i32(sf != 0)
	eN = eL + -1
	if eN != 0 {
		eK = eM
		eL = eN
		cQ = cQ + 8
		goto bh
	}
	ai = eM
L:
	ml = 0
	br = *(*int32)(unsafe.Add(a, _consts[29]))
	base.MemoryCopy(m, b+224, int32(33810352), int32(512))
	if uint32(a2) < 2 {
		a7 = ml
		goto M
	}
	cR = 0
	eO = a2
	a4 = cR
	bs = cR
	bt = 1
	a5 = cR
bi:
	mm = *(*int32)(unsafe.Add(a, _consts[30]))
	eP = mm + bt
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(eP))))
	if eQ&6 != 2 {
		cT = eO
		bu = a4
		a6 = bs
		eT = a5
		goto bj
	}
	mn = eQ | 4
	*(*uint8)(unsafe.Add(a, uint32(eP))) = uint8(mn)
	if a4 != a5 {
		cS = bs
		eS = a5
		goto bk
	}
	eR = a5<<1 + 64
	mo = Fn470(m, bs, eR<<2)
	a = m.M
	cS = mo
	eS = eR
bk:
	*(*int32)(unsafe.Add(a, uint32(cS+a4<<2))) = bt
	mp = *(*int32)(unsafe.Add(a, _consts[25]))
	cT = mp
	bu = a4 + 1
	a6 = cS
	eT = eS
bj:
	eU = bt + 1
	if uint32(eU) < uint32(cT) {
		eO = cT
		a4 = bu
		bs = a6
		bt = eU
		a5 = eT
		goto bi
	}
	if bu == 0 {
		a7 = a6
		goto M
	}
	lh = 3
	*(*int64)(unsafe.Add(a, _consts[31])) = lh
	*(*int64)(unsafe.Add(a, _consts[32])) = lh
	*(*float64)(unsafe.Add(a, _consts[33])) = base.F64_convert_i32_u(bu)
	*(*float64)(unsafe.Add(a, _consts[34])) = base.F64_convert_i32_u(a6)
	m.Host.Op(m, int32(13), int32(2))
	a = m.M
	a7 = a6
M:
	if a7 == 0 {
		goto N
	}
	li = *(*int64)(unsafe.Add(a, uint32(a7+-8)))
	eV = int32(1) << (uint(base.I32_wrap_i64(li)) % 32)
	bv = a7 - eV
	cU = int32(int64(base.I32_wrap_i64(int64(uint64(li)>>5))) + int64(eV))
	if 32768 < uint32(cU+4) {
		goto bl
	}
	eW = 32 - base.I32_clz(cU+3)
	eX = eW & 65535 << 2
	mq = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(bv+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(eW)&65535)%64))+-4))) = mq
	*(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[35]))) = bv
bm:
	ms = 0
	mt = *(*int32)(unsafe.Add(a, _consts[36]))
	if mt == ms {
		goto bn
	}
	e1 = 0
	bw = b + 224
bo:
	s4 = *(*float64)(unsafe.Add(a, uint32(bw+8)))
	cV = base.I32_trunc_sat_f64_u(s4)
	e2 = *(*int32)(unsafe.Add(a, uint32(bw)))
	switch e2 + -6 {
	case 0, 1, 4:
		goto bp
	case 2:
		goto O
	default:
	}
d:
	fh = e1 + 1
	mD = *(*int32)(unsafe.Add(a, _consts[36]))
	if uint32(fh) < uint32(mD) {
		e1 = fh
		bw = bw + 16
		goto bo
	}
bn:
	mE = 0
	mF = *(*int32)(unsafe.Add(a, _consts[37]))
	if mF == mE {
		goto bq
	}
	fi = 0
	fj = fi
	cW = fi
br:
	mG = *(*int32)(unsafe.Add(a, _consts[38]))
	l = *(*int64)(unsafe.Add(a, uint32(mG+cW)))
	if l == 0 {
		goto P
	}
	if 18444492273895866367 < uint64(l) {
		goto bs
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = l
Q:
	sm = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = sm
	sn = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = sn
	fl = b + 144
	cv = *(*float64)(unsafe.Add(a, uint32(fl)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+8))
	if fm != 4 {
		l0 = cv
		goto bt
	}
	if base.F64_lt(cv, float64(2.251799813685248e+15)) != 0 {
		goto R
	}
	l0 = base.F64_add(cv, float64(-2.251799813685248e+15))
bt:
	fn = 1
	fo = base.I32_trunc_sat_f64_s(l0)
	if fo < fn {
		goto R
	}
	mH = *(*int32)(unsafe.Add(a, _consts[13]))
	if uint32(fo) < uint32(mH) {
		fp = fn
		goto bu
	}
R:
	mI = Fn2039(m, cv, fm)
	a = m.M
	fp = mI
bu:
	if fp != 0 {
		goto P
	}
	mJ = m.G0
	al = mJ - 16
	m.G0 = al
	if uint64(l) < 18444492273895866368 {
		goto S
	}
	if l&4398046511104 == 0 {
		goto bv
	}
	Fn1982(m, al, l)
	a = m.M
	so = *(*int64)(unsafe.Add(a, uint32(al)+8))
	ll = so
bw:
	fq = base.I32_wrap_i64(ll)
	if uint32(fq) < 3 {
		goto S
	}
	s7 = *(*float64)(unsafe.Add(a, uint32(al)))
	Fn2013(m, s7, fq)
	a = m.M
S:
	m.G0 = al + 16
P:
	fr = fj + 1
	mK = *(*int32)(unsafe.Add(a, _consts[37]))
	if uint32(fr) < uint32(mK) {
		fj = fr
		cW = cW + 8
		goto br
	}
bq:
	mL = base.B2i32(uint32(br) <= uint32(ai))
	if uint32(br) <= uint32(ai) {
		goto T
	}
	mM = 0
	mN = *(*int32)(unsafe.Add(a, _consts[27]))
	if mN == mM {
		goto T
	}
	fs = 0
	cX = fs
	ft = fs
bx:
	mO = *(*int32)(unsafe.Add(a, _consts[28]))
	n = *(*int64)(unsafe.Add(a, uint32(mO+cX)))
	if n == 0 {
		goto U
	}
	if 18444492273895866367 < uint64(n) {
		goto by
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = n
V:
	sp = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = sp
	sq = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = sq
	fv = b + 128
	cw = *(*float64)(unsafe.Add(a, uint32(fv)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+8))
	if fw != 4 {
		l1 = cw
		goto bz
	}
	if base.F64_lt(cw, float64(2.251799813685248e+15)) != 0 {
		goto W
	}
	l1 = base.F64_add(cw, float64(-2.251799813685248e+15))
bz:
	fx = 1
	fy = base.I32_trunc_sat_f64_s(l1)
	if fy < fx {
		goto W
	}
	mP = *(*int32)(unsafe.Add(a, _consts[13]))
	if uint32(fy) < uint32(mP) {
		fz = fx
		goto bA
	}
W:
	mQ = Fn2039(m, cw, fw)
	a = m.M
	fz = mQ
bA:
	if fz != 0 {
		goto U
	}
	mR = m.G0
	am = mR - 16
	m.G0 = am
	if uint64(n) < 18444492273895866368 {
		goto X
	}
	if n&4398046511104 == 0 {
		goto bB
	}
	Fn1982(m, am, n)
	a = m.M
	sr = *(*int64)(unsafe.Add(a, uint32(am)+8))
	lm = sr
bC:
	fA = base.I32_wrap_i64(lm)
	if uint32(fA) < 3 {
		goto X
	}
	s8 = *(*float64)(unsafe.Add(a, uint32(am)))
	Fn2013(m, s8, fA)
	a = m.M
X:
	m.G0 = am + 16
U:
	fB = ft + 1
	mS = *(*int32)(unsafe.Add(a, _consts[27]))
	if uint32(fB) < uint32(mS) {
		cX = cX + 8
		ft = fB
		goto bx
	}
T:
	mT = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(mT) < 2 {
		goto l
	}
	cY = 1
	cZ = 4
	c0 = 8
bD:
	if uint32(br) <= uint32(ai) {
		goto e
	}
	mU = *(*int32)(unsafe.Add(a, _consts[30]))
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(mU+cY))))
	if mV != 0 {
		goto bE
	}
	mW = 0
	mX = *(*int32)(unsafe.Add(a, _consts[39]))
	mY = *(*int32)(unsafe.Add(a, uint32(mX+cZ)))
	if mY == mW {
		goto e
	}
bE:
	mZ = *(*int32)(unsafe.Add(a, _consts[26]))
	o = *(*int64)(unsafe.Add(a, uint32(mZ+c0)))
	if o == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(o) {
		goto bF
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = o
Y:
	ss = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ss
	st = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = st
	fD = b + 112
	cx = *(*float64)(unsafe.Add(a, uint32(fD)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+8))
	if fE != 4 {
		l2 = cx
		goto bG
	}
	if base.F64_lt(cx, float64(2.251799813685248e+15)) != 0 {
		goto Z
	}
	l2 = base.F64_add(cx, float64(-2.251799813685248e+15))
bG:
	fF = 1
	fG = base.I32_trunc_sat_f64_s(l2)
	if fG < fF {
		goto Z
	}
	m0 = *(*int32)(unsafe.Add(a, _consts[13]))
	if uint32(fG) < uint32(m0) {
		fH = fF
		goto bH
	}
Z:
	m1 = Fn2039(m, cx, fE)
	a = m.M
	fH = m1
bH:
	if fH != 0 {
		goto e
	}
	m2 = m.G0
	an = m2 - 16
	m.G0 = an
	if uint64(o) < 18444492273895866368 {
		goto aa
	}
	if o&4398046511104 == 0 {
		goto bI
	}
	Fn1982(m, an, o)
	a = m.M
	su = *(*int64)(unsafe.Add(a, uint32(an)+8))
	ln = su
bJ:
	fI = base.I32_wrap_i64(ln)
	if uint32(fI) < 3 {
		goto aa
	}
	s9 = *(*float64)(unsafe.Add(a, uint32(an)))
	Fn2013(m, s9, fI)
	a = m.M
aa:
	m.G0 = an + 16
e:
	fJ = cY + 1
	m3 = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(fJ) < uint32(m3) {
		cY = fJ
		cZ = cZ + 4
		c0 = c0 + 8
		goto bD
	}
l:
	fK = *(*int32)(unsafe.Add(a, _consts[40]))
	if fK < 1 {
		goto bK
	}
	m4 = 0
	fL = fK + -1
	*(*int32)(unsafe.Add(a, _consts[40])) = fL
	m5 = *(*int32)(unsafe.Add(a, _consts[41]))
	fM = m5 + fL<<3
	m6 = *(*int32)(unsafe.Add(a, uint32(fM)))
	m7 = *(*int32)(unsafe.Add(a, uint32(fM)+4))
	Fn2015(m, m6, m7)
	a = m.M
	goto l
N:
	goto bm
bl:
	eY = 16
	eZ = 32 - base.I32_clz(int32(uint32(cU+65543)>>(uint(eY)%32))+-1)
	e0 = eZ & 65535 << 2
	mr = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(bv+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(eZ)&65535)%64))<<(uint(eY)%32)+-4))) = mr
	*(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[42]))) = bv
	goto N
O:
	mz = *(*int32)(unsafe.Add(a, _consts[28]))
	k = *(*int64)(unsafe.Add(a, uint32(mz+cV<<3)))
	if k == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(k) {
		goto bL
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = k
ab:
	sj = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = sj
	sk = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = sk
	fb = b + 160
	cu = *(*float64)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)+8))
	if fc != 4 {
		lZ = cu
		goto bM
	}
	if base.F64_lt(cu, float64(2.251799813685248e+15)) != 0 {
		goto ac
	}
	lZ = base.F64_add(cu, float64(-2.251799813685248e+15))
bM:
	fd = 1
	fe = base.I32_trunc_sat_f64_s(lZ)
	if fe < fd {
		goto ac
	}
	mA = *(*int32)(unsafe.Add(a, _consts[13]))
	if uint32(fe) < uint32(mA) {
		ff = fd
		goto bN
	}
ac:
	mB = Fn2039(m, cu, fc)
	a = m.M
	ff = mB
bN:
	if ff != 0 {
		goto d
	}
	mC = m.G0
	ak = mC - 16
	m.G0 = ak
	if uint64(k) < 18444492273895866368 {
		goto ad
	}
	if k&4398046511104 == 0 {
		goto bO
	}
	Fn1982(m, ak, k)
	a = m.M
	sl = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	lk = sl
bP:
	fg = base.I32_wrap_i64(lk)
	if uint32(fg) < 3 {
		goto ad
	}
	s6 = *(*float64)(unsafe.Add(a, uint32(ak)))
	Fn2013(m, s6, fg)
	a = m.M
ad:
	m.G0 = ak + 16
	goto d
bp:
	mu = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(mu) <= uint32(cV) {
		goto m
	}
	mv = *(*int32)(unsafe.Add(a, _consts[26]))
	j = *(*int64)(unsafe.Add(a, uint32(mv+cV<<3)))
	if j == 0 {
		goto m
	}
	if 18444492273895866367 < uint64(j) {
		goto bQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = j
ae:
	sg = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = sg
	sh = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = sh
	e4 = b + 176
	ct = *(*float64)(unsafe.Add(a, uint32(e4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+8))
	if e5 != 4 {
		lY = ct
		goto bR
	}
	if base.F64_lt(ct, float64(2.251799813685248e+15)) != 0 {
		goto af
	}
	lY = base.F64_add(ct, float64(-2.251799813685248e+15))
bR:
	e6 = 1
	e7 = base.I32_trunc_sat_f64_s(lY)
	if e7 < e6 {
		goto af
	}
	mw = *(*int32)(unsafe.Add(a, _consts[13]))
	if uint32(e7) < uint32(mw) {
		e8 = e6
		goto bS
	}
af:
	mx = Fn2039(m, ct, e5)
	a = m.M
	e8 = mx
bS:
	if e8 != 0 {
		goto m
	}
	my = m.G0
	aj = my - 16
	m.G0 = aj
	if uint64(j) < 18444492273895866368 {
		goto ag
	}
	if j&4398046511104 == 0 {
		goto bT
	}
	Fn1982(m, aj, j)
	a = m.M
	si = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	lj = si
bU:
	e9 = base.I32_wrap_i64(lj)
	if uint32(e9) < 3 {
		goto ag
	}
	s5 = *(*float64)(unsafe.Add(a, uint32(aj)))
	Fn2013(m, s5, e9)
	a = m.M
ag:
	m.G0 = aj + 16
m:
	if e2 != 8 {
		goto d
	}
	goto O
bQ:
	if j&4398046511104 != 0 {
		e3 = b + 736
		*(*int64)(unsafe.Add(a, uint32(e3)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(e3))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto ae
bT:
	*(*float64)(unsafe.Add(a, uint32(aj))) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	lj = int64(uint64(j)>>43) & 255
	goto bU
bL:
	if k&4398046511104 != 0 {
		fa = b + 736
		*(*int64)(unsafe.Add(a, uint32(fa)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(fa))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(k)), float64(2.251799813685248e+15))
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(k)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	goto ab
bO:
	*(*float64)(unsafe.Add(a, uint32(ak))) = base.F64_convert_i32_u(base.I32_wrap_i64(k))
	lk = int64(uint64(k)>>43) & 255
	goto bP
bs:
	if l&4398046511104 != 0 {
		fk = b + 736
		*(*int64)(unsafe.Add(a, uint32(fk)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(fk))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l)), float64(2.251799813685248e+15))
		goto Q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(l)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	goto Q
bv:
	*(*float64)(unsafe.Add(a, uint32(al))) = base.F64_convert_i32_u(base.I32_wrap_i64(l))
	ll = int64(uint64(l)>>43) & 255
	goto bw
by:
	if n&4398046511104 != 0 {
		fu = b + 736
		*(*int64)(unsafe.Add(a, uint32(fu)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(fu))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(n)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	goto V
bB:
	*(*float64)(unsafe.Add(a, uint32(am))) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	lm = int64(uint64(n)>>43) & 255
	goto bC
bF:
	if o&4398046511104 != 0 {
		fC = b + 736
		*(*int64)(unsafe.Add(a, uint32(fC)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(fC))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(o)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto Y
bI:
	*(*float64)(unsafe.Add(a, uint32(an))) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	ln = int64(uint64(o)>>43) & 255
	goto bJ
bV:
	nb = Fn2060(m)
	a = m.M
	nc = *(*int32)(unsafe.Add(a, _consts[43]))
	nd = Fn2053(m, nc)
	a = m.M
	if nb|nd == 0 {
		goto ah
	}
n:
	fQ = *(*int32)(unsafe.Add(a, _consts[40]))
	if fQ < 1 {
		goto bW
	}
	ne = 0
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, _consts[40])) = fR
	nf = *(*int32)(unsafe.Add(a, _consts[41]))
	fS = nf + fR<<3
	ng = *(*int32)(unsafe.Add(a, uint32(fS)))
	nh = *(*int32)(unsafe.Add(a, uint32(fS)+4))
	Fn2015(m, ng, nh)
	a = m.M
	goto n
bK:
	m8 = 0
	fN = *(*int32)(unsafe.Add(a, _consts[44]))
	if fN == m8 {
		goto bV
	}
	m9 = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = fN + -1
	fO = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = (fO + 1) & 15
	fP = fO << 4
	ta = *(*float64)(unsafe.Add(a, uint32(fP)+uint32(_consts[46])))
	na = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[47])))
	Fn2016(m, ta, na)
	a = m.M
	goto l
ah:
	O = *(*int32)(unsafe.Add(a, _consts[25]))
	lo = base.I64_extend_i32_u(O) * base.I64_extend_i32_u(int32(1))
	if base.I32_wrap_i64(int64(uint64(lo)>>32)) != 0 {
		goto bX
	}
	ao = base.I32_wrap_i64(lo)
	c1 = Fn468(m, ao+16, 4)
	a = m.M
	if c1 != 0 {
		goto bY
	}
bX:
	no = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = 48
	f = no
o:
	if uint32(br) <= uint32(ai) {
		goto bZ
	}
	nq = Fn539(m, f)
	a = m.M
	if nq == 0 {
		goto ai
	}
b0:
	nr = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(nr) < 2 {
		goto p
	}
	c4 = 1
	c5 = 8
b1:
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(f+c4))))
	if ns == 0 {
		goto q
	}
	nt = *(*int32)(unsafe.Add(a, _consts[26]))
	p = *(*int64)(unsafe.Add(a, uint32(nt+c5)))
	if p == 0 {
		goto q
	}
	if 18444492273895866367 < uint64(p) {
		goto b2
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = p
aj:
	sv = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = sv
	sw = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b))) = sw
	cy = *(*float64)(unsafe.Add(a, uint32(b)))
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if f3 != 4 {
		l3 = cy
		goto b3
	}
	if base.F64_lt(cy, float64(2.251799813685248e+15)) != 0 {
		goto ak
	}
	l3 = base.F64_add(cy, float64(-2.251799813685248e+15))
b3:
	f4 = 1
	f5 = base.I32_trunc_sat_f64_s(l3)
	if f5 < f4 {
		goto ak
	}
	nu = *(*int32)(unsafe.Add(a, _consts[13]))
	if uint32(f5) < uint32(nu) {
		f6 = f4
		goto b4
	}
ak:
	nv = Fn2039(m, cy, f3)
	a = m.M
	f6 = nv
b4:
	if f6 != 0 {
		goto q
	}
	nw = m.G0
	aq = nw - 16
	m.G0 = aq
	if uint64(p) < 18444492273895866368 {
		goto al
	}
	if p&4398046511104 == 0 {
		goto b5
	}
	Fn1982(m, aq, p)
	a = m.M
	sx = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	lp = sx
b6:
	f7 = base.I32_wrap_i64(lp)
	if uint32(f7) < 3 {
		goto al
	}
	tc = *(*float64)(unsafe.Add(a, uint32(aq)))
	Fn2013(m, tc, f7)
	a = m.M
al:
	m.G0 = aq + 16
q:
	f8 = c4 + 1
	nx = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(f8) < uint32(nx) {
		c4 = f8
		c5 = c5 + 8
		goto b1
	}
p:
	f9 = *(*int32)(unsafe.Add(a, _consts[40]))
	if f9 < 1 {
		goto b7
	}
	ny = 0
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, _consts[40])) = ga
	nz = *(*int32)(unsafe.Add(a, _consts[41]))
	gb = nz + ga<<3
	nA = *(*int32)(unsafe.Add(a, uint32(gb)))
	nB = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	Fn2015(m, nA, nB)
	a = m.M
	goto p
b8:
	nl = Fn2060(m)
	a = m.M
	nm = *(*int32)(unsafe.Add(a, _consts[43]))
	nn = Fn2053(m, nm)
	a = m.M
	if nl|nn != 0 {
		goto n
	}
	goto ah
bW:
	ni = 0
	fT = *(*int32)(unsafe.Add(a, _consts[44]))
	if fT == ni {
		goto b8
	}
	nj = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = fT + -1
	fU = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = (fU + 1) & 15
	fV = fU << 4
	tb = *(*float64)(unsafe.Add(a, uint32(fV)+uint32(_consts[46])))
	nk = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[47])))
	Fn2016(m, tb, nk)
	a = m.M
	goto n
bY:
	*(*int64)(unsafe.Add(a, uint32(c1)+8)) = base.I64_extend_i32_u(ao)<<5 | 4
	ap = c1 + 16
	if ao == 0 {
		f = ap
		goto o
	}
	fW = ao & 7
	if fW == 0 {
		f0 = ap
		goto b9
	}
	fX = fW
	c2 = ap
ca:
	np = 0
	*(*uint8)(unsafe.Add(a, uint32(c2))) = uint8(np)
	fY = c2 + 1
	fZ = fX + -1
	if fZ != 0 {
		fX = fZ
		c2 = fY
		goto ca
	}
	f0 = fY
b9:
	if uint32(ao) < 8 {
		f = ap
		goto o
	}
	c3 = f0
cb:
	*(*int64)(unsafe.Add(a, uint32(c3))) = 0
	f1 = c3 + 8
	if f1 != ap+ao {
		c3 = f1
		goto cb
	}
	f = ap
	goto o
am:
	m.G0 = b + 752
	return
bZ:
	gy = O << 2
	c9 = Fn468(m, gy+16, 4)
	a = m.M
	if c9 == 0 {
		goto cc
	}
	*(*int64)(unsafe.Add(a, uint32(c9)+8)) = base.I64_extend_i32_u(gy)<<5 | 4
	g = c9 + 16
cd:
	if O == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = -4
	gz = 1
	if O == gz {
		goto r
	}
	n0 = 0
	gA = *(*int32)(unsafe.Add(a, _consts[26]))
	gB = *(*int32)(unsafe.Add(a, _consts[30]))
	if O == 2 {
		bB = gz
		goto ce
	}
	gC = O + -1
	gD = 1
	bz = g + 8
	bA = gA + 16
	da = gD
cf:
	gE = -4
	gF = gB + da
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(gF))))
	if n1&2 != 0 {
		gH = gE
		goto cg
	}
	sy = *(*int64)(unsafe.Add(a, uint32(bA+-8)))
	if sy == 0 {
		goto ch
	}
	gG = 0
ci:
	gH = gG
cg:
	*(*int32)(unsafe.Add(a, uint32(bz+-4))) = gH
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(gF+1))))
	if n2&2 != 0 {
		gJ = gE
		goto cj
	}
	sz = *(*int64)(unsafe.Add(a, uint32(bA)))
	if sz == 0 {
		goto ck
	}
	gI = 0
cl:
	gJ = gI
cj:
	*(*int32)(unsafe.Add(a, uint32(bz))) = gJ
	db = da + 2
	if 0-gC&-2+db != 1 {
		bz = bz + 8
		bA = bA + 16
		da = db
		goto cf
	}
	if gC&gD == 0 {
		goto r
	}
	bB = db
ce:
	n3 = int32(*(*uint8)(unsafe.Add(a, uint32(gB+bB))))
	if n3&2 != 0 {
		gL = -4
		goto cm
	}
	sA = *(*int64)(unsafe.Add(a, uint32(gA+bB<<3)))
	if sA == 0 {
		goto cn
	}
	gK = 0
co:
	gL = gK
cm:
	*(*int32)(unsafe.Add(a, uint32(g+bB<<2))) = gL
r:
	cz = base.F64_convert_i32_u(O)
	gM = 0
	bC = *(*int32)(unsafe.Add(a, _consts[36]))
	if bC == gM {
		goto b
	}
	if bC == 1 {
		gS = gM
		goto cp
	}
	ar = b + 224
	gN = 0
cq:
	gO = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 10 < uint32(gO) {
		goto f
	}
	if int32(1)<<(uint(gO)%32)&1216 == 0 {
		goto f
	}
	l4 = *(*float64)(unsafe.Add(a, uint32(ar+8)))
	if base.F64_lt(l4, cz) == 0 {
		goto f
	}
	gP = g + base.I32_trunc_sat_f64_u(l4)<<2
	n4 = *(*int32)(unsafe.Add(a, uint32(gP)))
	if n4 != -2 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(gP))) = -4
f:
	gQ = *(*int32)(unsafe.Add(a, uint32(ar+16)))
	if 10 < uint32(gQ) {
		goto g
	}
	if int32(1)<<(uint(gQ)%32)&1216 == 0 {
		goto g
	}
	l5 = *(*float64)(unsafe.Add(a, uint32(ar+24)))
	if base.F64_lt(l5, cz) == 0 {
		goto g
	}
	gR = g + base.I32_trunc_sat_f64_u(l5)<<2
	n5 = *(*int32)(unsafe.Add(a, uint32(gR)))
	if n5 != -2 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(gR))) = -4
g:
	dc = gN + 2
	if bC&-2 != dc {
		ar = ar + 32
		gN = dc
		goto cq
	}
	if bC&1 == 0 {
		goto b
	}
	gS = dc
cp:
	gT = b + 224 + gS<<4
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 10 < uint32(gU) {
		goto b
	}
	if int32(1)<<(uint(gU)%32)&1216 == 0 {
		goto b
	}
	l6 = *(*float64)(unsafe.Add(a, uint32(gT)+8))
	if base.F64_lt(l6, cz) == 0 {
		goto b
	}
	gV = g + base.I32_trunc_sat_f64_u(l6)<<2
	n6 = *(*int32)(unsafe.Add(a, uint32(gV)))
	if n6 != -2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(gV))) = -4
b:
	*(*float64)(unsafe.Add(a, _consts[33])) = cz
	ls = 3
	*(*int64)(unsafe.Add(a, _consts[31])) = ls
	n7 = 0
	*(*int64)(unsafe.Add(a, _consts[32])) = ls
	*(*float64)(unsafe.Add(a, _consts[34])) = base.F64_convert_i32_u(g)
	gW = 2
	m.Host.Op(m, int32(14), gW)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(dd) < uint32(gW) {
		dg = dd
		goto cr
	}
	de = g + 4
	gX = dd
	as = 1
cs:
	n8 = *(*int32)(unsafe.Add(a, uint32(de)))
	if n8 != -3 {
		bE = gX
		goto ct
	}
	gY = 0
	n9 = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int64)(unsafe.Add(a, uint32(n9+as<<3))) = 0
	oa = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*uint8)(unsafe.Add(a, uint32(oa+as))) = uint8(gY)
	ob = *(*int32)(unsafe.Add(a, _consts[39]))
	gZ = ob + as<<2
	oc = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if oc == gY {
		goto cu
	}
	od = 0
	g0 = *(*int32)(unsafe.Add(a, _consts[27]))
	if g0 == od {
		goto cv
	}
	oe = 0
	of = *(*int32)(unsafe.Add(a, _consts[49]))
	g1 = g0
	bD = of
	g2 = oe
cw:
	og = *(*int32)(unsafe.Add(a, uint32(bD)))
	if og != as {
		df = g1
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = -1
	oh = *(*int32)(unsafe.Add(a, _consts[27]))
	df = oh
cx:
	g3 = g2 + 1
	if uint32(g3) < uint32(df) {
		g1 = df
		bD = bD + 4
		g2 = g3
		goto cw
	}
cv:
	*(*int32)(unsafe.Add(a, uint32(gZ))) = 0
cu:
	oi = *(*int32)(unsafe.Add(a, _consts[25]))
	bE = oi
ct:
	g4 = as + 1
	if uint32(g4) < uint32(bE) {
		de = de + 4
		gX = bE
		as = g4
		goto cs
	}
	dg = bE
cr:
	g5 = 4
	lt = base.I64_extend_i32_u(dg+1) * base.I64_extend_i32_u(g5)
	if base.I32_wrap_i64(int64(uint64(lt)>>32)) != 0 {
		goto cy
	}
	at = base.I32_wrap_i64(lt)
	dh = Fn468(m, at+16, 4)
	a = m.M
	if dh != 0 {
		goto cz
	}
cy:
	oj = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = 48
	i = oj
s:
	lu = base.I64_extend_i32_u(dg) * base.I64_extend_i32_u(int32(1))
	if base.I32_wrap_i64(int64(uint64(lu)>>32)) != 0 {
		goto cA
	}
	av = base.I32_wrap_i64(lu)
	dk = Fn468(m, av+16, 4)
	a = m.M
	if dk != 0 {
		goto cB
	}
cA:
	ol = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = 48
	s = ol
h:
	hi = Fn539(m, f)
	a = m.M
	on = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(on) < 2 {
		bK = hi
		goto an
	}
	bF = g + g5
	hj = 1
	dn = 8
	bG = hi
cC:
	hk = *(*int32)(unsafe.Add(a, uint32(bF)))
	if hk < 1 {
		ax = bG
		goto t
	}
	oo = *(*int32)(unsafe.Add(a, uint32(i+hk<<2)))
	if oo != 0 {
		ax = bG
		goto t
	}
	op = *(*int32)(unsafe.Add(a, _consts[26]))
	a0 = *(*int64)(unsafe.Add(a, uint32(op+dn)))
	if 18444492273895866367 < uint64(a0) {
		goto cD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a0
ao:
	sB = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = sB
	sC = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = sC
	hm = b + 96
	cA = *(*float64)(unsafe.Add(a, uint32(hm)))
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+8))
	if hn != 4 {
		l7 = cA
		goto cE
	}
	if base.F64_lt(cA, float64(2.251799813685248e+15)) != 0 {
		goto ap
	}
	l7 = base.F64_add(cA, float64(-2.251799813685248e+15))
cE:
	ho = 1
	hp = base.I32_trunc_sat_f64_s(l7)
	if hp < ho {
		goto ap
	}
	oq = *(*int32)(unsafe.Add(a, _consts[13]))
	if uint32(hp) < uint32(oq) {
		hq = ho
		goto cF
	}
ap:
	or = Fn2039(m, cA, hn)
	a = m.M
	hq = or
cF:
	if hq == 0 {
		ax = bG
		goto t
	}
	hr = 1
	os = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(i+os<<2))) = hr
	ax = hr
t:
	hs = hj + 1
	ht = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(hs) < uint32(ht) {
		bF = bF + 4
		hj = hs
		dn = dn + 8
		bG = ax
		goto cC
	}
	if uint32(ht) < 2 {
		bK = ax
		goto an
	}
	bH = 4
	bI = 8
	a8 = 1
	ay = ax
cG:
	hu = g + bH
	ot = *(*int32)(unsafe.Add(a, uint32(hu)))
	if ot < -1 {
		w = ay
		goto a
	}
	hv = s + a8
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(hv))))
	if ou != 0 {
		w = ay
		goto a
	}
	ov = *(*int32)(unsafe.Add(a, _consts[26]))
	a1 = *(*int64)(unsafe.Add(a, uint32(ov+bI)))
	if 18444492273895866367 < uint64(a1) {
		goto cH
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = a1
aq:
	sD = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = sD
	sE = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = sE
	hx = b + 80
	cB = *(*float64)(unsafe.Add(a, uint32(hx)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+8))
	if hy != 4 {
		l8 = cB
		goto cI
	}
	if base.F64_lt(cB, float64(2.251799813685248e+15)) != 0 {
		goto ar
	}
	l8 = base.F64_add(cB, float64(-2.251799813685248e+15))
cI:
	hz = 1
	hA = base.I32_trunc_sat_f64_s(l8)
	if hA < hz {
		goto ar
	}
	ow = *(*int32)(unsafe.Add(a, _consts[13]))
	if uint32(hA) < uint32(ow) {
		hB = hz
		goto cJ
	}
ar:
	ox = Fn2039(m, cB, hy)
	a = m.M
	hB = ox
cJ:
	if hB != 0 {
		goto as
	}
	oy = *(*int32)(unsafe.Add(a, _consts[30]))
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(oy+a8))))
	if oz&1 != 0 {
		goto at
	}
	oA = *(*int32)(unsafe.Add(a, _consts[39]))
	oB = *(*int32)(unsafe.Add(a, uint32(oA+bH)))
	if oB != 0 {
		goto at
	}
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(f+a8))))
	if oC == 0 {
		w = ay
		goto a
	}
at:
	do = *(*int32)(unsafe.Add(a, uint32(hu)))
	if do == 0 {
		goto as
	}
	if do < 1 {
		w = ay
		goto a
	}
	oD = *(*int32)(unsafe.Add(a, uint32(i+do<<2)))
	if oD == 0 {
		w = ay
		goto a
	}
as:
	bJ = 1
	*(*uint8)(unsafe.Add(a, uint32(hv))) = uint8(bJ)
	oE = *(*int32)(unsafe.Add(a, _consts[26]))
	q = *(*int64)(unsafe.Add(a, uint32(oE+bI)))
	if q == 0 {
		w = bJ
		goto a
	}
	if 18444492273895866367 < uint64(q) {
		goto cK
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = q
au:
	sF = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = sF
	sG = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = sG
	hD = b + 64
	cC = *(*float64)(unsafe.Add(a, uint32(hD)))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+8))
	if hE != 4 {
		l9 = cC
		goto cL
	}
	if base.F64_lt(cC, float64(2.251799813685248e+15)) != 0 {
		goto av
	}
	l9 = base.F64_add(cC, float64(-2.251799813685248e+15))
cL:
	hF = 1
	hG = base.I32_trunc_sat_f64_s(l9)
	if hG < hF {
		goto av
	}
	oF = *(*int32)(unsafe.Add(a, _consts[13]))
	if uint32(hG) < uint32(oF) {
		hH = hF
		goto cM
	}
av:
	oG = Fn2039(m, cC, hE)
	a = m.M
	hH = oG
cM:
	if hH != 0 {
		w = bJ
		goto a
	}
	oH = m.G0
	az = oH - 16
	m.G0 = az
	if uint64(q) < 18444492273895866368 {
		goto aw
	}
	if q&4398046511104 == 0 {
		goto cN
	}
	Fn1982(m, az, q)
	a = m.M
	sH = *(*int64)(unsafe.Add(a, uint32(az)+8))
	lv = sH
cO:
	hI = base.I32_wrap_i64(lv)
	if uint32(hI) < 3 {
		goto aw
	}
	tf = *(*float64)(unsafe.Add(a, uint32(az)))
	Fn2013(m, tf, hI)
	a = m.M
aw:
	m.G0 = az + 16
	w = bJ
a:
	hJ = a8 + 1
	oI = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(hJ) < uint32(oI) {
		bH = bH + 4
		bI = bI + 8
		a8 = hJ
		ay = w
		goto cG
	}
	bK = w
an:
	oJ = 0
	hK = *(*int32)(unsafe.Add(a, _consts[27]))
	if hK == oJ {
		hW = bK
		goto u
	}
	dp = 0
	dq = dp
	bL = hK
	hL = dp
	dr = dp
	a9 = bK
cP:
	oK = *(*int32)(unsafe.Add(a, _consts[28]))
	r = *(*int64)(unsafe.Add(a, uint32(oK+dq)))
	if r == 0 {
		ba = bL
		bb = a9
		goto v
	}
	oL = *(*int32)(unsafe.Add(a, _consts[49]))
	hM = *(*int32)(unsafe.Add(a, uint32(oL+dr)))
	if hM < 1 {
		ba = bL
		bb = a9
		goto v
	}
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(s+hM))))
	if oM == 0 {
		ba = bL
		bb = a9
		goto v
	}
	if 18444492273895866367 < uint64(r) {
		goto cQ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = r
ax:
	sI = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = sI
	sJ = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = sJ
	hO = b + 48
	cD = *(*float64)(unsafe.Add(a, uint32(hO)))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+8))
	if hP != 4 {
		ma = cD
		goto cR
	}
	if base.F64_lt(cD, float64(2.251799813685248e+15)) != 0 {
		goto ay
	}
	ma = base.F64_add(cD, float64(-2.251799813685248e+15))
cR:
	hQ = 1
	hR = base.I32_trunc_sat_f64_s(ma)
	if hR < hQ {
		goto ay
	}
	oN = *(*int32)(unsafe.Add(a, _consts[13]))
	if uint32(hR) < uint32(oN) {
		hS = hQ
		goto cS
	}
ay:
	oO = Fn2039(m, cD, hP)
	a = m.M
	hS = oO
cS:
	if hS != 0 {
		hU = a9
		goto cT
	}
	oP = m.G0
	aA = oP - 16
	m.G0 = aA
	if uint64(r) < 18444492273895866368 {
		goto az
	}
	if r&4398046511104 == 0 {
		goto cU
	}
	Fn1982(m, aA, r)
	a = m.M
	sK = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	lw = sK
cV:
	hT = base.I32_wrap_i64(lw)
	if uint32(hT) < 3 {
		goto az
	}
	tg = *(*float64)(unsafe.Add(a, uint32(aA)))
	Fn2013(m, tg, hT)
	a = m.M
az:
	m.G0 = aA + 16
	hU = 1
cT:
	oQ = *(*int32)(unsafe.Add(a, _consts[27]))
	ba = oQ
	bb = hU
v:
	hV = hL + 1
	if uint32(hV) < uint32(ba) {
		dq = dq + 8
		bL = ba
		hL = hV
		dr = dr + 4
		a9 = bb
		goto cP
	}
	hW = bb
u:
	hX = *(*int32)(unsafe.Add(a, _consts[40]))
	if hX < 1 {
		goto cW
	}
	oR = 0
	hY = hX + -1
	*(*int32)(unsafe.Add(a, _consts[40])) = hY
	oS = *(*int32)(unsafe.Add(a, _consts[41]))
	hZ = oS + hY<<3
	oT = *(*int32)(unsafe.Add(a, uint32(hZ)))
	oU = *(*int32)(unsafe.Add(a, uint32(hZ)+4))
	Fn2015(m, oT, oU)
	a = m.M
	goto u
ai:
	if f == 0 {
		goto aA
	}
	lq = *(*int64)(unsafe.Add(a, uint32(f+-8)))
	gl = int32(1) << (uint(base.I32_wrap_i64(lq)) % 32)
	bx = f - gl
	c6 = int32(int64(base.I32_wrap_i64(int64(uint64(lq)>>5))) + int64(gl))
	if 32768 < uint32(c6+4) {
		goto cX
	}
	gm = 32 - base.I32_clz(c6+3)
	gn = gm & 65535 << 2
	nT = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(bx+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(gm)&65535)%64))+-4))) = nT
	*(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[35]))) = bx
cY:
	nV = 0
	c7 = *(*int32)(unsafe.Add(a, _consts[50]))
	if c7 == nV {
		goto aB
	}
	lr = *(*int64)(unsafe.Add(a, uint32(c7+-8)))
	gs = int32(1) << (uint(base.I32_wrap_i64(lr)) % 32)
	by = c7 - gs
	c8 = int32(int64(base.I32_wrap_i64(int64(uint64(lr)>>5))) + int64(gs))
	if 32768 < uint32(c8+4) {
		goto cZ
	}
	gt = 32 - base.I32_clz(c8+3)
	gu = gt & 65535 << 2
	nW = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(by+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(gt)&65535)%64))+-4))) = nW
	*(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[35]))) = by
c0:
	nY = 0
	*(*int32)(unsafe.Add(a, _consts[50])) = nY
	goto am
b2:
	if p&4398046511104 != 0 {
		f2 = b + 736
		*(*int64)(unsafe.Add(a, uint32(f2)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(f2))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(p)), float64(2.251799813685248e+15))
		goto aj
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(p)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	goto aj
b5:
	*(*float64)(unsafe.Add(a, uint32(aq))) = base.F64_convert_i32_u(base.I32_wrap_i64(p))
	lp = int64(uint64(p)>>43) & 255
	goto b6
c1:
	nF = Fn2060(m)
	a = m.M
	nG = *(*int32)(unsafe.Add(a, _consts[43]))
	nH = Fn2053(m, nG)
	a = m.M
	if nF|nH == 0 {
		goto aC
	}
w:
	gf = *(*int32)(unsafe.Add(a, _consts[40]))
	if gf < 1 {
		goto c2
	}
	nI = 0
	gg = gf + -1
	*(*int32)(unsafe.Add(a, _consts[40])) = gg
	nJ = *(*int32)(unsafe.Add(a, _consts[41]))
	gh = nJ + gg<<3
	nK = *(*int32)(unsafe.Add(a, uint32(gh)))
	nL = *(*int32)(unsafe.Add(a, uint32(gh)+4))
	Fn2015(m, nK, nL)
	a = m.M
	goto w
b7:
	nC = 0
	gc = *(*int32)(unsafe.Add(a, _consts[44]))
	if gc == nC {
		goto c1
	}
	nD = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = gc + -1
	gd = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = (gd + 1) & 15
	ge = gd << 4
	td = *(*float64)(unsafe.Add(a, uint32(ge)+uint32(_consts[46])))
	nE = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[47])))
	Fn2016(m, td, nE)
	a = m.M
	goto p
aC:
	nS = Fn539(m, f)
	a = m.M
	if nS != 0 {
		goto b0
	}
	goto ai
c3:
	nP = Fn2060(m)
	a = m.M
	nQ = *(*int32)(unsafe.Add(a, _consts[43]))
	nR = Fn2053(m, nQ)
	a = m.M
	if nP|nR != 0 {
		goto w
	}
	goto aC
c2:
	nM = 0
	gi = *(*int32)(unsafe.Add(a, _consts[44]))
	if gi == nM {
		goto c3
	}
	nN = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = gi + -1
	gj = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = (gj + 1) & 15
	gk = gj << 4
	te = *(*float64)(unsafe.Add(a, uint32(gk)+uint32(_consts[46])))
	nO = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[47])))
	Fn2016(m, te, nO)
	a = m.M
	goto w
aA:
	goto cY
cX:
	gp = 16
	gq = 32 - base.I32_clz(int32(uint32(c6+65543)>>(uint(gp)%32))+-1)
	gr = gq & 65535 << 2
	nU = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(bx+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(gq)&65535)%64))<<(uint(gp)%32)+-4))) = nU
	*(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[42]))) = bx
	goto aA
aB:
	goto c0
cZ:
	gv = 16
	gw = 32 - base.I32_clz(int32(uint32(c8+65543)>>(uint(gv)%32))+-1)
	gx = gw & 65535 << 2
	nX = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(by+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(gw)&65535)%64))<<(uint(gv)%32)+-4))) = nX
	*(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[42]))) = by
	goto aB
cc:
	nZ = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = 48
	g = nZ
	goto cd
ch:
	gG = -2
	goto ci
ck:
	gI = -2
	goto cl
cn:
	gK = -2
	goto co
cz:
	*(*int64)(unsafe.Add(a, uint32(dh)+8)) = base.I64_extend_i32_u(at)<<5 | 4
	au = dh + 16
	if at == 0 {
		i = au
		goto s
	}
	g6 = at & 7
	if g6 == 0 {
		ha = au
		goto c4
	}
	g7 = g6
	di = au
c5:
	ok = 0
	*(*uint8)(unsafe.Add(a, uint32(di))) = uint8(ok)
	g8 = di + 1
	g9 = g7 + -1
	if g9 != 0 {
		g7 = g9
		di = g8
		goto c5
	}
	ha = g8
c4:
	if uint32(at) < 8 {
		i = au
		goto s
	}
	dj = ha
c6:
	*(*int64)(unsafe.Add(a, uint32(dj))) = 0
	hb = dj + 8
	if hb != au+at {
		dj = hb
		goto c6
	}
	i = au
	goto s
cB:
	*(*int64)(unsafe.Add(a, uint32(dk)+8)) = base.I64_extend_i32_u(av)<<5 | 4
	aw = dk + 16
	if av == 0 {
		s = aw
		goto h
	}
	hc = av & 7
	if hc == 0 {
		hg = aw
		goto c7
	}
	hd = hc
	dl = aw
c8:
	om = 0
	*(*uint8)(unsafe.Add(a, uint32(dl))) = uint8(om)
	he = dl + 1
	hf = hd + -1
	if hf != 0 {
		hd = hf
		dl = he
		goto c8
	}
	hg = he
c7:
	if uint32(av) < 8 {
		s = aw
		goto h
	}
	dm = hg
c9:
	*(*int64)(unsafe.Add(a, uint32(dm))) = 0
	hh = dm + 8
	if hh != aw+av {
		dm = hh
		goto c9
	}
	s = aw
	goto h
da:
	pb = 0
	pc = *(*int32)(unsafe.Add(a, _consts[51]))
	lx = base.I64_extend_i32_u(int32(uint32(pc)>>4)+1) * base.I64_extend_i32_u(int32(2))
	if base.I32_wrap_i64(int64(uint64(lx)>>32)) != 0 {
		goto db
	}
	aB = base.I32_wrap_i64(lx)
	ds = Fn468(m, aB+16, 4)
	a = m.M
	if ds != 0 {
		goto dc
	}
db:
	pd = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = 48
	bM = pd
x:
	*(*int32)(unsafe.Add(a, _consts[52])) = bM
	ly = base.I64_extend_i32_u(int32(65001)) * base.I64_extend_i32_u(int32(4))
	if base.I32_wrap_i64(int64(uint64(ly)>>32)) != 0 {
		goto dd
	}
	aD = base.I32_wrap_i64(ly)
	dv = Fn468(m, aD+16, 4)
	a = m.M
	if dv != 0 {
		goto de
	}
dd:
	pf = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = 48
	bN = pf
y:
	*(*int32)(unsafe.Add(a, _consts[53])) = bN
	bO = *(*int32)(unsafe.Add(a, _consts[25]))
	lz = base.I64_extend_i32_u(bO) * base.I64_extend_i32_u(int32(4))
	if base.I32_wrap_i64(int64(uint64(lz)>>32)) != 0 {
		goto df
	}
	aF = base.I32_wrap_i64(lz)
	dy = Fn468(m, aF+16, 4)
	a = m.M
	if dy != 0 {
		goto dg
	}
df:
	ph = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = 48
	D = ph
z:
	is = bO<<2 + 4
	if is == 0 {
		goto dh
	}
	base.MemoryFill(m, i, int32(0), is)
dh:
	bP = 0
	if uint32(bO) < 2 {
		dP = bP
		dQ = bP
		dR = bP
		aT = pb
		aU = bP
		goto A
	}
	P = 0
	bc = 4
	bQ = bO
	dB = 8
	aH = 1
	Q = P
	R = P
	S = P
	aI = P
	aJ = P
	T = P
	U = P
di:
	dC = g + bc
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	if dD < -1 {
		V = bQ
		aK = Q
		aL = R
		aM = S
		aN = aI
		aO = aJ
		bd = T
		be = U
		goto i
	}
	pj = int32(*(*uint8)(unsafe.Add(a, uint32(s+aH))))
	if pj != 0 {
		V = bQ
		aK = Q
		aL = R
		aM = S
		aN = aI
		aO = aJ
		bd = T
		be = U
		goto i
	}
	pk = *(*int32)(unsafe.Add(a, _consts[30]))
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(pk+aH))))
	if pl&1 != 0 {
		goto aD
	}
	pm = *(*int32)(unsafe.Add(a, _consts[39]))
	pn = *(*int32)(unsafe.Add(a, uint32(pm+bc)))
	if pn != 0 {
		goto aD
	}
	po = int32(*(*uint8)(unsafe.Add(a, uint32(f+aH))))
	if po == 0 {
		V = bQ
		aK = Q
		aL = R
		aM = S
		aN = aI
		aO = aJ
		bd = T
		be = U
		goto i
	}
aD:
	if dD < 1 {
		goto j
	}
	pp = *(*int32)(unsafe.Add(a, uint32(i+dD<<2)))
	if pp == 0 {
		goto j
	}
aE:
	it = *(*int32)(unsafe.Add(a, _consts[40]))
	if it < 1 {
		goto dj
	}
	pq = 0
	iu = it + -1
	*(*int32)(unsafe.Add(a, _consts[40])) = iu
	pr = *(*int32)(unsafe.Add(a, _consts[41]))
	iv = pr + iu<<3
	ps = *(*int32)(unsafe.Add(a, uint32(iv)))
	pt = *(*int32)(unsafe.Add(a, uint32(iv)+4))
	Fn2015(m, ps, pt)
	a = m.M
	goto aE
cD:
	if a0&4398046511104 != 0 {
		hl = b + 736
		*(*int64)(unsafe.Add(a, uint32(hl)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(hl))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a0)), float64(2.251799813685248e+15))
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(a0)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(a0))
	goto ao
cH:
	if a1&4398046511104 != 0 {
		hw = b + 736
		*(*int64)(unsafe.Add(a, uint32(hw)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(hw))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(a1)), float64(2.251799813685248e+15))
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(a1)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(a1))
	goto aq
cK:
	if q&4398046511104 != 0 {
		hC = b + 736
		*(*int64)(unsafe.Add(a, uint32(hC)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(hC))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(q)), float64(2.251799813685248e+15))
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(q)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	goto au
cN:
	*(*float64)(unsafe.Add(a, uint32(az))) = base.F64_convert_i32_u(base.I32_wrap_i64(q))
	lv = int64(uint64(q)>>43) & 255
	goto cO
cQ:
	if r&4398046511104 != 0 {
		hN = b + 736
		*(*int64)(unsafe.Add(a, uint32(hN)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(hN))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(r)), float64(2.251799813685248e+15))
		goto ax
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(r)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	goto ax
cU:
	*(*float64)(unsafe.Add(a, uint32(aA))) = base.F64_convert_i32_u(base.I32_wrap_i64(r))
	lw = int64(uint64(r)>>43) & 255
	goto cV
dk:
	oY = Fn2060(m)
	a = m.M
	oZ = *(*int32)(unsafe.Add(a, _consts[43]))
	o0 = Fn2053(m, oZ)
	a = m.M
	if oY|o0 == 0 {
		goto aF
	}
B:
	h3 = *(*int32)(unsafe.Add(a, _consts[40]))
	if h3 < 1 {
		goto dl
	}
	o1 = 0
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, _consts[40])) = h4
	o2 = *(*int32)(unsafe.Add(a, _consts[41]))
	h5 = o2 + h4<<3
	o3 = *(*int32)(unsafe.Add(a, uint32(h5)))
	o4 = *(*int32)(unsafe.Add(a, uint32(h5)+4))
	Fn2015(m, o3, o4)
	a = m.M
	goto B
cW:
	oV = 0
	h0 = *(*int32)(unsafe.Add(a, _consts[44]))
	if h0 == oV {
		goto dk
	}
	oW = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = h0 + -1
	h1 = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = (h1 + 1) & 15
	h2 = h1 << 4
	th = *(*float64)(unsafe.Add(a, uint32(h2)+uint32(_consts[46])))
	oX = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[47])))
	Fn2016(m, th, oX)
	a = m.M
	goto u
aF:
	if hW != 0 {
		goto h
	}
	goto da
dm:
	o8 = Fn2060(m)
	a = m.M
	o9 = *(*int32)(unsafe.Add(a, _consts[43]))
	pa = Fn2053(m, o9)
	a = m.M
	if o8|pa != 0 {
		goto B
	}
	goto aF
dl:
	o5 = 0
	h6 = *(*int32)(unsafe.Add(a, _consts[44]))
	if h6 == o5 {
		goto dm
	}
	o6 = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = h6 + -1
	h7 = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = (h7 + 1) & 15
	h8 = h7 << 4
	ti = *(*float64)(unsafe.Add(a, uint32(h8)+uint32(_consts[46])))
	o7 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[47])))
	Fn2016(m, ti, o7)
	a = m.M
	goto B
dc:
	*(*int64)(unsafe.Add(a, uint32(ds)+8)) = base.I64_extend_i32_u(aB)<<5 | 4
	aC = ds + 16
	if aB == 0 {
		bM = aC
		goto x
	}
	h9 = aB & 7
	if h9 == 0 {
		id = aC
		goto dn
	}
	ia = h9
	dt = aC
do:
	pe = 0
	*(*uint8)(unsafe.Add(a, uint32(dt))) = uint8(pe)
	ib = dt + 1
	ic = ia + -1
	if ic != 0 {
		ia = ic
		dt = ib
		goto do
	}
	id = ib
dn:
	if uint32(aB) < 8 {
		bM = aC
		goto x
	}
	du = id
dp:
	*(*int64)(unsafe.Add(a, uint32(du))) = 0
	ie = du + 8
	if ie != aC+aB {
		du = ie
		goto dp
	}
	bM = aC
	goto x
de:
	*(*int64)(unsafe.Add(a, uint32(dv)+8)) = base.I64_extend_i32_u(aD)<<5 | 4
	aE = dv + 16
	if aD == 0 {
		bN = aE
		goto y
	}
	ig = aD & 7
	if ig == 0 {
		ik = aE
		goto dq
	}
	ih = ig
	dw = aE
dr:
	pg = 0
	*(*uint8)(unsafe.Add(a, uint32(dw))) = uint8(pg)
	ii = dw + 1
	ij = ih + -1
	if ij != 0 {
		ih = ij
		dw = ii
		goto dr
	}
	ik = ii
dq:
	if uint32(aD) < 8 {
		bN = aE
		goto y
	}
	dx = ik
ds:
	*(*int64)(unsafe.Add(a, uint32(dx))) = 0
	il = dx + 8
	if il != aE+aD {
		dx = il
		goto ds
	}
	bN = aE
	goto y
dg:
	*(*int64)(unsafe.Add(a, uint32(dy)+8)) = base.I64_extend_i32_u(aF)<<5 | 4
	aG = dy + 16
	if aF == 0 {
		D = aG
		goto z
	}
	im = aF & 7
	if im == 0 {
		iq = aG
		goto dt
	}
	in = im
	dz = aG
du:
	pi = 0
	*(*uint8)(unsafe.Add(a, uint32(dz))) = uint8(pi)
	io = dz + 1
	ip = in + -1
	if ip != 0 {
		in = ip
		dz = io
		goto du
	}
	iq = io
dt:
	if uint32(aF) < 8 {
		D = aG
		goto z
	}
	dA = iq
dv:
	*(*int64)(unsafe.Add(a, uint32(dA))) = 0
	ir = dA + 8
	if ir != aG+aF {
		dA = ir
		goto dv
	}
	D = aG
	goto z
A:
	qg = *(*int32)(unsafe.Add(a, _consts[27]))
	if qg != 0 {
		goto dw
	}
	dS = 0
	b5 = dS
	md = float64(0)
	bk = dS
	bl = dS
C:
	jn = *(*int32)(unsafe.Add(a, _consts[40]))
	if jn < 1 {
		goto dx
	}
	qP = 0
	jo = jn + -1
	*(*int32)(unsafe.Add(a, _consts[40])) = jo
	qQ = *(*int32)(unsafe.Add(a, _consts[41]))
	jp = qQ + jo<<3
	qR = *(*int32)(unsafe.Add(a, uint32(jp)))
	qS = *(*int32)(unsafe.Add(a, uint32(jp)+4))
	Fn2015(m, qR, qS)
	a = m.M
	goto C
dy:
	if uint32(V) < 2 {
		dP = aK
		dQ = aL
		dR = aM
		aT = aN
		aU = aO
		goto A
	}
	pR = *(*int32)(unsafe.Add(a, _consts[30]))
	bT = 1
	dI = V
	bU = pR
	bV = 8
	bf = aK
	aP = aL
	aQ = aM
	bg = aN
	bh = aO
	aR = bd
	aS = be
dz:
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(bU+bT))))
	if pS&2 == 0 {
		bX = dI
		dM = bU
		bY = bf
		bZ = aP
		b0 = aQ
		b1 = bg
		b2 = bh
		dN = aR
		dO = aS
		goto D
	}
	pT = *(*int32)(unsafe.Add(a, _consts[26]))
	sP = *(*int64)(unsafe.Add(a, uint32(pT+bV)))
	if sP == 0 {
		bX = dI
		dM = bU
		bY = bf
		bZ = aP
		b0 = aQ
		b1 = bg
		b2 = bh
		dN = aR
		dO = aS
		goto D
	}
aG:
	iO = *(*int32)(unsafe.Add(a, _consts[40]))
	if iO < 1 {
		goto dA
	}
	pU = 0
	iP = iO + -1
	*(*int32)(unsafe.Add(a, _consts[40])) = iP
	pV = *(*int32)(unsafe.Add(a, _consts[41]))
	iQ = pV + iP<<3
	pW = *(*int32)(unsafe.Add(a, uint32(iQ)))
	pX = *(*int32)(unsafe.Add(a, uint32(iQ)+4))
	Fn2015(m, pW, pX)
	a = m.M
	goto aG
i:
	iN = aH + 1
	if uint32(iN) < uint32(V) {
		bc = bc + 4
		bQ = V
		dB = dB + 8
		aH = iN
		Q = aK
		R = aL
		S = aM
		aI = aN
		aJ = aO
		T = bd
		U = be
		goto di
	}
	goto dy
aH:
	*(*int32)(unsafe.Add(a, uint32(D+bc))) = dE
	if R != U {
		dF = aI
		iJ = U
		goto dB
	}
	iI = U<<1 + 64
	pF = Fn470(m, aI, iI<<2)
	a = m.M
	dF = pF
	iJ = iI
dB:
	*(*int32)(unsafe.Add(a, uint32(dF+R<<2))) = aH
	if S != T {
		dG = aJ
		iL = T
		goto dC
	}
	iK = T<<1 + 64
	pG = Fn470(m, aJ, iK<<2)
	a = m.M
	dG = pG
	iL = iK
dC:
	*(*int32)(unsafe.Add(a, uint32(dG+S<<2))) = dE
	pH = *(*int32)(unsafe.Add(a, _consts[26]))
	t = *(*int64)(unsafe.Add(a, uint32(pH+dB)))
	pI = m.G0
	c = pI - 80
	m.G0 = c
	if uint64(t) < 18444492273895866368 {
		goto dD
	}
	if t&4398046511104 != 0 {
		goto dE
	}
	ej = base.F64_convert_i32_u(base.I32_wrap_i64(t))
	*(*float64)(unsafe.Add(a, uint32(c)+64)) = ej
	cq = int64(uint64(t)>>43) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = cq
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cq
	sL = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c))) = sL
	pJ = Fn2059(m, c)
	a = m.M
	if pJ == 0 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cq
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = ej
	cE = ej
	lB = cq
dF:
	if lB != 4 {
		ek = cE
		goto aI
	}
	if base.F64_lt(cE, float64(2.251799813685248e+15)) != 0 {
		bS = 0
		goto dG
	}
	ek = base.F64_add(cE, float64(-2.251799813685248e+15))
aI:
	bS = base.I32_trunc_sat_f64_s(ek)
dG:
	iM = 0
	pM = *(*int32)(unsafe.Add(a, _consts[13]))
	if uint32(bS) < uint32(pM) {
		dH = iM
		goto aJ
	}
	pN = *(*int32)(unsafe.Add(a, _consts[51]))
	if uint32(pN) <= uint32(bS) {
		dH = iM
		goto aJ
	}
	pO = *(*int32)(unsafe.Add(a, _consts[52]))
	pP = int32(*(*uint16)(unsafe.Add(a, uint32(pO+int32(uint32(bS)>>3)&536870910))))
	dH = pP
aJ:
	Fn535(m, dH)
	a = m.M
dH:
	m.G0 = c + 80
	pQ = *(*int32)(unsafe.Add(a, _consts[25]))
	V = pQ
	aK = iH
	aL = R + 1
	aM = S + 1
	aN = dF
	aO = dG
	bd = iL
	be = iJ
	goto i
j:
	iA = *(*int32)(unsafe.Add(a, _consts[40]))
	if iA < 1 {
		goto dI
	}
	py = 0
	iB = iA + -1
	*(*int32)(unsafe.Add(a, _consts[40])) = iB
	pz = *(*int32)(unsafe.Add(a, _consts[41]))
	iC = pz + iB<<3
	pA = *(*int32)(unsafe.Add(a, uint32(iC)))
	pB = *(*int32)(unsafe.Add(a, uint32(iC)+4))
	Fn2015(m, pA, pB)
	a = m.M
	goto j
dJ:
	px = *(*int32)(unsafe.Add(a, uint32(dC)))
	iz = *(*int32)(unsafe.Add(a, uint32(i+px<<2)))
	*(*int32)(unsafe.Add(a, _consts[54])) = iz
	dE = iz
	iH = Q
	goto aH
dj:
	pu = 0
	iw = *(*int32)(unsafe.Add(a, _consts[44]))
	if iw == pu {
		goto dJ
	}
	pv = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = iw + -1
	ix = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = (ix + 1) & 15
	iy = ix << 4
	tj = *(*float64)(unsafe.Add(a, uint32(iy)+uint32(_consts[46])))
	pw = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[47])))
	Fn2016(m, tj, pw)
	a = m.M
	goto aE
dK:
	bR = Q + base.B2i32(uint32(Q) < 65000)
	*(*int32)(unsafe.Add(a, _consts[54])) = bR
	iG = *(*int32)(unsafe.Add(a, uint32(dC)))
	if iG < 1 {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(i+iG<<2))) = bR
dL:
	dE = bR
	iH = bR
	goto aH
dI:
	pC = 0
	iD = *(*int32)(unsafe.Add(a, _consts[44]))
	if iD == pC {
		goto dK
	}
	pD = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = iD + -1
	iE = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = (iE + 1) & 15
	iF = iE << 4
	tk = *(*float64)(unsafe.Add(a, uint32(iF)+uint32(_consts[46])))
	pE = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[47])))
	Fn2016(m, tk, pE)
	a = m.M
	goto j
dM:
	Fn1982(m, c+48, t)
	a = m.M
	sO = int64(*(*uint32)(unsafe.Add(a, uint32(c)+56)))
	tl = *(*float64)(unsafe.Add(a, uint32(c)+48))
	cE = tl
	lB = sO
	goto dF
E:
	Fn2041(m, t)
	a = m.M
	goto dH
dE:
	Fn1982(m, c+64, t)
	a = m.M
	sM = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = sM
	sN = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = sN
	pL = Fn2059(m, c+16)
	a = m.M
	if pL != 0 {
		goto dM
	}
	goto E
dD:
	lA = 1
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = lA
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = lA
	pK = Fn2059(m, c+32)
	a = m.M
	if pK == 0 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = t
	ek = base.F64_reinterpret_i64(t)
	goto aI
dN:
	dP = bY
	dQ = bZ
	dR = b0
	aT = b1
	aU = b2
	goto A
D:
	i0 = bT + 1
	if uint32(i0) < uint32(bX) {
		bT = i0
		dI = bX
		bU = dM
		bV = bV + 8
		bf = bY
		aP = bZ
		aQ = b0
		bg = b1
		bh = b2
		aR = dN
		aS = dO
		goto dz
	}
	goto dN
dO:
	iU = bf + base.B2i32(uint32(bf) < 65000)
	*(*int32)(unsafe.Add(a, _consts[54])) = iU
	if aP != aS {
		dJ = bg
		iW = aS
		goto dP
	}
	iV = aS<<1 + 64
	p1 = Fn470(m, bg, iV<<2)
	a = m.M
	dJ = p1
	iW = iV
dP:
	*(*int32)(unsafe.Add(a, uint32(dJ+aP<<2))) = bT
	p2 = *(*int32)(unsafe.Add(a, _consts[54]))
	if aQ != aR {
		dK = bh
		iY = aR
		goto dQ
	}
	iX = aR<<1 + 64
	p3 = Fn470(m, bh, iX<<2)
	a = m.M
	dK = p3
	iY = iX
dQ:
	*(*int32)(unsafe.Add(a, uint32(dK+aQ<<2))) = p2
	p4 = *(*int32)(unsafe.Add(a, _consts[26]))
	u = *(*int64)(unsafe.Add(a, uint32(p4+bV)))
	p5 = m.G0
	d = p5 - 80
	m.G0 = d
	if uint64(u) < 18444492273895866368 {
		goto dR
	}
	if u&4398046511104 != 0 {
		goto dS
	}
	el = base.F64_convert_i32_u(base.I32_wrap_i64(u))
	*(*float64)(unsafe.Add(a, uint32(d)+64)) = el
	cr = int64(uint64(u)>>43) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = cr
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cr
	sQ = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d))) = sQ
	p6 = Fn2059(m, d)
	a = m.M
	if p6 == 0 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = cr
	*(*float64)(unsafe.Add(a, uint32(d)+48)) = el
	cF = el
	lD = cr
dT:
	if lD != 4 {
		em = cF
		goto aK
	}
	if base.F64_lt(cF, float64(2.251799813685248e+15)) != 0 {
		bW = 0
		goto dU
	}
	em = base.F64_add(cF, float64(-2.251799813685248e+15))
aK:
	bW = base.I32_trunc_sat_f64_s(em)
dU:
	iZ = 0
	p9 = *(*int32)(unsafe.Add(a, _consts[13]))
	if uint32(bW) < uint32(p9) {
		dL = iZ
		goto aL
	}
	qa = *(*int32)(unsafe.Add(a, _consts[51]))
	if uint32(qa) <= uint32(bW) {
		dL = iZ
		goto aL
	}
	qb = *(*int32)(unsafe.Add(a, _consts[52]))
	qc = int32(*(*uint16)(unsafe.Add(a, uint32(qb+int32(uint32(bW)>>3)&536870910))))
	dL = qc
aL:
	Fn535(m, dL)
	a = m.M
dV:
	m.G0 = d + 80
	qd = 0
	qe = *(*int32)(unsafe.Add(a, _consts[25]))
	qf = *(*int32)(unsafe.Add(a, _consts[30]))
	bX = qe
	dM = qf
	bY = iU
	bZ = aP + 1
	b0 = aQ + 1
	b1 = dJ
	b2 = dK
	dN = iY
	dO = iW
	goto D
dA:
	pY = 0
	iR = *(*int32)(unsafe.Add(a, _consts[44]))
	if iR == pY {
		goto dO
	}
	pZ = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = iR + -1
	iS = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = (iS + 1) & 15
	iT = iS << 4
	tm = *(*float64)(unsafe.Add(a, uint32(iT)+uint32(_consts[46])))
	p0 = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[47])))
	Fn2016(m, tm, p0)
	a = m.M
	goto aG
dW:
	Fn1982(m, d+48, u)
	a = m.M
	sT = int64(*(*uint32)(unsafe.Add(a, uint32(d)+56)))
	tn = *(*float64)(unsafe.Add(a, uint32(d)+48))
	cF = tn
	lD = sT
	goto dT
F:
	Fn2041(m, u)
	a = m.M
	goto dV
dS:
	Fn1982(m, d+64, u)
	a = m.M
	sR = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = sR
	sS = *(*int64)(unsafe.Add(a, uint32(d)+64))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = sS
	p8 = Fn2059(m, d+16)
	a = m.M
	if p8 != 0 {
		goto dW
	}
	goto F
dR:
	lC = 1
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = lC
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = lC
	p7 = Fn2059(m, d+32)
	a = m.M
	if p7 == 0 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = u
	em = base.F64_reinterpret_i64(u)
	goto aK
dw:
	x = 0
	bi = x
	y = x
	z = x
	dT = x
	bj = x
	A = dP
	E = x
	F = x
	B = x
	C = x
dX:
	qh = *(*int32)(unsafe.Add(a, _consts[28]))
	ac = *(*int64)(unsafe.Add(a, uint32(qh+bi)))
	if ac == 0 {
		W = y
		X = z
		aV = A
		Y = E
		Z = F
		aW = B
		aX = C
		goto c
	}
	qi = *(*int32)(unsafe.Add(a, _consts[49]))
	i1 = *(*int32)(unsafe.Add(a, uint32(qi+bj)))
	if -1 < i1 {
		goto dY
	}
	if 18444492273895866367 < uint64(ac) {
		goto dZ
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ac
aM:
	sU = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = sU
	sV = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = sV
	i3 = b + 32
	cG = *(*float64)(unsafe.Add(a, uint32(i3)))
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+8))
	if i4 != 4 {
		mb = cG
		goto d0
	}
	if base.F64_lt(cG, float64(2.251799813685248e+15)) != 0 {
		goto aN
	}
	mb = base.F64_add(cG, float64(-2.251799813685248e+15))
d0:
	i5 = 1
	i6 = base.I32_trunc_sat_f64_s(mb)
	if i6 < i5 {
		goto aN
	}
	qj = *(*int32)(unsafe.Add(a, _consts[13]))
	if uint32(i6) < uint32(qj) {
		i7 = i5
		goto d1
	}
aN:
	qk = Fn2039(m, cG, i4)
	a = m.M
	i7 = qk
d1:
	if i7 == 0 {
		goto G
	}
	ql = *(*int32)(unsafe.Add(a, _consts[28]))
	ad = *(*int64)(unsafe.Add(a, uint32(ql+bi)))
	if 18444492273895866367 < uint64(ad) {
		goto d2
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ad
	en = base.F64_reinterpret_i64(ad)
aO:
	b3 = base.I32_trunc_sat_f64_s(en)
d3:
	qm = *(*int32)(unsafe.Add(a, _consts[13]))
	if uint32(b3) < uint32(qm) {
		W = y
		X = z
		aV = A
		Y = E
		Z = F
		aW = B
		aX = C
		goto c
	}
	qn = *(*int32)(unsafe.Add(a, _consts[51]))
	if uint32(qn) <= uint32(b3) {
		W = y
		X = z
		aV = A
		Y = E
		Z = F
		aW = B
		aX = C
		goto c
	}
	qo = *(*int32)(unsafe.Add(a, _consts[52]))
	qp = int32(*(*uint16)(unsafe.Add(a, uint32(qo+int32(uint32(b3)>>3)&536870910))))
	if qp != 0 {
		goto G
	}
	W = y
	X = z
	aV = A
	Y = E
	Z = F
	aW = B
	aX = C
c:
	jm = dT + 1
	qO = *(*int32)(unsafe.Add(a, _consts[27]))
	if uint32(jm) < uint32(qO) {
		bi = bi + 8
		y = W
		z = X
		dT = jm
		bj = bj + 4
		A = aV
		E = Y
		F = Z
		B = aW
		C = aX
		goto dX
	}
	b5 = W
	md = base.F64_convert_i32_u(X)
	bk = Y
	bl = Z
	goto C
G:
	qr = *(*int32)(unsafe.Add(a, _consts[49]))
	qs = *(*int32)(unsafe.Add(a, uint32(qr+bj)))
aP:
	i9 = *(*int32)(unsafe.Add(a, _consts[40]))
	if i9 < 1 {
		goto d4
	}
	qt = 0
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, _consts[40])) = ja
	qu = *(*int32)(unsafe.Add(a, _consts[41]))
	jb = qu + ja<<3
	qv = *(*int32)(unsafe.Add(a, uint32(jb)))
	qw = *(*int32)(unsafe.Add(a, uint32(jb)+4))
	Fn2015(m, qv, qw)
	a = m.M
	goto aP
dY:
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(s+i1))))
	if qq != 0 {
		W = y
		X = z
		aV = A
		Y = E
		Z = F
		aW = B
		aX = C
		goto c
	}
	goto G
dZ:
	if ac&4398046511104 != 0 {
		i2 = b + 736
		*(*int64)(unsafe.Add(a, uint32(i2)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(i2))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ac)), float64(2.251799813685248e+15))
		goto aM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(ac)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(ac))
	goto aM
d2:
	if ad&4398046511104 == 0 {
		goto d5
	}
	i8 = b + 208
	*(*int64)(unsafe.Add(a, uint32(i8)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(i8))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ad)), float64(2.251799813685248e+15))
	sW = int64(*(*uint32)(unsafe.Add(a, uint32(b)+216)))
	to = *(*float64)(unsafe.Add(a, uint32(b)+208))
	cH = to
	lF = sW
d6:
	if lF != 4 {
		en = cH
		goto aO
	}
	if base.F64_lt(cH, float64(2.251799813685248e+15)) != 0 {
		b3 = 0
		goto d3
	}
	en = base.F64_add(cH, float64(-2.251799813685248e+15))
	goto aO
d5:
	lE = int64(uint64(ad)>>43) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = lE
	mc = base.F64_convert_i32_u(base.I32_wrap_i64(ad))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = mc
	cH = mc
	lF = lE
	goto d6
d7:
	if -1 < qs {
		goto d8
	}
	jf = A + base.B2i32(uint32(A) < 65000)
	jg = jf
	dU = jf
d9:
	*(*int32)(unsafe.Add(a, _consts[54])) = dU
	if y != C {
		dV = E
		ji = C
		goto ea
	}
	jh = C<<1 + 64
	qD = Fn470(m, E, jh<<2)
	a = m.M
	dV = qD
	ji = jh
ea:
	*(*int32)(unsafe.Add(a, uint32(dV+y<<2))) = dT
	if z != B {
		dW = F
		jk = B
		goto eb
	}
	jj = B<<1 + 64
	qE = Fn470(m, F, jj<<2)
	a = m.M
	dW = qE
	jk = jj
eb:
	*(*int32)(unsafe.Add(a, uint32(dW+z<<2))) = dU
	qF = *(*int32)(unsafe.Add(a, _consts[28]))
	v = *(*int64)(unsafe.Add(a, uint32(qF+bi)))
	qG = m.G0
	e = qG - 80
	m.G0 = e
	if uint64(v) < 18444492273895866368 {
		goto ec
	}
	if v&4398046511104 != 0 {
		goto ed
	}
	eo = base.F64_convert_i32_u(base.I32_wrap_i64(v))
	*(*float64)(unsafe.Add(a, uint32(e)+64)) = eo
	cs = int64(uint64(v)>>43) & 255
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = cs
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cs
	sX = *(*int64)(unsafe.Add(a, uint32(e)+64))
	*(*int64)(unsafe.Add(a, uint32(e))) = sX
	qH = Fn2059(m, e)
	a = m.M
	if qH == 0 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = cs
	*(*float64)(unsafe.Add(a, uint32(e)+48)) = eo
	cI = eo
	lH = cs
ee:
	if lH != 4 {
		ep = cI
		goto aQ
	}
	if base.F64_lt(cI, float64(2.251799813685248e+15)) != 0 {
		b4 = 0
		goto ef
	}
	ep = base.F64_add(cI, float64(-2.251799813685248e+15))
aQ:
	b4 = base.I32_trunc_sat_f64_s(ep)
ef:
	jl = 0
	qK = *(*int32)(unsafe.Add(a, _consts[13]))
	if uint32(b4) < uint32(qK) {
		dX = jl
		goto aR
	}
	qL = *(*int32)(unsafe.Add(a, _consts[51]))
	if uint32(qL) <= uint32(b4) {
		dX = jl
		goto aR
	}
	qM = *(*int32)(unsafe.Add(a, _consts[52]))
	qN = int32(*(*uint16)(unsafe.Add(a, uint32(qM+int32(uint32(b4)>>3)&536870910))))
	dX = qN
aR:
	Fn535(m, dX)
	a = m.M
eg:
	m.G0 = e + 80
	W = y + 1
	X = z + 1
	aV = jg
	Y = dV
	Z = dW
	aW = jk
	aX = ji
	goto c
d4:
	qx = 0
	jc = *(*int32)(unsafe.Add(a, _consts[44]))
	if jc == qx {
		goto d7
	}
	qy = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = jc + -1
	jd = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = (jd + 1) & 15
	je = jd << 4
	tp = *(*float64)(unsafe.Add(a, uint32(je)+uint32(_consts[46])))
	qz = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[47])))
	Fn2016(m, tp, qz)
	a = m.M
	goto aP
d8:
	qA = *(*int32)(unsafe.Add(a, _consts[49]))
	qB = *(*int32)(unsafe.Add(a, uint32(qA+bj)))
	qC = *(*int32)(unsafe.Add(a, uint32(D+qB<<2)))
	jg = A
	dU = qC
	goto d9
eh:
	Fn1982(m, e+48, v)
	a = m.M
	s0 = int64(*(*uint32)(unsafe.Add(a, uint32(e)+56)))
	tq = *(*float64)(unsafe.Add(a, uint32(e)+48))
	cI = tq
	lH = s0
	goto ee
H:
	Fn2041(m, v)
	a = m.M
	goto eg
ed:
	Fn1982(m, e+64, v)
	a = m.M
	sY = *(*int64)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = sY
	sZ = *(*int64)(unsafe.Add(a, uint32(e)+64))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = sZ
	qJ = Fn2059(m, e+16)
	a = m.M
	if qJ != 0 {
		goto eh
	}
	goto H
ec:
	lG = 1
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = lG
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = lG
	qI = Fn2059(m, e+32)
	a = m.M
	if qI == 0 {
		goto H
	}
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = v
	ep = base.F64_reinterpret_i64(v)
	goto aQ
ei:
	qW = 0
	*(*int32)(unsafe.Add(a, _consts[54])) = qW
I:
	jt = *(*int32)(unsafe.Add(a, _consts[40]))
	if jt < 1 {
		goto ej
	}
	qX = 0
	ju = jt + -1
	*(*int32)(unsafe.Add(a, _consts[40])) = ju
	qY = *(*int32)(unsafe.Add(a, _consts[41]))
	jv = qY + ju<<3
	qZ = *(*int32)(unsafe.Add(a, uint32(jv)))
	q0 = *(*int32)(unsafe.Add(a, uint32(jv)+4))
	Fn2015(m, qZ, q0)
	a = m.M
	goto I
dx:
	qT = 0
	jq = *(*int32)(unsafe.Add(a, _consts[44]))
	if jq == qT {
		goto ei
	}
	qU = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = jq + -1
	jr = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = (jr + 1) & 15
	js = jr << 4
	tr = *(*float64)(unsafe.Add(a, uint32(js)+uint32(_consts[46])))
	qV = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[47])))
	Fn2016(m, tr, qV)
	a = m.M
	goto C
ek:
	ri = 0
	rj = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1 < uint32(rj) {
		goto el
	}
	rk = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = b5
	bo = ri
	bp = rk
aS:
	rC = 0
	d2 = *(*int32)(unsafe.Add(a, _consts[52]))
	if d2 == rC {
		goto aT
	}
	lK = *(*int64)(unsafe.Add(a, uint32(d2+-8)))
	jT = int32(1) << (uint(base.I32_wrap_i64(lK)) % 32)
	b9 = d2 - jT
	d3 = int32(int64(base.I32_wrap_i64(int64(uint64(lK)>>5))) + int64(jT))
	if 32768 < uint32(d3+4) {
		goto em
	}
	jU = 32 - base.I32_clz(d3+3)
	jV = jU & 65535 << 2
	rD = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b9+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(jU)&65535)%64))+-4))) = rD
	*(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[35]))) = b9
en:
	jZ = 0
	*(*int32)(unsafe.Add(a, _consts[52])) = jZ
	d4 = *(*int32)(unsafe.Add(a, _consts[53]))
	if d4 == jZ {
		goto aU
	}
	lL = *(*int64)(unsafe.Add(a, uint32(d4+-8)))
	j0 = int32(1) << (uint(base.I32_wrap_i64(lL)) % 32)
	ca = d4 - j0
	d5 = int32(int64(base.I32_wrap_i64(int64(uint64(lL)>>5))) + int64(j0))
	if 32768 < uint32(d5+4) {
		goto eo
	}
	j1 = 32 - base.I32_clz(d5+3)
	j2 = j1 & 65535 << 2
	rF = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(ca+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(j1)&65535)%64))+-4))) = rF
	*(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[35]))) = ca
ep:
	cb = 0
	*(*int32)(unsafe.Add(a, _consts[56])) = cb
	*(*int32)(unsafe.Add(a, _consts[57])) = cb
	*(*int32)(unsafe.Add(a, _consts[54])) = cb
	if bp == cb {
		goto aV
	}
	lM = *(*int64)(unsafe.Add(a, uint32(bp+-8)))
	j6 = int32(1) << (uint(base.I32_wrap_i64(lM)) % 32)
	cc = bp - j6
	d6 = int32(int64(base.I32_wrap_i64(int64(uint64(lM)>>5))) + int64(j6))
	if 32768 < uint32(d6+4) {
		goto eq
	}
	j7 = 32 - base.I32_clz(d6+3)
	j8 = j7 & 65535 << 2
	rH = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(cc+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(j7)&65535)%64))+-4))) = rH
	*(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[35]))) = cc
er:
	if bo == 0 {
		goto aW
	}
	lN = *(*int64)(unsafe.Add(a, uint32(bo+-8)))
	kc = int32(1) << (uint(base.I32_wrap_i64(lN)) % 32)
	cd = bo - kc
	d7 = int32(int64(base.I32_wrap_i64(int64(uint64(lN)>>5))) + int64(kc))
	if 32768 < uint32(d7+4) {
		goto es
	}
	kd = 32 - base.I32_clz(d7+3)
	ke = kd & 65535 << 2
	rJ = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(cd+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kd)&65535)%64))+-4))) = rJ
	*(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[35]))) = cd
et:
	if aT == 0 {
		goto aX
	}
	lO = *(*int64)(unsafe.Add(a, uint32(aT+-8)))
	ki = int32(1) << (uint(base.I32_wrap_i64(lO)) % 32)
	ce = aT - ki
	d8 = int32(int64(base.I32_wrap_i64(int64(uint64(lO)>>5))) + int64(ki))
	if 32768 < uint32(d8+4) {
		goto eu
	}
	kj = 32 - base.I32_clz(d8+3)
	kk = kj & 65535 << 2
	rL = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(ce+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kj)&65535)%64))+-4))) = rL
	*(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[35]))) = ce
ev:
	if aU == 0 {
		goto aY
	}
	lP = *(*int64)(unsafe.Add(a, uint32(aU+-8)))
	ko = int32(1) << (uint(base.I32_wrap_i64(lP)) % 32)
	cf = aU - ko
	d9 = int32(int64(base.I32_wrap_i64(int64(uint64(lP)>>5))) + int64(ko))
	if 32768 < uint32(d9+4) {
		goto ew
	}
	kp = 32 - base.I32_clz(d9+3)
	kq = kp & 65535 << 2
	rN = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(cf+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kp)&65535)%64))+-4))) = rN
	*(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[35]))) = cf
ex:
	if bk == 0 {
		goto aZ
	}
	lQ = *(*int64)(unsafe.Add(a, uint32(bk+-8)))
	ku = int32(1) << (uint(base.I32_wrap_i64(lQ)) % 32)
	cg = bk - ku
	ea = int32(int64(base.I32_wrap_i64(int64(uint64(lQ)>>5))) + int64(ku))
	if 32768 < uint32(ea+4) {
		goto ey
	}
	kv = 32 - base.I32_clz(ea+3)
	kw = kv & 65535 << 2
	rP = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(cg+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kv)&65535)%64))+-4))) = rP
	*(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[35]))) = cg
ez:
	if bl == 0 {
		goto a0
	}
	lR = *(*int64)(unsafe.Add(a, uint32(bl+-8)))
	kA = int32(1) << (uint(base.I32_wrap_i64(lR)) % 32)
	ch = bl - kA
	eb = int32(int64(base.I32_wrap_i64(int64(uint64(lR)>>5))) + int64(kA))
	if 32768 < uint32(eb+4) {
		goto eA
	}
	kB = 32 - base.I32_clz(eb+3)
	kC = kB & 65535 << 2
	rR = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(ch+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kB)&65535)%64))+-4))) = rR
	*(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[35]))) = ch
eB:
	if f == 0 {
		goto a1
	}
	lS = *(*int64)(unsafe.Add(a, uint32(f+-8)))
	kG = int32(1) << (uint(base.I32_wrap_i64(lS)) % 32)
	ci = f - kG
	ec = int32(int64(base.I32_wrap_i64(int64(uint64(lS)>>5))) + int64(kG))
	if 32768 < uint32(ec+4) {
		goto eC
	}
	kH = 32 - base.I32_clz(ec+3)
	kI = kH & 65535 << 2
	rT = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(ci+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kH)&65535)%64))+-4))) = rT
	*(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[35]))) = ci
eD:
	rV = 0
	ed = *(*int32)(unsafe.Add(a, _consts[50]))
	if ed == rV {
		goto a2
	}
	lT = *(*int64)(unsafe.Add(a, uint32(ed+-8)))
	kM = int32(1) << (uint(base.I32_wrap_i64(lT)) % 32)
	cj = ed - kM
	ee = int32(int64(base.I32_wrap_i64(int64(uint64(lT)>>5))) + int64(kM))
	if 32768 < uint32(ee+4) {
		goto eE
	}
	kN = 32 - base.I32_clz(ee+3)
	kO = kN & 65535 << 2
	rW = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(cj+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kN)&65535)%64))+-4))) = rW
	*(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[35]))) = cj
eF:
	kS = 0
	*(*int32)(unsafe.Add(a, _consts[50])) = kS
	if g == kS {
		goto a3
	}
	lU = *(*int64)(unsafe.Add(a, uint32(g+-8)))
	kT = int32(1) << (uint(base.I32_wrap_i64(lU)) % 32)
	ck = g - kT
	ef = int32(int64(base.I32_wrap_i64(int64(uint64(lU)>>5))) + int64(kT))
	if 32768 < uint32(ef+4) {
		goto eG
	}
	kU = 32 - base.I32_clz(ef+3)
	kV = kU & 65535 << 2
	rY = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(ck+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kU)&65535)%64))+-4))) = rY
	*(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[35]))) = ck
eH:
	if i == 0 {
		goto a4
	}
	lV = *(*int64)(unsafe.Add(a, uint32(i+-8)))
	kZ = int32(1) << (uint(base.I32_wrap_i64(lV)) % 32)
	cl = i - kZ
	eg = int32(int64(base.I32_wrap_i64(int64(uint64(lV)>>5))) + int64(kZ))
	if 32768 < uint32(eg+4) {
		goto eI
	}
	k0 = 32 - base.I32_clz(eg+3)
	k1 = k0 & 65535 << 2
	r0 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(cl+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(k0)&65535)%64))+-4))) = r0
	*(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[35]))) = cl
eJ:
	if s == 0 {
		goto a5
	}
	lW = *(*int64)(unsafe.Add(a, uint32(s+-8)))
	k5 = int32(1) << (uint(base.I32_wrap_i64(lW)) % 32)
	cm = s - k5
	eh = int32(int64(base.I32_wrap_i64(int64(uint64(lW)>>5))) + int64(k5))
	if 32768 < uint32(eh+4) {
		goto eK
	}
	k6 = 32 - base.I32_clz(eh+3)
	k7 = k6 & 65535 << 2
	r2 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(cm+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(k6)&65535)%64))+-4))) = r2
	*(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[35]))) = cm
eL:
	if D == 0 {
		goto a6
	}
	lX = *(*int64)(unsafe.Add(a, uint32(D+-8)))
	lb = int32(1) << (uint(base.I32_wrap_i64(lX)) % 32)
	cn = D - lb
	ei = int32(int64(base.I32_wrap_i64(int64(uint64(lX)>>5))) + int64(lb))
	if 32768 < uint32(ei+4) {
		goto eM
	}
	lc = 32 - base.I32_clz(ei+3)
	ld = lc & 65535 << 2
	r4 = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(cn+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(lc)&65535)%64))+-4))) = r4
	*(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[35]))) = cn
eN:
	base.MemoryCopy(m, int32(33810352), b+224, int32(512))
	*(*int32)(unsafe.Add(a, _consts[58])) = 1
	goto am
eO:
	q4 = Fn2060(m)
	a = m.M
	q5 = *(*int32)(unsafe.Add(a, _consts[43]))
	q6 = Fn2053(m, q5)
	a = m.M
	if q4|q6 == 0 {
		goto a7
	}
J:
	jz = *(*int32)(unsafe.Add(a, _consts[40]))
	if jz < 1 {
		goto eP
	}
	q7 = 0
	jA = jz + -1
	*(*int32)(unsafe.Add(a, _consts[40])) = jA
	q8 = *(*int32)(unsafe.Add(a, _consts[41]))
	jB = q8 + jA<<3
	q9 = *(*int32)(unsafe.Add(a, uint32(jB)))
	ra = *(*int32)(unsafe.Add(a, uint32(jB)+4))
	Fn2015(m, q9, ra)
	a = m.M
	goto J
ej:
	q1 = 0
	jw = *(*int32)(unsafe.Add(a, _consts[44]))
	if jw == q1 {
		goto eO
	}
	q2 = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = jw + -1
	jx = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = (jx + 1) & 15
	jy = jx << 4
	ts = *(*float64)(unsafe.Add(a, uint32(jy)+uint32(_consts[46])))
	q3 = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[47])))
	Fn2016(m, ts, q3)
	a = m.M
	goto I
a7:
	rh = Fn539(m, f)
	a = m.M
	if rh != 0 {
		goto I
	}
	goto ek
eQ:
	re = Fn2060(m)
	a = m.M
	rf = *(*int32)(unsafe.Add(a, _consts[43]))
	rg = Fn2053(m, rf)
	a = m.M
	if re|rg != 0 {
		goto J
	}
	goto a7
eP:
	rb = 0
	jC = *(*int32)(unsafe.Add(a, _consts[44]))
	if jC == rb {
		goto eQ
	}
	rc = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = jC + -1
	jD = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, _consts[45])) = (jD + 1) & 15
	jE = jD << 4
	tt = *(*float64)(unsafe.Add(a, uint32(jE)+uint32(_consts[46])))
	rd = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[47])))
	Fn2016(m, tt, rd)
	a = m.M
	goto J
el:
	aY = 0
	dY = g + 4
	G = aY
	b6 = 8
	b7 = 1
	H = aY
	aa = aY
	ab = aY
	I = aY
	J = aY
eR:
	rl = *(*int32)(unsafe.Add(a, uint32(dY)))
	if rl < -1 {
		K = G
		aZ = H
		L = aa
		N = ab
		bm = I
		bn = J
		goto k
	}
	rm = int32(*(*uint8)(unsafe.Add(a, uint32(s+b7))))
	if rm != 0 {
		K = G
		aZ = H
		L = aa
		N = ab
		bm = I
		bn = J
		goto k
	}
	rn = *(*int32)(unsafe.Add(a, _consts[26]))
	ae = *(*int64)(unsafe.Add(a, uint32(rn+b6)))
	if ae == 0 {
		K = G
		aZ = H
		L = aa
		N = ab
		bm = I
		bn = J
		goto k
	}
	if 18444492273895866367 < uint64(ae) {
		goto eS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ae
a8:
	s1 = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s1
	s2 = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s2
	jG = b + 16
	cJ = *(*float64)(unsafe.Add(a, uint32(jG)))
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+8))
	if jH != 4 {
		me = cJ
		goto eT
	}
	if base.F64_lt(cJ, float64(2.251799813685248e+15)) != 0 {
		goto a9
	}
	me = base.F64_add(cJ, float64(-2.251799813685248e+15))
eT:
	jI = 1
	jJ = base.I32_trunc_sat_f64_s(me)
	if jJ < jI {
		goto a9
	}
	ro = *(*int32)(unsafe.Add(a, _consts[13]))
	if uint32(jJ) < uint32(ro) {
		jK = jI
		goto eU
	}
a9:
	rp = Fn2039(m, cJ, jH)
	a = m.M
	jK = rp
eU:
	if jK == 0 {
		K = G
		aZ = H
		L = aa
		N = ab
		bm = I
		bn = J
		goto k
	}
	if G != J {
		dZ = ab
		jM = J
		goto eV
	}
	jL = J<<1 + 64
	rq = Fn470(m, ab, jL<<2)
	a = m.M
	dZ = rq
	jM = jL
eV:
	*(*int32)(unsafe.Add(a, uint32(dZ+G<<2))) = b7
	rr = *(*int32)(unsafe.Add(a, _consts[26]))
	af = *(*int64)(unsafe.Add(a, uint32(rr+b6)))
	if 18444492273895866367 < uint64(af) {
		goto eW
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = af
	eq = base.F64_reinterpret_i64(af)
ba:
	b8 = base.I32_trunc_sat_f64_s(eq)
eX:
	jO = 0
	rs = *(*int32)(unsafe.Add(a, _consts[13]))
	if uint32(b8) < uint32(rs) {
		d0 = jO
		goto bb
	}
	rt = *(*int32)(unsafe.Add(a, _consts[51]))
	if uint32(rt) <= uint32(b8) {
		d0 = jO
		goto bb
	}
	ru = *(*int32)(unsafe.Add(a, _consts[52]))
	rv = int32(*(*uint16)(unsafe.Add(a, uint32(ru+int32(uint32(b8)>>3)&536870910))))
	d0 = rv
bb:
	if H != I {
		d1 = aa
		jQ = I
		goto eY
	}
	jP = I<<1 + 64
	rw = Fn470(m, aa, jP<<2)
	a = m.M
	d1 = rw
	jQ = jP
eY:
	jR = 1
	*(*int32)(unsafe.Add(a, uint32(d1+H<<2))) = d0
	K = G + jR
	aZ = H + jR
	L = d1
	N = dZ
	bm = jQ
	bn = jM
k:
	jS = b7 + 1
	rx = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(jS) < uint32(rx) {
		dY = dY + 4
		G = K
		b6 = b6 + 8
		b7 = jS
		H = aZ
		aa = L
		ab = N
		I = bm
		J = bn
		goto eR
	}
	ry = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = K + b5
	if K == ry {
		bo = L
		bp = N
		goto aS
	}
	h = 3
	*(*int64)(unsafe.Add(a, _consts[59])) = h
	*(*int64)(unsafe.Add(a, _consts[60])) = h
	*(*float64)(unsafe.Add(a, _consts[61])) = md
	*(*int64)(unsafe.Add(a, _consts[62])) = h
	*(*int64)(unsafe.Add(a, _consts[63])) = h
	*(*int64)(unsafe.Add(a, _consts[64])) = h
	*(*int64)(unsafe.Add(a, _consts[65])) = h
	*(*int64)(unsafe.Add(a, _consts[66])) = h
	*(*int64)(unsafe.Add(a, _consts[67])) = h
	*(*int64)(unsafe.Add(a, _consts[68])) = h
	*(*int64)(unsafe.Add(a, _consts[69])) = h
	*(*int64)(unsafe.Add(a, _consts[70])) = h
	*(*int64)(unsafe.Add(a, _consts[71])) = h
	*(*int64)(unsafe.Add(a, _consts[31])) = h
	rz = 0
	*(*int64)(unsafe.Add(a, _consts[32])) = h
	*(*float64)(unsafe.Add(a, _consts[72])) = base.F64_convert_i32_u(bl)
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(b5)
	*(*float64)(unsafe.Add(a, _consts[74])) = base.F64_convert_i32_u(bk)
	*(*float64)(unsafe.Add(a, _consts[75])) = base.F64_convert_i32_u(dR)
	*(*float64)(unsafe.Add(a, _consts[76])) = base.F64_convert_i32_u(aU)
	*(*float64)(unsafe.Add(a, _consts[77])) = base.F64_convert_i32_u(dQ)
	*(*float64)(unsafe.Add(a, _consts[78])) = base.F64_convert_i32_u(aT)
	*(*float64)(unsafe.Add(a, _consts[79])) = base.F64_convert_i32_u(aZ)
	*(*float64)(unsafe.Add(a, _consts[80])) = base.F64_convert_i32_u(L)
	*(*float64)(unsafe.Add(a, _consts[33])) = base.F64_convert_i32_u(K)
	*(*float64)(unsafe.Add(a, _consts[34])) = base.F64_convert_i32_u(N)
	rA = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*float64)(unsafe.Add(a, _consts[81])) = base.F64_convert_i32_u(rA)
	rB = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*float64)(unsafe.Add(a, _consts[83])) = base.F64_convert_i32_u(rB)
	m.Host.Op(m, int32(15), int32(14))
	a = m.M
	bo = L
	bp = N
	goto aS
eS:
	if ae&4398046511104 != 0 {
		jF = b + 736
		*(*int64)(unsafe.Add(a, uint32(jF)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(jF))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(ae)), float64(2.251799813685248e+15))
		goto a8
	}
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = int64(uint64(ae)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+736)) = base.F64_convert_i32_u(base.I32_wrap_i64(ae))
	goto a8
eW:
	if af&4398046511104 == 0 {
		goto eZ
	}
	jN = b + 192
	*(*int64)(unsafe.Add(a, uint32(jN)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(jN))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(af)), float64(2.251799813685248e+15))
	s3 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+200)))
	tu = *(*float64)(unsafe.Add(a, uint32(b)+192))
	cK = tu
	lJ = s3
e0:
	if lJ != 4 {
		eq = cK
		goto ba
	}
	if base.F64_lt(cK, float64(2.251799813685248e+15)) != 0 {
		b8 = 0
		goto eX
	}
	eq = base.F64_add(cK, float64(-2.251799813685248e+15))
	goto ba
eZ:
	lI = int64(uint64(af)>>43) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = lI
	mf = base.F64_convert_i32_u(base.I32_wrap_i64(af))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = mf
	cK = mf
	lJ = lI
	goto e0
aT:
	goto en
em:
	jW = 16
	jX = 32 - base.I32_clz(int32(uint32(d3+65543)>>(uint(jW)%32))+-1)
	jY = jX & 65535 << 2
	rE = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b9+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(jX)&65535)%64))<<(uint(jW)%32)+-4))) = rE
	*(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[42]))) = b9
	goto aT
aU:
	goto ep
eo:
	j3 = 16
	j4 = 32 - base.I32_clz(int32(uint32(d5+65543)>>(uint(j3)%32))+-1)
	j5 = j4 & 65535 << 2
	rG = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(ca+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(j4)&65535)%64))<<(uint(j3)%32)+-4))) = rG
	*(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[42]))) = ca
	goto aU
aV:
	goto er
eq:
	j9 = 16
	ka = 32 - base.I32_clz(int32(uint32(d6+65543)>>(uint(j9)%32))+-1)
	kb = ka & 65535 << 2
	rI = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(cc+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(ka)&65535)%64))<<(uint(j9)%32)+-4))) = rI
	*(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[42]))) = cc
	goto aV
aW:
	goto et
es:
	kf = 16
	kg = 32 - base.I32_clz(int32(uint32(d7+65543)>>(uint(kf)%32))+-1)
	kh = kg & 65535 << 2
	rK = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(cd+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kg)&65535)%64))<<(uint(kf)%32)+-4))) = rK
	*(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[42]))) = cd
	goto aW
aX:
	goto ev
eu:
	kl = 16
	km = 32 - base.I32_clz(int32(uint32(d8+65543)>>(uint(kl)%32))+-1)
	kn = km & 65535 << 2
	rM = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(ce+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(km)&65535)%64))<<(uint(kl)%32)+-4))) = rM
	*(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[42]))) = ce
	goto aX
aY:
	goto ex
ew:
	kr = 16
	ks = 32 - base.I32_clz(int32(uint32(d9+65543)>>(uint(kr)%32))+-1)
	kt = ks & 65535 << 2
	rO = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(cf+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(ks)&65535)%64))<<(uint(kr)%32)+-4))) = rO
	*(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[42]))) = cf
	goto aY
aZ:
	goto ez
ey:
	kx = 16
	ky = 32 - base.I32_clz(int32(uint32(ea+65543)>>(uint(kx)%32))+-1)
	kz = ky & 65535 << 2
	rQ = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(cg+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(ky)&65535)%64))<<(uint(kx)%32)+-4))) = rQ
	*(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[42]))) = cg
	goto aZ
a0:
	goto eB
eA:
	kD = 16
	kE = 32 - base.I32_clz(int32(uint32(eb+65543)>>(uint(kD)%32))+-1)
	kF = kE & 65535 << 2
	rS = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(ch+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kE)&65535)%64))<<(uint(kD)%32)+-4))) = rS
	*(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[42]))) = ch
	goto a0
a1:
	goto eD
eC:
	kJ = 16
	kK = 32 - base.I32_clz(int32(uint32(ec+65543)>>(uint(kJ)%32))+-1)
	kL = kK & 65535 << 2
	rU = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(ci+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kK)&65535)%64))<<(uint(kJ)%32)+-4))) = rU
	*(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[42]))) = ci
	goto a1
a2:
	goto eF
eE:
	kP = 16
	kQ = 32 - base.I32_clz(int32(uint32(ee+65543)>>(uint(kP)%32))+-1)
	kR = kQ & 65535 << 2
	rX = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(cj+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kQ)&65535)%64))<<(uint(kP)%32)+-4))) = rX
	*(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[42]))) = cj
	goto a2
a3:
	goto eH
eG:
	kW = 16
	kX = 32 - base.I32_clz(int32(uint32(ef+65543)>>(uint(kW)%32))+-1)
	kY = kX & 65535 << 2
	rZ = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(ck+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(kX)&65535)%64))<<(uint(kW)%32)+-4))) = rZ
	*(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[42]))) = ck
	goto a3
a4:
	goto eJ
eI:
	k2 = 16
	k3 = 32 - base.I32_clz(int32(uint32(eg+65543)>>(uint(k2)%32))+-1)
	k4 = k3 & 65535 << 2
	r1 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(cl+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(k3)&65535)%64))<<(uint(k2)%32)+-4))) = r1
	*(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[42]))) = cl
	goto a4
a5:
	goto eL
eK:
	k8 = 16
	k9 = 32 - base.I32_clz(int32(uint32(eh+65543)>>(uint(k8)%32))+-1)
	la = k9 & 65535 << 2
	r3 = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(cm+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(k9)&65535)%64))<<(uint(k8)%32)+-4))) = r3
	*(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[42]))) = cm
	goto a5
a6:
	goto eN
eM:
	le = 16
	lf = 32 - base.I32_clz(int32(uint32(ei+65543)>>(uint(le)%32))+-1)
	lg = lf & 65535 << 2
	r5 = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(cn+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(lf)&65535)%64))<<(uint(le)%32)+-4))) = r5
	*(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[42]))) = cn
	goto a6
}
func Fn686(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var gk, b, gl, ch, gm, o, g, gn, gp, ci, al, a6, cj, w, am, a7 int32
	var ck, cl, cm, cn, a8, co, a9, J, cp, cq, cr, cs, an, ba, K, ct int32
	var cu, cv, bb, bc, cw, cx, cy, cz, cA, gq, gr, gs, gt, cB, ao, gu int32
	var ap, aq, cC, cD, cE, L, bd, cF, cG, be, bf, cH, cI, cJ, cK, cL int32
	var bg, gv, ar, gw, gx, gy, gz, c, as, bh, cM, x, bi, cN, cO, cP int32
	var cQ, bj, cR, bk, N, cS, cT, cU, cV, at, bl, O, cW, cX, cY, bm int32
	var bn, cZ, c0, c1, c2, c3, gA, gB, gC, gD, gE, gF, au, bo, c4, y int32
	var av, bp, c5, c6, c7, c8, bq, c9, br, P, da, db, dc, dd, aw, bs int32
	var Q, de, df, dg, bt, bu, dh, di, dj, dk, dl, bv, ax, dm, dn, gG int32
	var do, ay, bw, gH, dp, bx, dq, dr, R, ds, dt, p, du, h, z, az int32
	var gI, by, S, dv, dw, dx, dy, aA, dz, gJ, gK, dA, dB, T, bz, gL int32
	var dC, gM, dD, dE, gN, dF, aB, gO, bA, bB, aC, dG, dH, gP, aD, bC int32
	var aE, gQ, dI, U, dJ, dK, gR, dL, dM, gS, dN, bD, gT, gU, dO, bE int32
	var dP, dQ, V, dR, gV, gW, bF, bG, bH, gX, dS, gY, A, gZ, dT, g0 int32
	var g1, aF, dU, g2, g3, dV, dW, dX, dY, dZ, aG, g4, bI, bJ, g5, d0 int32
	var d1, g6, d2, d3, g7, d4, d5, g8, d6, d7, d8, bK, aH, d9, ea, g9 int32
	var eb, aI, bL, ha, ec, bM, ed, ee, W, ef, eg, q, eh, B, aJ, hb int32
	var bN, X, ei, ej, ek, el, aK, em, hc, hd, en, eo, Y, bO, he, ep int32
	var hf, eq, er, hg, es, aL, hh, bP, bQ, aM, et, eu, hi, aN, bR, aO int32
	var hj, ev, Z, ew, ex, hk, ey, ez, hl, eA, bS, hm, hn, eB, bT, eC int32
	var eD, aa, eE, ho, hp, bU, bV, bW, hq, eF, hr, C, hs, eG, ht, hu int32
	var aP, eH, hv, hw, eI, eJ, eK, eL, eM, aQ, hx, bX, bY, hy, eN, eO int32
	var hz, eP, eQ, hA, eR, eS, hB, eT, eU, d, bZ, hC, hD, hE, b0, aR int32
	var eV, eW, hF, eX, aS, b1, hG, eY, b2, eZ, e0, ab, e1, e2, r, i int32
	var D, aT, hH, b3, ac, e3, e4, e5, e6, aU, e7, hI, hJ, e8, e9, ad int32
	var b4, hK, fa, hL, fb, fc, hM, fd, aV, hN, b5, b6, aW, fe, ff, hO int32
	var aX, b7, aY, hP, fg, ae, fh, fi, hQ, fj, fk, hR, fl, b8, hS, hT int32
	var fm, b9, fn, fo, af, fp, hU, hV, ca, cb, cc, hW, fq, hX, E, hY int32
	var fr, fs, ft, hZ, h0, aZ, fu, h1, h2, fv, fw, fx, fy, fz, fA, a0 int32
	var h3, cd, ce, h4, fB, fC, h5, fD, fE, h6, fF, fG, h7, f int32
	var a1, h8, a2, fH, fI, h9, fJ, fK, k, a3, ia, s, fL, a4, F, j float64
	var fM, fN, l, fO, fP, ib, fQ, n, ic, ag, G, fR, id, ah, H, fS float64
	var fT, fU, ie, ai, I, fV, e float64
	var aj, fW, fX, ig, ih, ak, ii, ij, ik, il, im, in, a5, io, ip, iq int64
	var ir, t, is, it, iu, cf, iv, iw, cg, ix, fY, iy, iz, iA, iB, fZ int64
	var u, f0, iC, iD, f1, f2, f3, f4, iE, iF, f5, f6, iG, iH, iI, iJ int64
	var f7, v, f8, iK, iL, iM, iN, f9, ga, iO, iP, gb, iQ, iR, gc, iS int64
	var iT, iU, iV, gd, ge, iW, iX, gf, iY, iZ, i0, gg, i1, i2, i3, i4 int64
	var gh, gi, i5, i6, gj, i7, i8 int64
	gk = m.G0
	b = gk - 704
	m.G0 = b
	a1 = *(*float64)(unsafe.Add(a, uint32(l2)))
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(aj) != 7 {
		a2 = a1
		ak = aj
		goto u
	}
	if base.I32_trunc_sat_f64_u(a1) == 0 {
		a2 = a1
		ak = aj
		goto u
	}
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = aj
	fW = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = fW
	fX = 195
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = fX
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = fW
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = fX
	ig = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = ig
	Fn660(m, b+656, b+592, b+576)
	a = m.M
	gl = m.ExcPending
	if gl != 0 {
		goto e
	}
	h8 = *(*float64)(unsafe.Add(a, uint32(b)+656))
	ih = *(*int64)(unsafe.Add(a, uint32(b)+664))
	a2 = h8
	ak = ih
u:
	ch = base.I32_wrap_i64(ak)
	if ch != 5 {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = a2
v:
	im = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = in
	a5 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a5 == 0 {
		goto w
	}
	fH = *(*float64)(unsafe.Add(a, uint32(l1)))
	o = base.I32_trunc_sat_f64_u(fH)
	if a5 != 7 {
		goto T
	}
	if o == 0 {
		goto w
	}
T:
	g = base.I32_wrap_i64(a5)
	if g == 7 {
		goto U
	}
	if g != 33 {
		goto V
	}
	io = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ir
	Fn818(m, b+624, b+432, b+416)
	a = m.M
	gn = m.ExcPending
	if gn != 0 {
		goto e
	}
	fI = float64(1)
	h9 = *(*float64)(unsafe.Add(a, uint32(b)+624))
	if base.I32_trunc_sat_f64_u(h9) != 0 {
		goto W
	}
	fJ = float64(0)
X:
	gp = *(*int32)(unsafe.Add(a, uint32(b)+632))
	if gp != 0 {
		goto Y
	}
	fK = fJ
Z:
	e = fK
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 704
	return
e:
	return
S:
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ak
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = a2
	if ch&-129 == 67 {
		ii = *(*int64)(unsafe.Add(a, uint32(b)+696))
		*(*int64)(unsafe.Add(a, uint32(b)+680)) = ii
		ij = *(*int64)(unsafe.Add(a, uint32(b)+688))
		*(*int64)(unsafe.Add(a, uint32(b)+672)) = ij
		goto v
	}
	ik = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = il
	Fn575(m, b+672, b+560)
	a = m.M
	gm = m.ExcPending
	if gm != 0 {
		goto e
	}
	goto v
p:
	if o == 0 {
		f = ci
		goto d
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	D = i + o
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(D)+6)))
	if aT != 0 {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = a5
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = fH
	hH = *(*int32)(unsafe.Add(a, uint32(D)))
	b3 = hH * 20
	ac = *(*int32)(unsafe.Add(a, uint32(D)+12))
	e3 = b3 + ac
	if al != 5 {
		goto ab
	}
	if b3 < 1 {
		goto k
	}
	e4 = base.I32_trunc_sat_f64_u(k)
	e5 = 2147483647
	if uint32(e4) < uint32(e5) {
		goto ac
	}
	e6 = e5
ad:
	aU = ac
ae:
	e7 = i + aU
	hI = *(*int32)(unsafe.Add(a, uint32(e7+4)))
	if hI != e6 {
		goto af
	}
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(e7+18))))
	if hJ&255 == 5 {
		E = aU
		goto g
	}
af:
	e8 = aU + 20
	if e8 < e3 {
		aU = e8
		goto ae
	}
k:
	f = 0
d:
	if f != 0 {
		goto ag
	}
	fV = float64(0)
ah:
	e = fV
	goto c
l:
	e1 = (int32(uint32(ab)>>15) ^ ab) * -2048144777
	e2 = (int32(uint32(e1)>>13) ^ e1) * -1028477379
	r = int32(uint32(e2)>>16) ^ e2
	goto p
ai:
	b0 = a7 + w
	if a7 < 4 {
		aS = w
		b1 = 374761393
		goto aj
	}
	aR = w
	eV = 374761393
ak:
	eW = aR + 4
	hF = *(*int32)(unsafe.Add(a, uint32(am+4+aR)))
	eX = base.I32_rotl(hF*-1028477379+eV, int32(17)) * 668265263
	if aR+8 <= b0 {
		aR = eW
		eV = eX
		goto ak
	}
	aS = eW
	b1 = eX
aj:
	if b0 == aS {
		b2 = b1
		goto al
	}
	hG = *(*int32)(unsafe.Add(a, uint32(am+aS)+4))
	eY = -1
	b2 = base.I32_rotl(hG&int32(int64(eY<<(uint((b0-aS)<<3)%32))^int64(eY))*-1028477379+b1, int32(17)) * 668265263
al:
	eZ = (int32(uint32(b2)>>15) ^ b2) * -2048144777
	e0 = (int32(uint32(eZ)>>13) ^ eZ) * -1028477379
	r = int32(uint32(e0)>>16) ^ e0
	goto p
V:
	if 11 < uint32(g+-80) {
		goto am
	}
	is = *(*int64)(unsafe.Add(a, uint32(b)+648))
	if is&4294967167 != 67 {
		goto f
	}
	it = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iu
	Fn615(m, b+688, b+144)
	a = m.M
	gr = m.ExcPending
	if gr != 0 {
		goto e
	}
	cf = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if base.I32_wrap_i64(cf) != 1 {
		goto f
	}
	a3 = *(*float64)(unsafe.Add(a, uint32(b)+688))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cf
	if cf == 1 {
		s = a3
		goto an
	}
	iv = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b))) = iw
	Fn782(m, b+688, b)
	a = m.M
	gs = m.ExcPending
	if gs != 0 {
		goto e
	}
	ia = *(*float64)(unsafe.Add(a, uint32(b)+688))
	s = ia
an:
	fL = float64(0)
	if base.F64_gt(s, fL) == 0 {
		goto x
	}
	if base.F64_le(s, float64(2.147483647e+09)) == 0 {
		goto x
	}
	if base.F64_eq(s, base.F64_trunc(s)) != 0 {
		goto ao
	}
x:
	if base.F64_ne(base.F64_sub(s, base.F64_trunc(s)), float64(0)) != 0 {
		e = fL
		goto c
	}
ao:
	a4 = float64(0)
	gt = 0
	cB = *(*int32)(unsafe.Add(a, _consts[0]))
	ao = cB + o
	gu = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(cB+(gu-ap)+-4)))
	if aq < gt {
		j = a4
		goto m
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ao)))
	if -1 < cC {
		bf = cC
		goto y
	}
	if 83 <= uint32(g) {
		goto ap
	}
	L = 1
q:
	bd = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	if -1 < bd {
		goto aq
	}
	if aq < ap {
		j = a4
		goto m
	}
	F = base.F64_floor(base.F64_div(base.F64_convert_i32_s(aq-ap), base.F64_convert_i32_u(L)))
	if base.F64_gt(F, float64(-2.147483649e+09)) == 0 {
		goto z
	}
	if base.F64_lt(F, float64(2.147483648e+09)) == 0 {
		goto z
	}
	be = base.I32_trunc_sat_f64_s(F)
ar:
	if be < 0 {
		j = a4
		goto m
	}
	bf = be
y:
	j = base.F64_convert_i32_u(bf)
m:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto A
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto A
	}
	cJ = base.I32_trunc_sat_f64_s(j)
as:
	e = base.F64_convert_i32_u(base.F64_ge(a3, float64(0)) & base.F64_lt(a3, base.F64_convert_i32_s(cJ)))
	goto c
w:
	Fn2001(m, 42, 5480)
	a = m.M
	gq = m.ExcPending
	if gq != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
U:
	ci = 0
	k = *(*float64)(unsafe.Add(a, uint32(b)+640))
	t = *(*int64)(unsafe.Add(a, uint32(b)+648))
	al = base.I32_wrap_i64(t)
	if al == 5 {
		r = ci
		goto p
	}
	a6 = base.I32_trunc_sat_f64_u(k)
	cj = 2147483647
	if uint32(a6) < uint32(cj) {
		goto at
	}
	w = cj
au:
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	a7 = *(*int32)(unsafe.Add(a, uint32(am+a6)))
	if al != 67 {
		goto ai
	}
	ck = 1
	cl = a7 << (uint(ck) % 32)
	if ck <= cl {
		goto av
	}
	ab = 374761393
	goto l
W:
	fJ = fI
	goto X
Y:
	fK = fI
	goto Z
at:
	w = a6
	goto au
av:
	cm = cl + w
	cn = 0
	a8 = cn
	co = cn
	a9 = 374761393
	J = w + 2
aw:
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(am+J+2))))
	cq = int32(int64(cp&255<<(uint(a8)%32)) | int64(co))
	cr = a8 + 8
	if cr != 32 {
		an = cr
		ba = cq
		K = a9
		goto ax
	}
	cs = 0
	an = cs
	ba = cs
	K = base.I32_rotl(cq*-1028477379+a9, int32(17)) * 668265263
ax:
	ct = int32(uint32(cp) >> 8)
	if ct == 0 {
		bb = an
		bc = ba
		goto ay
	}
	cu = int32(int64(ct<<(uint(an)%32)) | int64(ba))
	cv = an + 8
	if cv == 32 {
		goto az
	}
	bb = cv
	bc = cu
ay:
	if cm <= J {
		goto aA
	}
	cy = bb
	cz = bc
	cA = K
aB:
	a8 = cy
	co = cz
	a9 = cA
	J = J + 2
	goto aw
aA:
	if bb == 0 {
		ab = K
		goto l
	}
	ab = base.I32_rotl(bc*-1028477379+K, int32(17)) * 668265263
	goto l
az:
	cw = base.I32_rotl(cu*-1028477379+K, int32(17)) * 668265263
	cx = 0
	if J < cm {
		cy = cx
		cz = cx
		cA = cw
		goto aB
	}
	ab = cw
	goto l
a:
	fT = float64(0)
	bZ = d + o
	hC = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if uint32(hC) <= uint32(ar) {
		e = fT
		goto c
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	if uint32(hD) <= uint32(ar) {
		e = fT
		goto c
	}
	hE = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	i0 = *(*int64)(unsafe.Add(a, uint32(d+hE+ar<<3)))
	if i0 != 0 {
		goto aC
	}
	fU = float64(0)
aD:
	e = fU
	goto c
h:
	e = float64(1)
	goto c
r:
	eh = base.I32_trunc_sat_f64_u(fN)
	if eh == 0 {
		d = c
		goto a
	}
	B = c + eh
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(B)+6)))
	if aJ != 0 {
		goto aE
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = fZ
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = fN
	hb = *(*int32)(unsafe.Add(a, uint32(B)))
	bN = hb * 20
	X = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ei = bN + X
	if as != 5 {
		goto aF
	}
	if bN < 1 {
		d = c
		goto a
	}
	ej = base.I32_trunc_sat_f64_u(l)
	ek = 2147483647
	if uint32(ej) < uint32(ek) {
		goto aG
	}
	el = ek
aH:
	aK = X
aI:
	em = c + aK
	hc = *(*int32)(unsafe.Add(a, uint32(em+4)))
	if hc != el {
		goto aJ
	}
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(em+18))))
	if hd&255 == 5 {
		C = aK
		goto i
	}
aJ:
	en = aK + 20
	if ei <= en {
		d = c
		goto a
	}
	aK = en
	goto aI
n:
	ef = (int32(uint32(W)>>15) ^ W) * -2048144777
	eg = (int32(uint32(ef)>>13) ^ ef) * -1028477379
	q = int32(uint32(eg)>>16) ^ eg
	goto r
aK:
	bK = bi + x
	if bi < 4 {
		aI = x
		bL = 374761393
		goto aL
	}
	aH = x
	d9 = 374761393
aM:
	ea = aH + 4
	g9 = *(*int32)(unsafe.Add(a, uint32(c+4+aH)))
	eb = base.I32_rotl(g9*-1028477379+d9, int32(17)) * 668265263
	if aH+8 <= bK {
		aH = ea
		d9 = eb
		goto aM
	}
	aI = ea
	bL = eb
aL:
	if bK == aI {
		bM = bL
		goto aN
	}
	ha = *(*int32)(unsafe.Add(a, uint32(c+aI)+4))
	ec = -1
	bM = base.I32_rotl(ha&int32(int64(ec<<(uint((bK-aI)<<3)%32))^int64(ec))*-1028477379+bL, int32(17)) * 668265263
aN:
	ed = (int32(uint32(bM)>>15) ^ bM) * -2048144777
	ee = (int32(uint32(ed)>>13) ^ ed) * -1028477379
	q = int32(uint32(ee)>>16) ^ ee
	goto r
f:
	iI = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iI
	iJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iJ
	Fn662(m, b+688, b+128)
	a = m.M
	gF = m.ExcPending
	if gF != 0 {
		goto e
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if base.I32_wrap_i64(f7) != 7 {
		goto b
	}
	fQ = *(*float64)(unsafe.Add(a, uint32(b)+688))
	n = *(*float64)(unsafe.Add(a, uint32(b)+640))
	v = *(*int64)(unsafe.Add(a, uint32(b)+648))
	au = base.I32_wrap_i64(v)
	if au == 5 {
		p = 0
		goto B
	}
	bo = base.I32_trunc_sat_f64_u(n)
	c4 = 2147483647
	if uint32(bo) < uint32(c4) {
		goto aO
	}
	y = c4
aP:
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	bp = *(*int32)(unsafe.Add(a, uint32(av+bo)))
	if au != 67 {
		goto aQ
	}
	c5 = 1
	c6 = bp << (uint(c5) % 32)
	if c5 <= c6 {
		goto aR
	}
	R = 374761393
s:
	ds = (int32(uint32(R)>>15) ^ R) * -2048144777
	dt = (int32(uint32(ds)>>13) ^ ds) * -1028477379
	p = int32(uint32(dt)>>16) ^ dt
B:
	du = base.I32_trunc_sat_f64_u(fQ)
	if du == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	z = h + du
	az = int32(*(*uint16)(unsafe.Add(a, uint32(z)+6)))
	if az != 0 {
		goto aS
	}
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f7
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = fQ
	gI = *(*int32)(unsafe.Add(a, uint32(z)))
	by = gI * 20
	S = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dv = by + S
	if au != 5 {
		goto aT
	}
	if by < 1 {
		goto b
	}
	dw = base.I32_trunc_sat_f64_u(n)
	dx = 2147483647
	if uint32(dw) < uint32(dx) {
		goto aU
	}
	dy = dx
aV:
	aA = S
aW:
	dz = h + aA
	gJ = *(*int32)(unsafe.Add(a, uint32(dz+4)))
	if gJ != dy {
		goto aX
	}
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(dz+18))))
	if gK&255 == 5 {
		A = aA
		goto j
	}
aX:
	dA = aA + 20
	if dA < dv {
		aA = dA
		goto aW
	}
b:
	e = float64(0)
	goto c
am:
	switch g + -67 {
	case 0:
		goto C
	case 1, 2, 3, 4:
		goto f
	case 5:
		goto aY
	default:
	}
	if g == 36 {
		goto C
	}
	if g != 195 {
		goto f
	}
C:
	fM = *(*float64)(unsafe.Add(a, uint32(b)+640))
	cg = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = 0
	cK = *(*int32)(unsafe.Add(a, _consts[0]))
	cL = *(*int32)(unsafe.Add(a, uint32(cK+o)))
	ix = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ix
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = cg
	bg = Fn802(m, b+400)
	a = m.M
	gv = m.ExcPending
	if gv != 0 {
		goto e
	}
	if bg == -1 {
		goto aZ
	}
	if bg < cL {
		goto a0
	}
	fY = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = fY
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = fY
o:
	fP = float64(1)
	gE = *(*int32)(unsafe.Add(a, uint32(b)+616))
	if gE != 0 {
		e = fP
		goto c
	}
	ib = *(*float64)(unsafe.Add(a, uint32(b)+608))
	if base.I32_trunc_sat_f64_u(ib) != 0 {
		e = fP
		goto c
	}
	goto f
ap:
	if !(85 <= uint32(g)) {
		L = 2
		goto q
	}
	if !(87 <= uint32(g)) {
		L = 4
		goto q
	}
	if g == 90 {
		goto a1
	}
	cD = 8
a2:
	if g == 89 {
		goto a3
	}
	cE = cD
a4:
	L = cE
	goto q
a1:
	cD = 4
	goto a2
a3:
	cE = 2
	goto a4
z:
	if base.F64_lt(F, float64(0)) != 0 {
		goto a5
	}
	cF = 2147483647
a6:
	if base.F64_ne(F, F) != 0 {
		goto a7
	}
	cG = cF
a8:
	be = cG
	goto ar
aq:
	if bd*L+ap <= aq {
		bf = bd
		goto y
	}
	j = a4
	goto m
a5:
	cF = -2147483648
	goto a6
a7:
	cG = 0
	goto a8
A:
	if base.F64_lt(j, float64(0)) != 0 {
		goto a9
	}
	cH = 2147483647
ba:
	if base.F64_ne(j, j) != 0 {
		goto bb
	}
	cI = cH
bc:
	cJ = cI
	goto as
a9:
	cH = -2147483648
	goto ba
bb:
	cI = 0
	goto bc
a0:
	*(*float64)(unsafe.Add(a, uint32(b)+656)) = base.F64_convert_i32_u(o)
	fO = base.F64_convert_i32_s(bg)
	if g != 195 {
		goto bd
	}
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = fO
	f3 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f3
	f4 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f4
	iE = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = iE
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = f3
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f4
	iF = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iF
	Fn697(m, b+608, b+352, b+336)
	a = m.M
	gC = m.ExcPending
	if gC != 0 {
		goto e
	}
	goto o
aZ:
	if base.I32_wrap_i64(cg) != 195 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = cg
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = fM
	gA = *(*int32)(unsafe.Add(a, uint32(cK+base.I32_trunc_sat_f64_u(fM))))
	if gA != 6 {
		goto t
	}
	f0 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f0
	iC = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = iC
	iD = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = iD
	f1 = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f0
	gB = Fn2093(m, b+320, b+304)
	a = m.M
	if gB == 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+608)) = base.F64_convert_i32_s(cL)
	goto o
aY:
	iy = *(*int64)(unsafe.Add(a, uint32(b)+648))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = iy
	iz = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = iz
	ar = Fn802(m, b+288)
	a = m.M
	gw = m.ExcPending
	if gw != 0 {
		goto e
	}
	if ar == -1 {
		goto f
	}
	iA = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = iB
	Fn662(m, b+688, b+272)
	a = m.M
	gx = m.ExcPending
	if gx != 0 {
		goto e
	}
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	if base.I32_wrap_i64(fZ) != 7 {
		gy = *(*int32)(unsafe.Add(a, _consts[0]))
		d = gy
		goto a
	}
	fN = *(*float64)(unsafe.Add(a, uint32(b)+688))
	gz = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	l = *(*float64)(unsafe.Add(a, uint32(b)+640))
	u = *(*int64)(unsafe.Add(a, uint32(b)+648))
	as = base.I32_wrap_i64(u)
	if as == 5 {
		q = gz
		goto r
	}
	bh = base.I32_trunc_sat_f64_u(l)
	cM = 2147483647
	if uint32(bh) < uint32(cM) {
		goto be
	}
	x = cM
bf:
	bi = *(*int32)(unsafe.Add(a, uint32(c+bh)))
	if as != 67 {
		goto aK
	}
	cN = 1
	cO = bi << (uint(cN) % 32)
	if cN <= cO {
		goto bg
	}
	W = 374761393
	goto n
be:
	x = bh
	goto bf
bg:
	cP = cO + x
	cQ = 0
	bj = cQ
	cR = cQ
	bk = 374761393
	N = x + 2
bh:
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(c+N+2))))
	cT = int32(int64(cS&255<<(uint(bj)%32)) | int64(cR))
	cU = bj + 8
	if cU != 32 {
		at = cU
		bl = cT
		O = bk
		goto bi
	}
	cV = 0
	at = cV
	bl = cV
	O = base.I32_rotl(cT*-1028477379+bk, int32(17)) * 668265263
bi:
	cW = int32(uint32(cS) >> 8)
	if cW == 0 {
		bm = at
		bn = bl
		goto bj
	}
	cX = int32(int64(cW<<(uint(at)%32)) | int64(bl))
	cY = at + 8
	if cY == 32 {
		goto bk
	}
	bm = cY
	bn = cX
bj:
	if cP <= N {
		goto bl
	}
	c1 = bm
	c2 = bn
	c3 = O
bm:
	bj = c1
	cR = c2
	bk = c3
	N = N + 2
	goto bh
bl:
	if bm == 0 {
		W = O
		goto n
	}
	W = base.I32_rotl(bn*-1028477379+O, int32(17)) * 668265263
	goto n
bk:
	cZ = base.I32_rotl(cX*-1028477379+O, int32(17)) * 668265263
	c0 = 0
	if N < cP {
		c1 = c0
		c2 = c0
		c3 = cZ
		goto bm
	}
	W = cZ
	goto n
t:
	f2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = f2
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = f2
	goto o
bd:
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = fO
	f5 = 67
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = f5
	f6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f6
	iG = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = iG
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = f5
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f6
	iH = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = iH
	Fn697(m, b+608, b+384, b+368)
	a = m.M
	gD = m.ExcPending
	if gD != 0 {
		goto e
	}
	goto o
aO:
	y = bo
	goto aP
aQ:
	bv = bp + y
	if bp < 4 {
		ay = y
		bw = 374761393
		goto bn
	}
	ax = y
	dm = 374761393
bo:
	dn = ax + 4
	gG = *(*int32)(unsafe.Add(a, uint32(av+4+ax)))
	do = base.I32_rotl(gG*-1028477379+dm, int32(17)) * 668265263
	if ax+8 <= bv {
		ax = dn
		dm = do
		goto bo
	}
	ay = dn
	bw = do
bn:
	if bv == ay {
		bx = bw
		goto bp
	}
	gH = *(*int32)(unsafe.Add(a, uint32(av+ay)+4))
	dp = -1
	bx = base.I32_rotl(gH&int32(int64(dp<<(uint((bv-ay)<<3)%32))^int64(dp))*-1028477379+bw, int32(17)) * 668265263
bp:
	dq = (int32(uint32(bx)>>15) ^ bx) * -2048144777
	dr = (int32(uint32(dq)>>13) ^ dq) * -1028477379
	p = int32(uint32(dr)>>16) ^ dr
	goto B
aR:
	c7 = c6 + y
	c8 = 0
	bq = c8
	c9 = c8
	br = 374761393
	P = y + 2
bq:
	da = int32(*(*uint16)(unsafe.Add(a, uint32(av+P+2))))
	db = int32(int64(da&255<<(uint(bq)%32)) | int64(c9))
	dc = bq + 8
	if dc != 32 {
		aw = dc
		bs = db
		Q = br
		goto br
	}
	dd = 0
	aw = dd
	bs = dd
	Q = base.I32_rotl(db*-1028477379+br, int32(17)) * 668265263
br:
	de = int32(uint32(da) >> 8)
	if de == 0 {
		bt = aw
		bu = bs
		goto bs
	}
	df = int32(int64(de<<(uint(aw)%32)) | int64(bs))
	dg = aw + 8
	if dg == 32 {
		goto bt
	}
	bt = dg
	bu = df
bs:
	if c7 <= P {
		goto bu
	}
	dj = bt
	dk = bu
	dl = Q
bv:
	bq = dj
	c9 = dk
	br = dl
	P = P + 2
	goto bq
bu:
	if bt == 0 {
		R = Q
		goto s
	}
	R = base.I32_rotl(bu*-1028477379+Q, int32(17)) * 668265263
	goto s
bt:
	dh = base.I32_rotl(df*-1028477379+Q, int32(17)) * 668265263
	di = 0
	if P < c7 {
		dj = di
		dk = di
		dl = dh
		goto bv
	}
	R = dh
	goto s
D:
	if d8 != 0 {
		goto h
	}
	goto b
E:
	if base.F64_lt(G, float64(0)) != 0 {
		goto bw
	}
	d6 = 2147483647
bx:
	if base.F64_ne(G, G) != 0 {
		goto by
	}
	d7 = d6
bz:
	d8 = d7
	goto D
aS:
	if au != 5 {
		goto bA
	}
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if dT == 0 {
		goto b
	}
	g0 = *(*int32)(unsafe.Add(a, _consts[21]))
	g1 = *(*int32)(unsafe.Add(a, uint32(h+g0+az*24)+8))
	aF = g1 + h + 17
	dU = dT
bB:
	g2 = *(*int32)(unsafe.Add(a, uint32(aF+-5)))
	if g2 != base.I32_trunc_sat_f64_u(n) {
		goto bC
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if g3&255 == 5 {
		goto h
	}
bC:
	dV = dU + -1
	if dV == 0 {
		goto b
	}
	aF = aF + 12
	dU = dV
	goto bB
j:
	if A == 0 {
		goto b
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	G = base.F64_add(base.F64_div(base.F64_convert_i32_s(A-gZ), float64(20)), float64(1))
	if base.F64_gt(G, float64(-2.147483649e+09)) == 0 {
		goto E
	}
	if base.F64_lt(G, float64(2.147483648e+09)) == 0 {
		goto E
	}
	d8 = base.I32_trunc_sat_f64_s(G)
	goto D
aT:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if dB&8 != 0 {
		goto bD
	}
	if by < 1 {
		goto b
	}
	T = S
bE:
	bz = h + T
	gL = *(*int32)(unsafe.Add(a, uint32(bz)))
	if gL != p {
		goto bF
	}
	dC = *(*int32)(unsafe.Add(a, uint32(bz+4)))
	if dC == base.I32_trunc_sat_f64_u(n) {
		A = T
		goto j
	}
	f8 = int64(*(*uint8)(unsafe.Add(a, uint32(bz+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(dC)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f8
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = f8
	iK = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iL
	gM = Fn2093(m, b+32, b+16)
	a = m.M
	if gM != 0 {
		A = T
		goto j
	}
bF:
	dD = T + 20
	if dD < dv {
		T = dD
		goto bE
	}
	goto b
aU:
	dy = dw
	goto aV
bD:
	if dB&32 == 0 {
		goto bG
	}
	iM = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iM
	iN = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iN
	dE = b + 688
	gN = 0
	dF = *(*int32)(unsafe.Add(a, _consts[0]))
	ic = *(*float64)(unsafe.Add(a, uint32(b+80)))
	aB = dF + base.I32_trunc_sat_f64_u(ic)
	gO = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	bA = dF + gO
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+19)))
	aC = bB & 31
	dG = *(*int32)(unsafe.Add(a, uint32(aB)))
	dH = int32(1) << (uint(bB) % 32)
	if dH < 16 {
		aD = gN
		goto F
	}
	if 15 < uint32(aC) {
		goto bH
	}
	ag = base.F64_convert_i32_u(int32(5) << (uint(aC) % 32))
bI:
	if base.F64_gt(ag, float64(-2.147483649e+09)) == 0 {
		goto G
	}
	if base.F64_lt(ag, float64(2.147483648e+09)) == 0 {
		goto G
	}
	aD = base.I32_trunc_sat_f64_s(ag)
F:
	bC = int32(int64(bA) + int64(int32(20)<<(uint(bB)%32)))
	if aD == 0 {
		goto bJ
	}
	base.MemoryFill(m, bC, int32(0), aD)
bJ:
	if dG < 1 {
		goto bK
	}
	aE = 0
bL:
	gQ = *(*int32)(unsafe.Add(a, uint32(bA+aE*20)))
	dI = gQ
bM:
	U = dI & int32(int64(int32(2)<<(uint(aC)%32))+int64(int32(-1)))
	if dH < 32769 {
		goto bN
	}
	dJ = 2
	dK = bC + int32(uint32(U)>>(uint(dJ)%32))*20 + U<<(uint(dJ)%32)&12
	gR = *(*int32)(unsafe.Add(a, uint32(dK)))
	if gR != 0 {
		goto H
	}
	dL = aE + 1
	*(*int32)(unsafe.Add(a, uint32(dK))) = dL
	bD = dL
bO:
	if bD != dG {
		aE = bD
		goto bL
	}
bK:
	f9 = 0
	*(*int64)(unsafe.Add(a, uint32(dE))) = f9
	*(*int64)(unsafe.Add(a, uint32(dE)+8)) = f9
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+4)))
	gU = gT & 223
	*(*uint8)(unsafe.Add(a, uint32(aB)+4)) = uint8(gU)
bG:
	dO = h + S
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(dO)+19)))
	dP = int32(int64(dO) + int64(int32(20)<<(uint(bE)%32)))
	dQ = p
bP:
	V = dQ & int32(int64(int32(2)<<(uint(bE)%32))+int64(int32(-1)))
	if int32(1)<<(uint(bE)%32) < 32769 {
		goto bQ
	}
	dR = 2
	gV = *(*int32)(unsafe.Add(a, uint32(dP+int32(uint32(V)>>(uint(dR)%32))*20+V<<(uint(dR)%32)&12)))
	bF = gV
bR:
	if bF == 0 {
		goto b
	}
	bG = S + -20 + bF*20
	bH = h + bG
	gX = *(*int32)(unsafe.Add(a, uint32(bH)))
	if gX != p {
		goto bS
	}
	dS = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	if dS == base.I32_trunc_sat_f64_u(n) {
		A = bG
		goto j
	}
	ga = int64(*(*uint8)(unsafe.Add(a, uint32(bH)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(dS)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ga
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ga
	iO = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iO
	iP = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iP
	gY = Fn2093(m, b+64, b+48)
	a = m.M
	if gY != 0 {
		A = bG
		goto j
	}
bS:
	dQ = V + 1
	goto bP
G:
	gP = Fn1990(m, ag)
	a = m.M
	aD = gP
	goto F
bH:
	ag = base.F64_convert_i32_s(int32(10) << (uint(aC) % 32))
	goto bI
bT:
	dN = aE + 1
	*(*uint16)(unsafe.Add(a, uint32(dM))) = uint16(dN)
	bD = dN
	goto bO
H:
	dI = U + 1
	goto bM
bN:
	dM = bC + U>>3*20 + U<<1&14
	gS = int32(*(*uint16)(unsafe.Add(a, uint32(dM))))
	if gS == 0 {
		goto bT
	}
	goto H
bQ:
	gW = int32(*(*uint16)(unsafe.Add(a, uint32(dP+V>>3*20+V<<1&14))))
	bF = gW
	goto bR
bA:
	if az == 1 {
		goto b
	}
	dW = *(*int32)(unsafe.Add(a, _consts[21]))
	dX = az * 24
	dY = dW + dX
	dZ = h + dY
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(dZ)+6)))
	if 11 < uint32(aG) {
		goto bU
	}
	if aG == 0 {
		goto b
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(dZ)+8))
	bI = h + g4 + 8
	bJ = 0
bV:
	g5 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if g5 == p {
		goto bW
	}
	d0 = bJ + 1
	if aG != d0 {
		bI = bI + 12
		bJ = d0
		goto bV
	}
	goto b
I:
	fR = float64(1)
	g7 = *(*int32)(unsafe.Add(a, uint32(h+d3+dX)+8))
	d4 = h + g7 + d2*12
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	if d5 == base.I32_trunc_sat_f64_u(n) {
		e = fR
		goto c
	}
	gb = int64(*(*uint8)(unsafe.Add(a, uint32(d4+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(d5)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gb
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gb
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iR
	g8 = Fn2093(m, b+112, b+96)
	a = m.M
	if g8 == 0 {
		goto b
	}
	e = fR
	goto c
bW:
	d2 = bJ + 1
	d3 = dW
	goto I
bU:
	d1 = Fn1188(m, dY, aG, p)
	a = m.M
	if d1 == 0 {
		goto b
	}
	g6 = *(*int32)(unsafe.Add(a, _consts[21]))
	d2 = d1
	d3 = g6
	goto I
bw:
	d6 = -2147483648
	goto bx
by:
	d7 = 0
	goto bz
J:
	if base.F64_lt(H, float64(0)) != 0 {
		goto bX
	}
	eT = 2147483647
bY:
	if base.F64_ne(H, H) != 0 {
		goto bZ
	}
	eU = eT
b0:
	if eU == 0 {
		d = c
		goto a
	}
	goto h
aE:
	if as != 5 {
		goto b1
	}
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if eG == 0 {
		d = c
		goto a
	}
	ht = *(*int32)(unsafe.Add(a, _consts[21]))
	hu = *(*int32)(unsafe.Add(a, uint32(c+ht+aJ*24)+8))
	aP = hu + c + 17
	eH = eG
b2:
	hv = *(*int32)(unsafe.Add(a, uint32(aP+-5)))
	if hv != base.I32_trunc_sat_f64_u(l) {
		goto b3
	}
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if hw&255 == 5 {
		goto h
	}
b3:
	eI = eH + -1
	if eI == 0 {
		d = c
		goto a
	}
	aP = aP + 12
	eH = eI
	goto b2
i:
	if C == 0 {
		d = c
		goto a
	}
	hs = *(*int32)(unsafe.Add(a, uint32(B)+12))
	H = base.F64_add(base.F64_div(base.F64_convert_i32_s(C-hs), float64(20)), float64(1))
	if base.F64_gt(H, float64(-2.147483649e+09)) == 0 {
		goto J
	}
	if base.F64_lt(H, float64(2.147483648e+09)) == 0 {
		goto J
	}
	if base.I32_trunc_sat_f64_s(H) == 0 {
		d = c
		goto a
	}
	goto h
aF:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if eo&8 != 0 {
		goto b4
	}
	if bN < 1 {
		d = c
		goto a
	}
	Y = X
b5:
	bO = c + Y
	he = *(*int32)(unsafe.Add(a, uint32(bO)))
	if he != q {
		goto b6
	}
	ep = *(*int32)(unsafe.Add(a, uint32(bO+4)))
	if ep == base.I32_trunc_sat_f64_u(l) {
		C = Y
		goto i
	}
	gc = int64(*(*uint8)(unsafe.Add(a, uint32(bO+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(ep)
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gc
	iS = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = iS
	iT = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = iT
	hf = Fn2093(m, b+176, b+160)
	a = m.M
	if hf != 0 {
		C = Y
		goto i
	}
b6:
	eq = Y + 20
	if ei <= eq {
		d = c
		goto a
	}
	Y = eq
	goto b5
aG:
	el = ej
	goto aH
b4:
	if eo&32 == 0 {
		goto b7
	}
	iU = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = iV
	er = b + 688
	hg = 0
	es = *(*int32)(unsafe.Add(a, _consts[0]))
	id = *(*float64)(unsafe.Add(a, uint32(b+224)))
	aL = es + base.I32_trunc_sat_f64_u(id)
	hh = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	bP = es + hh
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+19)))
	aM = bQ & 31
	et = *(*int32)(unsafe.Add(a, uint32(aL)))
	eu = int32(1) << (uint(bQ) % 32)
	if eu < 16 {
		aN = hg
		goto K
	}
	if 15 < uint32(aM) {
		goto b8
	}
	ah = base.F64_convert_i32_u(int32(5) << (uint(aM) % 32))
b9:
	if base.F64_gt(ah, float64(-2.147483649e+09)) == 0 {
		goto L
	}
	if base.F64_lt(ah, float64(2.147483648e+09)) == 0 {
		goto L
	}
	aN = base.I32_trunc_sat_f64_s(ah)
K:
	bR = int32(int64(bP) + int64(int32(20)<<(uint(bQ)%32)))
	if aN == 0 {
		goto ca
	}
	base.MemoryFill(m, bR, int32(0), aN)
ca:
	if et < 1 {
		goto cb
	}
	aO = 0
cc:
	hj = *(*int32)(unsafe.Add(a, uint32(bP+aO*20)))
	ev = hj
cd:
	Z = ev & int32(int64(int32(2)<<(uint(aM)%32))+int64(int32(-1)))
	if eu < 32769 {
		goto ce
	}
	ew = 2
	ex = bR + int32(uint32(Z)>>(uint(ew)%32))*20 + Z<<(uint(ew)%32)&12
	hk = *(*int32)(unsafe.Add(a, uint32(ex)))
	if hk != 0 {
		goto M
	}
	ey = aO + 1
	*(*int32)(unsafe.Add(a, uint32(ex))) = ey
	bS = ey
cf:
	if bS != et {
		aO = bS
		goto cc
	}
cb:
	gd = 0
	*(*int64)(unsafe.Add(a, uint32(er))) = gd
	*(*int64)(unsafe.Add(a, uint32(er)+8)) = gd
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+4)))
	hn = hm & 223
	*(*uint8)(unsafe.Add(a, uint32(aL)+4)) = uint8(hn)
b7:
	eB = c + X
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(eB)+19)))
	eC = int32(int64(eB) + int64(int32(20)<<(uint(bT)%32)))
	eD = q
cg:
	aa = eD & int32(int64(int32(2)<<(uint(bT)%32))+int64(int32(-1)))
	if int32(1)<<(uint(bT)%32) < 32769 {
		goto ch
	}
	eE = 2
	ho = *(*int32)(unsafe.Add(a, uint32(eC+int32(uint32(aa)>>(uint(eE)%32))*20+aa<<(uint(eE)%32)&12)))
	bU = ho
ci:
	if bU == 0 {
		d = c
		goto a
	}
	bV = X + -20 + bU*20
	bW = c + bV
	hq = *(*int32)(unsafe.Add(a, uint32(bW)))
	if hq != q {
		goto cj
	}
	eF = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	if eF == base.I32_trunc_sat_f64_u(l) {
		C = bV
		goto i
	}
	ge = int64(*(*uint8)(unsafe.Add(a, uint32(bW)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(eF)
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ge
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = ge
	iW = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = iW
	iX = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = iX
	hr = Fn2093(m, b+208, b+192)
	a = m.M
	if hr != 0 {
		C = bV
		goto i
	}
cj:
	eD = aa + 1
	goto cg
L:
	hi = Fn1990(m, ah)
	a = m.M
	aN = hi
	goto K
b8:
	ah = base.F64_convert_i32_s(int32(10) << (uint(aM) % 32))
	goto b9
ck:
	eA = aO + 1
	*(*uint16)(unsafe.Add(a, uint32(ez))) = uint16(eA)
	bS = eA
	goto cf
M:
	ev = Z + 1
	goto cd
ce:
	ez = bR + Z>>3*20 + Z<<1&14
	hl = int32(*(*uint16)(unsafe.Add(a, uint32(ez))))
	if hl == 0 {
		goto ck
	}
	goto M
ch:
	hp = int32(*(*uint16)(unsafe.Add(a, uint32(eC+aa>>3*20+aa<<1&14))))
	bU = hp
	goto ci
b1:
	if aJ == 1 {
		d = c
		goto a
	}
	eJ = *(*int32)(unsafe.Add(a, _consts[21]))
	eK = aJ * 24
	eL = eJ + eK
	eM = c + eL
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(eM)+6)))
	if 11 < uint32(aQ) {
		goto cl
	}
	if aQ == 0 {
		d = c
		goto a
	}
	hx = *(*int32)(unsafe.Add(a, uint32(eM)+8))
	bX = c + hx + 8
	bY = 0
cm:
	hy = *(*int32)(unsafe.Add(a, uint32(bX)))
	if hy == q {
		goto cn
	}
	eN = bY + 1
	if aQ == eN {
		d = c
		goto a
	}
	bX = bX + 12
	bY = eN
	goto cm
N:
	fS = float64(1)
	hA = *(*int32)(unsafe.Add(a, uint32(c+eQ+eK)+8))
	eR = c + hA + eP*12
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	if eS == base.I32_trunc_sat_f64_u(l) {
		e = fS
		goto c
	}
	gf = int64(*(*uint8)(unsafe.Add(a, uint32(eR+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(eS)
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gf
	iY = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = iZ
	hB = Fn2093(m, b+256, b+240)
	a = m.M
	if hB == 0 {
		d = c
		goto a
	}
	e = fS
	goto c
cn:
	eP = bY + 1
	eQ = eJ
	goto N
cl:
	eO = Fn1188(m, eL, aQ, q)
	a = m.M
	if eO == 0 {
		d = c
		goto a
	}
	hz = *(*int32)(unsafe.Add(a, _consts[21]))
	eP = eO
	eQ = hz
	goto N
bX:
	eT = -2147483648
	goto bY
bZ:
	eU = 0
	goto b0
aC:
	fU = float64(1)
	goto aD
aa:
	if al != 5 {
		goto co
	}
	ft = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if ft != 0 {
		goto cp
	}
	f = 0
	goto d
g:
	if E != 0 {
		goto cq
	}
	f = 0
	goto d
ab:
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if e9&8 != 0 {
		goto cr
	}
	if b3 < 1 {
		goto k
	}
	ad = ac
cs:
	b4 = i + ad
	hK = *(*int32)(unsafe.Add(a, uint32(b4)))
	if hK != r {
		goto ct
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b4+4)))
	if fa == base.I32_trunc_sat_f64_u(k) {
		E = ad
		goto g
	}
	gg = int64(*(*uint8)(unsafe.Add(a, uint32(b4+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(fa)
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = gg
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gg
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = i1
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = i2
	hL = Fn2093(m, b+464, b+448)
	a = m.M
	if hL != 0 {
		E = ad
		goto g
	}
ct:
	fb = ad + 20
	if fb < e3 {
		ad = fb
		goto cs
	}
	goto k
ac:
	e6 = e4
	goto ad
cr:
	if e9&32 == 0 {
		goto cu
	}
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+656))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = i3
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+664))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = i4
	fc = b + 688
	hM = 0
	fd = *(*int32)(unsafe.Add(a, _consts[0]))
	ie = *(*float64)(unsafe.Add(a, uint32(b+512)))
	aV = fd + base.I32_trunc_sat_f64_u(ie)
	hN = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	b5 = fd + hN
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+19)))
	aW = b6 & 31
	fe = *(*int32)(unsafe.Add(a, uint32(aV)))
	ff = int32(1) << (uint(b6) % 32)
	if ff < 16 {
		aX = hM
		goto O
	}
	if 15 < uint32(aW) {
		goto cv
	}
	ai = base.F64_convert_i32_u(int32(5) << (uint(aW) % 32))
cw:
	if base.F64_gt(ai, float64(-2.147483649e+09)) == 0 {
		goto P
	}
	if base.F64_lt(ai, float64(2.147483648e+09)) == 0 {
		goto P
	}
	aX = base.I32_trunc_sat_f64_s(ai)
O:
	b7 = int32(int64(b5) + int64(int32(20)<<(uint(b6)%32)))
	if aX == 0 {
		goto cx
	}
	base.MemoryFill(m, b7, int32(0), aX)
cx:
	if fe < 1 {
		goto cy
	}
	aY = 0
cz:
	hP = *(*int32)(unsafe.Add(a, uint32(b5+aY*20)))
	fg = hP
cA:
	ae = fg & int32(int64(int32(2)<<(uint(aW)%32))+int64(int32(-1)))
	if ff < 32769 {
		goto cB
	}
	fh = 2
	fi = b7 + int32(uint32(ae)>>(uint(fh)%32))*20 + ae<<(uint(fh)%32)&12
	hQ = *(*int32)(unsafe.Add(a, uint32(fi)))
	if hQ != 0 {
		goto Q
	}
	fj = aY + 1
	*(*int32)(unsafe.Add(a, uint32(fi))) = fj
	b8 = fj
cC:
	if b8 != fe {
		aY = b8
		goto cz
	}
cy:
	gh = 0
	*(*int64)(unsafe.Add(a, uint32(fc))) = gh
	*(*int64)(unsafe.Add(a, uint32(fc)+8)) = gh
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(aV)+4)))
	hT = hS & 223
	*(*uint8)(unsafe.Add(a, uint32(aV)+4)) = uint8(hT)
cu:
	fm = i + ac
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(fm)+19)))
	fn = int32(int64(fm) + int64(int32(20)<<(uint(b9)%32)))
	fo = r
cD:
	af = fo & int32(int64(int32(2)<<(uint(b9)%32))+int64(int32(-1)))
	if int32(1)<<(uint(b9)%32) < 32769 {
		goto cE
	}
	fp = 2
	hU = *(*int32)(unsafe.Add(a, uint32(fn+int32(uint32(af)>>(uint(fp)%32))*20+af<<(uint(fp)%32)&12)))
	ca = hU
cF:
	if ca == 0 {
		goto k
	}
	cb = ac + -20 + ca*20
	cc = i + cb
	hW = *(*int32)(unsafe.Add(a, uint32(cc)))
	if hW != r {
		goto cG
	}
	fq = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	if fq == base.I32_trunc_sat_f64_u(k) {
		E = cb
		goto g
	}
	gi = int64(*(*uint8)(unsafe.Add(a, uint32(cc)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(fq)
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gi
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gi
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = i6
	hX = Fn2093(m, b+496, b+480)
	a = m.M
	if hX != 0 {
		E = cb
		goto g
	}
cG:
	fo = af + 1
	goto cD
P:
	hO = Fn1990(m, ai)
	a = m.M
	aX = hO
	goto O
cv:
	ai = base.F64_convert_i32_s(int32(10) << (uint(aW) % 32))
	goto cw
cH:
	fl = aY + 1
	*(*uint16)(unsafe.Add(a, uint32(fk))) = uint16(fl)
	b8 = fl
	goto cC
Q:
	fg = ae + 1
	goto cA
cB:
	fk = b7 + ae>>3*20 + ae<<1&14
	hR = int32(*(*uint16)(unsafe.Add(a, uint32(fk))))
	if hR == 0 {
		goto cH
	}
	goto Q
cE:
	hV = int32(*(*uint16)(unsafe.Add(a, uint32(fn+af>>3*20+af<<1&14))))
	ca = hV
	goto cF
cq:
	hY = *(*int32)(unsafe.Add(a, uint32(D)+12))
	I = base.F64_add(base.F64_div(base.F64_convert_i32_s(E-hY), float64(20)), float64(1))
	if base.F64_gt(I, float64(-2.147483649e+09)) == 0 {
		goto cI
	}
	if base.F64_lt(I, float64(2.147483648e+09)) != 0 {
		f = base.I32_trunc_sat_f64_s(I)
		goto d
	}
cI:
	if base.F64_lt(I, float64(0)) != 0 {
		goto cJ
	}
	fr = 2147483647
cK:
	if base.F64_ne(I, I) != 0 {
		goto cL
	}
	fs = fr
cM:
	f = fs
	goto d
cJ:
	fr = -2147483648
	goto cK
cL:
	fs = 0
	goto cM
co:
	if aT != 1 {
		goto cN
	}
	f = 0
	goto d
cp:
	hZ = *(*int32)(unsafe.Add(a, _consts[21]))
	h0 = *(*int32)(unsafe.Add(a, uint32(i+hZ+aT*24)+8))
	aZ = h0 + i + 17
	fu = ft
cO:
	h1 = *(*int32)(unsafe.Add(a, uint32(aZ+-5)))
	if h1 != base.I32_trunc_sat_f64_u(k) {
		goto cP
	}
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if h2&255 == 5 {
		goto cQ
	}
cP:
	fv = fu + -1
	if fv != 0 {
		aZ = aZ + 12
		fu = fv
		goto cO
	}
	f = 0
	goto d
cQ:
	f = 1
	goto d
cN:
	fw = 0
	fx = *(*int32)(unsafe.Add(a, _consts[21]))
	fy = aT * 24
	fz = fx + fy
	fA = i + fz
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(fA)+6)))
	if 11 < uint32(a0) {
		goto cR
	}
	if a0 == 0 {
		f = fw
		goto d
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(fA)+8))
	cd = i + h3 + 8
	ce = 0
cS:
	h4 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if h4 == r {
		goto cT
	}
	fB = ce + 1
	if a0 != fB {
		cd = cd + 12
		ce = fB
		goto cS
	}
	f = 0
	goto d
R:
	h6 = *(*int32)(unsafe.Add(a, uint32(i+fE+fy)+8))
	fF = i + h6 + fD*12
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	if fG != base.I32_trunc_sat_f64_u(k) {
		goto cU
	}
	f = 1
	goto d
cT:
	fD = ce + 1
	fE = fx
	goto R
cR:
	fC = Fn1188(m, fz, a0, r)
	a = m.M
	if fC == 0 {
		f = fw
		goto d
	}
	h5 = *(*int32)(unsafe.Add(a, _consts[21]))
	fD = fC
	fE = h5
	goto R
cU:
	gj = int64(*(*uint8)(unsafe.Add(a, uint32(fF+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+672)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(fG)
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = gj
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = gj
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = i8
	h7 = Fn2093(m, b+544, b+528)
	a = m.M
	f = base.B2i32(h7 != 0)
	goto d
ag:
	fV = float64(1)
	goto ah
}
func Fn687(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ag, a1, cm, cn, gj, gk, gl, E, gm, gn, gp, gq, gr, gs, ah, gt int64
	var gu, gv, gw, co, cp, gx, gy, gz, cq, gA, cr, gB, gC, cs, gD, gE int64
	var gF, gG, gH, o, gI, gJ, gK, gL, ct, p, cu, gM, gN, gO, gP, cv int64
	var cw, gQ, gR, cx, gS, gT, gU, cy, gV, gW, gX, gY, cz, cA, gZ, g0 int64
	var cB, g1, g2, a2, g3, cC, cD, cE, g4, g5, cF, cG, g6, g7, cH, g8 int64
	var g9, cI, cJ, cK, ha, hb, cL, a3, hc, hd, cM, q, cN, he, hf, hg int64
	var hh, cO, cP, hi, hj, cQ, hk, hl int64
	var hm, b, hn, cR, ho, u, j, hp, hq, cS, hr, hs, ht, ai, a4, cT int32
	var v, aj, a5, cU, cV, cW, cX, a6, cY, F, a7, cZ, c0, c1, c2, ak int32
	var a8, G, c3, c4, c5, a9, ba, c6, c7, c8, c9, da, hu, al, hv, hw int32
	var hx, hy, c, am, bb, db, w, bc, dc, dd, de, df, bd, dg, H, be int32
	var dh, di, dj, dk, an, bf, I, dl, dm, dn, bg, bh, do, dp, dq, dr int32
	var ds, bi, ao, dt, du, hz, dv, ap, bj, hA, dw, bk, dx, dy, J, dz int32
	var dA, r, dB, k, aq, hB, bl, K, dC, dD, dE, dF, ar, dG, hC, hD int32
	var dH, dI, L, bm, hE, dJ, hF, dK, dL, hG, dM, as, hH, bn, bo, at int32
	var dN, dO, hI, au, bp, av, hJ, dP, N, dQ, dR, hK, dS, dT, hL, dU int32
	var bq, hM, hN, dV, br, dW, dX, O, dY, hO, hP, bs, bt, bu, hQ, dZ int32
	var hR, x, hS, d0, d1, bv, d2, hT, hU, hV, aw, bw, hW, hX, d3, d4 int32
	var d5, d6, d7, ax, hY, bx, by, hZ, d8, d9, h0, ay, ea, h1, eb, ec int32
	var h2, P, h3, bz, ed, h4, ee, h5, d, bA, h6, h7, h8, bB, az, ef int32
	var eg, h9, eh, aA, bC, ia, ei, bD, ej, ek, Q, el, em, s, e, l int32
	var aB, ib, bE, R, en, eo, ep, eq, aC, er, ic, id, es, et, S, bF int32
	var ie, eu, ig, ev, ew, ih, ex, aD, ii, bG, bH, aE, ey, ez, ij, aF int32
	var bI, aG, ik, eA, T, eB, eC, il, eD, eE, im, eF, bJ, in, io, eG int32
	var bK, eH, eI, U, eJ, ip, iq, bL, bM, bN, ir, eK, is, y, it, eL int32
	var iu, iv, iw, aH, bO, ix, iy, eM, eN, eO, eP, eQ, aI, iz, bP, bQ int32
	var iA, eR, eS, iB, aJ, eT, iC, eU, eV, iD, eW, eX, bR, aK, iE, bS int32
	var eY, iF, eZ, iG, bT, e0, bU, iH, iI, iJ, iK, iL, iM, e1, e2, iN int32
	var aL, iO, aM, bV, e3, z, aN, bW, e4, e5, e6, e7, bX, e8, V, bY int32
	var e9, fa, fb, fc, aO, bZ, W, fd, fe, ff, b0, b1, fg, fh, fi, fj int32
	var fk, b2, aP, fl, fm, iP, fn, aQ, b3, iQ, fo, b4, fp, fq, X, fr int32
	var fs, t, ft, f, n, aR, iR, b5, Y, fu, fv, fw, fx, aS, fy, iS int32
	var iT, fz, fA, Z, b6, iU, fB, iV, fC, fD, iW, fE, aT, iX, b7, b8 int32
	var aU, fF, fG, iY, aV, b9, aW, iZ, fH, aa, fI, fJ, i0, fK, fL, i1 int32
	var fM, ca, i2, i3, fN, cb, fO, fP, ab, fQ, i4, i5, cc, cd, ce, i6 int32
	var fR, i7, A, i8, fS, fT, i9, ja, jb, aX, cf, jc, jd, fU, fV, fW int32
	var fX, fY, aY, je, cg, ch, jf, fZ, f0, jg, aZ, f1, jh, f2, f3, ji int32
	var f4, ci, ac, jj, cj, f5, jk, f6, jl int32
	var ck, jm, a0, f7, jn, f8, jo, f9, g, ga, h, jp, ad, B, gb, gc float64
	var cl, jq, ae, C, gd, ge, jr, gf, gg, gh, gi, i, js, af, D float64
	ag = 0
	hm = m.G0
	b = hm - 816
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ag
	ck = *(*float64)(unsafe.Add(a, uint32(l2)))
	a1 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(a1) != 7 {
		a0 = ck
		E = a1
		goto u
	}
	if base.I32_trunc_sat_f64_u(ck) == 0 {
		a0 = ck
		E = a1
		goto u
	}
	cm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cm
	cn = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cn
	gj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = gk
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = cm
	Fn660(m, b+784, b+672, b+656)
	a = m.M
	hn = m.ExcPending
	if hn != 0 {
		goto d
	}
	jm = *(*float64)(unsafe.Add(a, uint32(b)+784))
	gl = *(*int64)(unsafe.Add(a, uint32(b)+792))
	a0 = jm
	E = gl
u:
	cR = base.I32_wrap_i64(E)
	if cR != 5 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = a0
v:
	gr = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = gs
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ah == 0 {
		goto w
	}
	f7 = *(*float64)(unsafe.Add(a, uint32(l1)))
	u = base.I32_trunc_sat_f64_u(f7)
	if ah != 7 {
		goto S
	}
	if u == 0 {
		goto w
	}
S:
	j = base.I32_wrap_i64(ah)
	if j != 33 {
		goto T
	}
	gt = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = gw
	Fn818(m, b+736, b+48, b+32)
	a = m.M
	hp = m.ExcPending
	if hp != 0 {
		goto d
	}
	hq = *(*int32)(unsafe.Add(a, uint32(b)+744))
	if hq != 0 {
		goto x
	}
	jn = *(*float64)(unsafe.Add(a, uint32(b)+736))
	cS = base.I32_trunc_sat_f64_u(jn)
	if cS != 0 {
		goto x
	}
	if cS != 0 {
		goto U
	}
	f8 = float64(0)
V:
	f9 = f8
	cq = 2
W:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = cq
	*(*float64)(unsafe.Add(a, uint32(l0))) = f9
e:
	m.G0 = b + 816
	return
d:
	return
R:
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = a0
	if cR&-129 == 67 {
		gm = *(*int64)(unsafe.Add(a, uint32(b)+808))
		*(*int64)(unsafe.Add(a, uint32(b)+792)) = gm
		gn = *(*int64)(unsafe.Add(a, uint32(b)+800))
		*(*int64)(unsafe.Add(a, uint32(b)+784)) = gn
		goto v
	}
	gp = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = gq
	Fn575(m, b+784, b+640)
	a = m.M
	ho = m.ExcPending
	if ho != 0 {
		goto d
	}
	goto v
f:
	hc = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hd
	Fn662(m, b+800, b+208)
	a = m.M
	iO = m.ExcPending
	if iO != 0 {
		goto d
	}
	cM = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if base.I32_wrap_i64(cM) != 7 {
		goto a
	}
	gi = *(*float64)(unsafe.Add(a, uint32(b)+800))
	i = *(*float64)(unsafe.Add(a, uint32(b)+752))
	q = *(*int64)(unsafe.Add(a, uint32(b)+760))
	aM = base.I32_wrap_i64(q)
	if aM == 5 {
		t = 0
		goto y
	}
	bV = base.I32_trunc_sat_f64_u(i)
	e3 = 2147483647
	if uint32(bV) < uint32(e3) {
		goto X
	}
	z = e3
Y:
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	bW = *(*int32)(unsafe.Add(a, uint32(aN+bV)))
	if aM != 67 {
		goto Z
	}
	e4 = 1
	e5 = bW << (uint(e4) % 32)
	if e4 <= e5 {
		goto aa
	}
	X = 374761393
o:
	fr = (int32(uint32(X)>>15) ^ X) * -2048144777
	fs = (int32(uint32(fr)>>13) ^ fr) * -1028477379
	t = int32(uint32(fs)>>16) ^ fs
y:
	ft = base.I32_trunc_sat_f64_u(gi)
	if ft == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	n = f + ft
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(n)+6)))
	if aR != 0 {
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = cM
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = gi
	iR = *(*int32)(unsafe.Add(a, uint32(n)))
	b5 = iR * 20
	Y = *(*int32)(unsafe.Add(a, uint32(n)+12))
	fu = b5 + Y
	if aM != 5 {
		goto ac
	}
	if b5 < 1 {
		goto a
	}
	fv = base.I32_trunc_sat_f64_u(i)
	fw = 2147483647
	if uint32(fv) < uint32(fw) {
		goto ad
	}
	fx = fw
ae:
	aS = Y
af:
	fy = f + aS
	iS = *(*int32)(unsafe.Add(a, uint32(fy+4)))
	if iS != fx {
		goto ag
	}
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(fy+18))))
	if iT&255 == 5 {
		A = aS
		goto g
	}
ag:
	fz = aS + 20
	if fz < fu {
		aS = fz
		goto af
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto e
p:
	gd = *(*float64)(unsafe.Add(a, uint32(b)+752))
	bT = *(*int32)(unsafe.Add(a, _consts[0]))
	e0 = *(*int32)(unsafe.Add(a, uint32(bT+u)))
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = a2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = g3
	bU = Fn802(m, b+624)
	a = m.M
	iH = m.ExcPending
	if iH != 0 {
		goto d
	}
	if bU == -1 {
		goto ah
	}
	if bU < e0 {
		goto ai
	}
	cC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cC
l:
	iM = *(*int32)(unsafe.Add(a, uint32(b)+696))
	if iM != 0 {
		goto aj
	}
	jr = *(*float64)(unsafe.Add(a, uint32(b)+688))
	if base.I32_trunc_sat_f64_u(jr) == 0 {
		goto f
	}
aj:
	cK = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cK
	ha = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hb
	cL = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cL
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cK
	gf = *(*float64)(unsafe.Add(a, uint32(b)+752))
	a3 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+760)))
	e1 = Fn2106(m, b+512, b+496)
	a = m.M
	if e1 != 2 {
		aL = e1
		goto q
	}
	e2 = 0
	if base.B2i32(a3 != 2)&base.B2i32(a3 != 1) != 0 {
		aL = e2
		goto q
	}
	if a3 == 2 {
		goto ak
	}
	gg = gf
al:
	if base.F64_ne(gg, float64(0)) != 0 {
		aL = e2
		goto q
	}
	iN = *(*int32)(unsafe.Add(a, uint32(bT)+304))
	aL = base.B2i32(iN == 0)
q:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if aL != 0 {
		goto am
	}
	gh = float64(1)
an:
	*(*float64)(unsafe.Add(a, uint32(l0))) = gh
	goto e
r:
	if u == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	l = e + u
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	if aB != 0 {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ah
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = f7
	ib = *(*int32)(unsafe.Add(a, uint32(l)))
	bE = ib * 20
	R = *(*int32)(unsafe.Add(a, uint32(l)+12))
	en = bE + R
	if ai != 5 {
		goto ap
	}
	if bE < 1 {
		goto c
	}
	eo = base.I32_trunc_sat_f64_u(g)
	ep = 2147483647
	if uint32(eo) < uint32(ep) {
		goto aq
	}
	eq = ep
ar:
	aC = R
as:
	er = e + aC
	ic = *(*int32)(unsafe.Add(a, uint32(er+4)))
	if ic != eq {
		goto at
	}
	id = int32(*(*uint8)(unsafe.Add(a, uint32(er+18))))
	if id&255 == 5 {
		y = aC
		goto h
	}
at:
	es = aC + 20
	if es < en {
		aC = es
		goto as
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto e
m:
	el = (int32(uint32(Q)>>15) ^ Q) * -2048144777
	em = (int32(uint32(el)>>13) ^ el) * -1028477379
	s = int32(uint32(em)>>16) ^ em
	goto r
au:
	bB = a5 + v
	if a5 < 4 {
		aA = v
		bC = 374761393
		goto av
	}
	az = v
	ef = 374761393
aw:
	eg = az + 4
	h9 = *(*int32)(unsafe.Add(a, uint32(aj+4+az)))
	eh = base.I32_rotl(h9*-1028477379+ef, int32(17)) * 668265263
	if az+8 <= bB {
		az = eg
		ef = eh
		goto aw
	}
	aA = eg
	bC = eh
av:
	if bB == aA {
		bD = bC
		goto ax
	}
	ia = *(*int32)(unsafe.Add(a, uint32(aj+aA)+4))
	ei = -1
	bD = base.I32_rotl(ia&int32(int64(ei<<(uint((bB-aA)<<3)%32))^int64(ei))*-1028477379+bC, int32(17)) * 668265263
ax:
	ej = (int32(uint32(bD)>>15) ^ bD) * -2048144777
	ek = (int32(uint32(ej)>>13) ^ ej) * -1028477379
	s = int32(uint32(ek)>>16) ^ ek
	goto r
ay:
	gI = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gJ
	al = Fn802(m, b+480)
	a = m.M
	hv = m.ExcPending
	if hv != 0 {
		goto d
	}
	if al == -1 {
		goto f
	}
	gK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gL
	Fn662(m, b+800, b+464)
	a = m.M
	hw = m.ExcPending
	if hw != 0 {
		goto d
	}
	ct = *(*int64)(unsafe.Add(a, uint32(b)+808))
	if base.I32_wrap_i64(ct) == 7 {
		goto az
	}
	hx = *(*int32)(unsafe.Add(a, _consts[0]))
	d = hx
b:
	gb = float64(0)
	bA = d + u
	h6 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if uint32(h6) <= uint32(al) {
		cl = gb
		goto z
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	if uint32(h7) <= uint32(al) {
		cl = gb
		goto z
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	gU = *(*int64)(unsafe.Add(a, uint32(d+h8+al<<3)))
	if gU != 0 {
		goto aA
	}
	gc = float64(0)
aB:
	cl = gc
z:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = cl
	goto e
aC:
	if j == 195 {
		goto p
	}
	goto f
w:
	Fn2001(m, 42, 44992)
	a = m.M
	hu = m.ExcPending
	if hu != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	if 11 < uint32(j+-80) {
		goto aD
	}
	gA = *(*int64)(unsafe.Add(a, uint32(b)+760))
	if gA&4294967167 == 67 {
		goto aE
	}
	cr = 0
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cr
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cr
aF:
	cs = *(*int64)(unsafe.Add(a, uint32(b)+808))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = cs
	gD = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = gD
	if base.I32_wrap_i64(cs) != 1 {
		goto f
	}
	gE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gH
	Fn616(m, l0, b+80, b+64)
	a = m.M
	ht = m.ExcPending
	if ht != 0 {
		goto d
	}
	goto e
x:
	co = 4663591763351437312
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = co
	cp = 195
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = cp
	gx = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gy
	*(*int64)(unsafe.Add(a, uint32(b))) = co
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cp
	Fn671(m, b+800, b+16, b, -2091850227)
	a = m.M
	hr = m.ExcPending
	if hr != 0 {
		goto d
	}
	gz = *(*int64)(unsafe.Add(a, uint32(b)+808))
	jo = *(*float64)(unsafe.Add(a, uint32(b)+800))
	f9 = jo
	cq = gz
	goto W
U:
	f8 = float64(1)
	goto V
aD:
	if 66 < j {
		goto aG
	}
	if j == 7 {
		goto aH
	}
	if j != 36 {
		goto f
	}
	goto p
aE:
	gB = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = gC
	Fn615(m, b+800, b+224)
	a = m.M
	hs = m.ExcPending
	if hs != 0 {
		goto d
	}
	goto aF
aH:
	g = *(*float64)(unsafe.Add(a, uint32(b)+752))
	o = *(*int64)(unsafe.Add(a, uint32(b)+760))
	ai = base.I32_wrap_i64(o)
	if ai == 5 {
		s = 0
		goto r
	}
	a4 = base.I32_trunc_sat_f64_u(g)
	cT = 2147483647
	if uint32(a4) < uint32(cT) {
		goto aI
	}
	v = cT
aJ:
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	a5 = *(*int32)(unsafe.Add(a, uint32(aj+a4)))
	if ai != 67 {
		goto au
	}
	cU = 1
	cV = a5 << (uint(cU) % 32)
	if cU <= cV {
		goto aK
	}
	Q = 374761393
	goto m
aG:
	switch j + -67 {
	case 0:
		goto p
	case 1, 2, 3, 4:
		goto f
	case 5:
		goto ay
	default:
		goto aC
	}
aI:
	v = a4
	goto aJ
aK:
	cW = cV + v
	cX = 0
	a6 = cX
	cY = cX
	F = v + 2
	a7 = 374761393
aL:
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(aj+F+2))))
	c0 = int32(int64(cZ&255<<(uint(a6)%32)) | int64(cY))
	c1 = a6 + 8
	if c1 != 32 {
		ak = c1
		a8 = c0
		G = a7
		goto aM
	}
	c2 = 0
	ak = c2
	a8 = c2
	G = base.I32_rotl(c0*-1028477379+a7, int32(17)) * 668265263
aM:
	c3 = int32(uint32(cZ) >> 8)
	if c3 == 0 {
		a9 = ak
		ba = a8
		goto aN
	}
	c4 = int32(int64(c3<<(uint(ak)%32)) | int64(a8))
	c5 = ak + 8
	if c5 == 32 {
		goto aO
	}
	a9 = c5
	ba = c4
aN:
	if cW <= F {
		goto aP
	}
	c8 = a9
	c9 = ba
	da = G
aQ:
	a6 = c8
	cY = c9
	F = F + 2
	a7 = da
	goto aL
aP:
	if a9 == 0 {
		Q = G
		goto m
	}
	Q = base.I32_rotl(ba*-1028477379+G, int32(17)) * 668265263
	goto m
aO:
	c6 = base.I32_rotl(c4*-1028477379+G, int32(17)) * 668265263
	c7 = 0
	if F < cW {
		c8 = c7
		c9 = c7
		da = c6
		goto aQ
	}
	Q = c6
	goto m
az:
	ga = *(*float64)(unsafe.Add(a, uint32(b)+800))
	hy = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*float64)(unsafe.Add(a, uint32(b)+752))
	p = *(*int64)(unsafe.Add(a, uint32(b)+760))
	am = base.I32_wrap_i64(p)
	if am == 5 {
		r = hy
		goto A
	}
	bb = base.I32_trunc_sat_f64_u(h)
	db = 2147483647
	if uint32(bb) < uint32(db) {
		goto aR
	}
	w = db
aS:
	bc = *(*int32)(unsafe.Add(a, uint32(c+bb)))
	if am != 67 {
		goto aT
	}
	dc = 1
	dd = bc << (uint(dc) % 32)
	if dc <= dd {
		goto aU
	}
	J = 374761393
s:
	dz = (int32(uint32(J)>>15) ^ J) * -2048144777
	dA = (int32(uint32(dz)>>13) ^ dz) * -1028477379
	r = int32(uint32(dA)>>16) ^ dA
A:
	dB = base.I32_trunc_sat_f64_u(ga)
	if dB == 0 {
		d = c
		goto b
	}
	k = c + dB
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(k)+6)))
	if aq != 0 {
		goto aV
	}
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = ct
	*(*float64)(unsafe.Add(a, uint32(b)+768)) = ga
	hB = *(*int32)(unsafe.Add(a, uint32(k)))
	bl = hB * 20
	K = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dC = bl + K
	if am != 5 {
		goto aW
	}
	if bl < 1 {
		d = c
		goto b
	}
	dD = base.I32_trunc_sat_f64_u(h)
	dE = 2147483647
	if uint32(dD) < uint32(dE) {
		goto aX
	}
	dF = dE
aY:
	ar = K
aZ:
	dG = c + ar
	hC = *(*int32)(unsafe.Add(a, uint32(dG+4)))
	if hC != dF {
		goto a0
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(dG+18))))
	if hD&255 == 5 {
		x = ar
		goto i
	}
a0:
	dH = ar + 20
	if dC <= dH {
		d = c
		goto b
	}
	ar = dH
	goto aZ
aR:
	w = bb
	goto aS
aT:
	bi = bc + w
	if bc < 4 {
		ap = w
		bj = 374761393
		goto a1
	}
	ao = w
	dt = 374761393
a2:
	du = ao + 4
	hz = *(*int32)(unsafe.Add(a, uint32(c+4+ao)))
	dv = base.I32_rotl(hz*-1028477379+dt, int32(17)) * 668265263
	if ao+8 <= bi {
		ao = du
		dt = dv
		goto a2
	}
	ap = du
	bj = dv
a1:
	if bi == ap {
		bk = bj
		goto a3
	}
	hA = *(*int32)(unsafe.Add(a, uint32(c+ap)+4))
	dw = -1
	bk = base.I32_rotl(hA&int32(int64(dw<<(uint((bi-ap)<<3)%32))^int64(dw))*-1028477379+bj, int32(17)) * 668265263
a3:
	dx = (int32(uint32(bk)>>15) ^ bk) * -2048144777
	dy = (int32(uint32(dx)>>13) ^ dx) * -1028477379
	r = int32(uint32(dy)>>16) ^ dy
	goto A
aU:
	de = dd + w
	df = 0
	bd = df
	dg = df
	H = w + 2
	be = 374761393
a4:
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(c+H+2))))
	di = int32(int64(dh&255<<(uint(bd)%32)) | int64(dg))
	dj = bd + 8
	if dj != 32 {
		an = dj
		bf = di
		I = be
		goto a5
	}
	dk = 0
	an = dk
	bf = dk
	I = base.I32_rotl(di*-1028477379+be, int32(17)) * 668265263
a5:
	dl = int32(uint32(dh) >> 8)
	if dl == 0 {
		bg = an
		bh = bf
		goto a6
	}
	dm = int32(int64(dl<<(uint(an)%32)) | int64(bf))
	dn = an + 8
	if dn == 32 {
		goto a7
	}
	bg = dn
	bh = dm
a6:
	if de <= H {
		goto a8
	}
	dq = bg
	dr = bh
	ds = I
a9:
	bd = dq
	dg = dr
	H = H + 2
	be = ds
	goto a4
a8:
	if bg == 0 {
		J = I
		goto s
	}
	J = base.I32_rotl(bh*-1028477379+I, int32(17)) * 668265263
	goto s
a7:
	do = base.I32_rotl(dm*-1028477379+I, int32(17)) * 668265263
	dp = 0
	if H < de {
		dq = dp
		dr = dp
		ds = do
		goto a9
	}
	J = do
	goto s
j:
	h3 = *(*int32)(unsafe.Add(a, _consts[21]))
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(k)+6)))
	if bz != 0 {
		goto ba
	}
	ed = k + 12
bb:
	h4 = *(*int32)(unsafe.Add(a, uint32(ed)))
	if bz != 0 {
		goto bc
	}
	ee = 20
bd:
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(c+h4+(P+-1)*ee+16))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(int32(uint32(h5)>>2) & 1)
	goto e
aV:
	if am != 5 {
		goto be
	}
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if d2 == 0 {
		d = c
		goto b
	}
	hT = 0
	hU = *(*int32)(unsafe.Add(a, _consts[21]))
	hV = *(*int32)(unsafe.Add(a, uint32(c+hU+aq*24)+8))
	aw = hV + c + 17
	bw = hT
bf:
	hW = *(*int32)(unsafe.Add(a, uint32(aw+-5)))
	if hW != base.I32_trunc_sat_f64_u(h) {
		goto bg
	}
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if hX&255 == 5 {
		goto bh
	}
bg:
	d3 = bw + 1
	if d2 == d3 {
		d = c
		goto b
	}
	aw = aw + 12
	bw = d3
	goto bf
i:
	if x == 0 {
		d = c
		goto b
	}
	hS = *(*int32)(unsafe.Add(a, uint32(k)+12))
	B = base.F64_add(base.F64_div(base.F64_convert_i32_s(x-hS), float64(20)), float64(1))
	if base.F64_gt(B, float64(-2.147483649e+09)) == 0 {
		goto B
	}
	if base.F64_lt(B, float64(2.147483648e+09)) == 0 {
		goto B
	}
	d0 = base.I32_trunc_sat_f64_s(B)
	if d0 == 0 {
		d = c
		goto b
	}
	P = d0
	goto j
aW:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if dI&8 != 0 {
		goto bi
	}
	if bl < 1 {
		d = c
		goto b
	}
	L = K
bj:
	bm = c + L
	hE = *(*int32)(unsafe.Add(a, uint32(bm)))
	if hE != r {
		goto bk
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(bm+4)))
	if dJ == base.I32_trunc_sat_f64_u(h) {
		x = L
		goto i
	}
	cu = int64(*(*uint8)(unsafe.Add(a, uint32(bm+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(dJ)
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = cu
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cu
	gM = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = gN
	hF = Fn2093(m, b+368, b+352)
	a = m.M
	if hF != 0 {
		x = L
		goto i
	}
bk:
	dK = L + 20
	if dC <= dK {
		d = c
		goto b
	}
	L = dK
	goto bj
aX:
	dF = dD
	goto aY
bi:
	if dI&32 == 0 {
		goto bl
	}
	gO = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gP
	dL = b + 800
	hG = 0
	dM = *(*int32)(unsafe.Add(a, _consts[0]))
	jp = *(*float64)(unsafe.Add(a, uint32(b+416)))
	as = dM + base.I32_trunc_sat_f64_u(jp)
	hH = *(*int32)(unsafe.Add(a, uint32(as)+12))
	bn = dM + hH
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+19)))
	at = bo & 31
	dN = *(*int32)(unsafe.Add(a, uint32(as)))
	dO = int32(1) << (uint(bo) % 32)
	if dO < 16 {
		au = hG
		goto C
	}
	if 15 < uint32(at) {
		goto bm
	}
	ad = base.F64_convert_i32_u(int32(5) << (uint(at) % 32))
bn:
	if base.F64_gt(ad, float64(-2.147483649e+09)) == 0 {
		goto D
	}
	if base.F64_lt(ad, float64(2.147483648e+09)) == 0 {
		goto D
	}
	au = base.I32_trunc_sat_f64_s(ad)
C:
	bp = int32(int64(bn) + int64(int32(20)<<(uint(bo)%32)))
	if au == 0 {
		goto bo
	}
	base.MemoryFill(m, bp, int32(0), au)
bo:
	if dN < 1 {
		goto bp
	}
	av = 0
bq:
	hJ = *(*int32)(unsafe.Add(a, uint32(bn+av*20)))
	dP = hJ
br:
	N = dP & int32(int64(int32(2)<<(uint(at)%32))+int64(int32(-1)))
	if dO < 32769 {
		goto bs
	}
	dQ = 2
	dR = bp + int32(uint32(N)>>(uint(dQ)%32))*20 + N<<(uint(dQ)%32)&12
	hK = *(*int32)(unsafe.Add(a, uint32(dR)))
	if hK != 0 {
		goto E
	}
	dS = av + 1
	*(*int32)(unsafe.Add(a, uint32(dR))) = dS
	bq = dS
bt:
	if bq != dN {
		av = bq
		goto bq
	}
bp:
	cv = 0
	*(*int64)(unsafe.Add(a, uint32(dL))) = cv
	*(*int64)(unsafe.Add(a, uint32(dL)+8)) = cv
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(as)+4)))
	hN = hM & 223
	*(*uint8)(unsafe.Add(a, uint32(as)+4)) = uint8(hN)
bl:
	dV = c + K
	br = int32(*(*uint8)(unsafe.Add(a, uint32(dV)+19)))
	dW = int32(int64(dV) + int64(int32(20)<<(uint(br)%32)))
	dX = r
bu:
	O = dX & int32(int64(int32(2)<<(uint(br)%32))+int64(int32(-1)))
	if int32(1)<<(uint(br)%32) < 32769 {
		goto bv
	}
	dY = 2
	hO = *(*int32)(unsafe.Add(a, uint32(dW+int32(uint32(O)>>(uint(dY)%32))*20+O<<(uint(dY)%32)&12)))
	bs = hO
bw:
	if bs == 0 {
		d = c
		goto b
	}
	bt = K + -20 + bs*20
	bu = c + bt
	hQ = *(*int32)(unsafe.Add(a, uint32(bu)))
	if hQ != r {
		goto bx
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	if dZ == base.I32_trunc_sat_f64_u(h) {
		x = bt
		goto i
	}
	cw = int64(*(*uint8)(unsafe.Add(a, uint32(bu)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(dZ)
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = cw
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cw
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = gR
	hR = Fn2093(m, b+400, b+384)
	a = m.M
	if hR != 0 {
		x = bt
		goto i
	}
bx:
	dX = O + 1
	goto bu
D:
	hI = Fn1990(m, ad)
	a = m.M
	au = hI
	goto C
bm:
	ad = base.F64_convert_i32_s(int32(10) << (uint(at) % 32))
	goto bn
by:
	dU = av + 1
	*(*uint16)(unsafe.Add(a, uint32(dT))) = uint16(dU)
	bq = dU
	goto bt
E:
	dP = N + 1
	goto br
bs:
	dT = bp + N>>3*20 + N<<1&14
	hL = int32(*(*uint16)(unsafe.Add(a, uint32(dT))))
	if hL == 0 {
		goto by
	}
	goto E
bv:
	hP = int32(*(*uint16)(unsafe.Add(a, uint32(dW+O>>3*20+O<<1&14))))
	bs = hP
	goto bw
B:
	if base.F64_lt(B, float64(0)) != 0 {
		goto bz
	}
	d1 = 2147483647
bA:
	if base.F64_ne(B, B) != 0 {
		goto bB
	}
	bv = d1
bC:
	if bv == 0 {
		d = c
		goto b
	}
	P = bv
	goto j
bz:
	d1 = -2147483648
	goto bA
bB:
	bv = 0
	goto bC
bh:
	P = bw + 1
	goto j
be:
	if aq == 1 {
		d = c
		goto b
	}
	d4 = *(*int32)(unsafe.Add(a, _consts[21]))
	d5 = aq * 24
	d6 = d4 + d5
	d7 = c + d6
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(d7)+6)))
	if 11 < uint32(ax) {
		goto bD
	}
	if ax == 0 {
		d = c
		goto b
	}
	hY = *(*int32)(unsafe.Add(a, uint32(d7)+8))
	bx = c + hY + 8
	by = 0
bE:
	hZ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if hZ == r {
		goto bF
	}
	d8 = by + 1
	if ax == d8 {
		d = c
		goto b
	}
	bx = bx + 12
	by = d8
	goto bE
F:
	h1 = *(*int32)(unsafe.Add(a, uint32(c+ea+d5)+8))
	eb = c + h1 + ay*12
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	if ec == base.I32_trunc_sat_f64_u(h) {
		P = ay
		goto j
	}
	cx = int64(*(*uint8)(unsafe.Add(a, uint32(eb+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(ec)
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cx
	gS = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = gT
	h2 = Fn2093(m, b+448, b+432)
	a = m.M
	if h2 == 0 {
		d = c
		goto b
	}
	P = ay
	goto j
bF:
	ay = by + 1
	ea = d4
	goto F
bD:
	d9 = Fn1188(m, d6, ax, r)
	a = m.M
	if d9 == 0 {
		d = c
		goto b
	}
	h0 = *(*int32)(unsafe.Add(a, _consts[21]))
	ay = d9
	ea = h0
	goto F
ba:
	ed = c + h3 + bz*24 + 8
	goto bb
bc:
	ee = 12
	goto bd
aA:
	gc = float64(1)
	goto aB
n:
	iE = *(*int32)(unsafe.Add(a, _consts[21]))
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(l)+6)))
	if bS != 0 {
		goto bG
	}
	eY = l + 12
bH:
	iF = *(*int32)(unsafe.Add(a, uint32(eY)))
	if bS != 0 {
		goto bI
	}
	eZ = 20
bJ:
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(e+iF+(aK+-1)*eZ+16))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(int32(uint32(iG)>>2) & 1)
	goto e
bK:
	aK = bO + 1
	goto n
G:
	if bR != 0 {
		aK = bR
		goto n
	}
	goto c
H:
	if base.F64_lt(C, float64(0)) != 0 {
		goto bL
	}
	eW = 2147483647
bM:
	if base.F64_ne(C, C) != 0 {
		goto bN
	}
	eX = eW
bO:
	bR = eX
	goto G
ao:
	if ai != 5 {
		goto bP
	}
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if eL == 0 {
		goto c
	}
	iu = 0
	iv = *(*int32)(unsafe.Add(a, _consts[21]))
	iw = *(*int32)(unsafe.Add(a, uint32(e+iv+aB*24)+8))
	aH = iw + e + 17
	bO = iu
bQ:
	ix = *(*int32)(unsafe.Add(a, uint32(aH+-5)))
	if ix != base.I32_trunc_sat_f64_u(g) {
		goto bR
	}
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if iy&255 == 5 {
		goto bK
	}
bR:
	eM = bO + 1
	if eL != eM {
		aH = aH + 12
		bO = eM
		goto bQ
	}
	goto c
h:
	if y == 0 {
		goto c
	}
	it = *(*int32)(unsafe.Add(a, uint32(l)+12))
	C = base.F64_add(base.F64_div(base.F64_convert_i32_s(y-it), float64(20)), float64(1))
	if base.F64_gt(C, float64(-2.147483649e+09)) == 0 {
		goto H
	}
	if base.F64_lt(C, float64(2.147483648e+09)) == 0 {
		goto H
	}
	bR = base.I32_trunc_sat_f64_s(C)
	goto G
ap:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	if et&8 != 0 {
		goto bS
	}
	if bE < 1 {
		goto c
	}
	S = R
bT:
	bF = e + S
	ie = *(*int32)(unsafe.Add(a, uint32(bF)))
	if ie != s {
		goto bU
	}
	eu = *(*int32)(unsafe.Add(a, uint32(bF+4)))
	if eu == base.I32_trunc_sat_f64_u(g) {
		y = S
		goto h
	}
	cy = int64(*(*uint8)(unsafe.Add(a, uint32(bF+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(eu)
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = cy
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cy
	gV = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = gW
	ig = Fn2093(m, b+256, b+240)
	a = m.M
	if ig != 0 {
		y = S
		goto h
	}
bU:
	ev = S + 20
	if ev < en {
		S = ev
		goto bT
	}
	goto c
aq:
	eq = eo
	goto ar
bS:
	if et&32 == 0 {
		goto bV
	}
	gX = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = gY
	ew = b + 800
	ih = 0
	ex = *(*int32)(unsafe.Add(a, _consts[0]))
	jq = *(*float64)(unsafe.Add(a, uint32(b+304)))
	aD = ex + base.I32_trunc_sat_f64_u(jq)
	ii = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	bG = ex + ii
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+19)))
	aE = bH & 31
	ey = *(*int32)(unsafe.Add(a, uint32(aD)))
	ez = int32(1) << (uint(bH) % 32)
	if ez < 16 {
		aF = ih
		goto I
	}
	if 15 < uint32(aE) {
		goto bW
	}
	ae = base.F64_convert_i32_u(int32(5) << (uint(aE) % 32))
bX:
	if base.F64_gt(ae, float64(-2.147483649e+09)) == 0 {
		goto J
	}
	if base.F64_lt(ae, float64(2.147483648e+09)) == 0 {
		goto J
	}
	aF = base.I32_trunc_sat_f64_s(ae)
I:
	bI = int32(int64(bG) + int64(int32(20)<<(uint(bH)%32)))
	if aF == 0 {
		goto bY
	}
	base.MemoryFill(m, bI, int32(0), aF)
bY:
	if ey < 1 {
		goto bZ
	}
	aG = 0
b0:
	ik = *(*int32)(unsafe.Add(a, uint32(bG+aG*20)))
	eA = ik
b1:
	T = eA & int32(int64(int32(2)<<(uint(aE)%32))+int64(int32(-1)))
	if ez < 32769 {
		goto b2
	}
	eB = 2
	eC = bI + int32(uint32(T)>>(uint(eB)%32))*20 + T<<(uint(eB)%32)&12
	il = *(*int32)(unsafe.Add(a, uint32(eC)))
	if il != 0 {
		goto K
	}
	eD = aG + 1
	*(*int32)(unsafe.Add(a, uint32(eC))) = eD
	bJ = eD
b3:
	if bJ != ey {
		aG = bJ
		goto b0
	}
bZ:
	cz = 0
	*(*int64)(unsafe.Add(a, uint32(ew))) = cz
	*(*int64)(unsafe.Add(a, uint32(ew)+8)) = cz
	in = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+4)))
	io = in & 223
	*(*uint8)(unsafe.Add(a, uint32(aD)+4)) = uint8(io)
bV:
	eG = e + R
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+19)))
	eH = int32(int64(eG) + int64(int32(20)<<(uint(bK)%32)))
	eI = s
b4:
	U = eI & int32(int64(int32(2)<<(uint(bK)%32))+int64(int32(-1)))
	if int32(1)<<(uint(bK)%32) < 32769 {
		goto b5
	}
	eJ = 2
	ip = *(*int32)(unsafe.Add(a, uint32(eH+int32(uint32(U)>>(uint(eJ)%32))*20+U<<(uint(eJ)%32)&12)))
	bL = ip
b6:
	if bL == 0 {
		goto c
	}
	bM = R + -20 + bL*20
	bN = e + bM
	ir = *(*int32)(unsafe.Add(a, uint32(bN)))
	if ir != s {
		goto b7
	}
	eK = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	if eK == base.I32_trunc_sat_f64_u(g) {
		y = bM
		goto h
	}
	cA = int64(*(*uint8)(unsafe.Add(a, uint32(bN)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(eK)
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = cA
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cA
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g0
	is = Fn2093(m, b+288, b+272)
	a = m.M
	if is != 0 {
		y = bM
		goto h
	}
b7:
	eI = U + 1
	goto b4
J:
	ij = Fn1990(m, ae)
	a = m.M
	aF = ij
	goto I
bW:
	ae = base.F64_convert_i32_s(int32(10) << (uint(aE) % 32))
	goto bX
b8:
	eF = aG + 1
	*(*uint16)(unsafe.Add(a, uint32(eE))) = uint16(eF)
	bJ = eF
	goto b3
K:
	eA = T + 1
	goto b1
b2:
	eE = bI + T>>3*20 + T<<1&14
	im = int32(*(*uint16)(unsafe.Add(a, uint32(eE))))
	if im == 0 {
		goto b8
	}
	goto K
b5:
	iq = int32(*(*uint16)(unsafe.Add(a, uint32(eH+U>>3*20+U<<1&14))))
	bL = iq
	goto b6
bP:
	if aB == 1 {
		goto c
	}
	eN = *(*int32)(unsafe.Add(a, _consts[21]))
	eO = aB * 24
	eP = eN + eO
	eQ = e + eP
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(eQ)+6)))
	if 11 < uint32(aI) {
		goto b9
	}
	if aI == 0 {
		goto c
	}
	iz = *(*int32)(unsafe.Add(a, uint32(eQ)+8))
	bP = e + iz + 8
	bQ = 0
ca:
	iA = *(*int32)(unsafe.Add(a, uint32(bP)))
	if iA == s {
		goto cb
	}
	eR = bQ + 1
	if aI != eR {
		bP = bP + 12
		bQ = eR
		goto ca
	}
	goto c
L:
	iC = *(*int32)(unsafe.Add(a, uint32(e+eT+eO)+8))
	eU = e + iC + aJ*12
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	if eV == base.I32_trunc_sat_f64_u(g) {
		aK = aJ
		goto n
	}
	cB = int64(*(*uint8)(unsafe.Add(a, uint32(eU+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(eV)
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = cB
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cB
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g2
	iD = Fn2093(m, b+336, b+320)
	a = m.M
	if iD == 0 {
		goto c
	}
	aK = aJ
	goto n
cb:
	aJ = bQ + 1
	eT = eN
	goto L
b9:
	eS = Fn1188(m, eP, aI, s)
	a = m.M
	if eS == 0 {
		goto c
	}
	iB = *(*int32)(unsafe.Add(a, _consts[21]))
	aJ = eS
	eT = iB
	goto L
bL:
	eW = -2147483648
	goto bM
bN:
	eX = 0
	goto bO
bG:
	eY = e + iE + bS*24 + 8
	goto bH
bI:
	eZ = 12
	goto bJ
ah:
	if base.I32_wrap_i64(a2) != 195 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = a2
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = gd
	iK = *(*int32)(unsafe.Add(a, uint32(bT+base.I32_trunc_sat_f64_u(gd))))
	if iK != 6 {
		goto t
	}
	cH = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cH
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+792))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = g9
	cI = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cI
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = cH
	iL = Fn2093(m, b+544, b+528)
	a = m.M
	if iL == 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+688)) = base.F64_convert_i32_s(e0)
	goto l
ai:
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_u(u)
	ge = base.F64_convert_i32_s(bU)
	if j != 195 {
		goto cc
	}
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = ge
	cD = 195
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cD
	cE = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cE
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = g4
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = cD
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = cE
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = g5
	Fn697(m, b+688, b+576, b+560)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto d
	}
	goto l
cc:
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = ge
	cF = 67
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cF
	cG = 1
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = cG
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = g6
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = cF
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = cG
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = g7
	Fn697(m, b+688, b+608, b+592)
	a = m.M
	iJ = m.ExcPending
	if iJ != 0 {
		goto d
	}
	goto l
t:
	cJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = cJ
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = cJ
	goto l
ak:
	gg = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(gf))
	goto al
am:
	gh = float64(0)
	goto an
k:
	jj = *(*int32)(unsafe.Add(a, _consts[21]))
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(n)+6)))
	if cj != 0 {
		goto cd
	}
	f5 = n + 12
ce:
	jk = *(*int32)(unsafe.Add(a, uint32(f5)))
	if cj != 0 {
		goto cf
	}
	f6 = 20
cg:
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(f+jk+(ac+-1)*f6+16))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(int32(uint32(jl)>>2) & 1)
	goto e
X:
	z = bV
	goto Y
Z:
	b2 = bW + z
	if bW < 4 {
		aQ = z
		b3 = 374761393
		goto ch
	}
	aP = z
	fl = 374761393
ci:
	fm = aP + 4
	iP = *(*int32)(unsafe.Add(a, uint32(aN+4+aP)))
	fn = base.I32_rotl(iP*-1028477379+fl, int32(17)) * 668265263
	if aP+8 <= b2 {
		aP = fm
		fl = fn
		goto ci
	}
	aQ = fm
	b3 = fn
ch:
	if b2 == aQ {
		b4 = b3
		goto cj
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(aN+aQ)+4))
	fo = -1
	b4 = base.I32_rotl(iQ&int32(int64(fo<<(uint((b2-aQ)<<3)%32))^int64(fo))*-1028477379+b3, int32(17)) * 668265263
cj:
	fp = (int32(uint32(b4)>>15) ^ b4) * -2048144777
	fq = (int32(uint32(fp)>>13) ^ fp) * -1028477379
	t = int32(uint32(fq)>>16) ^ fq
	goto y
aa:
	e6 = e5 + z
	e7 = 0
	bX = e7
	e8 = e7
	V = z + 2
	bY = 374761393
ck:
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(aN+V+2))))
	fa = int32(int64(e9&255<<(uint(bX)%32)) | int64(e8))
	fb = bX + 8
	if fb != 32 {
		aO = fb
		bZ = fa
		W = bY
		goto cl
	}
	fc = 0
	aO = fc
	bZ = fc
	W = base.I32_rotl(fa*-1028477379+bY, int32(17)) * 668265263
cl:
	fd = int32(uint32(e9) >> 8)
	if fd == 0 {
		b0 = aO
		b1 = bZ
		goto cm
	}
	fe = int32(int64(fd<<(uint(aO)%32)) | int64(bZ))
	ff = aO + 8
	if ff == 32 {
		goto cn
	}
	b0 = ff
	b1 = fe
cm:
	if e6 <= V {
		goto co
	}
	fi = b0
	fj = b1
	fk = W
cp:
	bX = fi
	e8 = fj
	V = V + 2
	bY = fk
	goto ck
co:
	if b0 == 0 {
		X = W
		goto o
	}
	X = base.I32_rotl(b1*-1028477379+W, int32(17)) * 668265263
	goto o
cn:
	fg = base.I32_rotl(fe*-1028477379+W, int32(17)) * 668265263
	fh = 0
	if V < e6 {
		fi = fh
		fj = fh
		fk = fg
		goto cp
	}
	X = fg
	goto o
M:
	if base.F64_lt(D, float64(0)) != 0 {
		goto cq
	}
	f4 = 2147483647
cr:
	if base.F64_ne(D, D) != 0 {
		goto cs
	}
	ci = f4
ct:
	if ci != 0 {
		ac = ci
		goto k
	}
	goto a
ab:
	if aM != 5 {
		goto cu
	}
	fT = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if fT == 0 {
		goto a
	}
	i9 = 0
	ja = *(*int32)(unsafe.Add(a, _consts[21]))
	jb = *(*int32)(unsafe.Add(a, uint32(f+ja+aR*24)+8))
	aX = jb + f + 17
	cf = i9
cv:
	jc = *(*int32)(unsafe.Add(a, uint32(aX+-5)))
	if jc != base.I32_trunc_sat_f64_u(i) {
		goto cw
	}
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if jd&255 == 5 {
		goto cx
	}
cw:
	fU = cf + 1
	if fT != fU {
		aX = aX + 12
		cf = fU
		goto cv
	}
	goto a
g:
	if A == 0 {
		goto a
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	D = base.F64_add(base.F64_div(base.F64_convert_i32_s(A-i8), float64(20)), float64(1))
	if base.F64_gt(D, float64(-2.147483649e+09)) == 0 {
		goto M
	}
	if base.F64_lt(D, float64(2.147483648e+09)) == 0 {
		goto M
	}
	fS = base.I32_trunc_sat_f64_s(D)
	if fS != 0 {
		ac = fS
		goto k
	}
	goto a
ac:
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if fA&8 != 0 {
		goto cy
	}
	if b5 < 1 {
		goto a
	}
	Z = Y
cz:
	b6 = f + Z
	iU = *(*int32)(unsafe.Add(a, uint32(b6)))
	if iU != t {
		goto cA
	}
	fB = *(*int32)(unsafe.Add(a, uint32(b6+4)))
	if fB == base.I32_trunc_sat_f64_u(i) {
		A = Z
		goto g
	}
	cN = int64(*(*uint8)(unsafe.Add(a, uint32(b6+18))))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(fB)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cN
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cN
	he = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hf
	iV = Fn2093(m, b+112, b+96)
	a = m.M
	if iV != 0 {
		A = Z
		goto g
	}
cA:
	fC = Z + 20
	if fC < fu {
		Z = fC
		goto cz
	}
	goto a
ad:
	fx = fv
	goto ae
cy:
	if fA&32 == 0 {
		goto cB
	}
	hg = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hh
	fD = b + 800
	iW = 0
	fE = *(*int32)(unsafe.Add(a, _consts[0]))
	js = *(*float64)(unsafe.Add(a, uint32(b+160)))
	aT = fE + base.I32_trunc_sat_f64_u(js)
	iX = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	b7 = fE + iX
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+19)))
	aU = b8 & 31
	fF = *(*int32)(unsafe.Add(a, uint32(aT)))
	fG = int32(1) << (uint(b8) % 32)
	if fG < 16 {
		aV = iW
		goto N
	}
	if 15 < uint32(aU) {
		goto cC
	}
	af = base.F64_convert_i32_u(int32(5) << (uint(aU) % 32))
cD:
	if base.F64_gt(af, float64(-2.147483649e+09)) == 0 {
		goto O
	}
	if base.F64_lt(af, float64(2.147483648e+09)) == 0 {
		goto O
	}
	aV = base.I32_trunc_sat_f64_s(af)
N:
	b9 = int32(int64(b7) + int64(int32(20)<<(uint(b8)%32)))
	if aV == 0 {
		goto cE
	}
	base.MemoryFill(m, b9, int32(0), aV)
cE:
	if fF < 1 {
		goto cF
	}
	aW = 0
cG:
	iZ = *(*int32)(unsafe.Add(a, uint32(b7+aW*20)))
	fH = iZ
cH:
	aa = fH & int32(int64(int32(2)<<(uint(aU)%32))+int64(int32(-1)))
	if fG < 32769 {
		goto cI
	}
	fI = 2
	fJ = b9 + int32(uint32(aa)>>(uint(fI)%32))*20 + aa<<(uint(fI)%32)&12
	i0 = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if i0 != 0 {
		goto P
	}
	fK = aW + 1
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fK
	ca = fK
cJ:
	if ca != fF {
		aW = ca
		goto cG
	}
cF:
	cO = 0
	*(*int64)(unsafe.Add(a, uint32(fD))) = cO
	*(*int64)(unsafe.Add(a, uint32(fD)+8)) = cO
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+4)))
	i3 = i2 & 223
	*(*uint8)(unsafe.Add(a, uint32(aT)+4)) = uint8(i3)
cB:
	fN = f + Y
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(fN)+19)))
	fO = int32(int64(fN) + int64(int32(20)<<(uint(cb)%32)))
	fP = t
cK:
	ab = fP & int32(int64(int32(2)<<(uint(cb)%32))+int64(int32(-1)))
	if int32(1)<<(uint(cb)%32) < 32769 {
		goto cL
	}
	fQ = 2
	i4 = *(*int32)(unsafe.Add(a, uint32(fO+int32(uint32(ab)>>(uint(fQ)%32))*20+ab<<(uint(fQ)%32)&12)))
	cc = i4
cM:
	if cc == 0 {
		goto a
	}
	cd = Y + -20 + cc*20
	ce = f + cd
	i6 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if i6 != t {
		goto cN
	}
	fR = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	if fR == base.I32_trunc_sat_f64_u(i) {
		A = cd
		goto g
	}
	cP = int64(*(*uint8)(unsafe.Add(a, uint32(ce)+18)))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(fR)
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cP
	hi = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hj
	i7 = Fn2093(m, b+144, b+128)
	a = m.M
	if i7 != 0 {
		A = cd
		goto g
	}
cN:
	fP = ab + 1
	goto cK
O:
	iY = Fn1990(m, af)
	a = m.M
	aV = iY
	goto N
cC:
	af = base.F64_convert_i32_s(int32(10) << (uint(aU) % 32))
	goto cD
cO:
	fM = aW + 1
	*(*uint16)(unsafe.Add(a, uint32(fL))) = uint16(fM)
	ca = fM
	goto cJ
P:
	fH = aa + 1
	goto cH
cI:
	fL = b9 + aa>>3*20 + aa<<1&14
	i1 = int32(*(*uint16)(unsafe.Add(a, uint32(fL))))
	if i1 == 0 {
		goto cO
	}
	goto P
cL:
	i5 = int32(*(*uint16)(unsafe.Add(a, uint32(fO+ab>>3*20+ab<<1&14))))
	cc = i5
	goto cM
cx:
	ac = cf + 1
	goto k
cu:
	if aR == 1 {
		goto a
	}
	fV = *(*int32)(unsafe.Add(a, _consts[21]))
	fW = aR * 24
	fX = fV + fW
	fY = f + fX
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(fY)+6)))
	if 11 < uint32(aY) {
		goto cP
	}
	if aY == 0 {
		goto a
	}
	je = *(*int32)(unsafe.Add(a, uint32(fY)+8))
	cg = f + je + 8
	ch = 0
cQ:
	jf = *(*int32)(unsafe.Add(a, uint32(cg)))
	if jf == t {
		goto cR
	}
	fZ = ch + 1
	if aY != fZ {
		cg = cg + 12
		ch = fZ
		goto cQ
	}
	goto a
Q:
	jh = *(*int32)(unsafe.Add(a, uint32(f+f1+fW)+8))
	f2 = f + jh + aZ*12
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	if f3 == base.I32_trunc_sat_f64_u(i) {
		ac = aZ
		goto k
	}
	cQ = int64(*(*uint8)(unsafe.Add(a, uint32(f2+5))))
	*(*float64)(unsafe.Add(a, uint32(b)+784)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+800)) = base.F64_convert_i32_s(f3)
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cQ
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = cQ
	hk = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+800))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hl
	ji = Fn2093(m, b+192, b+176)
	a = m.M
	if ji != 0 {
		ac = aZ
		goto k
	}
	goto a
cR:
	aZ = ch + 1
	f1 = fV
	goto Q
cP:
	f0 = Fn1188(m, fX, aY, t)
	a = m.M
	if f0 == 0 {
		goto a
	}
	jg = *(*int32)(unsafe.Add(a, _consts[21]))
	aZ = f0
	f1 = jg
	goto Q
cq:
	f4 = -2147483648
	goto cr
cs:
	ci = 0
	goto ct
cd:
	f5 = f + jj + cj*24 + 8
	goto ce
cf:
	f6 = 12
	goto cg
}
func Fn846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, cI, gH, gI, an, cJ, gJ, gK, cK, cL, gL, gM, gN, ao, cM, gO int64
	var gP, gQ, gR, gS, ap, bl, p, cN, gT, gU, cO, gV, gW, cP, gX, gY int64
	var gZ, g0, g1, g2, g3, g4, bm, bn, cQ, cR, cS, g5, g6, g7, g8, g9 int64
	var ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, cT, cU, cV int64
	var cW, cX, aq, cY, cZ, hn, ho, hp, c0, c1, c2, c3, c4, ar, c5, c6 int64
	var hq, c7, c8, hr, hs, as, c9, da, ht, hu, hv, hw, at, db, dc, hx int64
	var hy, hz, hA, au, dd, de, hB, hC, df, av, dg, dh, hD, hE, hF, hG int64
	var hH, hI, di, dj, dk, dl, hJ, dm, dn, hK, hL, hM, hN, hO, hP, do int64
	var dp, hQ, hR, hS, hT, hU, hV, aw, hW, dq, hX, hY, hZ, h0, dr, ds int64
	var h1, h2, h3, h4, h5, h6, h7, h8, dt, bo, h9, ia, du, dv, bp, dw int64
	var bq, dx, dy, ax, dz, dA, dB, ib, ic, id, dC, br, ie, ig, dD, dE int64
	var bs, dF, bt, dG, dH, ay, dI, dJ, dK, ih, ii, ij, ik, il, im, in int64
	var dL, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, dM, bu, iz, iA int64
	var dN, dO, bv, dP, bw, dQ, dR, az, dS, dT, dU, iB, iC, iD, dV, bx int64
	var iE, iF, dW, dX, by, dY, bz, dZ, d0, aA, d1, d2, d3, iG int64
	var iH, c, iI, d4, d5, bA, aB, iJ, iK, iL, iM, R, iN, d6, aC, d7 int32
	var e, d8, d9, ea, bB, aD, iO, iP, iQ, S, h, eb, ec, ed, iR, iS int32
	var v, iT, aE, bC, ee, w, bD, ef, eg, eh, ei, bE, ej, bF, T, ek int32
	var el, em, en, aF, bG, U, eo, ep, eq, bH, bI, er, es, et, eu, ev int32
	var bJ, aG, ew, ex, iU, ey, aH, bK, iV, ez, bL, eA, eB, V, eC, eD int32
	var q, aI, bM, bN, x, eE, eF, eG, eH, aJ, eI, iW, iX, eJ, eK, W int32
	var bO, iY, eL, iZ, eM, bP, bQ, aK, eN, eO, eP, aL, bR, aM, i0, eQ int32
	var X, eR, eS, i1, eT, eU, i2, eV, bS, i3, i4, eW, bT, eX, eY, Y int32
	var eZ, i5, i6, bU, bV, bW, i7, e0, i8, y, i9, e1, ja, jb, aN, e2 int32
	var jc, jd, e3, e4, e5, e6, e7, aO, je, bX, bY, jf, e8, e9, jg, fa int32
	var fb, jh, fc, fd, ji, fe, ff, fg, jj, jk, bZ, b0, Z, b1, b2, r int32
	var f, s, d, b, jl, jm, jn, jo, b3, jp, jq, fh, aP, fi, fj, b4 int32
	var aQ, jr, js, jt, aa, ab, fk, ju, fl, jv, b5, fm, fn, jw, jx, fo int32
	var jy, fp, fq, b6, aR, jz, jA, jB, ac, ad, fr, jC, fs, jD, b7, ft int32
	var fu, jE, jF, fv, jG, jH, fw, jI, jJ, jK, jL, jM, fx, fy, aS, fz int32
	var jN, aT, aU, ae, fA, fB, af, b8, fC, fD, b9, fE, fF, fG, ca, jO int32
	var fH, fI, fJ, cb, aV, jP, jQ, jR, aW, cc, fK, fL, fM, jS, jT, fN int32
	var z, jU, jV, jW, ag, aX, fO, jX, aY, aZ, fP, a0, cd, fQ, fR, ce int32
	var fS, fT, fU, cf, fV, fW, a1, fX, jY, A, ah, jZ, j0, j1, cg, j2 int32
	var a2, ch, B, j3, j4, j5, j6, j7, ci, j8, j9, ka, kb, fY, a3, cj int32
	var C, kc, kd, ke, kf, kg, D, ai, kh, ki, kj, ck, kk, a4, cl, E int32
	var kl, km, kn, ko, kp, cm, kq, kr, ks, kt, aj, fZ, cn, co, f0, ku int32
	var kv, kw, f1, f2, a5, cp, F, kx, ky, kz, kA, kB, kC, f3, cq, f4 int32
	var cr, f5, f6, f7, f8, cs, a6, kD, kE, kF, kG, a7, kH, f9, a8, ga int32
	var kI, kJ, ct, a9, ba, kK, bb, cu, gb, gc, gd, ge, bc, kL, G, ak int32
	var kM, kN, kO, cv, kP, bd, cw, H, kQ, kR, kS, kT, kU, cx, kV, kW int32
	var kX, kY, gf, be, cy, I, kZ, k0, k1, k2, k3, J, al, k4, k5, k6 int32
	var cz, k7, bf, cA, K, k8, k9, la, lb, lc, cB, ld, le, lf, lg, am int32
	var gg, gh, cC, gi, gj, gk, gl int32
	var gm, lh, gn, gp, gq, gr, cD, li, gs, gt, bg, i, t, L, gu, cE float64
	var gv, lj, lk, N, cF, gw, gx, bh, n, o, ll, bi, O, j, lm, bj float64
	var ln, lo, gy, gz, gA, bk, P, k, u, l, gB, gC, gD, cG, gE, Q float64
	var gF, cH, gG float64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = jj, j0, j8, kb, ki, kq, kt, kN, kV, kY, k5, ld, lg
	g = 0
	iH = m.G0
	c = iH - 1216
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+1160)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+1152)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+1120)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+1128)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+1144)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+1136)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+1112)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+1104)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+1096)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+1088)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+1080)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+1072)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+1064)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+1056)) = g
	cI = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if cI == 6 {
		r = l0
		f = l1
		s = l2
		d = l3
		b = c
		cR = g
		gv = float64(0)
		cS = cI
		goto ab
	}
	gH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+816)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+824)) = gI
	Fn894(m, c+1200, c+816)
	a = m.M
	iI = m.ExcPending
	if iI != 0 {
		goto a
	}
	gm = float64(0)
	an = 0
	lh = *(*float64)(unsafe.Add(a, uint32(c)+1200))
	if base.F64_eq(lh, gm) != 0 {
		bZ = l0
		b0 = l1
		Z = l2
		b1 = l3
		b2 = c
		bm = an
		cE = gm
		bn = an
		goto u
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	d5 = int32(*(*uint16)(unsafe.Add(a, uint32(d4<<1)+uint32(_consts[5]))))
	bA = d4 * 12
	aB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[6])))
	iJ = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[7])))
	if uint32(iJ) <= uint32(aB) {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[6]))) = aB + d5
	iK = *(*int32)(unsafe.Add(a, _consts[8]))
	iL = 72
	*(*uint8)(unsafe.Add(a, uint32(iK+int32(uint32(aB)>>4)))) = uint8(iL)
	R = aB
ad:
	iN = 0
	d6 = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = d6 + R
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = iN
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = 4
	d7 = R + 16
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = d7
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	base.MemoryFill(m, d6+d7, int32(0), int32(32))
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d8 = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	d9 = 7
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(d8<<1)+uint32(_consts[5]))))
	bB = d8 * 12
	aD = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[6])))
	iO = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[7])))
	if uint32(iO) <= uint32(aD) {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[6]))) = aD + ea
	iP = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(iP+int32(uint32(aD)>>4)))) = uint8(d9)
	S = aD
af:
	h = e + S
	*(*int64)(unsafe.Add(a, uint32(h))) = 281474976841728
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	eb = S + 16
	ec = 2147483647
	if uint32(eb) < uint32(ec) {
		goto ag
	}
	ed = ec
ah:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ed
	cJ = 7
	*(*int64)(unsafe.Add(a, uint32(c)+1160)) = cJ
	gn = base.F64_convert_i32_u(S)
	*(*float64)(unsafe.Add(a, uint32(c)+1152)) = gn
	*(*int64)(unsafe.Add(a, uint32(c)+1144)) = cJ
	*(*float64)(unsafe.Add(a, uint32(c)+1136)) = gn
	gJ = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+800)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+808)) = gK
	Fn704(m, c+1200, c+800)
	a = m.M
	iR = m.ExcPending
	if iR != 0 {
		goto a
	}
	gp = float64(0)
	gq = base.F64_convert_i32_u(R)
	cK = 72
	gr = *(*float64)(unsafe.Add(a, uint32(c)+1200))
	if base.F64_gt(gr, gp) == 0 {
		bZ = l0
		b0 = l1
		Z = l2
		b1 = l3
		b2 = c
		bm = cK
		cE = gq
		bn = an
		goto u
	}
	cD = gp
ai:
	cL = 1
	*(*int64)(unsafe.Add(a, uint32(c)+1144)) = cL
	*(*float64)(unsafe.Add(a, uint32(c)+1136)) = cD
	gL = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+784)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+792)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(c)+1136))
	*(*int64)(unsafe.Add(a, uint32(c)+768)) = gN
	*(*int64)(unsafe.Add(a, uint32(c)+776)) = cL
	Fn657(m, c+1200, c+784, c+768)
	a = m.M
	iS = m.ExcPending
	if iS != 0 {
		goto a
	}
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(c)+1120)) = ao
	*(*int64)(unsafe.Add(a, uint32(c)+1128)) = ao
	li = *(*float64)(unsafe.Add(a, uint32(c)+1200))
	gs = float64(0)
	cM = *(*int64)(unsafe.Add(a, uint32(c)+1208))
	v = base.I32_wrap_i64(cM)
	if 66 < v {
		goto aj
	}
	if uint32(v+-35) < 2 {
		goto e
	}
	if v == 1 {
		goto e
	}
	bg = gs
	bl = ao
v:
	if base.I32_trunc_sat_f64_u(bg) == 0 {
		goto c
	}
	i = bg
	p = bl
ak:
	aE = base.I32_wrap_i64(p)
	if aE == 5 {
		q = 0
		goto w
	}
	bC = base.I32_trunc_sat_f64_u(i)
	ee = 2147483647
	if uint32(bC) < uint32(ee) {
		goto al
	}
	w = ee
am:
	bD = *(*int32)(unsafe.Add(a, uint32(e+bC)))
	if aE != 67 {
		goto an
	}
	ef = 1
	eg = bD << (uint(ef) % 32)
	if ef <= eg {
		goto ao
	}
	V = 374761393
k:
	eC = (int32(uint32(V)>>15) ^ V) * -2048144777
	eD = (int32(uint32(eC)>>13) ^ eC) * -1028477379
	q = int32(uint32(eD)>>16) ^ eD
w:
	if S == 0 {
		goto b
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(h)+6)))
	if aI != 0 {
		goto ap
	}
	bM = *(*int32)(unsafe.Add(a, uint32(h)))
	bN = bM * 20
	x = *(*int32)(unsafe.Add(a, uint32(h)+12))
	eE = bN + x
	if aE != 5 {
		goto aq
	}
	if bN < 1 {
		goto b
	}
	eF = base.I32_trunc_sat_f64_u(i)
	eG = 2147483647
	if uint32(eF) < uint32(eG) {
		goto ar
	}
	eH = eG
as:
	aJ = x
at:
	eI = e + aJ
	iW = *(*int32)(unsafe.Add(a, uint32(eI+4)))
	if iW != eH {
		goto au
	}
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(eI+18))))
	if iX&255 == 5 {
		y = aJ
		goto d
	}
au:
	eJ = aJ + 20
	if eJ < eE {
		aJ = eJ
		goto at
	}
b:
	gZ = *(*int64)(unsafe.Add(a, uint32(c)+1160))
	*(*int64)(unsafe.Add(a, uint32(c)+648)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(c)+1152))
	*(*int64)(unsafe.Add(a, uint32(c)+640)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(c)+1120))
	*(*int64)(unsafe.Add(a, uint32(c)+624)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(c)+1128))
	*(*int64)(unsafe.Add(a, uint32(c)+632)) = g2
	jj = Fn719(m, c+640, c+624, q, 14)
	a = m.M
	jk = m.ExcPending
	if jk != 0 {
		goto a
	}
	g3 = *(*int64)(unsafe.Add(a, uint32(c)+1120))
	*(*int64)(unsafe.Add(a, uint32(c)+608)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(c)+1128))
	*(*int64)(unsafe.Add(a, uint32(c)+616)) = g4
	Fn2085(m, c+1200, R, c+608)
	a = m.M
c:
	gu = base.F64_add(cD, float64(1))
	if base.F64_lt(gu, gr) != 0 {
		cD = gu
		goto ai
	}
	bZ = l0
	b0 = l1
	Z = l2
	b1 = l3
	b2 = c
	bm = cK
	cE = gq
	bn = an
u:
	cQ = 0
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = cQ
	*(*int64)(unsafe.Add(a, uint32(Z))) = cQ
	r = bZ
	f = b0
	s = Z
	d = b1
	b = b2
	cR = bm
	gv = cE
	cS = bn
ab:
	jl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch jl + -35 {
	case 0:
		goto av
	case 1:
		goto aw
	default:
	}
x:
	hi = *(*int64)(unsafe.Add(a, uint32(d)+8))
	b3 = base.I32_wrap_i64(hi)
	if b3 != 1 {
		goto ax
	}
	jp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if jp != 1 {
		goto ay
	}
	lj = *(*float64)(unsafe.Add(a, uint32(d)))
	N = lj
az:
	cF = float64(0)
	if base.F64_gt(N, cF)|base.F64_lt(N, cF) != 1 {
		bh = cF
		goto l
	}
	if base.F64_ne(base.F64_abs(N), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto aA
	}
	bh = N
l:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = bh
	fh = *(*int32)(unsafe.Add(a, _consts[0]))
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	fi = 72
	fj = int32(*(*uint16)(unsafe.Add(a, uint32(aP<<1)+uint32(_consts[5]))))
	b4 = aP * 12
	aQ = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[6])))
	jr = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[7])))
	if uint32(jr) <= uint32(aQ) {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[6]))) = aQ + fj
	js = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(js+int32(uint32(aQ)>>4)))) = uint8(fi)
	aa = aQ
aC:
	ab = fh + aa
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aa + 16
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	hl = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = hm
	fk = b + 352
	n = *(*float64)(unsafe.Add(a, uint32(fk)))
	cT = *(*int64)(unsafe.Add(a, uint32(fk)+8))
	cU = cT + -1
	if 3 < uint64(cU) {
		goto m
	}
	switch base.I32_wrap_i64(cU) {
	default:
	case 1, 2:
		goto m
	case 3:
		goto aD
	}
	cV = base.I64_reinterpret_f64(n)
	if 18444492273895866367 < uint64(cV) {
		goto aE
	}
	cW = cV
aF:
	aq = cW
y:
	jw = 0
	jx = *(*int32)(unsafe.Add(a, _consts[0]))
	fo = jx + aa
	*(*int32)(unsafe.Add(a, uint32(fo))) = 1
	if aq == 0 {
		goto aG
	}
	cY = aq
aH:
	*(*int64)(unsafe.Add(a, uint32(fo+jw)+16)) = cY
	*(*int32)(unsafe.Add(a, uint32(ab))) = 2
	*(*int64)(unsafe.Add(a, uint32(ab)+24)) = 4621819117588971520
	*(*float64)(unsafe.Add(a, uint32(b)+1040)) = base.F64_convert_i32_u(aa)
	cZ = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1048)) = cZ
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = cZ
	hn = *(*int64)(unsafe.Add(a, uint32(b)+1040))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hn
	Fn604(m, b+1104, b+336)
	a = m.M
	jy = m.ExcPending
	if jy != 0 {
		goto a
	}
	fp = 72
	fq = int32(*(*uint16)(unsafe.Add(a, uint32(aP<<1)+uint32(_consts[5]))))
	b6 = aP * 12
	aR = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[6])))
	jz = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[7])))
	if uint32(jz) <= uint32(aR) {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[6]))) = aR + fq
	jA = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(jA+int32(uint32(aR)>>4)))) = uint8(fp)
	ac = aR
aJ:
	ad = fh + ac
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ac + 16
	*(*int32)(unsafe.Add(a, uint32(ad))) = 0
	ho = *(*int64)(unsafe.Add(a, uint32(b)+1112))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+1104))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hp
	fr = b + 320
	o = *(*float64)(unsafe.Add(a, uint32(fr)))
	c0 = *(*int64)(unsafe.Add(a, uint32(fr)+8))
	c1 = c0 + -1
	if 3 < uint64(c1) {
		goto n
	}
	switch base.I32_wrap_i64(c1) {
	default:
	case 1, 2:
		goto n
	case 3:
		goto aK
	}
	c2 = base.I64_reinterpret_f64(o)
	if 18444492273895866367 < uint64(c2) {
		goto aL
	}
	c3 = c2
aM:
	ar = c3
z:
	jE = 0
	jF = *(*int32)(unsafe.Add(a, _consts[0]))
	fv = jF + ac
	*(*int32)(unsafe.Add(a, uint32(fv))) = 1
	if ar == 0 {
		goto aN
	}
	c5 = ar
aO:
	*(*int64)(unsafe.Add(a, uint32(fv+jE)+16)) = c5
	*(*int32)(unsafe.Add(a, uint32(ad))) = 2
	*(*int64)(unsafe.Add(a, uint32(ad)+24)) = -2243003720663040
	*(*float64)(unsafe.Add(a, uint32(b)+1024)) = base.F64_convert_i32_u(ac)
	c6 = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1032)) = c6
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c6
	hq = *(*int64)(unsafe.Add(a, uint32(b)+1024))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hq
	Fn603(m, b+1088, b+304)
	a = m.M
	jG = m.ExcPending
	if jG != 0 {
		goto a
	}
	c7 = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1016)) = c7
	c8 = 4675600629350006784
	*(*int64)(unsafe.Add(a, uint32(b)+1008)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c7
	hr = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = hs
	Fn1151(m, d, b+288, b+272)
	a = m.M
	jH = m.ExcPending
	if jH != 0 {
		goto a
	}
A:
	ll = *(*float64)(unsafe.Add(a, uint32(d)))
	fx = base.I32_trunc_sat_f64_u(ll)
	di = int64(*(*uint32)(unsafe.Add(a, uint32(d)+8)))
	if di != 0 {
		goto aP
	}
	if fx == 0 {
		goto B
	}
aP:
	fy = *(*int32)(unsafe.Add(a, _consts[0]))
	aS = fy + fx
	fz = *(*int32)(unsafe.Add(a, uint32(aS)))
	if fz != -1 {
		ca = fz
		goto C
	}
	bi = float64(0)
	jN = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(fy+(jN-aT)+-4)))
	if aU < 0 {
		j = bi
		goto f
	}
	ae = base.I32_wrap_i64(di)
	if 83 <= ae {
		goto aQ
	}
	af = 1
o:
	b8 = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	if -1 < b8 {
		goto aR
	}
	if aU < aT {
		j = bi
		goto f
	}
	O = base.F64_floor(base.F64_div(base.F64_convert_i32_s(aU-aT), base.F64_convert_i32_u(af)))
	if base.F64_gt(O, float64(-2.147483649e+09)) == 0 {
		goto D
	}
	if base.F64_lt(O, float64(2.147483648e+09)) == 0 {
		goto D
	}
	b9 = base.I32_trunc_sat_f64_s(O)
aS:
	if b9 < 0 {
		j = bi
		goto f
	}
	fE = b9
aT:
	j = base.F64_convert_i32_u(fE)
f:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto E
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto E
	}
	ca = base.I32_trunc_sat_f64_s(j)
C:
	if ca != 0 {
		goto B
	}
	dj = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = dj
	*(*int64)(unsafe.Add(a, uint32(d))) = dj
B:
	dk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = dk
	if base.I32_wrap_i64(cS) != 0 {
		goto aU
	}
	lm = *(*float64)(unsafe.Add(a, uint32(s)))
	if base.I32_trunc_sat_f64_u(lm) == 0 {
		goto aV
	}
aU:
	jO = *(*int32)(unsafe.Add(a, _consts[0]))
	fH = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	fI = 7
	fJ = int32(*(*uint16)(unsafe.Add(a, uint32(fH<<1)+uint32(_consts[5]))))
	cb = fH * 12
	aV = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[6])))
	jP = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[7])))
	if uint32(jP) <= uint32(aV) {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[6]))) = aV + fJ
	jQ = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*uint8)(unsafe.Add(a, uint32(jQ+int32(uint32(aV)>>4)))) = uint8(fI)
	aW = aV
aX:
	cc = jO + aW
	*(*int64)(unsafe.Add(a, uint32(cc))) = 281474976841728
	*(*int32)(unsafe.Add(a, uint32(cc)+8)) = 0
	fK = aW + 16
	fL = 2147483647
	if uint32(fK) < uint32(fL) {
		goto aY
	}
	fM = fL
aZ:
	*(*int32)(unsafe.Add(a, uint32(cc)+12)) = fM
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = base.F64_convert_i32_u(aW)
	dl = 7
	*(*int64)(unsafe.Add(a, uint32(b)+1080)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = dl
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+1072)) = hJ
	dm = 195
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = dm
	dn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = dn
	hK = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hL
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dm
	hM = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hN
	Fn659(m, b+1200, b+256, b+240, b+224)
	a = m.M
	jS = m.ExcPending
	if jS != 0 {
		goto a
	}
	hO = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = hP
aV:
	do = 195
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = do
	dp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = dp
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+1072))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+1080))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hR
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = do
	hS = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hV
	Fn808(m, b+1200, b+208, b+192, b+176, b+160)
	a = m.M
	jT = m.ExcPending
	if jT != 0 {
		goto a
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aw
	hW = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(f))) = hW
	bj = *(*float64)(unsafe.Add(a, uint32(f)))
	fN = base.I32_trunc_sat_f64_u(bj)
	z = base.I32_wrap_i64(aw)
	if z != 0 {
		goto F
	}
	if fN != 0 {
		goto F
	}
	dq = 0
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = dq
	*(*int64)(unsafe.Add(a, uint32(r))) = dq
p:
	m.G0 = b + 1216
	return
a:
	return
ac:
	iM = Fn2003(m, d5, 72)
	a = m.M
	R = iM
	goto ad
ae:
	iQ = Fn2003(m, ea, d9)
	a = m.M
	S = iQ
	goto af
ag:
	ed = eb
	goto ah
e:
	*(*int64)(unsafe.Add(a, uint32(c)+1208)) = cM
	*(*float64)(unsafe.Add(a, uint32(c)+1200)) = li
	if v&-129 != 67 {
		goto a0
	}
	gO = *(*int64)(unsafe.Add(a, uint32(c)+1208))
	*(*int64)(unsafe.Add(a, uint32(c)+1192)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(c)+1200))
	*(*int64)(unsafe.Add(a, uint32(c)+1184)) = gP
a1:
	gS = *(*int64)(unsafe.Add(a, uint32(c)+1184))
	*(*int64)(unsafe.Add(a, uint32(c)+1120)) = gS
	ap = *(*int64)(unsafe.Add(a, uint32(c)+1192))
	*(*int64)(unsafe.Add(a, uint32(c)+1128)) = ap
	gt = *(*float64)(unsafe.Add(a, uint32(c)+1120))
	if base.I32_wrap_i64(ap) != 0 {
		i = gt
		p = ap
		goto ak
	}
	bg = gt
	bl = ap
	goto v
aj:
	if v == 195 {
		goto e
	}
	if v != 67 {
		bg = gs
		bl = ao
		goto v
	}
	goto e
a0:
	gQ = *(*int64)(unsafe.Add(a, uint32(c)+1208))
	*(*int64)(unsafe.Add(a, uint32(c)+760)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(c)+1200))
	*(*int64)(unsafe.Add(a, uint32(c)+752)) = gR
	Fn575(m, c+1184, c+752)
	a = m.M
	iT = m.ExcPending
	if iT != 0 {
		goto a
	}
	goto a1
al:
	w = bC
	goto am
an:
	bJ = bD + w
	if bD < 4 {
		aH = w
		bK = 374761393
		goto a2
	}
	aG = w
	ew = 374761393
a3:
	ex = aG + 4
	iU = *(*int32)(unsafe.Add(a, uint32(e+4+aG)))
	ey = base.I32_rotl(iU*-1028477379+ew, int32(17)) * 668265263
	if aG+8 <= bJ {
		aG = ex
		ew = ey
		goto a3
	}
	aH = ex
	bK = ey
a2:
	if bJ == aH {
		bL = bK
		goto a4
	}
	iV = *(*int32)(unsafe.Add(a, uint32(e+aH)+4))
	ez = -1
	bL = base.I32_rotl(iV&int32(int64(ez<<(uint((bJ-aH)<<3)%32))^int64(ez))*-1028477379+bK, int32(17)) * 668265263
a4:
	eA = (int32(uint32(bL)>>15) ^ bL) * -2048144777
	eB = (int32(uint32(eA)>>13) ^ eA) * -1028477379
	q = int32(uint32(eB)>>16) ^ eB
	goto w
ao:
	eh = eg + w
	ei = 0
	bE = ei
	ej = ei
	bF = 374761393
	T = w + 2
a5:
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(e+T+2))))
	el = int32(int64(ek&255<<(uint(bE)%32)) | int64(ej))
	em = bE + 8
	if em != 32 {
		aF = em
		bG = el
		U = bF
		goto a6
	}
	en = 0
	aF = en
	bG = en
	U = base.I32_rotl(el*-1028477379+bF, int32(17)) * 668265263
a6:
	eo = int32(uint32(ek) >> 8)
	if eo == 0 {
		bH = aF
		bI = bG
		goto a7
	}
	ep = int32(int64(eo<<(uint(aF)%32)) | int64(bG))
	eq = aF + 8
	if eq == 32 {
		goto a8
	}
	bH = eq
	bI = ep
a7:
	if eh <= T {
		goto a9
	}
	et = bH
	eu = bI
	ev = U
ba:
	bE = et
	ej = eu
	bF = ev
	T = T + 2
	goto a5
a9:
	if bH == 0 {
		V = U
		goto k
	}
	V = base.I32_rotl(bI*-1028477379+U, int32(17)) * 668265263
	goto k
a8:
	er = base.I32_rotl(ep*-1028477379+U, int32(17)) * 668265263
	es = 0
	if T < eh {
		et = es
		eu = es
		ev = er
		goto ba
	}
	V = er
	goto k
G:
	if fg != 0 {
		goto c
	}
	goto b
H:
	if base.F64_lt(L, float64(0)) != 0 {
		goto bb
	}
	fe = 2147483647
bc:
	if base.F64_ne(L, L) != 0 {
		goto bd
	}
	ff = fe
be:
	fg = ff
	goto G
ap:
	if aE != 5 {
		goto bf
	}
	e1 = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if e1 == 0 {
		goto b
	}
	ja = *(*int32)(unsafe.Add(a, _consts[21]))
	jb = *(*int32)(unsafe.Add(a, uint32(e+ja+aI*24)+8))
	aN = e + 17 + jb
	e2 = e1
bg:
	jc = *(*int32)(unsafe.Add(a, uint32(aN+-5)))
	if jc != base.I32_trunc_sat_f64_u(i) {
		goto bh
	}
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if jd&255 == 5 {
		goto c
	}
bh:
	e3 = e2 + -1
	if e3 == 0 {
		goto b
	}
	aN = aN + 12
	e2 = e3
	goto bg
d:
	if y == 0 {
		goto b
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	L = base.F64_add(base.F64_div(base.F64_convert_i32_s(y-i9), float64(20)), float64(1))
	if base.F64_gt(L, float64(-2.147483649e+09)) == 0 {
		goto H
	}
	if base.F64_lt(L, float64(2.147483648e+09)) == 0 {
		goto H
	}
	fg = base.I32_trunc_sat_f64_s(L)
	goto G
aq:
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if eK&8 != 0 {
		goto bi
	}
	if bN < 1 {
		goto b
	}
	W = x
bj:
	bO = e + W
	iY = *(*int32)(unsafe.Add(a, uint32(bO)))
	if iY != q {
		goto bk
	}
	eL = *(*int32)(unsafe.Add(a, uint32(bO+4)))
	if eL == base.I32_trunc_sat_f64_u(i) {
		y = W
		goto d
	}
	cN = int64(*(*uint8)(unsafe.Add(a, uint32(bO+18))))
	*(*float64)(unsafe.Add(a, uint32(c)+1184)) = i
	*(*float64)(unsafe.Add(a, uint32(c)+1200)) = base.F64_convert_i32_s(eL)
	*(*int64)(unsafe.Add(a, uint32(c)+680)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+664)) = cN
	*(*int64)(unsafe.Add(a, uint32(c)+1192)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+1208)) = cN
	gT = *(*int64)(unsafe.Add(a, uint32(c)+1184))
	*(*int64)(unsafe.Add(a, uint32(c)+672)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(c)+1200))
	*(*int64)(unsafe.Add(a, uint32(c)+656)) = gU
	iZ = Fn2093(m, c+672, c+656)
	a = m.M
	if iZ != 0 {
		y = W
		goto d
	}
bk:
	eM = W + 20
	if eM < eE {
		W = eM
		goto bj
	}
	goto b
ar:
	eH = eF
	goto as
bi:
	if eK&32 == 0 {
		goto bl
	}
	bP = e + x
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+19)))
	aK = bQ & 31
	eN = int32(1) << (uint(bQ) % 32)
	if eN < 16 {
		aL = 0
		goto I
	}
	if 15 < uint32(aK) {
		goto bm
	}
	t = base.F64_convert_i32_u(int32(5) << (uint(aK) % 32))
bn:
	if base.F64_gt(t, float64(-2.147483649e+09)) == 0 {
		goto J
	}
	if base.F64_lt(t, float64(2.147483648e+09)) == 0 {
		goto J
	}
	aL = base.I32_trunc_sat_f64_s(t)
I:
	bR = int32(int64(bP) + int64(int32(20)<<(uint(bQ)%32)))
	if aL == 0 {
		goto bo
	}
	base.MemoryFill(m, bR, int32(0), aL)
bo:
	if bM < 1 {
		goto bp
	}
	aM = 0
bq:
	i0 = *(*int32)(unsafe.Add(a, uint32(bP+aM*20)))
	eQ = i0
br:
	X = eQ & int32(int64(int32(2)<<(uint(aK)%32))+int64(int32(-1)))
	if eN < 32769 {
		goto bs
	}
	eR = 2
	eS = bR + int32(uint32(X)>>(uint(eR)%32))*20 + X<<(uint(eR)%32)&12
	i1 = *(*int32)(unsafe.Add(a, uint32(eS)))
	if i1 != 0 {
		goto K
	}
	eT = aM + 1
	*(*int32)(unsafe.Add(a, uint32(eS))) = eT
	bS = eT
bt:
	if bS != bM {
		aM = bS
		goto bq
	}
bp:
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	i4 = i3 & 223
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(i4)
bl:
	eW = e + x
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(eW)+19)))
	eX = int32(int64(eW) + int64(int32(20)<<(uint(bT)%32)))
	eY = q
bu:
	Y = eY & int32(int64(int32(2)<<(uint(bT)%32))+int64(int32(-1)))
	if int32(1)<<(uint(bT)%32) < 32769 {
		goto bv
	}
	eZ = 2
	i5 = *(*int32)(unsafe.Add(a, uint32(eX+int32(uint32(Y)>>(uint(eZ)%32))*20+Y<<(uint(eZ)%32)&12)))
	bU = i5
bw:
	if bU == 0 {
		goto b
	}
	bV = x + -20 + bU*20
	bW = e + bV
	i7 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if i7 != q {
		goto bx
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	if e0 == base.I32_trunc_sat_f64_u(i) {
		y = bV
		goto d
	}
	cO = int64(*(*uint8)(unsafe.Add(a, uint32(bW)+18)))
	*(*float64)(unsafe.Add(a, uint32(c)+1184)) = i
	*(*float64)(unsafe.Add(a, uint32(c)+1200)) = base.F64_convert_i32_s(e0)
	*(*int64)(unsafe.Add(a, uint32(c)+712)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+696)) = cO
	*(*int64)(unsafe.Add(a, uint32(c)+1192)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+1208)) = cO
	gV = *(*int64)(unsafe.Add(a, uint32(c)+1184))
	*(*int64)(unsafe.Add(a, uint32(c)+704)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(c)+1200))
	*(*int64)(unsafe.Add(a, uint32(c)+688)) = gW
	i8 = Fn2093(m, c+704, c+688)
	a = m.M
	if i8 != 0 {
		y = bV
		goto d
	}
bx:
	eY = Y + 1
	goto bu
J:
	if base.F64_lt(t, float64(0)) != 0 {
		goto by
	}
	eO = 2147483647
bz:
	if base.F64_ne(t, t) != 0 {
		goto bA
	}
	eP = eO
bB:
	aL = eP
	goto I
bm:
	t = base.F64_convert_i32_s(int32(10) << (uint(aK) % 32))
	goto bn
by:
	eO = -2147483648
	goto bz
bA:
	eP = 0
	goto bB
bC:
	eV = aM + 1
	*(*uint16)(unsafe.Add(a, uint32(eU))) = uint16(eV)
	bS = eV
	goto bt
K:
	eQ = X + 1
	goto br
bs:
	eU = bR + X>>3*20 + X<<1&14
	i2 = int32(*(*uint16)(unsafe.Add(a, uint32(eU))))
	if i2 == 0 {
		goto bC
	}
	goto K
bv:
	i6 = int32(*(*uint16)(unsafe.Add(a, uint32(eX+Y>>3*20+Y<<1&14))))
	bU = i6
	goto bw
bf:
	if aI == 1 {
		goto b
	}
	e4 = *(*int32)(unsafe.Add(a, _consts[21]))
	e5 = aI * 24
	e6 = e4 + e5
	e7 = e + e6
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(e7)+6)))
	if 11 < uint32(aO) {
		goto bD
	}
	if aO == 0 {
		goto b
	}
	je = *(*int32)(unsafe.Add(a, uint32(e7)+8))
	bX = e + je + 8
	bY = 0
bE:
	jf = *(*int32)(unsafe.Add(a, uint32(bX)))
	if jf == q {
		goto bF
	}
	e8 = bY + 1
	if aO != e8 {
		bX = bX + 12
		bY = e8
		goto bE
	}
	goto b
L:
	jh = *(*int32)(unsafe.Add(a, uint32(e+fb+e5)+8))
	fc = e + jh + fa*12
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	if fd == base.I32_trunc_sat_f64_u(i) {
		goto c
	}
	cP = int64(*(*uint8)(unsafe.Add(a, uint32(fc+5))))
	*(*float64)(unsafe.Add(a, uint32(c)+1184)) = i
	*(*float64)(unsafe.Add(a, uint32(c)+1200)) = base.F64_convert_i32_s(fd)
	*(*int64)(unsafe.Add(a, uint32(c)+744)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+728)) = cP
	*(*int64)(unsafe.Add(a, uint32(c)+1192)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+1208)) = cP
	gX = *(*int64)(unsafe.Add(a, uint32(c)+1184))
	*(*int64)(unsafe.Add(a, uint32(c)+736)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(c)+1200))
	*(*int64)(unsafe.Add(a, uint32(c)+720)) = gY
	ji = Fn2093(m, c+736, c+720)
	a = m.M
	if ji == 0 {
		goto b
	}
	goto c
bF:
	fa = bY + 1
	fb = e4
	goto L
bD:
	e9 = Fn1188(m, e6, aO, q)
	a = m.M
	if e9 == 0 {
		goto b
	}
	jg = *(*int32)(unsafe.Add(a, _consts[21]))
	fa = e9
	fb = jg
	goto L
bb:
	fe = -2147483648
	goto bc
bd:
	ff = 0
	goto be
aw:
	hb = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if hb&4294967167 != 67 {
		goto bG
	}
	hc = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = hd
bH:
	hg = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(d))) = hh
	goto x
av:
	jm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if jm != 1 {
		goto bI
	}
	g5 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+1200)) = g6
bJ:
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(d))) = ha
	goto x
bI:
	g7 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = g8
	Fn749(m, b+1200, b+576)
	a = m.M
	jn = m.ExcPending
	if jn != 0 {
		goto a
	}
	goto bJ
bG:
	he = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = hf
	Fn575(m, b+1200, b+592)
	a = m.M
	jo = m.ExcPending
	if jo != 0 {
		goto a
	}
	goto bH
ax:
	if b3&-129 != 67 {
		goto bK
	}
	fw = b3 & 255
	switch fw + -67 {
	case 0:
		goto bL
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13:
		goto bM
	case 5:
		goto bN
	case 14:
		goto bO
	default:
	}
	if fw == 195 {
		goto bP
	}
bM:
	Fn2001(m, 42, 39064)
	a = m.M
	jK = m.ExcPending
	if jK != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	hj = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = hk
	Fn749(m, b+1200, b+368)
	a = m.M
	jq = m.ExcPending
	if jq != 0 {
		goto a
	}
	lk = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	N = lk
	goto az
aA:
	gw = float64(0)
	gx = base.F64_trunc(N)
	if base.F64_eq(gx, gw) != 0 {
		bh = gw
		goto l
	}
	bh = gx
	goto l
aB:
	jt = Fn2003(m, fj, fi)
	a = m.M
	aa = jt
	goto aC
m:
	aq = cT<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(n)) | -2251799813685248
	goto y
aD:
	if base.F64_ge(n, float64(0)) == 0 {
		goto bQ
	}
	if base.F64_lt(n, float64(4.294967296e+09)) != 0 {
		goto m
	}
bQ:
	if base.F64_ge(n, float64(2.251799813685248e+15)) == 0 {
		goto M
	}
	if base.F64_lt(n, float64(2.251804108652544e+15)) == 0 {
		goto M
	}
	fn = base.I32_trunc_sat_f64_u(base.F64_add(n, float64(-2.251799813685248e+15)))
bR:
	aq = base.I64_extend_i32_u(fn) | -2212217395085312
	goto y
aE:
	cW = 9221120237041090560
	goto aF
M:
	ju = 0
	fl = Fn1981(m, ju, 4)
	a = m.M
	jv = *(*int32)(unsafe.Add(a, _consts[0]))
	b5 = fl + jv
	cX = base.I64_trunc_sat_f64_u(base.F64_abs(n))
	*(*int64)(unsafe.Add(a, uint32(b5)+8)) = cX
	*(*int32)(unsafe.Add(a, uint32(b5))) = base.F64_lt(n, float64(0))
	if uint64(cX) < 4294967296 {
		goto bS
	}
	fm = 2
bT:
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = fm
	fn = fl
	goto bR
bS:
	fm = 1
	goto bT
aG:
	cY = -2243003720663040
	goto aH
aI:
	jB = Fn2003(m, fq, fp)
	a = m.M
	ac = jB
	goto aJ
n:
	ar = c0<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(o)) | -2251799813685248
	goto z
aK:
	if base.F64_ge(o, float64(0)) == 0 {
		goto bU
	}
	if base.F64_lt(o, float64(4.294967296e+09)) != 0 {
		goto n
	}
bU:
	if base.F64_ge(o, float64(2.251799813685248e+15)) == 0 {
		goto N
	}
	if base.F64_lt(o, float64(2.251804108652544e+15)) == 0 {
		goto N
	}
	fu = base.I32_trunc_sat_f64_u(base.F64_add(o, float64(-2.251799813685248e+15)))
bV:
	ar = base.I64_extend_i32_u(fu) | -2212217395085312
	goto z
aL:
	c3 = 9221120237041090560
	goto aM
N:
	jC = 0
	fs = Fn1981(m, jC, 4)
	a = m.M
	jD = *(*int32)(unsafe.Add(a, _consts[0]))
	b7 = fs + jD
	c4 = base.I64_trunc_sat_f64_u(base.F64_abs(o))
	*(*int64)(unsafe.Add(a, uint32(b7)+8)) = c4
	*(*int32)(unsafe.Add(a, uint32(b7))) = base.F64_lt(o, float64(0))
	if uint64(c4) < 4294967296 {
		goto bW
	}
	ft = 2
bX:
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = ft
	fu = fs
	goto bV
bW:
	ft = 1
	goto bX
aN:
	c5 = -2243003720663040
	goto aO
g:
	hH = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(d))) = hI
	goto A
bP:
	av = 1
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = av
	dg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+928)) = dg
	dh = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+912)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+920)) = av
	hD = *(*int64)(unsafe.Add(a, uint32(d)+8))
	hE = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hE
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = hD
	Fn1153(m, b+1200, b+464, b+448, b+432)
	a = m.M
	jM = m.ExcPending
	if jM != 0 {
		goto a
	}
	hF = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = hG
	goto g
bK:
	df = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = df
	*(*int64)(unsafe.Add(a, uint32(d))) = df
	goto A
bL:
	au = 1
	*(*int64)(unsafe.Add(a, uint32(b)+1000)) = au
	dd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+992)) = dd
	de = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+976)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+984)) = au
	hB = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hC
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = de
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = au
	Fn1235(m, b+1136, b+512, b+496, b+480)
	a = m.M
	jL = m.ExcPending
	if jL != 0 {
		goto a
	}
	goto g
bO:
	at = 1
	*(*int64)(unsafe.Add(a, uint32(b)+904)) = at
	db = 0
	*(*int64)(unsafe.Add(a, uint32(b)+896)) = db
	dc = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+888)) = at
	hx = *(*int64)(unsafe.Add(a, uint32(d)+8))
	hy = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = db
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = hy
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hx
	Fn742(m, b+1200, b+416, b+400, b+384)
	a = m.M
	jJ = m.ExcPending
	if jJ != 0 {
		goto a
	}
	hz = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = hA
	goto g
bN:
	as = 1
	*(*int64)(unsafe.Add(a, uint32(b)+968)) = as
	c9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+960)) = c9
	da = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+944)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+952)) = as
	ht = *(*int64)(unsafe.Add(a, uint32(d)+8))
	hu = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = c9
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = da
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = hu
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = ht
	Fn589(m, b+1200, b+560, b+544, b+528)
	a = m.M
	jI = m.ExcPending
	if jI != 0 {
		goto a
	}
	hv = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = hw
	goto g
aQ:
	if !(85 <= uint32(ae)) {
		af = 2
		goto o
	}
	if !(87 <= uint32(ae)) {
		af = 4
		goto o
	}
	if ae == 90 {
		goto bY
	}
	fA = 8
bZ:
	if ae == 89 {
		goto b0
	}
	fB = fA
b1:
	af = fB
	goto o
bY:
	fA = 4
	goto bZ
b0:
	fB = 2
	goto b1
D:
	if base.F64_lt(O, float64(0)) != 0 {
		goto b2
	}
	fC = 2147483647
b3:
	if base.F64_ne(O, O) != 0 {
		goto b4
	}
	fD = fC
b5:
	b9 = fD
	goto aS
aR:
	if b8*af+aT <= aU {
		fE = b8
		goto aT
	}
	j = bi
	goto f
b2:
	fC = -2147483648
	goto b3
b4:
	fD = 0
	goto b5
E:
	if base.F64_lt(j, float64(0)) != 0 {
		goto b6
	}
	fF = 2147483647
b7:
	if base.F64_ne(j, j) != 0 {
		goto b8
	}
	fG = fF
b9:
	ca = fG
	goto C
b6:
	fF = -2147483648
	goto b7
b8:
	fG = 0
	goto b9
aW:
	jR = Fn2003(m, fJ, fI)
	a = m.M
	aW = jR
	goto aX
aY:
	fM = fK
	goto aZ
F:
	if z != 1 {
		goto ca
	}
	*(*float64)(unsafe.Add(a, uint32(b)+1168)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = aw
	if aw != 1 {
		goto cb
	}
	gy = bj
	gz = bj
cc:
	gA = base.F64_sub(gz, gy)
	if base.F64_ne(gA, gA) != 0 {
		goto cd
	}
	dr = 1
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = dr
	ds = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = ds
	h1 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	h2 = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h1
	Fn1032(m, b+1200, b+16, b)
	a = m.M
	jW = m.ExcPending
	if jW != 0 {
		goto a
	}
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+1208))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+1200))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = h4
ce:
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+1144))
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	*(*int64)(unsafe.Add(a, uint32(r))) = h6
	goto p
ca:
	if z&-129 != 67 {
		goto cf
	}
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	aX = ag + fN
	fO = *(*int32)(unsafe.Add(a, uint32(aX)))
	if fO != -1 {
		cf = fO
		goto O
	}
	bk = float64(0)
	jX = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(ag+(jX-aY)+-4)))
	if aZ < 0 {
		k = bk
		goto h
	}
	if 83 <= uint32(z) {
		goto cg
	}
	a0 = 1
P:
	cd = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	if -1 < cd {
		goto ch
	}
	if aZ < aY {
		k = bk
		goto h
	}
	P = base.F64_floor(base.F64_div(base.F64_convert_i32_s(aZ-aY), base.F64_convert_i32_u(a0)))
	if base.F64_gt(P, float64(-2.147483649e+09)) == 0 {
		goto Q
	}
	if base.F64_lt(P, float64(2.147483648e+09)) == 0 {
		goto Q
	}
	ce = base.I32_trunc_sat_f64_s(P)
ci:
	if ce < 0 {
		k = bk
		goto h
	}
	fS = ce
cj:
	k = base.F64_convert_i32_u(fS)
h:
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto R
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto R
	}
	cf = base.I32_trunc_sat_f64_s(k)
O:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
	u = base.F64_add(base.F64_convert_i32_s(cf), float64(2))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = u
	if base.F64_gt(u, float64(-2.147483649e+09)) == 0 {
		goto S
	}
	if base.F64_lt(u, float64(2.147483648e+09)) == 0 {
		goto S
	}
	a1 = base.I32_trunc_sat_f64_s(u)
ck:
	fX = a1 + 12
	if uint32(fX) < 8193 {
		goto cl
	}
	jY = m.G0
	A = jY - 32
	m.G0 = A
	ah = fX
T:
	jZ = *(*int32)(unsafe.Add(a, _consts[13]))
	if jZ != 0 {
		goto cm
	}
	Fn2005(m)
	a = m.M
	goto T
cb:
	hX = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hY
	Fn782(m, b+1200, b+48)
	a = m.M
	jU = m.ExcPending
	if jU != 0 {
		goto a
	}
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h0
	ln = *(*float64)(unsafe.Add(a, uint32(b)+1200))
	Fn782(m, b+1184, b+32)
	a = m.M
	jV = m.ExcPending
	if jV != 0 {
		goto a
	}
	lo = *(*float64)(unsafe.Add(a, uint32(b)+1184))
	gy = lo
	gz = ln
	goto cc
cd:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = 4657935875538157568
	goto ce
U:
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = 1
	ba = a9 + ct
	kK = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	l = base.F64_convert_i32_s(bb)
	gB = base.F64_mul(l, float64(4))
	*(*float64)(unsafe.Add(a, uint32(b)+1136)) = gB
	cu = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	gC = base.F64_abs(l)
	if base.F64_lt(gB, base.F64_convert_i32_s(kK)) == 0 {
		cC = ct
		goto V
	}
	if base.F64_lt(gC, float64(9.223372036854776e+18)) != 0 {
		gc = bb
		goto cn
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		gb = 0
		goto co
	}
	gD = float64(4.294967296e+09)
	cG = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), gD)), l)
	if base.F64_lt(cG, float64(0)) != 0 {
		goto cp
	}
	gE = cG
cq:
	gb = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gE))
co:
	gc = gb
cn:
	Q = base.F64_add(base.F64_convert_i32_s(gc<<(uint(cu)%32)), float64(6))
	if base.F64_gt(Q, float64(-2.147483649e+09)) == 0 {
		goto W
	}
	if base.F64_lt(Q, float64(2.147483648e+09)) == 0 {
		goto W
	}
	bc = base.I32_trunc_sat_f64_s(Q)
cr:
	if uint32(bc) < 8193 {
		goto cs
	}
	kL = m.G0
	G = kL - 32
	m.G0 = G
	ak = bc
X:
	kM = *(*int32)(unsafe.Add(a, _consts[13]))
	if kM != 0 {
		goto ct
	}
	Fn2005(m)
	a = m.M
	goto X
cf:
	kw = 0
	f1 = *(*int32)(unsafe.Add(a, _consts[0]))
	f2 = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(f2<<1)+uint32(_consts[5]))))
	cp = f2 * 12
	F = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[6])))
	kx = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[7])))
	if uint32(kx) <= uint32(F) {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[6]))) = F + a5
	ky = *(*int32)(unsafe.Add(a, _consts[8]))
	kz = -2
	*(*uint8)(unsafe.Add(a, uint32(ky+int32(uint32(F)>>4)))) = uint8(kz)
	if a5 == 0 {
		f3 = F
		goto Y
	}
	kA = 0
	kB = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, kB+F, kA, a5)
	cq = F
cv:
	f4 = 2147483647
	if uint32(cq) < uint32(f4) {
		goto cw
	}
	cr = f4
cx:
	f5 = f1 + cr
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(f5)+8)) = f6
	*(*int64)(unsafe.Add(a, uint32(f5))) = 2147483648000
	*(*int64)(unsafe.Add(a, uint32(b)+1096)) = cR
	*(*float64)(unsafe.Add(a, uint32(b)+1088)) = gv
	ik = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1144)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = il
	im = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b)+1104)) = im
	in = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+1112)) = in
	f7 = int32(*(*uint8)(unsafe.Add(a, _consts[4])))
	f8 = int32(*(*uint16)(unsafe.Add(a, uint32(f7<<1)+uint32(_consts[5]))))
	cs = f7 * 12
	a6 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[6])))
	kD = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[7])))
	if uint32(kD) <= uint32(a6) {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[6]))) = a6 + f8
	kE = *(*int32)(unsafe.Add(a, _consts[8]))
	kF = 72
	*(*uint8)(unsafe.Add(a, uint32(kE+int32(uint32(a6)>>4)))) = uint8(kF)
	a7 = a6
cz:
	kH = 0
	f9 = *(*int32)(unsafe.Add(a, _consts[0]))
	a8 = f9 + a7
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = kH
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = 4
	ga = a7 + 16
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = ga
	*(*int32)(unsafe.Add(a, uint32(a8))) = f6
	base.MemoryFill(m, f9+ga, int32(0), int32(32))
	dL = 72
	*(*int64)(unsafe.Add(a, uint32(b)+1064)) = dL
	*(*float64)(unsafe.Add(a, uint32(b)+1056)) = base.F64_convert_i32_u(a7)
	io = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = io
	ip = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(s)+8))
	ir = *(*int64)(unsafe.Add(a, uint32(s)))
	is = *(*int64)(unsafe.Add(a, uint32(b)+1096))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = is
	it = *(*int64)(unsafe.Add(a, uint32(b)+1088))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = it
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ir
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iq
	iu = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iu
	iv = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+1056))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iw
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dL
	kI = Fn714(m, cr, b+144, b+128, b+112, 0, b+96, b+80)
	a = m.M
	kJ = m.ExcPending
	if kJ != 0 {
		goto a
	}
	ct = kI
	a9 = f1
	goto U
cg:
	if !(85 <= uint32(z)) {
		a0 = 2
		goto P
	}
	if uint32(z) < 87 {
		goto cA
	}
	fP = 8
cB:
	a0 = fP
	goto P
cA:
	fP = 4
	goto cB
Q:
	if base.F64_lt(P, float64(0)) != 0 {
		goto cC
	}
	fQ = 2147483647
cD:
	if base.F64_ne(P, P) != 0 {
		goto cE
	}
	fR = fQ
cF:
	ce = fR
	goto ci
ch:
	if cd*a0+aY <= aZ {
		fS = cd
		goto cj
	}
	k = bk
	goto h
cC:
	fQ = -2147483648
	goto cD
cE:
	fR = 0
	goto cF
R:
	if base.F64_lt(k, float64(0)) != 0 {
		goto cG
	}
	fT = 2147483647
cH:
	if base.F64_ne(k, k) != 0 {
		goto cI
	}
	fU = fT
cJ:
	cf = fU
	goto O
cG:
	fT = -2147483648
	goto cH
cI:
	fU = 0
	goto cJ
S:
	if base.F64_lt(u, float64(0)) != 0 {
		goto cK
	}
	fV = 2147483647
cL:
	if base.F64_ne(u, u) != 0 {
		goto cM
	}
	fW = fV
cN:
	a1 = fW
	goto ck
cK:
	fV = -2147483648
	goto cL
cM:
	fW = 0
	goto cN
i:
	fZ = 2147483647
	if uint32(aj) < uint32(fZ) {
		goto cO
	}
	cn = fZ
cP:
	co = ag + cn
	f0 = 0
	*(*int32)(unsafe.Add(a, uint32(co)+8)) = f0
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(co))) = f0
	ii = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ij
	ku = Fn624(m, cn, b+64)
	a = m.M
	kv = m.ExcPending
	if kv != 0 {
		goto a
	}
	ct = ku
	a9 = ag
	goto U
cl:
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(a1+19)>>3))+uint32(_consts[85]))))
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(fY<<1)+uint32(_consts[5]))))
	cj = fY * 12
	C = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[6])))
	kc = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[7])))
	if uint32(kc) <= uint32(C) {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[6]))) = C + a3
	kd = 0
	ke = *(*int32)(unsafe.Add(a, _consts[8]))
	kf = 254
	*(*uint8)(unsafe.Add(a, uint32(ke+int32(uint32(C)>>4)))) = uint8(kf)
	if a3 == kd {
		aj = C
		goto i
	}
	base.MemoryFill(m, ag+C, int32(0), a3)
	aj = C
	goto i
cR:
	aj = ci
	goto i
cS:
	j8 = 0
	j9 = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(A+16))) = j9
	*(*int32)(unsafe.Add(a, uint32(A))) = ah
	ib = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = int64(uint64(ib) >> 20)
	ka = *(*int32)(unsafe.Add(a, _consts[87]))
	kb = Fn1975(m, ka, 33561946, A)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.G0 = A + 32
	goto cR
cT:
	*(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[6]))) = B + a2
	j4 = *(*int32)(unsafe.Add(a, _consts[8]))
	j5 = -2
	*(*uint8)(unsafe.Add(a, uint32(j4+int32(uint32(B)>>4)))) = uint8(j5)
	if a2 == 0 {
		ci = B
		goto q
	}
	j6 = 0
	j7 = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, j7+B, j6, a2)
	ci = B
	goto q
cm:
	j0 = 0
	h7 = *(*int64)(unsafe.Add(a, _consts[88]))
	h8 = *(*int64)(unsafe.Add(a, _consts[89]))
	dt = h7 + h8
	bo = int64(*(*uint32)(unsafe.Add(a, _consts[90])))
	h9 = *(*int64)(unsafe.Add(a, _consts[91]))
	if h9 < 51 {
		bq = bo
		goto cU
	}
	ia = *(*int64)(unsafe.Add(a, _consts[92]))
	du = ia << 1
	dv = 134217728
	if du < dv {
		goto cV
	}
	bp = dv
cW:
	if bo < bp {
		goto cX
	}
	dw = bo
cY:
	bq = dw
cU:
	dx = 134217728
	dy = int64(*(*uint32)(unsafe.Add(a, _consts[51])))
	if uint64(dy) < uint64(dx) {
		goto cZ
	}
	ax = 0
c0:
	dz = 1048576
	if uint64(dz) < uint64(ax) {
		goto c1
	}
	dA = dz
c2:
	if uint64(ax) < uint64(bq) {
		goto c3
	}
	dB = bq
c4:
	if dt < dB {
		goto c5
	}
	*(*int64)(unsafe.Add(a, _consts[88])) = 0
	Fn2024(m, dt)
	a = m.M
c5:
	if uint32(ah) < 8193 {
		goto c6
	}
	j1 = Fn2025(m, ah, 0)
	a = m.M
	ci = j1
	goto q
cV:
	bp = du
	goto cW
cX:
	dw = bp
	goto cY
cZ:
	ax = int64(uint64(dx-dy) >> 2)
	goto c0
c1:
	dA = ax
	goto c2
c3:
	dB = dA
	goto c4
c6:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ah+7)>>3))+uint32(_consts[85]))))
	j2 = Fn2023(m, cg)
	a = m.M
	if j2 == 0 {
		goto cS
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(cg<<1)+uint32(_consts[5]))))
	ch = cg * 12
	B = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[6])))
	j3 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[7])))
	if uint32(j3) <= uint32(B) {
		ah = a2
		goto T
	}
	goto cT
cQ:
	kg = m.G0
	D = kg - 32
	m.G0 = D
	ai = a3
Z:
	kh = *(*int32)(unsafe.Add(a, _consts[13]))
	if kh != 0 {
		goto c7
	}
	Fn2005(m)
	a = m.M
	goto Z
c8:
	aj = cm
	goto i
c9:
	kq = 0
	kr = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(D+16))) = kr
	*(*int32)(unsafe.Add(a, uint32(D))) = ai
	ih = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = int64(uint64(ih) >> 20)
	ks = *(*int32)(unsafe.Add(a, _consts[87]))
	kt = Fn1975(m, ks, 33561946, D)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.G0 = D + 32
	goto c8
da:
	*(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[6]))) = E + a4
	km = *(*int32)(unsafe.Add(a, _consts[8]))
	kn = -2
	*(*uint8)(unsafe.Add(a, uint32(km+int32(uint32(E)>>4)))) = uint8(kn)
	if a4 == 0 {
		cm = E
		goto r
	}
	ko = 0
	kp = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, kp+E, ko, a4)
	cm = E
	goto r
c7:
	ki = 0
	ic = *(*int64)(unsafe.Add(a, _consts[88]))
	id = *(*int64)(unsafe.Add(a, _consts[89]))
	dC = ic + id
	br = int64(*(*uint32)(unsafe.Add(a, _consts[90])))
	ie = *(*int64)(unsafe.Add(a, _consts[91]))
	if ie < 51 {
		bt = br
		goto db
	}
	ig = *(*int64)(unsafe.Add(a, _consts[92]))
	dD = ig << 1
	dE = 134217728
	if dD < dE {
		goto dc
	}
	bs = dE
dd:
	if br < bs {
		goto de
	}
	dF = br
df:
	bt = dF
db:
	dG = 134217728
	dH = int64(*(*uint32)(unsafe.Add(a, _consts[51])))
	if uint64(dH) < uint64(dG) {
		goto dg
	}
	ay = 0
dh:
	dI = 1048576
	if uint64(dI) < uint64(ay) {
		goto di
	}
	dJ = dI
dj:
	if uint64(ay) < uint64(bt) {
		goto dk
	}
	dK = bt
dl:
	if dC < dK {
		goto dm
	}
	*(*int64)(unsafe.Add(a, _consts[88])) = 0
	Fn2024(m, dC)
	a = m.M
dm:
	if uint32(ai) < 8193 {
		goto dn
	}
	kj = Fn2025(m, ai, 0)
	a = m.M
	cm = kj
	goto r
dc:
	bs = dD
	goto dd
de:
	dF = bs
	goto df
dg:
	ay = int64(uint64(dG-dH) >> 2)
	goto dh
di:
	dJ = ay
	goto dj
dk:
	dK = dJ
	goto dl
dn:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ai+7)>>3))+uint32(_consts[85]))))
	kk = Fn2023(m, ck)
	a = m.M
	if kk == 0 {
		goto c9
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(ck<<1)+uint32(_consts[5]))))
	cl = ck * 12
	E = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[6])))
	kl = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[7])))
	if uint32(kl) <= uint32(E) {
		ai = a4
		goto Z
	}
	goto da
cO:
	cn = aj
	goto cP
Y:
	cq = f3
	goto cv
cu:
	kC = Fn2003(m, a5, kw)
	a = m.M
	f3 = kC
	goto Y
cw:
	cr = cq
	goto cx
cy:
	kG = Fn2003(m, f8, 72)
	a = m.M
	a7 = kG
	goto cz
V:
	if base.F64_lt(gC, float64(9.223372036854776e+18)) != 0 {
		gj = bb
		goto do
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(l)&9223372036854775807 {
		gi = 0
		goto dp
	}
	gF = float64(4.294967296e+09)
	cH = base.F64_copysign(base.F64_sub(l, base.F64_mul(base.F64_trunc(base.F64_mul(l, float64(2.3283064365386963e-10))), gF)), l)
	if base.F64_lt(cH, float64(0)) != 0 {
		goto dq
	}
	gG = cH
dr:
	gi = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(gG))
dp:
	gj = gi
do:
	gk = a9 + cC
	gl = gj << (uint(cu) % 32)
	if gl == 0 {
		goto ds
	}
	base.MemoryCopy(m, gk+4, ba+12, gl)
ds:
	*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_convert_i32_s(cC)
	*(*int32)(unsafe.Add(a, uint32(gk))) = bb
	if cu == 0 {
		goto dt
	}
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 67
	goto p
cp:
	gE = base.F64_add(cG, gD)
	goto cq
W:
	if base.F64_lt(Q, float64(0)) != 0 {
		goto du
	}
	gd = 2147483647
dv:
	if base.F64_ne(Q, Q) != 0 {
		goto dw
	}
	ge = gd
dx:
	bc = ge
	goto cr
du:
	gd = -2147483648
	goto dv
dw:
	ge = 0
	goto dx
j:
	gg = 2147483647
	if uint32(am) < uint32(gg) {
		goto dy
	}
	gh = gg
dz:
	cC = gh
	goto V
cs:
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bc+7)>>3))+uint32(_consts[85]))))
	be = int32(*(*uint16)(unsafe.Add(a, uint32(gf<<1)+uint32(_consts[5]))))
	cy = gf * 12
	I = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[6])))
	kZ = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[7])))
	if uint32(kZ) <= uint32(I) {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[6]))) = I + be
	k0 = 0
	k1 = *(*int32)(unsafe.Add(a, _consts[8]))
	k2 = 254
	*(*uint8)(unsafe.Add(a, uint32(k1+int32(uint32(I)>>4)))) = uint8(k2)
	if be == k0 {
		am = I
		goto j
	}
	base.MemoryFill(m, a9+I, int32(0), be)
	am = I
	goto j
dB:
	am = cx
	goto j
dC:
	kV = 0
	kW = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(G+16))) = kW
	*(*int32)(unsafe.Add(a, uint32(G))) = ak
	iB = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = int64(uint64(iB) >> 20)
	kX = *(*int32)(unsafe.Add(a, _consts[87]))
	kY = Fn1975(m, kX, 33561946, G)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.G0 = G + 32
	goto dB
dD:
	*(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[6]))) = H + bd
	kR = *(*int32)(unsafe.Add(a, _consts[8]))
	kS = -2
	*(*uint8)(unsafe.Add(a, uint32(kR+int32(uint32(H)>>4)))) = uint8(kS)
	if bd == 0 {
		cx = H
		goto s
	}
	kT = 0
	kU = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, kU+H, kT, bd)
	cx = H
	goto s
ct:
	kN = 0
	ix = *(*int64)(unsafe.Add(a, _consts[88]))
	iy = *(*int64)(unsafe.Add(a, _consts[89]))
	dM = ix + iy
	bu = int64(*(*uint32)(unsafe.Add(a, _consts[90])))
	iz = *(*int64)(unsafe.Add(a, _consts[91]))
	if iz < 51 {
		bw = bu
		goto dE
	}
	iA = *(*int64)(unsafe.Add(a, _consts[92]))
	dN = iA << 1
	dO = 134217728
	if dN < dO {
		goto dF
	}
	bv = dO
dG:
	if bu < bv {
		goto dH
	}
	dP = bu
dI:
	bw = dP
dE:
	dQ = 134217728
	dR = int64(*(*uint32)(unsafe.Add(a, _consts[51])))
	if uint64(dR) < uint64(dQ) {
		goto dJ
	}
	az = 0
dK:
	dS = 1048576
	if uint64(dS) < uint64(az) {
		goto dL
	}
	dT = dS
dM:
	if uint64(az) < uint64(bw) {
		goto dN
	}
	dU = bw
dO:
	if dM < dU {
		goto dP
	}
	*(*int64)(unsafe.Add(a, _consts[88])) = 0
	Fn2024(m, dM)
	a = m.M
dP:
	if uint32(ak) < 8193 {
		goto dQ
	}
	kO = Fn2025(m, ak, 0)
	a = m.M
	cx = kO
	goto s
dF:
	bv = dN
	goto dG
dH:
	dP = bv
	goto dI
dJ:
	az = int64(uint64(dQ-dR) >> 2)
	goto dK
dL:
	dT = az
	goto dM
dN:
	dU = dT
	goto dO
dQ:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ak+7)>>3))+uint32(_consts[85]))))
	kP = Fn2023(m, cv)
	a = m.M
	if kP == 0 {
		goto dC
	}
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(cv<<1)+uint32(_consts[5]))))
	cw = cv * 12
	H = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[6])))
	kQ = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[7])))
	if uint32(kQ) <= uint32(H) {
		ak = bd
		goto X
	}
	goto dD
dA:
	k3 = m.G0
	J = k3 - 32
	m.G0 = J
	al = be
aa:
	k4 = *(*int32)(unsafe.Add(a, _consts[13]))
	if k4 != 0 {
		goto dR
	}
	Fn2005(m)
	a = m.M
	goto aa
dS:
	am = cB
	goto j
dT:
	ld = 0
	le = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(J+16))) = le
	*(*int32)(unsafe.Add(a, uint32(J))) = al
	iG = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = int64(uint64(iG) >> 20)
	lf = *(*int32)(unsafe.Add(a, _consts[87]))
	lg = Fn1975(m, lf, 33561946, J)
	a = m.M
	Fn1128(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.G0 = J + 32
	goto dS
dU:
	*(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[6]))) = K + bf
	k9 = *(*int32)(unsafe.Add(a, _consts[8]))
	la = -2
	*(*uint8)(unsafe.Add(a, uint32(k9+int32(uint32(K)>>4)))) = uint8(la)
	if bf == 0 {
		cB = K
		goto t
	}
	lb = 0
	lc = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, lc+K, lb, bf)
	cB = K
	goto t
dR:
	k5 = 0
	iC = *(*int64)(unsafe.Add(a, _consts[88]))
	iD = *(*int64)(unsafe.Add(a, _consts[89]))
	dV = iC + iD
	bx = int64(*(*uint32)(unsafe.Add(a, _consts[90])))
	iE = *(*int64)(unsafe.Add(a, _consts[91]))
	if iE < 51 {
		bz = bx
		goto dV
	}
	iF = *(*int64)(unsafe.Add(a, _consts[92]))
	dW = iF << 1
	dX = 134217728
	if dW < dX {
		goto dW
	}
	by = dX
dX:
	if bx < by {
		goto dY
	}
	dY = bx
dZ:
	bz = dY
dV:
	dZ = 134217728
	d0 = int64(*(*uint32)(unsafe.Add(a, _consts[51])))
	if uint64(d0) < uint64(dZ) {
		goto d0
	}
	aA = 0
d1:
	d1 = 1048576
	if uint64(d1) < uint64(aA) {
		goto d2
	}
	d2 = d1
d3:
	if uint64(aA) < uint64(bz) {
		goto d4
	}
	d3 = bz
d5:
	if dV < d3 {
		goto d6
	}
	*(*int64)(unsafe.Add(a, _consts[88])) = 0
	Fn2024(m, dV)
	a = m.M
d6:
	if uint32(al) < 8193 {
		goto d7
	}
	k6 = Fn2025(m, al, 0)
	a = m.M
	cB = k6
	goto t
dW:
	by = dW
	goto dX
dY:
	dY = by
	goto dZ
d0:
	aA = int64(uint64(dZ-d0) >> 2)
	goto d1
d2:
	d2 = aA
	goto d3
d4:
	d3 = d2
	goto d5
d7:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(al+7)>>3))+uint32(_consts[85]))))
	k7 = Fn2023(m, cz)
	a = m.M
	if k7 == 0 {
		goto dT
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(cz<<1)+uint32(_consts[5]))))
	cA = cz * 12
	K = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[6])))
	k8 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[7])))
	if uint32(k8) <= uint32(K) {
		al = bf
		goto aa
	}
	goto dU
dy:
	gh = am
	goto dz
dq:
	gG = base.F64_add(cH, gF)
	goto dr
dt:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 195
	goto p
}
func Fn971(m *base.Module) int32 {
	b := m.M
	var cx, a, g, cy, h, i, j, e, d, cz, cA, cB, c, f, k, l int32
	var n, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6 int32
	var c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm int32
	var dn, o int32
	var p, q, r, s, t, do, u, v, w, x, dp, dq, y, z, A, B int64
	var dr, ds, C, D, E, F, dt, du, G, H, I, J, dv, dw, K, L int64
	var N, O, dx, dy, P, Q, R, S, dz, dA, T, U, V, W, dB, dC int64
	var X, Y, Z, aa, dD, dE, ab, ac, ad, ae, dF, dG, af, ag, ah, ai int64
	var dH, dI, aj, ak, al, am, dJ, dK, an, ao, ap, aq, dL, dM, ar, as int64
	var at, au, dN, dO, av, aw, ax, ay, dP, dQ, az, aA, aB, aC, dR, dS int64
	var aD, aE, aF, aG, dT, dU, aH, aI, aJ, aK, dV, dW, aL, aM, aN, aO int64
	var dX, dY, aP, aQ, aR, aS, dZ, d0, aT, aU, aV, aW, d1, d2, aX, aY int64
	var aZ, a0, d3, d4, a1, a2, a3, a4, d5, d6, a5, a6, a7, a8, d7, d8 int64
	var a9, ba, bb, bc, d9, ea, bd, be, bf, bg, eb, ec, bh, bi, bj, bk int64
	var ed, ee, bl, bm, bn, bo, ef, eg, bp, bq, br, bs, eh, ei, bt, bu int64
	var bv, bw, ej, ek, bx, by, bz, bA, el, em, bB, bC, bD, bE, en, eo int64
	var bF, bG, bH, bI, ep, eq, bJ, bK, bL, bM, er, es, bN, bO, bP, bQ int64
	var et, eu, bR, bS, bT, bU, ev, ew, bV, bW, bX, bY, ex, ey, bZ, b0 int64
	var b1, b2, ez, eA, b3, b4, b5, b6, eB, eC, b7, b8, b9, ca, eD, eE int64
	var cb, cc, cd, ce, eF, eG, cf, cg, ch, ci, eH, eI, cj, ck, cl, cm int64
	var eJ, eK, cn, co, cp, cq, eL, eM, cr, cs, ct, cu, eN, eO, cv, cw int64
	var eP, eQ, eR, eS int64
	cx = m.G0
	a = cx - 3696
	m.G0 = a
	g = *(*int32)(unsafe.Add(b, _consts[93]))
	if g != 0 {
		o = g
		goto b
	}
	cy = *(*int32)(unsafe.Add(b, _consts[0]))
	h = int32(*(*uint8)(unsafe.Add(b, _consts[94])))
	i = 7
	j = int32(*(*uint16)(unsafe.Add(b, uint32(h<<1)+uint32(_consts[5]))))
	e = h * 12
	d = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[6])))
	cz = *(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[7])))
	if uint32(cz) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(e)+uint32(_consts[6]))) = d + j
	cA = *(*int32)(unsafe.Add(b, _consts[8]))
	*(*uint8)(unsafe.Add(b, uint32(cA+int32(uint32(d)>>4)))) = uint8(i)
	c = d
d:
	f = cy + c
	*(*int32)(unsafe.Add(b, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(f))) = 281474979856384
	k = c + 16
	l = 2147483647
	if uint32(k) < uint32(l) {
		goto e
	}
	n = l
f:
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = n
	cC = 0
	*(*int32)(unsafe.Add(b, _consts[93])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+3680)) = base.F64_convert_i32_u(c)
	p = 4673927172652531712
	*(*int64)(unsafe.Add(b, uint32(a)+3664)) = p
	q = 4613303445314885481
	*(*int64)(unsafe.Add(b, uint32(a)+3648)) = q
	r = 7
	*(*int64)(unsafe.Add(b, uint32(a)+3688)) = r
	s = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3672)) = s
	t = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3656)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+2200)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+2184)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+2168)) = t
	do = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+2192)) = do
	*(*int64)(unsafe.Add(b, uint32(a)+2176)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+2160)) = q
	Fn955(m, a+3632, a+2192, a+2176, a+2160, cC)
	b = m.M
	cD = m.ExcPending
	if cD != 0 {
		goto a
	}
	u = 4673929371675787264
	*(*int64)(unsafe.Add(b, uint32(a)+3616)) = u
	v = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3624)) = v
	w = 4612367379483415830
	*(*int64)(unsafe.Add(b, uint32(a)+3600)) = w
	x = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3608)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+2128)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+2136)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+2112)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+2120)) = x
	dp = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+2144)) = dp
	dq = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+2152)) = dq
	Fn955(m, a+3632, a+2144, a+2128, a+2112, 0)
	b = m.M
	cE = m.ExcPending
	if cE != 0 {
		goto a
	}
	y = 4673931570699042816
	*(*int64)(unsafe.Add(b, uint32(a)+3584)) = y
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3592)) = z
	A = 4604418534313441775
	*(*int64)(unsafe.Add(b, uint32(a)+3568)) = A
	B = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3576)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+2080)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+2088)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+2064)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+2072)) = B
	dr = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+2096)) = dr
	ds = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+2104)) = ds
	Fn955(m, a+3632, a+2096, a+2080, a+2064, 0)
	b = m.M
	cF = m.ExcPending
	if cF != 0 {
		goto a
	}
	C = 4673933769722298368
	*(*int64)(unsafe.Add(b, uint32(a)+3552)) = C
	D = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3560)) = D
	E = 4601495173785380110
	*(*int64)(unsafe.Add(b, uint32(a)+3536)) = E
	F = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3544)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+2032)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+2040)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+2016)) = E
	*(*int64)(unsafe.Add(b, uint32(a)+2024)) = F
	dt = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+2048)) = dt
	du = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+2056)) = du
	Fn955(m, a+3632, a+2048, a+2032, a+2016, 0)
	b = m.M
	cG = m.ExcPending
	if cG != 0 {
		goto a
	}
	G = 4673938167768809472
	*(*int64)(unsafe.Add(b, uint32(a)+3520)) = G
	H = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3528)) = H
	I = 4609176140021203710
	*(*int64)(unsafe.Add(b, uint32(a)+3504)) = I
	J = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3512)) = J
	*(*int64)(unsafe.Add(b, uint32(a)+1984)) = G
	*(*int64)(unsafe.Add(b, uint32(a)+1992)) = H
	*(*int64)(unsafe.Add(b, uint32(a)+1968)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+1976)) = J
	dv = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+2000)) = dv
	dw = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+2008)) = dw
	Fn955(m, a+3632, a+2000, a+1984, a+1968, 0)
	b = m.M
	cH = m.ExcPending
	if cH != 0 {
		goto a
	}
	K = 4673942565815320576
	*(*int64)(unsafe.Add(b, uint32(a)+3488)) = K
	L = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3496)) = L
	N = 4614256656552045848
	*(*int64)(unsafe.Add(b, uint32(a)+3472)) = N
	O = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3480)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+1936)) = K
	*(*int64)(unsafe.Add(b, uint32(a)+1944)) = L
	*(*int64)(unsafe.Add(b, uint32(a)+1920)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+1928)) = O
	dx = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1952)) = dx
	dy = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1960)) = dy
	Fn955(m, a+3632, a+1952, a+1936, a+1920, 0)
	b = m.M
	cI = m.ExcPending
	if cI != 0 {
		goto a
	}
	P = 4673944764838576128
	*(*int64)(unsafe.Add(b, uint32(a)+3456)) = P
	Q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3464)) = Q
	R = 4604544271217802189
	*(*int64)(unsafe.Add(b, uint32(a)+3440)) = R
	S = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3448)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+1888)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+1896)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+1872)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+1880)) = S
	dz = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1904)) = dz
	dA = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1912)) = dA
	Fn955(m, a+3632, a+1904, a+1888, a+1872, 0)
	b = m.M
	cJ = m.ExcPending
	if cJ != 0 {
		goto a
	}
	T = 4673949162885087232
	*(*int64)(unsafe.Add(b, uint32(a)+3424)) = T
	U = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3432)) = U
	V = 4609047870845172685
	*(*int64)(unsafe.Add(b, uint32(a)+3408)) = V
	W = 1
	*(*int64)(unsafe.Add(b, uint32(a)+3416)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+1840)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+1848)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+1824)) = V
	*(*int64)(unsafe.Add(b, uint32(a)+1832)) = W
	dB = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1856)) = dB
	dC = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1864)) = dC
	Fn955(m, a+3632, a+1856, a+1840, a+1824, 0)
	b = m.M
	cK = m.ExcPending
	if cK != 0 {
		goto a
	}
	X = 4673953560931598336
	*(*int64)(unsafe.Add(b, uint32(a)+3392)) = X
	Y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3400)) = Y
	Z = 4678939846163562496
	*(*int64)(unsafe.Add(b, uint32(a)+3376)) = Z
	aa = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3384)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+1792)) = X
	*(*int64)(unsafe.Add(b, uint32(a)+1800)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+1776)) = Z
	*(*int64)(unsafe.Add(b, uint32(a)+1784)) = aa
	dD = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1808)) = dD
	dE = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1816)) = dE
	Fn955(m, a+3632, a+1808, a+1792, a+1776, 10)
	b = m.M
	cL = m.ExcPending
	if cL != 0 {
		goto a
	}
	ab = 4673955759954853888
	*(*int64)(unsafe.Add(b, uint32(a)+3360)) = ab
	ac = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3368)) = ac
	ad = 4678950841279840256
	*(*int64)(unsafe.Add(b, uint32(a)+3344)) = ad
	ae = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3352)) = ae
	*(*int64)(unsafe.Add(b, uint32(a)+1744)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+1752)) = ac
	*(*int64)(unsafe.Add(b, uint32(a)+1728)) = ad
	*(*int64)(unsafe.Add(b, uint32(a)+1736)) = ae
	dF = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1760)) = dF
	dG = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1768)) = dG
	Fn955(m, a+3632, a+1760, a+1744, a+1728, 10)
	b = m.M
	cM = m.ExcPending
	if cM != 0 {
		goto a
	}
	af = 4673957958978109440
	*(*int64)(unsafe.Add(b, uint32(a)+3328)) = af
	ag = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3336)) = ag
	ah = 4678947542744956928
	*(*int64)(unsafe.Add(b, uint32(a)+3312)) = ah
	ai = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3320)) = ai
	*(*int64)(unsafe.Add(b, uint32(a)+1696)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+1704)) = ag
	*(*int64)(unsafe.Add(b, uint32(a)+1680)) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+1688)) = ai
	dH = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1712)) = dH
	dI = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1720)) = dI
	Fn955(m, a+3632, a+1712, a+1696, a+1680, 10)
	b = m.M
	cN = m.ExcPending
	if cN != 0 {
		goto a
	}
	aj = 4673960158001364992
	*(*int64)(unsafe.Add(b, uint32(a)+3296)) = aj
	ak = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3304)) = ak
	al = 4678948642256584704
	*(*int64)(unsafe.Add(b, uint32(a)+3280)) = al
	am = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3288)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+1648)) = aj
	*(*int64)(unsafe.Add(b, uint32(a)+1656)) = ak
	*(*int64)(unsafe.Add(b, uint32(a)+1632)) = al
	*(*int64)(unsafe.Add(b, uint32(a)+1640)) = am
	dJ = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1664)) = dJ
	dK = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1672)) = dK
	Fn955(m, a+3632, a+1664, a+1648, a+1632, 10)
	b = m.M
	cO = m.ExcPending
	if cO != 0 {
		goto a
	}
	an = 4673964556047876096
	*(*int64)(unsafe.Add(b, uint32(a)+3264)) = an
	ao = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3272)) = ao
	ap = 4678940945675190272
	*(*int64)(unsafe.Add(b, uint32(a)+3248)) = ap
	aq = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3256)) = aq
	*(*int64)(unsafe.Add(b, uint32(a)+1600)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+1608)) = ao
	*(*int64)(unsafe.Add(b, uint32(a)+1584)) = ap
	*(*int64)(unsafe.Add(b, uint32(a)+1592)) = aq
	dL = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1616)) = dL
	dM = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1624)) = dM
	Fn955(m, a+3632, a+1616, a+1600, a+1584, 10)
	b = m.M
	cP = m.ExcPending
	if cP != 0 {
		goto a
	}
	ar = 4673968954094387200
	*(*int64)(unsafe.Add(b, uint32(a)+3232)) = ar
	as = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3240)) = as
	at = 4678949741768212480
	*(*int64)(unsafe.Add(b, uint32(a)+3216)) = at
	au = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3224)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+1552)) = ar
	*(*int64)(unsafe.Add(b, uint32(a)+1560)) = as
	*(*int64)(unsafe.Add(b, uint32(a)+1536)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+1544)) = au
	dN = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1568)) = dN
	dO = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1576)) = dO
	Fn955(m, a+3632, a+1568, a+1552, a+1536, 10)
	b = m.M
	cQ = m.ExcPending
	if cQ != 0 {
		goto a
	}
	av = 4673973352140898304
	*(*int64)(unsafe.Add(b, uint32(a)+3200)) = av
	aw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3208)) = aw
	ax = 4678960736884490240
	*(*int64)(unsafe.Add(b, uint32(a)+3184)) = ax
	ay = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3192)) = ay
	*(*int64)(unsafe.Add(b, uint32(a)+1504)) = av
	*(*int64)(unsafe.Add(b, uint32(a)+1512)) = aw
	*(*int64)(unsafe.Add(b, uint32(a)+1488)) = ax
	*(*int64)(unsafe.Add(b, uint32(a)+1496)) = ay
	dP = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1520)) = dP
	dQ = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1528)) = dQ
	Fn955(m, a+3632, a+1520, a+1504, a+1488, 10)
	b = m.M
	cR = m.ExcPending
	if cR != 0 {
		goto a
	}
	az = 4673975551164153856
	*(*int64)(unsafe.Add(b, uint32(a)+3168)) = az
	aA = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3176)) = aA
	aB = 4678934348605423616
	*(*int64)(unsafe.Add(b, uint32(a)+3152)) = aB
	aC = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3160)) = aC
	*(*int64)(unsafe.Add(b, uint32(a)+1456)) = az
	*(*int64)(unsafe.Add(b, uint32(a)+1464)) = aA
	*(*int64)(unsafe.Add(b, uint32(a)+1440)) = aB
	*(*int64)(unsafe.Add(b, uint32(a)+1448)) = aC
	dR = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1472)) = dR
	dS = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1480)) = dS
	Fn955(m, a+3632, a+1472, a+1456, a+1440, 10)
	b = m.M
	cS = m.ExcPending
	if cS != 0 {
		goto a
	}
	aD = 4673977750187409408
	*(*int64)(unsafe.Add(b, uint32(a)+3136)) = aD
	aE = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3144)) = aE
	aF = 4678958537861234688
	*(*int64)(unsafe.Add(b, uint32(a)+3120)) = aF
	aG = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3128)) = aG
	*(*int64)(unsafe.Add(b, uint32(a)+1408)) = aD
	*(*int64)(unsafe.Add(b, uint32(a)+1416)) = aE
	*(*int64)(unsafe.Add(b, uint32(a)+1392)) = aF
	*(*int64)(unsafe.Add(b, uint32(a)+1400)) = aG
	dT = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1424)) = dT
	dU = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1432)) = dU
	Fn955(m, a+3632, a+1424, a+1408, a+1392, 10)
	b = m.M
	cT = m.ExcPending
	if cT != 0 {
		goto a
	}
	aH = 4673979949210664960
	*(*int64)(unsafe.Add(b, uint32(a)+3104)) = aH
	aI = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3112)) = aI
	aJ = 4678937647140306944
	*(*int64)(unsafe.Add(b, uint32(a)+3088)) = aJ
	aK = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3096)) = aK
	*(*int64)(unsafe.Add(b, uint32(a)+1360)) = aH
	*(*int64)(unsafe.Add(b, uint32(a)+1368)) = aI
	*(*int64)(unsafe.Add(b, uint32(a)+1344)) = aJ
	*(*int64)(unsafe.Add(b, uint32(a)+1352)) = aK
	dV = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1376)) = dV
	dW = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1384)) = dW
	Fn955(m, a+3632, a+1376, a+1360, a+1344, 10)
	b = m.M
	cU = m.ExcPending
	if cU != 0 {
		goto a
	}
	aL = 4673982148233920512
	*(*int64)(unsafe.Add(b, uint32(a)+3072)) = aL
	aM = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3080)) = aM
	aN = 4678962935907745792
	*(*int64)(unsafe.Add(b, uint32(a)+3056)) = aN
	aO = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3064)) = aO
	*(*int64)(unsafe.Add(b, uint32(a)+1312)) = aL
	*(*int64)(unsafe.Add(b, uint32(a)+1320)) = aM
	*(*int64)(unsafe.Add(b, uint32(a)+1296)) = aN
	*(*int64)(unsafe.Add(b, uint32(a)+1304)) = aO
	dX = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1328)) = dX
	dY = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1336)) = dY
	Fn955(m, a+3632, a+1328, a+1312, a+1296, 10)
	b = m.M
	cV = m.ExcPending
	if cV != 0 {
		goto a
	}
	aP = 4673984347257176064
	*(*int64)(unsafe.Add(b, uint32(a)+3040)) = aP
	aQ = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3048)) = aQ
	aR = 4678959637372862464
	*(*int64)(unsafe.Add(b, uint32(a)+3024)) = aR
	aS = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3032)) = aS
	*(*int64)(unsafe.Add(b, uint32(a)+1264)) = aP
	*(*int64)(unsafe.Add(b, uint32(a)+1272)) = aQ
	*(*int64)(unsafe.Add(b, uint32(a)+1248)) = aR
	*(*int64)(unsafe.Add(b, uint32(a)+1256)) = aS
	dZ = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1280)) = dZ
	d0 = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1288)) = d0
	Fn955(m, a+3632, a+1280, a+1264, a+1248, 10)
	b = m.M
	cW = m.ExcPending
	if cW != 0 {
		goto a
	}
	aT = 4673986546280431616
	*(*int64)(unsafe.Add(b, uint32(a)+3008)) = aT
	aU = 195
	*(*int64)(unsafe.Add(b, uint32(a)+3016)) = aU
	aV = 4678938746651934720
	*(*int64)(unsafe.Add(b, uint32(a)+2992)) = aV
	aW = 6
	*(*int64)(unsafe.Add(b, uint32(a)+3000)) = aW
	*(*int64)(unsafe.Add(b, uint32(a)+1216)) = aT
	*(*int64)(unsafe.Add(b, uint32(a)+1224)) = aU
	*(*int64)(unsafe.Add(b, uint32(a)+1200)) = aV
	*(*int64)(unsafe.Add(b, uint32(a)+1208)) = aW
	d1 = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1232)) = d1
	d2 = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1240)) = d2
	Fn955(m, a+3632, a+1232, a+1216, a+1200, 10)
	b = m.M
	cX = m.ExcPending
	if cX != 0 {
		goto a
	}
	aX = 4673988745303687168
	*(*int64)(unsafe.Add(b, uint32(a)+2976)) = aX
	aY = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2984)) = aY
	aZ = 4678964035419373568
	*(*int64)(unsafe.Add(b, uint32(a)+2960)) = aZ
	a0 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2968)) = a0
	*(*int64)(unsafe.Add(b, uint32(a)+1168)) = aX
	*(*int64)(unsafe.Add(b, uint32(a)+1176)) = aY
	*(*int64)(unsafe.Add(b, uint32(a)+1152)) = aZ
	*(*int64)(unsafe.Add(b, uint32(a)+1160)) = a0
	d3 = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1184)) = d3
	d4 = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1192)) = d4
	Fn955(m, a+3632, a+1184, a+1168, a+1152, 10)
	b = m.M
	cY = m.ExcPending
	if cY != 0 {
		goto a
	}
	a1 = 4673990944326942720
	*(*int64)(unsafe.Add(b, uint32(a)+2944)) = a1
	a2 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2952)) = a2
	a3 = 4678929950558912512
	*(*int64)(unsafe.Add(b, uint32(a)+2928)) = a3
	a4 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2936)) = a4
	*(*int64)(unsafe.Add(b, uint32(a)+1120)) = a1
	*(*int64)(unsafe.Add(b, uint32(a)+1128)) = a2
	*(*int64)(unsafe.Add(b, uint32(a)+1104)) = a3
	*(*int64)(unsafe.Add(b, uint32(a)+1112)) = a4
	d5 = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1136)) = d5
	d6 = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1144)) = d6
	Fn955(m, a+3632, a+1136, a+1120, a+1104, 10)
	b = m.M
	cZ = m.ExcPending
	if cZ != 0 {
		goto a
	}
	a5 = 4673995342373453824
	*(*int64)(unsafe.Add(b, uint32(a)+2912)) = a5
	a6 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2920)) = a6
	a7 = 4678927751535656960
	*(*int64)(unsafe.Add(b, uint32(a)+2896)) = a7
	a8 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2904)) = a8
	*(*int64)(unsafe.Add(b, uint32(a)+1072)) = a5
	*(*int64)(unsafe.Add(b, uint32(a)+1080)) = a6
	*(*int64)(unsafe.Add(b, uint32(a)+1056)) = a7
	*(*int64)(unsafe.Add(b, uint32(a)+1064)) = a8
	d7 = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1088)) = d7
	d8 = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1096)) = d8
	Fn955(m, a+3632, a+1088, a+1072, a+1056, 10)
	b = m.M
	c0 = m.ExcPending
	if c0 != 0 {
		goto a
	}
	a9 = 4673999740419964928
	*(*int64)(unsafe.Add(b, uint32(a)+2880)) = a9
	ba = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2888)) = ba
	bb = 4678933249093795840
	*(*int64)(unsafe.Add(b, uint32(a)+2864)) = bb
	bc = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2872)) = bc
	*(*int64)(unsafe.Add(b, uint32(a)+1024)) = a9
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = ba
	*(*int64)(unsafe.Add(b, uint32(a)+1008)) = bb
	*(*int64)(unsafe.Add(b, uint32(a)+1016)) = bc
	d9 = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+1040)) = d9
	ea = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1048)) = ea
	Fn955(m, a+3632, a+1040, a+1024, a+1008, 10)
	b = m.M
	c1 = m.ExcPending
	if c1 != 0 {
		goto a
	}
	bd = 4674004138466476032
	*(*int64)(unsafe.Add(b, uint32(a)+2848)) = bd
	be = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2856)) = be
	bf = 4678928851047284736
	*(*int64)(unsafe.Add(b, uint32(a)+2832)) = bf
	bg = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2840)) = bg
	*(*int64)(unsafe.Add(b, uint32(a)+976)) = bd
	*(*int64)(unsafe.Add(b, uint32(a)+984)) = be
	*(*int64)(unsafe.Add(b, uint32(a)+960)) = bf
	*(*int64)(unsafe.Add(b, uint32(a)+968)) = bg
	eb = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+992)) = eb
	ec = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+1000)) = ec
	Fn955(m, a+3632, a+992, a+976, a+960, 10)
	b = m.M
	c2 = m.ExcPending
	if c2 != 0 {
		goto a
	}
	bh = 4674006337489731584
	*(*int64)(unsafe.Add(b, uint32(a)+2816)) = bh
	bi = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2824)) = bi
	bj = 4678926652024029184
	*(*int64)(unsafe.Add(b, uint32(a)+2800)) = bj
	bk = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2808)) = bk
	*(*int64)(unsafe.Add(b, uint32(a)+928)) = bh
	*(*int64)(unsafe.Add(b, uint32(a)+936)) = bi
	*(*int64)(unsafe.Add(b, uint32(a)+912)) = bj
	*(*int64)(unsafe.Add(b, uint32(a)+920)) = bk
	ed = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+944)) = ed
	ee = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+952)) = ee
	Fn955(m, a+3632, a+944, a+928, a+912, 10)
	b = m.M
	c3 = m.ExcPending
	if c3 != 0 {
		goto a
	}
	bl = 4674008536512987136
	*(*int64)(unsafe.Add(b, uint32(a)+2784)) = bl
	bm = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2792)) = bm
	bn = 4678931050070540288
	*(*int64)(unsafe.Add(b, uint32(a)+2768)) = bn
	bo = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2776)) = bo
	*(*int64)(unsafe.Add(b, uint32(a)+880)) = bl
	*(*int64)(unsafe.Add(b, uint32(a)+888)) = bm
	*(*int64)(unsafe.Add(b, uint32(a)+864)) = bn
	*(*int64)(unsafe.Add(b, uint32(a)+872)) = bo
	ef = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+896)) = ef
	eg = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+904)) = eg
	Fn955(m, a+3632, a+896, a+880, a+864, 10)
	b = m.M
	c4 = m.ExcPending
	if c4 != 0 {
		goto a
	}
	bp = 4674010735536242688
	*(*int64)(unsafe.Add(b, uint32(a)+2752)) = bp
	bq = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2760)) = bq
	br = 4678932149582168064
	*(*int64)(unsafe.Add(b, uint32(a)+2736)) = br
	bs = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2744)) = bs
	*(*int64)(unsafe.Add(b, uint32(a)+832)) = bp
	*(*int64)(unsafe.Add(b, uint32(a)+840)) = bq
	*(*int64)(unsafe.Add(b, uint32(a)+816)) = br
	*(*int64)(unsafe.Add(b, uint32(a)+824)) = bs
	eh = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+848)) = eh
	ei = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+856)) = ei
	Fn955(m, a+3632, a+848, a+832, a+816, 10)
	b = m.M
	c5 = m.ExcPending
	if c5 != 0 {
		goto a
	}
	bt = 4674015133582753792
	*(*int64)(unsafe.Add(b, uint32(a)+2720)) = bt
	bu = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2728)) = bu
	bv = 4678954139814723584
	*(*int64)(unsafe.Add(b, uint32(a)+2704)) = bv
	bw = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2712)) = bw
	*(*int64)(unsafe.Add(b, uint32(a)+784)) = bt
	*(*int64)(unsafe.Add(b, uint32(a)+792)) = bu
	*(*int64)(unsafe.Add(b, uint32(a)+768)) = bv
	*(*int64)(unsafe.Add(b, uint32(a)+776)) = bw
	ej = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+800)) = ej
	ek = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+808)) = ek
	Fn955(m, a+3632, a+800, a+784, a+768, 10)
	b = m.M
	c6 = m.ExcPending
	if c6 != 0 {
		goto a
	}
	bx = 4674017332606009344
	*(*int64)(unsafe.Add(b, uint32(a)+2688)) = bx
	by = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2696)) = by
	bz = 4678925552512401408
	*(*int64)(unsafe.Add(b, uint32(a)+2672)) = bz
	bA = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2680)) = bA
	*(*int64)(unsafe.Add(b, uint32(a)+736)) = bx
	*(*int64)(unsafe.Add(b, uint32(a)+744)) = by
	*(*int64)(unsafe.Add(b, uint32(a)+720)) = bz
	*(*int64)(unsafe.Add(b, uint32(a)+728)) = bA
	el = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+752)) = el
	em = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+760)) = em
	Fn955(m, a+3632, a+752, a+736, a+720, 10)
	b = m.M
	c7 = m.ExcPending
	if c7 != 0 {
		goto a
	}
	bB = 4674019531629264896
	*(*int64)(unsafe.Add(b, uint32(a)+2656)) = bB
	bC = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2664)) = bC
	bD = 4678943144698445824
	*(*int64)(unsafe.Add(b, uint32(a)+2640)) = bD
	bE = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2648)) = bE
	*(*int64)(unsafe.Add(b, uint32(a)+688)) = bB
	*(*int64)(unsafe.Add(b, uint32(a)+696)) = bC
	*(*int64)(unsafe.Add(b, uint32(a)+672)) = bD
	*(*int64)(unsafe.Add(b, uint32(a)+680)) = bE
	en = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+704)) = en
	eo = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+712)) = eo
	Fn955(m, a+3632, a+704, a+688, a+672, 10)
	b = m.M
	c8 = m.ExcPending
	if c8 != 0 {
		goto a
	}
	bF = 4674023929675776000
	*(*int64)(unsafe.Add(b, uint32(a)+2624)) = bF
	bG = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2632)) = bG
	bH = 4678935448117051392
	*(*int64)(unsafe.Add(b, uint32(a)+2608)) = bH
	bI = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2616)) = bI
	*(*int64)(unsafe.Add(b, uint32(a)+640)) = bF
	*(*int64)(unsafe.Add(b, uint32(a)+648)) = bG
	*(*int64)(unsafe.Add(b, uint32(a)+624)) = bH
	*(*int64)(unsafe.Add(b, uint32(a)+632)) = bI
	ep = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+656)) = ep
	eq = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+664)) = eq
	Fn955(m, a+3632, a+656, a+640, a+624, 10)
	b = m.M
	c9 = m.ExcPending
	if c9 != 0 {
		goto a
	}
	bJ = 4674026128699031552
	*(*int64)(unsafe.Add(b, uint32(a)+2592)) = bJ
	bK = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2600)) = bK
	bL = 4678956338837979136
	*(*int64)(unsafe.Add(b, uint32(a)+2576)) = bL
	bM = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2584)) = bM
	*(*int64)(unsafe.Add(b, uint32(a)+592)) = bJ
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = bK
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = bL
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = bM
	er = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+608)) = er
	es = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = es
	Fn955(m, a+3632, a+608, a+592, a+576, 10)
	b = m.M
	da = m.ExcPending
	if da != 0 {
		goto a
	}
	bN = 4674030526745542656
	*(*int64)(unsafe.Add(b, uint32(a)+2560)) = bN
	bO = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2568)) = bO
	bP = 4678965134931001344
	*(*int64)(unsafe.Add(b, uint32(a)+2544)) = bP
	bQ = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2552)) = bQ
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = bN
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = bO
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = bP
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = bQ
	et = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = et
	eu = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = eu
	Fn955(m, a+3632, a+560, a+544, a+528, 10)
	b = m.M
	db = m.ExcPending
	if db != 0 {
		goto a
	}
	bR = 4674034924792053760
	*(*int64)(unsafe.Add(b, uint32(a)+2528)) = bR
	bS = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2536)) = bS
	bT = 4678957438349606912
	*(*int64)(unsafe.Add(b, uint32(a)+2512)) = bT
	bU = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2520)) = bU
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = bR
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = bS
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = bT
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = bU
	ev = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = ev
	ew = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = ew
	Fn955(m, a+3632, a+512, a+496, a+480, 10)
	b = m.M
	dc = m.ExcPending
	if dc != 0 {
		goto a
	}
	bV = 4674037123815309312
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = bV
	bW = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = bW
	bX = 4678936547628679168
	*(*int64)(unsafe.Add(b, uint32(a)+2480)) = bX
	bY = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = bY
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = bV
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = bW
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = bX
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = bY
	ex = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = ex
	ey = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = ey
	Fn955(m, a+3632, a+464, a+448, a+432, 10)
	b = m.M
	dd = m.ExcPending
	if dd != 0 {
		goto a
	}
	bZ = 4674041521861820416
	*(*int64)(unsafe.Add(b, uint32(a)+2464)) = bZ
	b0 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2472)) = b0
	b1 = 4678944244210073600
	*(*int64)(unsafe.Add(b, uint32(a)+2448)) = b1
	b2 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2456)) = b2
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = bZ
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = b0
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = b1
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = b2
	ez = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = ez
	eA = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = eA
	Fn955(m, a+3632, a+416, a+400, a+384, 10)
	b = m.M
	de = m.ExcPending
	if de != 0 {
		goto a
	}
	b3 = 4674045919908331520
	*(*int64)(unsafe.Add(b, uint32(a)+2432)) = b3
	b4 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2440)) = b4
	b5 = 4678942045186818048
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = b5
	b6 = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = b6
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = b3
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = b4
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = b5
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = b6
	eB = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = eB
	eC = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = eC
	Fn955(m, a+3632, a+368, a+352, a+336, 10)
	b = m.M
	df = m.ExcPending
	if df != 0 {
		goto a
	}
	b7 = 4674050317954842624
	*(*int64)(unsafe.Add(b, uint32(a)+2400)) = b7
	b8 = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2408)) = b8
	b9 = 4678946443233329152
	*(*int64)(unsafe.Add(b, uint32(a)+2384)) = b9
	ca = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2392)) = ca
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = b7
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = b8
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = b9
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = ca
	eD = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = eD
	eE = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = eE
	Fn955(m, a+3632, a+320, a+304, a+288, 10)
	b = m.M
	dg = m.ExcPending
	if dg != 0 {
		goto a
	}
	cb = 4674052516978098176
	*(*int64)(unsafe.Add(b, uint32(a)+2368)) = cb
	cc = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2376)) = cc
	cd = 4678955239326351360
	*(*int64)(unsafe.Add(b, uint32(a)+2352)) = cd
	ce = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2360)) = ce
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = cb
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = cc
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = cd
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = ce
	eF = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = eF
	eG = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = eG
	Fn955(m, a+3632, a+272, a+256, a+240, 10)
	b = m.M
	dh = m.ExcPending
	if dh != 0 {
		goto a
	}
	cf = 4674056915024609280
	*(*int64)(unsafe.Add(b, uint32(a)+2336)) = cf
	cg = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2344)) = cg
	ch = 4678945343721701376
	*(*int64)(unsafe.Add(b, uint32(a)+2320)) = ch
	ci = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2328)) = ci
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = cf
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = cg
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ch
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ci
	eH = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = eH
	eI = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = eI
	Fn955(m, a+3632, a+224, a+208, a+192, 10)
	b = m.M
	di = m.ExcPending
	if di != 0 {
		goto a
	}
	cj = 4674076706233909248
	*(*int64)(unsafe.Add(b, uint32(a)+2304)) = cj
	ck = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = ck
	cl = 4678961836396118016
	*(*int64)(unsafe.Add(b, uint32(a)+2288)) = cl
	cm = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2296)) = cm
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = cj
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ck
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = cl
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = cm
	eJ = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = eJ
	eK = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = eK
	Fn955(m, a+3632, a+176, a+160, a+144, 10)
	b = m.M
	dj = m.ExcPending
	if dj != 0 {
		goto a
	}
	cn = 4674081104280420352
	*(*int64)(unsafe.Add(b, uint32(a)+2272)) = cn
	co = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2280)) = co
	cp = 4678951940791468032
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = cp
	cq = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = cq
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = cn
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = co
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = cp
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = cq
	eL = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = eL
	eM = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = eM
	Fn955(m, a+3632, a+128, a+112, a+96, 10)
	b = m.M
	dk = m.ExcPending
	if dk != 0 {
		goto a
	}
	cr = 4674083303303675904
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = cr
	cs = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = cs
	ct = 4678953040303095808
	*(*int64)(unsafe.Add(b, uint32(a)+2224)) = ct
	cu = 6
	*(*int64)(unsafe.Add(b, uint32(a)+2232)) = cu
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = cr
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = cs
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ct
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = cu
	eN = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = eN
	eO = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = eO
	Fn955(m, a+3632, a+80, a+64, a+48, 10)
	b = m.M
	dl = m.ExcPending
	if dl != 0 {
		goto a
	}
	cv = 4674085502326931456
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = cv
	cw = 195
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = cw
	*(*int64)(unsafe.Add(b, uint32(a))) = cv
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = cw
	eP = *(*int64)(unsafe.Add(b, uint32(a)+3680))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = eP
	eQ = *(*int64)(unsafe.Add(b, uint32(a)+3688))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = eQ
	eR = *(*int64)(unsafe.Add(b, _consts[95]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = eR
	eS = *(*int64)(unsafe.Add(b, _consts[96]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = eS
	Fn955(m, a+3632, a+32, a+16, a, 2)
	b = m.M
	dm = m.ExcPending
	if dm != 0 {
		goto a
	}
	dn = *(*int32)(unsafe.Add(b, _consts[93]))
	o = dn
b:
	m.G0 = a + 3696
	return o
c:
	cB = Fn2003(m, j, i)
	b = m.M
	c = cB
	goto d
e:
	n = k
	goto f
a:
	return 0
}
